package wombat

import (
	"math/big"

	"backend.v3/abis/generated/wombat"
	"backend.v3/constants"
)

type vooiAssetState struct {
	Decimals  uint8    `json:"decimals"`
	Cash      *big.Int `json:"cash"`
	Liability *big.Int `json:"liability"`
	MaxSupply *big.Int `json:"supply"`
	Active    bool     `json:"act"`
}

func (s *vooiAssetState) toWad(amount *big.Int) *big.Int {
	if s.Decimals <= 18 {
		return new(big.Int).Mul(amount, constants.BigPows[18-s.Decimals])
	} else {
		return new(big.Int).Div(amount, constants.BigPows[s.Decimals-18])
	}
}

func (s *vooiAssetState) fromWad(amount *big.Int) *big.Int {
	if s.Decimals < 18 {
		return new(big.Int).Div(amount, constants.BigPows[18-s.Decimals])
	} else {
		return new(big.Int).Mul(amount, constants.BigPows[s.Decimals-18])
	}
}

type vooiState struct {
	Paused bool              `json:"paused"`
	Amp    *big.Int          `json:"amp"`
	LpFee  *big.Int          `json:"fee"`
	Assets []*vooiAssetState `json:"assets"`
}

func (s *vooiState) compute(i, j int, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	from := s.Assets[i]
	to := s.Assets[j]
	if !from.Active || !to.Active || from.Decimals == 0 || to.Decimals == 0 {
		return constants.BigZero
	}

	fromAmount := from.toWad(input)
	if new(big.Int).Add(from.Cash, fromAmount).Cmp(from.MaxSupply) > 0 {
		return constants.BigZero
	}

	output = quote(from.Cash, to.Cash, from.Liability, to.Liability, fromAmount, s.Amp)
	if to.Cash.Cmp(output) < 0 {
		return constants.BigZero
	}
	if wdiv(new(big.Int).Sub(to.Cash, output), to.Liability).Cmp(new(big.Int).Div(wad, big.NewInt(100))) < 0 {
		return constants.BigZero
	}
	fee := wmul(output, s.LpFee)
	return to.fromWad(new(big.Int).Sub(output, fee))
}

func (s *vooiState) onFillPool(i int, event *wombat.VooiPoolFillPool) (*vooiState, error) {
	assets := make([]*vooiAssetState, 0, len(s.Assets))
	for j, asset := range s.Assets {
		if i == j {
			assets = append(assets, &vooiAssetState{
				Decimals:  asset.Decimals,
				Cash:      new(big.Int).Add(asset.Cash, event.Amount),
				Liability: asset.Liability,
				MaxSupply: asset.MaxSupply,
				Active:    asset.Active,
			})
		} else {
			assets = append(assets, asset)
		}
	}
	return &vooiState{
		Paused: s.Paused,
		Amp:    s.Amp,
		LpFee:  s.LpFee,
		Assets: assets,
	}, nil
}

func (s *vooiState) onDeposit(i int, event *wombat.VooiPoolDeposit) (*vooiState, error) {
	asset := s.Assets[i]
	amount := asset.toWad(event.Amount)
	liability := exactDepositLiquidityInEquilImpl(amount, asset.Cash, asset.Liability, s.Amp)
	if liability.Cmp(amount) < 0 {
		liability = amount
	}
	assets := make([]*vooiAssetState, 0, len(s.Assets))
	for j := range s.Assets {
		if i == j {
			assets = append(assets, &vooiAssetState{
				Decimals:  asset.Decimals,
				Cash:      new(big.Int).Add(asset.Cash, amount),
				Liability: new(big.Int).Add(asset.Liability, liability),
				MaxSupply: asset.MaxSupply,
				Active:    asset.Active,
			})
		} else {
			assets = append(assets, s.Assets[j])
		}
	}
	return &vooiState{
		Paused: s.Paused,
		Amp:    s.Amp,
		LpFee:  s.LpFee,
		Assets: assets,
	}, nil
}

func (s *vooiState) onSwap(i, j int, event *wombat.VooiPoolSwap) (*vooiState, error) {
	from := s.Assets[i]
	to := s.Assets[j]

	fromAmount := from.toWad(event.FromAmount)
	toAmount := quote(from.Cash, to.Cash, from.Liability, to.Liability, fromAmount, s.Amp)

	assets := make([]*vooiAssetState, 0, len(s.Assets))
	for k, asset := range s.Assets {
		if k == i {
			assets = append(assets, &vooiAssetState{
				Decimals:  asset.Decimals,
				Cash:      new(big.Int).Add(asset.Cash, fromAmount),
				Liability: asset.Liability,
				MaxSupply: asset.MaxSupply,
				Active:    asset.Active,
			})
		} else if k == j {
			assets = append(assets, &vooiAssetState{
				Decimals:  asset.Decimals,
				Cash:      new(big.Int).Sub(asset.Cash, toAmount),
				Liability: asset.Liability,
				MaxSupply: asset.MaxSupply,
				Active:    asset.Active,
			})
		} else {
			assets = append(assets, s.Assets[j])
		}
	}
	return &vooiState{
		Paused: s.Paused,
		Amp:    s.Amp,
		LpFee:  s.LpFee,
		Assets: assets,
	}, nil
}
