package curve

import (
	"math/big"

	"backend.v3/constants"
)

func indices(i, j, baseIndex, baseCoins int) (iBase, jBase, iMeta, jMeta int) {
	iBase, jBase = -1, -1
	if i >= baseIndex && i < baseIndex+baseCoins {
		iBase = i - baseIndex
	}
	if j >= baseIndex && j < baseIndex+baseCoins {
		jBase = j - baseIndex
	}
	iMeta, jMeta = -1, -1
	if i < baseIndex {
		iMeta = i
	} else if i >= baseIndex+baseCoins {
		iMeta = i - baseCoins + 1
	}
	if j < baseIndex {
		jMeta = j
	} else if j >= baseIndex+baseCoins {
		jMeta = j - baseCoins + 1
	}
	return
}

func (s *curveV2State) getDyUnderlying(base *curveV1State, i, j int, dx *big.Int) *big.Int {
	baseIndex := s.Constants.BaseIndex
	baseCoins := int(base.Constants.NCoins.Int64())
	iBase, jBase, iMeta, jMeta := indices(i, j, baseIndex, baseCoins)
	if iBase >= 0 && jBase >= 0 {
		return constants.BigZero
	}
	if iMeta >= 0 && jMeta >= 0 {
		return s.getDy(iMeta, jMeta, dx)
	}
	if iBase >= 0 {
		baseInputs := make([]*big.Int, baseCoins)
		baseInputs[iBase] = dx
		baseOutput := base.calcTokenAmount(baseInputs, true)
		return s.getDy(baseIndex, jMeta, baseOutput)
	}
	if jBase >= 0 {
		baseInput := s.getDy(iMeta, baseIndex, dx)
		output, _ := base.calcWithdrawOneCoin(base.Constants.Rates, baseInput, jBase)
		return output
	}
	return constants.BigZero
}
