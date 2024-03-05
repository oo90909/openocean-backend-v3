package nerve

import (
	goerrors "errors"
	"math/big"
	"time"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
	"github.com/pkg/errors"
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
	InitialA     *big.Int       `json:"iA"`
	FutureA      *big.Int       `json:"fA"`
	InitialATime *big.Int       `json:"iATime"`
	FutureATime  *big.Int       `json:"fATime"`
	SwapFee      *big.Int       `json:"fee"`
	LpToken      common.Address `json:"lp"`
	Balances     []*big.Int     `json:"balances"`

	Constants *nerveConstants `json:"-"`
}

func (s *nerveState) clone() *nerveState {
	c := &nerveState{}
	c.InitialA = s.InitialA
	c.FutureA = s.FutureA
	c.InitialATime = s.InitialATime
	c.FutureATime = s.FutureATime
	c.SwapFee = s.SwapFee
	c.LpToken = s.LpToken
	c.Balances = make([]*big.Int, len(s.Balances))
	for i, b := range s.Balances {
		c.Balances[i] = new(big.Int).Set(b)
	}
	c.Constants = s.Constants
	return c
}

func (s *nerveState) calculateSwap(fromIndex int, toIndex int, dx *big.Int) *big.Int {
	xp := s.xp(s.Balances)
	x := new(big.Int).Set(dx)
	x = x.Mul(x, s.Constants.PrecisionMul[fromIndex]).Add(x, xp[fromIndex])
	y, err := s.getY(fromIndex, toIndex, x, xp)
	if err != nil {
		config.GlobalLogger().Trace().Stack().Err(errors.WithStack(err)).Send()
		return constants.BigZero
	}
	dy := new(big.Int).Set(xp[toIndex])
	dy = dy.Sub(dy, y).Sub(dy, constants.BigOne)
	fee := new(big.Int).Div(new(big.Int).Mul(dy, s.SwapFee), constants.BigPows[10])
	dy = dy.Sub(dy, fee).Div(dy, s.Constants.PrecisionMul[toIndex])
	return dy
}

func (s *nerveState) xp(balances []*big.Int) []*big.Int {
	xp := make([]*big.Int, len(balances))
	for i, b := range balances {
		xp[i] = new(big.Int).Mul(b, s.Constants.PrecisionMul[i])
	}
	return xp
}

func (st *nerveState) getY(fromIndex int, toIndex int, x *big.Int, xp []*big.Int) (*big.Int, error) {
	nCoins := st.Constants.NCoins
	a := st.getAPrecise()
	d, err := st.getD(xp, a)
	if err != nil {
		return nil, err
	}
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
			return y, nil
		}
	}

	return nil, goerrors.New("approximation did not converge")
}

func (s *nerveState) getAPrecise() *big.Int {
	t1 := s.FutureATime
	a1 := s.FutureA
	ts := big.NewInt(time.Now().Unix()) // use local timestamp to simulate block.timstamp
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

func (st *nerveState) getD(xp []*big.Int, a *big.Int) (*big.Int, error) {
	nCoins := st.Constants.NCoins
	s := new(big.Int)
	for _, x := range xp {
		s = s.Add(s, x)
	}
	if s.Cmp(constants.BigZero) == 0 {
		return s, nil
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
			return d, nil
		}
	}
	return nil, goerrors.New("d does not converge")
}
