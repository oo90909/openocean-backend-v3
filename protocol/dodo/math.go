package dodo

import (
	"math/big"

	"backend.v3/constants"
)

var (
	one = constants.BigPows[18]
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
