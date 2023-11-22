package curve

import (
	"fmt"
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/curve"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func (f *StaticCurveV1ProtocolFactory) AddMeta(address common.Address, t token.Token, base common.Address) *StaticCurveV1ProtocolFactory {
	b, ok := f.Context().GetProtocol(base.Hex())
	if !ok {
		panic(fmt.Errorf("must register base pool %s first", base))
	}
	if b.(*curveV1Protocol).poolToken() == constants.ZeroAddress {
		panic(fmt.Errorf("must provide pool token address for base pool %s", base))
	}
	p := &curveV1MetaProtocol{base: b.(*curveV1Protocol)}
	p.metaTokens = append([]token.Token{t}, p.base.tokens...)
	p.tokens = []token.Token{t, token.NewPartialToken(f.ChainId(), p.base.poolToken(), 18)}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.ShardingFunc = func() int { return int(p.base.Address.Big().Int64()) }
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(curve.CurveV1MetaPoolABI)

	f.addMetaProtocol(p, t)
	return f
}

func (f *StaticCurveV1ProtocolFactory) AddMetaWithConfig(address common.Address, t token.Token, base common.Address, config CurveV1Config) *StaticCurveV1ProtocolFactory {
	b, ok := f.Context().GetProtocol(base.Hex())
	if !ok {
		panic(fmt.Errorf("must register base pool %s first", base))
	}
	if b.(*curveV1Protocol).poolToken() == constants.ZeroAddress {
		panic(fmt.Errorf("must provide pool token address for base pool %s", base))
	}
	p := &curveV1MetaProtocol{base: b.(*curveV1Protocol)}
	p.metaTokens = append([]token.Token{t}, p.base.tokens...)
	p.tokens = []token.Token{t, token.NewPartialToken(f.ChainId(), p.base.poolToken(), 18)}
	p.config = config
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.ShardingFunc = func() int { return int(p.base.Address.Big().Int64()) }
	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(curve.CurveV1MetaPoolABI)

	f.addMetaProtocol(p, t)
	return f
}

func (f *StaticCurveV1ProtocolFactory) addMetaProtocol(p *curveV1MetaProtocol, t token.Token) {
	for i := range p.base.tokens {
		token0 := t
		token1 := p.base.tokens[i]
		if token1.SortsBefore(token0) {
			token0, token1 = token1, token0
		}
		pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
		ps, ok := f.protocols[pair]
		if !ok {
			ps = make([]protocol.Protocol, 0)
		}
		ps = append(ps, p)
		f.protocols[pair] = ps
	}
}

type curveV1MetaProtocol struct {
	curveV1Protocol

	base       *curveV1Protocol
	metaTokens []token.Token
}

func (p *curveV1MetaProtocol) Backends() []protocol.Protocol {
	return []protocol.Protocol{p.base}
}

func (p *curveV1MetaProtocol) NormalizeState(raw any, blockNumber uint64) any {
	s := p.curveV1Protocol.NormalizeState(raw, blockNumber).(*curveV1State)
	if p.config.CacheVirtualPrice {
		rawArray := raw.([]any)
		rawArray = rawArray[len(rawArray)-2:] // slice to the last two fields
		s.BaseVirtualPrice = rawArray[0].(*big.Int)
		s.BaseCacheUpdated = rawArray[1].(*big.Int)
	}
	return s
}

func (p *curveV1MetaProtocol) Calls() []*multicall.ContractCall {
	calls := p.curveV1Protocol.Calls()
	if p.config.CacheVirtualPrice {
		mc := multicall.NewContract(p.Address, p.Abi)
		calls = append(calls, mc.Call("base_virtual_price"), mc.Call("base_cache_updated"))
	}
	return calls
}

func (p *curveV1MetaProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *curveV1MetaProtocol) Compute(from token.Token, to token.Token, blockNumber uint64) distribution.Compute {
	base := p.base.State(blockNumber)
	state := p.State(blockNumber)
	if base == nil || state == nil {
		return nil
	}

	i := slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(to) })
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		dy, _ := state.getDyUnderlying(base, i, j, input)
		return dy, gas, nil
	}
}

func (p *curveV1MetaProtocol) processLog(s *curveV1State, log *types.Log, header *types.Header) (*curveV1State, error) {
	return p.curveV1Protocol.processLog(s, log, header)
}
