package gambit

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/prb"
	umath "backend.v3/protocol/uniswap/math"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/holiman/uint256"
)

var (
	maxExp2Input = new(big.Int).Sub(new(big.Int).Mul(big.NewInt(192), constants.BigPows[18]), constants.BigOne)
)

func pow(x, y *big.Int) *big.Int {
	unit := new(big.Int).Set(constants.BigPows[18])
	if y.Cmp(constants.BigZero) == 0 {
		return unit
	}
	if x.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	} else if x.Cmp(unit) == 0 {
		return unit
	}
	if y.Cmp(unit) == 0 {
		return x
	}

	r := new(big.Int)
	if x.Cmp(unit) > 0 {
		r = exp2(mul(log2(x), y))
	} else {
		x = new(big.Int).Quo(constants.BigPows[36], x)
		r = exp2(mul(log2(x), y))
		r = r.Quo(constants.BigPows[36], r)
	}
	return r
}

func log2(x *big.Int) *big.Int {
	unit := constants.BigPows[18]
	if x.Cmp(unit) <= 0 {
		panic("log2: smaller than zero")
	}

	n, _ := umath.MostSignificantBit(uint256.MustFromBig(new(big.Int).Quo(x, unit)))
	result := new(big.Int).Mul(big.NewInt(n), unit)
	y := new(big.Int).Rsh(x, uint(n))
	if y.Cmp(unit) == 0 {
		return result
	}

	double := new(big.Int).Mul(constants.BigTwo, unit)
	for delta := new(big.Int).Quo(unit, constants.BigTwo); delta.Cmp(constants.BigZero) > 0; delta.Rsh(delta, 1) {
		y = y.Mul(y, y).Quo(y, unit)
		if y.Cmp(double) >= 0 {
			result = result.Add(result, delta)
			y = y.Rsh(y, 1)
		}
	}
	return result
}

func exp2(x *big.Int) *big.Int {
	if x.Cmp(maxExp2Input) > 0 {
		panic("exp2: input too big")
	}
	x = new(big.Int).Lsh(x, 64)
	return prb.Exp2(x.Quo(x, constants.BigPows[18]))
}

func mul(x, y *big.Int) *big.Int {
	return mulQuo(x, y, constants.BigPows[18])
}

func mulQuo(x, y, z *big.Int) *big.Int {
	hi, lo := mul512(x, y)
	if hi.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Quo(lo, z)
	}
	if hi.Cmp(z) >= 0 {
		panic("overflow")
	}

	m := mulMod(x, y, z)
	hi, lo = sub512(hi, lo, m)
	if hi.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Quo(lo, z)
	}

	p := u256(new(big.Int).Sub(constants.BigZero, z))
	p = p.And(p, z)
	q := div512(hi, lo, p)
	r := inv256(new(big.Int).Quo(z, p))
	return u256(q.Mul(q, r))
}

func mul512(x, y *big.Int) (p, q *big.Int) {
	p = mulMod(x, y, math.MaxBig256)
	q = u256(new(big.Int).Mul(x, y))
	if p.Cmp(q) >= 0 {
		return p.Sub(p, q), q
	}
	p = u256(p.Sub(p, q))
	return p.Sub(p, constants.BigOne), q
}

func sub512(hi, lo, y *big.Int) (*big.Int, *big.Int) {
	if lo.Cmp(y) >= 0 {
		return hi, new(big.Int).Sub(lo, y)
	}
	return new(big.Int).Sub(hi, constants.BigOne), u256(new(big.Int).Sub(lo, y))
}

func div512(hi, lo, pow *big.Int) *big.Int {
	r := u256(new(big.Int).Sub(constants.BigZero, pow))
	r = u256(r.Quo(r, pow).Add(r, constants.BigOne))
	r = u256(r.Mul(hi, r)).Or(r, new(big.Int).Quo(lo, pow))
	return r
}

func inv256(d *big.Int) *big.Int {
	x := big.NewInt(1)
	for i := 0; i < 8; i++ {
		x = u256(x.Mul(x, u256(new(big.Int).Sub(big.NewInt(2), u256(new(big.Int).Mul(x, d))))))
	}
	return x
}

func mulMod(x, y, z *big.Int) *big.Int {
	r := new(big.Int).Set(x)
	return u256(r.Mul(r, y).Mod(r, z))
}

func u256(v *big.Int) *big.Int {
	if v.Cmp(constants.BigZero) < 0 || v.Cmp(math.MaxBig256) > 0 {
		// if overflow
		return math.U256(v)
	}
	return v
}

func diff(a, b *big.Int) *big.Int {
	r := new(big.Int).Sub(a, b)
	return r.Abs(r)
}

func applyImpactFactor(diff, impact, impactExponent *big.Int) *big.Int {
	value := applyExponentFactor(diff, impactExponent)
	return applyFactor(value, impact)
}

func applyExponentFactor(value, exponent *big.Int) *big.Int {
	if value.Cmp(constants.BigPows[30]) < 0 {
		return constants.BigZero
	}
	if exponent.Cmp(constants.BigPows[30]) == 0 {
		return value
	}
	wei := pow(floatToWei(value), floatToWei(exponent))
	return weiToFloat(wei)
}

func applyFactor(value, factor *big.Int) *big.Int {
	return mulQuo(value, factor, constants.BigPows[30])
}

func floatToWei(value *big.Int) *big.Int {
	return new(big.Int).Quo(value, constants.BigPows[12])
}

func weiToFloat(value *big.Int) *big.Int {
	return new(big.Int).Mul(value, constants.BigPows[12])
}

func toSigned(a *big.Int, positive bool) *big.Int {
	if positive {
		return a
	}
	return new(big.Int).Neg(a)
}

func roundUpMagnitudeDivision(a, b *big.Int) *big.Int {
	r := new(big.Int)
	if a.Cmp(constants.BigZero) < 0 {
		return r.Sub(a, b).Add(r, constants.BigOne).Quo(r, b)
	}
	return r.Add(a, b).Sub(r, constants.BigOne).Quo(r, b)
}
