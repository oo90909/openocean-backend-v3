package balancer

import (
	"math/big"

	"backend.v3/constants"
)

var (
	sqrtNeg1, _  = new(big.Int).SetString("316227766016837933", 0)
	sqrtNeg3, _  = new(big.Int).SetString("31622776601683793", 0)
	sqrtNeg5, _  = new(big.Int).SetString("3162277660168379", 0)
	sqrtNeg7, _  = new(big.Int).SetString("316227766016837", 0)
	sqrtNeg9, _  = new(big.Int).SetString("31622776601683", 0)
	sqrtNeg11, _ = new(big.Int).SetString("3162277660168", 0)
	sqrtNeg13, _ = new(big.Int).SetString("316227766016", 0)
	sqrtNeg15, _ = new(big.Int).SetString("31622776601", 0)
	sqrtNeg17, _ = new(big.Int).SetString("3162277660", 0)

	sqrtGuesses = []*big.Int{
		sqrtNeg17,
		constants.BigPows[10],
		sqrtNeg15,
		constants.BigPows[11],
		sqrtNeg13,
		constants.BigPows[12],
		sqrtNeg11,
		constants.BigPows[13],
		sqrtNeg9,
		constants.BigPows[14],
		sqrtNeg7,
		constants.BigPows[15],
		sqrtNeg5,
		constants.BigPows[16],
		sqrtNeg3,
		constants.BigPows[17],
		sqrtNeg1,
	}
)

func calculateInvariant(balances []*big.Int, sqrtAlpha, sqrtBeta *big.Int) *big.Int {
	return calculateQuadratic(calculateQuadraticTerms(balances, sqrtAlpha, sqrtBeta))
}

func calculateQuadraticTerms(balances []*big.Int, sqrtAlpha, sqrtBeta *big.Int) (a, mb, square, mc *big.Int) {
	one := constants.BigPows[18]
	two := new(big.Int).Mul(constants.BigTwo, one)
	a = new(big.Int).Sub(one, divDownFixed(sqrtAlpha, sqrtBeta))
	mb = new(big.Int).Add(divDownFixed(balances[1], sqrtBeta), mulDown(balances[0], sqrtAlpha))
	mc = mulDown(balances[0], balances[1])

	square = mulDown(mulDown(mulDown(balances[0], balances[0]), sqrtAlpha), sqrtAlpha)
	square = square.Add(
		square, divDownFixed(mulDown(mulDown(mulDown(balances[0], balances[1]), two), sqrtAlpha), sqrtBeta),
	).Add(
		square, divDownFixed(mulDown(balances[1], balances[1]), mulUp(sqrtBeta, sqrtBeta)),
	)
	return
}

func calculateQuadratic(a, mb, square, mc *big.Int) *big.Int {
	one := constants.BigPows[18]
	denominator := mulUp(a, new(big.Int).Mul(constants.BigTwo, one))
	radicand := new(big.Int).Add(square, mulDown(mulDown(mc, new(big.Int).Mul(big.NewInt(4), one)), a))
	r := sqrt(radicand, big.NewInt(5))
	numerator := r.Add(mb, r)
	return divDownFixed(numerator, denominator)
}

func sqrt(input, tolerance *big.Int) *big.Int {
	r := new(big.Int)
	if input.Cmp(constants.BigZero) == 0 {
		return r.Set(input)
	}

	guess := makeInitialGuess(input)
	for i := 0; i < 7; i++ {
		r = r.Mul(input, constants.BigPows[18]).Div(r, guess).Add(guess, r).Div(r, constants.BigTwo)
		guess.Set(r)
	}
	square := mulDown(guess, guess)
	if square.Sub(square, input).CmpAbs(mulUp(guess, tolerance)) > 0 {
		panic("sqrt failed")
	}
	return r
}

func makeInitialGuess(input *big.Int) *big.Int {
	r := new(big.Int)
	one := constants.BigPows[18]
	if input.Cmp(one) >= 0 {
		return r.Lsh(constants.BigOne, log2Halved(new(big.Int).Div(input, one))).Mul(r, one)
	}
	for i := 0; i < 17; i++ {
		if input.Cmp(constants.BigPows[uint8(i+1)]) <= 0 {
			return r.Set(sqrtGuesses[i])
		}
	}
	return r.Set(input)
}

func log2Halved(x *big.Int) uint {
	var r uint
	shift := new(big.Int)
	for _, pow := range []uint{128, 64, 32, 16, 8, 4, 2} {
		if x.Cmp(shift.Lsh(constants.BigOne, pow)) >= 0 {
			x = x.Rsh(x, pow)
			r += pow / 2
		}
	}
	return r
}
