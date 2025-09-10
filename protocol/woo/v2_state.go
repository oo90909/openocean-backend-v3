package woo

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

var (
	one = constants.BigPows[18]
)

type wooV2Token struct {
	Reserve         *big.Int `json:"rsv"`
	FeeRate         *big.Int `json:"fee"`
	MaxGamma        *big.Int `json:"mg"`
	MaxNotionalSwap *big.Int `json:"mns"`
	P               *big.Int `json:"p"`
	S               *big.Int `json:"s"`
	K               *big.Int `json:"k"`
	Feasible        bool     `json:"feas"`
	Decimals        uint8    `json:"dec"`
	CapBal          *big.Int `json:"capb"`
}

func (base *wooV2Token) sellBase(amount *big.Int, quote *wooV2Token, spread *big.Int) *big.Int {
	if !base.Feasible || base.P.Sign() <= 0 {
		return new(big.Int)
	}
	if spread == nil {
		spread = base.S
	}

	pows := constants.BigPows
	p := base.P
	k := base.K

	notionalSwap := new(big.Int).Mul(amount, p)
	notionalSwap = notionalSwap.Mul(notionalSwap, pows[quote.Decimals]).Div(notionalSwap, pows[base.Decimals]).Div(notionalSwap, pows[8])
	if base.MaxNotionalSwap != nil && notionalSwap.Cmp(base.MaxNotionalSwap) > 0 {
		return new(big.Int)
	}

	gamma := new(big.Int).Mul(k, amount)
	gamma = gamma.Mul(gamma, p).Div(gamma, pows[8]).Div(gamma, pows[base.Decimals])
	if base.MaxGamma != nil && gamma.Cmp(base.MaxGamma) > 0 {
		return new(big.Int)
	}

	gamma = gamma.Sub(one, gamma).Sub(gamma, spread)
	r := new(big.Int).Mul(amount, pows[quote.Decimals])
	r = r.Mul(r, p).Div(r, pows[8]).Mul(r, gamma).Div(r, one).Div(r, pows[base.Decimals])
	return r
}

func (base *wooV2Token) sellQuote(amount *big.Int, quote *wooV2Token, spread *big.Int) *big.Int {
	if !base.Feasible || base.P.Sign() <= 0 {
		return new(big.Int)
	}
	if base.MaxNotionalSwap != nil && amount.Cmp(base.MaxNotionalSwap) > 0 {
		return new(big.Int)
	}
	if spread == nil {
		spread = base.S
	}

	pows := constants.BigPows
	p := base.P
	k := base.K

	gamma := new(big.Int).Mul(k, amount)
	gamma = gamma.Div(gamma, pows[quote.Decimals])
	if base.MaxGamma != nil && gamma.Cmp(base.MaxGamma) > 0 {
		return new(big.Int)
	}

	gamma.Sub(one, gamma).Sub(gamma, spread)
	r := new(big.Int).Mul(amount, pows[base.Decimals])
	r = r.Mul(r, pows[8]).Div(r, p).Mul(r, gamma).Div(r, one).Div(r, pows[quote.Decimals])
	return r
}

type wooV2State struct {
	Paused bool         `json:"pause"`
	Tokens []wooV2Token `json:"tokens"`
}

func (s *wooV2State) compute(i, j int, input *big.Int) (output *big.Int) {
	if i >= len(s.Tokens) || j >= len(s.Tokens) {
		return constants.BigZero
	}
	quote := &s.Tokens[0]
	if i == 0 {
		// sell quote
		base := &s.Tokens[j]
		fee := new(big.Int).Mul(input, base.FeeRate)
		fee = fee.Div(fee, constants.BigPows[5])
		amount := fee.Sub(input, fee)
		output = base.sellQuote(amount, quote, nil)
		if output.Cmp(base.Reserve) > 0 {
			output = constants.BigZero
		}
	} else if j == 0 {
		// sell base
		base := &s.Tokens[i]
		output = base.sellBase(input, quote, nil)
		fee := new(big.Int).Mul(output, base.FeeRate)
		output = output.Sub(output, fee.Div(fee, constants.BigPows[5]))
		if output.Cmp(quote.Reserve) > 0 {
			output = constants.BigZero
		}
	} else {
		// sell base to base
		from := &s.Tokens[i]
		to := &s.Tokens[j]
		spread := new(big.Int).Div(math.BigMax(from.S, to.S), big.NewInt(2))
		feeRate := math.BigMax(from.FeeRate, to.FeeRate)

		output = from.sellBase(input, quote, spread)
		fee := new(big.Int).Mul(output, feeRate)
		fee = fee.Div(fee, constants.BigPows[5])
		if fee.Cmp(quote.Reserve) > 0 {
			return constants.BigZero
		}
		output = output.Sub(output, fee)
		output = to.sellQuote(output, quote, spread)
		if output.Cmp(to.Reserve) > 0 {
			return constants.BigZero
		}
	}
	return
}
