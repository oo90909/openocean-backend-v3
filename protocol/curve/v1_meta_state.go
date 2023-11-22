package curve

import (
	"math/big"
	"time"

	"backend.v3/abis/generated/curve"
	"backend.v3/constants"
)

var (
	baseCacheExpires = big.NewInt(10 * 60) // 10 minutes
)

func (s *curveV1State) getDyUnderlying(base *curveV1State, i int, j int, dx *big.Int) (*big.Int, *big.Int) {
	maxCoins := int(s.Constants.NCoins.Uint64() - 1)
	vp := s.baseVirtualPrice(base)
	rates := s.Constants.Rates[:]
	rates[maxCoins] = vp
	xp := s.xp(s.Balances, rates)

	iBase, jBase, iMeta, jMeta := i-maxCoins, j-maxCoins, maxCoins, maxCoins
	if iBase < 0 {
		iMeta = i
	}
	if jBase < 0 {
		jMeta = j
	}

	x := new(big.Int)
	if iBase < 0 {
		x = x.Set(dx).Mul(x, s.Constants.PrecisionMul[i]).Add(x, xp[i])
	} else {
		if jBase < 0 {
			baseInputs := make([]*big.Int, len(base.Constants.Rates))
			baseInputs[iBase] = dx
			x = x.Set(base.calcTokenAmount(baseInputs, true)).Mul(x, vp).Div(x, s.Constants.Precision)
			sub := new(big.Int).Mul(x, base.Fee)
			sub = sub.Div(sub, new(big.Int).Mul(big.NewInt(2), s.Constants.FeeDenominator))
			x = x.Sub(x, sub).Add(x, xp[maxCoins])
		} else {
			return base.getDy(iBase, jBase, dx)
		}
	}

	y := s.getY(iMeta, jMeta, xp, s.A, x)
	dy := y.Sub(xp[jMeta], y).Sub(y, constants.BigOne)
	fee := new(big.Int).Set(s.Fee)
	fee = fee.Mul(dy, fee).Div(fee, s.Constants.FeeDenominator)
	dy = dy.Sub(dy, fee).Mul(dy, s.Constants.Precision).Div(dy, rates[jMeta])

	if jBase >= 0 {
		dy, _ = base.calcWithdrawOneCoin(dy, jBase)
	}

	return dy, fee.Mul(fee, s.AdminFee).Div(fee, s.Constants.FeeDenominator).Mul(fee, s.Constants.Precision).Div(fee, rates[jMeta])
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
		if b == nil {
			b = constants.BigZero
		}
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
	d1 = d1.Mul(d1, d0).Div(d1, s.TotalSupply).Sub(d0, d1)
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
	// b = s + d / a
	b := new(big.Int).Set(d)
	b = b.Div(b, a).Add(s, b)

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

// meta event handlers
func (s *curveV1State) onMetaNewFee(event *curve.CurveV1MetaPoolNewFee) (*curveV1State, error) {
	c := s.clone()
	c.Fee = event.Fee
	c.AdminFee = event.Fee
	return c, nil
}

func (s *curveV1State) onMetaAddLiquidity(event *curve.CurveV1MetaPoolAddLiquidity) (*curveV1State, error) {
	c := s.clone()
	c.addLiquidity(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	return c, nil
}

func (s *curveV1State) onMetaRemoveLiquidity(event *curve.CurveV1MetaPoolRemoveLiquidity) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidity(event.TokenAmounts[:], event.TokenSupply)
	return c, nil
}

func (s *curveV1State) onMetaRemoveLiquidityImbalance(event *curve.CurveV1MetaPoolRemoveLiquidityImbalance) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidityImbalance(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	return c, nil
}

func (s *curveV1State) onMetaTokenExchange(base *curveV1State, event *curve.CurveV1MetaPoolTokenExchange) (*curveV1State, error) {
	c := s.clone()
	i := int(event.SoldId.Int64())
	j := int(event.BoughtId.Int64())
	dx := event.TokensSold

	maxCoins := int(s.Constants.NCoins.Uint64() - 1)
	vp := s.baseVirtualPrice(base)
	rates := s.Constants.Rates[:]
	rates[maxCoins] = vp
	dy := new(big.Int).Set(event.TokensBought)
	dy = dy.Mul(dy, rates[j]).Div(dy, s.Constants.Precision)
	dy = dy.Mul(dy, s.Constants.FeeDenominator).Div(dy, new(big.Int).Sub(s.Constants.FeeDenominator, s.Fee))
	fee := dy.Mul(dy, s.Fee).Div(dy, s.Constants.FeeDenominator)
	adminFee := fee.Mul(fee, s.AdminFee).Div(fee, s.Constants.FeeDenominator).Mul(fee, s.Constants.Precision).Div(fee, rates[j])

	c.Balances[i] = c.Balances[i].Add(c.Balances[i], dx)
	c.Balances[j] = c.Balances[j].Sub(c.Balances[j], event.TokensBought).Sub(c.Balances[j], adminFee)
	return c, nil
}

func (s *curveV1State) onMetaTokenExchangeUnderlying(base *curveV1State, event *curve.CurveV1MetaPoolTokenExchangeUnderlying) (*curveV1State, error) {
	c := s.clone()
	i := int(event.SoldId.Int64())
	j := int(event.BoughtId.Int64())
	dx := event.TokensSold
	dy, fee := c.getDyUnderlying(base, i, j, dx)

	// TODO calculate the admin fee
	c.Balances[i] = c.Balances[i].Add(c.Balances[i], dx)
	c.Balances[j] = c.Balances[j].Sub(c.Balances[j], dy).Sub(c.Balances[j], fee)
	return c, nil
}
