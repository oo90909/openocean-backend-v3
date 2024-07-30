package maverick

import (
	"math/big"

	"backend.v3/constants"
)

func getTickSqrtPriceAndL2(reserveA, reserveB, sqrtLowerTickPrice, sqrtUpperTickPrice *big.Int) (*big.Int, *big.Int) {
	liquidity := getTickL2(reserveA, reserveB, sqrtLowerTickPrice, sqrtUpperTickPrice)
	if reserveA.Cmp(constants.BigZero) == 0 {
		return sqrtLowerTickPrice, liquidity
	}
	if reserveB.Cmp(constants.BigZero) == 0 {
		return sqrtUpperTickPrice, liquidity
	}
	lower := mulDown(liquidity, sqrtLowerTickPrice)
	upper := divDown(liquidity, sqrtUpperTickPrice)
	sqrtPrice := sqrt2(new(big.Int).Mul(One, divDown(lower.Add(reserveA, lower), upper.Add(reserveB, upper))))
	sqrtPrice = bigMin(bigMax(sqrtPrice, sqrtLowerTickPrice), sqrtUpperTickPrice)
	return sqrtPrice, liquidity
}

func getTickL2(reserveA, reserveB, sqrtLowerTickPrice, sqrtUpperTickPrice *big.Int) *big.Int {
	var shift uint
	if new(big.Int).Rsh(reserveA, 78).Cmp(constants.BigZero) == 0 && new(big.Int).Rsh(reserveB, 78).Cmp(constants.BigZero) == 0 {
		shift = 57
		reserveA = new(big.Int).Lsh(reserveA, shift)
		reserveB = new(big.Int).Lsh(reserveB, shift)
	}

	b := new(big.Int).Add(divDown(reserveA, sqrtUpperTickPrice), mulDown(reserveB, sqrtLowerTickPrice))
	if reserveA.Cmp(constants.BigZero) == 0 || reserveB.Cmp(constants.BigZero) == 0 {
		result := new(big.Int).Sub(sqrtUpperTickPrice, sqrtLowerTickPrice)
		result = mulDiv(b, sqrtUpperTickPrice, result, false)
		result = result.Rsh(result, shift)
		return result
	}
	b = b.Rsh(b, 1)
	diff := new(big.Int).Sub(sqrtUpperTickPrice, sqrtLowerTickPrice)
	result := mulDiv(mulFloor(reserveB, reserveA), diff, sqrtUpperTickPrice, false)
	result = sqrt2(result.Add(result, mulFloor(b, b)))
	result = mulDiv(result.Add(b, result.Mul(result, constants.BigPows[9])), sqrtUpperTickPrice, diff, false)
	result = result.Rsh(result, shift)
	return result
}

func sqrt2(x *big.Int) *big.Int {
	if x.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	}

	guess := new(big.Int).Set(x)
	result := big.NewInt(181)
	aux := new(big.Int)
	for _, power := range []int64{64, 32, 16, 8} {
		if guess.Cmp(aux.Lsh(constants.BigOne, uint(power*2)+8)) >= 0 {
			guess.Rsh(guess, uint(power*2))
			result.Lsh(result, uint(power))
		}
	}

	result = result.Mul(result, guess.Add(guess, big.NewInt(65536))).Rsh(result, 18)
	roundDown := new(big.Int)
	for i := 0; i < 7; i++ {
		roundDown.Quo(x, result)
		result.Add(result, roundDown).Rsh(result, 1)
	}
	if result.Cmp(roundDown.Quo(x, result)) > 0 {
		return result.Sub(result, constants.BigOne)
	}
	return result
}

func remainingBinInputSpaceGivenOutput(liquidity, output, sqrtPrice *big.Int, tokenAIn bool) *big.Int {
	out := new(big.Int)
	if liquidity.Cmp(constants.BigZero) != 0 {
		out = divUp(output, liquidity)
	}
	if tokenAIn {
		return mulDivUp(output, sqrtPrice, out.Sub(inv(sqrtPrice), out))
	}
	return divUp(output, mulDown(sqrtPrice, out.Sub(sqrtPrice, out)))
}

func amountToBinNetOfProtocolFee(input, feeBasis, protocolFee *big.Int) *big.Int {
	r := new(big.Int).Set(input)
	if protocolFee.Cmp(constants.BigZero) != 0 {
		r = clip(input, mulDivUp(feeBasis, protocolFee, constants.BigPows[3]))
	}
	return r
}

func divDown(x, y *big.Int) *big.Int {
	return divDownFixed(x, y)
}

func divUp(x, y *big.Int) *big.Int {
	return mulDivUp(x, One, y)
}

func mulDown(x, y *big.Int) *big.Int {
	return mulDownFixed(x, y)
}

func mulFloor(x, y *big.Int) *big.Int {
	return mulDiv(x, y, One, false)
}

func mulDivUp(x, y, d *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	if r.Cmp(constants.BigZero) != 0 {
		r = r.Sub(r, constants.BigOne).Quo(r, d).Add(r, constants.BigOne)
	}
	return r
}

func invCeil(x *big.Int) *big.Int {
	r := new(big.Int).Sub(constants.BigPows[36], constants.BigOne)
	return r.Quo(r, x).Add(r, constants.BigOne)
}

// func floorD8(x *big.Int) *big.Int {
// 	r, mod := new(big.Int).QuoRem(x, constants.BigPows[8], new(big.Int))
// 	if x.Cmp(constants.BigZero) < 0 && mod.Cmp(constants.BigZero) != 0 {
// 		r = r.Sub(r, constants.BigOne)
// 	}
// 	return r
// }
