package traderjoe

import (
	"math/big"

	"backend.v3/abis"
	"backend.v3/constants"
	"backend.v3/pkg/solidity"
	"github.com/KyberNetwork/int256"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/holiman/uint256"
)

var (
	basisPointMax  = big.NewInt(10000)
	scale          = new(big.Int).Lsh(constants.BigOne, 128)
	maxUint256     = math.MaxBig256
	maxUint128     = new(big.Int).Sub(math.BigPow(2, 128), constants.BigOne)
	maxUint128U256 = uint256.MustFromBig(maxUint128)
	realIdShift    = big.NewInt(8388608)
	scaleOffset    = uint(128)
	precision      = constants.BigPows[18]
	mask           = new(big.Int).Sub(new(big.Int).Lsh(constants.BigOne, 128), constants.BigOne)
	maxY           = uint256.NewInt(0x100000)
)

func power(x, y *big.Int) *big.Int {
	// if y.Sign() == 0 {
	// 	return new(big.Int).Set(scale)
	// }

	// var invert bool
	// absY := new(big.Int).Abs(y)
	// if y.Sign() < 0 {
	// 	invert = !invert
	// }

	// result := new(big.Int)
	// if absY.Cmp(big.NewInt(0x100000)) < 0 {
	// 	result.Set(scale)
	// 	pow := new(big.Int).Set(x)
	// 	if x.Cmp(maxUint128) > 0 {
	// 		pow.Div(maxUint256, pow)
	// 		invert = !invert
	// 	}

	// 	mask := big.NewInt(1)
	// 	if new(big.Int).And(absY, mask).Sign() != 0 {
	// 		result = result.Mul(result, pow).Rsh(result, 128)
	// 	}
	// 	for i := 1; i < 20; i++ {
	// 		pow = pow.Mul(pow, pow).Rsh(pow, 128)
	// 		if new(big.Int).And(absY, mask.Lsh(mask, 1)).Sign() != 0 {
	// 			result = result.Mul(result, pow).Rsh(result, 128)
	// 		}
	// 	}
	// }
	// if result.Sign() == 0 {
	// 	panic("power underflow")
	// }

	// if invert {
	// 	return result.Div(maxUint256, result)
	// }
	// return result
	return powerU256(uint256.MustFromBig(x), int256.MustFromBig(y)).ToBig()
}

func powerU256(x *abis.Uint256, y *abis.Int256) *abis.Uint256 {
	if y.Sign() == 0 {
		return uint256.MustFromBig(scale)
	}

	var invert bool
	absY := solidity.ToUint256(y)
	if y.Sign() < 0 {
		absY.Neg(absY)
		invert = !invert
	}

	result := new(abis.Uint256)
	if absY.Cmp(maxY) < 0 {
		result.SetFromBig(scale)
		pow := new(abis.Uint256).Set(x)
		if x.Cmp(maxUint128U256) > 0 {
			pow.Div(constants.MaxU256, pow)
			invert = !invert
		}

		t := new(abis.Uint256)
		mask := uint256.NewInt(1)
		if t.And(absY, mask).Sign() != 0 {
			result = result.Mul(result, pow).Rsh(result, 128)
		}
		for range 20 {
			pow = pow.Mul(pow, pow).Rsh(pow, 128)
			if t.And(absY, mask.Lsh(mask, 1)).Sign() != 0 {
				result = result.Mul(result, pow).Rsh(result, 128)
			}
		}
	}
	if result.IsZero() {
		panic("power underflow")
	}

	if invert {
		return result.Div(constants.MaxU256, result)
	}
	return result
}

func bpValue(binStep *big.Int) *big.Int {
	v := new(big.Int).Lsh(binStep, scaleOffset)
	return v.Div(v, basisPointMax).Add(scale, v)
}

func priceFromId(id *big.Int, binStep uint64) *big.Int {
	realId := new(big.Int).Sub(id, realIdShift)
	return power(bpValue(new(big.Int).SetUint64(binStep)), realId)
}

func shiftDivRoundDown(x, denominator *big.Int, offset uint) *big.Int {
	prod0 := new(big.Int).Lsh(x, offset)
	prod1 := new(big.Int).Rsh(x, 256-offset)
	return endOfDivRoundDown(x, new(big.Int).Lsh(constants.BigOne, offset), denominator, prod0, prod1)
}

func shiftDivRoundUp(x, denominator *big.Int, offset uint) *big.Int {
	result := shiftDivRoundDown(x, denominator, offset)
	rem := new(big.Int).Mul(x, new(big.Int).Lsh(constants.BigOne, offset))
	if rem.Mod(rem, denominator).Sign() != 0 {
		result = result.Add(result, constants.BigOne)
	}
	return result
}

func endOfDivRoundDown(x, y, denominator, prod0, prod1 *big.Int) (result *big.Int) {
	if prod1.Sign() == 0 {
		result = new(big.Int).Div(prod0, denominator)
	} else {
		if prod1.Cmp(denominator) >= 0 {
			panic("endOfDivRoundDown")
		}
		rem := new(big.Int).Mul(x, y)
		rem = rem.Mod(rem, denominator)
		if rem.Cmp(prod0) > 0 {
			prod1 = new(big.Int).Sub(prod1, constants.BigOne)
		}
		prod0 = new(big.Int).Sub(prod0, rem)

		// lpotdod = denominator & (~denominator + 1n)
		lpotdod := new(big.Int).Set(denominator)
		lpotdod = lpotdod.And(denominator, lpotdod.Add(math.U256(lpotdod.Not(lpotdod)), constants.BigOne))
		denominator = new(big.Int).Div(denominator, lpotdod)
		prod0 = prod0.Div(prod0, lpotdod)

		// Flip lpotdod such that it is 2^256 / lpotdod. If lpotdod is zero, then it becomes one
		if lpotdod.Sign() == 0 {
			lpotdod.SetUint64(1)
		}
		lpotdod = math.U256(lpotdod.Div(new(big.Int).Add(math.MaxBig256, constants.BigOne), lpotdod))

		// Shift in bits from prod1 into prod0
		prod0 = prod0.Or(prod0, new(big.Int).Mul(prod1, lpotdod))

		// Invert denominator mod 2^256. Now that denominator is an odd number, it has an inverse modulo 2^256 such
		// that denominator * inv = 1 mod 2^256. Compute the inverse by starting with a seed that is correct for
		// four bits. That is, denominator * inv = 1 mod 2^4
		inverse := new(big.Int).Xor(new(big.Int).Mul(denominator, big.NewInt(3)), constants.BigTwo)
		for i := 0; i < 6; i++ {
			// six iterations
			inverse = inverse.Mul(inverse, new(big.Int).Sub(constants.BigTwo, new(big.Int).Mul(denominator, inverse)))
		}

		// Because the division is now exact we can divide by multiplying with the modular inverse of denominator.
		// This will give us the correct result modulo 2^256. Since the preconditions guarantee that the outcome is
		// less than 2^256, this is the final result. We don't need to compute the high bits of the result and prod1
		// is no longer required.
		result = prod0.Mul(prod0, inverse)
	}
	return
}

func mulShiftRoundDown(x, y *big.Int, offset uint) *big.Int {
	prod0, prod1 := prods(x, y)
	result := new(big.Int)
	if prod0.Sign() != 0 {
		result = result.Rsh(prod0, offset)
	}
	if prod1.Sign() != 0 {
		if prod1.Cmp(new(big.Int).Lsh(constants.BigOne, offset)) >= 0 {
			panic("mulShiftRoundDown overflow")
		}
		result = result.Add(result, prod1.Lsh(prod1, 256-offset))
	}
	return result
}

func mulShiftRoundUp(x, y *big.Int, offset uint) *big.Int {
	result := mulShiftRoundDown(x, y, offset)
	rem := new(big.Int).Mul(x, y)
	if rem.Mod(rem, new(big.Int).Lsh(constants.BigOne, offset)).Sign() != 0 {
		result = result.Add(result, constants.BigOne)
	}
	return result
}

func prods(x, y *big.Int) (prod0, prod1 *big.Int) {
	prod0 = new(big.Int).Mul(x, y)
	rem := new(big.Int).Mod(prod0, math.MaxBig256)
	if rem.Cmp(prod0) < 0 {
		rem = rem.Sub(rem, constants.BigOne)
	}
	prod1 = rem.Sub(rem, prod0)
	return
}
