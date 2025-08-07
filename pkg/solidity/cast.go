package solidity

import (
	"errors"
	"math/big"

	"backend.v3/abis"
)

var (
	ErrInt256Overflow = errors.New("int256 overflow")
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

func ToInt256(value *abis.Uint256) (*abis.Int256, error) {
	if value.Sign() < 0 {
		return nil, ErrInt256Overflow
	}
	var b [32]byte
	value.WriteToArray32(&b)
	return new(abis.Int256).SetBytes32(b[:]), nil
}

func ToUint256(value *abis.Int256) *abis.Uint256 {
	var b [32]byte
	value.WriteToArray32(&b)
	return new(abis.Uint256).SetBytes32(b[:])
}
