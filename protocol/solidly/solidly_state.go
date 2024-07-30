package solidly

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/token"
)

type solidlyState struct {
	Reserve0       *big.Int   `json:"rsv0"`
	Reserve1       *big.Int   `json:"rsv1"`
	FeeNumerators  []*big.Int `json:"feeN,omitempty"`
	FeeDenominator *big.Int   `json:"feeD,omitempty"`
	Stable         bool       `json:"stable"` // some pool has dynamic stable flag, e.g. Camelot
}

func (s *solidlyState) encodedFee(zeroForOne bool) *big.Int {
	fn := s.FeeNumerators[0]
	if len(s.FeeNumerators) > 1 && !zeroForOne {
		fn = s.FeeNumerators[1]
	}
	fee := new(big.Int).Set(s.FeeDenominator)
	return fee.Lsh(fee, 12).Add(fee, fn)
}

func (s *solidlyState) compute(from token.Token, to token.Token, amount *big.Int, camelotVariant bool) (output *big.Int) {
	in := new(big.Int)
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		} else if (!camelotVariant || s.Stable) && s.invalid(from, to, in, output) {
			output = constants.BigZero
		}
	}()

	var fn *big.Int
	if len(s.FeeNumerators) < 2 {
		fn = s.FeeNumerators[0]
	} else {
		if from.SortsBefore(to) {
			fn = s.FeeNumerators[0]
		} else {
			fn = s.FeeNumerators[1]
		}
	}
	fd := s.FeeDenominator

	fee := new(big.Int).Set(amount)
	fee = fee.Mul(fee, fn).Div(fee, fd)
	input := new(big.Int).Sub(amount, fee)
	in.Set(input)

	if s.Stable {
		scale := constants.BigPows[18]
		decimal0, decimal1 := from.Decimals(), to.Decimals()
		if to.SortsBefore(from) {
			decimal0, decimal1 = decimal1, decimal0
		}

		k := s.getK(s.Reserve0, s.Reserve1, decimal0, decimal1)
		inReserve := new(big.Int).Mul(s.Reserve0, constants.BigPows[18-decimal0])
		outReserve := new(big.Int).Mul(s.Reserve1, constants.BigPows[18-decimal1])
		if to.SortsBefore(from) {
			inReserve, outReserve = outReserve, inReserve
		}
		input = input.Mul(input, constants.BigPows[18-from.Decimals()])
		y := new(big.Int).Sub(outReserve, getY(input.Add(inReserve, input), k, outReserve))
		output = y.Mul(y, constants.BigPows[to.Decimals()]).Div(y, scale)
		return
	} else if camelotVariant {
		// volatile pool of camelot variant, same as UniswapV2
		inReserve, outReserve := s.Reserve0, s.Reserve1
		if to.SortsBefore(from) {
			inReserve, outReserve = outReserve, inReserve
		}
		input = new(big.Int).Mul(amount, new(big.Int).Sub(fd, fn))
		numerator := new(big.Int).Mul(input, outReserve)
		denominator := new(big.Int).Add(input, new(big.Int).Mul(inReserve, fd))
		output = new(big.Int).Div(numerator, denominator)
		return
	}
	// Volatile
	inReserve, outReserve := s.Reserve0, s.Reserve1
	if to.SortsBefore(from) {
		inReserve, outReserve = outReserve, inReserve
	}
	output = new(big.Int).Mul(outReserve, input)
	output = output.Div(output, input.Add(inReserve, input))
	return
}

func (s *solidlyState) invalid(from, to token.Token, input, output *big.Int) bool {
	balance0, balance1 := s.Reserve0, s.Reserve1
	decimal0, decimal1 := from.Decimals(), to.Decimals()
	if from.SortsBefore(to) {
		balance0 = new(big.Int).Add(balance0, input)
		balance1 = new(big.Int).Sub(balance1, output)
	} else {
		balance0 = new(big.Int).Sub(balance0, output)
		balance1 = new(big.Int).Add(balance1, input)
		decimal0, decimal1 = decimal1, decimal0
	}
	after := s.getK(balance0, balance1, decimal0, decimal1)
	before := s.getK(s.Reserve0, s.Reserve1, decimal0, decimal1)
	return after.Cmp(before) < 0
}

func (s *solidlyState) getK(x *big.Int, y *big.Int, decimal0 uint8, decimal1 uint8) *big.Int {
	if s.Stable {
		scale := constants.BigPows[18]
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
	} else {
		return new(big.Int).Mul(x, y)
	}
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
