package math

import "math/big"

func GetSmallerRootOfQuadEqn(a, b, c *big.Int) *big.Int {
	// smallerRoot = (b - sqrt(b * b - a * c)) / a;
	x := new(big.Int).Mul(b, b)
	y := new(big.Int).Mul(a, c)
	return x.Sub(x, y).Sqrt(x).Sub(b, x).Div(x, a)
}
