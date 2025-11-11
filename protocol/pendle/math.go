package pendle

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var (
	x0, _  = new(big.Int).SetString("128000000000000000000", 10)                                    // 2^7
	a0, _  = new(big.Int).SetString("38877084059945950922200000000000000000000000000000000000", 10) // e^(x0) (no decimals)
	x1, _  = new(big.Int).SetString("64000000000000000000", 10)                                     // 2^6
	a1, _  = new(big.Int).SetString("6235149080811616882910000000", 10)                             // e^(x1) (no decimals)
	x2, _  = new(big.Int).SetString("3200000000000000000000", 10)                                   // 2^5
	a2, _  = new(big.Int).SetString("7896296018268069516100000000000000", 10)                       // e^(x2)
	x3, _  = new(big.Int).SetString("1600000000000000000000", 10)                                   // 2^4
	a3, _  = new(big.Int).SetString("888611052050787263676000000", 10)                              // e^(x3)
	x4, _  = new(big.Int).SetString("800000000000000000000", 10)                                    // 2^3
	a4, _  = new(big.Int).SetString("298095798704172827474000", 10)                                 // e^(x4)
	x5, _  = new(big.Int).SetString("400000000000000000000", 10)                                    // 2^2
	a5, _  = new(big.Int).SetString("5459815003314423907810", 10)                                   // e^(x5)
	x6, _  = new(big.Int).SetString("200000000000000000000", 10)                                    // 2^1
	a6, _  = new(big.Int).SetString("738905609893065022723", 10)                                    // e^(x6)
	x7, _  = new(big.Int).SetString("100000000000000000000", 10)                                    // 2^0
	a7, _  = new(big.Int).SetString("271828182845904523536", 10)                                    // e^(x7)
	x8, _  = new(big.Int).SetString("50000000000000000000", 10)                                     // 2^-1
	a8, _  = new(big.Int).SetString("164872127070012814685", 10)                                    // e^(x8)
	x9, _  = new(big.Int).SetString("25000000000000000000", 10)                                     // 2^-2
	a9, _  = new(big.Int).SetString("128402541668774148407", 10)                                    // e^(x9)
	x10, _ = new(big.Int).SetString("12500000000000000000", 10)                                     // 2^-3
	a10, _ = new(big.Int).SetString("113314845306682631683", 10)                                    // e^(x10)
	x11, _ = new(big.Int).SetString("6250000000000000000", 10)                                      // 2^-4
	a11, _ = new(big.Int).SetString("106449445891785942956", 10)                                    // e^(x11)

	ln36LowerBound = new(big.Int).Sub(ONE, big.NewInt(100000000000000000))
	ln36UpperBound = new(big.Int).Add(ONE, big.NewInt(100000000000000000))

	minNaturalExponent, _ = new(big.Int).SetString("-41000000000000000000", 10)
	maxNaturalExponent, _ = new(big.Int).SetString("130000000000000000000", 10)

	THREESIXPOW = new(big.Int).Exp(big.NewInt(10), big.NewInt(36), nil) //constants.BigPows[36]
	TWENTYPOW   = new(big.Int).Exp(big.NewInt(10), big.NewInt(20), nil) //constants.BigPows[36]
)

func exp(x *big.Int) *big.Int {
	if x.Cmp(minNaturalExponent) < 0 || x.Cmp(maxNaturalExponent) > 0 || x == nil {
		return nil
	}
	if x.Sign() < 0 {
		r := exp(new(big.Int).Neg(x))
		if r == nil {
			return nil
		}
		return new(big.Int).Quo(THREESIXPOW, r)
	}

	an := new(big.Int)
	if x.Cmp(x0) >= 0 {
		x = new(big.Int).Sub(x, x0)
		an.Set(a0)
	} else if x.Cmp(x1) >= 0 {
		x = new(big.Int).Sub(x, x1)
		an.Set(a1)
	} else {
		an.SetInt64(1)
	}
	x = new(big.Int).Mul(x, big.NewInt(100))

	one := TWENTYPOW
	r := new(big.Int).Set(one)
	if x.Cmp(x2) >= 0 {
		x = x.Sub(x, x2)
		r = r.Mul(r, a2).Quo(r, one)
	}
	if x.Cmp(x3) >= 0 {
		x = x.Sub(x, x3)
		r = r.Mul(r, a3).Quo(r, one)
	}
	if x.Cmp(x4) >= 0 {
		x = x.Sub(x, x4)
		r = r.Mul(r, a4).Quo(r, one)
	}
	if x.Cmp(x5) >= 0 {
		x = x.Sub(x, x5)
		r = r.Mul(r, a5).Quo(r, one)
	}
	if x.Cmp(x6) >= 0 {
		x = x.Sub(x, x6)
		r = r.Mul(r, a6).Quo(r, one)
	}
	if x.Cmp(x7) >= 0 {
		x = x.Sub(x, x7)
		r = r.Mul(r, a7).Quo(r, one)
	}
	if x.Cmp(x8) >= 0 {
		x = x.Sub(x, x8)
		r = r.Mul(r, a8).Quo(r, one)
	}
	if x.Cmp(x9) >= 0 {
		x = x.Sub(x, x9)
		r = r.Mul(r, a9).Quo(r, one)
	}

	sum := new(big.Int).Add(one, x)
	term := new(big.Int).Set(x)

	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(2))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(3))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(4))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(5))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(6))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(7))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(8))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(9))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(10))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(11))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(12))
	sum = sum.Add(sum, term)

	return r.Mul(r, sum).Quo(r, one).Mul(r, an).Quo(r, big.NewInt(100))
}

func _ln(a *big.Int) *big.Int {
	if a.Cmp(ONE) < 0 {
		o := new(big.Int).Mul(ONE, ONE)
		return new(big.Int).Neg(_ln(o.Div(o, a)))
	}

	sum := new(big.Int)
	if a.Cmp(new(big.Int).Mul(a0, ONE)) >= 0 {
		a = new(big.Int).Quo(a, a0)
		sum = sum.Add(sum, x0)
	}
	if a.Cmp(new(big.Int).Mul(a1, ONE)) >= 0 {
		a = new(big.Int).Quo(a, a1)
		sum = sum.Add(sum, x1)
	}

	sum = sum.Mul(sum, big.NewInt(100))
	a = new(big.Int).Mul(a, big.NewInt(100))
	one := TWENTYPOW
	if a.Cmp(a2) >= 0 {
		a = a.Mul(a, one).Quo(a, a2)
		sum = sum.Add(sum, x2)
	}
	if a.Cmp(a3) >= 0 {
		a = a.Mul(a, one).Quo(a, a3)
		sum = sum.Add(sum, x3)
	}
	if a.Cmp(a4) >= 0 {
		a = a.Mul(a, one).Quo(a, a4)
		sum = sum.Add(sum, x4)
	}
	if a.Cmp(a5) >= 0 {
		a = a.Mul(a, one).Quo(a, a5)
		sum = sum.Add(sum, x5)
	}
	if a.Cmp(a6) >= 0 {
		a = a.Mul(a, one).Quo(a, a6)
		sum = sum.Add(sum, x6)
	}
	if a.Cmp(a7) >= 0 {
		a = a.Mul(a, one).Quo(a, a7)
		sum = sum.Add(sum, x7)
	}
	if a.Cmp(a8) >= 0 {
		a = a.Mul(a, one).Quo(a, a8)
		sum = sum.Add(sum, x8)
	}
	if a.Cmp(a9) >= 0 {
		a = a.Mul(a, one).Quo(a, a9)
		sum = sum.Add(sum, x9)
	}
	if a.Cmp(a10) >= 0 {
		a = a.Mul(a, one).Quo(a, a10)
		sum = sum.Add(sum, x10)
	}
	if a.Cmp(a11) >= 0 {
		a = a.Mul(a, one).Quo(a, a11)
		sum = sum.Add(sum, x11)
	}

	z := new(big.Int).Sub(a, one)
	z = z.Mul(z, one).Quo(z, new(big.Int).Add(a, one))
	zs := new(big.Int).Mul(z, z)
	zs = zs.Quo(zs, one)

	serialSum := new(big.Int).Set(z)

	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(3)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(5)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(7)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(9)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(11)))

	serialSum = serialSum.Mul(serialSum, constants.BigTwo)

	return sum.Add(sum, serialSum).Quo(sum, big.NewInt(100))
}

func _ln_36(x *big.Int) *big.Int {
	x = new(big.Int).Mul(x, ONE)

	one := THREESIXPOW
	z := new(big.Int).Sub(x, one)
	z = z.Mul(z, one).Quo(z, new(big.Int).Add(x, one))
	zs := new(big.Int).Mul(z, z)
	zs = zs.Quo(zs, one)

	serialSum := new(big.Int).Set(z)

	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(3)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(5)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(7)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(9)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(11)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(13)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(15)))

	serialSum = serialSum.Mul(serialSum, constants.BigTwo)

	return serialSum
}

func ln(a *big.Int) *big.Int {
	if a.Sign() <= 0 {
		return nil
	}
	if ln36LowerBound.Cmp(a) < 0 && a.Cmp(ln36UpperBound) < 0 {
		return new(big.Int).Div(_ln_36(a), ONE)
	} else {
		return _ln(a)
	}
}

func divDown(a, b *big.Int) *big.Int {
	aInflated := new(big.Int).Mul(a, ONE)
	return aInflated.Quo(aInflated, b)
}

func logProportion(proportion *big.Int) *big.Int {
	if proportion.Cmp(ONE) == 0 {
		return nil
	}
	logitP := divDown(proportion, new(big.Int).Sub(ONE, proportion))
	return ln(logitP)
}

func mulDown(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	return r.Div(r, ONE)
}

func isASmallerApproxB(a, b, eps *big.Int) bool {
	if a.Cmp(b) <= 0 && a.Cmp(mulDown(b, new(big.Int).Sub(ONE, eps))) >= 0 {
		return true
	}
	return false
}

func subNoNeg(a, b *big.Int) *big.Int {
	if a.Cmp(b) < 0 {
		return nil
	}
	return new(big.Int).Sub(a, b)
}

func assetToSyUp(exchangeRate, assetAmount *big.Int) *big.Int {
	a := new(big.Int).Mul(assetAmount, ONE)
	a = a.Sub(a, constants.BigOne)
	return a.Quo(a, exchangeRate)
}

func assetToSy(exchangeRate, assetAmount *big.Int) *big.Int {
	a := new(big.Int).Mul(assetAmount, ONE)
	return a.Quo(a, exchangeRate)
}

func syToAssetUp(exchangeRate, syAmount *big.Int) *big.Int {
	a := new(big.Int).Mul(syAmount, exchangeRate)
	b := new(big.Int).Sub(ONE, constants.BigOne)
	a = a.Add(a, b)
	return a.Quo(a, ONE)
}

func int256ToUint256(maxPtOut *big.Int) *big.Int {
	two256 := new(big.Int).Lsh(big.NewInt(1), 256) // 2^256
	// 将 int256 的值转换为 *big.Int
	maxPtOutBig := maxPtOut
	// 如果是负数，计算补码
	if maxPtOutBig.Sign() < 0 {
		return new(big.Int).Add(two256, maxPtOutBig) // uint256 = 2^256 + maxPtOut
	}
	// 如果是非负数，直接返回
	return maxPtOutBig
}

func unt256ToInt256(u *big.Int) *big.Int {
	// 定义 2^256 和 2^255
	two256 := new(big.Int).Lsh(big.NewInt(1), 256) // 2^256
	two255 := new(big.Int).Lsh(big.NewInt(1), 255) // 2^255

	// 如果 uint256 值小于 2^255，直接返回
	if u.Cmp(two255) < 0 {
		return u
	}

	// 如果 uint256 值大于等于 2^255，减去 2^256，表示为负数
	return new(big.Int).Sub(u, two256)
}

func clamp(x, lower, upper *big.Int) *big.Int {
	res := x
	if x.Cmp(lower) < 0 {
		res = lower
	} else if x.Cmp(upper) > 0 {
		res = upper
	}
	return res
}

func addWithUpperBound(a, b, bound *big.Int) *big.Int {
	var res *big.Int
	if new(big.Int).Sub(abi.MaxUint256, b).Cmp(a) < 0 {
		res = bound
	} else {
		c := new(big.Int).Add(a, b)
		if c.Cmp(bound) > 0 {
			res = c
		} else {
			res = bound
		}
	}
	return res
}

func subWithLowerBound(a, b, bound *big.Int) *big.Int {
	var res *big.Int
	if b.Cmp(a) > 0 {
		res = bound
	} else {
		c := new(big.Int).Sub(a, b)
		if c.Cmp(bound) > 0 {
			res = c
		} else {
			res = bound
		}
	}
	return res
}
