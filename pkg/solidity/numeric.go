package solidity

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common/math"
)

var (
	MaxUint64, _  = new(big.Int).SetString("18446744073709551615", 10)
	MaxUint96     = new(big.Int).Sub(math.BigPow(2, 96), big.NewInt(1))
	MaxUint128, _ = new(big.Int).SetString("340282366920938463463374607431768211455", 10)
	MaxInt128     = new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 127), big.NewInt(1))
	MaxUint208, _ = new(big.Int).SetString("411376139330301510538742295639337626245683966408394965837152255", 10)
)

const (
	MaxInt24 = 8388607
	MinInt24 = -8388608
)
