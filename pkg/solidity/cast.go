package solidity

import (
	"math/big"
)

func ToInt128(val *big.Int) *big.Int {
	Require(val.Cmp(MaxInt128) <= 0)
	return new(big.Int).Set(val)
}

func U128(val *big.Int) *big.Int {
	return val.And(val, MaxUint128)
}

func U96(val *big.Int) *big.Int {
	return val.And(val, MaxUint96)
}
