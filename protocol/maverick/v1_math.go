package maverick

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/abdk"
	umath "backend.v3/protocol/uniswap/math"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/holiman/uint256"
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
	OneU256          = uint256.MustFromBig(One)
)

var (
	CompareConst1 = uint256.MustFromHex("0xfffcb933bd6fad9d3af5f0b9f25db4d6")
	CompareConst2 = uint256.MustFromHex("0x100000000000000000000000000000000")

	MulConst1  = uint256.MustFromHex("0xfff97272373d41fd789c8cb37ffcaa1c")
	MulConst2  = uint256.MustFromHex("0xfff2e50f5f656ac9229c67059486f389")
	MulConst3  = uint256.MustFromHex("0xffe5caca7e10e81259b3cddc7a064941")
	MulConst4  = uint256.MustFromHex("0xffcb9843d60f67b19e8887e0bd251eb7")
	MulConst5  = uint256.MustFromHex("0xff973b41fa98cd2e57b660be99eb2c4a")
	MulConst6  = uint256.MustFromHex("0xff2ea16466c9838804e327cb417cafcb")
	MulConst7  = uint256.MustFromHex("0xfe5dee046a99d51e2cc356c2f617dbe0")
	MulConst8  = uint256.MustFromHex("0xfcbe86c7900aecf64236ab31f1f9dcb5")
	MulConst9  = uint256.MustFromHex("0xf987a7253ac4d9194200696907cf2e37")
	MulConst10 = uint256.MustFromHex("0xf3392b0822b88206f8abe8a3b44dd9be")
	MulConst11 = uint256.MustFromHex("0xe7159475a2c578ef4f1d17b2b235d480")
	MulConst12 = uint256.MustFromHex("0xd097f3bdfd254ee83bdd3f248e7e785e")
	MulConst13 = uint256.MustFromHex("0xa9f746462d8f7dd10e744d913d033333")
	MulConst14 = uint256.MustFromHex("0x70d869a156ddd32a39e257bc3f50aa9b")
	MulConst15 = uint256.MustFromHex("0x31be135f97da6e09a19dc367e3b6da40")
	MulConst16 = uint256.MustFromHex("0x9aa508b5b7e5a9780b0cc4e25d61a56")
	MulConst17 = uint256.MustFromHex("0x5d6af8dedbcb3a6ccb7ce618d14225")
	MulConst18 = uint256.MustFromHex("0x2216e584f630389b2052b8db590e")
	MulConst19 = uint256.MustFromHex("0x48a1703920644d4030024fe")
	MulConst20 = uint256.MustFromHex("0x149b34ee7b4532")

	MulConst, _ = new(big.Int).SetString("499999999999999999", 0)
)

func amountToBin(protocolFeeRatio, deltaInErc, feeBases *big.Int) *big.Int {
	if protocolFeeRatio.Sign() != 0 {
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
	return tickPriceU256(int(activeTick.Int64() * tickSpacing.Int64())).ToBig()
}

func tickPriceU256(tick int) *abis.Uint256 {
	absTick := tick
	if tick < 0 {
		absTick = -tick
	}
	if absTick > int(MaxTick.Int64()) {
		panic("tick is larger than max tick")
	}

	var ratio *abis.Uint256
	if absTick&0x1 != 0 {
		ratio = new(abis.Uint256).Set(CompareConst1)
	} else {
		ratio = new(abis.Uint256).Set(CompareConst2)
	}

	if (absTick & 0x2) != 0 {
		ratio.Mul(ratio, MulConst1)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x4) != 0 {
		ratio.Mul(ratio, MulConst2)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x8) != 0 {
		ratio.Mul(ratio, MulConst3)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x10) != 0 {
		ratio.Mul(ratio, MulConst4)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x20) != 0 {
		ratio.Mul(ratio, MulConst5)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x40) != 0 {
		ratio.Mul(ratio, MulConst6)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x80) != 0 {
		ratio.Mul(ratio, MulConst7)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x100) != 0 {
		ratio.Mul(ratio, MulConst8)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x200) != 0 {
		ratio.Mul(ratio, MulConst9)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x400) != 0 {
		ratio.Mul(ratio, MulConst10)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x800) != 0 {
		ratio.Mul(ratio, MulConst11)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x1000) != 0 {
		ratio.Mul(ratio, MulConst12)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x2000) != 0 {
		ratio.Mul(ratio, MulConst13)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x4000) != 0 {
		ratio.Mul(ratio, MulConst14)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x8000) != 0 {
		ratio.Mul(ratio, MulConst15)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x10000) != 0 {
		ratio.Mul(ratio, MulConst16)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x20000) != 0 {
		ratio.Mul(ratio, MulConst17)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x40000) != 0 {
		ratio.Mul(ratio, MulConst18)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x80000) != 0 {
		ratio.Mul(ratio, MulConst19)
		ratio.Rsh(ratio, 128)
	}
	if (absTick & 0x100000) != 0 {
		ratio.Mul(ratio, MulConst20)
		ratio.Rsh(ratio, 128)
	}

	if tick > 0 {
		ratio.Div(constants.MaxU256, ratio)
	}
	return ratio.Mul(ratio, OneU256).Rsh(ratio, 128)
}

func getTickSqrtPriceAndL(reserve0, reserve1, sqrtLowerTickPrice, sqrtUpperTickPrice *big.Int) (*big.Int, *big.Int) {
	liquidity := getTickL(reserve0, reserve1, sqrtLowerTickPrice, sqrtUpperTickPrice)
	if liquidity.Sign() < 0 {
		panic("zero liquidity")
	}
	if reserve0.Sign() == 0 {
		return sqrtLowerTickPrice, liquidity
	}
	if reserve1.Sign() == 0 {
		return sqrtUpperTickPrice, liquidity
	}
	lower := mul(liquidity, sqrtLowerTickPrice)
	upper := div(liquidity, sqrtUpperTickPrice)
	sqrtPrice := sqrt(div(lower.Add(reserve0, lower), upper.Add(reserve1, upper)))
	return sqrtPrice, liquidity
}

func getTickL(reserve0, reserve1, sqrtLowerTickPrice, sqrtUpperTickPrice *big.Int) *big.Int {
	var shift uint
	if new(big.Int).Rsh(reserve0, 60).Sign() == 0 && new(big.Int).Rsh(reserve1, 60).Sign() == 0 {
		shift = 40
		reserve0 = new(big.Int).Lsh(reserve0, shift)
		reserve1 = new(big.Int).Lsh(reserve1, shift)
	}

	b := new(big.Int).Add(div(reserve0, sqrtUpperTickPrice), mul(reserve1, sqrtLowerTickPrice))
	if reserve0.Sign() == 0 || reserve1.Sign() == 0 {
		result := new(big.Int).Sub(sqrtUpperTickPrice, sqrtLowerTickPrice)
		result = mulDiv(b, sqrtUpperTickPrice, result, false)
		result = result.Rsh(result, shift)
		return result
	}
	b = b.Rsh(b, 1)
	diff := new(big.Int).Sub(sqrtUpperTickPrice, sqrtLowerTickPrice)
	result := mulDiv(mul(reserve1, reserve0), diff, sqrtUpperTickPrice, false)
	result = sqrt(result.Add(result, mul(b, b)))
	result = mulDiv(result.Add(b, result), sqrtUpperTickPrice, diff, false)
	result = result.Rsh(result, shift)
	return result
}

func lsb(x *big.Int) *big.Int {
	r, _ := umath.LeastSignificantBit(uint256.MustFromBig(x))
	return big.NewInt(r)
}

func msb(x *big.Int) *big.Int {
	r, _ := umath.MostSignificantBit(uint256.MustFromBig(x))
	return big.NewInt(r)
}

func mulDiv(a, b, c *big.Int, ceiling bool) *big.Int {
	product := new(big.Int).Mul(a, b)
	if product.Sign() != 0 {
		mod := new(big.Int)
		product, mod = product.QuoRem(product, c, mod)
		if ceiling && mod.Sign() != 0 {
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
	if a.Sign() == 0 {
		return new(big.Int)
	} else {
		c := new(big.Int).Mul(a, One)
		return c.Quo(c, b)
	}
}

func sqrt(x *big.Int) *big.Int {
	if x.Sign() == 0 {
		return new(big.Int)
	}
	return abdk.Sqrt(new(big.Int).Mul(x, Unit))
}

func bigMin(a, b *big.Int) *big.Int {
	if a.Cmp(b) < 0 {
		return a
	}
	return b
}

func bigMax(a, b *big.Int) *big.Int {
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
	if product.Sign() != 0 {
		product = product.Abs(product).Sub(product, constants.BigOne).Quo(product, One).Add(product, constants.BigOne)
		if neg {
			product = product.Neg(product)
		}
	}
	return product
}

func mulDownFixed(a, b *big.Int) *big.Int {
	var product = new(big.Int).Mul(a, b)
	return product.Quo(product, One)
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
