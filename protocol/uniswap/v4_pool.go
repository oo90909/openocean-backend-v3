package uniswap

import (
	"bytes"
	"math/big"
	"slices"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/constants/chain"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	ke "backend.v3/protocol/kyber/entities"
	"backend.v3/protocol/rfq"
	"backend.v3/protocol/uniswap/hooks"
	"backend.v3/protocol/uniswap/math"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/pkg/errors"
	"github.com/rs/zerolog"
	"github.com/shurcooL/graphql"
)

type V4GraphPool struct {
	Id          graphql.String
	Hooks       graphql.String
	TickSpacing graphql.String
	FeeTier     graphql.String
	Token0      struct {
		Id graphql.String
	}
	Token1 struct {
		Id graphql.String
	}
	CreatedAtBlockNumber graphql.String
}

func (p *V4GraphPool) PoolKey() (key uniswap.PoolKey) {
	key.Currency0 = common.HexToAddress(string(p.Token0.Id))
	key.Currency1 = common.HexToAddress(string(p.Token1.Id))
	key.Fee, _ = new(big.Int).SetString(string(p.FeeTier), 0)
	key.TickSpacing, _ = new(big.Int).SetString(string(p.TickSpacing), 0)
	key.Hooks = common.HexToAddress(string(p.Hooks))
	return
}

const (
	SwapExactIn = byte(0x07)
	Settle      = byte(0x0b)
	Take        = byte(0x0e)
)

type PathKey struct {
	IntermediateCurrency common.Address
	Fee                  *big.Int
	TickSpacing          *big.Int
	Hooks                common.Address
	HookData             []byte
}

var (
	ExactInputParamsPrefix = common.BigToHash(big.NewInt(0x20))
	ExactInputParams       = abi.Arguments{
		{Name: "currencyIn", Type: abis.AddressType},
		{Name: "path", Type: abis.MustNewType("tuple[]", "", []abi.ArgumentMarshaling{
			{Name: "intermediateCurrency", Type: "address"},
			{Name: "fee", Type: "uint24"},
			{Name: "tickSpacing", Type: "int24"},
			{Name: "hooks", Type: "address"},
			{Name: "hookData", Type: "bytes"},
		})},
		{Name: "amountIn", Type: abis.Uint128Type},
		{Name: "amountOutMinimum", Type: abis.Uint128Type},
	}
	SettleParams = abi.Arguments{
		{Type: abis.AddressType},
		{Type: abis.Uint256Type},
		{Type: abis.BoolType},
	}
	TakeParams = abi.Arguments{
		{Type: abis.AddressType},
		{Type: abis.AddressType},
		{Type: abis.Uint256Type},
	}
	ActionsRouterParams = abi.Arguments{
		{Type: abis.BytesType},
		{Type: abis.BytesArrayType},
	}
)

type uniswapV4Protocol struct {
	protocol.BaseStatefulProtocol[uniswapV4State]

	poolId      common.Hash
	token0      token.Token
	token1      token.Token
	fee         *big.Int
	tickSpacing *big.Int
	hooks       common.Address
	hook        hooks.UniswapV4Hook

	ticks rfq.OffchainState[UniswapV4Ticks]
}

func (p *uniswapV4Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	slot0 := raws[0].([]any)
	state := &uniswapV4State{
		SqrtPriceX96: slot0[0].(*big.Int),
		Tick:         slot0[1].(*big.Int),
		ProtocolFees: ProtocolFees(slot0[2].(*big.Int)),
		LpFee:        slot0[3].(*big.Int),
		Liquidity:    raws[1].(*big.Int),
		TickSpacing:  p.tickSpacing,
		Ticks:        &p.ticks,
	}
	return state
}

func (p *uniswapV4Protocol) Calls() []*multicall.ContractCall {
	go p.loadTicks()
	mc := multicall.NewContract(p.Factory().(*UniswapV4ProtocolFactory).state, p.Abi)
	return []*multicall.ContractCall{
		mc.Call("getSlot0", p.poolId),
		mc.Call("getLiquidity", p.poolId),
	}
}

func (p *uniswapV4Protocol) setTicks(ticks ke.Ticks) {
	p.ticks.Set(AsUniswapV4Ticks(ticks).Ensure(int(p.tickSpacing.Int64())))
	if state := p.StaleState(); state != nil {
		p.UpdateStateInRedis(state)
	}
}

func (p *uniswapV4Protocol) loadTicks() (err error) {
	if r := recover(); r != nil || err != nil {
		if r != nil {
			p.Logger.WithLevel(zerolog.PanicLevel).Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
		} else if err != nil {
			p.Logger.Error().Stringer("id", p.poolId).Err(err).Msg("failed to load ticks")
			p.Invalidate() // TODO retry
		}
	}

	f := p.Factory().(*UniswapV4ProtocolFactory)
	if f.lens == constants.ZeroAddress {
		f.protocolsChan <- p
		return
	}

	m := multicall.MulticallOfChain(p.ChainId())
	lens := multicall.NewContract(f.lens, abis.Get(uniswap.IPoolIdTickLensABI))
	low, high := math.BitmapRange(int(p.tickSpacing.Int64()))
	calls := []*multicall.ContractCall{lens.Call("getNonEmptyTickBitmaps", p.poolId, low, high)}

	ctx, cancel := config.RpcContext()
	defer cancel()
	bn, raws, err := m.Aggregate(ctx, calls...)
	if err != nil {
		return
	}
	var bitmaps []uniswap.PopulatedBitmap
	abi.ConvertType(raws[0], &bitmaps)
	slices.SortStableFunc(bitmaps, func(a, b uniswap.PopulatedBitmap) int { return int(a.Index - b.Index) })

	calls = make([]*multicall.ContractCall, len(bitmaps))
	callCounts := make([]int, len(bitmaps))
	consumers := make([]*[]uniswap.PopulatedTick, len(bitmaps))
	for i := range bitmaps {
		if p.ChainId() == chain.Eth || p.ChainId() == chain.Base { // TODO update other chains
			calls[i] = lens.Call("getPopulatedTicksInWord0", p.poolId, p.tickSpacing, bitmaps[i].Index)
		} else {
			calls[i] = lens.Call("getPopulatedTicksInWord", p.poolId, bitmaps[i].Index)
		}
		callCounts[i] = 1
		consumers[i] = new([]uniswap.PopulatedTick)
	}
	state.Fetch(m, consumers, callCounts, calls, 0, func(ticks *[]uniswap.PopulatedTick, raw any, _ uint64) {
		abi.ConvertType(raw.([]any)[0], ticks) // will panic if raw is nil
	}, bn)

	ticks := make(ke.Ticks, 0)
	for i := range consumers {
		ts := *consumers[i]
		slices.SortStableFunc(ts, func(a, b uniswap.PopulatedTick) int { return a.Tick.Cmp(b.Tick) })
		for i := range ts {
			ticks = append(ticks, ke.Tick{
				Index:          ts[i].Tick,
				LiquidityNet:   ts[i].LiquidityNet,
				LiquidityGross: ts[i].LiquidityGross,
			})
		}
	}

	p.setTicks(ticks)
	return
}

func (p *uniswapV4Protocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *uniswapV4Protocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil || state.Liquidity.Sign() == 0 {
		return nil
	}
	ticks := state.Ticks.Get()
	if ticks == nil || ticks.Empty() {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 120_000)
	pool := state.NewPool(from, p.token0, p.token1)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		delta := new(big.Int)
		var overrideFee *big.Int
		if p.hook != nil {
			delta, overrideFee = p.hook.BeforeSwap(uniswap.IPoolManagerSwapParams{
				ZeroForOne:      from.Equals(p.token0),
				AmountSpecified: input,
			})
		}
		if delta.Cmp(hooks.InvalidDelta) == 0 {
			return constants.BigZero, constants.BigZero, nil
		} else if delta.Sign() > 0 && HasBeforeSwapReturnsDeltaPermission(p.hooks[:]) {
			if delta.Cmp(input) >= 0 {
				return constants.BigZero, constants.BigZero, nil
			}
			input = new(big.Int).Sub(input, delta)
		}
		if p.hook != nil && p.fee.Cmp(dynamicFeeFlag) == 0 {
			if fee, ok := state.overrideFee(from.Equals(p.token0), overrideFee.Uint64()); ok {
				pool.SetFee(fee)
			}
		}

		output, err := pool.GetOutputAmount(from, input, nil)
		return output, gas, err
	}
}

func (p *uniswapV4Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path *uniswapV4Path
	if v, ok := args.PrevValues()["uniswapV4Path"]; ok {
		path = v.(*uniswapV4Path)
		path.path = append(path.path, PathKey{
			IntermediateCurrency: uniswapV4Token(to),
			Fee:                  p.fee,
			TickSpacing:          p.tickSpacing,
			Hooks:                p.hooks,
			HookData:             []byte{},
		})
	} else {
		path = &uniswapV4Path{
			from:         from,
			amount:       amount,
			distribution: b.Distribution(),
			path: []PathKey{{
				IntermediateCurrency: uniswapV4Token(to),
				Fee:                  p.fee,
				TickSpacing:          p.tickSpacing,
				Hooks:                p.hooks,
				HookData:             []byte{},
			}},
			firstInRoute: b.FirstInRoute,
		}
	}
	if len(args.Siblings) == 0 && len(args.Next) == 1 {
		if next, ok := args.Next[0].(*uniswapV4Protocol); ok && next.Factory() == p.Factory() {
			args.Values()["uniswapV4Path"] = path
			return
		}
	}
	receiver := p.Receiver(b, args)

	actions := []byte{SwapExactIn, Settle, Take}
	params := make([][]byte, 3)
	params[0], _ = ExactInputParams.Pack(
		uniswapV4Token(path.from),
		path.path,
		path.amount,
		constants.BigZero,
	)
	params[0] = bytes.Join([][]byte{ExactInputParamsPrefix[:], params[0]}, nil)
	params[1], _ = SettleParams.Pack(
		uniswapV4Token(path.from),
		constants.BigZero,
		true,
	)
	params[2], _ = TakeParams.Pack(
		uniswapV4Token(to),
		receiver,
		constants.BigZero,
	)

	data, _ := ActionsRouterParams.Pack(actions, params)
	data, _ = UniversalRouterAbi.Pack("execute", []byte{0x10}, [][]byte{data})
	router := p.Factory().(*UniswapV4ProtocolFactory).router

	if path.from.Native() {
		call := b.BuildCallWithTargetAndValue(data, router, path.amount)
		bias := big.NewInt(4 + 32*19)
		if path.firstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCallWith(path.from, call, bias, path.distribution)
		}
	} else {
		call := b.BuildCallWithTarget(data, router)
		bias := big.NewInt(4 + 32*19)
		approve, approveBias := b.Permit2ApproveCalls(path.from, router, path.amount)
		if path.firstInRoute {
			b.Append(approve[0], approve[1], call)
		} else {
			b.MultiDistributionCallWith(path.from, []openocean.IOpenOceanCallerCallDescription{approve[0], approve[1], call}, []*big.Int{approveBias[0], approveBias[1], bias}, path.distribution)
		}
	}
}

func (p *uniswapV4Protocol) Identifier() string {
	return p.Factory().(*UniswapV4ProtocolFactory).identifier(uniswapV4Token(p.token0), uniswapV4Token(p.token1))
}

func (p *uniswapV4Protocol) UnmarshalStateInRedis(value string) (any, uint64, error) {
	state, blockNumber, err := p.BaseStatefulProtocol.UnmarshalStateInRedis(value)
	if state != nil {
		cast := state.(*uniswapV4State)
		if cast.Ticks != nil {
			p.ticks.Set(cast.Ticks.Get().Ensure(int(p.tickSpacing.Int64())))
		}
		cast.Ticks = &p.ticks
	}
	return state, blockNumber, err
}

func (p *uniswapV4Protocol) processLog(s *uniswapV4State, log *types.Log, header *types.Header) (*uniswapV4State, error) {
	abi := p.Factory().(*UniswapV4ProtocolFactory).Abi
	switch log.Topics[0] {
	case abi.Events["ProtocolFeeUpdated"].ID:
		event := new(uniswap.UniswapV4PoolManagerProtocolFeeUpdated)
		if err := state.Unpack(event, "ProtocolFeeUpdated", abi, log); err != nil {
			return nil, err
		}
		return &uniswapV4State{
			SqrtPriceX96: s.SqrtPriceX96,
			Tick:         s.Tick,
			ProtocolFees: ProtocolFees(event.ProtocolFee),
			LpFee:        s.LpFee,
			Liquidity:    s.Liquidity,
			TickSpacing:  s.TickSpacing,
			Ticks:        s.Ticks,
		}, nil

	case abi.Events["Swap"].ID:
		event := new(uniswap.UniswapV4PoolManagerSwap)
		if err := state.Unpack(event, "Swap", abi, log); err != nil {
			return nil, err
		}
		return &uniswapV4State{
			SqrtPriceX96: event.SqrtPriceX96,
			Tick:         event.Tick,
			ProtocolFees: s.ProtocolFees,
			LpFee:        s.LpFee,
			Liquidity:    event.Liquidity,
			TickSpacing:  s.TickSpacing,
			Ticks:        s.Ticks,
		}, nil

	case abi.Events["ModifyLiquidity"].ID:
		if HasModifyLiquidityPermission(p.hooks[:]) {
			return nil, state.ErrInvalidLogReceived
		}
		event := new(uniswap.UniswapV4PoolManagerModifyLiquidity)
		if err := state.Unpack(event, "ModifyLiquidity", abi, log); err != nil {
			return nil, err
		}
		return s.ModifyLiquidity(event.TickLower, event.TickUpper, event.LiquidityDelta)
	}
	return nil, nil
}

type uniswapV4Path struct {
	from         token.Token
	amount       *big.Int
	distribution trade.CallDistribution
	path         []PathKey
	firstInRoute bool
}

func (p *uniswapV4Protocol) Backends() []protocol.Protocol {
	if b, ok := p.hook.(protocol.Protocol); ok {
		return []protocol.Protocol{b}
	}
	return nil
}
