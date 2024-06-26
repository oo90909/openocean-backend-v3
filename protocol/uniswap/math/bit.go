package math

import (
	"errors"
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/accounts/abi"
)

var ErrInvalidInput = errors.New("invalid input")

func MostSignificantBit(x *big.Int) (int64, error) {
	if x.Cmp(constants.BigZero) <= 0 {
		return 0, ErrInvalidInput
	}
	if x.Cmp(abi.MaxUint256) > 0 {
		return 0, ErrInvalidInput
	}
	x = new(big.Int).Set(x)
	min := new(big.Int)
	var msb int64
	for _, power := range []int64{128, 64, 32, 16, 8, 4, 2, 1} {
		min = min.Lsh(constants.BigOne, uint(power))
		if x.Cmp(min) >= 0 {
			x = x.Rsh(x, uint(power))
			msb += power
		}
	}
	return msb, nil
}

func LeastSignificantBit(x *big.Int) (int64, error) {
	if x.Cmp(constants.BigZero) <= 0 {
		return 0, ErrInvalidInput
	}
	if x.Cmp(abi.MaxUint256) > 0 {
		return 0, ErrInvalidInput
	}
	x = new(big.Int).Set(x)
	max := new(big.Int)
	var lsb int64 = 255
	for _, power := range []int64{128, 64, 32, 16, 8, 4, 2, 1} {
		max = max.Lsh(constants.BigOne, uint(power)).Sub(max, constants.BigOne)
		if new(big.Int).And(x, max).Cmp(constants.BigZero) > 0 {
			lsb -= power
		} else {
			x = x.Rsh(x, uint(power))
		}
	}
	return lsb, nil
}
