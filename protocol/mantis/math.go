package mantis

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/common/math"
)

func asBigInt(v string) *big.Int {
	b, _ := new(big.Int).SetString(v, 0)
	return b
}

var (
	maxPower, _ = new(big.Int).SetString("2454971259878909886679", 10)
	minPower, _ = new(big.Int).SetString("-818323753292969962227", 10)
	ln2, _      = new(big.Int).SetString("0xb17217f7d1cf79ac", 0)
	one, _      = new(big.Int).SetString("0x10000000000000000", 0)

	pars = []*big.Int{
		asBigInt("0xb17217f7d1cf79ab"),
		asBigInt("0x3d7f7bff058b1d50"),
		asBigInt("0xe35846b82505fc5"),
		asBigInt("0x276556df749cee5"),
		asBigInt("0x5761ff9e299cc4"),
		asBigInt("0xa184897c363c3"),
		asBigInt("0xffe5fe2c4586"),
		asBigInt("0x162c0223a5c8"),
		asBigInt("0x1b5253d395e"),
		asBigInt("0x1e4cf5158b"),
		asBigInt("0x1e8cac735"),
		asBigInt("0x1c3bd650"),
		asBigInt("0x1816193"),
		asBigInt("0x131496"),
		asBigInt("0xe1b7"),
		asBigInt("0x9c7"),
	}

	minNlr, _ = new(big.Int).SetString("960000000000000000", 10)
)

func exp(x *big.Int) *big.Int {
	if x.Cmp(maxPower) > 0 {
		panic("exp: too large")
	}
	if x.Cmp(minPower) < 0 {
		return new(big.Int)
	}

	x = mulDiv(x, one, ln2)
	var (
		shift int64
		z     *big.Int
	)
	if x.Cmp(constants.BigZero) >= 0 {
		shift = new(big.Int).Quo(x, one).Int64()
		z = new(big.Int).Mod(x, one)
	} else {
		shift = new(big.Int).Quo(x, one).Int64() - 1
		z = new(big.Int).Neg(x)
		z = z.Mod(z, one).Sub(one, z)
	}

	zpow := new(big.Int).Set(z)
	result := new(big.Int).Set(one)
	for _, par := range pars {
		result = result.Add(result, mulDiv(par, zpow, one))
		zpow = zpow.Mul(zpow, z).Quo(zpow, one)
	}

	if shift >= 0 {
		if new(big.Int).Rsh(result, 256-uint(shift)).Cmp(constants.BigZero) > 0 {
			return new(big.Int).Set(math.MaxBig256)
		}
		return result.Lsh(result, uint(shift))
	}
	return result.Rsh(result, uint(-shift))
}

func slippage(lr, slippageA, slippageN, slippageK *big.Int) *big.Int {
	s := new(big.Int)
	if lr.Cmp(slippageK) <= 0 {
		s = s.Mul(slippageA, negativeExponential(s.Mul(slippageN, lr)))
	} else {
		slippage := new(big.Int).Mul(constants.BigTwo, slippageK)
		s = s.Sub(negativeExponential(new(big.Int).Mul(slippageN, slippageK)), negativeExponential(new(big.Int).Mul(slippageN, lr)))
		s = s.Mul(constants.BigTwo, s)
		if lr.Cmp(slippage) < 0 {
			s = s.Sub(negativeExponential(slippage.Sub(slippage, lr).Mul(slippageN, slippage)), s).Mul(slippageA, s)
		} else {
			s = s.Sub(positiveExponential(slippage.Sub(lr, slippage).Mul(slippageN, slippage)), s).Mul(slippageA, s)
		}
	}
	return s.Div(s, big.NewInt(10))
}

func positiveExponential(x *big.Int) *big.Int {
	x = mulDiv(x, one, constants.BigPows[18])
	return mulDiv(exp(x), constants.BigPows[18], one)
}

func negativeExponential(x *big.Int) *big.Int {
	x = mulDiv(new(big.Int).Neg(x), one, constants.BigPows[18])
	return mulDiv(exp(x), constants.BigPows[18], one)
}

func mulDiv(x, y, d *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	return r.Quo(r, d)
}
