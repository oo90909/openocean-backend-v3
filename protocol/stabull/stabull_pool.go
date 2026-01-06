package stabull

import (
	"math/big"
	"slices"
	"sync/atomic"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/stabull"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/cache"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
)

type stabullProtocol struct {
	protocol.BaseStatefulProtocol[stabullState]

	assimilatorFactory common.Address

	initialized atomic.Bool

	quote        token.Token
	bases        []token.Token
	assimilators *cache.LoadableSimpleCache[protocol.Protocol, []common.Address]
	pools        *cache.LoadableSimpleCache[protocol.Protocol, []common.Address]
}

func (p *stabullProtocol) tokens() []token.Token {
	return append([]token.Token{p.quote}, p.bases...)
}

func (p *stabullProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &stabullState{}
	tokens := p.tokens()
	state.Tokens = make([]stabullToken, len(tokens))
	for i := range tokens {

		if i > 0 {
			state.Tokens[i].Rate = raws[i*5-3].(*big.Int)
			state.Tokens[i].OracleDecimals = uint8(raws[i*5-2].(*big.Int).Uint64())
			state.Tokens[i].TokenDecimals = tokens[i].Decimals()
			cc := raws[i*5-1].([]any)
			state.Tokens[i].Curve = curve{
				Alpha:   cc[0].(*big.Int),
				Beta:    cc[1].(*big.Int),
				Delta:   cc[2].(*big.Int),
				Epsilon: cc[3].(*big.Int),
				Lambda:  cc[4].(*big.Int),
			}
			state.Tokens[i].Balances = []*big.Int{raws[i*5].(*big.Int), raws[i*5+1].(*big.Int)}
		} else {
			state.Tokens[i].Rate = raws[i].(*big.Int)
			state.Tokens[i].OracleDecimals = uint8(raws[i+1].(*big.Int).Uint64())
			state.Tokens[i].TokenDecimals = tokens[i].Decimals()
		}
	}
	return state
}

func (p *stabullProtocol) Calls() []*multicall.ContractCall {
	assimilators, _ := p.assimilators.Get(p)
	pools, _ := p.pools.Get(p)

	calls := []*multicall.ContractCall{}
	for i, t := range p.tokens() {
		assimilatorC := multicall.NewContract(assimilators[i], abis.Get(stabull.StabullAssimilatorABI))
		calls = append(calls,
			assimilatorC.Call("getRate"),
			assimilatorC.Call("oracleDecimals"),
		)

		if i > 0 {
			poolAddress := pools[i-1]
			poolC := multicall.NewContract(poolAddress, p.Abi)
			calls = append(calls,
				poolC.Call("curve"),
				multicall.NewContract(t.Address(), abis.Erc20Abi).Call("balanceOf", poolAddress),
				multicall.NewContract(p.tokens()[0].Address(), abis.Erc20Abi).Call("balanceOf", poolAddress),
			)
		}
	}
	return calls
}

func (p *stabullProtocol) Supports(t token.Token) bool {
	if p.quote.Equals(t) {
		return true
	}
	return slices.IndexFunc(p.bases, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *stabullProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	tokens := p.tokens()
	if state == nil || len(state.Tokens) != len(tokens) {
		return nil
	}
	i := slices.IndexFunc(tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := gasstation.GetOrDefault(p, 350_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(i, j, input), gas, nil
	}
}

func (p *stabullProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	pools, _ := p.pools.Get(p)
	var t token.Token
	if from.Equals(p.quote) {
		t = to
	} else {
		t = from
	}
	index := slices.IndexFunc(p.tokens(), func(v token.Token) bool { return v.Equals(t) })
	pool := pools[index-1]
	data, _ := p.Abi.Pack("originSwap",
		from.Address(),
		to.Address(),
		amount,
		constants.BigZero,
		big.NewInt(int64(time.Now().Add(120*time.Second).Unix())),
	)
	call := b.BuildCallWithTarget(data, pool)
	bias := big.NewInt(4 + 32*2)
	approve, approveBias := b.SafeApproveCall(from, pool, amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *stabullProtocol) initialize() (err error) {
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
				time.Sleep(protocol.AdaptiveInterval(10 * time.Hour)) // auto refresh after  hour
				p.initialize()
			}()
		}
	}()

	p.Logger.Info().Msg("initialize pools assimilators")
	m := multicall.MulticallOfChain(p.ChainId())
	curveFactory := multicall.NewContract(p.Address(), abis.Get(stabull.StabullCurveFactoryABI))
	assimilatorFactory := multicall.NewContract(p.assimilatorFactory, abis.Get(stabull.StabullAssimilatorFactoryABI))
	var calls []*multicall.ContractCall
	for i, t := range p.tokens() {
		calls = append(calls,
			assimilatorFactory.Call("getAssimilator", t.Address()),
		)
		if i > 0 {
			calls = append(calls,
				curveFactory.Call("getCurve", t.Address(), p.tokens()[0].Address()),
			)
		}
	}
	ctx, cancel := config.RpcContext()
	defer cancel()
	_, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	assimilators := make([]common.Address, len(p.tokens()))
	pools := make([]common.Address, len(p.tokens())-1)
	for i := 0; i < len(p.tokens()); i++ {
		if i > 0 {
			assimilators[i] = raws[i*2-1].(common.Address)
			pools[i-1] = raws[i*2].(common.Address)
		} else {
			assimilators[i] = raws[i].(common.Address)
		}

	}
	if p.assimilators == nil || p.pools == nil {
		p.assimilators = cache.NewLoadableSimpleCache[protocol.Protocol, []common.Address](nil)
		p.pools = cache.NewLoadableSimpleCache[protocol.Protocol, []common.Address](nil)
	}
	p.assimilators.Reload(p, func(key protocol.Protocol, current []common.Address) ([]common.Address, error) {
		if len(current) == 0 {
			current = make([]common.Address, 0, len(assimilators))
		}
		for _, assimilator := range assimilators {
			if slices.IndexFunc(current, func(t common.Address) bool { return t == assimilator }) < 0 {
				current = append(current, assimilator)
			}
		}
		return current, nil
	})
	p.pools.Reload(p, func(key protocol.Protocol, current []common.Address) ([]common.Address, error) {
		if len(current) == 0 {
			current = make([]common.Address, 0, len(pools))
		}
		for _, pool := range pools {
			if slices.IndexFunc(current, func(t common.Address) bool { return t == pool }) < 0 {
				current = append(current, pool)
			}
		}
		return current, nil
	})

	p.initialized.Store(true)
	return
}

// func (p *stabullProtocol) processLog(s *stabullState, log *types.Log, header *types.Header) (*stabullState, error) {
// 	if log.Topics[0] == p.Abi.Events["NewCurve"].ID {
// 		event := new(stabull.StabullCurveFactoryNewCurve)
// 		if err := state.Unpack(event, "NewCurve", p.Abi, log); err != nil {
// 			return nil, err
// 		}
// 		p.addBaseToken(event.Curve)
// 		return nil, nil
// 	}
// 	return nil, nil
// }

// func (p *stabullProtocol) addBaseToken(pool common.Address) {
// 	p.Logger.Info().Msg("init new curve")
// 	m := multicall.MulticallOfChain(p.ChainId())
// 	curve := multicall.NewContract(pool, abis.Get(stabull.StabullCurveABI))
// 	calls := []*multicall.ContractCall{
// 		curve.Call("reserves", 0),
// 		curve.Call("reserves", 1),
// 	}
// 	ctx, cancel := config.RpcContext()
// 	defer cancel()
// 	_, raws, err := m.Aggregate(ctx, calls...)
// 	if err != nil {
// 		return
// 	}
// 	base := raws[0].(common.Address)
// 	quote := raws[1].(common.Address)
// 	if quote == p.quote.Address() {
// 		calls = []*multicall.ContractCall{
// 			curve.Call("assimilator", base),
// 		}
// 		ctx, cancel := config.RpcContext()
// 		defer cancel()
// 		_, raws, err = m.Aggregate(ctx, calls...)
// 		if err != nil {
// 			return
// 		}
// 		tl := token.TokenLocatorOfChain(p.ChainId())
// 		baseToken, err := tl.Locate(base)
// 		if err != nil {
// 			return
// 		}
// 		p.bases = append(p.bases, baseToken)
// 		baseAssimilator := raws[0].(common.Address)
// 		p.assimilators.Set(p, []common.Address{baseAssimilator})
// 		p.pools.Set(p, []common.Address{pool})
// 	}
// }
