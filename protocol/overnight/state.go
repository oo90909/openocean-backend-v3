package overnight

import (
	"math/big"

	"backend.v3/abis/generated/overnight"
	"backend.v3/constants"
)

type overnightState struct {
	Pd  bool     `json:"paused"`
	BF  *big.Int `json:"buyFee"`
	RF  *big.Int `json:"redeemFee"`
	BFD *big.Int `json:"buyFeeDenominator"`
	RFD *big.Int `json:"redeemFeeDenominator"`
	AD  uint8    `json:"usdc decimals"`
	BD  uint8    `json:"usd decimals"`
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
	if s.AD > s.BD {
		return new(big.Int).Div(amount, constants.BigPows[s.AD-s.BD])
	}
	return new(big.Int).Mul(amount, constants.BigPows[s.BD-s.AD])
}

func (s *overnightState) rebaseToAsset(amount *big.Int) (output *big.Int) {
	if s.BD > s.AD {
		return new(big.Int).Mul(amount, constants.BigPows[s.BD-s.AD])
	}
	return new(big.Int).Div(amount, constants.BigPows[s.AD-s.BD])
}

func (s *overnightState) takeFee(amount *big.Int, isBuy bool) (output *big.Int) {
	var fee, feeDenominator *big.Int
	if isBuy {
		fee = s.BF
		feeDenominator = s.BFD
	} else {
		fee = s.RF
		feeDenominator = s.RFD
	}
	feeAmount := new(big.Int).Div(new(big.Int).Mul(amount, fee), feeDenominator)
	return new(big.Int).Sub(amount, feeAmount)
}

// event handlers
func (s *overnightState) onPaused() (*overnightState, error) {
	return &overnightState{
		Pd:  true,
		BF:  s.BF,
		RF:  s.RF,
		BFD: s.BFD,
		RFD: s.RFD,
		AD:  s.AD,
		BD:  s.BD,
	}, nil
}

func (s *overnightState) onUnpaused() (*overnightState, error) {
	return &overnightState{
		Pd:  false,
		BF:  s.BF,
		RF:  s.RF,
		BFD: s.BFD,
		RFD: s.RFD,
		AD:  s.AD,
		BD:  s.BD,
	}, nil
}

func (s *overnightState) onBuyFeeUpdated(event *overnight.OvernightExchangeBuyFeeUpdated) (*overnightState, error) {
	return &overnightState{
		Pd:  s.Pd,
		BF:  event.Fee,
		RF:  s.RF,
		BFD: event.FeeDenominator,
		RFD: s.RFD,
		AD:  s.AD,
		BD:  s.BD,
	}, nil
}

func (s *overnightState) onRedeemFeeUpdated(event *overnight.OvernightExchangeRedeemFeeUpdated) (*overnightState, error) {
	return &overnightState{
		Pd:  s.Pd,
		BF:  s.BF,
		RF:  event.Fee,
		BFD: s.BFD,
		RFD: event.FeeDenominator,
		AD:  s.AD,
		BD:  s.BD,
	}, nil
}
