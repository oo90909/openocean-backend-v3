package curve

import (
	"math/big"
	"time"

	"backend.v3/constants"
)

var (
	baseCacheExpires = big.NewInt(10 * 60) // 10 minutes
)

func (s *curveV1State) getDyUnderlying(base *curveV1State, i int, j int, dx *big.Int) *big.Int {
	return nil
}

func (s *curveV1State) baseVirtualPrice(base *curveV1State) *big.Int {
	ts := big.NewInt(time.Now().Unix()) // use local timestamp to simulate block.timstamp
	if s.BaseCacheUpdated != nil && ts.Sub(ts, s.BaseCacheUpdated).Cmp(baseCacheExpires) > 0 {
		return base.VirtualPrice // use precomputed virtual price
	}
	return s.BaseVirtualPrice
}

func (s *curveV1State) calcTokenAmount(amounts []*big.Int, deposit bool) *big.Int {
	amp := s.A
	rates := s.Constants.Rates
	d0 := s.getD(s.xp(s.Balances, rates), amp)
	balances := make([]*big.Int, len(amounts))
	for i, b := range amounts {
		if !deposit {
			b = b.Neg(b)
		}
		balances[i] = new(big.Int).Add(s.Balances[i], b)
	}
	d1 := s.getD(s.xp(balances, rates), amp)
	diff := d1.Sub(d1, d0)
	return diff.Abs(diff).Mul(diff, s.TotalSupply).Div(diff, d0)
}

func (s *curveV1State) calcWithdrawOneCoin(amount *big.Int, i int) (*big.Int, *big.Int) {
	nCoins := s.Constants.NCoins
	amp := s.A
	xp := s.xp(s.Balances, s.Constants.Rates)
	d0 := s.getD(xp, amp)

	// d0 - amount * d0 / totalSupply
	d1 := new(big.Int).Set(amount)
	d1 = d1.Mul(d1, d0).Div(d1, s.TotalSupply)
	d1 = d1.Sub(d0, d1)
	newY := s.getYD(amp, i, xp, d1)

	xpr := make([]*big.Int, len(xp))
	for j, x := range xp {
		xpr[j] = new(big.Int).Set(x)
	}
	// fee * nCoins / (4n * (nCoins - 1n))
	fee := new(big.Int).Sub(nCoins, constants.BigOne)
	fee = fee.Mul(big.NewInt(4), fee).Div(new(big.Int).Mul(s.Fee, nCoins), fee)

	// (d0 + d1) / (2n * nCoins)
	ys := new(big.Int).Mul(d0, d1)
	ys = ys.Div(ys, new(big.Int).Mul(big.NewInt(2), nCoins))

	for j, x := range xp {
		dx := new(big.Int).Set(x)
		xavg := new(big.Int).Set(x)
		if j == i {
			dx = dx.Mul(dx, d1).Div(dx, d0).Sub(dx, newY)
			xavg = xavg.Add(xavg, newY).Div(xavg, big.NewInt(2))
		} else {
			dx = dx.Sub(x, dx.Mul(dx, d1).Div(dx, d0))
		}
		if s.OffpegFeeMultiplier != nil {
			fee = s.dynamicFee(xavg, ys, fee, s.OffpegFeeMultiplier)
		}
		xpr[j] = xpr[j].Sub(xpr[j], dx.Mul(dx, fee).Div(dx, s.Constants.FeeDenominator))
	}
	dy := xpr[i].Sub(xpr[i], s.getYD(amp, i, xpr, d1))
	dy = dy.Sub(dy, constants.BigOne).Div(dy, s.Constants.PrecisionMul[i])

	return dy, fee.Sub(xp[i], newY).Div(fee, s.Constants.PrecisionMul[i]).Sub(fee, dy)
}

func (st *curveV1State) getYD(amp *big.Int, i int, xp []*big.Int, d *big.Int) *big.Int {
	nCoins := st.Constants.NCoins
	a := new(big.Int).Mul(amp, nCoins)
	c := new(big.Int).Set(d)
	s := new(big.Int)

	for j, x := range xp {
		if j != i {
			s = s.Add(s, x)
			c = c.Mul(c, d).Div(c, new(big.Int).Mul(x, nCoins))
		}
	}
	c = c.Mul(c, d).Div(c, new(big.Int).Mul(a, nCoins))
	b := new(big.Int).Set(s)
	b = b.Add(b, d).Div(b, a)

	prevY := new(big.Int)
	y := new(big.Int).Set(d)
	for j := 0; j < 255; j++ {
		prevY.Set(y)

		// y * 2 + b - d
		f := new(big.Int).Mul(y, constants.BigTwo)
		f = f.Add(f, b).Sub(f, d)
		// y * y + c
		y = y.Add(y.Mul(y, y), c).Div(y, f)

		if prevY.Sub(y, prevY).Abs(prevY).Cmp(constants.BigOne) <= 0 {
			break
		}
	}

	return y
}
