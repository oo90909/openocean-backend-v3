package curve

import (
	"fmt"
	"math/big"
	"strings"

	"backend.v3/abis"
	"backend.v3/abis/generated/curve"
	"backend.v3/constants"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

var (
	curveV2PoolAbi = abis.Get(curve.CurveV2PoolABI)
)

type V2Config struct {
	PoolToken    common.Address // lp token address
	MetaExecutor common.Address
	Gas          uint64
	Constants    *V2ConstantsConfig
}

type V2ConstantsConfig struct {
	MaxA     *big.Int
	MaxGamma *big.Int
}

type StaticCurveV2ProtocolFactory struct {
	protocol.BaseFactory

	abi       *abi.ABI
	protocols map[string][]protocol.Protocol
}

// TODO support dynamic adding pools
func NewStaticCurveV2ProtocolFactory(ctx protocol.Context, name name.ProtocolName, address common.Address) *StaticCurveV2ProtocolFactory {
	f := &StaticCurveV2ProtocolFactory{abi: curveV2PoolAbi, protocols: make(map[string][]protocol.Protocol)}
	f.EnsureBaseFactory(ctx, address, name)
	return f
}

func (f *StaticCurveV2ProtocolFactory) GetProtocols(from token.Token, to token.Token) []protocol.Protocol {
	if from.Equals(to) {
		return nil
	}
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
	return f.protocols[pair]
}

func (f *StaticCurveV2ProtocolFactory) Add(address common.Address, tokens []token.Token) *StaticCurveV2ProtocolFactory {
	p := f.create(address, tokens)
	f.add(p, tokens)
	return f
}

func (f *StaticCurveV2ProtocolFactory) AddWithConfig(address common.Address, tokens []token.Token, config V2Config) *StaticCurveV2ProtocolFactory {
	p := f.create(address, tokens)
	p.config = config
	f.add(p, tokens)
	return f
}

func (f *StaticCurveV2ProtocolFactory) create(address common.Address, tokens []token.Token) *curveV2Protocol {
	p := &curveV2Protocol{tokens: tokens}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.Abi = f.abi
	return p
}

func (f *StaticCurveV2ProtocolFactory) add(p *curveV2Protocol, tokens []token.Token) {
	for i := 0; i < len(tokens); i++ {
		for j := i + 1; j < len(tokens); j++ {
			token0 := tokens[i]
			token1 := tokens[j]
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
			ps, ok := f.protocols[pair]
			if !ok {
				ps = make([]protocol.Protocol, 0)
			}
			ps = append(ps, p)
			f.protocols[pair] = ps
		}
	}
}

func (f *StaticCurveV2ProtocolFactory) AddMeta(address common.Address, tokens []token.Token) *StaticCurveV2ProtocolFactory {
	p, metaTokens := f.createMeta(address, tokens)
	f.addMeta(p, metaTokens)
	return f
}

func (f *StaticCurveV2ProtocolFactory) AddMetaWithConfig(address common.Address, tokens []token.Token, config V2Config) *StaticCurveV2ProtocolFactory {
	p, metaTokens := f.createMeta(address, tokens)
	p.config = config
	f.addMeta(p, metaTokens)
	return f
}

func (f *StaticCurveV2ProtocolFactory) createMeta(address common.Address, tokens []token.Token) (*curveV2MetaProtocol, []token.Token) {
	pool, baseIndex, metaTokens, ok := basePoolAndTokens(f.Context(), tokens)
	if !ok {
		panic(fmt.Errorf("must register base pool of %s first", address))
	}
	base := basePool(pool)

	p := &curveV2MetaProtocol{backend: pool, base: base, baseIndex: baseIndex}
	p.metaTokens = append(make([]token.Token, 0, len(base.tokens)+len(metaTokens)), tokens[:baseIndex]...)
	p.metaTokens = append(p.metaTokens, p.base.tokens...)
	p.metaTokens = append(p.metaTokens, tokens[baseIndex+1:]...)
	p.tokens = tokens

	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.LogSubscriberConfig.PollingBlocks = base.config.PollingBlocks

	p.EnsureBaseProtocol(f, address)
	p.Abi = f.abi // TODO specialized protocols
	return p, metaTokens
}

func (f *StaticCurveV2ProtocolFactory) addMeta(p *curveV2MetaProtocol, tokens []token.Token) {
	for i := range tokens {
		for j := range p.base.tokens {
			token0 := tokens[i]
			token1 := p.base.tokens[j]
			if token1.SortsBefore(token0) {
				token0, token1 = token1, token0
			}
			pair := strings.Join([]string{token0.Hex(), token1.Hex()}, constants.PairSep)
			ps, ok := f.protocols[pair]
			if !ok {
				ps = make([]protocol.Protocol, 0)
			}
			ps = append(ps, p)
			f.protocols[pair] = ps
		}
	}
	p.base.metas.Add(p.Address())
}
