package balancer

import (
	"math/big"
	goslices "slices"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/slices"
	"github.com/holiman/uint256"
)

type v2ComposableStableState struct {
	v2StableState
	BptIndex int      `json:"bpt"`
	Supply   *big.Int `json:"supply"`
}

func (s *v2ComposableStableState) ensureInvariant() {
	defer func() {
		if r := recover(); r != nil {
			s.Invariant = constants.BigZero
		}
	}()

	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}
	balances = goslices.Delete(balances, s.BptIndex, s.BptIndex+1)
	s.Invariant = s.invariant(slices.Map(balances, func(i int, b *big.Int) *abis.Uint256 {
		return uint256.MustFromBig(b)
	}), false)
}

func (s *v2ComposableStableState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	balances := make([]*big.Int, len(s.Balances))
	copy(balances, s.Balances)
	balances = goslices.Delete(balances, s.BptIndex, s.BptIndex+1)
	rates := make([]*big.Int, len(s.Rates))
	copy(rates, s.Rates)
	rates = goslices.Delete(rates, s.BptIndex, s.BptIndex+1)

	if i != s.BptIndex && j != s.BptIndex {
		if i > s.BptIndex {
			i--
		}
		if j > s.BptIndex {
			j--
		}
		stable := &v2StableState{
			Balances:  balances,
			Amp:       s.Amp,
			SwapFee:   s.SwapFee,
			Rates:     rates,
			Invariant: s.Invariant,
		}
		return stable.compute(i, j, input)
	}

	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	input = mulDown(input, s.Rates[i])
	for k := range balances {
		balances[k] = mulDown(balances[k], rates[k])
	}

	if j == s.BptIndex {
		amounts := make([]*big.Int, len(s.Balances))
		amounts[i] = input
		output = s.joinSwap(balances, goslices.Delete(amounts, s.BptIndex, s.BptIndex+1))
	} else {
		idx := j
		if idx > s.BptIndex {
			idx--
		}
		output = s.exitSwap(balances, idx, input)
	}
	output = divDownFixed(output, s.Rates[j])
	return
}

func (s *v2ComposableStableState) joinSwap(balances []*big.Int, amounts []*big.Int) *big.Int {
	sum := new(big.Int)
	for _, b := range balances {
		sum = sum.Add(sum, b)
	}

	balanceRatios := make([]*big.Int, len(amounts))
	invariantRatio := new(big.Int)
	for i, b := range balances {
		if amounts[i] == nil {
			amounts[i] = constants.BigZero
		}
		balanceRatios[i] = divDownFixed(new(big.Int).Add(b, amounts[i]), b)
		invariantRatio = invariantRatio.Add(invariantRatio, mulDown(balanceRatios[i], divDownFixed(b, sum)))
	}

	one := constants.BigPows[18]
	newBalances := make([]*big.Int, len(balances))
	for i, b := range balances {
		var amount *big.Int
		if balanceRatios[i].Cmp(invariantRatio) > 0 {
			nonTaxableAmount := mulDown(b, new(big.Int).Sub(invariantRatio, one))
			amount = new(big.Int).Sub(amounts[i], nonTaxableAmount)
			amount = new(big.Int).Add(nonTaxableAmount, mulDown(amount, new(big.Int).Sub(one, s.SwapFee)))
		} else {
			amount = amounts[i]
		}
		newBalances[i] = new(big.Int).Add(b, amount)
	}

	invariantRatio = divDownFixed(s.invariant(slices.Map(newBalances, func(i int, b *big.Int) *abis.Uint256 {
		return uint256.MustFromBig(b)
	}), false), s.Invariant)
	if invariantRatio.Cmp(one) > 0 {
		return mulDown(s.Supply, new(big.Int).Sub(invariantRatio, one))
	}
	return constants.BigZero
}

func (s *v2ComposableStableState) exitSwap(balances []*big.Int, idx int, input *big.Int) *big.Int {
	invariant := new(big.Int).Set(s.Invariant)
	newInvariant := mulUp(divUpFixed(new(big.Int).Sub(s.Supply, input), s.Supply), invariant)
	balance := s.balanceGivenInvariant(slices.Map(balances, func(i int, b *big.Int) *abis.Uint256 {
		return uint256.MustFromBig(b)
	}), uint256.MustFromBig(newInvariant), idx)
	amount := new(big.Int).Sub(balances[idx], balance)

	sum := new(big.Int)
	for _, b := range balances {
		sum = sum.Add(sum, b)
	}

	currentWeight := divDownFixed(balances[idx], sum)
	taxableAmount := mulUp(amount, complement(currentWeight))
	amount = amount.Sub(amount, taxableAmount)
	return amount.Add(amount, mulDown(taxableAmount, new(big.Int).Sub(constants.BigPows[18], s.SwapFee)))
}
