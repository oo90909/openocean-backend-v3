package curve

import (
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

type curveV1Protocol struct {
	protocol.BaseStatefulProtocol[curveV1State]

	tokens []token.Token
	metas  set.Set[common.Address]
	config V1Config

	// this will only be accessed in processLog(), so no lock is required
	lastTransfer common.Address
}

func (p *curveV1Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	s := &curveV1State{
		A:         raws[0].(*big.Int),
		Fee:       raws[1].(*big.Int),
		AdminFee:  raws[2].(*big.Int),
		Constants: newV1Constants(p.tokens, p.config),
	}

	bias := 3
	if p.poolToken() != constants.ZeroAddress {
		s.TotalSupply = raws[bias].(*big.Int)
		bias++
	}

	s.Balances = make([]*big.Int, len(p.tokens))
	for i, v := range raws[bias : bias+len(p.tokens)] {
		s.Balances[i] = v.(*big.Int)
	}

	if p.poolToken() != constants.ZeroAddress {
		s.VirtualPrice = s.virtualPrice() // precompute and cache the virtual price, requires balances
	}

	if p.config.DynamicFee {
		s.OffpegFeeMultiplier = raws[bias+len(p.tokens)].(*big.Int)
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
		if p.config.Balances0 {
			calls = append(calls, mc.Call("balances0", big.NewInt(int64(i))))
		} else {
			calls = append(calls, mc.Call("balances", big.NewInt(int64(i))))
		}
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
	var gas *big.Int
	if p.config.Gas > 0 {
		gas = new(big.Int).SetUint64(p.config.Gas)
	} else {
		gas = big.NewInt(130_000)
	}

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
	if len(p.config.Underlyings) > 0 {
		method = "exchange_underlying"
	} else if p.Name() == string(name.PancakeStableSwap) || p.Name() == string(name.ArbswapStable) {
		method = "exchange0"
	}
	data, _ := p.Abi.Pack(method, big.NewInt(int64(i)), big.NewInt(int64(j)), amount, constants.BigZero)

	value := constants.BigZero
	if from.Native() {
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
		s := state.(*curveV1State)
		s.Constants = newV1Constants(p.tokens, p.config)
		if len(s.Rates) > 0 {
			s.Constants.Rates = s.Rates
		}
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

	switch log.Topics[0] {
	case p.Abi.Events["NewParameters"].ID:
		event := new(curve.CurveV1PoolNewParameters)
		if err := state.Unpack(event, "NewParameters", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onNewParameters(event)
	case p.Abi.Events["NewFee"].ID:
		event := new(curve.CurveV1PoolNewFee)
		if err := state.Unpack(event, "NewFee", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onNewFee(event)
	case p.Abi.Events["NewFee0"].ID:
		event := new(curve.CurveV1PoolNewFee0)
		if err := state.Unpack(event, "NewFee0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onNewFee0(event)

	case p.Abi.Events["AddLiquidity"].ID:
		event := new(curve.CurveV1PoolAddLiquidity)
		if err := state.Unpack(event, "AddLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		return s.onAddLiquidity(event)
	case p.Abi.Events["AddLiquidity0"].ID:
		event := new(curve.CurveV1PoolAddLiquidity0)
		if err := state.Unpack(event, "AddLiquidity0", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		return s.onAddLiquidity0(event)
	case p.Abi.Events["AddLiquidity1"].ID:
		event := new(curve.CurveV1PoolAddLiquidity1)
		if err := state.Unpack(event, "AddLiquidity1", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		return s.onAddLiquidity1(event)
	case p.Abi.Events["AddLiquidity2"].ID:
		event := new(curve.CurveV1PoolAddLiquidity2)
		if err := state.Unpack(event, "AddLiquidity2", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		return s.onAddLiquidity2(event)

	case p.Abi.Events["RemoveLiquidity"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidity)
		if err := state.Unpack(event, "RemoveLiquidity", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidity(event)
	case p.Abi.Events["RemoveLiquidity0"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidity0)
		if err := state.Unpack(event, "RemoveLiquidity0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidity0(event)
	case p.Abi.Events["RemoveLiquidity1"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidity1)
		if err := state.Unpack(event, "RemoveLiquidity1", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidity1(event)
	case p.Abi.Events["RemoveLiquidity2"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidity2)
		if err := state.Unpack(event, "RemoveLiquidity2", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidity2(event)

	case p.Abi.Events["RemoveLiquidityImbalance"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidityImbalance)
		if err := state.Unpack(event, "RemoveLiquidityImbalance", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidityImbalance(event)
	case p.Abi.Events["RemoveLiquidityImbalance0"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidityImbalance0)
		if err := state.Unpack(event, "RemoveLiquidityImbalance0", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidityImbalance0(event)
	case p.Abi.Events["RemoveLiquidityImbalance1"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidityImbalance1)
		if err := state.Unpack(event, "RemoveLiquidityImbalance1", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidityImbalance1(event)
	case p.Abi.Events["RemoveLiquidityImbalance2"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidityImbalance2)
		if err := state.Unpack(event, "RemoveLiquidityImbalance2", p.Abi, log); err != nil {
			return nil, err
		}
		return s.onRemoveLiquidityImbalance2(event)

	case p.Abi.Events["RemoveLiquidityOne"].ID:
		i := p.lastTransferIndex()
		if i < 0 {
			p.Logger.Warn().Stringer("hash", log.TxHash).Stringer("log", log.Topics[0]).Msg("invalid RemoveLiquidityOne log")
			return nil, state.ErrInvalidLogReceived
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
	case p.Abi.Events["RemoveLiquidityOne0"].ID:
		i := p.lastTransferIndex()
		if i < 0 {
			p.Logger.Warn().Stringer("hash", log.TxHash).Stringer("log", log.Topics[0]).Msg("invalid RemoveLiquidityOne log")
			return nil, state.ErrInvalidLogReceived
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
	case p.Abi.Events["RemoveLiquidityOne1"].ID:
		event := new(curve.CurveV1PoolRemoveLiquidityOne1)
		if err := state.Unpack(event, "RemoveLiquidityOne1", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Provider)
		return s.onRemoveLiquidityOne1(event)

	case p.Abi.Events["TokenExchange"].ID:
		event := new(curve.CurveV1PoolTokenExchange)
		if err := state.Unpack(event, "TokenExchange", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Buyer)
		return s.onTokenExchange(event)
	case p.Abi.Events["TokenExchange0"].ID:
		event := new(curve.CurveV1PoolTokenExchange0)
		if err := state.Unpack(event, "TokenExchange0", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Buyer)
		return s.onTokenExchange0(event)
	case p.Abi.Events["TokenExchangeUnderlying"].ID:
		event := new(curve.CurveV1PoolTokenExchangeUnderlying)
		if err := state.Unpack(event, "TokenExchangeUnderlying", p.Abi, log); err != nil {
			return nil, err
		}
		p.processInMeta(s, log, event.Buyer)
		return s.onTokenExchangeUnderlying(event)

	case p.Abi.Events["RampA"].ID:
		return nil, state.ErrInvalidLogReceived
	default:
		if _, err := abis.Erc20Abi.EventByID(log.Topics[0]); err != nil {
			// filter erc20 events if the pool token address is the same as the pool address
			p.Logger.Warn().Uint64("block", log.BlockNumber).Stringer("hash", log.TxHash).Stringer("log", log.Topics[0]).Msg("unrecognized log")
		}
		return nil, nil
	}
}

func (p *curveV1Protocol) lastTransferIndex() int {
	i := slices.IndexFunc(p.LogSubscriberConfig.Transfers, func(t token.Token) bool { return t.Address() == p.lastTransfer })
	if i >= len(p.tokens) {
		i = i - len(p.tokens)
	}
	return i
}

func (p *curveV1Protocol) processInMeta(s *curveV1State, log *types.Log, address common.Address) {
	if p.metas.Has(address) {
		if value, ok := p.Factory().Context().GetProtocol(address.Hex()); ok {
			if meta, ok := value.(*curveV1MetaProtocol); ok && !meta.Invalid() && meta.StateBlockNumber() <= log.BlockNumber {
				meta.baseState = s
			}
		}
	}
}
