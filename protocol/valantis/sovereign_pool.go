package woo

import (
	"math/big"
	"sync/atomic"
	"time"

	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/valantis"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type sovereignProtocol struct {
	protocol.BaseStatefulProtocol[sovereignState]

	initialized atomic.Bool

	token0 token.Token
	token1 token.Token

	swapFeeModule    common.Address
	withdrawalModule common.Address
}

func (p *sovereignProtocol) tokens() []token.Token {
	return []token.Token{p.token0, p.token1}
}

func (p *sovereignProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *sovereignProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	reserves := raws[0].([]any)
	state := &sovereignState{
		Reserve1:                reserves[1].(*big.Int),
		FeeStepwiseInBips:       raws[1].([]*big.Int),
		MinThresholdToken1:      raws[2].(*big.Int),
		MaxThresholdToken1:      raws[3].(*big.Int),
		NumStepsToken0FeeCurve:  raws[4].(*big.Int),
		AmountToken1LendingPool: raws[5].(*big.Int),
	}

	return state
}

func (p *sovereignProtocol) Calls() []*multicall.ContractCall {
	pool := multicall.NewContract(p.Address(), p.Abi)
	swapFeeModuleC := multicall.NewContract(p.swapFeeModule, p.Abi)
	withdrawalModule := multicall.NewContract(p.withdrawalModule, p.Abi)
	calls := []*multicall.ContractCall{
		pool.Call("getReserves"),
		swapFeeModuleC.Call("getToken0FeeInBips"),
		swapFeeModuleC.Call("minThresholdToken1"),
		swapFeeModuleC.Call("maxThresholdToken1"),
		swapFeeModuleC.Call("numStepsToken0FeeCurve"),
		withdrawalModule.Call("amountToken1LendingPool"),
	}

	return calls
}

func (p *sovereignProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 270_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from.Equals(p.token0), input), gas, nil
	}
}

func (p *sovereignProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	expires := big.NewInt(time.Now().Unix())
	data, _ := p.Abi.Pack("swap",
		valantis.SovereignPoolSwapParams{
			IsSwapCallback: false,
			IsZeroToOne:    from.Equals(p.token0),
			AmountIn:       amount,
			AmountOutMin:   constants.BigZero,
			Deadline:       expires.Add(expires, big.NewInt(60)),
			Recipient:      receiver,
			SwapTokenOut:   to.Address(),
			SwapContext:    valantis.SovereignPoolSwapContextData{},
		},
	)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*3)
	transfer, transferBias := b.SafeTransferCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(transfer, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{transfer, call}, []*big.Int{transferBias, bias})
	}
}

func (p *sovereignProtocol) initialize() (err error) {
	defer func() {
		if r := recover(); r != nil || err != nil {
			if r != nil {
				p.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			} else if err != nil {
				p.Logger.Error().Err(err).Send()
			}
			go func() {
				time.Sleep(30 * time.Second) // retry after 30 seconds
				p.initialize()
			}()
		} else {
			go func() {
				time.Sleep(protocol.AdaptiveInterval(time.Hour)) // auto refresh after an hour
				p.initialize()
			}()
		}
	}()

	p.Logger.Info().Msg("initialize pool address")
	m := multicall.MulticallOfChain(p.ChainId())
	pool := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		pool.Call("alm"),
		pool.Call("swapFeeModule"),
	}

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	p.swapFeeModule = raws[1].(common.Address)

	alm := raws[0].(common.Address)
	almC := multicall.NewContract(alm, p.Abi)
	callsAlm := []*multicall.ContractCall{
		almC.Call("withdrawalModule"),
	}

	_, rawsAlm, err := m.Aggregate(ctx, callsAlm...)
	if err != nil {
		return
	}
	p.withdrawalModule = rawsAlm[0].(common.Address)

	p.initialized.Store(true)
	return
}
