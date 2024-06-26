package izumi

import (
	"errors"
	"math/big"
	"slices"

	"backend.v3/abis/generated/izumi"
	"backend.v3/constants"
	"backend.v3/state"
	"github.com/ethereum/go-ethereum/common/math"
)

type izumiOrders struct {
	Liquidity           []*big.Int `json:"liq"`
	LiquidityDeltaPoint []*big.Int `json:"liqDp"`
	SellingX            []*big.Int `json:"selX"`
	SellingXPoint       []*big.Int `json:"selXp"`
	SellingY            []*big.Int `json:"selY"`
	SellingYPoint       []*big.Int `json:"selYp"`

	orders []*izumi.IzumiOrderLensPopulatedOrder // raw orders for event processing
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
		orders:              orders,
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

func (p *izumiPoolState) ensure(lowestBitmap, highestBitmap int) *izumiPoolState {
	p.LowestPoint = new(big.Int).Mul(big.NewInt(int64(lowestBitmap<<8)), p.PointDelta)
	p.HighestPoint = new(big.Int).Mul(big.NewInt(int64(highestBitmap<<8)+255), p.PointDelta)
	p.Orders = p.Orders.ensure(p.Liquidity, p.CurrentPoint)
	return p
}

func (p *izumiPoolState) onLiquidity(leftPoint, rightPoint, delta *big.Int) (*izumiPoolState, error) {
	if len(p.Orders.orders) == 0 || leftPoint.Cmp(p.LowestPoint) < 0 || rightPoint.Cmp(p.HighestPoint) > 0 {
		return nil, state.ErrInvalidLogReceived
	}
	orders := make([]*izumi.IzumiOrderLensPopulatedOrder, 0, len(p.Orders.orders)+2)
	left, leftOk := slices.BinarySearchFunc(p.Orders.orders, leftPoint, func(o *izumi.IzumiOrderLensPopulatedOrder, point *big.Int) int { return o.Point.Cmp(point) })
	orders = append(orders, p.Orders.orders[:left]...)
	if leftOk {
		order := p.Orders.orders[left]
		order.DeltaLiquidity = new(big.Int).Add(order.DeltaLiquidity, delta)
		if order.DeltaLiquidity.Cmp(constants.BigZero) != 0 {
			orders = append(orders, order)
		}
		left++
	} else {
		orders = append(orders, &izumi.IzumiOrderLensPopulatedOrder{
			Point:          leftPoint,
			DeltaLiquidity: delta,
			SellingX:       new(big.Int),
			SellingY:       new(big.Int),
		})
	}
	right, rightOk := slices.BinarySearchFunc(p.Orders.orders, rightPoint, func(o *izumi.IzumiOrderLensPopulatedOrder, point *big.Int) int { return o.Point.Cmp(point) })
	orders = append(orders, p.Orders.orders[left:right]...)
	if rightOk {
		order := p.Orders.orders[right]
		order.DeltaLiquidity = new(big.Int).Sub(order.DeltaLiquidity, delta)
		if order.DeltaLiquidity.Cmp(constants.BigZero) != 0 {
			orders = append(orders, order)
		}
		right++
	} else {
		orders = append(orders, &izumi.IzumiOrderLensPopulatedOrder{
			Point:          rightPoint,
			DeltaLiquidity: new(big.Int).Neg(delta),
			SellingX:       new(big.Int),
			SellingY:       new(big.Int),
		})
	}
	orders = append(orders, p.Orders.orders[right:]...)

	liquidity := p.Liquidity
	liquidityX := p.LiquidityX
	if leftPoint.Cmp(p.CurrentPoint) <= 0 && rightPoint.Cmp(p.CurrentPoint) > 0 {
		if delta.Sign() >= 0 {
			// mint
			if mulDivCeil(delta, p.SqrtPrice96, constants.Q96).Cmp(constants.BigZero) > 0 {
				liquidity = new(big.Int).Add(liquidity, delta)
			}
		} else {
			// burn
			liquidityY := new(big.Int).Sub(p.Liquidity, p.LiquidityX)
			abs := new(big.Int).Abs(delta)
			yc := math.BigMin(liquidityY, abs)
			xc := new(big.Int).Sub(abs, liquidityY)
			if mulDivFloor(yc, p.SqrtPrice96, constants.Q96).Cmp(constants.BigZero) > 0 &&
				mulDivFloor(xc, constants.Q96, p.SqrtPrice96).Cmp(constants.BigZero) > 0 {
				liquidity = new(big.Int).Add(liquidity, delta)
				liquidityX = new(big.Int).Sub(liquidityX, xc)
			}
		}
	}

	return &izumiPoolState{
		SqrtPrice96:  p.SqrtPrice96,
		CurrentPoint: p.CurrentPoint,
		Liquidity:    liquidity,
		LiquidityX:   liquidityX,
		PointDelta:   p.PointDelta,
		Fee:          p.Fee,
		Orders:       izumiOrdersFrom(orders).ensure(liquidity, p.CurrentPoint),
		LowestPoint:  p.LowestPoint,
		HighestPoint: p.HighestPoint,
	}, nil
}

func (p *izumiPoolState) onSwap(zeroForOne bool, input, point *big.Int) (*izumiPoolState, error) {
	if point.Cmp(p.LowestPoint) < 0 || point.Cmp(p.HighestPoint) > 0 {
		return nil, state.ErrInvalidLogReceived
	}
	swap := p.swap(zeroForOne, input)
	if point != nil && swap.point.Cmp(point) != 0 {
		return nil, errors.New("mismatch current points of izumi swap")
	}
	return &izumiPoolState{
		SqrtPrice96:  swap.sqrtPrice96,
		CurrentPoint: point,
		Liquidity:    swap.liquidity,
		LiquidityX:   swap.liquidityX,
		PointDelta:   p.PointDelta,
		Fee:          p.Fee,
		Orders:       p.Orders,
		LowestPoint:  p.LowestPoint,
		HighestPoint: p.HighestPoint,
	}, nil
}

type izumiState struct {
	Pool     *izumiPoolState `json:"pool"`
	BalanceX *big.Int        `json:"b0"`
	BalanceY *big.Int        `json:"b1"`
}

func (s *izumiState) compute(zeroForOne bool, amount *big.Int) *big.Int {
	st := s.Pool.swap(zeroForOne, amount)
	var targetBalance *big.Int
	if zeroForOne {
		targetBalance = s.BalanceY
	} else {
		targetBalance = s.BalanceX
	}
	if st.output.Cmp(targetBalance) > 0 {
		return constants.BigZero
	}
	return st.output
}
