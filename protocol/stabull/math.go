package stabull

import (
	"backend.v3/abis"
	"backend.v3/constants"
	"github.com/KyberNetwork/int256"
	"github.com/holiman/uint256"
)

var (
	mask128    = uint256.MustFromHex("0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF")
	max192     = uint256.MustFromHex("0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF")
	max_u64x64 = uint256.MustFromHex("170141183460469231731687303715884105727")
	maskInt128 = int256.MustFromDec("340282366920938463463374607431768211455")
	max_diff   = int256.MustFromDec("-18446744073710")
	max        = int256.MustFromDec("4611686018427387904")
	weight     = int256.MustFromDec("9223372036854775826")
	min_64x64  = int256.MustFromDec("-170141183460469231731687303715884105728")
	max_64x64  = int256.MustFromDec("170141183460469231731687303715884105727")
	Zero       = int256.NewInt(0)
	One        = int256.MustFromDec("18446744073709551616")
)

func sub(x, y *abis.Int256) *abis.Int256 {
	result := new(abis.Int256).Sub(x, y)
	if result.Gt(max_64x64) || result.Lt(min_64x64) {
		return nil
	}
	return result
}

func mul(x, y *abis.Int256) *abis.Int256 {
	result := new(abis.Int256).Mul(x, y)
	result = new(abis.Int256).Rsh(result, 64)
	if result.Gt(max_64x64) || result.Lt(min_64x64) {
		return nil
	}
	return result
}

func div(x, y *abis.Int256) *abis.Int256 {
	if y.Sign() == 0 {
		return nil
	}
	result := new(abis.Int256).Lsh(x, 64)
	result = result.Quo(result, y)
	if result.Gt(max_64x64) || result.Lt(min_64x64) {
		return nil
	}
	return result
}

func add(x, y *abis.Int256) *abis.Int256 {
	result := new(abis.Int256).Add(x, y)
	if result.Gt(max_64x64) || result.Lt(min_64x64) {
		return nil
	}
	return result
}

func enforceHalts(oGLiq, nGLiq *abis.Int256, oBals, nBals [2]*abis.Int256, alpha *abis.Int256) *abis.Uint256 {
	length := len(nBals)
	for i := range length {
		nIdeal := mul(nGLiq, weight)
		if nBals[i].Gt(nIdeal) {

			upperAlpha := new(abis.Int256).Add(One, alpha)
			nHalt := new(abis.Int256).Mul(nIdeal, upperAlpha)
			if nBals[i].Gt(nHalt) {
				ow := mul(oGLiq, weight)
				oHalt := mul(ow, upperAlpha)

				if oBals[i].Lt(oHalt) {
					return nil
				}
				nn := new(abis.Int256).Sub(nBals[i], nHalt)
				oo := new(abis.Int256).Sub(oBals[i], oHalt)
				if nn.Gt(oo) {
					return nil
				}
			}
		} else {
			lowerAlpha := new(abis.Int256).Sub(One, alpha)
			nHalt := mul(nIdeal, lowerAlpha)

			if nBals[i].Lt(nHalt) {
				oHalt := mul(oGLiq, weight)
				oHalt = mul(oHalt, lowerAlpha)

				if oBals[i].Gt(oHalt) {
					return nil
				}
				nn := new(abis.Int256).Sub(nHalt, nBals[i])
				oo := new(abis.Int256).Sub(oHalt, oBals[i])
				if nn.Gt(oo) {
					return nil
				}
			}
		}
	}
	return constants.U256One
}

func enforceSwapInvariant(oGLiq, omega, nGLiq, psi *abis.Int256) *abis.Uint256 {
	nextUtil := new(abis.Int256).Sub(nGLiq, psi)

	prevUtil := new(abis.Int256).Sub(oGLiq, omega)

	diff := new(abis.Int256).Sub(nextUtil, prevUtil)
	if diff.Sign() > 0 || diff.Gte(max_diff) {
		return constants.U256One
	}
	return nil
}

func mulu(x, y *abis.Uint256) *abis.Uint256 {
	if x.Sign() < 0 {
		return constants.U256Zero
	}
	if y.IsZero() {
		return nil
	}
	xU := new(abis.Uint256).Set(x)

	lo := new(abis.Uint256).
		And(new(abis.Uint256).Set(y), mask128)
	lo.Mul(lo, xU)
	lo = new(abis.Uint256).Rsh(lo, 64)

	hi := new(uint256.Int).
		Rsh(new(uint256.Int).Set(y), 128)
	hi.Mul(hi, xU)

	if hi.Gt(max192) {
		return nil
	}

	hi.Lsh(hi, 64)

	tmp := new(uint256.Int).Sub(constants.MaxU256, lo)
	if hi.Gt(tmp) {
		return nil
	}
	return hi.Add(hi, lo)
}

func us_mul(x, y *abis.Int256) *abis.Int256 {
	result := new(abis.Int256).Mul(x, y)
	result = new(abis.Int256).Rsh(result, 64)
	if result.Gt(maskInt128) {
		return new(abis.Int256).Set(maskInt128)
	}
	return result
}

func divu(x, y *abis.Uint256) *abis.Uint256 {
	if y.Sign() == 0 {
		return nil
	}
	result := divuu(x, y)
	if result.Gt(max_u64x64) {
		return nil
	}
	return result
}

func divuu(x, y *abis.Uint256) *abis.Uint256 {
	result := new(abis.Uint256).Set(constants.U256Zero)

	if x.Cmp(max192) <= 0 {
		tmp := new(abis.Uint256).Lsh(x, 64)
		result.Div(tmp, y)
	} else {

		msb := uint(192)
		xc := new(abis.Uint256).Rsh(x, 192)
		if xc.Cmp(uint256.NewInt(0x100000000)) >= 0 {
			xc = new(abis.Uint256).Rsh(xc, 32)
			msb += 32
		}
		if xc.Cmp(uint256.NewInt(0x10000)) >= 0 {
			xc = new(abis.Uint256).Rsh(xc, 16)
			msb += 16
		}
		if xc.Cmp(uint256.NewInt(0x100)) >= 0 {
			xc = new(abis.Uint256).Rsh(xc, 8)
			msb += 8
		}
		if xc.Cmp(uint256.NewInt(0x10)) >= 0 {
			xc = new(abis.Uint256).Rsh(xc, 4)
			msb += 4
		}
		if xc.Cmp(uint256.NewInt(0x4)) >= 0 {
			xc = new(abis.Uint256).Rsh(xc, 2)
			msb += 2
		}
		if xc.Cmp(uint256.NewInt(0x2)) >= 0 {
			msb += 1
		}
		xShift := new(abis.Uint256).Lsh(x, 255-msb)

		yAdj := new(abis.Uint256).Sub(y, constants.U256One)
		yAdj = new(abis.Uint256).Rsh(yAdj, msb-191)
		yAdj.Add(yAdj, constants.U256One)

		result.Div(xShift, yAdj)
		if result.Gt(mask128) {
			return nil
		}
		hi := new(abis.Uint256).Mul(
			result,
			new(abis.Uint256).Rsh(y, 128),
		)
		lo := new(abis.Uint256).Mul(
			result,
			new(abis.Uint256).And(
				y,
				mask128,
			),
		)
		xh := new(abis.Uint256).Rsh(x, 192)
		xl := new(abis.Uint256).Lsh(x, 64)

		if xl.Cmp(lo) < 0 {
			xh.Sub(xh, constants.U256One)
		}
		xl.Sub(xl, lo)

		loShift := new(abis.Uint256).Lsh(hi, 128)
		if xl.Cmp(loShift) < 0 {
			xh.Sub(xh, constants.U256One)
		}
		xl.Sub(xl, loShift)
		if xh.Cmp(new(abis.Uint256).Rsh(hi, 128)) != 0 {
			return nil
		}
		result.Add(result, new(abis.Uint256).Div(xl, y))
	}
	if result.Gt(mask128) {
		return nil
	}
	return result
}
func abs(x *abis.Int256) *abis.Uint256 {
	if x.Cmp(min_64x64) == 0 {
		return constants.U256Zero
	}
	if x.Sign() < 0 {
		return (*abis.Uint256)(x.Neg(x))
	}
	return (*abis.Uint256)(x)
}
