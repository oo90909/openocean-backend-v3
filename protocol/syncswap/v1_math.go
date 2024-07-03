package syncswap

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/token"
)

type syncSwapState struct {
	Reserve0 *big.Int   `json:"rsv0"`
	Reserve1 *big.Int   `json:"rsv1"`
	Fees     []*big.Int `json:"fees"`
	Amp      *big.Int   `json:"a,omitempty"`
}

func (s *syncSwapState) compute(from, to token.Token, stable bool, input *big.Int) *big.Int {
	if stable {
		return s.computeStable(from, to, input)
	}
	inReserve, outReserve := s.Reserve0, s.Reserve1
	fn := s.Fees[0]
	if to.SortsBefore(from) {
		inReserve, outReserve = outReserve, inReserve
		fn = s.Fees[1]
	}
	fd := constants.BigPows[5]

	inAmountWithFee := new(big.Int).Mul(input, new(big.Int).Sub(fd, fn))
	numerator := new(big.Int).Mul(inAmountWithFee, outReserve)
	denominator := new(big.Int).Add(inAmountWithFee, new(big.Int).Mul(inReserve, fd))
	return new(big.Int).Div(numerator, denominator)
}

func (s *syncSwapState) computeStable(from, to token.Token, input *big.Int) *big.Int {
	reserve0, reserve1 := new(big.Int).Set(s.Reserve0), new(big.Int).Set(s.Reserve1)
	inReserve, outReserve := reserve0, reserve1
	fn := s.Fees[0]
	if from.SortsBefore(to) {
		reserve0 = reserve0.Mul(reserve0, constants.BigPows[18-from.Decimals()])
		reserve1 = reserve1.Mul(reserve1, constants.BigPows[18-to.Decimals()])
	} else {
		reserve0 = reserve0.Mul(reserve0, constants.BigPows[18-to.Decimals()])
		reserve1 = reserve1.Mul(reserve1, constants.BigPows[18-from.Decimals()])
		inReserve, outReserve = outReserve, inReserve
		fn = s.Fees[1]
	}
	fd := constants.BigPows[5]

	d := getD(s.Amp, reserve0, reserve1)
	fee := new(big.Int).Mul(input, fn)
	input = fee.Div(fee, fd).Sub(input, fee)
	x := input.Mul(input, constants.BigPows[18-from.Decimals()]).Add(inReserve, input)
	y := getY(s.Amp, x, d)
	output := new(big.Int).Sub(outReserve, y)
	return output.Sub(output, constants.BigOne).Div(output, constants.BigPows[18-to.Decimals()])
}

func getD(amp, xp0, xp1 *big.Int) *big.Int {
	s := new(big.Int).Add(xp0, xp1)
	if s.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	}
	if amp == nil {
		amp = big.NewInt(1000)
	}

	prevD := new(big.Int)
	d := new(big.Int).Set(s)
	four := big.NewInt(4)
	three := big.NewInt(3)
	a := new(big.Int).Mul(amp, constants.BigTwo)
	subA := new(big.Int).Sub(a, constants.BigOne)
	for i := 0; i < 256; i++ {
		// dP = (((d * d) / xp0) * d) / xp1 / 4
		dp := new(big.Int).Mul(d, d)
		dp = dp.Div(dp, xp0).Mul(dp, d).Div(dp, xp1).Div(dp, four)
		prevD.Set(d)
		// d = (((2000 * s) + 2 * dP) * d) / ((2000 - 1) * d + 3 * dP)
		t := new(big.Int).Mul(a, s)
		t = t.Add(t, new(big.Int).Mul(constants.BigTwo, dp)).Mul(t, d)
		d = t.Div(t, new(big.Int).Add(new(big.Int).Mul(subA, d), new(big.Int).Mul(three, dp)))

		if prevD.Abs(prevD.Sub(prevD, d)).Cmp(constants.BigOne) <= 0 {
			break
		}
	}
	return d
}

func getY(amp, x, d *big.Int) *big.Int {
	if amp == nil {
		amp = big.NewInt(1000)
	}

	// c = (d * d) / (x * 2)
	c := new(big.Int).Mul(d, d)
	c = c.Div(c, new(big.Int).Mul(x, constants.BigTwo))
	// c = (c * d) / 4000
	c = c.Mul(c, d).Div(c, new(big.Int).Mul(amp, big.NewInt(4)))
	// b = x + (d / 2000)
	b := new(big.Int).Div(d, new(big.Int).Mul(amp, constants.BigTwo))
	b = b.Add(x, b)

	prevY := new(big.Int)
	y := new(big.Int).Set(d)
	for i := 0; i < 256; i++ {
		prevY.Set(y)
		// y = (y * y + c) / (y * 2 + b - d)
		t := new(big.Int).Mul(y, y)
		t = t.Add(t, c)
		t1 := new(big.Int).Mul(y, constants.BigTwo)
		y = t.Div(t, t1.Add(t1, b).Sub(t1, d))

		if prevY.Abs(prevY.Sub(prevY, y)).Cmp(constants.BigOne) <= 0 {
			break
		}
	}
	return y
}
