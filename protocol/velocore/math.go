package velocore

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/prb"
	umath "backend.v3/protocol/uniswap/math"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/holiman/uint256"
)

var (
	minSd59x18, _   = new(big.Int).SetString("-57896044618658097711785492504343953926634992332820282019728_792003956564819968", 0)
	maxSd59x18, _   = new(big.Int).SetString("57896044618658097711785492504343953926634992332820282019728_792003956564819967", 0)
	minExp2Input, _ = new(big.Int).SetString("-59_794705707972522261", 0)
	maxExp2Input    = new(big.Int).Sub(new(big.Int).Mul(big.NewInt(192), constants.BigPows[18]), constants.BigOne)

	maxUint128, _ = new(big.Int).SetString("340282366920938463463374607431768211455", 0)
)

func rpow(x, n, base *big.Int) (z *big.Int) {
	z = new(big.Int)
	if x.Cmp(constants.BigZero) == 0 {
		if n.Cmp(constants.BigZero) == 0 {
			z.Set(base)
		}
	} else {
		half, mod := new(big.Int).QuoRem(n, constants.BigTwo, new(big.Int))
		if mod.Cmp(constants.BigZero) == 0 {
			z.Set(base)
		} else {
			z.Set(x)
		}
		for n := new(big.Int).Quo(n, constants.BigTwo); n.Cmp(constants.BigZero) > 0; n = n.Quo(n, constants.BigTwo) {
			xx := new(big.Int).Mul(x, x)
			xx = xx.Add(xx, half)
			if xx.Cmp(math.MaxBig256) > 0 {
				panic("rpow: overflow")
			}
			x = xx.Quo(xx, base)
			if new(big.Int).Mod(n, constants.BigTwo).Int64() != 0 {
				zx := new(big.Int).Mul(z, x)
				zx = zx.Add(zx, half)
				if zx.Cmp(math.MaxBig256) > 0 {
					panic("rpow: overflow")
				}
				z = z.Quo(zx, base)
			}
		}
	}
	return
}

func ceilDivUnsafe(a, b *big.Int) *big.Int {
	r := new(big.Int).Add(a, b)
	return r.Sub(r, constants.BigOne).Quo(r, b)
}

func ceilDiv(a, b *big.Int) *big.Int {
	r := new(big.Int)
	if a.Cmp(constants.BigZero) == 0 {
		return r
	}
	return r.Sub(a, constants.BigOne).Quo(r, b).Add(r, constants.BigOne)
}

func sqrt(x *big.Int) *big.Int {
	if x.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	}

	value := new(big.Int).Set(x)
	result := new(big.Int)
	t := new(big.Int)
	for _, power := range []int64{128, 64, 32, 16, 8, 4, 2, 1} {
		if t.Rsh(value, uint(power)).Cmp(constants.BigZero) > 0 {
			value = value.Rsh(value, uint(power))
			result = result.Add(result, big.NewInt(power))
		}
	}
	result = result.Rsh(result, 1)
	result = new(big.Int).Lsh(constants.BigOne, uint(result.Uint64()))
	roundDown := new(big.Int)
	for i := 0; i < 7; i++ { // Seven iterations should be enough
		roundDown.Quo(x, result)
		result.Add(result, roundDown).Rsh(result, 1)
	}
	return math.BigMin(result, roundDown.Quo(x, result))
}

func pow(x, y *big.Int) (r *big.Int) {
	r = new(big.Int)
	unit := constants.BigPows[18]
	if x.Cmp(constants.BigZero) == 0 {
		if y.Cmp(constants.BigZero) == 0 {
			r.Set(unit)
		}
		return
	} else if x.Cmp(unit) == 0 {
		r.Set(unit)
		return
	}
	if y.Cmp(constants.BigZero) == 0 {
		r.Set(unit)
		return
	} else if y.Cmp(unit) == 0 {
		r.Set(x)
		return
	}
	return exp2(mul(log2(x), y))
}

func log2(x *big.Int) *big.Int {
	if x.Cmp(constants.BigZero) <= 0 {
		panic("log2: smaller than zero")
	}

	var sign int64
	unit := constants.BigPows[18]
	if x.Cmp(unit) >= 0 {
		sign = 1
	} else {
		sign = -1
		x = new(big.Int).Quo(constants.BigPows[36], x)
	}

	n, _ := umath.MostSignificantBit(uint256.MustFromBig(new(big.Int).Quo(x, unit)))
	result := new(big.Int).Mul(big.NewInt(n), unit)
	y := new(big.Int).Rsh(x, uint(n))
	if y.Cmp(unit) == 0 {
		return result.Mul(result, big.NewInt(sign))
	}

	double := new(big.Int).Mul(constants.BigTwo, unit)
	for delta := new(big.Int).Quo(unit, constants.BigTwo); delta.Cmp(constants.BigZero) > 0; delta.Rsh(delta, 1) {
		y = y.Mul(y, y).Quo(y, unit)
		if y.Cmp(double) >= 0 {
			result = result.Add(result, delta)
			y = y.Rsh(y, 1)
		}
	}
	return result.Mul(result, big.NewInt(sign))
}

func mul(x, y *big.Int) *big.Int {
	if x.Cmp(minSd59x18) == 0 || y.Cmp(minSd59x18) == 0 {
		panic("mul: input too small")
	}
	sameSign := x.Sign() == y.Sign()

	x = new(big.Int).Abs(x)
	y = new(big.Int).Abs(y)
	result := mulDiv(x, y)
	if result.Cmp(maxSd59x18) > 0 {
		panic("mul: overflow")
	}
	if !sameSign {
		result = result.Neg(result)
	}
	return result
}

func mulDiv(x, y *big.Int) *big.Int {
	xy := new(big.Int).Mul(x, y)

	rem := new(big.Int).Mod(xy, math.MaxBig256)
	prod0 := u256(new(big.Int).Set(xy))
	prod1 := u256(new(big.Int).Sub(rem, prod0))
	if rem.Cmp(prod0) < 0 {
		prod1 = prod1.Sub(prod1, constants.BigOne)
	}

	unit := constants.BigPows[18]
	if prod1.Cmp(constants.BigZero) == 0 {
		return prod0.Quo(prod0, unit)
	}
	if prod1.Cmp(unit) >= 0 {
		panic("mulDiv: overflow")
	}

	lpotd := big.NewInt(262144)
	rem = u256(new(big.Int).Mod(xy, unit))

	// mul(sub(prod1, gt(remainder, prod0)), add(div(sub(0, UNIT_LPOTD), UNIT_LPOTD), 1))
	if rem.Cmp(prod0) > 0 {
		prod1 = prod1.Sub(prod1, constants.BigOne)
	}
	t := u256(new(big.Int).Sub(constants.BigZero, lpotd))
	t = t.Quo(t, lpotd).Add(t, constants.BigOne)
	prod1 = prod1.Mul(prod1, t)
	// div(sub(prod0, remainder), UNIT_LPOTD),
	prod0 = prod0.Sub(prod0, rem).Quo(prod0, lpotd)

	result := u256(new(big.Int).Or(prod0, prod1))
	result = u256(result.Mul(result, u256(new(big.Int).Not(unit))))
	return result
}

func exp2(x *big.Int) *big.Int {
	if x.Cmp(constants.BigZero) < 0 {
		if x.Cmp(minExp2Input) < 0 {
			return new(big.Int)
		}
		return new(big.Int).Div(constants.BigPows[36], exp2(new(big.Int).Neg(x)))
	}
	if x.Cmp(maxExp2Input) > 0 {
		panic("exp2: input too big")
	}
	x = new(big.Int).Lsh(x, 64)
	return prb.Exp2(x.Div(x, constants.BigPows[18]))
}

func powReciprocal(x, n *big.Int) (*big.Int, *big.Int) {
	unit := new(big.Int).Set(constants.BigPows[18])
	if n.Cmp(constants.BigZero) == 0 || x.Cmp(unit) == 0 {
		return unit, unit
	}
	if n.Cmp(constants.BigOne) == 0 {
		return x, x
	}
	if n.Cmp(constants.BigNegOne) == 0 {
		return new(big.Int).Quo(constants.BigPows[36], x), ceilDivUnsafe(constants.BigPows[36], x)
	}
	if n.Cmp(constants.BigTwo) == 0 {
		s := sqrt(new(big.Int).Mul(unit, x))
		if new(big.Int).Mul(s, s).Cmp(new(big.Int).Mul(x, unit)) < 0 {
			return s, new(big.Int).Add(s, constants.BigOne)
		}
		return s, s
	}
	if n.Cmp(big.NewInt(-2)) == 0 {
		s := sqrt(new(big.Int).Mul(unit, x))
		ss := new(big.Int).Mul(s, s)
		if ss.Cmp(new(big.Int).Mul(x, unit)) < 0 {
			ss.Add(s, constants.BigOne)
		} else {
			ss.Set(s)
		}
		return new(big.Int).Div(constants.BigPows[36], ss), ceilDiv(constants.BigPows[36], s)
	}
	raw := pow(x, new(big.Int).Div(unit, convert(n)))
	maxError := new(big.Int).Add(ceilDiv(new(big.Int).Mul(raw, big.NewInt(10000)), unit), constants.BigOne)
	return math.BigMax(new(big.Int).Sub(raw, maxError), constants.BigZero), new(big.Int).Add(raw, maxError)
}

func convert(x *big.Int) *big.Int {
	return new(big.Int).Mul(x, constants.BigPows[18])
}

func u256(v *big.Int) *big.Int {
	if v.Cmp(constants.BigZero) < 0 || v.Cmp(math.MaxBig256) > 0 {
		// if overflow
		return math.U256(v)
	}
	return v
}
