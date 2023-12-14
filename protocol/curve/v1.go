package curve

import (
	"fmt"
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/curve"
	"backend.v3/abis/generated/erc20"
	"backend.v3/abis/generated/openocean"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/pkg/set"
	"backend.v3/protocol"
	"backend.v3/protocol/name"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

type V1Config struct {
	PoolToken         common.Address
	Native            bool
	Underlying        bool
	DynamicFee        bool
	CacheVirtualPrice bool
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
	token0, token1 := from, to
	if to.SortsBefore(from) {
		token0, token1 = token1, token0
	}
	pair := fmt.Sprintf("%s%s%s", token0.Address(), constants.PairSep, token1.Address())
	return f.protocols[pair]
}

func (f *StaticCurveV1ProtocolFactory) Add(address common.Address, tokens []token.Token) *StaticCurveV1ProtocolFactory {
	return f.AddWithPoolToken(address, tokens, address)
}

func (f *StaticCurveV1ProtocolFactory) AddWithPoolToken(address common.Address, tokens []token.Token, poolToken common.Address) *StaticCurveV1ProtocolFactory {
	return f.AddWithConfig(address, tokens, V1Config{PoolToken: poolToken})
}

func (f *StaticCurveV1ProtocolFactory) AddWithConfig(address common.Address, tokens []token.Token, config V1Config) *StaticCurveV1ProtocolFactory {
	p := f.create(address, tokens)
	p.config = &config
	f.add(p, tokens)
	return f
}

func (f *StaticCurveV1ProtocolFactory) create(address common.Address, tokens []token.Token) *curveV1Protocol {
	p := &curveV1Protocol{tokens: tokens, metas: set.NewSyncMapSet[common.Address](), lastTransfer: f.ChainId().NativeAddress()}

	p.EnsureStatefulLogSubscriber(f.Context(), []common.Address{address}, p.processLog)
	p.LogSubscriberConfig.Serialized = true
	p.LogSubscriberConfig.Transfers = tokens

	p.EnsureBaseProtocol(f, address)
	p.Abi = abis.Get(curve.CurveV1PoolABI)
	return p
}

func (f *StaticCurveV1ProtocolFactory) add(p *curveV1Protocol, tokens []token.Token) {
	for i := 0; i < len(tokens); i++ {
		for j := i + 1; j < len(tokens); j++ {
			token0 := tokens[i]
			token1 := tokens[j]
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
	f.Context().RegisterProtocol(p)
}

type curveV1Protocol struct {
	protocol.BaseStatefulProtocol[curveV1State]

	tokens []token.Token
	metas  set.Set[common.Address]
	config *V1Config

	// this will only be accessed in processLog(), so no lock is required
	lastTransfer common.Address
}

func (p *curveV1Protocol) NormalizeState(raw any, blockNumber uint64) any {
	rawArray := raw.([]any)
	s := &curveV1State{
		A:         rawArray[0].(*big.Int),
		Fee:       rawArray[1].(*big.Int),
		AdminFee:  rawArray[2].(*big.Int),
		Constants: newConstants(p.tokens),
	}

	bias := 3
	if p.poolToken() != constants.ZeroAddress {
		s.TotalSupply = rawArray[bias].(*big.Int)
		bias++
	}

	s.Balances = make([]*big.Int, len(p.tokens))
	for i, v := range rawArray[bias : bias+len(p.tokens)] {
		s.Balances[i] = v.(*big.Int)
	}

	if p.poolToken() != constants.ZeroAddress {
		s.VirtualPrice = s.virtualPrice() // precompute and cache the virtual price, requires balances
	}

	if p.config.DynamicFee {
		s.OffpegFeeMultiplier = rawArray[bias+len(p.tokens)].(*big.Int)
	}
	return s
}

func (p *curveV1Protocol) Calls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	calls := []*multicall.ContractCall{
		mc.Call("A"),
		mc.Call("fee"),
		mc.Call("admin_fee"),
	}

	if p.poolToken() != constants.ZeroAddress {
		erc := multicall.NewContract(p.poolToken(), abis.Get(erc20.ERC20ABI))
		calls = append(calls, erc.Call("totalSupply"))
	}

	for i := range p.tokens {
		calls = append(calls, mc.Call("balances", big.NewInt(int64(i))))
	}

	if p.config.DynamicFee {
		calls = append(calls, mc.Call("offpeg_fee_multiplier"))
	}
	return calls
}

func (p *curveV1Protocol) Supports(t token.Token) bool {
	return slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(t) }) >= 0
}

func (p *curveV1Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}

	i := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Equals(to) })
	gas := big.NewInt(140_000) // TODO

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		dy, _ := state.getDy(i, j, input)
		return dy, gas, nil
	}
}

func (p *curveV1Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(from) })
	j := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Equals(to) })
	method := "exchange"
	if p.config.Native {
		method = "exchange0"
	}
	data, _ := p.Abi.Pack(method, big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero)

	value := constants.BigZero
	if p.config.Native {
		value = amount
	}
	call := b.BuildCallWithTargetAndValue(data, p.Address(), value)
	bias := big.NewInt(4 + 32 + 32)

	if from.Native() {
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCall(from, call, bias)
		}
	} else {
		approve, approveBias := b.SafeApproveCall(from, p.Address(), amount)
		if b.FirstInRoute {
			b.Append(approve, call)
		} else {
			b.MultiDistributionCall(from, []openocean.IOpenOceanCallerCallDescription{approve, call}, []*big.Int{approveBias, bias})
		}
	}
}

func (p *curveV1Protocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		state.(*curveV1State).Constants = newConstants(p.tokens)
	}
	return state, blockNumber, err
}

func (p *curveV1Protocol) poolToken() common.Address {
	return p.config.PoolToken
}

func (p *curveV1Protocol) processLog(s *curveV1State, log *types.Log, header *types.Header) (*curveV1State, error) {
	if log.Address != p.Address() {
		// token transfer logs
		if ok, from, _ := state.UnpackTokenTransfer(log); ok && from == p.Address() {
			p.lastTransfer = log.Address
		}
		return nil, nil
	}

	if log.Topics[0] == p.Abi.Events["NewParameters"].ID {
		event := new(curve.CurveV1PoolNewParameters)
		if err := state.Unpack(event, "NewParameters", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onNewParameters(event)
	}

	if log.Topics[0] == p.Abi.Events["NewFee"].ID {
		event := new(curve.CurveV1PoolNewFee)
		if err := state.Unpack(event, "NewFee", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onNewFee(event)
	}
	if log.Topics[0] == p.Abi.Events["NewFee0"].ID {
		event := new(curve.CurveV1PoolNewFee0)
		if err := state.Unpack(event, "NewFee0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onNewFee0(event)
	}

	if log.Topics[0] == p.Abi.Events["AddLiquidity"].ID {
		event := new(curve.CurveV1PoolAddLiquidity)
		if err := state.Unpack(event, "AddLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		return s.onAddLiquidity(event)
	}
	if log.Topics[0] == p.Abi.Events["AddLiquidity0"].ID {
		event := new(curve.CurveV1PoolAddLiquidity0)
		if err := state.Unpack(event, "AddLiquidity0", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		return s.onAddLiquidity0(event)
	}
	if log.Topics[0] == p.Abi.Events["AddLiquidity1"].ID {
		event := new(curve.CurveV1PoolAddLiquidity1)
		if err := state.Unpack(event, "AddLiquidity1", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		return s.onAddLiquidity1(event)
	}

	if log.Topics[0] == p.Abi.Events["RemoveLiquidity"].ID {
		event := new(curve.CurveV1PoolRemoveLiquidity)
		if err := state.Unpack(event, "RemoveLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidity(event)
	}
	if log.Topics[0] == p.Abi.Events["RemoveLiquidity0"].ID {
		event := new(curve.CurveV1PoolRemoveLiquidity0)
		if err := state.Unpack(event, "RemoveLiquidity0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidity0(event)
	}
	if log.Topics[0] == p.Abi.Events["RemoveLiquidity1"].ID {
		event := new(curve.CurveV1PoolRemoveLiquidity1)
		if err := state.Unpack(event, "RemoveLiquidity1", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidity1(event)
	}

	if log.Topics[0] == p.Abi.Events["RemoveLiquidityImbalance"].ID {
		event := new(curve.CurveV1PoolRemoveLiquidityImbalance)
		if err := state.Unpack(event, "RemoveLiquidityImbalance", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidityImbalance(event)
	}
	if log.Topics[0] == p.Abi.Events["RemoveLiquidityImbalance0"].ID {
		event := new(curve.CurveV1PoolRemoveLiquidityImbalance0)
		if err := state.Unpack(event, "RemoveLiquidityImbalance0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidityImbalance0(event)
	}
	if log.Topics[0] == p.Abi.Events["RemoveLiquidityImbalance1"].ID {
		event := new(curve.CurveV1PoolRemoveLiquidityImbalance1)
		if err := state.Unpack(event, "RemoveLiquidityImbalance1", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidityImbalance1(event)
	}

	if log.Topics[0] == p.Abi.Events["RemoveLiquidityOne"].ID {
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == p.lastTransfer })
		if i < 0 {
			// TODO logging error
			return nil, nil
		}
		event := new(curve.CurveV1PoolRemoveLiquidityOne)
		if err := state.Unpack(event, "RemoveLiquidityOne", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		defer func() {
			p.lastTransfer = p.Factory().ChainId().NativeAddress()
		}()
		return s.onRemoveLiquidityOne(event, i)
	}

	if log.Topics[0] == p.Abi.Events["RemoveLiquidityOne0"].ID {
		i := slices.IndexFunc(p.tokens, func(t token.Token) bool { return t.Address() == p.lastTransfer })
		if i < 0 {
			// TODO logging error
			return nil, nil
		}
		event := new(curve.CurveV1PoolRemoveLiquidityOne0)
		if err := state.Unpack(event, "RemoveLiquidityOne0", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		defer func() {
			p.lastTransfer = p.Factory().ChainId().NativeAddress()
		}()
		return s.onRemoveLiquidityOne0(event, i)
	}

	if log.Topics[0] == p.Abi.Events["TokenExchange"].ID {
		event := new(curve.CurveV1PoolTokenExchange)
		if err := state.Unpack(event, "TokenExchange", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Buyer)
		return s.onTokenExchange(event)
	}

	if log.Topics[0] == p.Abi.Events["RampA"].ID {
		return nil, state.ErrInvalidLogReceived
	}

	return nil, nil
}

func (p *curveV1Protocol) processInMeta(s *curveV1State, log *types.Log, address common.Address) {
	if p.metas.Has(address) {
		if value, ok := p.Factory().Context().GetProtocol(address.Hex()); ok {
			meta := value.(*curveV1MetaProtocol)
			if !meta.Invalid() && meta.StateBlockNumber() <= log.BlockNumber {
				meta.baseState = s
			}
		}
	}
}
