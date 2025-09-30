package solidity

import (
	"errors"
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/holiman/uint256"
)

var (
	ErrMulDivOverflow = errors.New("muldiv overflow")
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
	if remainder.Sign() != 0 {
		result = result.Add(result, constants.BigOne)
	}
	return result
}

func MulDivRoundingDown(a, b, denominator *big.Int) *big.Int {
	product := new(big.Int).Mul(a, b)
	return product.Quo(product, denominator)
}

func MulDivFull(x, y, d *uint256.Int) (z, r *uint256.Int, err error) {
	z = new(uint256.Int)
	if x.IsZero() || y.IsZero() || d.IsZero() {
		z.Clear()
		return
	}
	p := umul(x, y)

	var q [8]uint64
	rem := udivrem(q[:], p[:], d)
	r = &rem

	copy(z[:], q[:4])

	if (q[4] | q[5] | q[6] | q[7]) != 0 {
		err = ErrMulDivOverflow
	}
	return
}

func MinUint256(x, y *abis.Uint256) *abis.Uint256 {
	if x.Lt(y) {
		return x
	}
	return y
}

func MaxUint256(x, y *abis.Uint256) *abis.Uint256 {
	if x.Gt(y) {
		return x
	}
	return y
}
