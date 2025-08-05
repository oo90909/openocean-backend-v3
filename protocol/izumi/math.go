package izumi

import (
	gomath "math"
	"math/big"
	"slices"

	"backend.v3/constants"
	umath "backend.v3/protocol/uniswap/math"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/holiman/uint256"
)

var (
	hightestPoint = big.NewInt(800000)
	lowestPoint   = new(big.Int).Neg(hightestPoint)

	sqrtRate96, _ = new(big.Int).SetString("79232123823359799118286999568", 10) // fixed LogPowMath.getSqrtPrice(1)

	getSqrtPrice       = umath.GetSqrtRatioAtTick
	mulDivFloor        = umath.MulDivRoundingDown
	mulDivCeil         = umath.MulDivRoundingUp
	mostSignificantBit = umath.MostSignificantBit

	fd = constants.BigPows[6]
)

type cursor struct {
	currentPoint *big.Int
	liquidityIdx int
	liquid       bool
	sellingIdx   int
	limit        bool
}

func (o *izumiOrders) next(zeroForOne bool, currentPoint *big.Int) *cursor {
	c := &cursor{currentPoint: currentPoint}
	var ok bool

	c.liquidityIdx, ok = slices.BinarySearchFunc(o.LiquidityDeltaPoint, currentPoint, func(p1, p2 *big.Int) int { return p1.Cmp(p2) })
	if !ok {
		c.liquidityIdx--
	}
	c.liquid = c.liquidityIdx >= 0 && o.LiquidityDeltaPoint[c.liquidityIdx].Cmp(currentPoint) == 0

	var sellingPoint []*big.Int
	if zeroForOne {
		sellingPoint = o.SellingYPoint
	} else {
		sellingPoint = o.SellingXPoint
	}
	c.sellingIdx, ok = slices.BinarySearchFunc(sellingPoint, currentPoint, func(p1, p2 *big.Int) int { return p1.Cmp(p2) })
	if !ok && zeroForOne {
		c.sellingIdx--
	}
	c.limit = c.sellingIdx >= 0 && c.sellingIdx < len(sellingPoint) && sellingPoint[c.sellingIdx].Cmp(currentPoint) == 0

	return c
}

func (o *izumiOrders) nextAgainst(zeroForOne bool, currentPoint *big.Int, c *cursor) *cursor {
	next := &cursor{currentPoint: currentPoint}

	var sellingPoint []*big.Int
	if zeroForOne {
		sellingPoint = o.SellingYPoint
	} else {
		sellingPoint = o.SellingXPoint
	}

	liquidityIdx := c.liquidityIdx
	sellingIdx := c.sellingIdx
	if zeroForOne {
		for liquidityIdx >= 0 && o.LiquidityDeltaPoint[liquidityIdx].Cmp(currentPoint) > 0 {
			liquidityIdx--
		}
		for sellingIdx >= 0 && sellingPoint[sellingIdx].Cmp(currentPoint) > 0 {
			sellingIdx--
		}
	} else {
		for liquidityIdx < len(o.LiquidityDeltaPoint) && o.LiquidityDeltaPoint[liquidityIdx].Cmp(currentPoint) <= 0 {
			liquidityIdx++
		}
		liquidityIdx--
		for sellingIdx < len(sellingPoint) && sellingPoint[sellingIdx].Cmp(currentPoint) < 0 {
			sellingIdx++
		}
	}

	next.liquidityIdx = liquidityIdx
	next.liquid = liquidityIdx >= 0 && o.LiquidityDeltaPoint[liquidityIdx].Cmp(currentPoint) == 0
	next.sellingIdx = sellingIdx
	next.limit = sellingIdx >= 0 && sellingIdx < len(sellingPoint) && sellingPoint[sellingIdx].Cmp(currentPoint) == 0

	return next
}

func (o *izumiOrders) nearestOneOrBoundary(zeroForOne bool, point, delta *big.Int, c *cursor) *big.Int {
	if zeroForOne {
		liquidityPoint, sellingPoint := lowestPoint, lowestPoint
		if c.liquidityIdx >= 0 {
			liquidityPoint = o.LiquidityDeltaPoint[c.liquidityIdx]
		}
		if c.sellingIdx >= 0 {
			sellingPoint = o.SellingYPoint[c.sellingIdx]
		}
		next := math.BigMax(liquidityPoint, sellingPoint)

		pt := int64(gomath.Floor(float64(point.Int64()) / float64(delta.Int64())))
		bit := (pt%256 + 256) % 256
		return math.BigMax(next, new(big.Int).Mul(big.NewInt(pt-bit), delta))
	}

	liquidityPoint, sellingPoint := hightestPoint, hightestPoint
	if c.liquidityIdx < len(o.Liquidity)-1 {
		liquidityPoint = o.LiquidityDeltaPoint[c.liquidityIdx+1]
	}
	sellingIdx := c.sellingIdx
	if c.limit {
		sellingIdx++
	}
	if sellingIdx < len(o.SellingX) {
		sellingPoint = o.SellingXPoint[sellingIdx]
	}
	next := math.BigMin(liquidityPoint, sellingPoint)
	pt := int64(gomath.Floor(float64(point.Int64())/float64(delta.Int64()))) + 1
	bit := (pt%256 + 256) % 256
	return math.BigMin(next, new(big.Int).Mul(big.NewInt(pt+255-bit), delta))
}

func (o *izumiOrders) selling(zeroForOne bool, sellingIdx int) *big.Int {
	if zeroForOne {
		return o.SellingY[sellingIdx]
	} else {
		return o.SellingX[sellingIdx]
	}
}

func (o *izumiOrders) pointLimit(zeroForOne bool) *big.Int {
	if zeroForOne {
		return math.BigMax(o.SellingYPoint[0], o.LiquidityDeltaPoint[0])
	} else {
		return math.BigMin(o.SellingXPoint[len(o.SellingXPoint)-1], o.LiquidityDeltaPoint[len(o.LiquidityDeltaPoint)-1])
	}
}

type swapState struct {
	finished    bool
	sqrtPrice96 *big.Int
	point       *big.Int
	liquidity   *big.Int
	liquidityX  *big.Int
	output      *big.Int
}

func (s *swapState) priceLiquidityAt(zeroForOne bool, amount, sqrtPrice, liquidity, liquidityX *big.Int) (cost, acquire *big.Int) {
	if zeroForOne {
		max := mulDivFloor(amount, sqrtPrice, constants.Q96)
		transform := math.BigMin(max, new(big.Int).Sub(liquidity, liquidityX))
		cost = mulDivCeil(transform, constants.Q96, sqrtPrice)
		acquire = mulDivFloor(transform, sqrtPrice, constants.Q96)
		s.liquidityX = transform.Add(liquidityX, transform)
	} else {
		max := mulDivFloor(amount, constants.Q96, sqrtPrice)
		transform := math.BigMin(max, new(big.Int).Set(liquidityX))
		cost = mulDivCeil(transform, sqrtPrice, constants.Q96)
		acquire = mulDivFloor(transform, constants.Q96, sqrtPrice)
		s.liquidityX = transform.Sub(liquidityX, transform)
	}
	return
}

func (s *swapState) rangeAt(zeroForOne bool, amount, pointLimit *big.Int) (cost, acquire *big.Int) {
	amount = new(big.Int).Set(amount)
	cost = new(big.Int)
	acquire = new(big.Int)
	if s.liquidityX.Cmp(s.liquidity) < 0 {
		if !zeroForOne || s.liquidityX.Cmp(constants.BigZero) != 0 || pointLimit.Cmp(s.point) == 0 {
			cost, acquire = s.priceLiquidityAt(zeroForOne, amount, s.sqrtPrice96, s.liquidity, s.liquidityX)
			if zeroForOne {
				if s.liquidityX.Cmp(s.liquidity) < 0 || cost.Cmp(amount) >= 0 {
					s.finished = true
					return
				} else {
					amount = amount.Sub(amount, cost)
				}
			} else {
				if s.liquidityX.Cmp(constants.BigZero) > 0 || cost.Cmp(amount) >= 0 {
					s.finished = true
					return
				} else {
					amount = amount.Sub(amount, cost)
					s.point = s.point.Add(s.point, constants.BigOne)
					if s.point.Cmp(pointLimit) == 0 {
						s.sqrtPrice96, _ = getSqrtPrice(int(pointLimit.Int64()))
						return
					}
					// sqrt(price) + sqrt(price) * (1.0001 - 1) == sqrt(price) * 1.0001
					s.sqrtPrice96 = s.sqrtPrice96.Add(s.sqrtPrice96, mulDivFloor(s.sqrtPrice96, new(big.Int).Sub(sqrtRate96, constants.Q96), constants.Q96))
				}
			}
		} else {
			s.point = s.point.Add(s.point, constants.BigOne)
			// sqrt(price) + sqrt(price) * (1.0001 - 1) == sqrt(price) * 1.0001
			s.sqrtPrice96 = s.sqrtPrice96.Add(s.sqrtPrice96, mulDivFloor(s.sqrtPrice96, new(big.Int).Sub(sqrtRate96, constants.Q96), constants.Q96))
		}
	}

	if zeroForOne {
		if pointLimit.Cmp(s.point) < 0 {
			costX, acquireY, point, sqrtPrice, complete := s.rangeComplete(zeroForOne, amount, pointLimit)
			cost = cost.Add(cost, costX)
			amount = amount.Sub(amount, costX)
			acquire = acquire.Add(acquire, acquireY)
			if complete {
				s.finished = amount.Cmp(constants.BigZero) == 0
				s.point = pointLimit
				s.sqrtPrice96, _ = getSqrtPrice(int(pointLimit.Int64()))
				s.liquidityX = s.liquidity
			} else {
				costX, acquireY = s.priceLiquidityAt(zeroForOne, amount, sqrtPrice, s.liquidity, constants.BigZero)
				cost = cost.Add(cost, costX)
				acquire = acquire.Add(acquire, acquireY)
				s.finished = true
				s.sqrtPrice96 = sqrtPrice
				s.point = point
			}
		}
	} else {
		costY, acquireX, point, sqrtPrice, complete := s.rangeComplete(zeroForOne, amount, pointLimit)
		cost = cost.Add(cost, costY)
		amount = amount.Sub(amount, costY)
		acquire = acquire.Add(acquire, acquireX)
		if complete {
			s.finished = amount.Cmp(constants.BigZero) == 0
			s.point = pointLimit
			s.sqrtPrice96, _ = getSqrtPrice(int(pointLimit.Int64()))
		} else {
			costY, acquireX = s.priceLiquidityAt(zeroForOne, amount, sqrtPrice, nil, s.liquidity)
			cost = cost.Add(cost, costY)
			acquire = acquire.Add(acquire, acquireX)
			s.finished = true
			s.sqrtPrice96 = sqrtPrice
			s.point = point
		}
	}

	return
}

func (s *swapState) rangeComplete(zeroForOne bool, amount, pointLimit *big.Int) (cost, acquire, point, sqrtPrice *big.Int, complete bool) {
	var pointLeft, pointRight *big.Int
	var sqrtPriceLeft, sqrtPriceRight *big.Int
	if zeroForOne {
		pointLeft = pointLimit
		pointRight = s.point
		sqrtPriceLeft, _ = getSqrtPrice(int(pointLeft.Int64()))
		sqrtPriceRight = s.sqrtPrice96
	} else {
		pointLeft = s.point
		pointRight = pointLimit
		sqrtPriceLeft = s.sqrtPrice96
		sqrtPriceRight, _ = getSqrtPrice(int(pointRight.Int64()))
	}

	if zeroForOne {
		price := mulDivCeil(sqrtPriceRight, constants.Q96, sqrtRate96)
		t, _ := getSqrtPrice(int(pointRight.Int64() - pointLeft.Int64()))
		max := mulDivCeil(s.liquidity, t.Sub(t, constants.Q96), new(big.Int).Sub(sqrtPriceRight, price))
		if max.Cmp(amount) <= 0 {
			cost = max
			acquire = getAmountY(s.liquidity, sqrtPriceLeft, sqrtPriceRight, false)
			complete = true
		} else {
			t = t.Add(mulDivFloor(amount, t.Sub(sqrtPriceRight, price), s.liquidity), constants.Q96)
			log := logSqrtPriceFloor(t)
			point = math.BigMax(math.BigMin(new(big.Int).Sub(pointRight, log), pointRight), new(big.Int).Add(pointLeft, constants.BigOne))

			if point.Cmp(pointRight) == 0 {
				cost = new(big.Int)
				acquire = new(big.Int)
				point = new(big.Int).Sub(point, constants.BigOne)
				sqrtPrice, _ = getSqrtPrice(int(point.Int64()))
			} else {
				t, _ = getSqrtPrice(int(pointRight.Int64()) - int(point.Int64()))
				cost = mulDivCeil(s.liquidity, t.Sub(t, constants.Q96), price.Sub(sqrtPriceRight, price))
				cost = math.BigMin(cost, amount)
				point = new(big.Int).Sub(point, constants.BigOne)
				sqrtPrice, _ = getSqrtPrice(int(point.Int64()))

				t = t.Add(sqrtPrice, mulDivFloor(sqrtPrice, new(big.Int).Sub(sqrtRate96, constants.Q96), constants.Q96))
				acquire = getAmountY(s.liquidity, t, sqrtPriceRight, false)
			}
		}
	} else {
		max := getAmountY(s.liquidity, sqrtPriceLeft, sqrtPriceRight, true)
		if max.Cmp(amount) <= 0 {
			cost = max
			acquire = getAmountX(s.liquidity, pointLeft, pointRight, sqrtPriceRight, false)
			complete = true
		} else {
			sqrtPrice = new(big.Int).Add(mulDivFloor(amount, new(big.Int).Sub(sqrtRate96, constants.Q96), s.liquidity), sqrtPriceLeft)
			point = logSqrtPriceFloor(sqrtPrice)
			point = math.BigMin(math.BigMax(pointLeft, point), new(big.Int).Sub(pointRight, constants.BigOne))
			sqrtPrice, _ = getSqrtPrice(int(point.Int64()))

			if point.Cmp(pointLeft) == 0 {
				cost = new(big.Int)
				acquire = new(big.Int)
				return
			}
			cost = getAmountY(s.liquidity, sqrtPriceLeft, sqrtPrice, true)
			cost = math.BigMin(cost, amount)
			acquire = getAmountX(s.liquidity, pointLeft, point, sqrtPrice, false)
		}
	}

	return
}

var (
	log1, _ = new(big.Int).SetString("255738958999603826347141", 10)
	log2, _ = new(big.Int).SetString("3402992956809132418596140100660247210", 10)
	log3, _ = new(big.Int).SetString("291339464771989622907027621153398088495", 10)
)

func logSqrtPriceFloor(sqrtPrice *big.Int) *big.Int {
	sqrtPriceX128 := new(big.Int).Lsh(sqrtPrice, 32)
	msb, _ := mostSignificantBit(uint256.MustFromBig(sqrtPriceX128))
	var r *big.Int
	if msb >= 128 {
		r = new(big.Int).Rsh(sqrtPriceX128, uint(msb)-127)
	} else {
		r = new(big.Int).Lsh(sqrtPriceX128, 127-uint(msb))
	}
	log := new(big.Int).Lsh(big.NewInt(msb-128), 64)

	for i := 0; i < 14; i++ {
		r = r.Rsh(r.Mul(r, r), 127)
		f := new(big.Int).Rsh(r, 128)
		log = log.Or(log, new(big.Int).Lsh(f, 63-uint(i)))
		r = r.Rsh(r, uint(f.Uint64()))
	}

	log = log.Mul(log, log1)
	pointLow := new(big.Int).Rsh(new(big.Int).Sub(log, log2), 128)
	pointHigh := new(big.Int).Rsh(new(big.Int).Add(log, log3), 128)
	if pointLow.Cmp(pointHigh) == 0 {
		return pointLow
	}
	price, _ := getSqrtPrice(int(pointHigh.Int64()))
	if price.Cmp(sqrtPrice) <= 0 {
		return pointHigh
	}
	return pointLow
}

func getAmountX(liquidity, pointLeft, pointRight, sqrtPriceRight *big.Int, upper bool) *big.Int {
	price, _ := getSqrtPrice(int(pointRight.Int64()) - int(pointLeft.Int64()))
	numerator := price.Sub(price, constants.Q96)
	denominator := new(big.Int).Sub(sqrtPriceRight, mulDivFloor(sqrtPriceRight, constants.Q96, sqrtRate96))
	if upper {
		return mulDivCeil(liquidity, numerator, denominator)
	}
	return mulDivFloor(liquidity, numerator, denominator)
}

func getAmountY(liquidity, sqrtPriceLeft, sqrtPriceRight *big.Int, upper bool) *big.Int {
	numerator := new(big.Int).Sub(sqrtPriceRight, sqrtPriceLeft)
	denominator := new(big.Int).Sub(sqrtRate96, constants.Q96)
	if upper {
		return mulDivCeil(liquidity, numerator, denominator)
	}
	return mulDivFloor(liquidity, numerator, denominator)
}

func (s *izumiPoolState) swap(zeroForOne bool, amount *big.Int) (st swapState) {
	st.sqrtPrice96 = new(big.Int).Set(s.SqrtPrice96)
	st.point = new(big.Int).Set(s.CurrentPoint)
	st.liquidity = new(big.Int).Set(s.Liquidity)
	st.liquidityX = new(big.Int).Set(s.LiquidityX)
	st.output = new(big.Int)

	orders := s.Orders
	c := orders.next(zeroForOne, st.point)
	if len(orders.LiquidityDeltaPoint) == 0 ||
		s.CurrentPoint.Cmp(orders.LiquidityDeltaPoint[0]) < 0 ||
		s.CurrentPoint.Cmp(orders.LiquidityDeltaPoint[len(orders.LiquidityDeltaPoint)-1]) > 0 {
		return
	}
	amount = new(big.Int).Set(amount)
	pointDelta := s.PointDelta
	fee := s.Fee
	fn := new(big.Int).Sub(fd, fee)

	for pointLimit := orders.pointLimit(zeroForOne); zeroForOne == (pointLimit.Cmp(st.point) <= 0) && !st.finished; {
		if c.limit {
			// clear limit order first
			amountWithoutFee := mulDivFloor(amount, fn, fd)
			if amountWithoutFee.Cmp(constants.BigZero) > 0 {
				selling := orders.selling(zeroForOne, c.sellingIdx)
				cost, acquire := limitPrice(zeroForOne, amountWithoutFee, st.sqrtPrice96, selling)
				if acquire.Cmp(selling) < 0 || cost.Cmp(amountWithoutFee) >= 0 {
					st.output = acquire
					break
				} else {
					cost = cost.Add(cost, mulDivCeil(cost, fee, fn))
					amount = amount.Sub(amount, cost)
					st.output = st.output.Add(st.output, acquire)
				}
			} else {
				break
			}
		}

		start := new(big.Int).Sub(st.point, constants.BigOne)
		if zeroForOne && c.liquid {
			amountWithoutFee := mulDivFloor(amount, fn, fd)
			if amountWithoutFee.Cmp(constants.BigZero) > 0 {
				if st.liquidity.Cmp(constants.BigZero) > 0 {
					cost, acquire := st.rangeAt(zeroForOne, amountWithoutFee, st.point)
					st.output = st.output.Add(st.output, acquire)
					if st.finished || st.point.Cmp(pointLimit) < 0 {
						break
					}
					cost = cost.Add(cost, mulDivCeil(cost, fee, fn))
					amount = amount.Sub(amount, cost)
				}
				if !st.finished {
					st.point = new(big.Int).Sub(st.point, constants.BigOne)
					if st.point.Cmp(pointLimit) < 0 {
						break
					}
					st.sqrtPrice96, _ = getSqrtPrice(int(st.point.Int64()))
					c = orders.nextAgainst(zeroForOne, st.point, c)
					st.liquidity = orders.Liquidity[c.liquidityIdx]
					st.liquidityX = new(big.Int)
				}
			}
		}

		if zeroForOne {
			c = orders.nextAgainst(zeroForOne, start, c)
			next := math.BigMax(pointLimit, orders.nearestOneOrBoundary(zeroForOne, start, pointDelta, c))
			if st.liquidity.Cmp(constants.BigZero) == 0 {
				st.point = next
				st.sqrtPrice96, _ = getSqrtPrice(int(st.point.Int64()))
				c = orders.nextAgainst(zeroForOne, st.point, c)
			} else {
				amountWithoutFee := mulDivFloor(amount, fn, fd)
				if amountWithoutFee.Cmp(constants.BigZero) > 0 {
					cost, acquire := st.rangeAt(zeroForOne, amountWithoutFee, next)
					st.output = st.output.Add(st.output, acquire)
					if !st.finished {
						cost = cost.Add(cost, mulDivCeil(cost, fee, fn))
						amount = amount.Sub(amount, cost)
					}
				} else {
					st.finished = true
				}
				c = orders.nextAgainst(zeroForOne, st.point, c)
				st.liquidity = orders.Liquidity[c.liquidityIdx]
				if st.point.Cmp(pointLimit) <= 0 {
					break
				}
			}
		} else {
			next := math.BigMin(orders.nearestOneOrBoundary(zeroForOne, st.point, pointDelta, c), pointLimit)
			if st.liquidity.Cmp(constants.BigZero) == 0 {
				st.point = next
				st.sqrtPrice96, _ = getSqrtPrice(int(st.point.Int64()))
				c = orders.nextAgainst(zeroForOne, st.point, c)
				st.liquidity = orders.Liquidity[c.liquidityIdx]
				st.liquidityX = new(big.Int).Set(st.liquidity)
			} else {
				amountWithoutFee := mulDivFloor(amount, fn, fd)
				if amountWithoutFee.Cmp(constants.BigZero) > 0 {
					cost, acquire := st.rangeAt(zeroForOne, amountWithoutFee, next)
					st.output = st.output.Add(st.output, acquire)
					if !st.finished {
						cost = cost.Add(cost, mulDivCeil(cost, fee, fn))
						amount = amount.Sub(amount, cost)
					}
				} else {
					st.finished = true
				}
				if st.point.Cmp(next) == 0 {
					c = orders.nextAgainst(zeroForOne, st.point, c)
					st.liquidity = orders.Liquidity[c.liquidityIdx]
					st.liquidityX = new(big.Int).Set(st.liquidity)
				} else {
					st.finished = true
				}
			}
		}
	}
	return
}

func limitPrice(zeroForOne bool, amount, sqrtPrice, selling *big.Int) (cost, acquire *big.Int) {
	if zeroForOne {
		acquire = mulDivFloor(mulDivFloor(amount, sqrtPrice, constants.Q96), sqrtPrice, constants.Q96)
		acquire = math.BigMin(acquire, selling)
		cost = mulDivCeil(mulDivCeil(acquire, constants.Q96, sqrtPrice), constants.Q96, sqrtPrice)
	} else {
		acquire = mulDivFloor(mulDivFloor(amount, constants.Q96, sqrtPrice), constants.Q96, sqrtPrice)
		acquire = math.BigMin(acquire, selling)
		cost = mulDivCeil(mulDivCeil(acquire, sqrtPrice, constants.Q96), sqrtPrice, constants.Q96)
	}
	return
}
