package angle

import (
	"math/big"
	"slices"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/angle"
	"backend.v3/abis/generated/openocean"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type angleTransmuterProtocol struct {
	protocol.BaseStatefulProtocol[angleTransmuterState]

	initialized atomic.Bool
	agToken     token.Token
	collaterals *cache.LoadableSimpleCache[protocol.Protocol, []token.Token]
}

func (p *angleTransmuterProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	collaterals, _ := p.collaterals.Get(p)
	length := len(collaterals)
	tokens := make([]angleTransmuterToken, length)
	for i := 0; i < length; i++ {
		oracle := raws[i*5].([]any)
		var info angle.DummyDiamondImplementationTuple3550792
		abi.ConvertType(raws[i*5+1], &info)
		issued := raws[i*5+2].([]any)
		isWhitelistedCollateral := raws[i*5+3].(bool)
		balance := raws[i*5+4].(*big.Int)

		tokens[i].OracleMint = oracle[0].(*big.Int)
		tokens[i].OracleBurn = oracle[1].(*big.Int)
		tokens[i].Ratio = oracle[3].(*big.Int)
		tokens[i].Decimals = info.Decimals
		tokens[i].XFeeMint = convertUint64ToBigIntArr(info.XFeeMint)
		tokens[i].XFeeBurn = convertUint64ToBigIntArr(info.XFeeBurn)
		tokens[i].YFeeMint = convertInt64ToBigIntArr(info.YFeeMint)
		tokens[i].YFeeBurn = convertInt64ToBigIntArr(info.YFeeBurn)
		tokens[i].NormalizedStables = info.NormalizedStables
		tokens[i].IsManaged = info.IsManaged
		tokens[i].IsBurnLive = info.IsBurnLive
		tokens[i].IsMintLive = info.IsMintLive
		tokens[i].StablecoinsIssued = issued[0].(*big.Int)
		tokens[i].TotalIssued = issued[1].(*big.Int)
		tokens[i].IsWhitelistedCollateral = isWhitelistedCollateral
		tokens[i].Balance = balance

	}
	return &angleTransmuterState{Tokens: tokens}
}

func (p *angleTransmuterProtocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{}
	collaterals, _ := p.collaterals.Get(p)
	for _, t := range collaterals {
		token := multicall.NewContract(t.Address(), abis.Erc20Abi)
		calls = append(calls,
			mc.Call("getOracleValues", t.Address()),
			mc.Call("getCollateralInfo", t.Address()),
			mc.Call("getIssuedByCollateral", t.Address()),
			mc.Call("isWhitelistedCollateral", t.Address()),
			token.Call("balanceOf", p.Address()),
		)
	}
	return calls
}

func (p *angleTransmuterProtocol) Supports(t token.Token) bool {
	if p.agToken.Equals(t) {
		return true
	}
	collaterals, _ := p.collaterals.Get(p) // should always contain values after initialized
	return slices.IndexFunc(collaterals, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *angleTransmuterProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	collaterals, _ := p.collaterals.Get(p)
	if state == nil || len(state.Tokens) != len(collaterals) {
		return nil
	}
	var gasUsed uint64
	if p.ChainId() == chain.Base {
		gasUsed = 190_000
	} else {
		gasUsed = 400_000
	}
	if p.Name() == string(name.ParallelEth) {
		if p.agToken.Equals(from) {
			gasUsed = 600_000
		} else {
			gasUsed = 250_000
		}
	}

	gas := gasstation.GetOrDefault(p, gasUsed)
	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		if p.agToken.Equals(from) {
			i := slices.IndexFunc(collaterals, func(v token.Token) bool { return v.Equals(to) })
			return state.compute(false, i, input), gas, nil
		} else if p.agToken.Equals(to) {
			i := slices.IndexFunc(collaterals, func(v token.Token) bool { return v.Equals(from) })
			return state.compute(true, i, input), gas, nil
		}
		return constants.BigZero, gas, nil
	}
}

func (p *angleTransmuterProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	receiver := p.Receiver(b, args)
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("swapExactInput", amount, constants.BigZero, from.Address(), to.Address(), receiver, constants.Deadline)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *angleTransmuterProtocol) initialize() (err error) {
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


	p.Logger.Info().Msg("initialize pool")
	caller, err := angle.NewAngleTransmuterCaller(p.Address(), p.ChainId().RpcClient())
	if err != nil {
		return
	}
	ctx, cancel := config.RpcContext()
	defer cancel()

	tl := token.TokenLocatorOfChain(p.ChainId())
	if !p.initialized.Load() {
		var agToken common.Address
		var err error
		if p.Name() == string(name.ParallelEth) {
			agToken, err = caller.TokenP(&bind.CallOpts{Context: ctx})
		} else if p.Name() == string(name.USDrSei) {
			agToken, err = caller.TokenP(&bind.CallOpts{Context: ctx})
		} else {
			agToken, err = caller.AgToken(&bind.CallOpts{Context: ctx})
		}
		if err != nil {
			return err
		}
		p.agToken, err = tl.Locate(agToken)
		if err != nil {
			return err
		}
	}

	collateralList, err := caller.GetCollateralList(&bind.CallOpts{Context: ctx})
	if err != nil {
		return
	}
	collaterals := make([]token.Token, 0)
	for _, item := range collateralList {
		collateral, err := tl.Locate(item)
		if err != nil {
			return err
		}
		collaterals = append(collaterals, collateral)
	}

	if p.collaterals == nil {
		p.collaterals = cache.NewLoadableSimpleCache[protocol.Protocol, []token.Token](nil)
	}
	p.collaterals.Reload(p, func(key protocol.Protocol, current []token.Token) ([]token.Token, error) {
		if len(current) == 0 {
			current = make([]token.Token, 0, len(collaterals))
		}
		for _, collateral := range collaterals {
			if slices.IndexFunc(current, func(t token.Token) bool { return t.Equals(collateral) }) < 0 {
				current = append(current, collateral)
			}
		}
		return current, nil
	})

	p.initialized.Store(true)
	return
}

func (p *angleTransmuterProtocol) processLog(s *angleTransmuterState, log *types.Log, header *types.Header) (*angleTransmuterState, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Swap"].ID, p.Abi.Events["OracleSet"].ID, p.Abi.Events["Recovered"].ID, p.Abi.Events["ReservesAdjusted"].ID:
		return nil, state.ErrInvalidLogReceived
	default:
		return nil, nil
	}
}
