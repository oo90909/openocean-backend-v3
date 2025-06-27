package balancer

import (
	"math/big"

	"backend.v3/constants"
)

type v2StableState struct {
	Balances  []*big.Int `json:"bals"`
	Amp       *big.Int   `json:"amp"`
	SwapFee   *big.Int   `json:"fee"`
	Rates     []*big.Int `json:"rates"`
	Invariant *big.Int   `json:"inv"`
}

func (s *v2StableState) ensureInvariant() {
	defer func() {
		if r := recover(); r != nil {
			s.Invariant = constants.BigZero
		}
	}()

	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}
	s.Invariant = s.invariant(balances, true)
}

func (s *v2StableState) compute(i, j int, input *big.Int) (output *big.Int) {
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

	invariant := new(big.Int).Set(s.Invariant)
	balances[i] = new(big.Int).Add(balances[i], input)
	balance := s.balanceGivenInvariant(balances, invariant, j)

	output = new(big.Int).Sub(balances[j], balance)
	output = divDownFixed(output.Sub(output, constants.BigOne), s.Rates[j])
	return
}

func (s *v2StableState) invariant(balances []*big.Int, roundUp bool) *big.Int {
	sum := new(big.Int)
	for _, b := range balances {
		sum = sum.Add(sum, b)
	}
	if sum.Cmp(constants.BigZero) == 0 {
		return sum
	}

	n := big.NewInt(int64(len(balances)))
	n1 := new(big.Int).Add(n, constants.BigOne)
	prev := new(big.Int)
	invariant := new(big.Int).Set(sum)
	amp := new(big.Int).Mul(s.Amp, n)
	for i := 0; i < 255; i++ {
		pd := new(big.Int).Mul(balances[0], n)
		for j := 1; j < len(balances); j++ {
			pd = div(mul(mul(pd, balances[j]), n), invariant, roundUp)
		}
		prev.Set(invariant)
		invariant = div(
			new(big.Int).Add(mul(mul(n, invariant), invariant), div(mul(mul(amp, sum), pd), ampPrecision, roundUp)),
			new(big.Int).Add(mul(n1, invariant), div(mul(new(big.Int).Sub(amp, ampPrecision), pd), ampPrecision, !roundUp)),
			roundUp,
		)

		if prev.Sub(prev, invariant).Abs(prev).Cmp(constants.BigOne) <= 0 {
			return invariant
		}
	}
	panic("invariant: not converge")
}

func (s *v2StableState) balanceGivenInvariant(balances []*big.Int, invariant *big.Int, idx int) *big.Int {
	n := big.NewInt(int64(len(balances)))
	amp := new(big.Int).Mul(s.Amp, n)
	sum := new(big.Int).Set(balances[0])
	pd := new(big.Int).Mul(balances[0], n)
	for i := 1; i < len(balances); i++ {
		pd = divDown(mul(mul(pd, balances[i]), n), invariant)
		sum = sum.Add(sum, balances[i])
	}
	sum = sum.Sub(sum, balances[idx])

	inv2 := mul(invariant, invariant)
	c := mul(mul(divUp(inv2, mul(amp, pd)), ampPrecision), balances[idx])
	b := sum.Add(sum, mul(divDown(invariant, amp), ampPrecision))
	b = b.Sub(b, invariant)

	prev := new(big.Int)
	balance := divUp(inv2.Add(inv2, c), new(big.Int).Add(invariant, b))
	for i := 0; i < 255; i++ {
		prev.Set(balance)
		balance = divUp(
			new(big.Int).Add(mul(balance, balance), c),
			new(big.Int).Add(mul(balance, constants.BigTwo), b),
		)

		if prev.Sub(prev, balance).Abs(prev).Cmp(constants.BigOne) <= 0 {
			return balance
		}
	}
	panic("balanceGivenInvariant: not converge")
}
