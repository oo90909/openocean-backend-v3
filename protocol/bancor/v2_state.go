package bancor

import (
	"math/big"

	"backend.v3/constants"
)

type bancorV2Connector struct {
	Balance       *big.Int `json:"bal"`
	Weight        *big.Int `json:"wgt"`
	SaleEnabled   bool     `json:"enabled"`
	StakedBalance *big.Int `json:"sbal,omitempty"`
}

func (c *bancorV2Connector) amplifiedBalance() *big.Int {
	b := new(big.Int).Set(c.Balance)
	if c.StakedBalance != nil {
		b = b.Mul(c.StakedBalance, big.NewInt(19)).Add(b, c.Balance)
	}
	return b
}

type bancorV2State struct {
	Connector0 bancorV2Connector `json:"c0"`
	Connector1 bancorV2Connector `json:"c1"`
	Fee        *big.Int          `json:"fee"`
	DynamicFee *big.Int          `json:"dfee,omitempty"`
}

func (s *bancorV2State) compute(zeroForOne bool, version uint16, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	source := &s.Connector0
	target := &s.Connector1
	if !zeroForOne {
		source, target = target, source
	}

	output = crossReserveTargetAmount(source.amplifiedBalance(), source.Weight, target.amplifiedBalance(), target.Weight, input)
	maxFee := constants.BigPows[6]
	if version < 28 {
		fee := new(big.Int).Sub(maxFee, s.Fee)
		output = output.Mul(output, fee.Exp(fee, constants.BigTwo, nil)).Quo(output, fee.Exp(maxFee, constants.BigTwo, nil))
	} else {
		fee := new(big.Int).Mul(output, s.Fee)
		fee = fee.Quo(fee, maxFee)
		if s.DynamicFee != nil {
			dynamicFee := new(big.Int).Mul(output, s.DynamicFee)
			fee = fee.Add(fee, dynamicFee.Quo(dynamicFee, maxFee))
		}
		output = output.Sub(output, fee)
	}
	return
}
