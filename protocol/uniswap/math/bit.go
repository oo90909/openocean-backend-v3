package math

import (
	"errors"

	"backend.v3/abis"
	"backend.v3/constants"
)

var ErrInvalidInput = errors.New("invalid input")

func MostSignificantBit(x *abis.Uint256) (int64, error) {
	if x.Cmp(constants.U256Zero) <= 0 {
		return 0, ErrInvalidInput
	}
	if x.Cmp(constants.MaxU256) > 0 {
		return 0, ErrInvalidInput
	}
	x = new(abis.Uint256).Set(x)
	min := new(abis.Uint256)
	var msb int64
	for _, power := range []int64{128, 64, 32, 16, 8, 4, 2, 1} {
		min = min.Lsh(constants.U256One, uint(power))
		if x.Cmp(min) >= 0 {
			x = x.Rsh(x, uint(power))
			msb += power
		}
	}
	return msb, nil
}

func LeastSignificantBit(x *abis.Uint256) (int64, error) {
	if x.Cmp(constants.U256Zero) <= 0 {
		return 0, ErrInvalidInput
	}
	if x.Cmp(constants.MaxU256) > 0 {
		return 0, ErrInvalidInput
	}
	x = new(abis.Uint256).Set(x)
	max := new(abis.Uint256)
	var lsb int64 = 255
	for _, power := range []int64{128, 64, 32, 16, 8, 4, 2, 1} {
		max = max.Lsh(constants.U256One, uint(power)).Sub(max, constants.U256One)
		if new(abis.Uint256).And(x, max).Cmp(constants.U256Zero) > 0 {
			lsb -= power
		} else {
			x = x.Rsh(x, uint(power))
		}
	}
	return lsb, nil
}
