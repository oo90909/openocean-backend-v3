package balancer

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

type gyro2State struct {
	Balances       []*big.Int  `json:"bals"`
	SwapFee        *big.Int    `json:"fee"`
	Rates          []*big.Int  `json:"rates"`
	Sqrts          [2]*big.Int `json:"sqrts"`
	VirtualOffsets [2]*big.Int `json:"vo"` // calculated once and cached
}

func (s *gyro2State) ensure() *gyro2State {
	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}

	invariant := s.calculateInvariant(balances)
	s.VirtualOffsets[0] = divDownFixed(invariant, s.Sqrts[1])
	s.VirtualOffsets[1] = mulDown(invariant, s.Sqrts[0])
	return s
}

func (s *gyro2State) calculateInvariant(balances []*big.Int) *big.Int {
	return calculateQuadratic(calculateQuadraticTerms(balances, s.Sqrts[0], s.Sqrts[1]))
}

func (s *gyro2State) compute(i, j int, input *big.Int, scaling []*big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	if len(scaling) > 0 {
		input = new(big.Int).Mul(input, scaling[i])
	}
	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	input = mulDown(input, s.Rates[i])

	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}

	virtualInput := new(big.Int).Add(balances[i], mulUp(s.VirtualOffsets[i], new(big.Int).Add(constants.BigPows[18], constants.BigTwo)))
	virtualOutput := new(big.Int).Add(balances[j], mulDown(s.VirtualOffsets[j], new(big.Int).Sub(constants.BigPows[18], constants.BigOne)))
	output = divDownFixed(mulDown(virtualOutput, input), virtualInput.Add(virtualInput, input))
	if output.Cmp(balances[j]) > 0 {
		return constants.BigZero
	}
	rate := s.Rates[j]
	if len(scaling) > 0 {
		rate = new(big.Int).Mul(scaling[j], rate)
	}
	output = divDownFixed(output, rate)
	return
}

type gyro3State struct {
	Balances      []*big.Int `json:"bals"`
	SwapFee       *big.Int   `json:"fee"`
	Rates         []*big.Int `json:"rates"`
	Root3Alpha    *big.Int   `json:"alpha"`
	VirtualOffset *big.Int   `json:"vo"` // calculated once and cached
}

func (s *gyro3State) ensure() *gyro3State {
	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}

	invariant := s.calculateInvariant(balances)
	s.VirtualOffset = mulDown(invariant, s.Root3Alpha)
	return s
}

func (s *gyro3State) calculateInvariant(balances []*big.Int) *big.Int {
	a, mb, mc, md := calculateCubicTerms(balances, s.Root3Alpha)
	return calculateCubic(a, mb, mc, md, s.Root3Alpha)
}

func (s *gyro3State) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	input = mulDown(input, s.Rates[i])

	in := mulDown(s.Balances[i], s.Rates[i])
	out := mulDown(s.Balances[j], s.Rates[j])

	virtualInput := new(big.Int).Add(in, mulUp(s.VirtualOffset, new(big.Int).Add(constants.BigPows[18], constants.BigTwo)))
	virtualOutput := new(big.Int).Add(out, mulDown(s.VirtualOffset, new(big.Int).Sub(constants.BigPows[18], constants.BigOne)))
	output = divDownFixed(mulDown(virtualOutput, input), virtualInput.Add(virtualInput, input))
	if output.Cmp(out) > 0 {
		return constants.BigZero
	}
	output = divDownFixed(output, s.Rates[j])
	return
}

type vector struct {
	X *big.Int `json:"x"`
	Y *big.Int `json:"y"`
}

type gyroEState struct {
	Balances []*big.Int `json:"bals"`
	SwapFee  *big.Int   `json:"fee"`
	Rates    []*big.Int `json:"rates"`
	Params   struct {
		Alpha  *big.Int `json:"a"`
		Beta   *big.Int `json:"b"`
		C      *big.Int `json:"c"`
		S      *big.Int `json:"s"`
		Lambda *big.Int `json:"l"`
	} `json:"p"`
	DerivedParams struct {
		TauAlpha vector   `json:"alpha"`
		TauBeta  vector   `json:"beta"`
		U        *big.Int `json:"u"`
		V        *big.Int `json:"v"`
		W        *big.Int `json:"w"`
		Z        *big.Int `json:"z"`
		DSq      *big.Int `json:"dsq"`
	} `json:"dp"`
	Invariant      vector     `json:"inv"`
	MaxBalances    []*big.Int `json:"mbals"`
	VirtualOffsets []*big.Int `json:"vo"`
}

func (s *gyroEState) ensure() *gyroEState {
	balances := make([]*big.Int, len(s.Balances))
	for k, b := range s.Balances {
		balances[k] = mulDown(b, s.Rates[k])
	}

	invariant, e := s.calculateInvariant(balances)
	s.Invariant.X = e.Add(invariant, e.Mul(e, constants.BigTwo))
	s.Invariant.Y = invariant
	s.MaxBalances = s.maxBalances()
	s.VirtualOffsets = s.virtualOffsets()
	return s
}

func (s *gyroEState) maxBalances() []*big.Int {
	p := &s.Params
	d := &s.DerivedParams
	r := &s.Invariant
	balances := make([]*big.Int, 2)

	term1 := divXp(new(big.Int).Sub(d.TauBeta.X, d.TauAlpha.X), d.DSq)
	term2 := divXp(new(big.Int).Sub(d.TauBeta.Y, d.TauAlpha.Y), d.DSq)
	max := mulDownXpToNp(mulDown(mulDown(r.Y, p.Lambda), p.C), term1)
	if term2.Cmp(constants.BigZero) > 0 {
		term1 = mulDown(r.Y, p.S)
	} else {
		term1 = mulUp(r.X, p.S)
	}
	balances[0] = max.Add(max, mulDownXpToNp(term1, term2))

	term1 = divXp(new(big.Int).Sub(d.TauBeta.X, d.TauAlpha.X), d.DSq)
	term2 = divXp(new(big.Int).Sub(d.TauAlpha.Y, d.TauBeta.Y), d.DSq)
	max = mulDownXpToNp(mulDown(mulDown(r.Y, p.Lambda), p.S), term1)
	if term2.Cmp(constants.BigZero) > 0 {
		term1 = mulDown(r.Y, p.C)
	} else {
		term1 = mulUp(r.X, p.C)
	}
	balances[1] = max.Add(max, mulDownXpToNp(term1, term2))

	return balances
}

func (s *gyroEState) virtualOffsets() []*big.Int {
	p := &s.Params
	d := &s.DerivedParams
	r := &s.Invariant
	offsets := make([]*big.Int, 2)

	term := divXp(d.TauBeta.X, d.DSq)
	var offset *big.Int
	if d.TauBeta.X.Cmp(constants.BigZero) > 0 {
		offset = mulUpXpToNp(mulUp(mulUp(r.X, p.Lambda), p.C), term)
	} else {
		offset = mulUpXpToNp(mulDown(mulDown(r.Y, p.Lambda), p.C), term)
	}
	offsets[0] = offset.Add(offset, mulUpXpToNp(mulUp(r.X, p.S), divXp(d.TauBeta.Y, d.DSq)))

	term = divXp(d.TauAlpha.X, d.DSq)
	if d.TauAlpha.X.Cmp(constants.BigZero) < 0 {
		offset = mulUpXpToNp(mulUp(mulUp(r.X, p.Lambda), p.S), term.Neg(term))
	} else {
		offset = mulUpXpToNp(mulDown(mulDown(new(big.Int).Neg(r.Y), p.Lambda), p.S), term)
	}
	offsets[1] = offset.Add(offset, mulUpXpToNp(mulUp(r.X, p.C), divXp(d.TauAlpha.Y, d.DSq)))

	return offsets
}

func (s *gyroEState) compute(i, j int, input *big.Int, scaling []*big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	if len(scaling) > 0 {
		input = new(big.Int).Mul(input, scaling[i])
	}
	fee := mulUp(input, s.SwapFee)
	input = new(big.Int).Sub(input, fee)
	input = mulDown(input, s.Rates[i])

	in := mulDown(s.Balances[i], s.Rates[i])
	out := mulDown(s.Balances[j], s.Rates[j])

	in = in.Add(in, input)
	if in.Cmp(math.BigMin(maxBalance, s.MaxBalances[i])) > 0 {
		return constants.BigZero
	}

	p := &s.Params
	d := &s.DerivedParams
	if i == 0 {
		output = solveQuadraticSwap(
			in,
			p.Lambda,
			p.S,
			p.C,
			d.DSq,
			s.Invariant,
			vector{X: s.VirtualOffsets[0], Y: s.VirtualOffsets[1]},
			d.TauBeta,
		)
	} else {
		output = solveQuadraticSwap(
			in,
			p.Lambda,
			p.C,
			p.S,
			d.DSq,
			s.Invariant,
			vector{X: s.VirtualOffsets[1], Y: s.VirtualOffsets[0]},
			vector{X: new(big.Int).Neg(d.TauAlpha.X), Y: d.TauAlpha.Y},
		)
	}

	output = output.Sub(out, output)
	rate := s.Rates[j]
	if len(scaling) > 0 {
		rate = new(big.Int).Mul(scaling[j], rate)
	}
	output = divDownFixed(output, rate)
	return
}

func solveQuadraticSwap(x, lambda, s, c, dSq *big.Int, r, ab, tau vector) *big.Int {
	var bar vector
	bar.X = new(big.Int).Sub(oneXp, divDownFixed(divDownFixed(oneXp, lambda), lambda))
	bar.Y = new(big.Int).Sub(oneXp, divUpFixed(divUpFixed(oneXp, lambda), lambda))

	var q struct{ a, b, c *big.Int }
	xp := new(big.Int).Sub(x, ab.X)
	if xp.Cmp(constants.BigZero) > 0 {
		q.b = mulUpXpToNp(mulDown(mulDown(xp.Neg(xp), s), c), divXp(bar.Y, dSq))
	} else {
		q.b = mulUpXpToNp(mulUp(mulUp(xp.Neg(xp), s), c), new(big.Int).Add(divXp(bar.X, dSq), constants.BigOne))
	}

	var term vector
	term.X = divXp(mulDown(mulDown(bar.Y, s), s), dSq)
	term.Y = new(big.Int).Add(divXp(mulUp(mulUp(bar.X, s), s), new(big.Int).Add(dSq, constants.BigOne)), constants.BigOne)
	term.X = term.X.Sub(oneXp, term.X)
	term.Y = term.Y.Sub(oneXp, term.Y)

	q.c = new(big.Int).Neg(calcXpXpDivLambdaLambda(x, lambda, s, c, dSq, r, tau))
	q.c = q.c.Add(q.c, mulDownXpToNp(mulDown(r.Y, r.Y), term.Y))
	if q.c.Cmp(constants.BigZero) > 0 {
		q.c = sqrt(q.c, big.NewInt(5))
	} else {
		q.c.SetUint64(0)
	}

	if v := q.b.Sub(q.b, q.c); v.Cmp(constants.BigZero) > 0 {
		q.a = mulUpXpToNp(v, new(big.Int).Add(divXp(oneXp, term.Y), constants.BigOne))
	} else {
		q.a = mulUpXpToNp(v, divXp(oneXp, term.X))
	}
	return q.a.Add(q.a, ab.Y)
}

func calcXpXpDivLambdaLambda(x, lambda, s, c, dSq *big.Int, r, tau vector) *big.Int {
	vars := vector{X: mulXp(dSq, dSq), Y: mulUp(r.X, r.X)}

	var q struct{ a, b, c *big.Int }
	term := divXp(mulXp(tau.X, tau.Y), vars.X)
	if term.Cmp(constants.BigZero) > 0 {
		q.a = mulUpXpToNp(mulUp(mulUp(vars.Y, new(big.Int).Mul(s, constants.BigTwo)), c), term.Add(term, big.NewInt(7)))
	} else {
		q.a = mulUpXpToNp(mulDown(mulDown(mulDown(r.Y, r.Y), new(big.Int).Mul(s, constants.BigTwo)), c), term)
	}

	if tau.X.Cmp(constants.BigZero) < 0 {
		q.b = mulUpXpToNp(mulUp(mulUp(r.X, x), new(big.Int).Mul(c, constants.BigTwo)), new(big.Int).Add(divXp(new(big.Int).Neg(tau.X), dSq), big.NewInt(3)))
	} else {
		q.b = mulUpXpToNp(mulDown(mulDown(new(big.Int).Neg(r.Y), x), new(big.Int).Mul(c, constants.BigTwo)), divXp(tau.X, dSq))
	}
	q.a = q.a.Add(q.a, q.b)

	term = new(big.Int).Add(divXp(mulXp(tau.Y, tau.Y), vars.X), big.NewInt(7))
	q.b = mulUpXpToNp(mulUp(mulUp(vars.Y, s), s), term)

	q.c = mulUpXpToNp(mulDown(mulDown(new(big.Int).Neg(r.Y), x), new(big.Int).Mul(s, constants.BigTwo)), divXp(tau.Y, dSq))

	q.b = q.b.Add(q.b, q.c).Add(q.b, mulUp(x, x))
	if q.b.Cmp(constants.BigZero) > 0 {
		q.b = divUpFixed(q.b, lambda)
	} else {
		q.b = divDownFixed(q.b, lambda)
	}
	q.a = q.a.Add(q.a, q.b)
	if q.a.Cmp(constants.BigZero) > 0 {
		q.a = divUpFixed(q.a, lambda)
	} else {
		q.a = divDownFixed(q.a, lambda)
	}

	term = new(big.Int).Add(divXp(mulXp(tau.X, tau.X), vars.X), big.NewInt(7))
	return new(big.Int).Add(mulUpXpToNp(mulUp(mulUp(vars.Y, c), c), term), q.a)
}

func (s *gyroEState) calculateInvariant(balances []*big.Int) (*big.Int, *big.Int) {
	x, y := balances[0], balances[1]
	sum := new(big.Int).Add(x, y)
	if sum.Cmp(maxBalance) > 0 {
		panic("calculateInvariant: max balances")
	}

	chi := s.calcAtAChi(x, y)
	invariant, e := s.calcInvariantSqrt(x, y)
	if invariant.Cmp(constants.BigZero) > 0 {
		e = divUpMag(e.Add(e, constants.BigOne), new(big.Int).Mul(invariant, constants.BigTwo))
	} else {
		if e.Cmp(constants.BigZero) > 0 {
			e = sqrt(e, big.NewInt(5))
		} else {
			e.Set(constants.BigPows[9])
		}
	}
	e = e.Add(e, constants.BigOne).Add(new(big.Int).Quo(mulUp(s.Params.Lambda, sum), oneXp), e).Mul(e, big.NewInt(20))

	denominator := s.calcAChiAChiInXp()
	denominator = divXp(oneXp, denominator.Sub(denominator, oneXp))
	invariant = mulDownXpToNp(invariant.Add(chi, invariant).Sub(invariant, e), denominator)
	e = mulUpXpToNp(e, denominator)

	t := new(big.Int).Mul(s.Params.Lambda, s.Params.Lambda)
	e = e.Add(e, t.Quo(t, constants.BigPows[36]).Mul(mulUpXpToNp(invariant, denominator), t).Mul(t, big.NewInt(40)).Quo(t, oneXp)).Add(e, constants.BigOne)
	if new(big.Int).Add(invariant, e).Cmp(maxInvariant) > 0 {
		panic("calculateInvariant: max invariant")
	}
	return invariant, e
}

func (s *gyroEState) calcAtAChi(x, y *big.Int) *big.Int {
	p := &s.Params
	d := &s.DerivedParams

	dSq := mulXp(d.DSq, d.DSq)
	term := divXp(divDownFixed(new(big.Int).Add(divDownFixed(d.W, p.Lambda), d.Z), p.Lambda), dSq)
	r := mulDownXpToNp(new(big.Int).Sub(mulDown(x, p.C), mulDown(y, p.S)), term)
	term = new(big.Int).Add(mulDown(mulDown(x, p.Lambda), p.S), mulDown(mulDown(y, p.Lambda), p.C))
	r = r.Add(r, mulDownXpToNp(term, divXp(d.U, dSq)))
	term = new(big.Int).Add(mulDown(x, p.S), mulDown(y, p.C))
	r = r.Add(r, mulDownXpToNp(term, divXp(d.V, dSq)))

	return r
}

func (s *gyroEState) calcInvariantSqrt(x, y *big.Int) (r, e *big.Int) {
	r = new(big.Int).Add(s.calcMinAtxAChiySqPlusAtxSq(x, y), s.calc2AtxAtyAChixAChiy(x, y))
	r = r.Add(r, s.calcMinAtyAChixSqPlusAtySq(x, y))
	e = new(big.Int).Add(mulUp(x, x), mulUp(y, y))
	e = e.Quo(e, oneXp)
	if r.Cmp(constants.BigZero) > 0 {
		r = sqrt(r, big.NewInt(5))
	} else {
		r.SetUint64(0)
	}
	return
}

func (s *gyroEState) calcMinAtxAChiySqPlusAtxSq(x, y *big.Int) *big.Int {
	p := &s.Params
	d := &s.DerivedParams

	termNp := new(big.Int).Add(mulUp(mulUp(mulUp(x, x), p.C), p.C), mulUp(mulUp(mulUp(y, y), p.S), p.S))
	termNp = termNp.Sub(termNp, mulDown(mulDown(mulDown(x, y), new(big.Int).Mul(p.C, constants.BigTwo)), p.S))

	termXp := mulXp(d.U, d.U)
	termXp = termXp.Add(termXp, divDownFixed(mulXp(new(big.Int).Mul(d.U, constants.BigTwo), d.V), p.Lambda))
	termXp = termXp.Add(termXp, divDownFixed(divDownFixed(mulXp(d.V, d.V), p.Lambda), p.Lambda))
	termXp = divXp(termXp, mulXp(mulXp(mulXp(d.DSq, d.DSq), d.DSq), d.DSq))
	r := mulDownXpToNp(new(big.Int).Neg(termNp), termXp)

	r = r.Add(r, mulDownXpToNp(divDownFixed(divDownFixed(termNp.Sub(termNp, big.NewInt(9)), p.Lambda), p.Lambda), divXp(oneXp, d.DSq)))
	return r
}

func (s *gyroEState) calc2AtxAtyAChixAChiy(x, y *big.Int) *big.Int {
	p := &s.Params
	d := &s.DerivedParams

	termNp := mulDown(mulDown(new(big.Int).Sub(mulDown(x, x), mulUp(y, y)), new(big.Int).Mul(p.C, constants.BigTwo)), p.S)
	xy := mulDown(y, new(big.Int).Mul(constants.BigTwo, x))
	termNp = termNp.Add(termNp, mulDown(mulDown(xy, p.C), p.C)).Sub(termNp, mulDown(mulDown(xy, p.S), p.S))

	termXp := mulXp(d.Z, d.U)
	termXp = termXp.Add(termXp, divDownFixed(divDownFixed(mulXp(d.W, d.V), p.Lambda), p.Lambda))
	termXp = termXp.Add(termXp, divDownFixed(new(big.Int).Add(mulXp(d.W, d.U), mulXp(d.Z, d.V)), p.Lambda))
	termXp = divXp(termXp, mulXp(mulXp(mulXp(d.DSq, d.DSq), d.DSq), d.DSq))

	return mulDownXpToNp(termNp, termXp)
}

func (s *gyroEState) calcMinAtyAChixSqPlusAtySq(x, y *big.Int) *big.Int {
	p := &s.Params
	d := &s.DerivedParams

	termNp := new(big.Int).Add(mulUp(mulUp(mulUp(x, x), p.S), p.S), mulUp(mulUp(mulUp(y, y), p.C), p.C))
	termNp = termNp.Add(termNp, mulUp(mulUp(mulUp(x, y), new(big.Int).Mul(p.S, constants.BigTwo)), p.C))

	termXp := mulXp(d.Z, d.Z)
	termXp = termXp.Add(termXp, divDownFixed(divDownFixed(mulXp(d.W, d.W), p.Lambda), p.Lambda))
	termXp = termXp.Add(termXp, divDownFixed(mulXp(new(big.Int).Mul(constants.BigTwo, d.Z), d.W), p.Lambda))
	termXp = divXp(termXp, mulXp(mulXp(mulXp(d.DSq, d.DSq), d.DSq), d.DSq))
	r := mulDownXpToNp(new(big.Int).Neg(termNp), termXp)

	r = r.Add(r, mulDownXpToNp(termNp.Sub(termNp, big.NewInt(9)), divXp(oneXp, d.DSq)))
	return r
}

func (s *gyroEState) calcAChiAChiInXp() *big.Int {
	p := &s.Params
	d := &s.DerivedParams

	dsq := mulXp(mulXp(d.DSq, d.DSq), d.DSq)
	r := divXp(mulXp(mulUp(p.Lambda, new(big.Int).Mul(constants.BigTwo, d.U)), d.V), dsq)
	u := new(big.Int).Add(d.U, constants.BigOne)
	r = r.Add(r, mulUp(mulUp(divXp(mulXp(u, u), dsq), p.Lambda), p.Lambda))
	r = r.Add(r, divXp(mulXp(d.V, d.V), dsq))

	term := new(big.Int).Add(divUpMag(d.W, p.Lambda), d.Z)
	return r.Add(r, divXp(mulXp(term, term), dsq))
}
