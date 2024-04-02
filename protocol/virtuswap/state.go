package virtuswap

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/token"
	"github.com/ethereum/go-ethereum/common"
)

type virtuSwapState struct {
	Paused   bool           `json:"p"`
	Token0   common.Address `json:"t0"`
	Token1   common.Address `json:"t1"`
	Reserve0 *big.Int       `json:"r0"`
	Reserve1 *big.Int       `json:"r1"`
	Fee      *big.Int       `json:"f"`
}

func (s *virtuSwapState) clone() *virtuSwapState {
	return &virtuSwapState{
		Paused:   s.Paused,
		Token0:   s.Token0,
		Token1:   s.Token1,
		Reserve0: s.Reserve0,
		Reserve1: s.Reserve1,
		Fee:      s.Fee,
	}
}

func (s *virtuSwapState) compute(from, to token.Token, input *big.Int) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			output = constants.BigZero
		}
	}()

	if s.Paused || s.Reserve0 == nil || s.Reserve1 == nil || s.Fee == nil {
		return constants.BigZero
	}

	fromReserve := s.Reserve0
	toReserve := s.Reserve1
	if virtuSwapToken(from) == s.Token1 {
		fromReserve = s.Reserve1
		toReserve = s.Reserve0
	}

	inAmountWithFee := new(big.Int).Mul(input, s.Fee)
	numerator := new(big.Int).Mul(inAmountWithFee, toReserve)
	denominator := new(big.Int).Add(new(big.Int).Mul(fromReserve, big.NewInt(1000)), inAmountWithFee)

	if denominator.Cmp(big.NewInt(0)) == 0 {
		return constants.BigZero
	}
	return new(big.Int).Div(numerator, denominator)
}

func virtuSwapToken(t token.Token) common.Address {
	if t.Native() {
		return constants.ZeroAddress
	}
	return t.Address()
}
