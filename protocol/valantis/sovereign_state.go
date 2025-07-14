package valantis

import (
	"math/big"

	"backend.v3/constants"
)

type sovereignState struct {
	Reserve0 *big.Int `json:"reserve0"`
	Reserve1 *big.Int `json:"reserve1"`

	FeeStepwiseInBips []uint32 `json:"bips"`

	MinThresholdToken1      *big.Int `json:"minToken1"`
	MaxThresholdToken1      *big.Int `json:"maxToken1"`
	NumStepsToken0FeeCurve  *big.Int `json:"numStepsToken0"`
	AmountToken1LendingPool *big.Int `json:"amountToken1"`
}

func (s *sovereignState) compute(token0 bool, input *big.Int) (output *big.Int) {
	feeInBips := s.getSwapFeeInBips(token0, input)
	q := new(big.Int).Mul(input, constants.FeeDenominator)
	output = q.Div(q, new(big.Int).Add(feeInBips, constants.FeeDenominator))
	if (token0 && output.Cmp(s.Reserve1) > 0) || (!token0 && output.Cmp(s.Reserve0) > 0) {
		return constants.BigZero
	}
	return output
}

func (s *sovereignState) getSwapFeeInBips(token0 bool, amountIn *big.Int) *big.Int {
	if token0 {
		minThresholdToken1Cache := s.MinThresholdToken1
		maxThresholdToken1Cache := s.MaxThresholdToken1
		numStepsToken0FeeCurveCache := s.NumStepsToken0FeeCurve
		if s.MinThresholdToken1.Cmp(constants.BigZero) == 0 ||
			s.MaxThresholdToken1.Cmp(constants.BigZero) == 0 ||
			s.MaxThresholdToken1.Cmp(s.MinThresholdToken1) <= 0 {
			return constants.BigZero
		}
		reserve1Total := new(big.Int).Add(s.Reserve1, s.AmountToken1LendingPool)
		expectedToken1Out := amountIn
		amount1AfterSwap := constants.BigZero
		if reserve1Total.Cmp(expectedToken1Out) > 0 {
			amount1AfterSwap = new(big.Int).Sub(reserve1Total, expectedToken1Out)
		}
		var feeInBips uint32
		if amount1AfterSwap.Cmp(maxThresholdToken1Cache) > 0 {
			feeInBips = s.FeeStepwiseInBips[0]
		} else {
			tickNumberNumerator := new(big.Int).Mul(new(big.Int).Sub(maxThresholdToken1Cache, amount1AfterSwap), numStepsToken0FeeCurveCache)
			tickNumberDenominator := new(big.Int).Sub(maxThresholdToken1Cache, minThresholdToken1Cache)
			tickNumber := tickNumberNumerator.Div(tickNumberNumerator, tickNumberDenominator)
			if tickNumber.Cmp(numStepsToken0FeeCurveCache) >= 0 {
				feeInBips = s.FeeStepwiseInBips[numStepsToken0FeeCurveCache.Int64()-1]
			} else {
				feeInBips = s.FeeStepwiseInBips[tickNumber.Int64()]
			}
		}
		a := 10000 * feeInBips
		b := 10000 - feeInBips
		return new(big.Int).SetUint64(uint64(a / b))
	}
	return constants.BigZero
}
