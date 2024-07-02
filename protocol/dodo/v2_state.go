package dodo

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common"
)

type v2State struct {
	B0         *big.Int       `json:"b0,omitempty"`
	Q0         *big.Int       `json:"q0,omitempty"`
	B          *big.Int       `json:"b,omitempty"`
	Q          *big.Int       `json:"q,omitempty"`
	R          uint8          `json:"r,omitempty"`
	I          *big.Int       `json:"i,omitempty"`
	K          *big.Int       `json:"k,omitempty"`
	LpFeeRate  *big.Int       `json:"lpFee,omitempty"`
	Maintainer common.Address `json:"mt,omitempty"`
	MtFeeRate  *big.Int       `json:"mtFee,omitempty"`
	Invalid    bool           `json:"inv,omitempty"`
}

func (s *v2State) clone() *v2State {
	return &v2State{
		B0:         s.B0,
		Q0:         s.Q0,
		B:          s.B,
		Q:          s.Q,
		R:          s.R,
		I:          s.I,
		K:          s.K,
		LpFeeRate:  s.LpFeeRate,
		Maintainer: s.Maintainer,
		MtFeeRate:  s.MtFeeRate,
		Invalid:    s.Invalid,
	}
}

func (s *v2State) adjustedTarget() *v2State {
	if s.R == RStatusBelowOne {
		s.Q0 = solveQuadraticFunctionForTargetV2(s.Q, new(big.Int).Sub(s.B, s.B0), s.I, s.K)
	} else if s.R == RStatusAboveOne {
		s.B0 = solveQuadraticFunctionForTargetV2(s.B, new(big.Int).Sub(s.Q, s.Q0), reciprocalFloor(s.I), s.K)
	}
	return s
}

func (s *v2State) querySellBase(amount *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	if new(big.Int).Add(s.B, amount).Cmp(constants.MaxUint112) > 0 {
		return constants.BigZero
	}

	if s.R == RStatusOne {
		output = s.rOneSellBaseToken(amount)
	} else if s.R == RStatusAboveOne {
		backToOnePayBase := new(big.Int).Sub(s.B0, s.B)
		backToOneReceiveQuote := new(big.Int).Sub(s.Q, s.Q0)
		if amount.Cmp(backToOnePayBase) < 0 {
			output = s.rAboveSellBaseToken(amount)
			if output.Cmp(backToOneReceiveQuote) > 0 {
				output = backToOneReceiveQuote
			}
		} else if amount.Cmp(backToOnePayBase) == 0 {
			output = backToOneReceiveQuote
		} else {
			output = backToOneReceiveQuote.Add(backToOneReceiveQuote, s.rOneSellBaseToken(new(big.Int).Sub(amount, backToOnePayBase)))
		}
	} else {
		output = s.rBelowSellBaseToken(amount)
	}

	lpFee := mulFloor(output, s.LpFeeRate)
	mtFee := mulFloor(output, s.MtFeeRate)
	output = new(big.Int).Sub(output, lpFee)
	output = new(big.Int).Sub(output, mtFee)
	return
}

func (s *v2State) querySellQuote(amount *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	if new(big.Int).Add(s.Q, amount).Cmp(constants.MaxUint112) > 0 {
		return constants.BigZero
	}

	if s.R == RStatusOne {
		output = s.rOneSellQuoteToken(amount)
	} else if s.R == RStatusAboveOne {
		output = s.rAboveSellQuoteToken(amount)
	} else {
		backToOnePayQuote := new(big.Int).Sub(s.Q0, s.Q)
		backToOneReceiveBase := new(big.Int).Sub(s.B, s.B0)
		if amount.Cmp(backToOnePayQuote) < 0 {
			output = s.rBelowSellQuoteToken(amount)
			if output.Cmp(backToOneReceiveBase) > 0 {
				output = backToOneReceiveBase
			}
		} else if amount.Cmp(backToOnePayQuote) == 0 {
			output = backToOneReceiveBase
		} else {
			output = backToOneReceiveBase.Add(backToOneReceiveBase, s.rOneSellQuoteToken(new(big.Int).Sub(amount, backToOnePayQuote)))
		}
	}

	lpFee := mulFloor(output, s.LpFeeRate)
	mtFee := mulFloor(output, s.MtFeeRate)
	output = new(big.Int).Sub(output, lpFee)
	output = new(big.Int).Sub(output, mtFee)
	return
}

func (s *v2State) rOneSellBaseToken(amount *big.Int) *big.Int {
	return solveQuadraticFunctionForTradeV2(s.Q0, s.Q0, amount, s.I, s.K)
}

func (s *v2State) rAboveSellBaseToken(amount *big.Int) *big.Int {
	return generalIntegrateV2(s.B0, new(big.Int).Add(s.B, amount), s.B, s.I, s.K)
}

func (s *v2State) rBelowSellBaseToken(amount *big.Int) *big.Int {
	return solveQuadraticFunctionForTradeV2(s.Q0, s.Q, amount, s.I, s.K)
}

func (s *v2State) rOneSellQuoteToken(amount *big.Int) *big.Int {
	return solveQuadraticFunctionForTradeV2(s.B0, s.B0, amount, reciprocalFloor(s.I), s.K)
}

func (s *v2State) rAboveSellQuoteToken(amount *big.Int) *big.Int {
	return solveQuadraticFunctionForTradeV2(s.B0, s.B, amount, reciprocalFloor(s.I), s.K)
}

func (s *v2State) rBelowSellQuoteToken(amount *big.Int) *big.Int {
	return generalIntegrateV2(s.Q0, new(big.Int).Add(s.Q, amount), s.Q, reciprocalFloor(s.I), s.K)
}
