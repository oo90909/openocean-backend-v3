package woo

import (
	"math/big"
	"slices"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/woo"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type wooV2Protocol struct {
	protocol.BaseStatefulProtocol[wooV2State]

	helper common.Address

	initialized atomic.Bool
	oracle      common.Address
	quote       token.Token
	bases       *cache.LoadableSimpleCache[protocol.Protocol, []token.Token]
}

func (p *wooV2Protocol) tokens() []token.Token {
	bases, _ := p.bases.Get(p)
	return append([]token.Token{p.quote}, bases...)
}

func (p *wooV2Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &wooV2State{Paused: raws[0].(bool)}
	raws = raws[1:]
	tokens := p.tokens()
	state.Tokens = make([]wooV2Token, len(tokens))
	for i := 0; i < len(tokens); i++ {
		info := raws[i*2].([]any)
		var s woo.IWooracleV2State
		abi.ConvertType(raws[i*2+1], &s)

		state.Tokens[i].Reserve = info[0].(*big.Int)
		state.Tokens[i].FeeRate = new(big.Int).SetUint64(uint64(info[1].(uint16)))
		state.Tokens[i].P = s.Price
		state.Tokens[i].S = new(big.Int).SetUint64(s.Spread)
		state.Tokens[i].K = new(big.Int).SetUint64(s.Coeff)
		state.Tokens[i].Feasible = s.WoFeasible
		state.Tokens[i].Decimals = tokens[i].Decimals()
	}
	return state
}

func (p *wooV2Protocol) Calls() []*multicall.ContractCall {
	pool := multicall.NewContract(p.Address(), p.Abi)
	oracle := multicall.NewContract(p.oracle, abis.Get(woo.WooralceV2ABI))
	calls := []*multicall.ContractCall{pool.Call("paused")}
	for _, t := range p.tokens() {
		calls = append(calls, pool.Call("tokenInfos", t.Address()), oracle.Call("state", t.Address()))
	}
	return calls
}

func (p *wooV2Protocol) Supports(t token.Token) bool {
	if p.quote.Equals(t) {
		return true
	}
	bases, _ := p.bases.Get(p) // should always contain values after initialized
	return slices.IndexFunc(bases, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *wooV2Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Paused {
		return nil
	}

	tokens := p.tokens()
	i := slices.IndexFunc(tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := big.NewInt(180_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(i, j, input), gas, nil
	}
}

func (p *wooV2Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	singleRoute, _ := b.SingleAndDirectRoute()

	receiver := b.Request.Caller
	sendable := args.EverySiblings(func(p protocol.Protocol) bool { return p.Flags().Sendable }) // all protocols in the current part is sendable
	if singleRoute && sendable && args.Next == nil {
		receiver = b.Receiver()
		if b.Distribution().Single() {
			// last protocol in the current phase
			b.Settled()
		}
	} else if sendable && args.SingleNextReceivable() {
		receiver = args.Next[0].Address()
	}

	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	data, _ := p.Abi.Pack("swap", from.Address(), to.Address(), amount, constants.BigZero, receiver, constants.RebateAccount)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*2)
	transfer, transferBias := b.SafeTransferCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(transfer, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{transfer, call}, []*big.Int{transferBias, bias})
	}
}

func (p *wooV2Protocol) initialize() (err error) {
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
				time.Sleep(time.Hour) // auto refresh after an hour
				p.initialize()
			}()
		}
	}()

	p.Logger.Info().Msg("initialize pool")
	m := multicall.MulticallOfChain(p.ChainId())
	pool := multicall.NewContract(p.Address(), p.Abi)
	helper := multicall.NewContract(p.helper, abis.Get(woo.IntegrationHelperABI))
	calls := []*multicall.ContractCall{
		pool.Call("wooracle"),
		helper.Call("quoteToken"),
		helper.Call("allBaseTokens"),
	}

	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}

	tl := token.TokenLocatorOfChain(p.ChainId())
	if !p.initialized.Load() {
		p.oracle = raws[0].(common.Address)
		p.quote, err = tl.Locate(raws[1].(common.Address))
		if err != nil {
			return
		}
	}

	bases := make([]token.Token, 0)
	for _, raw := range raws[2].([]common.Address) {
		base, err := tl.Locate(raw)
		if err != nil {
			return err
		}
		bases = append(bases, base)
	}
	if p.bases == nil {
		p.bases = cache.NewLoadableSimpleCache[protocol.Protocol, []token.Token](nil)
	}
	p.bases.Reload(p, func(key protocol.Protocol, current []token.Token) ([]token.Token, error) {
		if len(current) == 0 {
			current = make([]token.Token, 0, len(bases))
		}
		for _, base := range bases {
			if slices.IndexFunc(current, func(t token.Token) bool { return t.Equals(base) }) < 0 {
				current = append(current, base)
			}
		}
		return current, nil
	})

	p.initialized.Store(true)
	return
}

func (p *wooV2Protocol) processLog(s *wooV2State, log *types.Log, header *types.Header) (*wooV2State, error) {
	switch log.Topics[0] {
	case p.Abi.Events["Paused"].ID:
		return &wooV2State{Paused: true, Tokens: s.Tokens}, nil
	case p.Abi.Events["Unpaused"].ID:
		return &wooV2State{Paused: false, Tokens: s.Tokens}, nil
	case p.Abi.Events["Deposit"].ID, p.Abi.Events["Withdraw"].ID, p.Abi.Events["WooSwap"].ID, p.Abi.Events["WooracleUpdated"].ID:
		return nil, state.ErrInvalidLogReceived
	default:
		return nil, nil
	}
}
