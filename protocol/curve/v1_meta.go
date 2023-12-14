package curve

import (
	"fmt"
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/curve"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

func (f *StaticCurveV1ProtocolFactory) AddMeta(address common.Address, t token.Token, base common.Address) *StaticCurveV1ProtocolFactory {
	return f.AddMetaWithPoolToken(address, t, base, address)
}

func (f *StaticCurveV1ProtocolFactory) AddMetaWithPoolToken(address common.Address, t token.Token, base common.Address, poolToken common.Address) *StaticCurveV1ProtocolFactory {
	return f.AddMetaWithConfig(address, t, base, V1Config{PoolToken: poolToken})
}

func (f *StaticCurveV1ProtocolFactory) AddMetaWithConfig(address common.Address, t token.Token, base common.Address, config V1Config) *StaticCurveV1ProtocolFactory {
	p := f.createMeta(address, t, base)
	p.config = &config
	f.addMeta(p, t)
	return f
}

func (f *StaticCurveV1ProtocolFactory) createMeta(address common.Address, t token.Token, base common.Address) *curveV1MetaProtocol {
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
	p.lastTransfer = f.ChainId().NativeAddress()

	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.LogSubscriberConfig.Serialized = true
	p.LogSubscriberConfig.ShardingFunc = func() int { return int(p.base.Address().Big().Int64()) }
	p.LogSubscriberConfig.Transfers = p.tokens

	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(curve.CurveV1MetaPoolABI)
	return p
}

func (f *StaticCurveV1ProtocolFactory) addMeta(p *curveV1MetaProtocol, t token.Token) {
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
	p.base.metas.Add(p.Address())
}

type curveV1MetaProtocol struct {
	curveV1Protocol

	base       *curveV1Protocol
	metaTokens []token.Token

	// this will only be accessed in processLog(), so no lock is required
	baseState *curveV1State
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
		mc := multicall.NewContract(p.Address(), p.Abi)
		calls = append(calls, mc.Call("base_virtual_price"), mc.Call("base_cache_updated"))
	}
	return calls
}

func (p *curveV1MetaProtocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *curveV1MetaProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	base := p.base.State(blockNumber)
	state := p.State(blockNumber)
	if base == nil || state == nil {
		return nil
	}

	i := slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.metaTokens, func(v token.Token) bool { return v.Equals(to) })
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		dy, _ := state.getDyUnderlying(base, i, j, input, nil)
		return dy, gas, nil
	}
}

func (p *curveV1MetaProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	i := slices.IndexFunc(p.metaTokens, func(t token.Token) bool { return t.Equals(from) })
	j := slices.IndexFunc(p.metaTokens, func(t token.Token) bool { return t.Equals(to) })
	data, _ := p.Abi.Pack("exchange_underlying", big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero)
	call := b.BuildCallWithTarget(data, p.Address())
	bias := big.NewInt(4 + 32 + 32)

	approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
	if b.FirstInRoute {
		b.Append(approve, call)
	} else {
		b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
	}
}

func (p *curveV1MetaProtocol) processLog(s *curveV1State, log *types.Log, header *types.Header) (*curveV1State, error) {
	if log.Address != p.Address() {
		// token transfer logs
		if ok, from, _ := state.UnpackTokenTransfer(log); ok && from == p.Address() {
			p.lastTransfer = log.Address
		}
		return nil, nil
	}

	if log.Topics[0] == p.Abi.Events["NewFee"].ID {
		event := new(curve.CurveV1MetaPoolNewFee)
		if err := state.Unpack(event, "NewFee", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaNewFee(event)
	}

	base := p.baseState
	if base == nil {
		base = p.base.State(log.BlockNumber)
	}

	if log.Topics[0] == p.Abi.Events["AddLiquidity"].ID {
		event := new(curve.CurveV1MetaPoolAddLiquidity)
		if err := state.Unpack(event, "AddLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaAddLiquidity(event, base, header)
	}

	if log.Topics[0] == p.Abi.Events["RemoveLiquidity"].ID {
		event := new(curve.CurveV1MetaPoolRemoveLiquidity)
		if err := state.Unpack(event, "RemoveLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaRemoveLiquidity(event)
	}

	if log.Topics[0] == p.Abi.Events["RemoveLiquidityImbalance"].ID {
		event := new(curve.CurveV1MetaPoolRemoveLiquidityImbalance)
		if err := state.Unpack(event, "RemoveLiquidityImbalance", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaRemoveLiquidityImbalance(event, base, header)
	}

	if log.Topics[0] == p.Abi.Events["RemoveLiquidityOne"].ID {
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == p.lastTransfer })
		if i < 0 {
			// TODO logging error
			return nil, nil
		}
		defer func() {
			p.lastTransfer = p.Factory().ChainId().NativeAddress()
		}()
		event := new(curve.CurveV1MetaPoolRemoveLiquidityOne)
		if err := state.Unpack(event, "RemoveLiquidityOne", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaRemoveLiquidityOne(event, i, base, header)
	}

	if log.Topics[0] == p.Abi.Events["TokenExchange"].ID {
		event := new(curve.CurveV1MetaPoolTokenExchange)
		if err := state.Unpack(event, "TokenExchange", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onMetaTokenExchange(event, base, header)
	}

	if log.Topics[0] == p.Abi.Events["TokenExchangeUnderlying"].ID {
		event := new(curve.CurveV1MetaPoolTokenExchangeUnderlying)
		if err := state.Unpack(event, "TokenExchangeUnderlying", p.Abi, log); err != nil {
			return nil, err
		}
		defer func() { p.baseState = nil }()
		return s.onMetaTokenExchangeUnderlying(event, base, header)
	}

	return nil, nil
}
