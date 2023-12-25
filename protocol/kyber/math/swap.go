package math

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/protocol/uniswap/math"
)

var (
	FeeUnits    = constants.BigPows[5]
	TwoFeeUnits = new(big.Int).Mul(FeeUnits, big.NewInt(2))
)

// ComputeSwapStep computes the actual swap input / output amounts to be deducted or added,
// the swap fee to be collected and the resulting sqrtP
func ComputeSwapStep(liquidity, currentSqrtP, targetSqrtP, specifiedAmount *big.Int, feeInFeeUnits uint64, exactInput, zeroForOne bool) (amountIn, amountOut, deltaL, nextSqrtP *big.Int, err error) {
	// in the event currentSqrtP == targetSqrtP because of tick movements, return
	// e.g. swapped up tick where specified price limit is on an initialised tick
	// then swapping down tick will cause next tick to be the same as the current tick
	if currentSqrtP.Cmp(targetSqrtP) == 0 {
		return currentSqrtP, constants.BigZero, constants.BigZero, constants.BigZero, nil
	}
	nextSqrtP = constants.BigZero
	amountIn = getReachAmount(liquidity, currentSqrtP, targetSqrtP, feeInFeeUnits, exactInput, zeroForOne)
	if exactInput && amountIn.Cmp(specifiedAmount) > 0 || (!exactInput && amountIn.Cmp(specifiedAmount) <= 0) {
		amountIn = specifiedAmount
	} else {
		nextSqrtP = targetSqrtP
	}
	absDelta := new(big.Int).Abs(amountIn)
	if nextSqrtP.Cmp(constants.BigZero) == 0 {
		deltaL = estimateIncrementalLiquidity(absDelta, liquidity, currentSqrtP, feeInFeeUnits, exactInput, zeroForOne)
		nextSqrtP = getFinalPrice(absDelta, liquidity, deltaL, currentSqrtP, exactInput, zeroForOne)
	} else {
		deltaL = getIncrementalLiquidity(absDelta, liquidity, currentSqrtP, nextSqrtP, exactInput, zeroForOne)
	}
	amountOut = getAmountOut(liquidity, currentSqrtP, nextSqrtP, deltaL, exactInput, zeroForOne)
	return
}

// getReachAmount calculates the amount needed to reach targetSqrtP from currentSqrtP
// we cast currentSqrtP and targetSqrtP to uint256 as they are multiplied by TWO_FEE_UNITS or feeInFeeUnits
func getReachAmount(liquidity, currentSqrtP, targetSqrtP *big.Int, feeInFeeUnits uint64, exactInput, zeroForOne bool) (reachAmount *big.Int) {
	absPriceDiff := new(big.Int).Sub(currentSqrtP, targetSqrtP)
	absPriceDiff = absPriceDiff.Abs(absPriceDiff)
	fee := new(big.Int).SetUint64(feeInFeeUnits)
	if exactInput {
		// we round down so that we avoid taking giving away too much for the specified input
		// i.e. require less input qty to move ticks
		if zeroForOne {
			// exactInput + swap 0 -> 1
			// numerator = 2 * liquidity * absPriceDiff
			// denominator = currentSqrtP * (2 * targetSqrtP - currentSqrtP * feeInFeeUnits / FEE_UNITS)
			// overflow should not happen because the absPriceDiff is capped to ~5%
			denominator := new(big.Int).Mul(TwoFeeUnits, targetSqrtP)
			denominator = denominator.Sub(denominator, new(big.Int).Mul(fee, currentSqrtP))
			numerator := math.MulDiv(liquidity, new(big.Int).Mul(TwoFeeUnits, absPriceDiff), denominator)
			reachAmount = math.MulDiv(numerator, constants.Q96, currentSqrtP)
		} else {
			// exactInput + swap 1 -> 0
			// numerator: liquidity * absPriceDiff * (TWO_FEE_UNITS * targetSqrtP - feeInFeeUnits * (targetSqrtP + currentSqrtP))
			// denominator: (TWO_FEE_UNITS * targetSqrtP - feeInFeeUnits * currentSqrtP)
			// overflow should not happen because the absPriceDiff is capped to ~5%
			denominator := new(big.Int).Mul(TwoFeeUnits, currentSqrtP)
			denominator = denominator.Sub(denominator, new(big.Int).Mul(fee, targetSqrtP))
			numerator := math.MulDiv(liquidity, new(big.Int).Mul(TwoFeeUnits, absPriceDiff), denominator)
			reachAmount = math.MulDiv(numerator, currentSqrtP, constants.Q96)
		}
	} else {
		// we will perform negation as the last step
		// we round down so that we require less output qty to move ticks
		if zeroForOne {
			// exactOut + swap 0 -> 1
			// numerator: (liquidity)(absPriceDiff)(2 * currentSqrtP - deltaL * (currentSqrtP + targetSqrtP))
			// denominator: (currentSqrtP * targetSqrtP) * (2 * currentSqrtP - deltaL * targetSqrtP)
			// overflow should not happen because the absPriceDiff is capped to ~5%
			denominator := new(big.Int).Mul(TwoFeeUnits, currentSqrtP)
			denominator = denominator.Sub(denominator, new(big.Int).Mul(fee, targetSqrtP))
			numerator := new(big.Int).Sub(
				denominator, new(big.Int).Mul(fee, currentSqrtP),
			)
			numerator = math.MulDiv(new(big.Int).Lsh(liquidity, 96), numerator, denominator)
			reachAmount = math.MulDiv(numerator, absPriceDiff, currentSqrtP)
			reachAmount = reachAmount.Div(reachAmount, targetSqrtP).Neg(reachAmount)
		} else {
			// exactOut + swap 1 -> 0
			// numerator: liquidity * absPriceDiff * (TWO_FEE_UNITS * targetSqrtP - feeInFeeUnits * (targetSqrtP + currentSqrtP))
			// denominator: (TWO_FEE_UNITS * targetSqrtP - feeInFeeUnits * currentSqrtP)
			// overflow should not happen because the absPriceDiff is capped to ~5%
			denominator := new(big.Int).Mul(TwoFeeUnits, targetSqrtP)
			denominator = denominator.Sub(denominator, new(big.Int).Mul(fee, currentSqrtP))
			numerator := new(big.Int).Sub(
				denominator, new(big.Int).Mul(fee, targetSqrtP),
			)
			numerator = math.MulDiv(liquidity, numerator, denominator)
			reachAmount = math.MulDiv(numerator, absPriceDiff, constants.Q96)
			reachAmount = reachAmount.Neg(reachAmount)
		}
	}
	return
}

// estimateIncrementalLiquidity estimates deltaL, the swap fee to be collected based on amount specified
// for the final swap step to be performed,
// where the next (temporary) tick will not be crossed
func estimateIncrementalLiquidity(absDelta, liquidity, currentSqrtP *big.Int, feeInFeeUnits uint64, exactInput, zeroForOne bool) (deltaL *big.Int) {
	// this is when we didn't reach the target (last step before loop end), then we have to recalculate the target_X96, deltaL ...
	fee := new(big.Int).SetUint64(feeInFeeUnits)
	if exactInput {
		if zeroForOne {
			// deltaL = feeInFeeUnits * absDelta * currentSqrtP / 2
			deltaL = math.MulDiv(currentSqrtP, new(big.Int).Mul(absDelta, fee), new(big.Int).Lsh(TwoFeeUnits, 96))
		} else {
			// deltaL = feeInFeeUnits * absDelta * / (currentSqrtP * 2)
			// Because nextSqrtP = (liquidity + absDelta / currentSqrtP) * currentSqrtP / (liquidity + deltaL)
			// so we round down deltaL, to round up nextSqrtP
			deltaL = math.MulDivRoundingDown(
				constants.Q96, new(big.Int).Mul(absDelta, fee), new(big.Int).Mul(TwoFeeUnits, currentSqrtP),
			)
		}
	} else {
		// obtain the smaller root of the quadratic equation
		// ax^2 - 2bx + c = 0 such that b > 0, and x denotes deltaL
		b := new(big.Int).Sub(FeeUnits, fee)
		b = b.Mul(b, liquidity)
		c := new(big.Int).Mul(fee, liquidity)
		c = c.Mul(c, absDelta)
		if zeroForOne {
			// a = feeInFeeUnits
			// b = (FEE_UNITS - feeInFeeUnits) * liquidity - FEE_UNITS * absDelta * currentSqrtP
			// c = feeInFeeUnits * liquidity * absDelta * currentSqrtP
			b = b.Sub(b, math.MulDiv(new(big.Int).Mul(FeeUnits, absDelta), currentSqrtP, constants.Q96))
			c = math.MulDiv(c, currentSqrtP, constants.Q96)
		} else {
			// a = feeInFeeUnits
			// b = (FEE_UNITS - feeInFeeUnits) * liquidity - FEE_UNITS * absDelta / currentSqrtP
			// c = liquidity * feeInFeeUnits * absDelta / currentSqrtP
			b = b.Sub(b, math.MulDiv(new(big.Int).Mul(FeeUnits, absDelta), constants.Q96, currentSqrtP))
			c = math.MulDiv(c, constants.Q96, currentSqrtP)
		}
		deltaL = GetSmallerRootOfQuadEqn(fee, b, c)
	}
	return
}

// getIncrementalLiquidity calculates deltaL, the swap fee to be collected for an intermediate swap step,
// where the next (temporary) tick will be crossed
func getIncrementalLiquidity(absDelta, liquidity, currentSqrtP, nextSqrtP *big.Int, exactInput, zeroForOne bool) (deltaL *big.Int) {
	// this is when we reach the target, then we have target_X96
	if zeroForOne {
		// deltaL = nextSqrtP * (liquidity / currentSqrtP +/- absDelta)) - liquidity
		// needs to be minimum
		deltaL = math.MulDiv(liquidity, constants.Q96, currentSqrtP)
		if exactInput {
			deltaL = deltaL.Add(deltaL, absDelta)
		} else {
			deltaL = deltaL.Sub(deltaL, absDelta)
		}
		deltaL = math.MulDiv(nextSqrtP, deltaL, constants.Q96)

		// in edge cases where liquidity or absDelta is small
		// liquidity might be greater than nextSqrtP * ((liquidity / currentSqrtP) +/- absDelta))
		// due to rounding
		if deltaL.Cmp(liquidity) > 0 {
			deltaL = deltaL.Sub(deltaL, liquidity)
		} else {
			deltaL = constants.BigZero
		}
	} else {
		// deltaL = (liquidity * currentSqrtP +/- absDelta) / nextSqrtP - liquidity
		// needs to be minimum
		deltaL = math.MulDiv(liquidity, currentSqrtP, constants.Q96)
		if exactInput {
			deltaL = deltaL.Add(deltaL, absDelta)
		} else {
			deltaL = deltaL.Sub(deltaL, absDelta)
		}
		deltaL = math.MulDiv(deltaL, constants.Q96, nextSqrtP)

		// in edge cases where liquidity or absDelta is small
		// liquidity might be greater than nextSqrtP * ((liquidity / currentSqrtP) +/- absDelta))
		// due to rounding
		if deltaL.Cmp(liquidity) > 0 {
			deltaL = deltaL.Sub(deltaL, liquidity)
		} else {
			deltaL = constants.BigZero
		}
	}
	return
}

// getFinalPrice calculates returned output | input tokens in exchange for specified amount
// round down when calculating returned output (isExactInput) so we avoid sending too much
// round up when calculating returned input (!isExactInput) so we get desired output amount
func getFinalPrice(absDelta, liquidity, deltaL, currentSqrtP *big.Int, exactInput, zeroForOne bool) (finalPrice *big.Int) {
	if zeroForOne {
		finalPrice = math.MulDiv(absDelta, currentSqrtP, constants.Q96)
		if exactInput {
			// minimise actual output (<0, make less negative) so we avoid sending too much
			// returnedAmount = deltaL * nextSqrtP - liquidity * (currentSqrtP - nextSqrtP)
			finalPrice = math.MulDivRoundingUp(
				new(big.Int).Add(liquidity, deltaL), currentSqrtP, finalPrice.Add(liquidity, finalPrice),
			)
		} else {
			// maximise actual input (>0) so we get desired output amount
			// returnedAmount = deltaL * nextSqrtP + liquidity * (nextSqrtP - currentSqrtP)
			finalPrice = math.MulDiv(
				new(big.Int).Add(liquidity, deltaL), currentSqrtP, finalPrice.Sub(liquidity, finalPrice),
			)
		}
	} else {
		// returnedAmount = (liquidity + deltaL)/nextSqrtP - (liquidity)/currentSqrtP
		// if exactInput, minimise actual output (<0, make less negative) so we avoid sending too much
		// if exactOutput, maximise actual input (>0) so we get desired output amount
		finalPrice = math.MulDiv(absDelta, constants.Q96, currentSqrtP)
		if exactInput {
			finalPrice = math.MulDiv(
				finalPrice.Add(liquidity, finalPrice), currentSqrtP, new(big.Int).Add(liquidity, deltaL),
			)
		} else {
			finalPrice = math.MulDivRoundingUp(
				finalPrice.Sub(liquidity, finalPrice), currentSqrtP, new(big.Int).Add(liquidity, deltaL),
			)
		}
	}
	if exactInput && finalPrice.Cmp(constants.BigOne) == 0 {
		finalPrice = constants.BigZero
	}
	return
}

// getAmountOut calculates returned output | input tokens in exchange for specified amount
// round down when calculating returned output (isExactInput) so we avoid sending too much
// round up when calculating returned input (!isExactInput) so we get desired output amount
func getAmountOut(liquidity, currentSqrtP, nextSqrtP, deltaL *big.Int, exactInput, zeroForOne bool) (amountOut *big.Int) {
	if zeroForOne {
		if exactInput {
			// minimise actual output (<0, make less negative) so we avoid sending too much
			// amountOut = deltaL * nextSqrtP - liquidity * (currentSqrtP - nextSqrtP)
			amountOut = math.MulDivRoundingUp(deltaL, nextSqrtP, constants.Q96)
			amountOut = amountOut.Sub(amountOut, math.MulDiv(liquidity, new(big.Int).Sub(currentSqrtP, nextSqrtP), constants.Q96))
		} else {
			// maximise actual input (>0) so we get desired output amount
			// amountOut = deltaL * nextSqrtP + liquidity * (nextSqrtP - currentSqrtP)
			amountOut = math.MulDivRoundingUp(deltaL, nextSqrtP, constants.Q96)
			amountOut = amountOut.Add(amountOut, math.MulDivRoundingUp(liquidity, new(big.Int).Sub(nextSqrtP, currentSqrtP), constants.Q96))
		}
	} else {
		// amountOut = (liquidity + deltaL)/nextSqrtP - (liquidity)/currentSqrtP
		// if exactInput, minimise actual output (<0, make less negative) so we avoid sending too much
		// if exactOutput, maximise actual input (>0) so we get desired output amount
		amountOut = math.MulDivRoundingUp(new(big.Int).Add(liquidity, deltaL), constants.Q96, nextSqrtP)
		amountOut = amountOut.Sub(amountOut, math.MulDiv(liquidity, constants.Q96, currentSqrtP))
	}
	if exactInput && amountOut.Cmp(constants.BigOne) == 0 {
		// rounding make amountOut == 1
		amountOut = constants.BigZero
	}
	return
}
