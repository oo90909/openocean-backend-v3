package overnight

import (
	"math/big"

	"backend.v3/abis/generated/overnight"
	"backend.v3/constants"
	"backend.v3/token"
)

type overnightState struct {
	Paused               bool     `json:"paused"`
	BuyFee               *big.Int `json:"buyFee"`
	RedeemFee            *big.Int `json:"redeemFee"`
	BuyFeeDenominator    *big.Int `json:"buyFeeDenominator"`
	RedeemFeeDenominator *big.Int `json:"redeemFeeDenominator"`
}

func (s *overnightState) compute(from token.Token, to token.Token, input *big.Int, toMint bool) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	if toMint {
		return s.mint(from, to, input)
	}
	return s.redeem(from, to, input)
}

func (s *overnightState) mint(from token.Token, to token.Token, input *big.Int) (output *big.Int) {
	usdPlusAmount := s.assetToRebase(input, from.Decimals(), to.Decimals())
	if usdPlusAmount.Cmp(big.NewInt(0)) <= 0 {
		return big.NewInt(0)
	}

	buyAmount := s.takeFee(usdPlusAmount, true)
	return buyAmount
}

func (s *overnightState) redeem(from token.Token, to token.Token, input *big.Int) (output *big.Int) {
	usdPlusAmount := s.rebaseToAsset(input, from.Decimals(), to.Decimals())
	if usdPlusAmount.Cmp(big.NewInt(0)) <= 0 {
		return big.NewInt(0)
	}

	buyAmount := s.takeFee(usdPlusAmount, true)
	return buyAmount
}

func (s *overnightState) assetToRebase(amount *big.Int, assetDecimals uint8, usdPlusDecimals uint8) (output *big.Int) {
	if assetDecimals > usdPlusDecimals {
		return new(big.Int).Div(amount, constants.BigPows[assetDecimals-usdPlusDecimals])
	}
	return new(big.Int).Mul(amount, constants.BigPows[usdPlusDecimals-assetDecimals])
}

func (s *overnightState) rebaseToAsset(amount *big.Int, assetDecimals uint8, usdPlusDecimals uint8) (output *big.Int) {
	if assetDecimals > usdPlusDecimals {
		return new(big.Int).Mul(amount, constants.BigPows[assetDecimals-usdPlusDecimals])
	}
	return new(big.Int).Div(amount, constants.BigPows[usdPlusDecimals-assetDecimals])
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
	}, nil
}

func (s *overnightState) onUnpaused() (*overnightState, error) {
	return &overnightState{
		Paused:               false,
		BuyFee:               s.BuyFee,
		RedeemFee:            s.RedeemFee,
		BuyFeeDenominator:    s.BuyFeeDenominator,
		RedeemFeeDenominator: s.RedeemFeeDenominator,
	}, nil
}

func (s *overnightState) onBuyFeeUpdated(event *overnight.OvernightExchangeBuyFeeUpdated) (*overnightState, error) {
	return &overnightState{
		Paused:               s.Paused,
		BuyFee:               event.Fee,
		RedeemFee:            s.RedeemFee,
		BuyFeeDenominator:    event.FeeDenominator,
		RedeemFeeDenominator: s.RedeemFeeDenominator,
	}, nil
}

func (s *overnightState) onRedeemFeeUpdated(event *overnight.OvernightExchangeRedeemFeeUpdated) (*overnightState, error) {
	return &overnightState{
		Paused:               s.Paused,
		BuyFee:               s.BuyFee,
		RedeemFee:            event.Fee,
		BuyFeeDenominator:    s.BuyFeeDenominator,
		RedeemFeeDenominator: event.FeeDenominator,
	}, nil
}
