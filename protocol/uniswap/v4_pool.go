package uniswap

import (
	"bytes"
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/openocean"
	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	ke "backend.v3/protocol/kyber/entities"
	"backend.v3/protocol/rfq"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/shurcooL/graphql"
)

type V4GraphPool struct {
	Id          graphql.String
	Hooks       graphql.String
	TickSpacing graphql.String
	Tick        graphql.String
	SqrtPrice   graphql.String
	Liquidity   graphql.String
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
	ticks       rfq.OffchainState[ke.Ticks]
}

func (p *uniswapV4Protocol) NormalizeState(raw any, blockNumber uint64) any {
	raws := raw.([]any)
	slot0 := raws[0].([]any)
	state := &uniswapV4State{
		SqrtPriceX96: slot0[0].(*big.Int),
		Tick:         slot0[1].(*big.Int),
		ProtocolFees: v4ProtocolFees(slot0[2].(*big.Int)),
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
	p.ticks.Set(&ticks)
	if state := p.StaleState(); state != nil {
		p.UpdateStateInRedis(state)
	}
}

func (p *uniswapV4Protocol) loadTicks() (err error) {
	defer func() {
		if err != nil {
			p.Logger.Error().Stringer("id", p.poolId).Err(err).Msg("failed to load ticks")
			p.Invalidate() // TODO retry
		}
	}()

	ticks := make(ke.Ticks, 0)
	query := defaultV4TickQuery
	for skip := 0; ; skip += 1000 {
		var ts []V4GraphTick
		ts, err = query(p.Factory().(*UniswapV4ProtocolFactory).client, skip, p.poolId.Hex())
		if err != nil {
			return
		}
		for i := range ts {
			ticks = append(ticks, ts[i].Tick())
		}
		if len(ts) < 1000 {
			break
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
	if state == nil {
		return nil
	}
	ticks := state.Ticks.Get()
	if ticks == nil || ticks.Empty() {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 120_000)
	pool := state.NewPool(from, p.token0, p.token1)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		output, err := pool.GetOutputAmount(from, input, nil)
		return output, gas, err
	}
}

func (p *uniswapV4Protocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	if b.FirstInRoute {
		amount = b.EffectiveInput()
	}

	var path *v4Path
	if v, ok := args.PrevValues()["uniswapV4Path"]; ok {
		path = v.(*v4Path)
		path.path = append(path.path, PathKey{
			IntermediateCurrency: uniswapV4Token(to),
			Fee:                  p.fee,
			TickSpacing:          p.tickSpacing,
			Hooks:                p.hooks,
			HookData:             []byte{},
		})
	} else {
		path = &v4Path{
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
	if singleRoute, _ := b.SingleAndDirectRoute(); singleRoute && len(args.Next) == 1 {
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
	data, _ = abis.Get(uniswap.UniversalRouterABI).Pack("execute", []byte{0x10}, [][]byte{data})
	router := p.Factory().(*UniswapV4ProtocolFactory).router

	if path.from.Native() {
		call := b.BuildCallWithTargetAndValue(data, router, path.amount)
		bias := big.NewInt(4 + 32*19)
		if b.FirstInRoute {
			b.Append(call)
		} else {
			b.SingleDistributionCallWith(path.from, call, bias, path.distribution)
		}
	} else {
		call := b.BuildCallWithTarget(data, router)
		bias := big.NewInt(4 + 32*19)
		approve, approveBias := b.Permit2ApproveCalls(path.from, router, path.amount)
		if b.FirstInRoute {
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
			p.ticks.Set(cast.Ticks.Get())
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
			ProtocolFees: v4ProtocolFees(event.ProtocolFee),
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
		event := new(uniswap.UniswapV4PoolManagerModifyLiquidity)
		if err := state.Unpack(event, "ModifyLiquidity", abi, log); err != nil {
			return nil, err
		}
		return s.ModifyLiquidity(event)
	}
	return nil, nil
}

type v4Path struct {
	from         token.Token
	amount       *big.Int
	distribution trade.CallDistribution
	path         []PathKey
	firstInRoute bool
}
