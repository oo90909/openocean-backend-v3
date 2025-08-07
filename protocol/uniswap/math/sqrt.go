package math

import (
	"errors"
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	"github.com/holiman/uint256"
)

var (
	ErrSqrtPriceLessThanZero = errors.New("sqrt price less than zero")
	ErrLiquidityLessThanZero = errors.New("liquidity less than zero")
	ErrInvariant             = errors.New("invariant violation")
)
var MaxUint160 = new(big.Int).Sub(new(big.Int).Exp(big.NewInt(2), big.NewInt(160), nil), constants.BigOne)

func GetAmount0Delta(sqrtRatioAX96, sqrtRatioBX96, liquidity *abis.Uint256, roundUp bool) *abis.Uint256 {
	if sqrtRatioAX96.Cmp(sqrtRatioBX96) >= 0 {
		sqrtRatioAX96, sqrtRatioBX96 = sqrtRatioBX96, sqrtRatioAX96
	}

	numerator1 := new(abis.Uint256).Lsh(liquidity, 96)
	numerator2 := new(abis.Uint256).Sub(sqrtRatioBX96, sqrtRatioAX96)

	if roundUp {
		return DivRoundingUp(MulDivRoundingUpU256(numerator1, numerator2, sqrtRatioBX96), sqrtRatioAX96)
	}
	// TODO check overflow
	result, _, _ := solidity.MulDivFull(numerator1, numerator2, sqrtRatioBX96)
	return result.Div(result, sqrtRatioAX96)
}

func GetAmount1Delta(sqrtRatioAX96, sqrtRatioBX96, liquidity *abis.Uint256, roundUp bool) *abis.Uint256 {
	if sqrtRatioAX96.Cmp(sqrtRatioBX96) >= 0 {
		sqrtRatioAX96, sqrtRatioBX96 = sqrtRatioBX96, sqrtRatioAX96
	}

	delta := new(abis.Uint256).Sub(sqrtRatioBX96, sqrtRatioAX96)
	if roundUp {
		return MulDivRoundingUpU256(liquidity, delta, constants.Q96U256)
	}
	// TODO check overflow
	result, _, _ := solidity.MulDivFull(liquidity, delta, constants.Q96U256)
	return result
}

func GetNextSqrtPriceFromInput(sqrtPX96, liquidity, amountIn *abis.Uint256, zeroForOne bool) (*abis.Uint256, error) {
	if sqrtPX96.Sign() <= 0 {
		return nil, ErrSqrtPriceLessThanZero
	}
	if liquidity.Sign() <= 0 {
		return nil, ErrLiquidityLessThanZero
	}
	if zeroForOne {
		return getNextSqrtPriceFromAmount0RoundingUp(sqrtPX96, liquidity, amountIn, true)
	}
	return getNextSqrtPriceFromAmount1RoundingDown(sqrtPX96, liquidity, amountIn, true)
}

func GetNextSqrtPriceFromOutput(sqrtPX96, liquidity, amountOut *abis.Uint256, zeroForOne bool) (*abis.Uint256, error) {
	if sqrtPX96.Sign() <= 0 {
		return nil, ErrSqrtPriceLessThanZero
	}
	if liquidity.Sign() <= 0 {
		return nil, ErrLiquidityLessThanZero
	}
	if zeroForOne {
		return getNextSqrtPriceFromAmount1RoundingDown(sqrtPX96, liquidity, amountOut, false)
	}
	return getNextSqrtPriceFromAmount0RoundingUp(sqrtPX96, liquidity, amountOut, false)
}

func getNextSqrtPriceFromAmount0RoundingUp(sqrtPX96, liquidity, amount *abis.Uint256, add bool) (*abis.Uint256, error) {
	if amount.IsZero() {
		return sqrtPX96, nil
	}

	numerator1 := new(abis.Uint256).Lsh(liquidity, 96)
	t := new(abis.Uint256)
	product := new(abis.Uint256).Mul(amount, sqrtPX96)
	if add {
		if t.Div(product, amount).Cmp(sqrtPX96) == 0 {
			denominator := new(abis.Uint256).Add(numerator1, product)
			if denominator.Cmp(numerator1) >= 0 {
				return MulDivRoundingUpU256(numerator1, sqrtPX96, denominator), nil
			}
		}
		return DivRoundingUp(numerator1, t.Add(t.Div(numerator1, sqrtPX96), amount)), nil
	}

	if t.Div(product, amount).Cmp(sqrtPX96) != 0 {
		return nil, ErrInvariant
	}
	if numerator1.Cmp(product) <= 0 {
		return nil, ErrInvariant
	}
	denominator := new(abis.Uint256).Sub(numerator1, product)
	return MulDivRoundingUpU256(numerator1, sqrtPX96, denominator), nil
}

func getNextSqrtPriceFromAmount1RoundingDown(sqrtPX96, liquidity, amount *abis.Uint256, add bool) (*abis.Uint256, error) {
	if add {
		quotient := new(abis.Uint256)
		if amount.Cmp(constants.MaxUint160U256) <= 0 {
			quotient = quotient.Lsh(amount, 96).Div(quotient, liquidity)
		} else {
			quotient = quotient.Mul(amount, constants.Q96U256).Div(quotient, liquidity)
		}
		return quotient.Add(sqrtPX96, quotient), nil
	}

	quotient := MulDivRoundingUpU256(amount, constants.Q96U256, liquidity)
	if sqrtPX96.Cmp(quotient) <= 0 {
		return nil, ErrInvariant
	}
	return quotient.Sub(sqrtPX96, quotient), nil
}

func MulDivRoundingUp(a, b, denominator *big.Int) *big.Int {
	return MulDivRoundingUpU256(uint256.MustFromBig(a), uint256.MustFromBig(b), uint256.MustFromBig(denominator)).ToBig()
}

func MulDivRoundingUpU256(a, b, denominator *abis.Uint256) *abis.Uint256 {
	// TODO check overflow
	result, remainder, _ := solidity.MulDivFull(a, b, denominator)
	if remainder != nil && !remainder.IsZero() {
		result.AddUint64(result, 1)
	}
	return result
}

func DivRoundingUp(a, denominator *abis.Uint256) *abis.Uint256 {
	result, remainder := new(abis.Uint256).DivMod(a, denominator, new(abis.Uint256))
	if !remainder.IsZero() {
		result.AddUint64(result, 1)
	}
	return result
}

func MulDivRoundingDown(a, b, denominator *big.Int) *big.Int {
	product := new(big.Int).Mul(a, b)
	return product.Quo(product, denominator)
}

func MulDiv(a, b, denominator *big.Int) *big.Int {
	product := new(big.Int).Mul(a, b)
	return new(big.Int).Div(product, denominator)
}
