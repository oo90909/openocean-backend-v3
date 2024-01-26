package maverick

import (
	"math/big"

	"backend.v3/constants"
	umath "backend.v3/protocol/uniswap/math"
	"github.com/ethereum/go-ethereum/common/math"
)

var (
	Kinds            = big.NewInt(4)
	OffsetMask       = big.NewInt(255)
	MaxSwapIteration = 50
	WordSize         = big.NewInt(256)
	BitMask          = new(big.Int).Set(math.MaxBig256)
	Mask             = big.NewInt(15)
	One              = constants.BigPows[18]
	Unit             = constants.BigPows[18]
	MaxTick          = big.NewInt(460540)
)

var (
	CompareConst1, _ = new(big.Int).SetString("0xfffcb933bd6fad9d3af5f0b9f25db4d6", 0)
	CompareConst2, _ = new(big.Int).SetString("0x100000000000000000000000000000000", 0)

	MulConst1, _  = new(big.Int).SetString("0xfff97272373d41fd789c8cb37ffcaa1c", 0)
	MulConst2, _  = new(big.Int).SetString("0xfff2e50f5f656ac9229c67059486f389", 0)
	MulConst3, _  = new(big.Int).SetString("0xffe5caca7e10e81259b3cddc7a064941", 0)
	MulConst4, _  = new(big.Int).SetString("0xffcb9843d60f67b19e8887e0bd251eb7", 0)
	MulConst5, _  = new(big.Int).SetString("0xff973b41fa98cd2e57b660be99eb2c4a", 0)
	MulConst6, _  = new(big.Int).SetString("0xff2ea16466c9838804e327cb417cafcb", 0)
	MulConst7, _  = new(big.Int).SetString("0xfe5dee046a99d51e2cc356c2f617dbe0", 0)
	MulConst8, _  = new(big.Int).SetString("0xfcbe86c7900aecf64236ab31f1f9dcb5", 0)
	MulConst9, _  = new(big.Int).SetString("0xf987a7253ac4d9194200696907cf2e37", 0)
	MulConst10, _ = new(big.Int).SetString("0xf3392b0822b88206f8abe8a3b44dd9be", 0)
	MulConst11, _ = new(big.Int).SetString("0xe7159475a2c578ef4f1d17b2b235d480", 0)
	MulConst12, _ = new(big.Int).SetString("0xd097f3bdfd254ee83bdd3f248e7e785e", 0)
	MulConst13, _ = new(big.Int).SetString("0xa9f746462d8f7dd10e744d913d033333", 0)
	MulConst14, _ = new(big.Int).SetString("0x70d869a156ddd32a39e257bc3f50aa9b", 0)
	MulConst15, _ = new(big.Int).SetString("0x31be135f97da6e09a19dc367e3b6da40", 0)
	MulConst16, _ = new(big.Int).SetString("0x9aa508b5b7e5a9780b0cc4e25d61a56", 0)
	MulConst17, _ = new(big.Int).SetString("0x5d6af8dedbcb3a6ccb7ce618d14225", 0)
	MulConst18, _ = new(big.Int).SetString("0x2216e584f630389b2052b8db590e", 0)
	MulConst19, _ = new(big.Int).SetString("0x48a1703920644d4030024fe", 0)
	MulConst20, _ = new(big.Int).SetString("0x149b34ee7b4532", 0)

	MulConst, _ = new(big.Int).SetString("499999999999999999", 0)
)

func amountToBin(protocolFeeRatio, deltaInErc, feeBases *big.Int) *big.Int {
	if protocolFeeRatio.Cmp(constants.BigZero) != 0 {
		t := mul(feeBases, new(big.Int).Mul(protocolFeeRatio, constants.BigPows[15]))
		return clip(deltaInErc, new(big.Int).Add(t, constants.BigOne))
	}
	return deltaInErc
}

func deltaAmount(liquidity, lowerSqrtPrice, upperSqrtPrice *big.Int, isA bool) *big.Int {
	if isA {
		return mul(liquidity, new(big.Int).Sub(upperSqrtPrice, lowerSqrtPrice))
	} else {
		return new(big.Int).Sub(div(liquidity, lowerSqrtPrice), div(liquidity, upperSqrtPrice))
	}
}

func tickPrice(tickSpacing *big.Int, activeTick *big.Int) *big.Int {
	tick := new(big.Int).Set(activeTick)
	tick = tick.Abs(tick).Mul(tick, tickSpacing)

	if tick.Cmp(MaxTick) > 0 {
		panic("tick is larger than max tick")
	}

	var ratio *big.Int
	if tick.Bit(0) != 0 {
		ratio = new(big.Int).Set(CompareConst1)
	} else {
		ratio = new(big.Int).Set(CompareConst2)
	}

	if tick.Bit(1) != 0 {
		ratio.Mul(ratio, MulConst1)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(2) != 0 {
		ratio.Mul(ratio, MulConst2)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(3) != 0 {
		ratio.Mul(ratio, MulConst3)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(4) != 0 {
		ratio.Mul(ratio, MulConst4)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(5) != 0 {
		ratio.Mul(ratio, MulConst5)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(6) != 0 {
		ratio.Mul(ratio, MulConst6)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(7) != 0 {
		ratio.Mul(ratio, MulConst7)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(8) != 0 {
		ratio.Mul(ratio, MulConst8)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(9) != 0 {
		ratio.Mul(ratio, MulConst9)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(10) != 0 {
		ratio.Mul(ratio, MulConst10)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(11) != 0 {
		ratio.Mul(ratio, MulConst11)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(12) != 0 {
		ratio.Mul(ratio, MulConst12)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(13) != 0 {
		ratio.Mul(ratio, MulConst13)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(14) != 0 {
		ratio.Mul(ratio, MulConst14)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(15) != 0 {
		ratio.Mul(ratio, MulConst15)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(16) != 0 {
		ratio.Mul(ratio, MulConst16)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(17) != 0 {
		ratio.Mul(ratio, MulConst17)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(18) != 0 {
		ratio.Mul(ratio, MulConst18)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(19) != 0 {
		ratio.Mul(ratio, MulConst19)
		ratio.Rsh(ratio, 128)
	}
	if tick.Bit(20) != 0 {
		ratio.Mul(ratio, MulConst20)
		ratio.Rsh(ratio, 128)
	}

	if activeTick.Cmp(constants.BigZero) > 0 {
		ratio.Div(math.MaxBig256, ratio)
	}
	return ratio.Mul(ratio, One).Rsh(ratio, 128)
}

func getTickSqrtPriceAndL(reserve0, reserve1, sqrtLowerTickPrice, sqrtUpperTickPrice *big.Int) (*big.Int, *big.Int) {
	liquidity := getTickL(reserve0, reserve1, sqrtLowerTickPrice, sqrtUpperTickPrice)
	if liquidity.Cmp(constants.BigZero) < 0 {
		panic("zero liquidity")
	}
	if reserve0.Cmp(constants.BigZero) == 0 {
		return sqrtLowerTickPrice, liquidity
	}
	if reserve1.Cmp(constants.BigZero) == 0 {
		return sqrtUpperTickPrice, liquidity
	}
	lower := mul(liquidity, sqrtLowerTickPrice)
	upper := div(liquidity, sqrtUpperTickPrice)
	sqrtPrice := sqrt(div(lower.Add(reserve0, lower), upper.Add(reserve1, upper)))
	return sqrtPrice, liquidity
}

func getTickL(reserve0, reserve1, sqrtLowerTickPrice, sqrtUpperTickPrice *big.Int) *big.Int {
	var shift uint
	if new(big.Int).Rsh(reserve0, 60).Cmp(constants.BigZero) == 0 && new(big.Int).Rsh(reserve1, 60).Cmp(constants.BigZero) == 0 {
		shift = 40
		reserve0 = new(big.Int).Lsh(reserve0, shift)
		reserve1 = new(big.Int).Lsh(reserve1, shift)
	}

	if reserve0.Cmp(constants.BigZero) == 0 || reserve1.Cmp(constants.BigZero) == 0 {
		b := new(big.Int).Add(div(reserve0, sqrtUpperTickPrice), mul(reserve1, sqrtLowerTickPrice))
		result := new(big.Int).Sub(sqrtUpperTickPrice, sqrtLowerTickPrice)
		result = mulDiv(b, sqrtUpperTickPrice, result, false)
		result = result.Rsh(result, shift)
		return result
	} else {
		b := new(big.Int).Add(div(reserve0, sqrtUpperTickPrice), mul(reserve1, sqrtLowerTickPrice))
		b = b.Rsh(b, 1)
		diff := new(big.Int).Sub(sqrtUpperTickPrice, sqrtLowerTickPrice)
		result := mulDiv(mul(reserve1, reserve0), diff, sqrtUpperTickPrice, false)
		result = sqrt(result.Add(result, mul(b, b)))
		result = mulDiv(result.Add(b, result), sqrtUpperTickPrice, diff, false)
		result = result.Rsh(result, shift)
		return result
	}
}

func lsb(x *big.Int) *big.Int {
	r, _ := umath.LeastSignificantBit(x)
	return big.NewInt(r)
}

func msb(x *big.Int) *big.Int {
	r, _ := umath.MostSignificantBit(x)
	return big.NewInt(r)
}

func mulDiv(a, b, c *big.Int, ceiling bool) *big.Int {
	product := new(big.Int).Mul(a, b)
	if product.Cmp(constants.BigZero) != 0 {
		mod := new(big.Int)
		product, mod = product.DivMod(product, c, mod)
		if ceiling && mod.Cmp(constants.BigZero) != 0 {
			product = product.Add(product, constants.BigOne)
		}
	}
	return product
}

func clip(x, y *big.Int) *big.Int {
	if x.Cmp(y) < 0 {
		return new(big.Int)
	}
	return new(big.Int).Sub(x, y)
}

func inv(a *big.Int) *big.Int {
	return div(One, a)
}

func div(a, b *big.Int) *big.Int {
	return divDownFixed(a, b)
}

func divDownFixed(a, b *big.Int) *big.Int {
	if a.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	} else {
		c := new(big.Int).Mul(a, One)
		return c.Div(c, b)
	}
}

func sqrt(x *big.Int) *big.Int {
	if x.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	}
	x = new(big.Int).Mul(x, Unit)

	// Set the initial guess to the least power of two that is greater than or equal to sqrt(x).
	guess := new(big.Int).Set(x)
	result := big.NewInt(1)
	aux := new(big.Int)
	for _, power := range []int64{64, 32, 16, 8, 4, 2, 1} {
		if power == 1 {
			if guess.Cmp(aux.SetInt64(8)) >= 0 {
				result.Lsh(result, 1)
			}
		} else {
			if guess.Cmp(aux.Lsh(constants.BigOne, uint(power*2))) >= 0 {
				guess.Rsh(guess, uint(power*2))
				result.Lsh(result, uint(power))
			}
		}
	}

	roundDown := new(big.Int)
	for i := 0; i < 7; i++ { // Seven iterations should be enough
		roundDown.Div(x, result)
		result.Add(result, roundDown).Rsh(result, 1)
	}
	if result.Cmp(roundDown.Div(x, result)) >= 0 {
		return roundDown
	}
	return result
}

func min(a, b *big.Int) *big.Int {
	if a.Cmp(b) < 0 {
		return a
	}
	return b
}

func max(a, b *big.Int) *big.Int {
	if a.Cmp(b) > 0 {
		return a
	}
	return b
}

func mul(a, b *big.Int) *big.Int {
	mod := new(big.Int).Mul(a, b)
	mod = mod.Abs(mod).Mod(mod, Unit)
	if mod.Cmp(MulConst) > 0 {
		return mulUpFixed(a, b)
	} else {
		return mulDownFixed(a, b)
	}
}

func mulUpFixed(a, b *big.Int) *big.Int {
	product := new(big.Int).Mul(a, b)
	neg := product.Sign() == -1
	if product.Cmp(constants.BigZero) != 0 {
		product = product.Abs(product).Sub(product, constants.BigOne).Div(product, One).Add(product, constants.BigOne)
		if neg {
			product = product.Neg(product)
		}
	}
	return product
}

func mulDownFixed(a, b *big.Int) *big.Int {
	var product = new(big.Int).Mul(a, b)
	return product.Div(product, One)
}

func scaleFrom(amount *big.Int, decimals uint8) *big.Int {
	if decimals == 18 {
		return amount
	} else if decimals < 18 {
		return mulUpFixed(amount, constants.BigPows[36-decimals])
	} else {
		return divDownFixed(amount, constants.BigPows[decimals])
	}
}

func scaleTo(amount *big.Int, decimals uint8) *big.Int {
	if decimals == 18 {
		return amount
	} else if decimals < 18 {
		return divDownFixed(amount, constants.BigPows[36-decimals])
	} else {
		return mulDownFixed(amount, constants.BigPows[decimals])
	}
}
