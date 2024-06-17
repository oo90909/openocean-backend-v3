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
	Weight        *big.Int   `json:"w"` // tokenWeights[0]
	Balances      []*big.Int `json:"bs"`
}

func (s *volatileState) compute(i, j int, input *big.Int) (c volatileState, output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	unit := constants.BigPows[18]
	a := []*big.Int{
		new(big.Int).Add(s.Balances[j], constants.BigOne),
		new(big.Int).Add(s.Balances[i], constants.BigOne),
	}
	weights := []*big.Int{s.Weights[j], s.Weights[i]}
	r := []*big.Int{math.MaxBig256, input}
	effectiveFee := s.effectiveFee()

	growth := new(big.Int).Set(unit)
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
			g = g.Mul(unit, g).Quo(g, a[k])
			if g.Cmp(constants.BigPows[16]) <= 0 || g.Cmp(constants.BigPows[20]) >= 0 {
				output = s.logarithmicCompute(a, weights, r)
				return
			}
			growth = growth.Mul(growth, rpow(g, weights[k], unit)).Quo(growth, unit)
		}
	}

	_, g := powReciprocal(growth, new(big.Int).Neg(unknownWeight))
	for k := range r {
		if r[k].Cmp(math.MaxBig256) == 0 {
			b := ceilDiv(new(big.Int).Mul(g, a[k]), unit)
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

func (s *volatileState) logarithmicCompute(a, weights, r []*big.Int) *big.Int {
	unit := constants.BigPows[18]
	logA := make([]*big.Int, len(a))
	// logInvariant := new(big.Int)
	for i := range a {
		logA[i] = log2(convert(a[i]))
		// logInvariant = logInvariant.Add(logInvariant, new(big.Int).Mul(logA[i], convert(weights[i])))
	}
	// logInvariant = logInvariant.Quo(logInvariant, convert(s.Weight))

	logGrowth := new(big.Int)
	k := exp2(new(big.Int))
	effectiveFee := new(big.Int).Mul(s.Fee, constants.BigPows[9])
	unknownWeight := new(big.Int)
	for i := range r {
		if r[i].Cmp(math.MaxBig256) == 0 {
			unknownWeight = unknownWeight.Add(unknownWeight, convert(weights[i]))
		} else {
			b := convert(new(big.Int).Add(a[i], r[i]))
			aPrime := new(big.Int).Mul(convert(a[i]), k)
			bPrime := new(big.Int).Quo(b, unit)
			fee := new(big.Int)
			if bPrime.Cmp(aPrime) > 0 {
				fee = fee.Sub(bPrime, aPrime).Mul(fee, effectiveFee)
			}
			logGrowth = logGrowth.Add(logGrowth, b.Set(log2(b.Sub(b, fee))).Sub(b, logA[i]).Mul(convert(s.Weights[i]), b))
		}
	}
	logG := logGrowth.Neg(logGrowth).Quo(logGrowth, unknownWeight)

	for i := range r {
		if r[i].Cmp(math.MaxBig256) == 0 {
			logB := new(big.Int).Add(logG, logA[i])
			b := exp2(logB.Add(logB, big.NewInt(100000)))
			aPrime := new(big.Int).Mul(convert(a[i]), k)
			bPrime := new(big.Int).Quo(b, unit)
			if prime := bPrime.Sub(bPrime, aPrime); prime.Cmp(constants.BigZero) > 0 {
				b = b.Add(b, new(big.Int).Quo(prime, new(big.Int).Sub(unit, effectiveFee))).Sub(b, prime)
			}
			r[i] = b.Sub(b, convert(a[i])).Quo(b, unit) // reverse conversion
		}
	}

	return new(big.Int).Abs(r[0])
}

func (s *volatileState) effectiveFee() *big.Int {
	fee := new(big.Int).Set(s.Fee)
	// if s.LastWithdrawTimestamp == uint32(time.Now().Unix()) {
	// 	fee = fee.Mul(fee, s.FeeMultiplier).Quo(fee, constants.BigPows[9])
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
