package ambient

import (
	"math"
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/solidity"
)

func inflateLiquiditySeed(seed *big.Int, growth uint64) *big.Int {
	num := new(big.Int).Mul(seed, new(big.Int).Add(fixedPointQ48, new(big.Int).SetUint64(growth)))
	inflated := num.Rsh(num, 48)
	if inflated.Cmp(solidity.MaxUint128) > 0 {
		return inflated.Set(solidity.MaxUint128)
	}
	return inflated
}

func compoundDivide(inflated *big.Int, seed *big.Int) uint64 {
	solidity.Require(inflated.Cmp(solidity.MaxUint208) < 0 && inflated.Cmp(seed) >= 0)

	one := new(big.Int).Set(fixedPointQ48)
	num := new(big.Int).Lsh(inflated, 48)
	z := new(big.Int).Div(num, seed)
	z.Sub(z, one)
	if z.Cmp(one) >= 0 {
		return one.Uint64()
	}
	return z.Uint64()
}

func approxSqrtCompound(x64 uint64) uint64 {
	x := big.NewInt(int64(x64))
	solidity.Require(x.Cmp(fixedPointQ48) < 0)

	sq := new(big.Int).Mul(x, x)
	sq.Rsh(sq, 48)
	linear := new(big.Int).Rsh(x, 1)
	quad := new(big.Int).Rsh(sq, 3)

	return linear.Sub(linear, quad).Uint64()
}

func compoundPrice(price *big.Int, growth uint64, shiftUp bool) *big.Int {
	one := new(big.Int).Set(fixedPointQ48)
	multFactor := one.Add(one, big.NewInt(int64(growth)))

	if shiftUp {
		num := new(big.Int).Mul(price, multFactor)
		return num.Rsh(num, 48).Add(num, constants.BigOne)
	}
	num := new(big.Int).Lsh(price, 48)
	return num.Div(num, multFactor)
}

func compoundStack(x uint64, y uint64) uint64 {
	one := new(big.Int).Set(fixedPointQ48)
	num := new(big.Int).Mul(new(big.Int).Add(one, big.NewInt(int64(x))), new(big.Int).Add(one, big.NewInt(int64(y))))
	term := num.Rsh(num, 48)
	z := term.Sub(term, one)
	if z.Cmp(solidity.MaxUint64) >= 0 {
		return math.MaxUint64
	}
	return z.Uint64()
}

func compoundShrink(val uint64, deflator uint64) uint64 {
	one := new(big.Int).Set(fixedPointQ48)
	mulFactor := new(big.Int).Add(one, big.NewInt(int64(deflator)))
	num := new(big.Int).Lsh(big.NewInt(int64(val)), 48)
	return num.Div(num, mulFactor).Uint64()
}
