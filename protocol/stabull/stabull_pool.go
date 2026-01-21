package stabull

import (
	"math/big"
	"slices"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/stabull"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/common"
)

type stabullProtocol struct {
	protocol.BaseStatefulProtocol[stabullState]

	quote        token.Token
	base         token.Token
	assimilators []common.Address
}

func (p *stabullProtocol) tokens() []token.Token {
	return []token.Token{p.base, p.quote}
}

func (p *stabullProtocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	state := &stabullState{}
	tokens := p.tokens()
	state.Tokens = make([]*stabullToken, len(tokens))
	for i := range tokens {
		if i == 0 {
			cc := raws[i+2].([]any)
			state.Tokens[i] = &stabullToken{
				Rate:           raws[i].(*big.Int),
				OracleDecimals: uint8(raws[i+1].(*big.Int).Uint64()),
				TokenDecimals:  tokens[i].Decimals(),
				Curve: curve{
					Alpha:   cc[0].(*big.Int),
					Beta:    cc[1].(*big.Int),
					Delta:   cc[2].(*big.Int),
					Epsilon: cc[3].(*big.Int),
					Lambda:  cc[4].(*big.Int),
				},
				Balances:  []*big.Int{raws[i+3].(*big.Int), raws[i+4].(*big.Int)},
				Frozen:    raws[len(raws)-2].(bool),
				Emergency: raws[len(raws)-1].(bool),
			}
		} else {
			state.Tokens[i] = &stabullToken{
				Rate:           raws[i+4].(*big.Int),
				OracleDecimals: uint8(raws[i+5].(*big.Int).Uint64()),
				TokenDecimals:  tokens[i].Decimals(),
			}
		}
	}
	return state
}

func (p *stabullProtocol) Calls() []*multicall.ContractCall {
	calls := []*multicall.ContractCall{}
	poolC := multicall.NewContract(p.Address(), p.Abi)
	for i, t := range p.tokens() {
		assimilatorC := multicall.NewContract(p.assimilators[i], abis.Get(stabull.StabullAssimilatorABI))
		calls = append(calls,
			assimilatorC.Call("getRate"),
			assimilatorC.Call("oracleDecimals"),
		)
		if i == 0 {
			calls = append(calls,
				poolC.Call("curve"),
				multicall.NewContract(t.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
				multicall.NewContract(p.quote.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
			)
		}
	}
	calls = append(calls,
		poolC.Call("frozen"),
		poolC.Call("emergency"),
	)
	return calls
}

func (p *stabullProtocol) Supports(t token.Token) bool {
	if p.quote.Equals(t) || p.base.Equals(t) {
		return true
	}
	return false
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
	data, _ := p.Abi.Pack("originSwap",
		from.Address(),
		to.Address(),
		amount,
		constants.BigZero,
		big.NewInt(int64(time.Now().Add(120*time.Second).Unix())),
	)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32*2)
	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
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
