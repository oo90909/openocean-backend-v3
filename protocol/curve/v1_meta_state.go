package curve

import (
	"math/big"
	"time"

	"backend.v3/abis/generated/curve"
	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/core/types"
)

var (
	baseCacheExpires = big.NewInt(10 * 60) // 10 minutes
)

func (s *curveV1State) getDyUnderlying(base *curveV1State, i int, j int, dx *big.Int, d *delta) (*big.Int, *big.Int) {
	maxCoins := int(s.Constants.NCoins.Uint64() - 1)
	rates := s.Constants.Rates[:]
	if len(s.Rates) == 0 {
		rates[maxCoins] = s.baseVirtualPrice(base)
	}
	xp := s.xp(s.Balances, rates)

	iBase, jBase, iMeta, jMeta := i-maxCoins, j-maxCoins, maxCoins, maxCoins
	if iBase < 0 {
		iMeta = i
	}
	if jBase < 0 {
		jMeta = j
	}
	if d != nil {
		d.i, d.j = iMeta, jMeta
	}

	x := new(big.Int)
	if iBase < 0 {
		x = x.Set(dx).Mul(x, rates[iMeta]).Div(x, s.Constants.Precision).Add(x, xp[iMeta])
	} else {
		if jBase < 0 {
			baseInputs := make([]*big.Int, len(base.Constants.Rates))
			baseInputs[iBase] = dx
			x.Set(base.calcTokenAmount(baseInputs, true))
			if s.Constants.Config.LegacyMetaPool && d != nil {
				// for new factory pools, the dx in the events are always represent the meta pool balances change
				d.dx = new(big.Int).Set(x)
			}
			x = x.Mul(x, rates[maxCoins]).Div(x, s.Constants.Precision)
			// approximation in get_dy_underlying, for testing purpose
			// fee := new(big.Int).Mul(x, base.Fee)
			// x = x.Sub(x, fee.Div(fee, new(big.Int).Mul(constants.BigTwo, s.Constants.FeeDenominator)))
			x = x.Add(x, xp[maxCoins])
		} else {
			return base.getDy(iBase, jBase, dx)
		}
	}

	if !s.Constants.Config.LegacyMetaPool && d != nil {
		x = x.Set(dx).Mul(x, s.Constants.Rates[d.i]).Div(x, s.Constants.Precision).Add(x, xp[d.i])
	}

	y := s.getY(iMeta, jMeta, xp, s.A, x)
	dy := new(big.Int).Set(xp[jMeta])
	dy = dy.Sub(dy, y).Sub(dy, constants.BigOne)

	fee := new(big.Int).Set(s.Fee)
	if s.OffpegFeeMultiplier != nil {
		xpi := xp[iMeta].Add(xp[iMeta], x).Div(xp[iMeta], constants.BigTwo)
		xpj := xp[jMeta].Add(xp[jMeta], y).Div(xp[jMeta], constants.BigTwo)
		fee = s.dynamicFee(xpi, xpj, fee, s.OffpegFeeMultiplier)
	}

	fee = fee.Mul(dy, fee).Div(fee, s.Constants.FeeDenominator)
	dy = dy.Sub(dy, fee).Mul(dy, s.Constants.Precision).Div(dy, rates[jMeta])
	if d != nil {
		d.dy = new(big.Int).Set(dy)
	}

	if jBase >= 0 {
		dy, _ = base.calcWithdrawOneCoin(base.Constants.Rates, dy, jBase)
	}

	return dy, fee.Mul(fee, s.AdminFee).Div(fee, s.Constants.FeeDenominator).Mul(fee, s.Constants.Precision).Div(fee, rates[jMeta])
}

func (s *curveV1State) baseVirtualPrice(base *curveV1State) *big.Int {
	ts := big.NewInt(time.Now().Unix()) // use local timestamp to simulate block.timstamp
	if s.BaseCacheUpdated == nil || ts.Sub(ts, s.BaseCacheUpdated).Cmp(baseCacheExpires) > 0 {
		return base.VirtualPrice // use precomputed virtual price
	}
	return s.BaseVirtualPrice
}

func (s *curveV1State) calcTokenAmount(amounts []*big.Int, deposit bool) *big.Int {
	amp := s.A
	rates := s.Constants.Rates
	supply := s.TotalSupply

	d0 := constants.BigZero
	if supply.Cmp(constants.BigZero) > 0 {
		d0 = s.getD(s.xp(s.Balances, rates), amp)
	}

	balances := make([]*big.Int, len(amounts))
	for i, b := range amounts {
		if b == nil {
			b = constants.BigZero
		}
		if !deposit {
			b = b.Neg(b) // safe because zero's negative is zero
		}
		balances[i] = new(big.Int).Add(s.Balances[i], b)
	}
	d1 := s.getD(s.xp(balances, rates), amp)

	d2 := new(big.Int).Set(d1)
	if supply.Cmp(constants.BigZero) > 0 {
		nCoins := s.Constants.NCoins
		// fee * nCoins / (4n * (nCoins - 1n))
		fee := new(big.Int).Sub(nCoins, constants.BigOne)
		fee = fee.Mul(big.NewInt(4), fee).Div(new(big.Int).Mul(s.Fee, nCoins), fee)

		for i, b := range balances {
			ideal := new(big.Int).Set(d1)
			ideal = ideal.Mul(ideal, s.Balances[i]).Div(ideal, d0)
			diff := ideal.Sub(ideal, b)
			diff = diff.Abs(diff)
			balances[i] = b.Sub(b, diff.Mul(fee, diff).Div(diff, s.Constants.FeeDenominator))
		}
		d2 = s.getD(s.xp(balances, rates), amp)
	}

	if supply.Cmp(constants.BigZero) == 0 {
		return d1
	} else {
		return d2.Sub(d2, d0).Mul(d2, supply).Div(d2, d0)
	}
}

func (s *curveV1State) calcWithdrawOneCoin(rates []*big.Int, amount *big.Int, i int) (*big.Int, *big.Int) {
	nCoins := s.Constants.NCoins
	amp := s.A
	xp := s.xp(s.Balances, rates)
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
	dy = dy.Sub(dy, constants.BigOne).Mul(dy, s.Constants.Precision).Div(dy, rates[i])

	return dy, fee.Sub(xp[i], newY).Mul(fee, s.Constants.Precision).Div(fee, rates[i]).Sub(fee, dy)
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

func (s *curveV1State) ensureBaseVirtualPrice(base *curveV1State, header *types.Header) *curveV1State {
	ts := new(big.Int).SetUint64(header.Time)
	if s.BaseCacheUpdated != nil && ts.Sub(ts, s.BaseCacheUpdated).Cmp(baseCacheExpires) > 0 {
		s.BaseVirtualPrice = base.VirtualPrice
		s.BaseCacheUpdated = new(big.Int).SetUint64(header.Time)
	}
	return s
}

// meta event handlers
func (s *curveV1State) onMetaNewFee(event *curve.CurveV1MetaPoolNewFee) (*curveV1State, error) {
	c := s.clone()
	c.Fee = event.Fee
	c.AdminFee = event.Fee
	return c, nil
}

func (s *curveV1State) onMetaAddLiquidity(event *curve.CurveV1MetaPoolAddLiquidity, base *curveV1State, header *types.Header) (*curveV1State, error) {
	c := s.clone()
	c.addLiquidity(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	return c.ensureBaseVirtualPrice(base, header), nil
}

func (s *curveV1State) onMetaRemoveLiquidity(event *curve.CurveV1MetaPoolRemoveLiquidity) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidity(event.TokenAmounts[:], event.TokenSupply)
	return c, nil
}

func (s *curveV1State) onMetaRemoveLiquidityImbalance(event *curve.CurveV1MetaPoolRemoveLiquidityImbalance, base *curveV1State, header *types.Header) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidityImbalance(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	return c.ensureBaseVirtualPrice(base, header), nil
}

func (s *curveV1State) onMetaRemoveLiquidityOne(event *curve.CurveV1MetaPoolRemoveLiquidityOne, i int, base *curveV1State, header *types.Header) (*curveV1State, error) {
	c := s.clone()

	rates := s.Constants.Rates[:]
	if len(s.Rates) == 0 {
		rates[len(rates)-1] = s.baseVirtualPrice(base)
	}

	dy, fee := c.calcWithdrawOneCoin(rates, event.TokenAmount, i)
	fee = fee.Mul(fee, c.AdminFee).Div(fee, c.Constants.FeeDenominator)
	c.Balances[i] = c.Balances[i].Sub(c.Balances[i], dy).Sub(c.Balances[i], fee)
	c.TotalSupply = event.TokenSupply
	return c.ensureBaseVirtualPrice(base, header), nil
}

func (s *curveV1State) onMetaTokenExchange(event *curve.CurveV1MetaPoolTokenExchange, base *curveV1State, header *types.Header) (*curveV1State, error) {
	c := s.clone()
	i := int(event.SoldId.Int64())
	j := int(event.BoughtId.Int64())
	dx := event.TokensSold

	rates := s.Constants.Rates[:]
	if len(s.Rates) == 0 {
		rates[len(rates)-1] = s.baseVirtualPrice(base)
	}

	dy := new(big.Int).Set(event.TokensBought)
	dy = dy.Mul(dy, rates[j]).Div(dy, s.Constants.Precision)
	dy = dy.Mul(dy, s.Constants.FeeDenominator).Div(dy, new(big.Int).Sub(s.Constants.FeeDenominator, s.Fee))
	fee := dy.Mul(dy, s.Fee).Div(dy, s.Constants.FeeDenominator)
	adminFee := fee.Mul(fee, s.AdminFee).Div(fee, s.Constants.FeeDenominator).Mul(fee, s.Constants.Precision).Div(fee, rates[j])

	c.Balances[i] = c.Balances[i].Add(c.Balances[i], dx)
	c.Balances[j] = c.Balances[j].Sub(c.Balances[j], event.TokensBought).Sub(c.Balances[j], adminFee)
	return c.ensureBaseVirtualPrice(base, header), nil
}

type delta struct {
	i  int
	j  int
	dx *big.Int
	dy *big.Int
}

func (s *curveV1State) onMetaTokenExchangeUnderlying(event *curve.CurveV1MetaPoolTokenExchangeUnderlying, base *curveV1State, header *types.Header) (*curveV1State, error) {
	i := int(event.SoldId.Int64())
	j := int(event.BoughtId.Int64())
	if i > 0 && j > 0 {
		// exchanged in base pool
		return nil, nil
	}

	c := s.clone()
	dx := event.TokensSold
	d := &delta{i: i, j: j, dx: dx, dy: event.TokensBought}
	_, adminFee := s.getDyUnderlying(base, i, j, dx, d)

	c.Balances[d.i] = c.Balances[d.i].Add(c.Balances[d.i], d.dx)
	c.Balances[d.j] = c.Balances[d.j].Sub(c.Balances[d.j], d.dy).Sub(c.Balances[d.j], adminFee)
	return c.ensureBaseVirtualPrice(base, header), nil
}
