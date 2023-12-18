package balancer

import (
	"errors"
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

var (
	errMathInternal = errors.New("math internal error")
	bone            = constants.BigPows[18]
	minBpowBase     = constants.BigOne
	maxBpowBase     = new(big.Int).Sub(new(big.Int).Mul(bone, big.NewInt(2)), constants.BigOne)
	bpowPrecision   = constants.BigPows[8]
)

func bdiv(a, b *big.Int) *big.Int {
	if b.Cmp(constants.BigZero) == 0 {
		panic(errMathInternal)
	}
	c := new(big.Int).Mul(a, bone)
	if c.Cmp(math.MaxBig256) > 0 {
		panic(errMathInternal)
	}
	c = c.Add(c, new(big.Int).Div(b, big.NewInt(2)))
	if c.Cmp(math.MaxBig256) > 0 {
		panic(errMathInternal)
	}
	return c.Div(c, b)
}

func bmul(a, b *big.Int) *big.Int {
	c := new(big.Int).Mul(a, b)
	if c.Cmp(math.MaxBig256) > 0 {
		panic(errMathInternal)
	}
	c = c.Add(c, new(big.Int).Div(bone, big.NewInt(2)))
	if c.Cmp(math.MaxBig256) > 0 {
		panic(errMathInternal)
	}
	return c.Div(c, bone)
}

func badd(a, b *big.Int) *big.Int {
	c := new(big.Int).Add(a, b)
	if c.Cmp(math.MaxBig256) > 0 {
		panic(errMathInternal)
	}
	return c
}

func bsub(a, b *big.Int) *big.Int {
	if a.Cmp(b) < 0 {
		panic(errMathInternal)
	}
	return new(big.Int).Sub(a, b)
}

func btoi(a *big.Int) *big.Int {
	return new(big.Int).Div(a, bone)
}

func bfloor(a *big.Int) *big.Int {
	return new(big.Int).Mul(btoi(a), bone)
}

func bpow(base, exp *big.Int) *big.Int {
	if base.Cmp(minBpowBase) < 0 || base.Cmp(maxBpowBase) > 0 {
		panic(errMathInternal)
	}
	whole := bfloor(exp)
	remain := bsub(exp, whole)
	wholePow := bpowi(base, btoi(whole))
	if remain.Cmp(constants.BigZero) == 0 {
		return wholePow
	}
	partial := bpowApprox(base, remain, bpowPrecision)
	return bmul(wholePow, partial)
}

func bpowi(a, b *big.Int) *big.Int {
	n := new(big.Int).Set(b)
	two := big.NewInt(2)
	z := bone
	if new(big.Int).Mod(n, two).Cmp(constants.BigZero) != 0 {
		z = a
	}
	for n = n.Div(n, two); n.Cmp(constants.BigZero) != 0; n = n.Div(n, two) {
		a := bmul(a, a)
		if new(big.Int).Mod(n, two).Cmp(constants.BigZero) != 0 {
			z = bmul(z, a)
		}
	}
	return z
}

func bpowApprox(base *big.Int, exp *big.Int, precision *big.Int) *big.Int {
	a := new(big.Int).Set(exp)
	x := new(big.Int).Sub(base, bone)
	xneg := x.Cmp(constants.BigZero) < 0
	if xneg {
		x = x.Neg(x)
	}
	term, sum, neg := bone, bone, false

	for i := int64(1); term.Cmp(precision) >= 0; i++ {
		bigK := new(big.Int).Mul(big.NewInt(i), bone)
		c := new(big.Int).Sub(a, bsub(bigK, bone))
		cneg := c.Cmp(constants.BigZero) < 0
		if cneg {
			c = c.Neg(c)
		}
		term = bmul(term, bmul(c, x))
		term = bdiv(term, bigK)

		if term.Cmp(constants.BigZero) == 0 {
			break
		}

		if xneg {
			neg = !neg
		}
		if cneg {
			neg = !neg
		}
		if neg {
			sum = bsub(sum, term)
		} else {
			sum = badd(sum, term)
		}
	}

	return sum
}
