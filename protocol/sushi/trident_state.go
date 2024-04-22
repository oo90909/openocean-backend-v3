package sushi

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/token"
)

var (
	fd    = big.NewInt(10000)
	scale = constants.BigPows[18]
)

type totals struct {
	Elastic *big.Int `json:"el"`
	Base    *big.Int `json:"b"`
}

// func (t *totals) toElastic(base *big.Int) *big.Int {
// 	if t.Base.Cmp(constants.BigZero) == 0 {
// 		return base
// 	}
// 	elastic := new(big.Int).Mul(base, t.Elastic)
// 	return elastic.Div(elastic, t.Base)
// }

// func (t *totals) toBase(elastic *big.Int) *big.Int {
// 	if t.Elastic.Cmp(constants.BigZero) == 0 {
// 		return elastic
// 	}
// 	base := new(big.Int).Mul(elastic, t.Base)
// 	return base.Div(base, t.Elastic)
// }

type tridentState struct {
	Reserve0 *big.Int `json:"rsv0"`
	Reserve1 *big.Int `json:"rsv1"`
	Fee      *big.Int `json:"fee"`
	Totals0  *totals  `json:"t0"`
	Totals1  *totals  `json:"t1"`
}

func (s *tridentState) compute(from, to token.Token, input *big.Int, stable bool) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()
	if stable {
		return s.computeStable(from, to, input)
	}
	return s.computeConstant(from, to, input)
}

func (s *tridentState) computeConstant(from, to token.Token, input *big.Int) *big.Int {
	inReserve, outReserve := s.Reserve0, s.Reserve1
	// inTotals, outTotals := s.Totals0, s.Totals1
	if to.SortsBefore(from) {
		inReserve, outReserve = outReserve, inReserve
		// inTotals, outTotals = outTotals, inTotals
	}

	fn := s.Fee
	// input = inTotals.toBase(input)
	inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))              // input * (fd - fn)
	numerator := new(big.Int).Mul(inAmountWithFee, outReserve)                        // inAmountWithFee * out
	denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd)) // inAmountWithFee + in * fd
	return new(big.Int).Div(numerator, denominator)
	// return outTotals.toElastic(new(big.Int).Div(numerator, denominator))
}

func (s *tridentState) computeStable(from, to token.Token, input *big.Int) *big.Int {
	// inTotals, outTotals := s.Totals0, s.Totals1
	// if to.SortsBefore(from) {
	// 	inTotals, outTotals = outTotals, inTotals
	// }
	// input = inTotals.toElastic(input)

	fee := new(big.Int).Mul(input, s.Fee)
	fee = fee.Div(fee, fd)
	input = new(big.Int).Sub(input, fee)

	decimal0, decimal1 := from.Decimals(), to.Decimals()
	if to.SortsBefore(from) {
		decimal0, decimal1 = decimal1, decimal0
	}
	k := getK(s.Reserve0, s.Reserve1, decimal0, decimal1)

	inReserve := new(big.Int).Mul(s.Reserve0, constants.BigPows[18-decimal0])
	outReserve := new(big.Int).Mul(s.Reserve1, constants.BigPows[18-decimal1])
	if to.SortsBefore(from) {
		inReserve, outReserve = outReserve, inReserve
	}
	input = input.Mul(input, constants.BigPows[18-from.Decimals()])
	y := new(big.Int).Sub(outReserve, getY(input.Add(inReserve, input), k, outReserve))
	output := y.Mul(y, constants.BigPows[to.Decimals()]).Div(y, scale)
	// return outTotals.toBase(output)
	return output
}

// same logic as solidly

func getK(x *big.Int, y *big.Int, decimal0 uint8, decimal1 uint8) *big.Int {
	x = new(big.Int).Mul(x, constants.BigPows[18-decimal0])
	y = new(big.Int).Mul(y, constants.BigPows[18-decimal1])
	// a = x * y / scale
	a := new(big.Int).Set(x)
	a = a.Mul(a, y).Div(a, scale)
	// b = x * x / scale + y * y / scale
	b := new(big.Int).Mul(x, x)
	b = y.Mul(y, y).Div(y, scale).Add(y, b.Div(b, scale))
	// a * b / scale
	return a.Mul(a, b).Div(a, scale)
}

func getY(x *big.Int, xy *big.Int, y *big.Int) *big.Int {
	scale := constants.BigPows[18]

	f := func(x *big.Int, y *big.Int) *big.Int {
		// x * (y * y / scale * y / scale) / scale + (x * x / scale * x / scale) * y / scale
		yy := new(big.Int).Mul(y, y)
		yy = yy.Div(yy, scale).Mul(yy, y).Div(yy, scale).Mul(yy, x).Div(yy, scale)
		xx := new(big.Int).Mul(x, x)
		xx = xx.Div(xx, scale).Mul(xx, x).Div(xx, scale).Mul(xx, y).Div(xx, scale)
		return new(big.Int).Add(yy, xx)
	}

	d := func(x *big.Int, y *big.Int) *big.Int {
		// 3n * x * (y * y / scale) / scale + (x * x / scale * x / scale)
		yy := new(big.Int).Mul(y, y)
		yy = yy.Div(yy, scale).Mul(yy, big.NewInt(3)).Mul(yy, x).Div(yy, scale)
		xx := new(big.Int).Mul(x, x)
		xx = xx.Div(xx, scale).Mul(xx, x).Div(xx, scale)
		return new(big.Int).Add(yy, xx)
	}

	prevY := new(big.Int)
	for i := 0; i < 255; i++ {
		prevY.Set(y)
		k := f(x, y)
		var dy *big.Int
		if k.Cmp(xy) < 0 {
			dy = new(big.Int).Sub(xy, k)
			dy = dy.Mul(dy, scale).Div(dy, d(x, y))
			y = dy.Add(y, dy)
		} else {
			dy = new(big.Int).Sub(k, xy)
			dy = dy.Mul(dy, scale).Div(dy, d(x, y))
			y = dy.Sub(y, dy)
		}
		if prevY.Sub(y, prevY).Abs(prevY).Cmp(constants.BigOne) <= 0 {
			return y
		}
	}
	return y
}

func (s *tridentState) delta(amount, share *big.Int, first bool) *tridentState {
	if first {
		return &tridentState{
			Reserve0: s.Reserve0,
			Reserve1: s.Reserve1,
			Fee:      s.Fee,
			Totals0: &totals{
				Elastic: new(big.Int).Add(s.Totals0.Elastic, amount),
				Base:    new(big.Int).Add(s.Totals0.Base, share),
			},
			Totals1: s.Totals1,
		}
	} else {
		return &tridentState{
			Reserve0: s.Reserve0,
			Reserve1: s.Reserve1,
			Fee:      s.Fee,
			Totals0:  s.Totals0,
			Totals1: &totals{
				Elastic: new(big.Int).Add(s.Totals1.Elastic, amount),
				Base:    new(big.Int).Add(s.Totals1.Base, share),
			},
		}
	}
}
