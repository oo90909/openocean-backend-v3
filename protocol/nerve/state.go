package nerve

import (
	"math/big"
	"time"

	"backend.v3/constants"
	"backend.v3/token"
)

type nerveConstants struct {
	NCoins         *big.Int
	FeeDenominator *big.Int
	PrecisionMul   []*big.Int
	APrecision     *big.Int
}

func newConstants(tokens []token.Token) *nerveConstants {
	c := new(nerveConstants)
	c.NCoins = big.NewInt(int64(len(tokens)))
	c.FeeDenominator = constants.BigPows[10]
	c.PrecisionMul = make([]*big.Int, len(tokens))
	for i, t := range tokens {
		c.PrecisionMul[i] = constants.BigPows[18-t.Decimals()]
	}
	c.APrecision = big.NewInt(100)
	return c
}

type nerveState struct {
	Paused       bool       `json:"ps"`
	InitialA     *big.Int   `json:"iA"`
	FutureA      *big.Int   `json:"fA"`
	InitialATime *big.Int   `json:"iATime"`
	FutureATime  *big.Int   `json:"fATime"`
	AdminFee     *big.Int   `json:"adFee"`
	SwapFee      *big.Int   `json:"fee"`
	TotalSupply  *big.Int   `json:"supply"`
	Balances     []*big.Int `json:"balances"`

	Constants *nerveConstants `json:"-"`
}

func (s *nerveState) clone() *nerveState {
	c := &nerveState{}
	c.Paused = s.Paused
	c.InitialA = s.InitialA
	c.FutureA = s.FutureA
	c.InitialATime = s.InitialATime
	c.FutureATime = s.FutureATime
	c.SwapFee = s.SwapFee
	c.AdminFee = s.AdminFee
	c.TotalSupply = s.TotalSupply
	c.Balances = make([]*big.Int, len(s.Balances))
	for i, b := range s.Balances {
		c.Balances[i] = new(big.Int).Set(b)
	}
	c.Constants = s.Constants
	return c
}

func (s *nerveState) calculateSwap(fromIndex int, toIndex int, dx *big.Int) (dy *big.Int) {
	// defer func() {
	// 	if r := recover(); r != nil {
	// 		dy = constants.BigZero
	// 	}
	// }()

	xp := s.xp(s.Balances)
	x := new(big.Int).Set(dx)
	x = x.Mul(x, s.Constants.PrecisionMul[fromIndex]).Add(x, xp[fromIndex])
	y := s.getY(fromIndex, toIndex, x, xp)
	dy = new(big.Int).Set(xp[toIndex])
	dy = dy.Sub(dy, y).Sub(dy, constants.BigOne)
	fee := new(big.Int).Div(new(big.Int).Mul(dy, s.SwapFee), constants.BigPows[10])
	dy = dy.Sub(dy, fee).Div(dy, s.Constants.PrecisionMul[toIndex])
	return
}

func (s *nerveState) xp(balances []*big.Int) []*big.Int {
	xp := make([]*big.Int, len(balances))
	for i, b := range balances {
		xp[i] = new(big.Int).Mul(b, s.Constants.PrecisionMul[i])
	}
	return xp
}

func (st *nerveState) getY(fromIndex int, toIndex int, x *big.Int, xp []*big.Int) *big.Int {
	nCoins := st.Constants.NCoins
	a := st.getAPrecise(nil)
	d := st.getD(xp, a)
	c := new(big.Int).Set(d)
	s := new(big.Int)
	nA := new(big.Int).Mul(a, nCoins)

	for i := 0; i < int(nCoins.Int64()); i++ {
		v := new(big.Int)
		if i == fromIndex {
			v.Set(x)
		} else if i != toIndex {
			v.Set(xp[i])
		} else {
			continue
		}
		s = s.Add(s, v)
		// c * d / (v * nCoins)
		c = c.Mul(c, d).Div(c, v.Mul(v, nCoins))
	}
	c = c.Mul(c, d).Mul(c, st.Constants.APrecision).Div(c, new(big.Int).Mul(nA, nCoins))
	b := new(big.Int).Set(d)
	b = b.Mul(b, st.Constants.APrecision).Div(b, nA).Add(b, s)

	prevY := new(big.Int)
	y := new(big.Int).Set(d)
	for i := 0; i < 256; i++ {
		prevY.Set(y)

		// y * 2 + b - d
		f := new(big.Int).Mul(y, constants.BigTwo)
		f = f.Add(f, b).Sub(f, d)
		// y * y + c
		y = y.Add(y.Mul(y, y), c).Div(y, f)

		if prevY.Sub(y, prevY).Abs(prevY).Cmp(constants.BigOne) <= 0 {
			return y
		}
	}
	panic("getY not converge")
}

func (s *nerveState) getAPrecise(ts *big.Int) *big.Int {
	t1 := s.FutureATime
	a1 := s.FutureA
	if ts == nil {
		ts = big.NewInt(time.Now().Unix()) // use local timestamp to simulate block.timstamp
	}
	if ts.Cmp(t1) < 0 {
		t0 := s.InitialATime
		a0 := s.InitialA
		if a1.Cmp(a0) > 0 {
			// a0 + (a1 - a0) * (ts - t0) / (t1 - t0)
			return a0.Add(a0, a1.Sub(a1, a0).Mul(a1, ts.Sub(ts, t0)).Div(a1, t1.Sub(t1, t0)))
		}
		// a0 - (a0 - a1) * (ts - t0) / (t1 - t0)
		return a0.Sub(a0, a1.Sub(a0, a1).Mul(a1, ts.Sub(ts, t0)).Div(a1, t1.Sub(t1, t0)))
	}
	return a1
}

func (st *nerveState) getD(xp []*big.Int, a *big.Int) *big.Int {
	nCoins := st.Constants.NCoins
	s := new(big.Int)
	for _, x := range xp {
		s = s.Add(s, x)
	}
	if s.Cmp(constants.BigZero) == 0 {
		return s
	}

	prevD := new(big.Int)
	d := new(big.Int).Set(s)
	nA := new(big.Int).Mul(a, nCoins)
	for i := 0; i < 256; i++ {
		dp := new(big.Int).Set(d)
		for _, x := range xp {
			dp = dp.Mul(dp, d).Div(dp, new(big.Int).Mul(x, nCoins))
		}

		prevD.Set(d)

		ap := st.Constants.APrecision
		n := new(big.Int).Set(nA)
		n = n.Mul(n, s).Div(n, ap).Add(n, new(big.Int).Mul(dp, nCoins)).Mul(n, d)
		d = d.Mul(new(big.Int).Sub(nA, ap), d).Div(d, ap).Add(d, dp.Mul(new(big.Int).Add(constants.BigOne, nCoins), dp))
		d = d.Div(n, d)

		if prevD.Sub(d, prevD).Abs(prevD).Cmp(constants.BigOne) <= 0 {
			return d
		}
	}
	panic("getD not converge")
}

func (s *nerveState) calcWithdrawOneCoin(amount *big.Int, i int, ts *big.Int) (*big.Int, *big.Int) {
	nCoins := s.Constants.NCoins
	amp := s.getAPrecise(ts)
	xp := s.xp(s.Balances)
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
	fee = fee.Mul(big.NewInt(4), fee).Div(new(big.Int).Mul(s.SwapFee, nCoins), fee)

	for j, x := range xp {
		dx := new(big.Int).Set(x)
		if j == i {
			dx = dx.Mul(dx, d1).Div(dx, d0).Sub(dx, newY)
		} else {
			dx = dx.Sub(x, dx.Mul(dx, d1).Div(dx, d0))
		}
		xpr[j] = xpr[j].Sub(xpr[j], dx.Mul(dx, fee).Div(dx, s.Constants.FeeDenominator))
	}
	dy := xpr[i].Sub(xpr[i], s.getYD(amp, i, xpr, d1))
	dy = dy.Sub(dy, constants.BigOne).Div(dy, s.Constants.PrecisionMul[i])

	return dy, fee.Sub(xp[i], newY).Div(fee, s.Constants.PrecisionMul[i]).Sub(fee, dy)
}

func (st *nerveState) getYD(amp *big.Int, i int, xp []*big.Int, d *big.Int) *big.Int {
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
	c = c.Mul(c, d).Mul(c, st.Constants.APrecision).Div(c, new(big.Int).Mul(a, nCoins))
	// b = s + d / a
	b := new(big.Int).Set(d)
	b = b.Mul(b, st.Constants.APrecision).Div(b, a).Add(s, b)

	prevY := new(big.Int)
	y := new(big.Int).Set(d)
	for j := 0; j < 256; j++ {
		prevY.Set(y)

		// y * 2 + b - d
		f := new(big.Int).Mul(y, constants.BigTwo)
		f = f.Add(f, b).Sub(f, d)
		// y * y + c
		y = y.Add(y.Mul(y, y), c).Div(y, f)

		if prevY.Sub(y, prevY).Abs(prevY).Cmp(constants.BigOne) <= 0 {
			return y
		}
	}

	panic("getYD not converge")
}

func (c *nerveState) addLiquidity(amounts []*big.Int, fees []*big.Int, totalSupply *big.Int) {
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

func (c *nerveState) removeLiquidity(amounts []*big.Int, totalSupply *big.Int) {
	for i, b := range amounts {
		c.Balances[i] = c.Balances[i].Sub(c.Balances[i], b)
	}
	c.TotalSupply = totalSupply
}

func (c *nerveState) removeLiquidityImbalance(amounts []*big.Int, fees []*big.Int, totalSupply *big.Int) {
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

func (c *nerveState) removeLiquidityOne(amount *big.Int, i int, ts *big.Int) {
	dy, fee := c.calcWithdrawOneCoin(amount, i, ts)
	fee = fee.Mul(fee, c.AdminFee).Div(fee, c.Constants.FeeDenominator)
	c.Balances[i] = c.Balances[i].Sub(c.Balances[i], dy).Sub(c.Balances[i], fee)
	c.TotalSupply = c.TotalSupply.Sub(c.TotalSupply, amount)
}

func (c *nerveState) swap(i, j int, sold, bought *big.Int) {
	dy := new(big.Int).Set(bought)
	dy = dy.Mul(dy, c.Constants.PrecisionMul[j])
	dy = dy.Mul(dy, c.Constants.FeeDenominator).Div(dy, new(big.Int).Sub(c.Constants.FeeDenominator, c.SwapFee))
	fee := dy.Mul(dy, c.SwapFee).Div(dy, c.Constants.FeeDenominator)
	adminFee := fee.Mul(fee, c.AdminFee).Div(fee, c.Constants.FeeDenominator).Div(fee, c.Constants.PrecisionMul[j])

	c.Balances[i] = c.Balances[i].Add(c.Balances[i], sold)
	c.Balances[j] = c.Balances[j].Sub(c.Balances[j], bought).Sub(c.Balances[j], adminFee)
}
