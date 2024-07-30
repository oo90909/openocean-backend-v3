package dodo

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

var (
	one  = constants.BigPows[18]
	one2 = constants.BigPows[36]
)

func mulFloor(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	return r.Div(r, one)
}

func divFloor(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, one)
	return r.Div(r, y)
}

func divCeil(x, y *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(x, y, new(big.Int))
	if r.Cmp(constants.BigZero) > 0 {
		return q.Add(q, constants.BigOne)
	}
	return q
}

func divCeilOne(x, y *big.Int) *big.Int {
	return divCeil(new(big.Int).Mul(x, one), y)
}

func sqrt(x *big.Int) *big.Int {
	z := new(big.Int).Div(x, constants.BigTwo)
	z = z.Sub(z, constants.BigOne)
	y := new(big.Int).Set(x)
	for z.Cmp(y) < 0 {
		y.Set(z)
		z = z.Add(new(big.Int).Div(x, z), z).Div(z, constants.BigTwo)
	}
	return y
}

func solveQuadraticFunctionForTrade(q0, q1, ideltaB *big.Int, deltaBSig bool, k *big.Int) *big.Int {
	kq := mulFloor(k, q0)
	kq = kq.Mul(kq, q0).Div(kq, q1)
	b := mulFloor(new(big.Int).Sub(one, k), q1)
	if deltaBSig {
		b = b.Add(b, ideltaB)
	} else {
		kq = kq.Add(kq, ideltaB)
	}
	var minusbSig bool
	if b.Cmp(kq) >= 0 {
		b = b.Sub(b, kq)
		minusbSig = true
	} else {
		b = b.Sub(kq, b)
		minusbSig = false
	}

	kOne := new(big.Int).Sub(one, k)
	squareRoot := mulFloor(k, q0)
	squareRoot = mulFloor(new(big.Int).Mul(kOne, big.NewInt(4)), squareRoot.Mul(squareRoot, q0))
	squareRoot = sqrt(squareRoot.Add(new(big.Int).Mul(b, b), squareRoot))

	denominator := new(big.Int).Mul(kOne, constants.BigTwo)
	var numerator *big.Int
	if minusbSig {
		numerator = squareRoot.Add(b, squareRoot)
	} else {
		numerator = squareRoot.Sub(squareRoot, b)
	}

	if deltaBSig {
		return divFloor(numerator, denominator)
	} else {
		return divCeilOne(numerator, denominator)
	}
}

func generalIntegrate(v0, v1, v2, i, k *big.Int) *big.Int {
	fairAmount := mulFloor(i, new(big.Int).Sub(v1, v2))
	v0v0 := new(big.Int).Mul(v0, v0)
	v0v0v1v2 := divCeilOne(v0v0.Div(v0v0, v1), v2)
	penalty := mulFloor(k, v0v0v1v2)
	return mulFloor(fairAmount, penalty.Add(one, penalty).Sub(penalty, k))
}

func solveQuadraticFunctionForTarget(v1, k, fairAmount *big.Int) *big.Int {
	square := mulFloor(k, fairAmount)
	square = divCeilOne(square.Mul(square, big.NewInt(4)), v1)
	square = sqrt(square.Add(square, one).Mul(square, one))
	premium := divCeilOne(square.Sub(square, one), new(big.Int).Mul(k, constants.BigTwo))
	return mulFloor(v1, premium.Add(premium, one))
}

func solveQuadraticFunctionForTradeV2(v0, v1, delta, i, k *big.Int) *big.Int {
	if v0.Cmp(constants.BigZero) <= 0 {
		panic("target is zero")
	}
	if delta.Cmp(constants.BigZero) == 0 {
		return constants.BigZero
	}

	if k.Cmp(constants.BigZero) == 0 {
		v := mulFloor(i, delta)
		if v.Cmp(v1) > 0 {
			return v1
		} else {
			return v
		}
	}

	if k.Cmp(one) == 0 {
		idelta := new(big.Int).Mul(i, delta)
		v := new(big.Int)
		if idelta.Cmp(constants.BigZero) == 0 {
		} else if new(big.Int).Mul(idelta, v1).Cmp(math.MaxBig256) <= 0 {
			v = v.Mul(idelta, v1).Div(v, new(big.Int).Mul(v0, v0))
		} else {
			v = v.Mul(delta, v1).Div(v, v0).Mul(v, i).Div(v, v0)
		}
		return v.Div(new(big.Int).Mul(v1, v), new(big.Int).Add(v, one))
	}

	part := new(big.Int).Mul(k, v0)
	part = part.Div(part, v1).Mul(part, v0).Add(part, new(big.Int).Mul(i, delta))
	abs := new(big.Int).Sub(one, k)
	abs = abs.Mul(abs, v1)
	var sig bool
	if abs.Cmp(part) > 0 {
		abs = abs.Sub(abs, part)
		sig = false
	} else {
		abs = abs.Sub(part, abs)
		sig = true
	}
	abs = abs.Div(abs, one)

	subK := new(big.Int).Sub(one, k)
	squareRoot := mulFloor(new(big.Int).Mul(subK, big.NewInt(4)), new(big.Int).Mul(mulFloor(k, v0), v0))
	squareRoot = sqrt(squareRoot.Add(new(big.Int).Mul(abs, abs), squareRoot))

	denominator := new(big.Int).Mul(subK, big.NewInt(2))
	var numerator *big.Int
	if sig {
		numerator = squareRoot.Sub(squareRoot, abs)
	} else {
		numerator = squareRoot.Add(abs, squareRoot)
	}

	v2 := divCeilOne(numerator, denominator)
	if v2.Cmp(v1) > 0 {
		return constants.BigZero
	} else {
		return v2.Sub(v1, v2)
	}
}

func generalIntegrateV2(v0, v1, v2, i, k *big.Int) *big.Int {
	if v0.Cmp(constants.BigZero) <= 0 {
		panic("target is zero")
	}
	fairAmount := new(big.Int).Sub(v1, v2)
	fairAmount = fairAmount.Mul(i, fairAmount)
	if k.Cmp(constants.BigZero) == 0 {
		return fairAmount.Div(fairAmount, one)
	}
	v := new(big.Int).Mul(v0, v0)
	v = divFloor(v.Div(v, v1), v2)
	penalty := mulFloor(k, v)
	return penalty.Add(penalty, one).Sub(penalty, k).Mul(penalty, fairAmount).Div(penalty, one2)
}

func reciprocalFloor(x *big.Int) *big.Int {
	return new(big.Int).Div(one2, x)
}

func solveQuadraticFunctionForTargetV2(v1, delta, i, k *big.Int) *big.Int {
	if v1.Cmp(constants.BigZero) == 0 {
		return constants.BigZero
	}
	if k.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Add(v1, mulFloor(i, delta))
	}
	ki := big.NewInt(4)
	ki = ki.Mul(ki, k).Mul(ki, i)
	square := new(big.Int)
	if ki.Cmp(constants.BigZero) == 0 {
		square.Set(one)
	} else if new(big.Int).Mul(ki, delta).Cmp(math.MaxBig256) <= 0 {
		square = sqrt(square.Mul(ki, delta).Div(square, v1).Add(square, one2))
	} else {
		square = sqrt(square.Div(ki, v1).Mul(square, delta).Add(square, one2))
	}
	premium := divFloor(square.Sub(square, one), new(big.Int).Mul(k, big.NewInt(2)))
	premium = premium.Add(premium, one)
	return mulFloor(v1, premium)
}
