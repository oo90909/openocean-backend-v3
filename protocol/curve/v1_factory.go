package curve

import (
	"fmt"
	"strings"
	"time"

	"backend.v3/abis"
	"backend.v3/abis/generated/curve"
	"backend.v3/constants"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
)

type V1Config struct {
	PoolToken         common.Address
	Underlyings       []token.Token
	DynamicFee        bool
	CacheVirtualPrice bool
	MetaExecutor      common.Address
	Gas               uint64
	PollingBlocks     uint64
	LegacyMetaPool    bool
	Balances0         bool
	Abi               *abi.ABI
}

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

func (f *StaticCurveV1ProtocolFactory) Add(address common.Address, tokens ...token.Token) *StaticCurveV1ProtocolFactory {
	return f.AddWithPoolToken(address, tokens, address)
}

func (f *StaticCurveV1ProtocolFactory) AddWithPoolToken(address common.Address, tokens []token.Token, poolToken common.Address) *StaticCurveV1ProtocolFactory {
	return f.AddWithConfig(address, tokens, V1Config{PoolToken: poolToken})
}

func (f *StaticCurveV1ProtocolFactory) AddWithConfig(address common.Address, tokens []token.Token, config V1Config) *StaticCurveV1ProtocolFactory {
	p := f.create(address, tokens, config)
	f.add(p, p.tokens)
	return f
}

func (f *StaticCurveV1ProtocolFactory) AddNg(address common.Address, tokens ...token.Token) *StaticCurveV1ProtocolFactory {
	p := f.create(address, tokens, V1Config{
		PoolToken:     address,
		DynamicFee:    true,
		PollingBlocks: f.ChainId().BlocksInDuration(time.Minute), // TODO handle ng pool events
		Abi:           abis.Get(curve.CurveNgPoolABI),
	})
	f.add(&curveNgProtocol{p}, tokens)
	return f
}

func (f *StaticCurveV1ProtocolFactory) create(address common.Address, tokens []token.Token, config V1Config) *curveV1Protocol {
	p := &curveV1Protocol{
		metas:        set.NewSyncMapSet[common.Address](),
		config:       config,
		lastTransfer: f.ChainId().NativeAddress(),
	}
	if len(config.Underlyings) == 0 {
		p.tokens = tokens
	} else {
		p.tokens = config.Underlyings
	}
	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	// underlyings pools need more transfers notification
	p.LogSubscriberConfig.Transfers = append(tokens, config.Underlyings...)
	p.LogSubscriberConfig.Serialized = true
	p.LogSubscriberConfig.PollingBlocks = config.PollingBlocks
	if config.PoolToken == constants.ZeroAddress {
		p.EnsureBaseProtocol(f, address)
	} else {
		p.EnsureBaseProtocolWithId(f, address, config.PoolToken.Hex()) // using pool token address as protocol id
	}
	if config.Abi != nil {
		p.Abi = config.Abi
	} else {
		p.Abi = abis.Get(curve.CurveV1PoolABI)
	}
	return p
}

func (f *StaticCurveV1ProtocolFactory) add(p protocol.Protocol, tokens []token.Token) {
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
	f.Context().RegisterProtocol(p)
}

func (f *StaticCurveV1ProtocolFactory) AddMeta(address common.Address, tokens ...token.Token) *StaticCurveV1ProtocolFactory {
	return f.AddMetaWithPoolToken(address, tokens, address)
}

func (f *StaticCurveV1ProtocolFactory) AddMetaWithPoolToken(address common.Address, tokens []token.Token, poolToken common.Address) *StaticCurveV1ProtocolFactory {
	return f.AddMetaWithConfig(address, tokens, V1Config{PoolToken: poolToken})
}

func (f *StaticCurveV1ProtocolFactory) AddMetaWithConfig(address common.Address, tokens []token.Token, config V1Config) *StaticCurveV1ProtocolFactory {
	p, base, metaTokens := f.createMeta(address, tokens, config)
	f.addMeta(p, base, metaTokens)
	return f
}

func (f *StaticCurveV1ProtocolFactory) AddMetaNg(address common.Address, tokens ...token.Token) *StaticCurveV1ProtocolFactory {
	p, base, metaTokens := f.createMeta(address, tokens, V1Config{
		PoolToken:     address,
		DynamicFee:    true,
		PollingBlocks: f.ChainId().BlocksInDuration(time.Minute), // TODO handle ng pool events
		Abi:           abis.Get(curve.CurveMetaNgPoolABI),
	})
	f.addMeta(&curveMetaNgProtocol{p}, base, metaTokens)
	return f
}

func (f *StaticCurveV1ProtocolFactory) createMeta(address common.Address, tokens []token.Token, config V1Config) (*curveV1MetaProtocol, *curveV1Protocol, []token.Token) {
	pool, baseIndex, metaTokens, ok := basePoolAndTokens(f.Context(), tokens)
	if !ok {
		panic(fmt.Errorf("must register base pool of %s first", address))
	}
	base := basePool(pool)

	p := &curveV1MetaProtocol{backend: pool, base: base}
	p.config = config
	p.metaTokens = append(tokens[:baseIndex], p.base.tokens...)
	p.metaTokens = append(p.metaTokens, tokens[baseIndex+1:]...)
	p.tokens = tokens
	p.lastTransfer = f.ChainId().NativeAddress()

	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.EnsureBaseProtocol(f, address)
	p.LogSubscriberConfig.Serialized = true
	p.LogSubscriberConfig.ShardingFunc = func() int { return int(p.base.Address().Big().Int64()) }
	p.LogSubscriberConfig.Transfers = p.tokens
	if config.PollingBlocks > 0 {
		p.LogSubscriberConfig.PollingBlocks = config.PollingBlocks
	} else {
		p.LogSubscriberConfig.PollingBlocks = base.config.PollingBlocks
	}
	if config.Abi != nil {
		p.Abi = config.Abi
	} else {
		p.Abi = abis.Get(curve.CurveV1MetaPoolABI)
	}
	return p, base, metaTokens
}

func (f *StaticCurveV1ProtocolFactory) addMeta(p protocol.Protocol, base *curveV1Protocol, tokens []token.Token) {
	for i := range tokens {
		for j := range base.tokens {
			token0 := tokens[i]
			token1 := base.tokens[j]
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
	base.metas.Add(p.Address())
}

func basePoolAndTokens(ctx protocol.Context, tokens []token.Token) (pool protocol.Protocol, baseIndex int, metaTokens []token.Token, ok bool) {
	metaTokens = make([]token.Token, 0)
	for i, t := range tokens {
		if p, exist := ctx.GetProtocol(t.Hex()); exist {
			pool, ok = p, exist
			baseIndex = i
		} else {
			metaTokens = append(metaTokens, t)
		}
	}
	return
}

func basePool(pool protocol.Protocol) *curveV1Protocol {
	if base, ok := pool.(*curveNgProtocol); ok {
		return base.curveV1Protocol
	} else if base, ok := pool.(*curveV1Protocol); ok {
		return base
	}
	panic("invalid base pool")
}
