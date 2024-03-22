package izumi

import (
	"math/big"
	"slices"

	"backend.v3/abis/generated/izumi"
	"backend.v3/constants"
)

type izumiOrders struct {
	Liquidity           []*big.Int `json:"liq"`
	LiquidityDeltaPoint []*big.Int `json:"liqDp"`
	SellingX            []*big.Int `json:"selX"`
	SellingXPoint       []*big.Int `json:"selXp"`
	SellingY            []*big.Int `json:"selY"`
	SellingYPoint       []*big.Int `json:"selYp"`
}

func izumiOrdersFrom(orders []*izumi.IzumiOrderLensPopulatedOrder) *izumiOrders {
	slices.SortStableFunc(orders, func(a, b *izumi.IzumiOrderLensPopulatedOrder) int { return a.Point.Cmp(b.Point) })
	liquidity := make([]*big.Int, 0)
	liquidityDeltaPoint := make([]*big.Int, 0)
	sellingX := make([]*big.Int, 0)
	sellingXPoint := make([]*big.Int, 0)
	sellingY := make([]*big.Int, 0)
	sellingYPoint := make([]*big.Int, 0)

	for i, order := range orders {
		if i == 0 {
			liquidity = append(liquidity, new(big.Int))
			liquidityDeltaPoint = append(liquidityDeltaPoint, order.Point)
			sellingY = append(sellingY, order.SellingY)
			sellingYPoint = append(sellingYPoint, order.Point)
		} else {
			liquidity = append(liquidity, new(big.Int).Add(liquidity[i-1], order.DeltaLiquidity))
			liquidityDeltaPoint = append(liquidityDeltaPoint, order.Point)
		}
		if order.SellingX.Cmp(constants.BigZero) != 0 || i == len(orders)-1 {
			sellingX = append(sellingX, order.SellingX)
			sellingXPoint = append(sellingXPoint, order.Point)
		}
	}

	return &izumiOrders{
		Liquidity:           liquidity,
		LiquidityDeltaPoint: liquidityDeltaPoint,
		SellingX:            sellingX,
		SellingXPoint:       sellingXPoint,
		SellingY:            sellingY,
		SellingYPoint:       sellingYPoint,
	}
}

func (o *izumiOrders) ensure(liquidity, target *big.Int) *izumiOrders {
	delta := new(big.Int)
	for i, pt := range o.LiquidityDeltaPoint {
		if pt.Cmp(target) <= 0 && (i+1 == len(o.LiquidityDeltaPoint) || o.LiquidityDeltaPoint[i+1].Cmp(target) > 0) {
			delta = delta.Sub(liquidity, o.Liquidity[i])
		}
	}
	for i := range o.Liquidity {
		o.Liquidity[i] = o.Liquidity[i].Add(o.Liquidity[i], delta)
	}
	return o
}

type izumiPoolState struct {
	SqrtPrice96  *big.Int     `json:"price"`
	CurrentPoint *big.Int     `json:"pt"`
	Liquidity    *big.Int     `json:"liq"`
	LiquidityX   *big.Int     `json:"liqX"`
	PointDelta   *big.Int     `json:"delta"`
	Fee          *big.Int     `json:"fee"`
	Orders       *izumiOrders `json:"orders"`

	LowestPoint  *big.Int `json:"lpt"`
	HighestPoint *big.Int `json:"hpt"`
}

func (p *izumiPoolState) ensure() *izumiPoolState {
	p.HighestPoint = new(big.Int).Div(hightestPoint, p.PointDelta)
	p.HighestPoint = p.HighestPoint.Mul(p.HighestPoint, p.PointDelta)
	p.LowestPoint = new(big.Int).Neg(p.HighestPoint)
	p.Orders = p.Orders.ensure(p.Liquidity, p.CurrentPoint)
	return p
}

type izumiState struct {
	Pool     *izumiPoolState `json:"pool"`
	Balance0 *big.Int        `json:"b0"`
	Balance1 *big.Int        `json:"b1"`
}

func (s *izumiState) compute(zeroForOne bool, amount *big.Int) *big.Int {
	st := s.Pool.swap(zeroForOne, amount)
	var targetBalance *big.Int
	if zeroForOne {
		targetBalance = s.Balance1
	} else {
		targetBalance = s.Balance0
	}
	if st.output.Cmp(targetBalance) > 0 {
		return constants.BigZero
	}
	return st.output
}
