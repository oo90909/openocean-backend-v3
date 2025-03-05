package curve

import (
	"math/big"

	"backend.v3/abis/generated/curve"
	"backend.v3/constants"
	"backend.v3/token"
)

type curveV1Constants struct {
	NCoins           *big.Int
	FeeDenominator   *big.Int
	Precision        *big.Int
	PrecisionMul     []*big.Int
	UseLending       []bool
	LendingPrecision *big.Int
	APrecision       *big.Int
	Rates            []*big.Int
	Config           V1Config
}

func newV1Constants(tokens []token.Token, config V1Config) *curveV1Constants {
	c := new(curveV1Constants)
	c.NCoins = big.NewInt(int64(len(tokens)))
	c.FeeDenominator = constants.BigPows[10]
	c.Precision = constants.BigPows[18]
	c.PrecisionMul = make([]*big.Int, len(tokens))
	for i, t := range tokens {
		c.PrecisionMul[i] = constants.BigPows[18-t.Decimals()]
	}
	c.UseLending = make([]bool, len(tokens))
	c.LendingPrecision = constants.BigPows[18]
	c.APrecision = big.NewInt(100)
	c.Rates = make([]*big.Int, len(tokens))
	for i := range tokens {
		c.Rates[i] = new(big.Int).Mul(c.PrecisionMul[i], c.LendingPrecision)
	}
	c.Config = config
	return c
}

type curveV1State struct {
	A                   *big.Int   `json:"amp"`
	Fee                 *big.Int   `json:"fee"`
	AdminFee            *big.Int   `json:"adminFee"`
	TotalSupply         *big.Int   `json:"supply"`
	Balances            []*big.Int `json:"balances"`
	OffpegFeeMultiplier *big.Int   `json:"feeMul,omitempty"`
	Rates               []*big.Int `json:"rt,omitempty"`

	Constants *curveV1Constants `json:"-"`

	// for meta pools
	VirtualPrice     *big.Int `json:"vp,omitempty"`
	BaseVirtualPrice *big.Int `json:"bvp,omitempty"`
	BaseCacheUpdated *big.Int `json:"bcu,omitempty"`
}

func (s *curveV1State) clone() *curveV1State {
	c := new(curveV1State)
	c.A = s.A
	c.Fee = s.Fee
	c.AdminFee = s.AdminFee
	if s.TotalSupply != nil {
		c.TotalSupply = new(big.Int).Set(s.TotalSupply)
	}
	c.Balances = make([]*big.Int, len(s.Balances))
	for i, b := range s.Balances {
		c.Balances[i] = new(big.Int).Set(b)
	}
	c.OffpegFeeMultiplier = s.OffpegFeeMultiplier

	c.Constants = s.Constants

	// for meta pools
	c.VirtualPrice = s.VirtualPrice
	c.BaseVirtualPrice = s.BaseVirtualPrice
	c.BaseCacheUpdated = s.BaseCacheUpdated
	return c
}

func (s *curveV1State) getDy(i int, j int, dx *big.Int) (*big.Int, *big.Int) {
	rates := s.Constants.Rates
	xp := s.xp(s.Balances, rates)

	x := new(big.Int).Set(dx)
	x = x.Mul(x, rates[i]).Div(x, s.Constants.Precision).Add(xp[i], x)

	y := s.getY(i, j, xp, s.A, x)
	dy := new(big.Int).Set(xp[j])
	// xp[j] - y - 1
	// some legacy pools have (xp[j] - y) here
	dy = dy.Sub(dy, y).Sub(dy, constants.BigOne)

	fee := new(big.Int).Set(s.Fee)
	if s.OffpegFeeMultiplier != nil {
		xpi := xp[i].Add(xp[i], x).Div(xp[i], constants.BigTwo)
		xpj := xp[j].Add(xp[j], y).Div(xp[j], constants.BigTwo)
		fee = s.dynamicFee(xpi, xpj, fee, s.OffpegFeeMultiplier)
	}

	dy = dy.Mul(dy, s.Constants.Precision).Div(dy, rates[j])
	fee = fee.Mul(fee, dy).Div(fee, s.Constants.FeeDenominator)
	dy = dy.Sub(dy, fee)
	return dy, fee.Mul(fee, s.AdminFee).Div(fee, s.Constants.FeeDenominator).Mul(fee, s.Constants.Precision).Div(fee, rates[j])
}

func (s *curveV1State) virtualPrice() *big.Int {
	if s.TotalSupply == nil {
		return nil
	}
	xp := s.xp(s.Balances, s.Constants.Rates)
	amp := s.A
	d := s.getD(xp, amp)
	return d.Mul(d, s.Constants.Precision).Div(d, s.TotalSupply)
}

func (s *curveV1State) dynamicFee(xpi *big.Int, xpj *big.Int, fee *big.Int, feeMul *big.Int) *big.Int {
	d := new(big.Int).Set(s.Constants.FeeDenominator)
	if feeMul.Cmp(d) <= 0 {
		return fee
	}
	xps := new(big.Int).Add(xpi, xpj)
	xps = xps.Mul(xps, xps)
	d = d.Sub(feeMul, d).Mul(d, big.NewInt(4)).Mul(d, xpi).Mul(d, xpj).Div(d, xps).Add(d, s.Constants.FeeDenominator)
	return xps.Mul(fee, feeMul).Div(xps, d)
}

func (s *curveV1State) xp(balances []*big.Int, rates []*big.Int) []*big.Int {
	xp := make([]*big.Int, len(rates))
	for i := range rates {
		v := new(big.Int).Mul(rates[i], balances[i])
		v = v.Div(v, s.Constants.LendingPrecision)
		xp[i] = v
	}
	return xp
}

func (st *curveV1State) getD(xp []*big.Int, amp *big.Int) *big.Int {
	nCoins := st.Constants.NCoins
	s := new(big.Int)
	for _, x := range xp {
		if x.Cmp(constants.BigZero) == 0 {
			break
		}
		s = s.Add(s, x)
	}
	if s.Cmp(constants.BigZero) == 0 {
		return s
	}

	prevD := new(big.Int)
	d := new(big.Int).Set(s)
	a := new(big.Int).Mul(amp, nCoins)

	// constants to reduce caculation in loops
	as := new(big.Int).Mul(a, s)
	nextA := new(big.Int).Sub(a, constants.BigOne)
	nextN := new(big.Int).Add(nCoins, constants.BigOne)
	for i := 0; i < 255; i++ {
		dp := new(big.Int).Set(d)
		for _, x := range xp {
			if x.Cmp(constants.BigZero) == 0 {
				break
			}
			dp = dp.Mul(dp, d).Div(dp, new(big.Int).Mul(x, nCoins))
		}
		prevD.Set(d)

		f := new(big.Int).Mul(new(big.Int).Add(as, new(big.Int).Mul(dp, nCoins)), d)
		d = f.Div(f, new(big.Int).Add(new(big.Int).Mul(nextA, d), new(big.Int).Mul(dp, nextN)))

		if d.Cmp(prevD) > 0 {
			if new(big.Int).Sub(d, prevD).Cmp(constants.BigOne) <= 0 {
				break
			}
		} else if new(big.Int).Sub(prevD, d).Cmp(constants.BigOne) <= 0 {
			break
		}
	}

	return d
}

func (st *curveV1State) getY(i int, j int, xp []*big.Int, amp *big.Int, x *big.Int) *big.Int {
	d := st.getD(xp, amp)
	nCoins := st.Constants.NCoins
	a := new(big.Int).Mul(amp, nCoins)

	s := new(big.Int)
	c := new(big.Int).Set(d)
	for k := 0; k < int(nCoins.Int64()); k++ {
		v := new(big.Int)
		if k == i {
			v.Set(x)
		} else if k != j {
			v.Set(xp[k])
		} else {
			continue
		}

		s = s.Add(s, v)
		// c * d / (v * nCoins)
		c = c.Mul(c, d).Div(c, v.Mul(v, nCoins))
	}
	c = c.Mul(c, d).Div(c, new(big.Int).Mul(a, nCoins))

	b := new(big.Int).Add(s, new(big.Int).Div(d, a))
	prevY := new(big.Int)
	y := new(big.Int).Set(d)
	for k := 0; k < 255; k++ {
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

// event handlers
func (s *curveV1State) onNewParameters(event *curve.CurveV1PoolNewParameters) (*curveV1State, error) {
	c := s.clone()
	c.A = event.A
	c.Fee = event.Fee
	c.AdminFee = event.Fee
	return c, nil
}

func (s *curveV1State) onNewFee(event *curve.CurveV1PoolNewFee) (*curveV1State, error) {
	c := s.clone()
	c.Fee = event.Fee
	c.AdminFee = event.Fee
	return c, nil
}

func (s *curveV1State) onNewFee0(event *curve.CurveV1PoolNewFee0) (*curveV1State, error) {
	c := s.clone()
	c.Fee = event.Fee
	c.AdminFee = event.AdminFee
	c.OffpegFeeMultiplier = event.OffpegFeeMultiplier
	return c, nil
}

func (s *curveV1State) onAddLiquidity(event *curve.CurveV1PoolAddLiquidity) (*curveV1State, error) {
	c := s.clone()
	c.addLiquidity(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onAddLiquidity0(event *curve.CurveV1PoolAddLiquidity0) (*curveV1State, error) {
	c := s.clone()
	c.addLiquidity(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onAddLiquidity1(event *curve.CurveV1PoolAddLiquidity1) (*curveV1State, error) {
	c := s.clone()
	c.addLiquidity(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onAddLiquidity2(event *curve.CurveV1PoolAddLiquidity2) (*curveV1State, error) {
	c := s.clone()
	c.addLiquidity(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (c *curveV1State) addLiquidity(amounts []*big.Int, fees []*big.Int, totalSupply *big.Int) {
	balances := make([]*big.Int, len(amounts))
	for i, b := range amounts {
		balances[i] = new(big.Int).Add(c.Balances[i], b)
	}

	if c.TotalSupply == nil || c.TotalSupply.Cmp(constants.BigZero) > 0 {
		adminFee := c.AdminFee
		d := c.Constants.FeeDenominator
		for i, b := range balances {
			fee := new(big.Int).Set(fees[i])
			c.Balances[i] = b.Sub(b, fee.Mul(fee, adminFee).Div(fee, d))
		}
	} else {
		c.Balances = balances
	}

	c.TotalSupply = totalSupply
}

func (s *curveV1State) onRemoveLiquidity(event *curve.CurveV1PoolRemoveLiquidity) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidity(event.TokenAmounts[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onRemoveLiquidity0(event *curve.CurveV1PoolRemoveLiquidity0) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidity(event.TokenAmounts[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onRemoveLiquidity1(event *curve.CurveV1PoolRemoveLiquidity1) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidity(event.TokenAmounts[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onRemoveLiquidity2(event *curve.CurveV1PoolRemoveLiquidity2) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidity(event.TokenAmounts[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (c *curveV1State) removeLiquidity(amounts []*big.Int, totalSupply *big.Int) {
	for i, b := range amounts {
		c.Balances[i] = c.Balances[i].Sub(c.Balances[i], b)
	}
	c.TotalSupply = totalSupply
}

func (s *curveV1State) onRemoveLiquidityImbalance(event *curve.CurveV1PoolRemoveLiquidityImbalance) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidityImbalance(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onRemoveLiquidityImbalance0(event *curve.CurveV1PoolRemoveLiquidityImbalance0) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidityImbalance(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onRemoveLiquidityImbalance1(event *curve.CurveV1PoolRemoveLiquidityImbalance1) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidityImbalance(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onRemoveLiquidityImbalance2(event *curve.CurveV1PoolRemoveLiquidityImbalance2) (*curveV1State, error) {
	c := s.clone()
	c.removeLiquidityImbalance(event.TokenAmounts[:], event.Fees[:], event.TokenSupply)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (c *curveV1State) removeLiquidityImbalance(amounts []*big.Int, fees []*big.Int, totalSupply *big.Int) {
	balances := make([]*big.Int, len(amounts))
	for i, b := range amounts {
		balances[i] = new(big.Int).Sub(c.Balances[i], b)
	}

	if c.TotalSupply == nil || c.TotalSupply.Cmp(constants.BigZero) > 0 {
		adminFee := c.AdminFee
		d := c.Constants.FeeDenominator
		for i, b := range balances {
			fee := new(big.Int).Set(fees[i])
			c.Balances[i] = b.Sub(b, fee.Mul(fee, adminFee).Div(fee, d))
		}
	} else {
		c.Balances = balances
	}

	c.TotalSupply = totalSupply
}

func (s *curveV1State) onRemoveLiquidityOne(event *curve.CurveV1PoolRemoveLiquidityOne, i int) (*curveV1State, error) {
	c := s.clone()
	dy, fee := c.calcWithdrawOneCoin(s.Constants.Rates, event.TokenAmount, i)
	fee = fee.Mul(fee, c.AdminFee).Div(fee, c.Constants.FeeDenominator)
	c.Balances[i] = c.Balances[i].Sub(c.Balances[i], dy).Sub(c.Balances[i], fee)
	c.TotalSupply = c.TotalSupply.Sub(c.TotalSupply, event.TokenAmount)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onRemoveLiquidityOne0(event *curve.CurveV1PoolRemoveLiquidityOne0, i int) (*curveV1State, error) {
	c := s.clone()
	dy, fee := c.calcWithdrawOneCoin(s.Constants.Rates, event.TokenAmount, i)
	fee = fee.Mul(fee, c.AdminFee).Div(fee, c.Constants.FeeDenominator)
	c.Balances[i] = c.Balances[i].Sub(c.Balances[i], dy).Sub(c.Balances[i], fee)
	c.TotalSupply = event.TokenSupply
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onRemoveLiquidityOne1(event *curve.CurveV1PoolRemoveLiquidityOne1) (*curveV1State, error) {
	i := int(event.Index.Int64())
	c := s.clone()
	dy, fee := c.calcWithdrawOneCoin(s.Constants.Rates, event.TokenAmount, i)
	fee = fee.Mul(fee, c.AdminFee).Div(fee, c.Constants.FeeDenominator)
	c.Balances[i] = c.Balances[i].Sub(c.Balances[i], dy).Sub(c.Balances[i], fee)
	c.TotalSupply = c.TotalSupply.Sub(c.TotalSupply, event.TokenAmount)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onTokenExchange(event *curve.CurveV1PoolTokenExchange) (*curveV1State, error) {
	c := s.clone()
	c.exchange(int(event.SoldId.Int64()), int(event.BoughtId.Int64()), event.TokensSold, event.TokensBought)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onTokenExchange0(event *curve.CurveV1PoolTokenExchange0) (*curveV1State, error) {
	c := s.clone()
	c.exchange(int(event.SoldId.Int64()), int(event.BoughtId.Int64()), event.TokensSold, event.TokensBought)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (s *curveV1State) onTokenExchangeUnderlying(event *curve.CurveV1PoolTokenExchangeUnderlying) (*curveV1State, error) {
	c := s.clone()
	c.exchange(int(event.SoldId.Int64()), int(event.BoughtId.Int64()), event.TokensSold, event.TokensBought)
	c.VirtualPrice = c.virtualPrice() // cache the new virtual price
	return c, nil
}

func (c *curveV1State) exchange(i, j int, sold, bought *big.Int) {
	var adminFee *big.Int
	if c.OffpegFeeMultiplier == nil {
		rates := c.Constants.Rates
		dy := new(big.Int).Set(bought)
		dy = dy.Mul(dy, rates[j]).Div(dy, c.Constants.Precision)
		dy = dy.Mul(dy, c.Constants.FeeDenominator).Div(dy, new(big.Int).Sub(c.Constants.FeeDenominator, c.Fee))
		fee := dy.Mul(dy, c.Fee).Div(dy, c.Constants.FeeDenominator)
		adminFee = fee.Mul(fee, c.AdminFee).Div(fee, c.Constants.FeeDenominator).Mul(fee, c.Constants.Precision).Div(fee, rates[j])
	} else {
		_, adminFee = c.getDy(i, j, sold)
	}
	c.Balances[i] = c.Balances[i].Add(c.Balances[i], sold)
	c.Balances[j] = c.Balances[j].Sub(c.Balances[j], bought).Sub(c.Balances[j], adminFee)
}
