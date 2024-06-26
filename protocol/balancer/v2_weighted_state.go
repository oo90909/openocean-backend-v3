package balancer

import (
	"math/big"

	"backend.v3/constants"
)

type v2WeightedState struct {
	Balances []*big.Int `json:"bals"`
	Weights  []*big.Int `json:"ws"`
	SwapFee  *big.Int   `json:"fee"`
	Rates    []*big.Int `json:"rates"`
}

func (s *v2WeightedState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	// input = mulDown(input, s.Rates[i])
	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	in := s.Balances[i]
	if input.Cmp(mulDown(in, maxInRatio)) > 0 {
		return constants.BigZero
	}
	exponent := divDownFixed(s.Weights[i], s.Weights[j])
	denominator := new(big.Int).Add(in, input)
	base := divUpFixed(in, denominator)
	power := powUp(base, exponent)
	// output = divDownFixed(mulDown(s.Balances[j], complement(power)), s.Rates[j])
	output = mulDown(s.Balances[j], complement(power))
	return
}
