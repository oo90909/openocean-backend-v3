package solidity

import (
	"math/big"

	"backend.v3/constants"
)

var (
	MaxUint64, _  = new(big.Int).SetString("18446744073709551615", 10)
	MaxUint96     = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 96), big.NewInt(1))
	MaxUint128, _ = new(big.Int).SetString("340282366920938463463374607431768211455", 10)
	MaxInt128     = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))
	MaxUint208, _ = new(big.Int).SetString("411376139330301510538742295639337626245683966408394965837152255", 10)
)

const (
	MaxInt24 = 8388607
	MinInt24 = -8388608
)

func MulDivRoundingUp(a, b, denominator *big.Int) *big.Int {
	product := new(big.Int).Mul(a, b)
	result, remainder := product.QuoRem(product, denominator, new(big.Int))
	if remainder.Cmp(constants.BigZero) != 0 {
		result = result.Add(result, constants.BigOne)
	}
	return result
}

func MulDivRoundingDown(a, b, denominator *big.Int) *big.Int {
	product := new(big.Int).Mul(a, b)
	return product.Quo(product, denominator)
}
