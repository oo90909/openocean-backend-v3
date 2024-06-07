package velocore

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

type volatileState struct {
	Fee *big.Int `json:"fee"`
	// LastWithdrawTimestamp uint32     `json:"lwts"`
	FeeMultiplier *big.Int   `json:"fm"`
	Weights       []*big.Int `json:"ws"`
	Weight        *big.Int   `json:"w"`
	Balances      []*big.Int `json:"bs"`
}

func (s *volatileState) compute(i, j int, input *big.Int) (c volatileState, output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	a := []*big.Int{
		new(big.Int).Add(s.Balances[j], constants.BigOne),
		new(big.Int).Add(s.Balances[i], constants.BigOne),
	}
	weights := []*big.Int{s.Weights[j], s.Weights[i]}
	r := []*big.Int{math.MaxBig256, input}
	effectiveFee := s.effectiveFee()

	growth := new(big.Int).Set(constants.BigPows[18])
	unknownWeight := new(big.Int)
	knownWeight := new(big.Int)
	for k := range r {
		if r[k].Cmp(math.MaxBig256) == 0 {
			unknownWeight = unknownWeight.Add(unknownWeight, weights[k])
		} else {
			knownWeight = knownWeight.Add(knownWeight, weights[k])
			b := new(big.Int).Add(a[k], r[k])
			fee := new(big.Int).Set(effectiveFee)
			fee = ceilDivUnsafe(fee.Mul(new(big.Int).Sub(b, a[k]), fee), constants.BigPows[9])

			g := new(big.Int).Sub(b, fee)
			g = g.Mul(constants.BigPows[18], g).Div(g, a[k])
			// if g.Cmp(constants.BigPows[16]) <= 0 || g.Cmp(constants.BigPows[20]) >= 0 {
			// TODO large delta
			// }
			growth = growth.Mul(growth, rpow(g, weights[k], constants.BigPows[18])).Div(growth, constants.BigPows[18])
		}
	}

	_, g := powReciprocal(growth, new(big.Int).Neg(unknownWeight))
	for k := range r {
		if r[k].Cmp(math.MaxBig256) == 0 {
			b := ceilDiv(new(big.Int).Mul(g, a[k]), constants.BigPows[18])
			fee := new(big.Int)
			if b.Cmp(a[k]) > 0 {
				fee = ceilDiv(fee.Sub(b, a[k]).Mul(fee, constants.BigPows[9]), new(big.Int).Sub(constants.BigPows[9], effectiveFee))
				fee = fee.Sub(fee, b).Add(fee, a[k])
			}
			r[k] = b.Add(b, fee).Sub(b, a[k])
		}
	}
	output = new(big.Int).Abs(r[0])
	return
}

func (s *volatileState) effectiveFee() *big.Int {
	fee := new(big.Int).Set(s.Fee)
	// if s.LastWithdrawTimestamp == uint32(time.Now().Unix()) {
	// 	fee = fee.Mul(fee, s.FeeMultiplier).Div(fee, constants.BigPows[9])
	// }
	return fee
}

func (s *volatileState) delta(indices []int, delta []*big.Int) *volatileState {
	balances := make([]*big.Int, len(s.Balances))
	copy(balances, s.Balances)
	for i, idx := range indices {
		if idx >= 0 {
			balances[idx] = new(big.Int).Add(balances[idx], delta[i])
		}
	}
	return &volatileState{
		Fee:           s.Fee,
		FeeMultiplier: s.FeeMultiplier,
		Weights:       s.Weights,
		Weight:        s.Weight,
		Balances:      balances,
	}
}
