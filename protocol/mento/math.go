package mento

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

var (
	fixed1, _   = new(big.Int).SetString("1000000000000000000000000", 0)
	maxFixed, _ = new(big.Int).SetString("115792089237316195423570985008687907853269984665640564", 0)
)

func add(x, y *big.Int) *big.Int {
	r := new(big.Int).Add(x, y)
	if r.Cmp(math.MaxBig256) > 0 {
		panic("overflow")
	}
	return r
}

func subtract(x, y *big.Int) *big.Int {
	if x.Cmp(y) < 0 {
		panic("overflow")
	}
	return new(big.Int).Sub(x, y)
}

func multiply(x, y *big.Int) *big.Int {
	r := new(big.Int)
	if x.Cmp(constants.BigZero) == 0 || y.Cmp(constants.BigZero) == 0 {
		return r
	}
	if y.Cmp(fixed1) == 0 {
		return r.Set(x)
	}
	if x.Cmp(fixed1) == 0 {
		return r.Set(y)
	}

	x1 := integer(x)
	x1 = x1.Quo(x1, fixed1)
	x2 := fractional(x)
	y1 := integer(y)
	y1 = y1.Quo(y1, fixed1)
	y2 := fractional(y)

	x1y1 := new(big.Int).Mul(x1, y1)
	if x1y1.Cmp(math.MaxBig256) > 0 {
		panic("overflow")
	}
	x1y1 = x1y1.Mul(x1y1, fixed1)
	if x1y1.Cmp(math.MaxBig256) > 0 {
		panic("overflow")
	}

	x2y1 := new(big.Int).Mul(x2, y1)
	if x2y1.Cmp(math.MaxBig256) > 0 {
		panic("overflow")
	}
	x1y2 := new(big.Int).Mul(x1, y2)
	if x1y2.Cmp(math.MaxBig256) > 0 {
		panic("overflow")
	}

	x2 = x2.Quo(x2, constants.BigPows[12])
	y2 = y2.Quo(y2, constants.BigPows[12])
	x2y2 := new(big.Int).Mul(x2, y2)
	if x2y2.Cmp(math.MaxBig256) > 0 {
		panic("overflow")
	}
	return add(x2y2, add(x1y2, add(x2y1, x1y1)))
}

func integer(x *big.Int) *big.Int {
	x = new(big.Int).Quo(x, fixed1)
	return x.Mul(x, fixed1)
}

func fractional(x *big.Int) *big.Int {
	return new(big.Int).Sub(x, integer(x))
}

func fixed(x *big.Int) *big.Int {
	if x.Cmp(maxFixed) > 0 {
		panic("exceeding maxFixed")
	}
	return new(big.Int).Mul(x, fixed1)
}
