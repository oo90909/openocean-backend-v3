package wombat

import (
	"math/big"

	"backend.v3/abis/generated/wombat"
	"backend.v3/constants"
)

var wad = constants.BigPows[18]

type wombatAssetState struct {
	Decimals      uint8    `json:"decimals"`
	Cash          *big.Int `json:"cash"`
	Liability     *big.Int `json:"liability"`
	RelativePrice *big.Int `json:"relPrice"`
}

func (s *wombatAssetState) toWad(amount *big.Int) *big.Int {
	if s.Decimals <= 18 {
		return new(big.Int).Mul(amount, constants.BigPows[18-s.Decimals])
	} else {
		return new(big.Int).Div(amount, constants.BigPows[s.Decimals-18])
	}
}

func (s *wombatAssetState) fromWad(amount *big.Int) *big.Int {
	if s.Decimals < 18 {
		return new(big.Int).Div(amount, constants.BigPows[18-s.Decimals])
	} else {
		return new(big.Int).Mul(amount, constants.BigPows[s.Decimals-18])
	}
}

type wombatState struct {
	Dynamic     bool                `json:"dyn"`
	Paused      bool                `json:"paused"`
	Amp         *big.Int            `json:"amp"`
	HaircutRate *big.Int            `json:"haircut"`
	Assets      []*wombatAssetState `json:"assets"`
	EndCovRatio *big.Int            `json:"endCov"`
}

func (s *wombatState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	from := s.Assets[i]
	to := s.Assets[j]
	if from.Decimals == 0 || to.Decimals == 0 {
		return constants.BigZero
	}

	fromCash := new(big.Int).Set(from.Cash)
	fromLiability := new(big.Int).Set(from.Liability)
	fromAmount := from.toWad(input)
	if s.Dynamic {
		scale := new(big.Int).Mul(wad, from.RelativePrice)
		scale = scale.Div(scale, to.RelativePrice)
		if scale.Cmp(wad) != 0 {
			fromCash = fromCash.Mul(fromCash, scale).Div(fromCash, wad)
			fromLiability = fromLiability.Mul(fromLiability, scale).Div(fromLiability, wad)
			fromAmount = fromAmount.Mul(fromAmount, scale).Div(fromAmount, wad)
		}
	}
	// check cov ratio
	if wdiv(new(big.Int).Add(fromCash, fromAmount), fromLiability).Cmp(s.EndCovRatio) > 0 {
		return constants.BigZero
	}
	toCash := to.Cash
	toLiability := to.Liability

	if fromLiability.Cmp(constants.BigZero) == 0 || toLiability.Cmp(constants.BigZero) == 0 {
		return constants.BigZero
	}
	output = quote(fromCash, toCash, fromLiability, toLiability, fromAmount, s.Amp)
	if toCash.Cmp(output) < 0 {
		return constants.BigZero
	}
	haircut := wmul(output, s.HaircutRate)
	return to.fromWad(new(big.Int).Sub(output, haircut))
}

func quote(cx, cy, lx, ly, dx, a *big.Int) *big.Int {
	x := new(big.Int).Mul(lx, lx)
	x = x.Div(x, cx)
	y := new(big.Int).Mul(ly, ly)
	y = y.Div(y, cy)
	d := wmul(a, x.Add(x, y))
	d = d.Sub(cy, d).Add(cx, d)
	rx := wdiv(new(big.Int).Add(cx, dx), lx)
	b := rx.Sub(rx, wdiv(a, rx)).Mul(lx, rx).Div(rx, ly).Sub(rx, wdiv(d, ly))
	ry := solveQuad(b, a)
	dy := new(big.Int).Sub(wmul(ly, ry), cy)
	return dy.Abs(dy)
}

func wmul(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	r = r.Add(r, new(big.Int).Div(wad, big.NewInt(2)))
	return r.Div(r, wad)
}

func wdiv(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, wad)
	r = r.Add(r, new(big.Int).Div(y, big.NewInt(2)))
	return r.Div(r, y)
}

func sqrt(y, guess *big.Int) *big.Int {
	// if (y > 3) {
	//     if (guess > 0 && guess <= y) {
	//         z = guess;
	//     } else if (guess < 0 && -guess <= y) {
	//         z = -guess;
	//     } else {
	//         z = y;
	//     }
	//     int256 x = (y / z + z) / 2;
	//     while (x != z) {
	//         z = x;
	//         x = (y / x + x) / 2;
	//     }
	// } else if (y != 0) {
	//     z = 1;
	// }
	neg := new(big.Int).Neg(guess)
	zero := constants.BigZero
	two := big.NewInt(2)
	three := big.NewInt(3)
	if y.Cmp(three) > 0 {
		z := zero
		if guess.Cmp(zero) > 0 && guess.Cmp(y) <= 0 {
			z = guess
		} else if guess.Cmp(zero) < 0 && neg.Cmp(y) <= 0 {
			z = neg
		} else {
			z = y
		}
		x := new(big.Int).Div(y, z)
		x = x.Add(x, z).Div(x, two)
		for x.Cmp(z) != 0 {
			z = new(big.Int).Set(x)
			x = x.Add(new(big.Int).Div(y, x), x).Div(x, two)
		}
		return z
	} else if y.Cmp(zero) != 0 {
		return constants.BigOne
	}
	return zero
}

func solveQuad(b, c *big.Int) *big.Int {
	// (((b * b) + (c * 4 * WAD)).sqrt(b) - b) / 2
	x := new(big.Int).Mul(b, b)
	y := big.NewInt(4)
	y = y.Mul(c, y).Mul(y, wad)
	r := sqrt(y.Add(x, y), b)
	return r.Sub(r, b).Div(r, big.NewInt(2))
}

// event handlers
func (s *wombatState) onPaused() (*wombatState, error) {
	return &wombatState{
		Dynamic:     s.Dynamic,
		Paused:      true,
		Amp:         s.Amp,
		HaircutRate: s.HaircutRate,
		EndCovRatio: s.EndCovRatio,
		Assets:      s.Assets,
	}, nil
}

func (s *wombatState) onUnpaused() (*wombatState, error) {
	return &wombatState{
		Dynamic:     s.Dynamic,
		Paused:      false,
		Amp:         s.Amp,
		HaircutRate: s.HaircutRate,
		EndCovRatio: s.EndCovRatio,
		Assets:      s.Assets,
	}, nil
}

func (s *wombatState) onSetAmpFactor(event *wombat.WombatPoolSetAmpFactor) (*wombatState, error) {
	return &wombatState{
		Dynamic:     s.Dynamic,
		Paused:      s.Paused,
		Amp:         event.Value,
		HaircutRate: s.HaircutRate,
		EndCovRatio: s.EndCovRatio,
		Assets:      s.Assets,
	}, nil
}

func (s *wombatState) onSetHaircutRate(event *wombat.WombatPoolSetHaircutRate) (*wombatState, error) {
	return &wombatState{
		Dynamic:     s.Dynamic,
		Paused:      s.Paused,
		Amp:         s.Amp,
		HaircutRate: event.Value,
		EndCovRatio: s.EndCovRatio,
		Assets:      s.Assets,
	}, nil
}
