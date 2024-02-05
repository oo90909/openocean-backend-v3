package uniswap

import (
	"fmt"
	"math/big"
	"time"

	"backend.v3/constants"
	"backend.v3/pkg/abdk"
)

var (
	maxBlockDiffSeconds = big.NewInt(300)

	legacyFeesBase  = big.NewInt(10000)
	legacyFeesLp    = big.NewInt(5)
	legacyFeesPool  = big.NewInt(2)
	defaultFeesBase = big.NewInt(1_000_000)

	approxPrecision     = constants.BigOne
	approxPrecisionBase = big.NewInt(1_000_000)
)

type smarState struct {
	Legacy                bool     `json:"legacy"`
	Reserve0              *big.Int `json:"rsv0"`
	Reserve1              *big.Int `json:"rsv1"`
	FictiveReserve0       *big.Int `json:"fRsv0"`
	FictiveReserve1       *big.Int `json:"fRsv1"`
	PriceAverage0         *big.Int `json:"priceAvg0"`
	PriceAverage1         *big.Int `json:"priceAvg1"`
	PriceAverageTimestamp int64    `json:"priceAvgTs"`
	FeesBase              *big.Int `json:"feesB"`
	FeesLp                *big.Int `json:"feesLp,omitempty"`
	FeesPool              *big.Int `json:"feesPool,omitempty"`
}

type smar struct {
	reserve        *big.Int
	fictiveReserve *big.Int
	priceAverage   *big.Int
}

func (s *smarState) compute(input *big.Int, zeroForOne bool) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	in := &smar{reserve: s.Reserve0, fictiveReserve: s.FictiveReserve0, priceAverage: s.PriceAverage0}
	out := &smar{reserve: s.Reserve1, fictiveReserve: s.FictiveReserve1, priceAverage: s.PriceAverage1}
	if !zeroForOne {
		in, out = out, in
	}
	if in.reserve.Cmp(constants.BigZero) <= 0 || in.fictiveReserve.Cmp(constants.BigZero) <= 0 || out.reserve.Cmp(constants.BigZero) <= 0 || out.fictiveReserve.Cmp(constants.BigZero) <= 0 {
		return constants.BigZero
	}
	in.priceAverage, out.priceAverage = s.updatedPriceAverage(in, out)

	reverseFeesTotal := new(big.Int).Sub(s.FeesBase, s.FeesLp)
	reverseFeesTotal = reverseFeesTotal.Sub(reverseFeesTotal, s.FeesPool)

	inputWithFees := new(big.Int).Mul(input, reverseFeesTotal)
	inputWithFees = inputWithFees.Div(inputWithFees, s.FeesBase)
	firstInput := s.computeFirstTradeQtyIn(in, out, inputWithFees, reverseFeesTotal)

	if firstInput.Cmp(inputWithFees) == 0 && s.ratioApproxEq(in, out) {
		in.fictiveReserve, out.fictiveReserve = s.computeFictiveReserves(in, out)
	}

	firstInputNoFees := new(big.Int).Mul(firstInput, s.FeesBase)
	firstInputNoFees = firstInputNoFees.Div(firstInputNoFees, reverseFeesTotal)
	output = s.applyKConstRuleOut(in, out, firstInputNoFees, reverseFeesTotal)
	input = new(big.Int).Sub(input, firstInputNoFees)

	if firstInput.Cmp(inputWithFees) < 0 {
		in.fictiveReserve, out.fictiveReserve = s.computeFictiveReserves(in, out)
		output = new(big.Int).Add(output, s.applyKConstRuleOut(in, out, input, reverseFeesTotal))
	}
	return
}

func (s *smarState) updatedPriceAverage(in, out *smar) (*big.Int, *big.Int) {
	current := time.Now().Unix() // simulate the block timestamp
	if current < s.PriceAverageTimestamp {
		panic("invalid timestamp")
	}

	if s.PriceAverageTimestamp == 0 {
		return in.fictiveReserve, out.fictiveReserve
	} else if s.PriceAverageTimestamp == current {
		return in.priceAverage, out.priceAverage
	} else {
		diff := big.NewInt(current - s.PriceAverageTimestamp)
		if diff.Cmp(maxBlockDiffSeconds) > 0 {
			diff.Set(maxBlockDiffSeconds)
		}
		inPrice := in.fictiveReserve
		outPrice := new(big.Int).Mul(out.priceAverage, in.fictiveReserve)
		outPrice = outPrice.Mul(new(big.Int).Sub(maxBlockDiffSeconds, diff), outPrice).Div(outPrice, in.priceAverage)
		outPrice = outPrice.Add(outPrice, new(big.Int).Mul(diff, out.fictiveReserve)).Div(outPrice, maxBlockDiffSeconds)
		return inPrice, outPrice
	}
}

func (s *smarState) computeFirstTradeQtyIn(in, out *smar, amount, reverseFeesTotal *big.Int) *big.Int {
	if new(big.Int).Mul(out.fictiveReserve, in.priceAverage).Cmp(new(big.Int).Mul(in.fictiveReserve, out.priceAverage)) > 0 {
		sub := new(big.Int).Sub(s.FeesBase, s.FeesPool)
		sub = sub.Lsh(sub, 1).Sub(sub, s.FeesLp).Mul(in.fictiveReserve, sub)
		div := new(big.Int).Sub(s.FeesBase, s.FeesPool)
		div = div.Lsh(div, 1)

		inSqrt := new(big.Int).Mul(in.fictiveReserve, out.fictiveReserve)
		inSqrt = inSqrt.Lsh(inSqrt, 2).Div(inSqrt, out.priceAverage).Mul(inSqrt, in.priceAverage)
		inSqrt = inSqrt.Mul(inSqrt, new(big.Int).Mul(reverseFeesTotal, new(big.Int).Sub(s.FeesBase, s.FeesPool)))
		inSqrt = inSqrt.Add(inSqrt, new(big.Int).Mul(new(big.Int).Mul(in.fictiveReserve, in.fictiveReserve), new(big.Int).Mul(s.FeesLp, s.FeesLp)))

		comp := new(big.Int).Mul(amount, div)
		comp = comp.Add(sub, comp)
		if inSqrt.Cmp(new(big.Int).Mul(comp, comp)) < 0 {
			result := abdk.Sqrt(inSqrt)
			return result.Sub(result, sub).Div(result, div)
		}
	}
	return amount
}

func (s *smarState) ratioApproxEq(in, out *smar) bool {
	x := new(big.Int).Mul(in.fictiveReserve, out.priceAverage)
	y := new(big.Int).Mul(in.priceAverage, out.fictiveReserve)
	if x.Cmp(y) == 0 {
		return true
	} else if x.Cmp(y) > 0 {
		return x.Cmp(new(big.Int).Add(new(big.Int).Set(y), y.Mul(y, approxPrecision).Div(y, approxPrecisionBase))) < 0
	} else {
		return y.Cmp(new(big.Int).Add(new(big.Int).Set(x), x.Mul(x, approxPrecision).Div(x, approxPrecisionBase))) < 0
	}
}

func (s *smarState) computeFictiveReserves(in, out *smar) (inReserve *big.Int, outReserve *big.Int) {
	if new(big.Int).Mul(out.reserve, in.fictiveReserve).Cmp(new(big.Int).Mul(in.reserve, out.fictiveReserve)) < 0 {
		t := new(big.Int).Mul(out.reserve, out.reserve)
		t = t.Div(t, out.fictiveReserve).Mul(t, in.fictiveReserve).Div(t, in.reserve)

		fmt.Println(t)

		outReserve = new(big.Int).Add(out.reserve, t)
		inReserve = new(big.Int).Mul(t, in.fictiveReserve)
		inReserve = inReserve.Div(inReserve, out.fictiveReserve).Add(inReserve, t.Mul(out.reserve, in.fictiveReserve).Div(t, out.fictiveReserve))
	} else {
		inReserve = new(big.Int).Mul(in.fictiveReserve, out.reserve)
		inReserve = inReserve.Div(inReserve, out.fictiveReserve).Add(inReserve, in.reserve)
		outReserve = new(big.Int).Mul(in.reserve, out.fictiveReserve)
		outReserve = outReserve.Div(outReserve, in.fictiveReserve).Add(outReserve, out.reserve)
	}
	return inReserve.Rsh(inReserve, 2), outReserve.Rsh(outReserve, 2)
}

func (s *smarState) applyKConstRuleOut(in, out *smar, amount, reverseFeesTotal *big.Int) *big.Int {
	amountWithFee := new(big.Int).Mul(amount, reverseFeesTotal)
	numerator := new(big.Int).Mul(amountWithFee, out.fictiveReserve)
	denominator := new(big.Int).Mul(in.fictiveReserve, s.FeesBase)
	denominator = denominator.Add(denominator, amountWithFee)
	output := numerator.Div(numerator, denominator)

	amountWithFee = amountWithFee.Add(amountWithFee, new(big.Int).Mul(amount, s.FeesLp)).Div(amountWithFee, s.FeesBase)
	in.reserve = new(big.Int).Add(in.reserve, amountWithFee)
	in.fictiveReserve = new(big.Int).Add(in.fictiveReserve, amountWithFee)
	out.reserve = new(big.Int).Sub(out.reserve, output)
	out.fictiveReserve = new(big.Int).Sub(out.fictiveReserve, output)

	return output
}
