package balancer

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/KyberNetwork/int256"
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

	oneXp        = new(big.Int).Mul(constants.BigPows[36], big.NewInt(100)) // 1e38
	maxBalance   = constants.BigPows[34]                                    // 1e34
	maxInvariant = new(big.Int).Mul(constants.BigPows[36], big.NewInt(30))  // 3e37
)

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
	if input.Sign() == 0 {
		return r.Set(input)
	}

	guess := makeInitialGuess(input)
	for range 7 {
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
	for i := range 17 {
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

func calculateCubicTerms(balances []*big.Int, alpha *big.Int) (a, mb, mc, md *big.Int) {
	one := constants.BigPows[18]
	a = new(big.Int).Sub(one, mulDown(mulDown(alpha, alpha), alpha))
	b := new(big.Int).Add(balances[0], balances[1])
	mb = mulDown(mulDown(b.Add(b, balances[2]), alpha), alpha)
	c := new(big.Int).Add(mulDown(balances[0], balances[1]), mulDown(balances[1], balances[2]))
	mc = mulDown(c.Add(c, mulDown(balances[2], balances[0])), alpha)
	md = mulDown(mulDown(balances[0], balances[1]), balances[2])
	return
}

func calculateCubic(a, mb, mc, md, alpha *big.Int) *big.Int {
	lower, root := calculateCubicStartingPoint(a, mb, mc, md)
	root = runNewtonIteration(mb, mc, md, alpha, lower, root)
	if root.Cmp(constants.BigPows[34]) > 0 {
		panic("calculateCubic: root too large")
	}
	return root
}

func calculateCubicStartingPoint(a, mb, mc, _ *big.Int) (lower, root *big.Int) {
	three := big.NewInt(3)
	radic := new(big.Int).Add(mulUp(mb, mb), mulUp(a, new(big.Int).Mul(mc, three)))
	lplus := divUpFixed(new(big.Int).Add(mb, sqrt(radic, big.NewInt(5))), new(big.Int).Mul(a, three))
	alpha := new(big.Int).Sub(constants.BigPows[18], a)
	if alpha.Cmp(new(big.Int).Mul(big.NewInt(5), constants.BigPows[17])) >= 0 { // 0.5e18
		root = mulUp(lplus, new(big.Int).Mul(big.NewInt(15), constants.BigPows[17])) // 1.5e18
	} else {
		root = mulUp(lplus, new(big.Int).Mul(constants.BigTwo, constants.BigPows[18])) // 2e18
	}
	lower = mulUp(lplus, new(big.Int).Mul(big.NewInt(13), constants.BigPows[17])) // 1.3e18
	return
}

func runNewtonIteration(mb, mc, md, alpha, lower, root *big.Int) *big.Int {
	prevDelta := new(big.Int)
	root = new(big.Int).Set(root)
	for i := range 255 {
		delta, positive := calcNewtonDelta(mb, mc, md, alpha, lower, root)

		if delta.Cmp(constants.BigOne) <= 0 {
			return root
		}
		if i >= 5 && positive {
			return root
		}
		if i >= 5 && delta.Cmp(prevDelta.Quo(prevDelta, big.NewInt(8))) >= 0 {
			return root
		}
		prevDelta.Set(delta)
		if positive {
			root = root.Add(root, delta)
		} else {
			root = root.Sub(root, delta)
		}
	}
	panic("runNewtonIteration: not converge")
}

func calcNewtonDelta(mb, mc, md, alpha, lower, root *big.Int) (delta *big.Int, positive bool) {
	if root.Cmp(constants.BigPows[34]) > 0 || root.Cmp(lower) < 0 {
		panic("calcNewtonDelta: invariant out of range")
	}
	df := mulDown(new(big.Int).Mul(root, big.NewInt(3)), root)
	df = df.Sub(df, mulDown(mulDown(mulDown(df, alpha), alpha), alpha))
	df = df.Sub(df, new(big.Int).Mul(constants.BigTwo, mulDown(root, mb))).Sub(df, mc)

	root2 := mulDown(root, root)
	deltaMinus := new(big.Int)
	deltaPlus := new(big.Int)
	if root.Cmp(new(big.Int).Mul(constants.BigTwo, constants.BigPows[31])) <= 0 { // 2e31
		deltaMinus.Set(mulDown(root2, root))
		deltaMinus = deltaMinus.Sub(deltaMinus, mulDown(mulDown(mulDown(deltaMinus, alpha), alpha), alpha))
		deltaMinus = divDownFixed(deltaMinus, df)

		deltaPlus.Set(mulDown(root2, mb))
		deltaPlus = divDownFixed(deltaPlus.Add(deltaPlus, mulDown(root, mc)), df)
		deltaPlus = deltaPlus.Add(deltaPlus, divDownFixed(md, df))
	} else {
		deltaMinus.Set(mulDownLargeSmall(root2, root))
		deltaMinus = deltaMinus.Sub(deltaMinus, mulDownLargeSmall(mulDownLargeSmall(mulDownLargeSmall(deltaMinus, alpha), alpha), alpha))
		deltaMinus = divDownLarge(deltaMinus, df, constants.BigPows[9], constants.BigPows[9])

		deltaPlus.Set(mulDownLargeSmall(root2, mb))
		deltaPlus = deltaPlus.Add(deltaPlus, mulDown(mc, root))
		deltaPlus.Set(divDownLarge(deltaPlus, df, constants.BigPows[12], constants.BigPows[6]))
		deltaPlus = deltaPlus.Add(deltaPlus, divDownFixed(md, df))
	}

	positive = deltaPlus.Cmp(deltaMinus) >= 0
	delta = deltaPlus.Sub(deltaPlus, deltaMinus).Abs(deltaPlus)
	return
}

func mulDownLargeSmall(a, b *big.Int) *big.Int {
	r, rem := new(big.Int).QuoRem(a, constants.BigPows[18], new(big.Int))
	return r.Mul(r, b).Add(r, mulDown(rem, b))
}

func divDownLarge(a, b, d, e *big.Int) *big.Int {
	r := new(big.Int).Sub(b, constants.BigOne)
	r = r.Quo(r, e).Add(constants.BigOne, r)
	return r.Quo(new(big.Int).Mul(a, d), r)
}

func mulXp(a, b *big.Int) *big.Int {
	r := new(big.Int).Mul(a, b)
	return r.Quo(r, oneXp)
}

func divXp(a, b *big.Int) *big.Int {
	r := new(big.Int).Mul(a, oneXp)
	return r.Quo(r, b)
}

func mulUpXpToNp(a, b *big.Int) *big.Int {
	base := constants.BigPows[19]
	b1, b2 := new(big.Int).QuoRem(b, base, new(big.Int))
	prod1 := new(big.Int).Mul(a, b1)
	prod2 := new(big.Int).Mul(a, b2)
	if prod1.Sign() <= 0 && prod2.Sign() <= 0 {
		return prod2.Quo(prod2, base).Add(prod1, prod2).Quo(prod2, base)
	}
	return prod2.Quo(prod2, base).Add(prod1, prod2).Sub(prod2, constants.BigOne).Quo(prod2, base).Add(prod2, constants.BigOne)
}

func mulDownXpToNp(a, b *big.Int) *big.Int {
	base := constants.BigPows[19]
	b1, b2 := new(big.Int).QuoRem(b, base, new(big.Int))
	prod1 := new(big.Int).Mul(a, b1)
	prod2 := new(big.Int).Mul(a, b2)
	if prod1.Sign() >= 0 && prod2.Sign() >= 0 {
		return prod2.Quo(prod2, base).Add(prod1, prod2).Quo(prod2, base)
	}
	return prod2.Quo(prod2, base).Add(prod1, prod2).Add(prod2, constants.BigOne).Quo(prod2, base).Sub(prod2, constants.BigOne)
}

func divUpMag(a, b *big.Int) *big.Int {
	r := new(big.Int)
	if a.Sign() == 0 {
		return r
	}
	if b.Sign() < 0 {
		b = new(big.Int).Neg(b)
		a = new(big.Int).Neg(a)
	}
	one := constants.BigPows[18]
	if a.Sign() > 0 {
		return r.Mul(a, one).Sub(r, constants.BigOne).Quo(r, b).Add(r, constants.BigOne)
	}
	return r.Mul(a, one).Add(r, constants.BigOne).Quo(r, b).Sub(r, constants.BigOne)
}

func mulUpMag(x, y *big.Int) *big.Int {
	return mulUpMagI256(int256.MustFromBig(x), int256.MustFromBig(y)).ToBig()
}

func mulUpMagI256(x, y *abis.Int256) *abis.Int256 {
	r, overflow := new(abis.Int256).MulOverflow(x, y)
	if r.Sign() == 0 {
		return r
	} else if overflow {
		panic("mulUpMag: overflow")
	}
	if r.Sign() > 0 {
		return r.Sub(r, constants.I256Counts[1]).Quo(r, constants.I256Pows[18]).Add(r, constants.I256Counts[1])
	}
	return r.Add(r, constants.I256Counts[1]).Quo(r, constants.I256Pows[18]).Sub(r, constants.I256Counts[1])
}

func mulDownMag(x, y *big.Int) *big.Int {
	return mulDownMagI256(int256.MustFromBig(x), int256.MustFromBig(y)).ToBig()
}

func mulDownMagI256(x, y *abis.Int256) *abis.Int256 {
	r, overflow := new(abis.Int256).MulOverflow(x, y)
	if overflow {
		panic("mulUp: overflow")
	}
	return r.Quo(r, constants.I256Pows[18])
}

func divDownMag(x, y *big.Int) *big.Int {
	return divDownMagI256(int256.MustFromBig(x), int256.MustFromBig(y)).ToBig()
}

func divDownMagI256(x, y *abis.Int256) *abis.Int256 {
	r, overflow := new(abis.Int256).MulOverflow(x, constants.I256Pows[18])
	if overflow {
		panic("divDown: overflow")
	}
	return r.Quo(r, y)
}
