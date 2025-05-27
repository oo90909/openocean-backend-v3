package clober

import (
	"errors"
	"math/big"
)

var (
	MAX_FEE_RATE   = big.NewInt(500000)
	MIN_FEE_RATE   = big.NewInt(-500000)
	RATE_MASK      = big.NewInt(0x7fffff)
	RATE_PRECISION = big.NewInt(1000000)
)

type FeePolicy struct {
	usesQuote bool
	value     *big.Int
	rate      *big.Int
}

func NewFeePolicy(usesQuote bool, rate *big.Int) (*FeePolicy, error) {
	if rate.Cmp(MAX_FEE_RATE) > 0 || rate.Cmp(MIN_FEE_RATE) < 0 {
		return nil, errors.New("InvalidFeePolicy")
	}
	mask := big.NewInt(0)
	if usesQuote {
		mask.Lsh(big.NewInt(1), 23)
	}
	value := new(big.Int).Add(rate, MAX_FEE_RATE)
	value.Or(value, mask)
	return &FeePolicy{
		usesQuote: usesQuote,
		value:     value,
		rate:      rate,
	}, nil
}

func FromValue(value *big.Int) *FeePolicy {
	usesQuote := new(big.Int).Rsh(value, 23).Cmp(big.NewInt(0)) > 0
	rate := getRateFromValue(value)
	return &FeePolicy{
		usesQuote: usesQuote,
		value:     value,
		rate:      rate,
	}
}

func getRateFromValue(value *big.Int) *big.Int {
	rate := new(big.Int).And(value, RATE_MASK)
	return rate.Sub(rate, MAX_FEE_RATE)
}

func (fp *FeePolicy) CalculateFee(amount *big.Int, reverseRounding bool) *big.Int {
	positive := fp.rate.Cmp(big.NewInt(0)) > 0
	absRate := new(big.Int)
	if positive {
		absRate.Set(fp.rate)
	} else {
		absRate.Neg(fp.rate)
	}
	absFee := divide(new(big.Int).Mul(amount, absRate), RATE_PRECISION, !positive)
	if !reverseRounding {
		absFee.Neg(absFee)
	}
	return absFee
}

func (fp *FeePolicy) CalculateOriginalAmount(amount *big.Int, reverseFee bool) *big.Int {
	positive := fp.rate.Cmp(big.NewInt(0)) > 0
	divider := new(big.Int).Add(RATE_PRECISION, fp.rate)
	if reverseFee {
		divider.Sub(divider, fp.rate)
	}
	return divide(amount.Mul(amount, RATE_PRECISION), divider, positive)
}

func (fp *FeePolicy) getAmount(amount *big.Int, reverseFee bool) *big.Int {
	if fp.usesQuote {
		return amount
	}
	return fp.CalculateOriginalAmount(amount, reverseFee)
}

func divide(a, b *big.Int, positive bool) *big.Int {
	quotient := new(big.Int).Quo(a, b)
	if !positive {
		quotient.Neg(quotient)
	}
	return quotient
}
