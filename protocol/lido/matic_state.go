package lido

import (
	"math/big"

	"backend.v3/constants"
)

type stakingMaticState struct {
	totalSupply *big.Int //`json:"ts"`
	poolMatic   *big.Int //`json:"pm"`
}

func (s *stakingMaticState) compute(input *big.Int, stEth bool) *big.Int {
	if stEth {
		ratio := new(big.Int).Div(new(big.Int).Mul(s.totalSupply, constants.BigPows[18]), s.poolMatic)
		return multiplyAndDivideFloor(input, ratio, constants.BigPows[18])
	}
	return constants.BigZero
}
