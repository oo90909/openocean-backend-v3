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
	Dynamic       bool                `json:"dyn"`
	Paused        bool                `json:"paused"`
	Amp           *big.Int            `json:"amp"`
	HaircutRate   *big.Int            `json:"haircut"`
	Assets        []*wombatAssetState `json:"assets"`
	EndCovRatio   *big.Int            `json:"endCov"`
	StartCovRatio *big.Int            `json:"startCov"`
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
	output = output.Sub(output, haircut)
	// super  HighCovRatioFeePoolV2, V3
	output = s.HighCovRatioFeePool(fromCash, fromLiability, fromAmount, output, haircut)

	return to.fromWad(output)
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

func (s *wombatState) HighCovRatioFeePool(fromCash, fromLiability, fromAmount, output, haircut *big.Int) *big.Int {
	f := new(big.Int).Add(fromCash, fromAmount)
	finalFromAssetCovRatio := wdiv(f, fromLiability)
	if finalFromAssetCovRatio.Cmp(s.StartCovRatio) > 0 {
		highCovRatioFee := wmul(s.highCovRatioFee(
			wdiv(fromCash, fromLiability),
			finalFromAssetCovRatio,
		), output)
		output = output.Sub(output, highCovRatioFee)
	}
	return output
}

func (s *wombatState) highCovRatioFee(initCovRatio, finalCovRatio *big.Int) *big.Int {
	if finalCovRatio.Cmp(s.EndCovRatio) > 0 {
		return nil //revert
	} else if finalCovRatio.Cmp(s.StartCovRatio) <= 0 || finalCovRatio.Cmp(initCovRatio) <= 0 {
		return constants.BigZero
	}
	var a *big.Int

	if initCovRatio.Cmp(s.StartCovRatio) > 0 {
		covRatio := new(big.Int).Sub(initCovRatio, s.StartCovRatio)
		a = covRatio.Mul(covRatio, covRatio)
	} else {
		a = constants.BigZero
	}
	nowCovRatio := new(big.Int).Sub(finalCovRatio, s.StartCovRatio)
	b := nowCovRatio.Mul(nowCovRatio, nowCovRatio)
	b = b.Sub(b, a)
	fi := new(big.Int).Sub(finalCovRatio, initCovRatio)
	es := new(big.Int).Sub(s.EndCovRatio, s.StartCovRatio)
	fee := wdiv(b.Quo(b, fi).Quo(b, constants.BigTwo), es)
	return fee
}

func wmul(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	r = r.Add(r, new(big.Int).Quo(wad, big.NewInt(2)))
	return r.Quo(r, wad)
}

func wdiv(x, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, wad)
	r = r.Add(r, new(big.Int).Quo(y, big.NewInt(2)))
	return r.Quo(r, y)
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
	zero := new(big.Int)
	two := big.NewInt(2)
	three := big.NewInt(3)
	if y.Cmp(three) > 0 {
		z := new(big.Int)
		if guess.Cmp(zero) > 0 && guess.Cmp(y) <= 0 {
			z.Set(guess)
		} else if guess.Cmp(zero) < 0 && neg.Cmp(y) <= 0 {
			z.Set(neg)
		} else {
			z.Set(y)
		}
		x := new(big.Int).Quo(y, z)
		x = x.Add(x, z).Quo(x, two)
		for x.Cmp(z) != 0 {
			z.Set(x)
			x = x.Add(new(big.Int).Quo(y, x), x).Quo(x, two)
		}
		return z
	} else if y.Cmp(zero) != 0 {
		return big.NewInt(1)
	}
	return zero
}

func solveQuad(b, c *big.Int) *big.Int {
	// (((b * b) + (c * 4 * WAD)).sqrt(b) - b) / 2
	x := new(big.Int).Mul(b, b)
	y := big.NewInt(4)
	y = y.Mul(c, y).Mul(y, wad)
	r := sqrt(y.Add(x, y), b)
	return r.Sub(r, b).Quo(r, big.NewInt(2))
}

func exactDepositLiquidityInEquilImpl(delta, cash, liability, amp *big.Int) *big.Int {
	r := new(big.Int)
	if liability.Cmp(constants.BigZero) == 0 {
		return r.Set(delta)
	}

	// int256 r_i = A_i.wdiv(L_i);
	// int256 k = D_i + A_i;
	// int256 b = k.wmul(WAD_I - A) + 2 * A.wmul(L_i);
	// int256 c = k.wmul(A_i - (A * L_i) / r_i) - k.wmul(k) + A.wmul(L_i).wmul(L_i);
	// int256 l = b * b - 4 * A * c;
	// return (-b + l.sqrt(b)).wdiv(A) / 2;

	ri := wdiv(cash, liability)
	k := new(big.Int).Add(delta, cash)
	b := new(big.Int).Add(wmul(k, new(big.Int).Sub(constants.BigPows[18], amp)), new(big.Int).Mul(constants.BigTwo, wmul(liability, amp)))
	c := new(big.Int).Mul(amp, liability)
	c = wmul(k, c.Quo(c, ri).Sub(cash, c))
	c = c.Sub(c, wmul(k, k)).Add(c, wmul(wmul(amp, liability), liability))
	l := new(big.Int).Mul(b, b)
	l = l.Sub(l, new(big.Int).Mul(new(big.Int).Mul(big.NewInt(4), amp), c))
	r = wdiv(r.Neg(b).Add(r, sqrt(l, b)), amp)
	return r.Quo(r, constants.BigTwo)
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

func (s *wombatState) onFillPool(i int, event *wombat.WombatPoolFillPool) (*wombatState, error) {
	assets := make([]*wombatAssetState, 0, len(s.Assets))
	for j, asset := range s.Assets {
		if i == j {
			assets = append(assets, &wombatAssetState{
				Decimals:      asset.Decimals,
				Cash:          new(big.Int).Add(asset.Cash, event.Amount),
				Liability:     asset.Liability,
				RelativePrice: asset.RelativePrice,
			})
		} else {
			assets = append(assets, asset)
		}
	}
	return &wombatState{
		Dynamic:     s.Dynamic,
		Paused:      s.Paused,
		Amp:         s.Amp,
		HaircutRate: s.HaircutRate,
		EndCovRatio: s.EndCovRatio,
		Assets:      assets,
	}, nil
}

func (s *wombatState) onDeposit(i int, event *wombat.WombatPoolDeposit) (*wombatState, error) {
	asset := s.Assets[i]
	amount := asset.toWad(event.Amount)
	liability := exactDepositLiquidityInEquilImpl(amount, asset.Cash, asset.Liability, s.Amp)
	if liability.Cmp(amount) < 0 {
		liability = amount
	}
	assets := make([]*wombatAssetState, 0, len(s.Assets))
	for j := range s.Assets {
		if i == j {
			assets = append(assets, &wombatAssetState{
				Decimals:      asset.Decimals,
				Cash:          new(big.Int).Add(asset.Cash, amount),
				Liability:     new(big.Int).Add(asset.Liability, liability),
				RelativePrice: asset.RelativePrice,
			})
		} else {
			assets = append(assets, s.Assets[j])
		}
	}
	return &wombatState{
		Dynamic:     s.Dynamic,
		Paused:      s.Paused,
		Amp:         s.Amp,
		HaircutRate: s.HaircutRate,
		EndCovRatio: s.EndCovRatio,
		Assets:      assets,
	}, nil
}

func (s *wombatState) onSwap(i, j int, event *wombat.WombatPoolSwap) (*wombatState, error) {
	from := s.Assets[i]
	to := s.Assets[j]

	fromCash := new(big.Int).Set(from.Cash)
	fromLiability := new(big.Int).Set(from.Liability)
	fromAmount := from.toWad(event.FromAmount)
	if s.Dynamic {
		scale := new(big.Int).Mul(wad, from.RelativePrice)
		scale = scale.Div(scale, to.RelativePrice)
		if scale.Cmp(wad) != 0 {
			fromCash = fromCash.Mul(fromCash, scale).Div(fromCash, wad)
			fromLiability = fromLiability.Mul(fromLiability, scale).Div(fromLiability, wad)
			fromAmount = fromAmount.Mul(fromAmount, scale).Div(fromAmount, wad)
		}
	}
	toAmount := quote(fromCash, to.Cash, fromLiability, to.Liability, fromAmount, s.Amp)

	assets := make([]*wombatAssetState, 0, len(s.Assets))
	for k, asset := range s.Assets {
		if k == i {
			assets = append(assets, &wombatAssetState{
				Decimals:      asset.Decimals,
				Cash:          new(big.Int).Add(asset.Cash, fromAmount),
				Liability:     asset.Liability,
				RelativePrice: asset.RelativePrice,
			})
		} else if k == j {
			assets = append(assets, &wombatAssetState{
				Decimals:      asset.Decimals,
				Cash:          new(big.Int).Sub(asset.Cash, toAmount),
				Liability:     asset.Liability,
				RelativePrice: asset.RelativePrice,
			})
		} else {
			assets = append(assets, asset)
		}
	}
	return &wombatState{
		Dynamic:     s.Dynamic,
		Paused:      s.Paused,
		Amp:         s.Amp,
		HaircutRate: s.HaircutRate,
		EndCovRatio: s.EndCovRatio,
		Assets:      assets,
	}, nil
}
