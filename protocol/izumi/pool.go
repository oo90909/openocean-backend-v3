package izumi

import (
	"math"
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/izumi"
	"backend.v3/constants"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/state"
	"backend.v3/token"
	"backend.v3/trade"
	"backend.v3/trade/gasstation"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"
)

type izumiProtocol struct {
	protocol.BaseStatefulProtocol[izumiState]

	token0      token.Token
	token1      token.Token
	fee         uint64
	bitmapIndex *big.Int
}

func (p *izumiProtocol) NormalizeState(raw any, blockNumber uint64) any {
	defer func() {
		p.bitmapIndex = nil
	}()

	raws := raw.([]any)
	s := raws[0].([]any)
	state := &izumiState{
		Pool: &izumiPoolState{
			SqrtPrice96:  s[0].(*big.Int),
			CurrentPoint: s[1].(*big.Int),
			Liquidity:    s[6].(*big.Int),
			LiquidityX:   s[7].(*big.Int),
			PointDelta:   raws[1].(*big.Int),
			Fee:          raws[2].(*big.Int),
		},
		BalanceX: raws[3].(*big.Int),
		BalanceY: raws[4].(*big.Int),
	}
	orders := make([]*izumi.IzumiOrderLensPopulatedOrder, 0)
	for _, raw := range raws[5:] {
		var order []izumi.IzumiOrderLensPopulatedOrder
		abi.ConvertType(raw, &order)
		for i := range order {
			orders = append(orders, &order[i])
		}
	}
	state.Pool.Orders = izumiOrdersFrom(orders)

	bitmapIndex := int(p.bitmapIndex.Int64()) >> 8
	size := p.orderQueryRange()
	bias := int(math.Floor(float64(size) / 2))
	state.Pool = state.Pool.ensure(bitmapIndex-bias, bitmapIndex-bias+size-1)
	return state
}

func (p *izumiProtocol) Calls() []*multicall.ContractCall {
	if p.bitmapIndex != nil {
		mc := multicall.NewContract(p.Address(), p.Abi)
		calls := []*multicall.ContractCall{
			mc.Call("state"),
			mc.Call("pointDelta"),
			mc.Call("fee"),
			multicall.NewContract(p.token0.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
			multicall.NewContract(p.token1.Address(), abis.Erc20Abi).Call("balanceOf", p.Address()),
		}

		lens := multicall.NewContract(p.Factory().(*IzumiProtocolFactory).orderLens, abis.Get(izumi.IzumiOrderLensABI))
		bitmapIndex := int(p.bitmapIndex.Int64()) >> 8
		for i, size := 0, p.orderQueryRange(); i < size; i++ {
			index := bitmapIndex - int(math.Floor(float64(size)/2)) + i
			calls = append(calls, lens.Call("getPopulatedOrdersInWord", p.Address(), int16(index)))
		}
		return calls
	}
	return nil
}

func (p *izumiProtocol) orderQueryRange() int {
	if p.fee < 2000 {
		return 100
	}
	return 60
}

func (p *izumiProtocol) Supports(t token.Token) bool {
	return p.token0.Equals(t) || p.token1.Equals(t)
}

func (p *izumiProtocol) Compute(from token.Token, to token.Token, blockNumber uint64, args protocol.ComputeArguments) distribution.Compute {
	state := p.State(blockNumber)
	if state == nil {
		return nil
	}
	gas := gasstation.GetOrDefault(p, 140_000)

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from.SortsBefore(to), input), gas, nil
	}
}

func (p *izumiProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {
	amount := constants.BigOne
	exactOuput := args.NextRequireExactInput()
	if exactOuput {
		amount = new(big.Int).Neg(args.Output)
	} else if b.FirstInRoute {
		amount = b.EffectiveInput()
	}
	receiver := p.Receiver(b, args)

	call, bias := b.IzumiCall(p.Factory().(*IzumiProtocolFactory).Address, p.Address(), from, to, p.fee, amount, receiver)
	if exactOuput || b.FirstInRoute {
		b.Append(call)
	} else {
		b.SingleDistributionCall(from, call, bias)
	}
}

func (p *izumiProtocol) Identifier() string {
	return p.Factory().(*IzumiProtocolFactory).identifier(p.token0, p.token1, p.fee)
}

func (p *izumiProtocol) Preflight() bool {
	return p.Invalid()
}

func (p *izumiProtocol) SetPreflight(raw any, blockNumber uint64) {
	raws := raw.([]any)
	point, _ := raws[0].([]any)[1].(*big.Int).Float64()
	pointDelta, _ := raws[1].(*big.Int).Float64()
	p.bitmapIndex = new(big.Int).SetInt64(int64(math.Floor(point / pointDelta)))
}

func (p *izumiProtocol) PreflightCalls() []*multicall.ContractCall {
	mc := multicall.NewContract(p.Address(), p.Abi)
	return []*multicall.ContractCall{mc.Call("state"), mc.Call("pointDelta")}
}

func (p *izumiProtocol) processLog(s *izumiState, log *types.Log, header *types.Header) (*izumiState, error) {
	legacy := p.Factory().(*IzumiProtocolFactory).legacy

	switch log.Topics[0] {
	case poolAbi.Events["Flash"].ID: // same as legacy pool
		event := new(izumi.IzumiPoolFlash)
		if err := state.Unpack(event, "Flash", poolAbi, log); err != nil {
			return nil, err
		}
		return &izumiState{
			Pool:     s.Pool,
			BalanceX: new(big.Int).Add(s.BalanceX, event.PaidX),
			BalanceY: new(big.Int).Add(s.BalanceY, event.PaidY),
		}, nil
	case poolAbi.Events["Mint"].ID: // same as legacy pool
		event := new(izumi.IzumiPoolMint)
		if err := state.Unpack(event, "Mint", poolAbi, log); err != nil {
			return nil, err
		}
		pool, err := s.Pool.onLiquidity(event.LeftPoint, event.RightPoint, event.Liquidity)
		if err != nil {
			return nil, err
		}
		return &izumiState{
			Pool:     pool,
			BalanceX: new(big.Int).Add(s.BalanceX, event.AmountX),
			BalanceY: new(big.Int).Add(s.BalanceY, event.AmountY),
		}, nil
	case poolAbi.Events["Burn"].ID:
		if legacy {
			// legacy pools don't emit collect events
			return nil, state.ErrInvalidLogReceived
		}
		event := new(izumi.IzumiPoolBurn)
		if err := state.Unpack(event, "Burn", poolAbi, log); err != nil {
			return nil, err
		}
		pool, err := s.Pool.onLiquidity(event.LeftPoint, event.RightPoint, new(big.Int).Neg(event.Liquidity))
		if err != nil {
			return nil, err
		}
		return &izumiState{
			Pool:     pool,
			BalanceX: s.BalanceX,
			BalanceY: s.BalanceY,
		}, nil
	case poolAbi.Events["CollectLiquidity"].ID:
		event := new(izumi.IzumiPoolCollectLiquidity)
		if err := state.Unpack(event, "CollectLiquidity", poolAbi, log); err != nil {
			return nil, err
		}
		return &izumiState{
			Pool:     s.Pool,
			BalanceX: new(big.Int).Sub(s.BalanceX, event.AmountX),
			BalanceY: new(big.Int).Sub(s.BalanceY, event.AmountY),
		}, nil
	case poolAbi.Events["Swap"].ID:
		event := new(izumi.IzumiPoolSwap)
		if err := state.Unpack(event, "Swap", poolAbi, log); err != nil {
			return nil, err
		}
		var input *big.Int
		if event.SellXEarnY {
			input = event.AmountX
		} else {
			input = event.AmountY
		}
		pool, err := s.Pool.onSwap(event.SellXEarnY, event.CurrentPoint, input)
		if err != nil {
			return nil, err
		}
		if event.SellXEarnY {
			return &izumiState{
				Pool:     pool,
				BalanceX: new(big.Int).Add(s.BalanceX, event.AmountX),
				BalanceY: new(big.Int).Sub(s.BalanceY, event.AmountY),
			}, nil
		}
		return &izumiState{
			Pool:     pool,
			BalanceX: new(big.Int).Sub(s.BalanceX, event.AmountX),
			BalanceY: new(big.Int).Add(s.BalanceY, event.AmountY),
		}, nil
	case poolAbi.Events["AddLimitOrder"].ID, poolAbi.Events["CollectLimitOrder"].ID, poolAbi.Events["DecLimitOrder"].ID:
		// TODO rare cases
		return nil, state.ErrInvalidLogReceived

	case legacyPoolAbi.Events["Swap"].ID:
		event := new(izumi.IzumiLegacyPoolSwap)
		if err := state.Unpack(event, "Swap", poolAbi, log); err != nil {
			return nil, err
		}
		var input *big.Int
		if event.SellXEarnY {
			input = event.AmountX
		} else {
			input = event.AmountY
		}
		pool, err := s.Pool.onSwap(event.SellXEarnY, input, nil)
		if err != nil {
			return nil, err
		}
		if event.SellXEarnY {
			return &izumiState{
				Pool:     pool,
				BalanceX: new(big.Int).Add(s.BalanceX, event.AmountX),
				BalanceY: new(big.Int).Sub(s.BalanceY, event.AmountY),
			}, nil
		}
		return &izumiState{
			Pool:     pool,
			BalanceX: new(big.Int).Sub(s.BalanceX, event.AmountX),
			BalanceY: new(big.Int).Add(s.BalanceY, event.AmountY),
		}, nil
	case legacyPoolAbi.Events["AddLimitOrder"].ID, legacyPoolAbi.Events["DecLimitOrder"].ID:
		// TODO rare cases
		return nil, state.ErrInvalidLogReceived

	default:
		return nil, nil
	}
}
