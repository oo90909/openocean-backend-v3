package balancer

import (
	"math/big"

	"backend.v3/constants"
)

type gyro2State struct {
	Balances       []*big.Int  `json:"bals"`
	SwapFee        *big.Int    `json:"fee"`
	Rates          []*big.Int  `json:"rates"`
	Sqrts          [2]*big.Int `json:"sqrts"`
	VirtualOffsets [2]*big.Int `json:"params"` // calculated once and cached
}

func (s *gyro2State) ensure() *gyro2State {
	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}

	invariant := calculateInvariant(balances, s.Sqrts[0], s.Sqrts[1])
	s.VirtualOffsets[0] = divDownFixed(invariant, s.Sqrts[1])
	s.VirtualOffsets[1] = mulDown(invariant, s.Sqrts[0])
	return s
}

func (s *gyro2State) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	input = mulDown(input, s.Rates[i])

	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}

	virtualInput := new(big.Int).Add(balances[i], mulUp(s.VirtualOffsets[i], new(big.Int).Add(constants.BigPows[18], constants.BigTwo)))
	virtualOutput := new(big.Int).Add(balances[j], mulDown(s.VirtualOffsets[j], new(big.Int).Sub(constants.BigPows[18], constants.BigOne)))
	output = divDownFixed(mulDown(virtualOutput, input), virtualInput.Add(virtualInput, input))
	if output.Cmp(balances[j]) > 0 {
		return constants.BigZero
	}
	output = divDownFixed(output, s.Rates[j])
	return
}
