package woo

import (
	"math/big"

	"backend.v3/constants"
)

type sovereignState struct {
	Reserve1 *big.Int `json:"reserve1"`

	FeeStepwiseInBips []*big.Int `json:"bips"`

	MinThresholdToken1      *big.Int `json:"minToken1"`
	MaxThresholdToken1      *big.Int `json:"maxToken1"`
	NumStepsToken0FeeCurve  *big.Int `json:"numStepsToken0"`
	AmountToken1LendingPool *big.Int `json:"amountToken1"`
}

func (s *sovereignState) compute(token0 bool, input *big.Int) (output *big.Int) {
	if token0 {
		if s.MinThresholdToken1.Cmp(constants.BigZero) == 0 ||
			s.MaxThresholdToken1.Cmp(constants.BigZero) == 0 ||
			s.MaxThresholdToken1.Cmp(s.MinThresholdToken1) <= 0 {
			return constants.BigZero
		}
	}
	feeInBips := s.getSwapFeeInBips(token0, input)
	q := new(big.Int).Mul(input, constants.FeeDenominator)
	return q.Div(q, feeInBips.Add(feeInBips, constants.FeeDenominator))
}

func (s *sovereignState) getSwapFeeInBips(token0 bool, amountIn *big.Int) *big.Int {
	if token0 {
		minThresholdToken1Cache := s.MinThresholdToken1
		maxThresholdToken1Cache := s.MaxThresholdToken1
		numStepsToken0FeeCurveCache := s.NumStepsToken0FeeCurve
		reserve1Total := new(big.Int).Add(s.Reserve1, s.AmountToken1LendingPool)
		expectedToken1Out := amountIn
		amount1AfterSwap := constants.BigZero
		if reserve1Total.Cmp(expectedToken1Out) > 0 {
			amount1AfterSwap = new(big.Int).Sub(reserve1Total, expectedToken1Out)
		}
		var feeInBips *big.Int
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
		p := new(big.Int).Mul(constants.FeeDenominator, feeInBips)
		return p.Div(p, new(big.Int).Sub(constants.FeeDenominator, feeInBips))
	}
	return constants.BigZero
}
