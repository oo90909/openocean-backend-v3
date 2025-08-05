package math

import (
	"backend.v3/abis"
	"backend.v3/pkg/solidity"
	"github.com/holiman/uint256"
)

var (
	MaxFee     uint64 = 1000000
	MaxFeeU256        = uint256.MustFromDecimal("1000000")
)

func ComputeSwapStep(sqrtRatioCurrentX96, sqrtRatioTargetX96, liquidity *abis.Uint256, amountRemaining *abis.Int256, feePips uint64) (sqrtRatioNextX96, amountIn, amountOut, feeAmount *abis.Uint256, err error) {
	zeroForOne := sqrtRatioCurrentX96.Cmp(sqrtRatioTargetX96) >= 0
	exactIn := amountRemaining.Sign() >= 0
	var remaining *abis.Uint256
	if exactIn {
		remaining = solidity.ToUint256(amountRemaining)
	} else {
		remaining = solidity.ToUint256(amountRemaining)
		remaining.Neg(remaining)
	}

	fee := uint256.NewInt(MaxFee - feePips)
	if exactIn {
		amountRemainingLessFee := new(abis.Uint256)
		amountRemainingLessFee = amountRemainingLessFee.Div(amountRemainingLessFee.Mul(remaining, fee), MaxFeeU256)
		if zeroForOne {
			amountIn = GetAmount0Delta(sqrtRatioTargetX96, sqrtRatioCurrentX96, liquidity, true)
		} else {
			amountIn = GetAmount1Delta(sqrtRatioCurrentX96, sqrtRatioTargetX96, liquidity, true)
		}
		if amountRemainingLessFee.Cmp(amountIn) >= 0 {
			sqrtRatioNextX96 = sqrtRatioTargetX96
		} else {
			sqrtRatioNextX96, err = GetNextSqrtPriceFromInput(sqrtRatioCurrentX96, liquidity, amountRemainingLessFee, zeroForOne)
			if err != nil {
				return
			}
		}
	} else {
		if zeroForOne {
			amountOut = GetAmount1Delta(sqrtRatioTargetX96, sqrtRatioCurrentX96, liquidity, false)
		} else {
			amountOut = GetAmount0Delta(sqrtRatioCurrentX96, sqrtRatioTargetX96, liquidity, false)
		}
		if remaining.Cmp(amountOut) >= 0 {
			sqrtRatioNextX96 = sqrtRatioTargetX96
		} else {
			sqrtRatioNextX96, err = GetNextSqrtPriceFromOutput(sqrtRatioCurrentX96, liquidity, remaining, zeroForOne)
			if err != nil {
				return
			}
		}
	}

	max := sqrtRatioTargetX96.Cmp(sqrtRatioNextX96) == 0

	if zeroForOne {
		if !(max && exactIn) {
			amountIn = GetAmount0Delta(sqrtRatioNextX96, sqrtRatioCurrentX96, liquidity, true)
		}
		if !(max && !exactIn) {
			amountOut = GetAmount1Delta(sqrtRatioNextX96, sqrtRatioCurrentX96, liquidity, false)
		}
	} else {
		if !(max && exactIn) {
			amountIn = GetAmount1Delta(sqrtRatioCurrentX96, sqrtRatioNextX96, liquidity, true)
		}
		if !(max && !exactIn) {
			amountOut = GetAmount0Delta(sqrtRatioCurrentX96, sqrtRatioNextX96, liquidity, false)
		}
	}

	if !exactIn && amountOut.Cmp(remaining) > 0 {
		amountOut = remaining
	}

	if exactIn && sqrtRatioNextX96.Cmp(sqrtRatioTargetX96) != 0 {
		// we didn't reach the target, so take the remainder of the maximum input as fee
		feeAmount = new(abis.Uint256).Sub(remaining, amountIn)
	} else {
		feeAmount = MulDivRoundingUpU256(amountIn, uint256.NewInt(feePips), fee)
	}

	return
}
