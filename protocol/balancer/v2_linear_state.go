package balancer

// import (
// 	"math/big"

// 	"backend.v3/constants"
// )

// type v2LinearState struct {
// 	BptIndex     int        `json:"bpt"`
// 	MainIndex    int        `json:"m"`
// 	WrapperIndex int        `json:"wr"`
// 	Balances     []*big.Int `json:"bals"`
// 	SwapFee      *big.Int   `json:"fee"`
// 	Rates        []*big.Int `json:"rates"`
// 	Targets      []*big.Int `json:"tgt"`
// 	Supply       *big.Int   `json:"supply"`
// }

// func (s *v2LinearState) compute(i, j int, input *big.Int) (output *big.Int) {
// 	defer func() {
// 		if r := recover(); r != nil {
// 			output = constants.BigZero
// 		}
// 	}()

// 	balances := make([]*big.Int, len(s.Balances))
// 	for k, b := range s.Balances {
// 		balances[k] = mulDown(b, s.Rates[k])
// 	}
// 	input = mulUp(input, s.Rates[i])

// 	switch i {
// 	case s.BptIndex:
// 		output = s.computeBptInput(j, balances, input)
// 	case s.MainIndex:
// 		output = s.computeMainInput(j, balances, input)
// 	case s.WrapperIndex:
// 		output = s.computeWrapperInput(j, balances, input)
// 	default:
// 		output = constants.BigZero
// 	}
// 	return divDownFixed(output, s.Rates[j])
// }

// func (s *v2LinearState) computeBptInput(to int, balances []*big.Int, input *big.Int) *big.Int {
// 	supply := new(big.Int).Sub(s.Supply, balances[s.BptIndex])
// 	// bpt -> main
// 	if to == s.MainIndex {
// 		nominal := s.toNominal(balances[s.MainIndex])
// 		invariant := new(big.Int).Add(nominal, balances[s.WrapperIndex])
// 		delta := s.fromNominal(new(big.Int).Sub(nominal, divDown(mul(invariant, input), supply)))
// 		return delta.Sub(balances[s.MainIndex], delta)
// 	}
// 	// bpt -> wrapper
// 	nominal := s.toNominal(balances[s.MainIndex])
// 	invariant := new(big.Int).Add(nominal, balances[s.WrapperIndex])
// 	bpt := new(big.Int).Sub(supply, input)
// 	delta := new(big.Int).Sub(divUp(mul(bpt, invariant), supply), nominal)
// 	return delta.Sub(balances[s.WrapperIndex], delta)
// }

// func (s *v2LinearState) computeMainInput(to int, balances []*big.Int, input *big.Int) *big.Int {
// 	supply := new(big.Int).Sub(s.Supply, balances[s.BptIndex])
// 	// main -> wrapper
// 	if to == s.WrapperIndex {
// 		prev := s.toNominal(balances[s.MainIndex])
// 		after := s.toNominal(new(big.Int).Add(balances[s.MainIndex], input))
// 		return after.Sub(after, prev)
// 	}
// 	// main -> bpt
// 	if supply.Cmp(constants.BigZero) == 0 {
// 		return s.toNominal(input)
// 	}
// 	prev := s.toNominal(balances[s.MainIndex])
// 	after := s.toNominal(new(big.Int).Add(balances[s.MainIndex], input))
// 	delta := after.Sub(after, prev)
// 	invariant := new(big.Int).Add(prev, balances[s.WrapperIndex])
// 	return divDown(mul(supply, delta), invariant)
// }

// func (s *v2LinearState) computeWrapperInput(to int, balances []*big.Int, input *big.Int) *big.Int {
// 	supply := new(big.Int).Sub(s.Supply, balances[s.BptIndex])
// 	// wrapper -> main
// 	if to == s.MainIndex {
// 		nominal := s.toNominal(balances[s.MainIndex])
// 		delta := s.fromNominal(nominal.Sub(nominal, input))
// 		return delta.Sub(balances[s.MainIndex], delta)
// 	}
// 	// wrapper -> bpt
// 	if supply.Cmp(constants.BigZero) == 0 {
// 		return s.toNominal(input)
// 	}
// 	nominal := s.toNominal(balances[s.MainIndex])
// 	invariant := new(big.Int).Add(nominal, balances[s.WrapperIndex])
// 	delta := divDown(mul(supply, new(big.Int).Add(nominal, new(big.Int).Add(balances[s.WrapperIndex], input))), invariant)
// 	return delta.Sub(delta, supply)
// }

// func (s *v2LinearState) toNominal(real *big.Int) *big.Int {
// 	lower := s.Targets[0]
// 	upper := s.Targets[1]
// 	if real.Cmp(lower) < 0 {
// 		fees := mulDown(new(big.Int).Sub(lower, real), s.SwapFee)
// 		return fees.Sub(real, fees)
// 	} else if real.Cmp(upper) <= 0 {
// 		return new(big.Int).Set(real)
// 	}
// 	fees := mulDown(new(big.Int).Sub(real, upper), s.SwapFee)
// 	return fees.Sub(real, fees)
// }

// func (s *v2LinearState) fromNominal(nominal *big.Int) *big.Int {
// 	lower := s.Targets[0]
// 	upper := s.Targets[1]
// 	one := constants.BigPows[18]
// 	if nominal.Cmp(lower) < 0 {
// 		return divDownFixed(new(big.Int).Add(nominal, mulDown(s.SwapFee, lower)), new(big.Int).Add(one, s.SwapFee))
// 	} else if nominal.Cmp(upper) <= 0 {
// 		return new(big.Int).Set(nominal)
// 	}
// 	return divDownFixed(new(big.Int).Sub(nominal, mulDown(s.SwapFee, upper)), new(big.Int).Sub(one, s.SwapFee))
// }
