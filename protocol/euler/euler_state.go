package euler

import (
	"fmt"
	"math/big"

	"backend.v3/config"
	"backend.v3/constants"
	"github.com/pkg/errors"
)

var (
	oneE18     = constants.BigPows[18]
	MaxUint256 = new(big.Int).Sub(new(big.Int).Lsh(constants.BigOne, 256), constants.BigOne)
	MaxUint248 = new(big.Int).Sub(new(big.Int).Lsh(constants.BigOne, 248), constants.BigOne)
)

type eulerSwapState struct {
	Auth                bool     `json:"a"`
	Fee                 *big.Int `json:"f"`
	EquilibriumReserve0 *big.Int `json:"er0"`
	EquilibriumReserve1 *big.Int `json:"er1"`
	PriceX              *big.Int `json:"px"`
	PriceY              *big.Int `json:"py"`
	ConcentrationX      *big.Int `json:"cx"`
	ConcentrationY      *big.Int `json:"cy"`

	Vault0   *vaultState `json:"v0"`
	Vault1   *vaultState `json:"v1"`
	Reserve0 *big.Int    `json:"r0"`
	Reserve1 *big.Int    `json:"r1"`
}

type vaultState struct {
	DebtOf       *big.Int `json:"do"`
	MaxDeposit   *big.Int `json:"md"`
	Cash         *big.Int `json:"c"`
	BorrowCap    *big.Int `json:"bc"`
	TotalBorrows *big.Int `json:"tb"`
	BalanceOf    *big.Int `json:"bo"`
	TotalAssets  *big.Int `json:"ta"`
	TotalSupply  *big.Int `json:"ts"`
}

func (s *eulerSwapState) compute(input *big.Int, asset0IsInput bool) (output *big.Int) {
	defer func() {
		if r := recover(); r != nil {
			config.GlobalLogger().Trace().Stack().Err(errors.Errorf("%v (recovered)", r)).Send()
			output = constants.BigZero
		}
	}()
	if !s.Auth || input.Cmp(constants.MaxUint112) > 0 {
		return constants.BigZero
	}
	if s.Vault0.BalanceOf.Cmp(constants.BigZero) == 0 && s.Vault1.BalanceOf.Cmp(constants.BigZero) == 0 {
		return constants.BigZero
	}

	// exactIn: decrease effective amountIn
	amountFee := new(big.Int).Div(new(big.Int).Mul(input, s.Fee), oneE18)
	amount := new(big.Int).Sub(input, amountFee)

	inLimit, outLimit := s.calcLimits(asset0IsInput)

	quote := s.findCurvePoint(amount, asset0IsInput)

	if amount.Cmp(inLimit) > 0 || quote.Cmp(outLimit) > 0 {
		return constants.BigZero
	}
	return quote
}

func (s *eulerSwapState) calcLimits(asset0IsInput bool) (inLimit, outLimit *big.Int) {
	inLimit = constants.MaxUint112
	outLimit = constants.MaxUint112

	// Supply caps on input
	vault := s.Vault1
	if asset0IsInput {
		vault = s.Vault0
	}
	maxDeposit := new(big.Int).Add(vault.DebtOf, vault.MaxDeposit)
	if maxDeposit.Cmp(inLimit) < 0 {
		inLimit = maxDeposit
	}

	// Remaining reserves of output
	reserveLimit := s.Reserve0
	if asset0IsInput {
		reserveLimit = s.Reserve1
	}
	if reserveLimit.Cmp(outLimit) < 0 {
		outLimit = reserveLimit
	}

	// Remaining cash and borrow caps in output
	vault = s.Vault0
	if asset0IsInput {
		vault = s.Vault1
	}
	if vault.Cash.Cmp(outLimit) < 0 {
		outLimit = vault.Cash
	}

	maxWithdraw := decodeCap(vault.BorrowCap)
	if vault.TotalBorrows.Cmp(maxWithdraw) > 0 {
		maxWithdraw = constants.BigZero
	} else {
		maxWithdraw = new(big.Int).Sub(maxWithdraw, vault.TotalBorrows)
	}
	if maxWithdraw.Cmp(outLimit) < 0 {
		// convertToAssets
		assets := new(big.Int).Div(new(big.Int).Mul(vault.BalanceOf, vault.TotalAssets), vault.TotalSupply)
		maxWithdraw = new(big.Int).Add(maxWithdraw, assets)
		if maxWithdraw.Cmp(outLimit) < 0 {
			outLimit = maxWithdraw
		}
	}
	return inLimit, outLimit
}

func (s *eulerSwapState) findCurvePoint(amount *big.Int, asset0IsInput bool) *big.Int {
	px := s.PriceX
	py := s.PriceY
	x0 := s.EquilibriumReserve0
	y0 := s.EquilibriumReserve1
	cx := s.ConcentrationX
	cy := s.ConcentrationY
	reserve0 := s.Reserve0
	reserve1 := s.Reserve1

	var xNew, yNew *big.Int
	var err error
	if asset0IsInput {
		// swap X in and Y out
		xNew = new(big.Int).Add(reserve0, amount)
		if xNew.Cmp(x0) <= 0 {
			// remain on f()
			yNew, err = curveLibf(xNew, px, py, x0, y0, cx)
		} else {
			// move to g()
			yNew, err = curveLibfInverse(xNew, py, px, y0, x0, cy)
		}
		if err == nil && reserve1.Cmp(yNew) > 0 {
			return new(big.Int).Sub(reserve1, yNew)
		} else {
			return constants.BigZero
		}

	} else {
		// swap Y in and X out
		yNew = new(big.Int).Add(reserve1, amount)
		if yNew.Cmp(y0) <= 0 {
			// remain on g()
			xNew, err = curveLibf(yNew, py, px, y0, x0, cy)
		} else {
			// move to f()
			xNew, err = curveLibfInverse(yNew, px, py, x0, y0, cx)
		}
		if err == nil && reserve0.Cmp(xNew) > 0 {
			return new(big.Int).Sub(reserve0, xNew)
		} else {
			return constants.BigZero
		}
	}
}

func decodeCap(amountCap *big.Int) *big.Int {
	if amountCap.Cmp(constants.BigZero) == 0 {
		return MaxUint256
	}
	// 10 ** (amountCap & 63) * (amountCap >> 6) / 100;

	// amountCap & 63
	exp := new(big.Int).And(amountCap, big.NewInt(63))
	// 10 ** (amountCap & 63)
	pow10 := new(big.Int).Exp(big.NewInt(10), exp, nil)
	// amountCap >> 6
	shifted := new(big.Int).Rsh(amountCap, 6)
	// 10 ** (amountCap & 63) * (amountCap >> 6)
	mul := new(big.Int).Mul(pow10, shifted)
	// Divide by 100
	return new(big.Int).Div(mul, big.NewInt(100))
}

func curveLibf(x, px, py, x0, y0, c *big.Int) (*big.Int, error) {
	// px * (x0 - x)
	pxM := new(big.Int).Mul(px, new(big.Int).Sub(x0, x))
	// c * x + (1e18 - c) * x0
	cxM := new(big.Int).Add(new(big.Int).Mul(c, x), new(big.Int).Mul(new(big.Int).Sub(oneE18, c), x0))
	// x * 1e18
	xM := new(big.Int).Mul(x, oneE18)
	v := new(big.Int).Div(new(big.Int).Mul(pxM, cxM), xM)
	if v.Cmp(MaxUint248) > 0 {
		return nil, fmt.Errorf("Overflow")
	}

	// y0 + (v + (py - 1)) / py
	output := new(big.Int).Sub(py, constants.BigOne)
	output = new(big.Int).Add(v, output)
	output = new(big.Int).Div(output, py)
	return new(big.Int).Add(y0, output), nil
}

func sqrt(x *big.Int) *big.Int {
	z := new(big.Int).Div(x, constants.BigTwo)
	z = z.Sub(z, constants.BigOne)
	y := new(big.Int).Set(x)
	for z.Cmp(y) < 0 {
		y.Set(z)
		z = z.Add(new(big.Int).Div(x, z), z).Div(z, constants.BigTwo)
	}
	return y
}

func divCeil(x, y *big.Int) *big.Int {
	q, r := new(big.Int).QuoRem(x, y, new(big.Int))
	if r.Cmp(constants.BigZero) > 0 {
		return q.Add(q, constants.BigOne)
	}
	return q
}

func mulDiv(a, b, c *big.Int, rounding int) *big.Int {
	// Multiplication followed by division with rounding
	result := new(big.Int).Mul(a, b)
	result.Div(result, c)
	if rounding == 1 && new(big.Int).Mod(result, big.NewInt(1)).Cmp(big.NewInt(0)) != 0 {
		result.Add(result, big.NewInt(1))
	}
	return result
}

func computeScale(x *big.Int) *big.Int {
	bits := uint(0)
	temp := new(big.Int).Set(x)
	for temp.Sign() > 0 {
		temp.Rsh(temp, 1)
		bits++
	}

	scale := big.NewInt(1)
	if bits > 128 {
		excessBits := bits - 128
		scale.Lsh(big.NewInt(1), excessBits)
	}
	return scale
}

func curveLibfInverse(y, px, py, x0, y0, c *big.Int) (*big.Int, error) {
	term1 := mulDiv(new(big.Int).Mul(py, oneE18), new(big.Int).Sub(y, y0), px, 1)
	term2 := new(big.Int).Mul(new(big.Int).Sub(new(big.Int).Mul(big.NewInt(2), c), oneE18), x0)
	B := new(big.Int).Div(new(big.Int).Sub(term1, term2), oneE18)
	C := mulDiv(new(big.Int).Sub(oneE18, c), new(big.Int).Mul(x0, x0), oneE18, 1)
	fourAC := mulDiv(new(big.Int).Mul(big.NewInt(4), c), C, oneE18, 1)

	absB := new(big.Int).Abs(B)
	var squaredB, discriminant, sqrtVal *big.Int
	if absB.Cmp(constants.BigPows[36]) < 0 {
		squaredB = new(big.Int).Mul(absB, absB)
		discriminant = new(big.Int).Add(squaredB, fourAC)
		sqrtVal = sqrt(discriminant)
	} else {
		scale := computeScale(absB)
		squaredB = mulDiv(new(big.Int).Div(absB, scale), absB, scale, 1)
		discriminant = new(big.Int).Add(squaredB, new(big.Int).Div(fourAC, new(big.Int).Mul(scale, scale)))
		sqrtVal = sqrt(discriminant)
		sqrtVal = new(big.Int).Mul(sqrtVal, scale)
	}

	var x *big.Int
	if B.Cmp(constants.BigZero) <= 0 {
		// use the regular quadratic formula solution (-b + sqrt(b^2 - 4ac)) / 2a
		x = mulDiv(new(big.Int).Add(absB, sqrtVal), oneE18, new(big.Int).Mul(big.NewInt(2), c), 1)
	} else {
		// use the "citardauq" quadratic formula solution 2c / (-b - sqrt(b^2 - 4ac))
		x = divCeil(new(big.Int).Mul(big.NewInt(2), C), new(big.Int).Add(absB, sqrtVal))
		x = new(big.Int).Add(x, constants.BigOne)
	}
	if x.Cmp(x0) >= 0 {
		return x0, nil
	} else {
		return x, nil
	}

}
