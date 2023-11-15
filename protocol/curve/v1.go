package curve

import (
	"fmt"
	"math/big"
	"slices"
	"sync"

	"backend.v3/abis"
	"backend.v3/abis/generated/curve"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

var allV1Protocols sync.Map // TODO

type StaticCurveV1ProtocolFactory struct {
	protocol.BaseFactory

	protocols map[string][]protocol.Protocol
}

func NewStaticCurveV1ProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address) *StaticCurveV1ProtocolFactory {
	f := &StaticCurveV1ProtocolFactory{protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *StaticCurveV1ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

func (f *StaticCurveV1ProtocolFactory) Add(address common.Address, tokens ...token.Token) *StaticCurveV1ProtocolFactory {
	p := &curveV1Protocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(curve.CurveV1PoolABI)

	f.addProtocol(p, tokens)
	return f
}

func (f *StaticCurveV1ProtocolFactory) addProtocol(p protocol.Protocol, tokens []token.Token) {
	if _, loaded := allV1Protocols.LoadOrStore(p.Id(), p); !loaded {
		for i := 0; i < len(tokens); i++ {
			for j := i + 1; j < len(tokens); j++ {
				token0 := tokens[i]
				token1 := tokens[j]
				if token1.SortsBefore(token0) {
					token0, token1 = token1, token0
					pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
					ps, ok := f.protocols[pair]
					if !ok {
						ps = make([]protocol.Protocol, 0)
					}
					ps = append(ps, p)
					f.protocols[pair] = ps
				}
			}
		}
	}
}

type curveV1Protocol struct {
	protocol.BaseStatefulProtocol[curveV1State]

	tokens []token.Token
}

func (p *curveV1Protocol) NormalizeState(raw any, blockNumber uint64) any {
	rawArray := raw.([]any)
	s := &curveV1State{
		A:         rawArray[0].(*big.Int),
		Fee:       rawArray[1].(*big.Int),
		AdminFee:  rawArray[2].(*big.Int),
		Constants: newConstants(p.tokens),
	}
	s.Balances = make([]*big.Int, len(rawArray)-3)
	for i, v := range rawArray[3:] {
		s.Balances[i] = v.(*big.Int)
	}
	return s
}

func (p *curveV1Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address, p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("A"),
		mc.Call("fee"),
		mc.Call("admin_fee"),
	}
	for i := range p.tokens {
		calls = append(calls, mc.Call("balances", big.NewInt(int64(i))))
	}
	return calls
}

func (p *curveV1Protocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *curveV1Protocol) Compute(from token.Token, to token.Token, blockNumber uint64) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.getDy(i, j, input), gas, nil
	}
}

func (p *curveV1Protocol) processLog(s *curveV1State, log *types.Log, header *types.Header) (*curveV1State, error) {
	return nil, nil
}
