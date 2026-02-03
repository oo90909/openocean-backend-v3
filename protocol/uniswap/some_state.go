package uniswap

import (
	"math/big"

	"backend.v3/abis/generated/uniswap"
	"backend.v3/constants"
	"backend.v3/pkg/prb"
)

type someState struct {
	Reserve0   *big.Int                              `json:"rsv0"`
	Reserve1   *big.Int                              `json:"rsv1"`
	Balance0   *big.Int                              `json:"b0"`
	Balance1   *big.Int                              `json:"b1"`
	BaseFee    uniswap.IFeeControllerBaseFee         `json:"bf"`
	DynamicFee uniswap.IFeeControllerDynamicFeeState `json:"df"`
	FeeId      string                                `json:"fid"`

	decimal0 uint8
	decimal1 uint8
}

func (s *someState) compute(zeroForOne bool, amount *big.Int) *big.Int {
	if amount.Sign() == 0 {
		return constants.BigZero
	}
	fee := s.totalFee()
	inBps, outBps := s.splitBpsTotal(zeroForOne, fee)
	feeIn := prb.MulDiv(amount, inBps, constants.BigPows[4])
	diff := new(big.Int).Sub(amount, feeIn)
	var delta *big.Int
	if zeroForOne {
		delta = s.outGivenIn(s.Reserve0, s.Reserve1, diff)
	} else {
		delta = s.outGivenIn(s.Reserve1, s.Reserve0, diff)
	}
	feeOut := prb.MulDiv(delta, outBps, constants.BigPows[4])
	return delta.Sub(delta, feeOut)
}

func (s *someState) outGivenIn(x, y, diff *big.Int) *big.Int {
	denominator := new(big.Int).Add(x, diff)
	if denominator.Sign() == 0 {
		return constants.BigZero
	}
	return prb.MulDiv(diff, y, denominator)
}

func (s *someState) splitBpsTotal(zeroForOne bool, total *big.Int) (*big.Int, *big.Int) {
	if total.Sign() == 0 {
		return constants.BigZero, constants.BigZero
	}
	var w *big.Int
	if zeroForOne {
		w = s.BaseFee.WToken0In
	} else {
		w = s.BaseFee.WToken1In
	}
	x := prb.MulDiv(total, w, constants.BigPows[18])
	if x.Cmp(total) > 0 {
		x.Set(total)
	}
	return x, total.Sub(total, x) // safe to reuse total here
}

func (s *someState) totalFee() *big.Int {
	base := s.BaseFee.BaseFeeBps
	dynamic := s.DynamicFee.CurrentBps
	// TODO handle dynamic fee logic, currently the dynamic fee is disabled globally
	total := new(big.Int).Add(base, dynamic)
	if total.Cmp(constants.BigPows[4]) >= 0 {
		total = total.Sub(constants.BigPows[4], constants.BigOne)
	}
	return total
}
