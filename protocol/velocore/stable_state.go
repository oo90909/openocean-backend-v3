package velocore

import (
	"math/big"
	"slices"

	"backend.v3/abis/generated/velocore"
	"backend.v3/constants"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type stableState struct {
	Fee        *big.Int   `json:"fee"`
	Amp        *big.Int   `json:"amp"`
	Scales     []uint8    `json:"scales"`
	Balances   []*big.Int `json:"bals"`
	LpBalances []*big.Int `json:"lpbals"`
}

func (s *stableState) compute(i, j int, input *big.Int) (c stableState, output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	input = new(big.Int).Mul(input, constants.BigPows[s.Scales[i]])
	ai, li, di := s.scaledStates(i)
	aj, lj, dj := s.scaledStates(j)

	d := s.partialInvariant(new(big.Int).Add(ai, input), li)
	d = d.Sub(new(big.Int).Add(di, dj), d)
	ac := new(big.Int).Mul(s.Amp, lj)
	ac = ac.Mul(ac, big.NewInt(4)).Quo(ac, constants.BigPows[18]).Mul(ac, lj)

	output = new(big.Int).Mul(d, d)
	output = s.sqrt(output.Add(output, ac))
	output = output.Add(output, constants.BigOne).Add(output, d).Quo(output, constants.BigTwo)
	output = output.Sub(output, aj).Quo(output, constants.BigPows[s.Scales[j]]).Abs(output)
	fee := new(big.Int).Mul(output, s.Fee)
	output = output.Sub(output, fee.Div(fee, constants.BigPows[18]))
	return
}

func (s *stableState) partialInvariant(a, l *big.Int) *big.Int {
	if a.Cmp(constants.BigZero) == 0 {
		if l.Cmp(constants.BigZero) != 0 {
			panic("partialInvariant: invalid input")
		}
		return new(big.Int)
	}

	r := new(big.Int).Mul(l, s.Amp)
	return r.Quo(r, constants.BigPows[18]).Mul(r, l).Quo(r, a).Sub(a, r)
}

func (s *stableState) scaledStates(i int) (*big.Int, *big.Int, *big.Int) {
	scale := constants.BigPows[s.Scales[i]]
	l := new(big.Int).Sub(maxUint128, s.LpBalances[i])
	l = l.Mul(l, scale)
	a := new(big.Int).Mul(s.Balances[i], scale)
	return a, l, s.partialInvariant(a, l)
}

func (s *stableState) sqrt(x *big.Int) *big.Int {
	r := sqrt(x)
	if new(big.Int).Mul(r, r).Cmp(x) < 0 {
		r = r.Add(r, constants.BigOne)
	}
	return r
}

func (s *stableState) swap(p *stableProtocol, event *velocore.VelocoreFacetSwap) (*stableState, error) {
	balances := make([]*big.Int, len(s.Balances))
	copy(balances, s.Balances)
	lpBalances := make([]*big.Int, len(s.LpBalances))
	copy(lpBalances, s.LpBalances)

	for i, ref := range event.TokenRef {
		t := common.BytesToAddress(ref[:])
		if t == p.Address() {
			if idx := int(ref[11]); idx < len(lpBalances) {
				lpBalances[idx] = new(big.Int).Add(lpBalances[idx], event.Delta[i])
			}
		} else if idx := slices.IndexFunc(p.tokens, func(v token.Token) bool { return v.Address() == t }); idx >= 0 {
			balances[idx] = new(big.Int).Add(balances[idx], event.Delta[i])
		}
	}

	return &stableState{
		Fee:        s.Fee,
		Amp:        s.Amp,
		Scales:     s.Scales,
		Balances:   balances,
		LpBalances: lpBalances,
	}, nil
}
