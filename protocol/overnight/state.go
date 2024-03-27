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
	AssetDecimals        uint8    `json:"ad"`
	RebaseDecimals       uint8    `json:"rd"`
}

func (s *overnightState) compute(input *big.Int, mint bool) *big.Int {
	if mint {
		return s.mint(input)
	}
	return s.redeem(input)
}

func (s *overnightState) mint(input *big.Int) *big.Int {
	rebaseAmount := s.assetToRebase(input)
	if rebaseAmount.Cmp(constants.BigZero) <= 0 {
		return constants.BigZero
	}
	return s.takeFee(rebaseAmount, true)
}

func (s *overnightState) redeem(input *big.Int) *big.Int {
	assetAmount := s.rebaseToAsset(input)
	if assetAmount.Cmp(big.NewInt(0)) <= 0 {
		return big.NewInt(0)
	}
	return s.takeFee(assetAmount, false)
}

func (s *overnightState) assetToRebase(amount *big.Int) *big.Int {
	if s.AssetDecimals > s.RebaseDecimals {
		return new(big.Int).Div(amount, constants.BigPows[s.AssetDecimals-s.RebaseDecimals])
	}
	return new(big.Int).Mul(amount, constants.BigPows[s.RebaseDecimals-s.AssetDecimals])
}

func (s *overnightState) rebaseToAsset(amount *big.Int) *big.Int {
	if s.AssetDecimals > s.RebaseDecimals {
		return new(big.Int).Mul(amount, constants.BigPows[s.AssetDecimals-s.RebaseDecimals])
	}
	return new(big.Int).Div(amount, constants.BigPows[s.RebaseDecimals-s.AssetDecimals])
}

func (s *overnightState) takeFee(amount *big.Int, isBuy bool) *big.Int {
	var fee, feeDenominator *big.Int
	if isBuy {
		fee = new(big.Int).Set(s.BuyFee)
		feeDenominator = s.BuyFeeDenominator
	} else {
		fee = new(big.Int).Set(s.RedeemFee)
		feeDenominator = s.RedeemFeeDenominator
	}
	return fee.Mul(amount, fee).Div(fee, feeDenominator).Sub(amount, fee)
}

// event handlers
func (s *overnightState) onPaused() (*overnightState, error) {
	return &overnightState{
		Paused:               true,
		BuyFee:               s.BuyFee,
		RedeemFee:            s.RedeemFee,
		BuyFeeDenominator:    s.BuyFeeDenominator,
		RedeemFeeDenominator: s.RedeemFeeDenominator,
		AssetDecimals:        s.AssetDecimals,
		RebaseDecimals:       s.RebaseDecimals,
	}, nil
}

func (s *overnightState) onUnpaused() (*overnightState, error) {
	return &overnightState{
		Paused:               false,
		BuyFee:               s.BuyFee,
		RedeemFee:            s.RedeemFee,
		BuyFeeDenominator:    s.BuyFeeDenominator,
		RedeemFeeDenominator: s.RedeemFeeDenominator,
		AssetDecimals:        s.AssetDecimals,
		RebaseDecimals:       s.RebaseDecimals,
	}, nil
}

func (s *overnightState) onBuyFeeUpdated(event *overnight.OvernightExchangeBuyFeeUpdated) (*overnightState, error) {
	return &overnightState{
		Paused:               s.Paused,
		BuyFee:               event.Fee,
		RedeemFee:            s.RedeemFee,
		BuyFeeDenominator:    event.FeeDenominator,
		RedeemFeeDenominator: s.RedeemFeeDenominator,
		AssetDecimals:        s.AssetDecimals,
		RebaseDecimals:       s.RebaseDecimals,
	}, nil
}

func (s *overnightState) onRedeemFeeUpdated(event *overnight.OvernightExchangeRedeemFeeUpdated) (*overnightState, error) {
	return &overnightState{
		Paused:               s.Paused,
		BuyFee:               s.BuyFee,
		RedeemFee:            event.Fee,
		BuyFeeDenominator:    s.BuyFeeDenominator,
		RedeemFeeDenominator: event.FeeDenominator,
		AssetDecimals:        s.AssetDecimals,
		RebaseDecimals:       s.RebaseDecimals,
	}, nil
}
