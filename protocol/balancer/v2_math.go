package balancer

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	"github.com/KyberNetwork/int256"
	"github.com/holiman/uint256"
)

var (
	x0  = int256.MustFromDec("128000000000000000000")                                    // 2^7
	a0  = int256.MustFromDec("38877084059945950922200000000000000000000000000000000000") // e^(x0) (no decimals)
	x1  = int256.MustFromDec("64000000000000000000")                                     // 2^6
	a1  = int256.MustFromDec("6235149080811616882910000000")                             // e^(x1) (no decimals)
	x2  = int256.MustFromDec("3200000000000000000000")                                   // 2^5
	a2  = int256.MustFromDec("7896296018268069516100000000000000")                       // e^(x2)
	x3  = int256.MustFromDec("1600000000000000000000")                                   // 2^4
	a3  = int256.MustFromDec("888611052050787263676000000")                              // e^(x3)
	x4  = int256.MustFromDec("800000000000000000000")                                    // 2^3
	a4  = int256.MustFromDec("298095798704172827474000")                                 // e^(x4)
	x5  = int256.MustFromDec("400000000000000000000")                                    // 2^2
	a5  = int256.MustFromDec("5459815003314423907810")                                   // e^(x5)
	x6  = int256.MustFromDec("200000000000000000000")                                    // 2^1
	a6  = int256.MustFromDec("738905609893065022723")                                    // e^(x6)
	x7  = int256.MustFromDec("100000000000000000000")                                    // 2^0
	a7  = int256.MustFromDec("271828182845904523536")                                    // e^(x7)
	x8  = int256.MustFromDec("50000000000000000000")                                     // 2^-1
	a8  = int256.MustFromDec("164872127070012814685")                                    // e^(x8)
	x9  = int256.MustFromDec("25000000000000000000")                                     // 2^-2
	a9  = int256.MustFromDec("128402541668774148407")                                    // e^(x9)
	x10 = int256.MustFromDec("12500000000000000000")                                     // 2^-3
	a10 = int256.MustFromDec("113314845306682631683")                                    // e^(x10)
	x11 = int256.MustFromDec("6250000000000000000")                                      // 2^-4
	a11 = int256.MustFromDec("106449445891785942956")                                    // e^(x11)

	ln36LowerBound = new(abis.Int256).Sub(constants.I256Pows[18], int256.NewInt(100000000000000000))
	ln36UpperBound = new(abis.Int256).Add(constants.I256Pows[18], int256.NewInt(100000000000000000))

	mildExponentBound = new(abis.Uint256).Div(new(abis.Uint256).Exp(uint256.NewInt(2), uint256.NewInt(254)), constants.U256Pows[20])

	minNaturalExponent = int256.MustFromDec("-41000000000000000000")
	maxNaturalExponent = int256.MustFromDec("130000000000000000000")

	maxPowRelativeError = uint256.NewInt(10000)

	ampPrecision = constants.U256Pows[3]

	maxInRatio, _ = new(big.Int).SetString("300000000000000000", 10)
)

func mulU256(x, y, r *abis.Uint256) *abis.Uint256 {
	if r == nil {
		r = new(abis.Uint256)
	}
	r, overflow := r.MulOverflow(x, y)
	if overflow {
		panic("mul: overflow")
	}
	return r
}

func mulUp(x, y *big.Int) *big.Int {
	return mulUpU256(uint256.MustFromBig(x), uint256.MustFromBig(y)).ToBig()
}

func mulUpU256(x, y *abis.Uint256) *abis.Uint256 {
	r, overflow := new(abis.Uint256).MulOverflow(x, y)
	if r.Sign() == 0 {
		return r
	} else if overflow {
		panic("mulUp: overflow")
	}
	if r.Sign() > 0 {
		return r.Sub(r, constants.U256One).Div(r, constants.U256Pows[18]).Add(r, constants.U256One)
	}
	return r.Add(r, constants.U256One).Div(r, constants.U256Pows[18]).Sub(r, constants.U256One)
}

func mulDown(x, y *big.Int) *big.Int {
	return mulDownU256(uint256.MustFromBig(x), uint256.MustFromBig(y)).ToBig()
}

func mulDownU256(x, y *abis.Uint256) *abis.Uint256 {
	r, overflow := new(abis.Uint256).MulOverflow(x, y)
	if overflow {
		panic("mulDown: overflow")
	}
	return r.Div(r, constants.U256Pows[18])
}

func divU256(x, y, r *abis.Uint256, roundUp bool) *abis.Uint256 {
	if roundUp {
		return divUpU256(x, y, r)
	}
	return divDownU256(x, y, r)
}

func divDownU256(x, y, r *abis.Uint256) *abis.Uint256 {
	if r == nil {
		r = new(abis.Uint256)
	}
	return r.Div(x, y)
}

func divUpU256(x, y, r *abis.Uint256) *abis.Uint256 {
	if r == nil {
		r = new(abis.Uint256)
	}
	if x.Sign() != 0 {
		r = r.Sub(x, constants.U256One).Div(r, y).Add(constants.U256One, r)
	}
	return r
}

func divDownFixed(x, y *big.Int) *big.Int {
	return divDownFixedU256(uint256.MustFromBig(x), uint256.MustFromBig(y)).ToBig()
}

func divDownFixedU256(x, y *abis.Uint256) *abis.Uint256 {
	r, overflow := new(abis.Uint256).MulOverflow(x, constants.U256Pows[18])
	if overflow {
		panic("divDown: overflow")
	}
	return r.Div(r, y)
}

func divUpFixed(x, y *big.Int) *big.Int {
	return divUpFixedU256(uint256.MustFromBig(x), uint256.MustFromBig(y)).ToBig()
}

func divUpFixedU256(x, y *abis.Uint256) *abis.Uint256 {
	r, overflow := new(abis.Uint256).MulOverflow(x, constants.U256Pows[18])
	if overflow {
		panic("divUp: overflow")
	}
	if r.Sign() == 0 {
		return r
	}
	return r.Sub(r, constants.U256One).Div(r, y).Add(r, constants.U256One)
}

func powUp(x, y *big.Int) *big.Int {
	return powUpU256(uint256.MustFromBig(x), uint256.MustFromBig(y)).ToBig()
}

func powUpU256(x, y *abis.Uint256) *abis.Uint256 {
	raw := pow(x, y)
	maxError := new(abis.Uint256).Add(mulUpU256(raw, maxPowRelativeError), constants.U256One)
	return maxError.Add(raw, maxError)
}

func pow(x, y *abis.Uint256) *abis.Uint256 {
	if y.Sign() == 0 {
		return new(abis.Uint256).Set(constants.U256Pows[18])
	}
	if x.Sign() == 0 {
		return new(abis.Uint256)
	}

	xi, err := solidity.ToInt256(x)
	if err != nil {
		panic(err)
	}
	if y.Cmp(mildExponentBound) >= 0 {
		panic("pow: out of bounds")
	}
	yi, err := solidity.ToInt256(y)
	if err != nil {
		panic(err)
	}

	xy := new(abis.Int256)
	one := constants.I256Pows[18]
	if xi.Gt(ln36LowerBound) && xi.Lt(ln36UpperBound) {
		lx := ln36(xi)
		q := new(abis.Int256).Quo(lx, one)
		r := lx.Rem(lx, one)
		xy = xy.Add(q.Mul(q, yi), r.Mul(r, yi).Quo(r, one))
	} else {
		xy = xy.Mul(ln(xi), yi)
	}
	xy = xy.Quo(xy, one)

	return solidity.ToUint256(exp(xy))
}

func exp(x *abis.Int256) *abis.Int256 {
	if x.Cmp(minNaturalExponent) < 0 || x.Cmp(maxNaturalExponent) > 0 {
		panic("exp: invalid exponent")
	}
	if x.Sign() < 0 {
		return new(abis.Int256).Quo(constants.I256Pows[36], exp(new(abis.Int256).Neg(x)))
	}

	x = x.Clone()
	an := new(abis.Int256)
	if x.Cmp(x0) >= 0 {
		x = x.Sub(x, x0)
		an.Set(a0)
	} else if x.Cmp(x1) >= 0 {
		x = x.Sub(x, x1)
		an.Set(a1)
	} else {
		an.SetInt64(1)
	}
	x = x.Mul(x, constants.I256Hundred)

	one := constants.I256Pows[20]
	r := new(abis.Int256).Set(one)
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

	sum := new(abis.Int256).Add(one, x)
	term := new(abis.Int256).Set(x)

	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[2])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[3])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[4])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[5])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[6])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[7])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[8])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[9])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[10])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[11])
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, constants.I256Counts[12])
	sum = sum.Add(sum, term)

	return r.Mul(r, sum).Quo(r, one).Mul(r, an).Quo(r, constants.I256Hundred)
}

func ln36(x *abis.Int256) *abis.Int256 {
	x = new(abis.Int256).Mul(x, constants.I256Pows[18])

	t := new(abis.Int256)
	one := constants.I256Pows[36]
	z := new(abis.Int256).Sub(x, one)
	z = z.Mul(z, one).Quo(z, t.Add(x, one))
	zs := new(abis.Int256).Mul(z, z)
	zs = zs.Quo(zs, one)

	sum := new(abis.Int256).Set(z)

	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, t.Quo(z, constants.I256Counts[3]))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, t.Quo(z, constants.I256Counts[5]))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, t.Quo(z, constants.I256Counts[7]))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, t.Quo(z, constants.I256Counts[9]))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, t.Quo(z, constants.I256Counts[11]))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, t.Quo(z, constants.I256Counts[13]))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, t.Quo(z, constants.I256Counts[15]))

	return sum.Mul(sum, constants.I256Counts[2])
}

func ln(a *abis.Int256) *abis.Int256 {
	if a.Sign() < 0 {
		return new(abis.Int256).Neg(ln(new(abis.Int256).Quo(constants.I256Pows[36], a)))
	}

	a = a.Clone()
	t := new(abis.Int256)
	sum := new(abis.Int256)
	if a.Cmp(t.Mul(a0, constants.I256Pows[18])) >= 0 {
		a = a.Quo(a, a0)
		sum = sum.Add(sum, x0)
	}
	if a.Cmp(t.Mul(a1, constants.I256Pows[18])) >= 0 {
		a = a.Quo(a, a1)
		sum = sum.Add(sum, x1)
	}

	sum = sum.Mul(sum, constants.I256Hundred)
	a = a.Mul(a, constants.I256Hundred)
	one := constants.I256Pows[20]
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

	z := new(abis.Int256).Sub(a, one)
	z = z.Mul(z, one).Quo(z, t.Add(a, one))
	zs := new(abis.Int256).Mul(z, z)
	zs = zs.Quo(zs, one)

	serialSum := new(abis.Int256).Set(z)

	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, t.Quo(z, constants.I256Counts[3]))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, t.Quo(z, constants.I256Counts[5]))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, t.Quo(z, constants.I256Counts[7]))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, t.Quo(z, constants.I256Counts[9]))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, t.Quo(z, constants.I256Counts[11]))

	serialSum = serialSum.Mul(serialSum, constants.I256Counts[2])

	return sum.Add(sum, serialSum).Quo(sum, constants.I256Hundred)
}

func complement(x *big.Int) *big.Int {
	return complementU256(uint256.MustFromBig(x)).ToBig()
}

func complementU256(x *abis.Uint256) *abis.Uint256 {
	one := constants.U256Pows[18]
	if x.Cmp(one) < 0 {
		return new(abis.Uint256).Sub(one, x)
	}
	return new(abis.Uint256)
}
