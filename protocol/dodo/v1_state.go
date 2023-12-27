package dodo

import (
	"math/big"

	"backend.v3/constants"
)

const (
	RStatusOne uint8 = iota
	RStatusAboveOne
	RStatusBelowOne
)

type v1State struct {
	B0          *big.Int `json:"b0"` // _TARGET_BASE_TOKEN_AMOUNT_
	Q0          *big.Int `json:"q0"` // _TARGET_QUOTE_TOKEN_AMOUNT_
	B           *big.Int `json:"b"`  // _BASE_BALANCE_
	Q           *big.Int `json:"q"`  // _QUOTE_BALANCE_
	RStatus     uint8    `json:"r"`
	OraclePrice *big.Int `json:"oracleP"`
	K           *big.Int `json:"k"`
	LpFeeRate   *big.Int `json:"lpFee"`
	MtFeeRate   *big.Int `json:"mtFee"`
}

func (s *v1State) clone() *v1State {
	return &v1State{
		B0:          s.B0,
		Q0:          s.Q0,
		B:           s.B,
		Q:           s.Q,
		RStatus:     s.RStatus,
		OraclePrice: s.OraclePrice,
		K:           s.K,
		LpFeeRate:   s.LpFeeRate,
		MtFeeRate:   s.MtFeeRate,
	}
}

func (s *v1State) querySellBase(amount *big.Int) (output *big.Int, state v1State) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	baseTarget, quoteTarget := s.expectedTargets()

	switch s.RStatus {
	case RStatusAboveOne:
		backToOnePayBase := new(big.Int).Sub(baseTarget, s.B)
		backToOneReceiveQuote := new(big.Int).Sub(s.Q, quoteTarget)
		if amount.Cmp(backToOnePayBase) < 0 {
			output = s.rAboveSellBaseToken(amount, baseTarget)
			state.RStatus = RStatusAboveOne
			if output.Cmp(backToOneReceiveQuote) > 0 {
				output = backToOneReceiveQuote
			}
		} else if amount.Cmp(backToOnePayBase) == 0 {
			output = backToOneReceiveQuote
			state.RStatus = RStatusOne
		} else {
			output = backToOneReceiveQuote.Add(backToOneReceiveQuote, s.rOneSellBaseToken(new(big.Int).Sub(amount, backToOnePayBase), quoteTarget))
			state.RStatus = RStatusBelowOne
		}
	case RStatusBelowOne:
		output = s.rBelowSellBaseToken(amount, quoteTarget)
		state.RStatus = RStatusBelowOne
	default:
		output = s.rOneSellBaseToken(amount, quoteTarget)
		state.RStatus = RStatusBelowOne
	}

	lpFee := mulFloor(output, s.LpFeeRate)
	mtFee := mulFloor(output, s.MtFeeRate)
	output = new(big.Int).Sub(output, lpFee)
	output = new(big.Int).Sub(output, mtFee)
	state.B0, state.Q0 = baseTarget, quoteTarget
	return
}

func (s *v1State) queryBuyBase(amount *big.Int) *v1State {
	baseTarget, quoteTarget := s.expectedTargets()

	lpFee := mulFloor(amount, s.LpFeeRate)
	mtFee := mulFloor(amount, s.MtFeeRate)
	amount = new(big.Int).Add(amount, lpFee)
	amount = new(big.Int).Add(amount, mtFee)

	switch s.RStatus {
	case RStatusBelowOne:
		backToOneReceiveBase := new(big.Int).Sub(s.B, baseTarget)
		if amount.Cmp(backToOneReceiveBase) < 0 {
			s.RStatus = RStatusBelowOne
		} else if amount.Cmp(backToOneReceiveBase) == 0 {
			s.RStatus = RStatusOne
		} else {
			s.RStatus = RStatusAboveOne
		}
	default:
		s.RStatus = RStatusAboveOne
	}
	s.B0, s.Q0 = baseTarget, quoteTarget
	return s
}

func (s *v1State) querySellQuote(amount *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	baseTarget, quoteTarget := s.expectedTargets()

	switch s.RStatus {
	case RStatusAboveOne:
		output = s.rAboveSellQuoteToken(amount, baseTarget)
	case RStatusBelowOne:
		backToOneReceiveBase := new(big.Int).Sub(s.B, baseTarget)
		backToOnePayQuote := new(big.Int).Sub(quoteTarget, s.Q)
		if amount.Cmp(backToOnePayQuote) <= 0 {
			output = s.rBelowSellQuoteToken(amount, quoteTarget)
		} else {
			output = backToOneReceiveBase.Add(backToOneReceiveBase, s.rOneSellQuoteToken(new(big.Int).Sub(amount, backToOnePayQuote), baseTarget))
		}
	default:
		output = s.rOneSellQuoteToken(amount, baseTarget)
	}

	fee := new(big.Int).Set(one)
	fee = fee.Add(fee, s.MtFeeRate).Add(fee, s.LpFeeRate)
	output = divFloor(output, fee)
	return
}

func (s *v1State) expectedTargets() (*big.Int, *big.Int) {
	switch s.RStatus {
	case RStatusAboveOne:
		return s.rAboveBackToOne(), s.Q0
	case RStatusBelowOne:
		return s.B0, s.rBelowBackToOne()
	default:
		return s.B0, s.Q0
	}
}

func (s *v1State) rBelowBackToOne() *big.Int {
	spareBase := new(big.Int).Sub(s.B, s.B0)
	fairAmount := mulFloor(spareBase, s.OraclePrice)
	return solveQuadraticFunctionForTarget(s.Q, s.K, fairAmount)
}

func (s *v1State) rAboveBackToOne() *big.Int {
	spareQuote := new(big.Int).Sub(s.Q, s.Q0)
	fairAmount := divFloor(spareQuote, s.OraclePrice)
	return solveQuadraticFunctionForTarget(s.B, s.K, fairAmount)
}

func (s *v1State) rOneSellBaseToken(amount, quoteTarget *big.Int) *big.Int {
	q := solveQuadraticFunctionForTrade(quoteTarget, quoteTarget, mulFloor(s.OraclePrice, amount), false, s.K)
	if quoteTarget.Cmp(q) >= 0 {
		return q.Sub(quoteTarget, q)
	}
	return constants.BigZero
}

func (s *v1State) rAboveSellBaseToken(amount, baseTarget *big.Int) *big.Int {
	return generalIntegrate(baseTarget, new(big.Int).Add(s.B, amount), s.B, s.OraclePrice, s.K)
}

func (s *v1State) rBelowSellBaseToken(amount, quoteTarget *big.Int) *big.Int {
	q := solveQuadraticFunctionForTrade(quoteTarget, s.Q, mulFloor(s.OraclePrice, amount), false, s.K)
	if s.Q.Cmp(q) >= 0 {
		return q.Sub(s.Q, q)
	}
	return constants.BigZero
}

func (s *v1State) rOneSellQuoteToken(amount, baseTarget *big.Int) *big.Int {
	i := divFloor(one, s.OraclePrice)
	b := solveQuadraticFunctionForTrade(baseTarget, baseTarget, mulFloor(i, amount), false, s.K)
	return new(big.Int).Sub(baseTarget, b)
}

func (s *v1State) rAboveSellQuoteToken(amount, baseTarget *big.Int) *big.Int {
	i := divFloor(one, s.OraclePrice)
	b := solveQuadraticFunctionForTrade(baseTarget, s.B, mulFloor(i, amount), false, s.K)
	return new(big.Int).Sub(s.B, b)
}

func (s *v1State) rBelowSellQuoteToken(amount, quoteTarget *big.Int) *big.Int {
	i := divFloor(one, s.OraclePrice)
	return generalIntegrate(quoteTarget, new(big.Int).Add(s.Q, amount), s.Q, i, s.K)
}
