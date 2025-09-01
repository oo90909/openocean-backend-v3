package balancer

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/slices"
	"github.com/holiman/uint256"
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

	balances := make([]*abis.Uint256, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDownU256(uint256.MustFromBig(b), uint256.MustFromBig(s.Rates[k]))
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

	balances[i] = new(big.Int).Add(balances[i], input)
	balance := s.balanceGivenInvariant(slices.Map(balances, func(i int, b *big.Int) *abis.Uint256 {
		return uint256.MustFromBig(b)
	}), uint256.MustFromBig(s.Invariant), j)

	output = new(big.Int).Sub(balances[j], balance)
	output = divDownFixed(output.Sub(output, constants.BigOne), s.Rates[j])
	return
}

func (s *v2StableState) invariant(balances []*abis.Uint256, roundUp bool) *big.Int {
	sum := new(abis.Uint256)
	for _, b := range balances {
		sum = sum.Add(sum, b)
	}
	if sum.Sign() == 0 {
		return sum.ToBig()
	}

	n := uint256.NewInt(uint64(len(balances)))
	n1 := new(abis.Uint256).AddUint64(n, 1)
	prev := new(abis.Uint256)
	invariant := sum.Clone()
	amp := new(abis.Uint256).Mul(uint256.MustFromBig(s.Amp), n)
	pd := new(abis.Uint256)
	t := new(abis.Uint256)
	tn := new(abis.Uint256)
	td := new(abis.Uint256)
	for range 255 {
		pd = pd.Mul(balances[0], n)
		for j := 1; j < len(balances); j++ {
			pd = divU256(mulU256(mulU256(pd, balances[j], t), n, t), invariant, pd, roundUp)
		}

		prev.Set(invariant)
		invariant = divU256(
			tn.Add(mulU256(mulU256(n, invariant, tn), invariant, tn), divU256(mulU256(mulU256(amp, sum, t), pd, t), ampPrecision, t, roundUp)),
			td.Add(mulU256(n1, invariant, td), divU256(mulU256(t.Sub(amp, ampPrecision), pd, t), ampPrecision, t, !roundUp)),
			invariant,
			roundUp,
		)

		if invariant.Gt(prev) {
			if t.Sub(invariant, prev).Cmp(constants.U256One) <= 0 {
				return invariant.ToBig()
			}
		} else if t.Sub(prev, invariant).Cmp(constants.U256One) <= 0 {
			return invariant.ToBig()
		}
	}
	panic("invariant: not converge")
}

func (s *v2StableState) balanceGivenInvariant(balances []*abis.Uint256, invariant *abis.Uint256, idx int) *big.Int {
	n := uint256.NewInt(uint64(len(balances)))
	amp := new(abis.Uint256).Mul(uint256.MustFromBig(s.Amp), n)
	sum := new(abis.Uint256).Set(balances[0])
	pd := new(abis.Uint256).Mul(balances[0], n)
	t := new(abis.Uint256)
	for i := 1; i < len(balances); i++ {
		pd = pd.Div(mulU256(mulU256(pd, balances[i], t), n, t), invariant)
		sum = sum.Add(sum, balances[i])
	}
	sum = sum.Sub(sum, balances[idx])

	inv2 := mulU256(invariant, invariant, nil)
	c := mulU256(mulU256(divUpU256(inv2, mulU256(amp, pd, t), nil), ampPrecision, t), balances[idx], nil)
	b := sum.Add(sum, mulU256(t.Div(invariant, amp), ampPrecision, t))
	b = b.Sub(b, invariant)

	prev := new(abis.Uint256)
	balance := divUpU256(inv2.Add(inv2, c), t.Add(invariant, b), nil)
	tn := new(abis.Uint256)
	td := new(abis.Uint256)
	for range 255 {
		prev.Set(balance)
		balance = divUpU256(
			tn.Add(mulU256(balance, balance, tn), c),
			td.Add(mulU256(balance, constants.U256Two, td), b),
			balance,
		)

		if balance.Gt(prev) {
			if t.Sub(balance, prev).Cmp(constants.U256One) <= 0 {
				return balance.ToBig()
			}
		} else if t.Sub(prev, balance).Cmp(constants.U256One) <= 0 {
			return balance.ToBig()
		}
	}
	panic("balanceGivenInvariant: not converge")
}
