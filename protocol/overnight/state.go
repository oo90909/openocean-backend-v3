package overnight

import (
	"math/big"

	"backend.v3/abis/generated/overnight"
	"backend.v3/constants"
)

type overnightState struct {
	Paused               bool     `json:"pd"`
	BuyFee               *big.Int `json:"bf"`
	RedeemFee            *big.Int `json:"rf"`
	BuyFeeDenominator    *big.Int `json:"bfd"`
	RedeemFeeDenominator *big.Int `json:"rfd"`
	UsdcDecimals         uint8    `json:"ad"`
	UsdDecimals          uint8    `json:"bd"`
}

func (s *overnightState) compute(input *big.Int, toMint bool) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	if toMint {
		return s.mint(input)
	}
	return s.redeem(input)
}

func (s *overnightState) mint(input *big.Int) (output *big.Int) {
	usdPlusAmount := s.assetToRebase(input)
	if usdPlusAmount.Cmp(big.NewInt(0)) <= 0 {
		return big.NewInt(0)
	}

	buyAmount := s.takeFee(usdPlusAmount, true)
	return buyAmount
}

func (s *overnightState) redeem(input *big.Int) (output *big.Int) {
	usdPlusAmount := s.rebaseToAsset(input)
	if usdPlusAmount.Cmp(big.NewInt(0)) <= 0 {
		return big.NewInt(0)
	}

	buyAmount := s.takeFee(usdPlusAmount, false)
	return buyAmount
}

func (s *overnightState) assetToRebase(amount *big.Int) (output *big.Int) {
	if s.UsdcDecimals > s.UsdDecimals {
		return new(big.Int).Div(amount, constants.BigPows[s.UsdcDecimals-s.UsdDecimals])
	}
	return new(big.Int).Mul(amount, constants.BigPows[s.UsdDecimals-s.UsdcDecimals])
}

func (s *overnightState) rebaseToAsset(amount *big.Int) (output *big.Int) {
	if s.UsdDecimals > s.UsdcDecimals {
		return new(big.Int).Mul(amount, constants.BigPows[s.UsdDecimals-s.UsdcDecimals])
	}
	return new(big.Int).Div(amount, constants.BigPows[s.UsdcDecimals-s.UsdDecimals])
}

func (s *overnightState) takeFee(amount *big.Int, isBuy bool) (output *big.Int) {
	var fee, feeDenominator *big.Int
	if isBuy {
		fee = s.BuyFee
		feeDenominator = s.BuyFeeDenominator
	} else {
		fee = s.RedeemFee
		feeDenominator = s.RedeemFeeDenominator
	}
	feeAmount := new(big.Int).Div(new(big.Int).Mul(amount, fee), feeDenominator)
	return new(big.Int).Sub(amount, feeAmount)
}

// event handlers
func (s *overnightState) onPaused() (*overnightState, error) {
	return &overnightState{
		Paused:               true,
		BuyFee:               s.BuyFee,
		RedeemFee:            s.RedeemFee,
		BuyFeeDenominator:    s.BuyFeeDenominator,
		RedeemFeeDenominator: s.RedeemFeeDenominator,
		UsdcDecimals:         s.UsdcDecimals,
		UsdDecimals:          s.UsdDecimals,
	}, nil
}

func (s *overnightState) onUnpaused() (*overnightState, error) {
	return &overnightState{
		Paused:               false,
		BuyFee:               s.BuyFee,
		RedeemFee:            s.RedeemFee,
		BuyFeeDenominator:    s.BuyFeeDenominator,
		RedeemFeeDenominator: s.RedeemFeeDenominator,
		UsdcDecimals:         s.UsdcDecimals,
		UsdDecimals:          s.UsdDecimals,
	}, nil
}

func (s *overnightState) onBuyFeeUpdated(event *overnight.OvernightExchangeBuyFeeUpdated) (*overnightState, error) {
	return &overnightState{
		Paused:               s.Paused,
		BuyFee:               event.Fee,
		RedeemFee:            s.RedeemFee,
		BuyFeeDenominator:    event.FeeDenominator,
		RedeemFeeDenominator: s.RedeemFeeDenominator,
		UsdcDecimals:         s.UsdcDecimals,
		UsdDecimals:          s.UsdDecimals,
	}, nil
}

func (s *overnightState) onRedeemFeeUpdated(event *overnight.OvernightExchangeRedeemFeeUpdated) (*overnightState, error) {
	return &overnightState{
		Paused:               s.Paused,
		BuyFee:               s.BuyFee,
		RedeemFee:            event.Fee,
		BuyFeeDenominator:    s.BuyFeeDenominator,
		RedeemFeeDenominator: event.FeeDenominator,
		UsdcDecimals:         s.UsdcDecimals,
		UsdDecimals:          s.UsdDecimals,
	}, nil
}
