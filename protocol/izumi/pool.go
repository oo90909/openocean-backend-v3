package izumi

import (
	"math"
	"math/big"

	"backend.v3/abis"
	"backend.v3/abis/generated/izumi"
	"backend.v3/distribution"
	"backend.v3/pkg/multicall"
	"backend.v3/protocol"
	"backend.v3/token"
	"backend.v3/trade"
	"github.com/ethereum/go-ethereum/accounts/abi"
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
		Balance0: raws[3].(*big.Int),
		Balance1: raws[4].(*big.Int),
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
	state.Pool = state.Pool.ensure()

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
	gas := big.NewInt(140_000) // TODO gas price

	return func(_ uint8, input *big.Int) (*big.Int, *big.Int, error) {
		return state.compute(from.SortsBefore(to), input), gas, nil
	}
}

func (p *izumiProtocol) BuildCalls(from token.Token, to token.Token, b *trade.CallsBuilder, args protocol.SwapArguments) {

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
