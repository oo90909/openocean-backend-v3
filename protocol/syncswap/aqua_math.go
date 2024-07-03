package syncswap

import (
	"math/big"
	"slices"
	"time"

	"backend.v3/config"
	"backend.v3/constants"
	"backend.v3/protocol/curve"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/pkg/errors"
)

var (
	minD       = new(big.Int).Sub(constants.BigPows[17], constants.BigOne) // 10**17 - 1
	maxD       = new(big.Int).Add(constants.BigPows[33], constants.BigOne) // 10**15 * 10**18 + 1
	minX0      = new(big.Int).Sub(constants.BigPows[9], constants.BigOne)  // 10**9 - 1
	maxX0      = new(big.Int).Add(constants.BigPows[33], constants.BigOne) // 10**15 * 10**18 + 1
	minX1      = new(big.Int).Sub(constants.BigPows[14], constants.BigOne)
	multiplier = big.NewInt(10000)
	maxFee     = big.NewInt(20000)
)

type aquaFee struct {
	Gamma  *big.Int
	MaxFee *big.Int
	MinFee *big.Int
}

type syncSwapAquaState struct {
	Reserve0     *big.Int   `json:"rsv0"`
	Reserve1     *big.Int   `json:"rsv1"`
	InitialA     uint32     `json:"ia"`
	FutureA      uint32     `json:"fa"`
	InitialGamma uint64     `json:"ig"`
	FutureGamma  uint64     `json:"fg"`
	InitialTime  uint32     `json:"it"`
	FutureTime   uint32     `json:"ft"`
	PriceScale   *big.Int   `json:"scale"`
	Invariant    *big.Int   `json:"inv"`
	Fees         []*aquaFee `json:"fees"`
}

func (s *syncSwapAquaState) clone() *syncSwapAquaState {
	return &syncSwapAquaState{
		Reserve0:     s.Reserve0,
		Reserve1:     s.Reserve1,
		InitialA:     s.InitialA,
		FutureA:      s.FutureA,
		InitialGamma: s.InitialGamma,
		FutureGamma:  s.FutureGamma,
		InitialTime:  s.InitialTime,
		FutureTime:   s.FutureTime,
		PriceScale:   s.PriceScale,
		Invariant:    s.Invariant,
		Fees:         s.Fees,
	}
}

func (s *syncSwapAquaState) compute(from, to token.Token, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			config.GlobalLogger().Trace().Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			output = constants.BigZero
		}
	}()

	balance0, balance1 := s.Reserve0, s.Reserve1 // supposed to be equal
	token0, token1 := from, to
	if from.SortsBefore(to) {
		balance0 = new(big.Int).Add(balance0, input)
	} else {
		balance1 = new(big.Int).Add(balance1, input)
		token0, token1 = to, from
	}
	pows := constants.BigPows

	xp0 := new(big.Int).Mul(balance0, pows[18-token0.Decimals()])
	scale := new(big.Int).Mul(s.PriceScale, pows[18-token1.Decimals()])
	xp1 := new(big.Int).Mul(balance1, scale)
	xp1 = xp1.Div(xp1, pows[18])

	y := new(big.Int)
	invariant := new(big.Int)
	a, gamma, futureTime := s.params(nil)
	if futureTime.Cmp(big.NewInt(time.Now().Unix())) > 0 {
		if from.SortsBefore(to) {
			y = y.Mul(s.Reserve0, pows[18-token0.Decimals()])
			invariant = s.computeD(a, gamma, y, xp1)
		} else {
			y = y.Mul(s.Reserve1, scale).Div(y, pows[18])
			invariant = s.computeD(a, gamma, xp0, y)
		}
	} else {
		invariant.Set(s.Invariant)
	}

	if from.SortsBefore(to) {
		y = s.getY(a, gamma, xp0, xp1, invariant, 1)
		output = new(big.Int).Sub(xp1, y)
		output = output.Sub(output, constants.BigOne).Mul(pows[18], output).Div(output, scale)
	} else {
		y = s.getY(a, gamma, xp0, xp1, invariant, 0)
		output = new(big.Int).Sub(xp0, y)
		output = output.Sub(output, constants.BigOne).Div(output, pows[18-token0.Decimals()])
	}
	fee := s.getFee(from, to, xp0, xp1)
	fee = new(big.Int).Mul(fee, output)
	output = output.Sub(output, fee.Div(fee, pows[5]))
	return
}

func (s *syncSwapAquaState) params(ts *big.Int) (a, gamma, futureTime *big.Int) {
	a = new(big.Int).SetUint64(uint64(s.FutureA))
	gamma = new(big.Int).SetUint64(s.FutureGamma)
	futureTime = new(big.Int).SetUint64(uint64(s.FutureTime))
	if ts == nil {
		ts = big.NewInt(time.Now().Unix())
	}

	if futureTime.Cmp(ts) > 0 {
		initialTime := new(big.Int).SetUint64(uint64(s.InitialTime))
		duration := new(big.Int).Sub(futureTime, initialTime)
		elapsed := new(big.Int).Sub(ts, initialTime)
		remaining := new(big.Int).Sub(duration, elapsed)

		a = a.Mul(a, elapsed).Add(new(big.Int).Mul(new(big.Int).SetUint64(uint64(s.InitialA)), remaining), a).Div(a, duration)
		gamma = gamma.Mul(gamma, elapsed).Add(new(big.Int).Mul(new(big.Int).SetUint64(s.InitialGamma), remaining), gamma).Div(gamma, duration)
	}
	return
}

func (s *syncSwapAquaState) computeD(a, gamma, x0, x1 *big.Int) *big.Int {
	xp := []*big.Int{x0, x1}
	slices.SortStableFunc(xp, func(a, b *big.Int) int { return b.Cmp(a) }) // large to small
	if xp[0].Cmp(minX0) <= 0 || xp[0].Cmp(maxX0) >= 0 {
		panic("computeD: x0")
	}
	if x := new(big.Int).Set(xp[1]); x.Mul(x, constants.BigPows[18]).Div(x, xp[0]).Cmp(minX1) <= 0 {
		panic("computeD: x1")
	}
	return curve.NewtonD(constants.BigTwo, multiplier, a, gamma, xp)
}

func (s *syncSwapAquaState) getY(a, gamma, x0, x1, d *big.Int, i int) *big.Int {
	if d.Cmp(minD) <= 0 || d.Cmp(maxD) >= 0 {
		panic("getY: precondition")
	}
	return curve.NewtonY(constants.BigTwo, multiplier, a, gamma, []*big.Int{x0, x1}, d, i)
}

func (s *syncSwapAquaState) getFee(from, to token.Token, xp0, xp1 *big.Int) *big.Int {
	fee := s.Fees[0]
	if to.SortsBefore(from) {
		fee = s.Fees[1]
	}
	one := constants.BigPows[18]
	f := new(big.Int).Add(xp0, xp1)
	four := new(big.Int).Mul(one, big.NewInt(4))
	f = four.Mul(four, xp0).Div(four, f).Mul(four, xp1).Div(four, f)
	f = f.Sub(new(big.Int).Add(fee.Gamma, one), f).Div(new(big.Int).Mul(fee.Gamma, one), f)
	f = new(big.Int).Add(new(big.Int).Mul(fee.MinFee, f), new(big.Int).Mul(fee.MaxFee, new(big.Int).Sub(one, f)))
	return math.BigMin(f.Div(f, one), maxFee)
}
