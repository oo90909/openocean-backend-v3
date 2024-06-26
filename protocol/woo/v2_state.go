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
	Reserve  *big.Int `json:"rsv"`
	FeeRate  *big.Int `json:"fee"`
	P        *big.Int `json:"p"`
	S        *big.Int `json:"s"`
	K        *big.Int `json:"k"`
	Feasible bool     `json:"feas"`
	Decimals uint8    `json:"dec"`
}

func (base *wooV2Token) sellBase(amount *big.Int, quote *wooV2Token, spread *big.Int) *big.Int {
	if !base.Feasible {
		return big.NewInt(0)
	}
	if spread == nil {
		spread = base.S
	}

	p := base.P
	k := base.K
	coef := new(big.Int).Mul(k, amount)
	coef = coef.Mul(coef, p).Div(coef, constants.BigPows[base.Decimals]).Div(coef, constants.BigPows[8]).Sub(one, coef).Sub(coef, spread)
	r := new(big.Int).Mul(amount, constants.BigPows[quote.Decimals])
	r = r.Mul(r, p).Div(r, constants.BigPows[8]).Mul(r, coef).Div(r, one).Div(r, constants.BigPows[base.Decimals])
	return r
}

func (base *wooV2Token) sellQuote(amount *big.Int, quote *wooV2Token, spread *big.Int) *big.Int {
	if !base.Feasible {
		return big.NewInt(0)
	}
	if spread == nil {
		spread = base.S
	}

	p := base.P
	k := base.K
	coef := new(big.Int).Mul(k, amount)
	coef = coef.Div(coef, constants.BigPows[quote.Decimals]).Sub(one, coef).Sub(coef, spread)
	r := new(big.Int).Mul(amount, constants.BigPows[base.Decimals])
	r = r.Mul(r, constants.BigPows[8]).Div(r, p).Mul(r, coef).Div(r, one).Div(r, constants.BigPows[quote.Decimals])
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
