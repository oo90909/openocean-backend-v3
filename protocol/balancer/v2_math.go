package balancer

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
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

	ln36LowerBound = new(big.Int).Sub(constants.BigPows[18], big.NewInt(100000000000000000))
	ln36UpperBound = new(big.Int).Add(constants.BigPows[18], big.NewInt(100000000000000000))

	minNaturalExponent, _ = new(big.Int).SetString("-41000000000000000000", 10)
	maxNaturalExponent, _ = new(big.Int).SetString("130000000000000000000", 10)

	maxPowRelativeError = big.NewInt(10000)

	maxInRatio, _ = new(big.Int).SetString("300000000000000000", 10)

	ampPrecision = constants.BigPows[3]

	maxLimit = new(big.Int).Sub(new(big.Int).Lsh(constants.BigOne, 255), constants.BigOne)
)

func mul(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	if r.Cmp(math.MaxBig256) > 0 {
		panic("mul: overflow")
	}
	return r
}

func mulUp(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	if r.Cmp(constants.BigZero) == 0 {
		return r
	} else if r.Cmp(math.MaxBig256) > 0 {
		panic("mulUp: overflow")
	}
	if r.Cmp(constants.BigZero) > 0 {
		return r.Sub(r, constants.BigOne).Quo(r, constants.BigPows[18]).Add(r, constants.BigOne)
	}
	return r.Add(r, constants.BigOne).Quo(r, constants.BigPows[18]).Sub(r, constants.BigOne)
}

func mulDown(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	if r.Cmp(math.MaxBig256) > 0 {
		panic("mulUp: overflow")
	}
	return r.Quo(r, constants.BigPows[18])
}

func div(x, y *big.Int, roundUp bool) *big.Int {
	if roundUp {
		return divUp(x, y)
	}
	return divDown(x, y)
}

func divDown(x, y *big.Int) *big.Int {
	return new(big.Int).Quo(x, y)
}

func divUp(x, y *big.Int) *big.Int {
	r := new(big.Int)
	if x.Cmp(constants.BigZero) != 0 {
		r = r.Sub(x, constants.BigOne).Quo(r, y).Add(constants.BigOne, r)
	}
	return r
}

func divDownFixed(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, constants.BigPows[18])
	if r.Cmp(math.MaxBig256) > 0 {
		panic("divDown: overflow")
	}
	return r.Quo(r, y)
}

func divUpFixed(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, constants.BigPows[18])
	if r.Cmp(math.MaxBig256) > 0 {
		panic("divUp: overflow")
	}
	if r.Cmp(constants.BigZero) == 0 {
		return r
	}
	return r.Sub(r, constants.BigOne).Quo(r, y).Add(r, constants.BigOne)
}

func powUp(x, y *big.Int) *big.Int {
	raw := pow(x, y)
	maxError := new(big.Int).Add(mulUp(raw, maxPowRelativeError), constants.BigOne)
	return maxError.Add(raw, maxError)
}

func pow(x, y *big.Int) *big.Int {
	if y.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Set(constants.BigPows[18])
	}
	if x.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	}

	xy := new(big.Int)
	one := constants.BigPows[18]
	if x.Cmp(ln36LowerBound) > 0 && x.Cmp(ln36UpperBound) < 0 {
		lx := ln36(x)
		q, r := lx.QuoRem(lx, one, new(big.Int))
		xy = xy.Add(q.Mul(q, y), r.Mul(r, y).Quo(r, one))
	} else {
		xy = xy.Mul(ln(x), y)
	}
	xy = xy.Quo(xy, one)

	return exp(xy)
}

func exp(x *big.Int) *big.Int {
	if x.Cmp(minNaturalExponent) < 0 || x.Cmp(maxNaturalExponent) > 0 {
		panic("exp: invalid exponent")
	}
	if x.Cmp(constants.BigZero) < 0 {
		return new(big.Int).Quo(constants.BigPows[36], exp(new(big.Int).Neg(x)))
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

	one := constants.BigPows[20]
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

func ln36(x *big.Int) *big.Int {
	x = new(big.Int).Mul(x, constants.BigPows[18])

	one := constants.BigPows[36]
	z := new(big.Int).Sub(x, one)
	z = z.Mul(z, one).Quo(z, new(big.Int).Add(x, one))
	zs := new(big.Int).Mul(z, z)
	zs = zs.Quo(zs, one)

	sum := new(big.Int).Set(z)

	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(3)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(5)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(7)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(9)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(11)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(13)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(15)))

	return sum.Mul(sum, constants.BigTwo)
}

func ln(a *big.Int) *big.Int {
	if a.Cmp(constants.BigZero) < 0 {
		return new(big.Int).Neg(ln(new(big.Int).Quo(constants.BigPows[36], a)))
	}

	sum := new(big.Int)
	if a.Cmp(new(big.Int).Mul(a0, constants.BigPows[18])) >= 0 {
		a = new(big.Int).Quo(a, a0)
		sum = sum.Add(sum, x0)
	}
	if a.Cmp(new(big.Int).Mul(a1, constants.BigPows[18])) >= 0 {
		a = new(big.Int).Quo(a, a1)
		sum = sum.Add(sum, x1)
	}

	sum = sum.Mul(sum, big.NewInt(100))
	a = new(big.Int).Mul(a, big.NewInt(100))
	one := constants.BigPows[20]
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

func complement(x *big.Int) *big.Int {
	one := constants.BigPows[18]
	if x.Cmp(one) < 0 {
		return new(big.Int).Sub(one, x)
	}
	return new(big.Int)
}
