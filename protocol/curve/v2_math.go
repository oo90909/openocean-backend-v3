package curve

import (
	"math/big"
	"slices"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

func NewtonD(n, multiplier, a, gamma *big.Int, xp []*big.Int) *big.Int {
	d := new(big.Int).Mul(n, geometricMean(n, xp, false))
	s := new(big.Int)
	for _, v := range xp {
		s = s.Add(s, v)
	}

	dPrev, diff := new(big.Int), new(big.Int)
	pow := constants.BigPows[18]
	for i := 0; i < 255; i++ {
		dPrev.Set(d)
		k := new(big.Int).Set(pow)
		for _, v := range xp {
			k = k.Mul(k, v).Mul(k, n).Div(k, d)
		}

		gk := new(big.Int).Add(gamma, pow)
		gk = gk.Sub(gk, k).Abs(gk).Add(gk, constants.BigOne)

		// D / (A * N**N) * _g1k0**2 / gamma**2
		mul1 := new(big.Int).Mul(pow, d)
		mul1 = mul1.Div(mul1, gamma).Mul(mul1, gk).Div(mul1, gamma).Mul(mul1, gk).Mul(mul1, multiplier).Div(mul1, a)
		// 2*N*K0 / _g1k0
		mul2 := new(big.Int).Mul(big.NewInt(2), pow)
		mul2 = mul2.Mul(mul2, n).Mul(mul2, k).Div(mul2, gk)

		negFprime := new(big.Int).Mul(s, mul2)
		negFprime = negFprime.Div(negFprime, pow).Add(s, negFprime)
		negFprime = negFprime.Add(negFprime, new(big.Int).Div(new(big.Int).Mul(mul1, n), k))
		negFprime = negFprime.Sub(negFprime, mul2.Mul(mul2, d).Div(mul2, pow))

		dPlus := new(big.Int).Add(negFprime, s)
		dPlus = dPlus.Mul(d, dPlus).Div(dPlus, negFprime)
		dMinus := new(big.Int).Mul(d, d)
		dMinus = dMinus.Div(dMinus, negFprime)

		kpow := new(big.Int).Sub(k, pow)
		delta := new(big.Int).Div(mul1, negFprime)
		delta = delta.Mul(d, delta).Div(delta, pow).Mul(delta, kpow.Abs(kpow)).Div(delta, k)
		if k.Cmp(pow) < 0 {
			dMinus = dMinus.Add(dMinus, delta)
		} else {
			dMinus = dMinus.Sub(dMinus, delta)
		}

		if dPlus.Cmp(dMinus) > 0 {
			d = dPlus.Sub(dPlus, dMinus)
		} else {
			d = dMinus.Sub(dMinus, dPlus).Div(dMinus, big.NewInt(2))
		}
		diff = diff.Sub(d, dPrev).Abs(diff)
		if diff.Mul(diff, constants.BigPows[14]).Cmp(math.BigMax(constants.BigPows[16], d)) < 0 {
			for _, v := range xp {
				validateD(v, d)
			}
			return d
		}
	}
	panic("newtonD: did not converge")
}

func NewtonY(nCoins, multiplier, a, gamma *big.Int, xp []*big.Int, d *big.Int, i int) *big.Int {
	two := big.NewInt(2)
	y, ki, si := new(big.Int), new(big.Int), new(big.Int)
	pow := constants.BigPows[18]
	var cLimit *big.Int
	if nCoins.Cmp(two) > 0 {
		for k := 0; k < len(xp); k++ {
			if k != i {
				validateD(xp[k], d)
			}
		}
		y = y.Div(d, nCoins)
		ki.Set(pow)

		sorted := make([]*big.Int, len(xp))
		copy(sorted, xp)
		sorted[i] = constants.BigZero
		slices.SortStableFunc(sorted, func(a, b *big.Int) int { return b.Cmp(a) }) // big to small
		cLimit = math.BigMax(new(big.Int).Div(xp[0], constants.BigPows[14]), new(big.Int).Div(d, constants.BigPows[14]))
		cLimit = math.BigMax(cLimit, big.NewInt(100))

		for j := len(sorted) - 2; j >= 0; j-- { // small to big
			x := sorted[j]
			y = y.Mul(y, d).Div(y, new(big.Int).Mul(x, nCoins))
			si = si.Add(si, x)
		}

		for j := 0; j < len(sorted)-1; j++ { // big to small
			ki = ki.Mul(ki, sorted[j]).Mul(ki, nCoins).Div(ki, d)
		}
	} else {
		xj := xp[1-i]
		y = y.Exp(d, two, nil).Div(y, new(big.Int).Mul(xj, new(big.Int).Exp(nCoins, two, nil)))
		ki = ki.Mul(pow, nCoins).Mul(ki, xj).Div(ki, d)
		// if ki.Cmp(c.MinK0) < 0 || ki.Cmp(c.MaxK0) > 0 {
		// 	panic("newtonY: k0")
		// }
		minK0 := new(big.Int).Mul(constants.BigPows[16], nCoins)
		maxK0 := new(big.Int).Mul(constants.BigPows[20], nCoins)
		if ki.Cmp(minK0) < 0 || ki.Cmp(maxK0) > 0 {
			panic("newtonY: k0")
		}
		cLimit = math.BigMax(new(big.Int).Div(xj, constants.BigPows[14]), new(big.Int).Div(d, constants.BigPows[14]))
		cLimit = math.BigMax(cLimit, big.NewInt(100))
		si.Set(xj)
	}

	yPrev, k, s, diff := new(big.Int), new(big.Int), new(big.Int), new(big.Int)
	for j := 0; j < 255; j++ {
		yPrev.Set(y)
		k = k.Mul(ki, y).Mul(k, nCoins).Div(k, d)
		s = s.Add(si, y)

		gk := new(big.Int).Add(gamma, pow)
		gk = gk.Sub(gk, k).Abs(gk).Add(gk, constants.BigOne)

		// D / (A * N**N) * _g1k0**2 / gamma**2
		mul1 := new(big.Int).Mul(pow, d)
		mul1 = mul1.Div(mul1, gamma).Mul(mul1, gk).Div(mul1, gamma).Mul(mul1, gk).Mul(mul1, multiplier).Div(mul1, a)
		// 2*K0 / _g1k0
		mul2 := new(big.Int).Mul(two, pow)
		mul2 = mul2.Mul(mul2, k).Div(mul2, gk).Add(pow, mul2)

		yfprime := new(big.Int).Mul(pow, y)
		yfprime = yfprime.Add(yfprime, new(big.Int).Mul(s, mul2)).Add(yfprime, mul1)
		dyfprime := mul2.Mul(d, mul2)
		if yfprime.Cmp(dyfprime) < 0 {
			y = new(big.Int).Div(yPrev, two)
			continue
		} else {
			yfprime = yfprime.Sub(yfprime, dyfprime)
		}
		fprime := new(big.Int).Div(yfprime, y)

		// y -= f / f_prime;  y = (y * fprime - f) / fprime
		// y = (yfprime + 10**18 * D - 10**18 * S) // fprime + mul1 // fprime * (10**18 - K0) // K0
		yMinus := new(big.Int).Div(mul1, fprime)
		yPlus := new(big.Int).Mul(pow, d)
		yPlus = yPlus.Add(yPlus, yfprime).Div(yPlus, fprime).Add(yPlus, new(big.Int).Div(new(big.Int).Mul(yMinus, pow), k))
		yMinus = yMinus.Add(yMinus, new(big.Int).Div(new(big.Int).Mul(pow, s), fprime))
		if yPlus.Cmp(yMinus) < 0 {
			y = new(big.Int).Div(yPrev, two)
		} else {
			y = yPlus.Sub(yPlus, yMinus)
		}

		diff = diff.Sub(y, yPrev).Abs(diff)
		if diff.Cmp(math.BigMax(cLimit, new(big.Int).Div(y, constants.BigPows[14]))) < 0 {
			validateD(y, d)
			return y
		}
	}
	panic("newtonY: did not converge")
}

func geometricMean(n *big.Int, xp []*big.Int, sort bool) *big.Int {
	x := make([]*big.Int, len(xp))
	copy(x, xp)
	if sort {
		slices.SortStableFunc(x, func(a, b *big.Int) int { return b.Cmp(a) }) // big to small
	}
	d := new(big.Int).Set(x[0])
	diff, dPrev := new(big.Int), new(big.Int)
	pow := constants.BigPows[18]
	for i := 0; i < 255; i++ {
		dPrev.Set(d)
		t := new(big.Int).Set(pow)
		for _, v := range x {
			t = t.Mul(t, v).Div(t, d)
		}
		d = t.Add(new(big.Int).Mul(big.NewInt(n.Int64()-1), pow), t).Mul(d, t).Div(t, new(big.Int).Mul(n, pow))
		diff = diff.Sub(d, dPrev).Abs(diff)
		// fmt.Println(d, dPrev)
		if diff.Cmp(constants.BigOne) <= 0 || diff.Mul(diff, pow).Cmp(d) < 0 {
			return d
		}
	}
	panic("geometricMean: did not converge")
}

func validateD(v, d *big.Int) {
	frac := new(big.Int).Mul(v, constants.BigPows[18])
	frac = frac.Div(frac, d)
	if frac.Cmp(constants.BigPows[16]) < 0 || frac.Cmp(constants.BigPows[20]) > 0 {
		panic("invalid D")
	}
}
