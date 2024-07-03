package curve

import (
	"math/big"
	"slices"
	"time"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
)

type curveV2Constants struct {
	NCoins       *big.Int
	Precision    *big.Int
	PrecisionMul []*big.Int
	AMultiplier  *big.Int
	MinA         *big.Int
	MaxA         *big.Int
	MinGamma     *big.Int
	MaxGamma     *big.Int

	MinD  *big.Int // for newtonY
	MaxD  *big.Int // for newtonY
	MinX0 *big.Int // for newtonD
	MaxX0 *big.Int // for newtonD
	MinK0 *big.Int // for newtonY
	MaxK0 *big.Int // for newtonY
	MinXj *big.Int // for newtonD

	BaseIndex int // for meta pools
}

func newV2Constants(tokens []token.Token) *curveV2Constants {
	c := new(curveV2Constants)
	c.NCoins = big.NewInt(int64(len(tokens)))
	c.Precision = constants.BigPows[18]
	c.PrecisionMul = make([]*big.Int, len(tokens))
	for i, t := range tokens {
		c.PrecisionMul[i] = constants.BigPows[18-t.Decimals()]
	}
	c.AMultiplier = big.NewInt(10000)

	numerator := new(big.Int).Exp(c.NCoins, c.NCoins, nil)
	numerator = numerator.Mul(numerator, c.AMultiplier)
	if len(tokens) > 2 { // meta pools with base index equals 0 have more than 2 tokens
		c.MinA = new(big.Int).Div(numerator, big.NewInt(100))
		c.MaxA = new(big.Int).Mul(numerator, big.NewInt(1000))
	} else {
		c.MinA = new(big.Int).Div(numerator, big.NewInt(10))
		c.MaxA = new(big.Int).Mul(numerator, big.NewInt(100000))
	}

	c.MinGamma = constants.BigPows[10]
	if len(tokens) > 2 {
		c.MaxGamma = new(big.Int).Mul(big.NewInt(5), constants.BigPows[16])
	} else {
		c.MaxGamma = new(big.Int).Mul(big.NewInt(2), constants.BigPows[16])
	}

	c.MinD = new(big.Int).Sub(constants.BigPows[17], constants.BigOne) // 10**17 - 1
	c.MaxD = new(big.Int).Add(constants.BigPows[33], constants.BigOne) // 10**15 * 10**18 + 1
	c.MinX0 = new(big.Int).Sub(constants.BigPows[9], constants.BigOne) // 10**9 - 1
	c.MaxX0 = c.MaxD                                                   // 10**15 * 10**18 + 1
	c.MinK0 = new(big.Int).Mul(constants.BigPows[16], c.NCoins)
	c.MaxK0 = new(big.Int).Mul(constants.BigPows[20], c.NCoins)
	if len(tokens) > 2 {
		c.MinXj = new(big.Int).Sub(constants.BigPows[11], constants.BigOne)
	} else {
		c.MinXj = new(big.Int).Sub(constants.BigPows[14], constants.BigOne)
	}

	return c
}

type curveV2Price struct {
	Scale  *big.Int `json:"sc"`   // price_scale
	Oracle *big.Int `json:"or"`   // price_oracle
	Last   *big.Int `json:"last"` // last_prices
}

type curveV2State struct {
	Killed            bool           `json:"killed"`
	InitialAGamma     *big.Int       `json:"iag"`
	InitialAGammaTime *big.Int       `json:"iagt"`
	FutureAGamma      *big.Int       `json:"fag"`
	FuturaAGammaTime  *big.Int       `json:"fagt"`
	FeeGamma          *big.Int       `json:"fee"`
	MidFee            *big.Int       `json:"mfee"`
	OutFee            *big.Int       `json:"ofee"`
	D                 *big.Int       `json:"d"`
	Token             common.Address `json:"t"`
	TokenSupply       *big.Int       `json:"supply"`
	Balances          []*big.Int     `json:"bals"` // length == NCoins
	Prices            []curveV2Price `json:"ps"`   // length == NCoins - 1

	Constants *curveV2Constants `json:"-"`

	// used by tweakPrice()
	LastPricesTimestamp *big.Int `json:"lpts"`
	XcpProfit           *big.Int `json:"xcp"`
	VirtualPrice        *big.Int `json:"vp"`
	AllowedExtraProfit  *big.Int `json:"aep"`
	AdjustmentStep      *big.Int `json:"astep"`
	MaHalfTime          *big.Int `json:"mahtime"`
}

func (s *curveV2State) clone() *curveV2State {
	c := &curveV2State{
		Killed:              s.Killed,
		InitialAGamma:       s.InitialAGamma,
		InitialAGammaTime:   s.InitialAGammaTime,
		FutureAGamma:        s.FutureAGamma,
		FuturaAGammaTime:    s.FuturaAGammaTime,
		FeeGamma:            s.FeeGamma,
		MidFee:              s.MidFee,
		OutFee:              s.OutFee,
		D:                   s.D,
		Token:               s.Token,
		TokenSupply:         s.TokenSupply,
		Constants:           s.Constants,
		LastPricesTimestamp: s.LastPricesTimestamp,
		XcpProfit:           s.XcpProfit,
		VirtualPrice:        s.VirtualPrice,
		AllowedExtraProfit:  s.AllowedExtraProfit,
		AdjustmentStep:      s.AdjustmentStep,
		MaHalfTime:          s.MaHalfTime,
	}
	c.Balances = make([]*big.Int, len(s.Balances))
	for i, b := range s.Balances {
		c.Balances[i] = new(big.Int).Set(b)
	}
	c.Prices = make([]curveV2Price, len(s.Prices))
	copy(c.Prices, s.Prices)
	return c
}

func (s *curveV2State) getDy(i int, j int, dx *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			config.GlobalLogger().Trace().Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			output = constants.BigZero
		}
	}()

	a, gamma := s.aGamma(nil)
	d := s.D
	if s.FuturaAGammaTime.Cmp(constants.BigZero) > 0 {
		d = s.newtonD(a, gamma, s.xp(s.Balances))
	}

	balances := make([]*big.Int, len(s.Balances))
	copy(balances, s.Balances)
	balances[i] = new(big.Int).Add(balances[i], dx)
	xp := s.xp(balances)
	y := s.newtonY(a, gamma, xp, d, j)
	dy := new(big.Int).Sub(xp[j], y)
	dy = dy.Sub(dy, constants.BigOne)
	xp[j] = y

	if j > 0 {
		dy = dy.Mul(dy, s.Constants.Precision).Div(dy, s.Prices[j-1].Scale)
	}
	dy = dy.Div(dy, s.Constants.PrecisionMul[j])
	fee := s.fee(xp)
	return dy.Sub(dy, fee.Mul(fee, dy).Div(fee, constants.BigPows[10]))
}

func (s *curveV2State) xp(balances []*big.Int) []*big.Int {
	xp := make([]*big.Int, len(balances))
	for i, b := range balances {
		x := new(big.Int).Mul(b, s.Constants.PrecisionMul[i])
		if i > 0 {
			x = x.Mul(x, s.Prices[i-1].Scale).Div(x, s.Constants.Precision)
		}
		xp[i] = x
	}
	return xp
}

func (st *curveV2State) fee(xp []*big.Int) *big.Int {
	s := new(big.Int)
	for _, x := range xp {
		s = s.Add(s, x)
	}
	pow := constants.BigPows[18]
	k := new(big.Int).Set(pow)
	for _, x := range xp {
		k = k.Mul(k, st.Constants.NCoins).Mul(k, x).Div(k, s)
	}
	if st.FeeGamma.Cmp(constants.BigZero) > 0 {
		fee := new(big.Int).Mul(st.FeeGamma, pow)
		k = k.Div(fee, k.Sub(pow, k).Add(k, st.FeeGamma))
	}
	f := new(big.Int).Set(k)
	return f.Mul(st.MidFee, f).Add(f, k.Sub(pow, k).Mul(st.OutFee, k)).Div(f, pow)
}

func (s *curveV2State) aGamma(ts *big.Int) (*big.Int, *big.Int) {
	t1 := s.FuturaAGammaTime
	g1 := s.FutureAGamma
	mask := new(big.Int).Lsh(constants.BigOne, 128)
	mask = mask.Sub(mask, constants.BigOne)

	gamma1 := new(big.Int).And(g1, mask)
	a1 := new(big.Int).Rsh(g1, 128)

	if ts == nil {
		ts = big.NewInt(time.Now().Unix())
	}
	if ts.Cmp(t1) < 0 {
		t0 := s.InitialAGammaTime
		g0 := s.InitialAGamma

		t1 = new(big.Int).Sub(t1, t0)
		t0 = new(big.Int).Sub(ts, t0)
		t2 := new(big.Int).Sub(t1, t0)

		a1 = a1.Mul(a1, t0).Add(new(big.Int).Mul(new(big.Int).Rsh(g0, 128), t2), a1).Div(a1, t1)
		gamma1 = gamma1.Mul(gamma1, t0).Add(new(big.Int).Mul(new(big.Int).And(g0, mask), t2), gamma1).Div(gamma1, t1)
	}
	return a1, gamma1
}

func (st *curveV2State) newtonD(a, gamma *big.Int, xp []*big.Int) *big.Int {
	c := st.Constants
	if a.Cmp(c.MinA) < 0 || a.Cmp(c.MaxA) > 0 || gamma.Cmp(c.MinGamma) < 0 || gamma.Cmp(c.MaxGamma) > 0 {
		panic("newtonD: precondition")
	}

	x := make([]*big.Int, len(xp))
	copy(x, xp)
	slices.SortStableFunc(x, func(a, b *big.Int) int { return b.Cmp(a) }) // big to small
	if x[0].Cmp(c.MinX0) <= 0 || x[0].Cmp(c.MaxX0) >= 0 {
		panic("newtonD: x0")
	}
	for j := 1; j < len(x); j++ {
		xj := new(big.Int).Set(x[j])
		if xj.Mul(xj, constants.BigPows[18]).Div(xj, x[0]).Cmp(c.MinXj) <= 0 {
			panic("newtonD: xj")
		}
	}

	return NewtonD(st.Constants.NCoins, st.Constants.AMultiplier, a, gamma, x)
}

func (st *curveV2State) newtonY(a, gamma *big.Int, xp []*big.Int, d *big.Int, i int) *big.Int {
	c := st.Constants
	if a.Cmp(c.MinA) < 0 || a.Cmp(c.MaxA) > 0 || gamma.Cmp(c.MinGamma) < 0 || gamma.Cmp(c.MaxGamma) > 0 || d.Cmp(c.MinD) <= 0 || d.Cmp(c.MaxD) >= 0 {
		panic("newtonY: precondition")
	}

	return NewtonY(st.Constants.NCoins, st.Constants.AMultiplier, a, gamma, xp, d, i)
}

// event handlers
// func (c *curveV2State) addLiquidity(amounts []*big.Int, tokenSupply, blockTime *big.Int) (err error) {
// 	if tokenSupply.Cmp(constants.BigZero) == 0 {
// 		return state.ErrInvalidLogReceived
// 	}

// 	balances := make([]*big.Int, len(c.Balances))
// 	copy(balances, c.Balances)
// 	for i, amount := range amounts {
// 		balances[i] = new(big.Int).Add(balances[i], amount)
// 	}

// 	xp := c.xp(balances)
// 	a, gamma := c.aGamma(blockTime)
// 	if c.FuturaAGammaTime.Cmp(constants.BigZero) > 0 {
// 		if blockTime.Cmp(c.FuturaAGammaTime) >= 0 {
// 			c.FuturaAGammaTime = constants.BigOne
// 		}
// 	}
// 	d := c.newtonD(a, gamma, xp)

// 	p := new(big.Int)
// 	delta := new(big.Int).Sub(tokenSupply, c.TokenSupply)                                         // minted token amount
// 	i := slices.IndexFunc(amounts, func(a *big.Int) bool { return a.Cmp(constants.BigZero) > 0 }) // should be only one amount satisfied
// 	if delta.Cmp(constants.BigPows[5]) >= 0 {
// 		s := new(big.Int)
// 		for k := range balances {
// 			if k != i {
// 				x := new(big.Int).Set(balances[k])
// 				if k == 0 {
// 					x = x.Mul(x, c.Constants.PrecisionMul[0])
// 				} else {
// 					x = x.Mul(x, c.Prices[k-1].Last).Mul(x, c.Constants.PrecisionMul[k]).Div(x, c.Constants.Precision)
// 				}
// 				s = s.Add(s, x)
// 			}
// 		}
// 		s = s.Mul(s, delta).Div(s, tokenSupply)
// 		p = p.Mul(delta, balances[i]).Mul(p, c.Constants.PrecisionMul[i]).Div(p, tokenSupply)
// 		p = p.Sub(new(big.Int).Mul(amounts[i], c.Constants.PrecisionMul[i]), p)
// 		p = p.Div(new(big.Int).Mul(s, c.Constants.Precision), p)
// 	}

// 	// update states before tweaking price
// 	c.Balances = balances
// 	c.TokenSupply = tokenSupply

// 	c.tweakPrice(a, gamma, xp, i, p, d, blockTime)
// 	return
// }

// func (c *curveV2State) tweakPrice(a, gamma *big.Int, xp []*big.Int, i int, p, d, blockTime *big.Int) {
// 	pow := constants.BigPows[18]
// 	if d.Cmp(constants.BigZero) == 0 {
// 		d = c.newtonD(a, gamma, xp)
// 	}
// 	x := make([]*big.Int, len(xp))

// 	// update price_oracle
// 	if c.LastPricesTimestamp.Cmp(blockTime) < 0 {
// 		alpha := new(big.Int).Sub(blockTime, c.LastPricesTimestamp)
// 		alpha = halfpow(alpha.Mul(alpha, pow).Div(alpha, c.MaHalfTime), constants.BigPows[10])
// 		for k := range c.Prices {
// 			price := new(big.Int).Sub(pow, alpha)
// 			c.Prices[k].Oracle = price.Mul(c.Prices[k].Last, price).Add(price, new(big.Int).Mul(c.Prices[k].Oracle, alpha)).Div(price, pow)
// 		}
// 		c.LastPricesTimestamp = blockTime
// 	}

// 	// update last_prices
// 	if p.Cmp(constants.BigZero) > 0 {
// 		if i > 0 {
// 			c.Prices[i-1].Last = p
// 		} else {
// 			for k := range c.Prices {
// 				price := new(big.Int).Set(c.Prices[k].Last)
// 				c.Prices[k].Last = price.Mul(price, pow).Div(price, p)
// 			}
// 		}
// 	} else {
// 		// calculate real prices
// 		copy(x, xp)
// 		dxPrice := new(big.Int).Div(x[0], constants.BigPows[6])
// 		x[0] = new(big.Int).Add(x[0], dxPrice)
// 		for k := range c.Prices {
// 			c.Prices[k].Last = dxPrice.Mul(c.Prices[k].Scale, dxPrice).Div(dxPrice, new(big.Int).Sub(xp[k+1], c.newtonY(a, gamma, x, d, k+1)))
// 		}
// 	}

// 	// update profit numbers without price adjustment first
// 	x[0] = new(big.Int).Div(d, c.Constants.NCoins)
// 	for k := range c.Prices {
// 		x[k+1] = new(big.Int).Div(new(big.Int).Mul(d, pow), new(big.Int).Mul(c.Constants.NCoins, c.Prices[k].Scale))
// 	}
// 	xcpProfit := new(big.Int).Set(pow)
// 	virtualPrice := new(big.Int).Set(pow)
// 	if c.VirtualPrice.Cmp(constants.BigZero) > 0 {
// 		xcp := c.geometricMean(x, true)
// 		virtualPrice = virtualPrice.Mul(pow, xcp).Div(virtualPrice, c.TokenSupply)
// 		xcpProfit = xcpProfit.Mul(c.XcpProfit, virtualPrice).Div(xcpProfit, c.VirtualPrice)
// 		if virtualPrice.Cmp(c.VirtualPrice) < 0 && c.FuturaAGammaTime.Cmp(constants.BigZero) == 0 {
// 			panic("tweakPrice: loss")
// 		}
// 		if c.FuturaAGammaTime.Cmp(constants.BigOne) == 0 {
// 			c.FuturaAGammaTime = constants.BigZero
// 		}
// 	}
// 	c.XcpProfit = xcpProfit

// 	left := new(big.Int).Mul(virtualPrice, constants.BigTwo)
// 	right := new(big.Int).Mul(constants.BigTwo, c.AllowedExtraProfit)
// 	if left.Sub(left, pow).Cmp(right.Add(xcpProfit, right)) > 0 { // need adjustment
// 		step := c.AdjustmentStep
// 		norm := new(big.Int)

// 		for k := range c.Prices {
// 			ratio := new(big.Int).Mul(c.Prices[k].Oracle, pow)
// 			ratio = ratio.Div(ratio, c.Prices[k].Scale).Sub(ratio, pow).Abs(ratio)
// 			norm = norm.Add(norm, ratio.Exp(ratio, constants.BigTwo, nil))
// 		}

// 		if norm.Cmp(new(big.Int).Exp(step, constants.BigTwo, nil)) > 0 && c.VirtualPrice.Cmp(constants.BigZero) > 0 {
// 			norm = sqrt(norm.Div(norm, pow))

// 			priceScales := make([]*big.Int, len(c.Prices))
// 			for k := range c.Prices {
// 				scale := new(big.Int).Sub(norm, step)
// 				priceScales[k] = scale.Mul(c.Prices[k].Scale, scale).Add(scale, new(big.Int).Mul(step, c.Prices[k].Oracle)).Div(scale, norm)
// 			}

// 			copy(x, xp) // reuse the slice x
// 			for k := range c.Prices {
// 				v := new(big.Int).Mul(xp[k+1], priceScales[k])
// 				x[k+1] = v.Div(v, c.Prices[k].Scale)
// 			}
// 			xd := c.newtonD(a, gamma, x)
// 			x[0] = new(big.Int).Div(xd, c.Constants.NCoins)
// 			for k := range c.Prices {
// 				x[k+1] = new(big.Int).Div(new(big.Int).Mul(xd, pow), new(big.Int).Mul(c.Constants.NCoins, priceScales[k]))
// 			}
// 			vp := new(big.Int).Mul(pow, c.geometricMean(x, true))
// 			vp = vp.Div(vp, c.TokenSupply)

// 			if vp.Cmp(pow) > 0 && left.Mul(vp, constants.BigTwo).Sub(left, pow).Cmp(xcpProfit) > 0 {
// 				for k := range c.Prices {
// 					c.Prices[k].Scale = priceScales[k]
// 				}
// 				c.D = xd
// 				c.VirtualPrice = vp
// 				return
// 			}
// 		}
// 	}

// 	c.D = d
// 	c.VirtualPrice = virtualPrice
// }

// func halfpow(power, precision *big.Int) *big.Int {
// 	pow := constants.BigPows[18]
// 	intpow := new(big.Int).Div(power, pow)
// 	otherpow := new(big.Int).Sub(power, new(big.Int).Mul(intpow, pow))
// 	if intpow.Cmp(big.NewInt(59)) > 0 {
// 		return new(big.Int)
// 	}
// 	result := intpow.Exp(big.NewInt(2), intpow, nil).Div(pow, intpow)
// 	if otherpow.Cmp(constants.BigZero) == 0 {
// 		return result
// 	}

// 	term := new(big.Int).Set(pow)
// 	x := new(big.Int).Mul(big.NewInt(5), constants.BigPows[17])
// 	s := new(big.Int).Set(pow)
// 	k, c := new(big.Int), new(big.Int)
// 	neg := false
// 	for i := big.NewInt(1); i.Int64() < 256; i.Add(i, constants.BigOne) {
// 		k = k.Mul(i, pow)
// 		c = c.Sub(k, pow)
// 		if otherpow.Cmp(c) > 0 {
// 			c = c.Sub(otherpow, c)
// 			neg = !neg
// 		} else {
// 			c = c.Sub(c, otherpow)
// 		}
// 		term = term.Mul(term, c.Mul(c, x).Div(c, pow)).Div(term, k)
// 		if neg {
// 			s = s.Sub(s, term)
// 		} else {
// 			s = s.Add(s, term)
// 		}
// 		if term.Cmp(precision) < 0 {
// 			return result.Mul(result, s).Div(result, pow)
// 		}
// 	}
// 	panic("halfpow: did not converge")
// }

// func sqrt(x *big.Int) *big.Int {
// 	if x.Cmp(constants.BigZero) == 0 {
// 		return new(big.Int)
// 	}
// 	z := new(big.Int).Add(x, constants.BigPows[18])
// 	z = z.Div(z, constants.BigTwo)
// 	y := new(big.Int).Set(x)

// 	for i := 0; i < 256; i++ {
// 		if z.Cmp(y) == 0 {
// 			return y
// 		}
// 		y.Set(z)
// 		z = z.Add(new(big.Int).Div(new(big.Int).Mul(x, constants.BigPows[18]), z), z).Div(z, constants.BigTwo)
// 	}
// 	panic("sqrt: did not converge")
// }

func (c *curveV2State) removeLiquidity(amounts []*big.Int, tokenSupply *big.Int) {
	for i := range c.Balances {
		c.Balances[i] = new(big.Int).Sub(c.Balances[i], amounts[i])
	}
	delta := new(big.Int).Sub(c.TokenSupply, tokenSupply)
	c.D = delta.Sub(delta, constants.BigOne).Mul(c.D, delta).Div(delta, c.TokenSupply).Sub(c.D, delta)
	c.TokenSupply = tokenSupply
}

// func (c *curveV2State) calcWithdrawOneCoin(a, gamma, amount *big.Int, i int) (dy, p, d *big.Int, xp []*big.Int) {
// 	balances := c.Balances
// 	xp = c.xp(balances)

// 	var d0 *big.Int
// 	if c.FuturaAGammaTime.Cmp(constants.BigZero) > 0 {
// 		d0 = c.newtonD(a, gamma, xp)
// 	} else {
// 		d0 = c.D
// 	}
// 	d = new(big.Int).Set(d0)

// 	fee := c.fee(xp)
// 	deltaD := new(big.Int).Mul(amount, d)
// 	deltaD = deltaD.Div(deltaD, c.TokenSupply)
// 	fee = fee.Mul(fee, deltaD).Div(fee, new(big.Int).Mul(constants.BigTwo, constants.BigPows[10]))
// 	d = d.Sub(d, fee.Add(fee, constants.BigOne).Sub(deltaD, fee))
// 	y := c.newtonY(a, gamma, xp, d, i)

// 	dy = new(big.Int).Sub(xp[i], y)
// 	dy = dy.Mul(dy, c.Constants.Precision)
// 	if i == 0 {
// 		dy = dy.Div(dy, new(big.Int).Mul(c.Constants.Precision, c.Constants.PrecisionMul[0]))
// 	} else {
// 		dy = dy.Div(dy, new(big.Int).Mul(c.Constants.Precision, c.Prices[i-1].Scale))
// 	}
// 	xp[i] = y

// 	p = new(big.Int)
// 	if dy.Cmp(constants.BigPows[5]) > 0 && amount.Cmp(constants.BigPows[5]) > 0 {
// 		s := new(big.Int)
// 		for k := range balances {
// 			if k != i {
// 				x := new(big.Int).Set(balances[k])
// 				if k == 0 {
// 					x = x.Mul(x, c.Constants.PrecisionMul[0])
// 				} else {
// 					x = x.Mul(x, c.Prices[k-1].Last).Mul(x, c.Constants.PrecisionMul[k]).Div(x, c.Constants.Precision)
// 				}
// 				s = s.Add(s, x)
// 			}
// 		}
// 		s = s.Mul(s, deltaD).Div(s, d0)
// 		p = p.Mul(deltaD, balances[i]).Mul(p, c.Constants.PrecisionMul[i]).Div(p, d0)
// 		p = p.Sub(new(big.Int).Mul(dy, c.Constants.PrecisionMul[i]), p)
// 		p = p.Div(new(big.Int).Mul(s, c.Constants.Precision), p)
// 	}

// 	return
// }

// func (c *curveV2State) removeLiquidityOne(amount *big.Int, i int, blockTime *big.Int) {
// 	a, gamma := c.aGamma(blockTime)
// 	dy, p, d, xp := c.calcWithdrawOneCoin(a, gamma, amount, i)
// 	if blockTime.Cmp(c.FuturaAGammaTime) >= 0 {
// 		c.FuturaAGammaTime = constants.BigOne
// 	}
// 	c.Balances[i] = new(big.Int).Sub(c.Balances[i], dy)
// 	c.TokenSupply = new(big.Int).Sub(c.TokenSupply, amount)
// 	c.tweakPrice(a, gamma, xp, i, p, d, blockTime)
// }

// func (c *curveV2State) exchange(i, j int, dx, dy, blockTime *big.Int) {
// 	a, gamma := c.aGamma(blockTime)
// 	xp := c.xp(c.Balances)
// 	if c.FuturaAGammaTime.Cmp(constants.BigZero) > 0 {
// 		c.D = c.newtonD(a, gamma, xp)
// 		if blockTime.Cmp(c.FuturaAGammaTime) >= 0 {
// 			c.FuturaAGammaTime = constants.BigOne
// 		}
// 	}

// 	c.Balances[i] = new(big.Int).Add(c.Balances[i], dx)
// 	c.Balances[j] = new(big.Int).Sub(c.Balances[j], dy)
// 	xp = c.xp(c.Balances)

// 	ix := j
// 	p := new(big.Int)
// 	if dx.Cmp(constants.BigPows[5]) > 0 && dy.Cmp(constants.BigPows[5]) > 0 {
// 		if i != 0 && j != 0 {
// 			p = p.Mul(dx, c.Constants.PrecisionMul[i]).Mul(c.Prices[i-1].Last, p).Div(p, new(big.Int).Mul(dy, c.Constants.PrecisionMul[j]))
// 		} else if i == 0 {
// 			p = p.Mul(dx, c.Constants.PrecisionMul[i]).Mul(constants.BigPows[18], p).Div(p, new(big.Int).Mul(dy, c.Constants.PrecisionMul[j]))
// 		} else {
// 			p = p.Mul(dy, c.Constants.PrecisionMul[j]).Mul(constants.BigPows[18], p).Div(p, new(big.Int).Mul(dx, c.Constants.PrecisionMul[i]))
// 			ix = i
// 		}
// 	}

// 	c.tweakPrice(a, gamma, xp, ix, p, constants.BigZero, blockTime)
// }
