package gambit

import (
	"math/big"

	"backend.v3/constants"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/math"
	"github.com/ethereum/go-ethereum/crypto"
)

var (
	SWAP_IMPACT_EXPONENT_FACTOR_KEY        = hashString("SWAP_IMPACT_EXPONENT_FACTOR")
	SWAP_IMPACT_FACTOR_KEY                 = hashString("SWAP_IMPACT_FACTOR")
	MAX_UI_FEE_FACTOR                      = hashString("MAX_UI_FEE_FACTOR")
	SWAP_IMPACT_POOL_AMOUNT_KEY            = hashString("SWAP_IMPACT_POOL_AMOUNT")
	SWAP_FEE_FACTOR_KEY                    = hashString("SWAP_FEE_FACTOR")
	POOL_AMOUNT_KEY                        = hashString("POOL_AMOUNT")
	VIRTUAL_MARKET_ID_KEY                  = hashString("VIRTUAL_MARKET_ID")
	VIRTUAL_INVENTORY_FOR_SWAPS_KEY        = hashString("VIRTUAL_INVENTORY_FOR_SWAPS")
	ESTIMATED_GAS_FEE_BASE_AMOUNT          = hashString("ESTIMATED_GAS_FEE_BASE_AMOUNT")
	ESTIMATED_GAS_FEE_MULTIPLIER_FACTOR    = hashString("ESTIMATED_GAS_FEE_MULTIPLIER_FACTOR")
	SINGLE_SWAP_GAS_LIMIT_KEY              = hashString("SINGLE_SWAP_GAS_LIMIT")
	SWAP_ORDER_GAS_LIMIT_KEY               = hashString("SWAP_ORDER_GAS_LIMIT")
	ESTIMATED_GAS_FEE_BASE_AMOUNT_V2_1_KEY = hashString("ESTIMATED_GAS_FEE_BASE_AMOUNT_V2_1")
	ESTIMATED_GAS_FEE_PER_ORACLE_PRICE_KEY = hashString("ESTIMATED_GAS_FEE_PER_ORACLE_PRICE")
)

var (
	x0, _  = new(big.Int).SetString("128000000000000000000", 10)                                    // 2^7
	a0, _  = new(big.Int).SetString("38877084059945950922200000000000000000000000000000000000", 10) // e^(x0) (no decimals)
	x1, _  = new(big.Int).SetString("64000000000000000000", 10)                                     // 2^6
	a1, _  = new(big.Int).SetString("6235149080811616882910000000", 10)                             // e^(x1) (no decimals)
	x2, _  = new(big.Int).SetString("3200000000000000000000", 10)                                   // 2^5
	a2, _  = new(big.Int).SetString("7896296018268069516100000000000000", 10)                       // e^(x2)
	x3, _  = new(big.Int).SetString("1600000000000000000000", 10)                                   // 2^4
	a3, _  = new(big.Int).SetString("888611052050787263676000000", 10)                              // e^(x3)
	x4, _  = new(big.Int).SetString("800000000000000000000", 10)                                    // 2^3
	a4, _  = new(big.Int).SetString("298095798704172827474000", 10)                                 // e^(x4)
	x5, _  = new(big.Int).SetString("400000000000000000000", 10)                                    // 2^2
	a5, _  = new(big.Int).SetString("5459815003314423907810", 10)                                   // e^(x5)
	x6, _  = new(big.Int).SetString("200000000000000000000", 10)                                    // 2^1
	a6, _  = new(big.Int).SetString("738905609893065022723", 10)                                    // e^(x6)
	x7, _  = new(big.Int).SetString("100000000000000000000", 10)                                    // 2^0
	a7, _  = new(big.Int).SetString("271828182845904523536", 10)                                    // e^(x7)
	x8, _  = new(big.Int).SetString("50000000000000000000", 10)                                     // 2^-1
	a8, _  = new(big.Int).SetString("164872127070012814685", 10)                                    // e^(x8)
	x9, _  = new(big.Int).SetString("25000000000000000000", 10)                                     // 2^-2
	a9, _  = new(big.Int).SetString("128402541668774148407", 10)                                    // e^(x9)
	x10, _ = new(big.Int).SetString("12500000000000000000", 10)                                     // 2^-3
	a10, _ = new(big.Int).SetString("113314845306682631683", 10)                                    // e^(x10)
	x11, _ = new(big.Int).SetString("6250000000000000000", 10)                                      // 2^-4
	a11, _ = new(big.Int).SetString("106449445891785942956", 10)                                    // e^(x11)

	ln36LowerBound = new(big.Int).Sub(constants.BigPows[18], big.NewInt(100000000000000000))
	ln36UpperBound = new(big.Int).Add(constants.BigPows[18], big.NewInt(100000000000000000))

	minNaturalExponent, _ = new(big.Int).SetString("-41000000000000000000", 10)
	maxNaturalExponent, _ = new(big.Int).SetString("130000000000000000000", 10)

	maxPowRelativeError = big.NewInt(10000)

	maxInRatio, _ = new(big.Int).SetString("300000000000000000", 10)

	ampPrecision = constants.BigPows[3]

	maxLimit = new(big.Int).Sub(new(big.Int).Lsh(constants.BigOne, 255), constants.BigOne)
)

func poolAmountKey(token common.Address, poolId common.Address) [32]byte {
	return hashData([]string{"bytes32", "address", "address"}, []interface{}{POOL_AMOUNT_KEY, poolId, token})
}

func virtualInventoryForSwapsKey(virtualMarketId [32]byte, is bool) [32]byte {
	return hashData([]string{"bytes32", "bytes32", "bool"}, []interface{}{VIRTUAL_INVENTORY_FOR_SWAPS_KEY, virtualMarketId, is})
}

func swapImpactFactorKey(isPositive bool, poolId common.Address) [32]byte {
	return hashData([]string{"bytes32", "address", "bool"}, []interface{}{SWAP_IMPACT_FACTOR_KEY, poolId, isPositive})
}

func swapImpactExponentFactorKey(poolId common.Address) [32]byte {
	return hashData([]string{"bytes32", "address"}, []interface{}{SWAP_IMPACT_EXPONENT_FACTOR_KEY, poolId})
}

func swapImpactPoolAmountKey(token common.Address, poolId common.Address) [32]byte {
	return hashData([]string{"bytes32", "address", "address"}, []interface{}{SWAP_IMPACT_POOL_AMOUNT_KEY, poolId, token})
}

func uiFeeFactorKey(account common.Address) [32]byte {
	return hashData([]string{"address"}, []interface{}{account})
}

func swapFeeFactorKey(forPositiveImpact bool, poolId common.Address) [32]byte {
	return hashData([]string{"bytes32", "address", "bool"}, []interface{}{SWAP_FEE_FACTOR_KEY, poolId, forPositiveImpact})
}

func hashString(key string) [32]byte {
	return hashData([]string{"string"}, []interface{}{key})
}

func hashData(dataTypes []string, dataValues []interface{}) [32]byte {
	arguments := make(abi.Arguments, len(dataTypes))
	for i, t := range dataTypes {
		typ, _ := abi.NewType(t, "", nil)
		// if err != nil {
		// 	return []byte
		// }
		arguments[i] = abi.Argument{Type: typ}
	}
	bytes, _ := arguments.Pack(dataValues...)
	hash := crypto.Keccak256Hash(bytes)
	return hash
}

func pow(x, y *big.Int) *big.Int {
	if y.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Set(constants.BigPows[18])
	}
	if x.Cmp(constants.BigZero) == 0 {
		return new(big.Int)
	}

	xy := new(big.Int)
	one := constants.BigPows[18]
	if x.Cmp(ln36LowerBound) > 0 && x.Cmp(ln36UpperBound) < 0 {
		lx := ln36(x)
		q, r := lx.QuoRem(lx, one, new(big.Int))
		xy = xy.Add(q.Mul(q, y), r.Mul(r, y).Quo(r, one))
	} else {
		xy = xy.Mul(ln(x), y)
	}
	xy = xy.Quo(xy, one)

	return exp(xy)
}

func exp(x *big.Int) *big.Int {
	if x.Cmp(minNaturalExponent) < 0 || x.Cmp(maxNaturalExponent) > 0 {
		panic("exp: invalid exponent")
	}
	if x.Cmp(constants.BigZero) < 0 {
		return new(big.Int).Quo(constants.BigPows[36], exp(new(big.Int).Neg(x)))
	}

	an := new(big.Int)
	if x.Cmp(x0) >= 0 {
		x = new(big.Int).Sub(x, x0)
		an.Set(a0)
	} else if x.Cmp(x1) >= 0 {
		x = new(big.Int).Sub(x, x1)
		an.Set(a1)
	} else {
		an.SetInt64(1)
	}
	x = new(big.Int).Mul(x, big.NewInt(100))

	one := constants.BigPows[20]
	r := new(big.Int).Set(one)
	if x.Cmp(x2) >= 0 {
		x = x.Sub(x, x2)
		r = r.Mul(r, a2).Quo(r, one)
	}
	if x.Cmp(x3) >= 0 {
		x = x.Sub(x, x3)
		r = r.Mul(r, a3).Quo(r, one)
	}
	if x.Cmp(x4) >= 0 {
		x = x.Sub(x, x4)
		r = r.Mul(r, a4).Quo(r, one)
	}
	if x.Cmp(x5) >= 0 {
		x = x.Sub(x, x5)
		r = r.Mul(r, a5).Quo(r, one)
	}
	if x.Cmp(x6) >= 0 {
		x = x.Sub(x, x6)
		r = r.Mul(r, a6).Quo(r, one)
	}
	if x.Cmp(x7) >= 0 {
		x = x.Sub(x, x7)
		r = r.Mul(r, a7).Quo(r, one)
	}
	if x.Cmp(x8) >= 0 {
		x = x.Sub(x, x8)
		r = r.Mul(r, a8).Quo(r, one)
	}
	if x.Cmp(x9) >= 0 {
		x = x.Sub(x, x9)
		r = r.Mul(r, a9).Quo(r, one)
	}

	sum := new(big.Int).Add(one, x)
	term := new(big.Int).Set(x)

	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(2))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(3))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(4))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(5))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(6))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(7))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(8))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(9))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(10))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(11))
	sum = sum.Add(sum, term)
	term = term.Mul(term, x).Quo(term, one).Quo(term, big.NewInt(12))
	sum = sum.Add(sum, term)

	return r.Mul(r, sum).Quo(r, one).Mul(r, an).Quo(r, big.NewInt(100))
}

func ln36(x *big.Int) *big.Int {
	x = new(big.Int).Mul(x, constants.BigPows[18])

	one := constants.BigPows[36]
	z := new(big.Int).Sub(x, one)
	z = z.Mul(z, one).Quo(z, new(big.Int).Add(x, one))
	zs := new(big.Int).Mul(z, z)
	zs = zs.Quo(zs, one)

	sum := new(big.Int).Set(z)

	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(3)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(5)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(7)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(9)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(11)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(13)))
	z = z.Mul(z, zs).Quo(z, one)
	sum = sum.Add(sum, new(big.Int).Quo(z, big.NewInt(15)))

	return sum.Mul(sum, constants.BigTwo)
}

func ln(a *big.Int) *big.Int {
	if a.Cmp(constants.BigZero) < 0 {
		return new(big.Int).Neg(ln(new(big.Int).Quo(constants.BigPows[36], a)))
	}

	sum := new(big.Int)
	if a.Cmp(new(big.Int).Mul(a0, constants.BigPows[18])) >= 0 {
		a = new(big.Int).Quo(a, a0)
		sum = sum.Add(sum, x0)
	}
	if a.Cmp(new(big.Int).Mul(a1, constants.BigPows[18])) >= 0 {
		a = new(big.Int).Quo(a, a1)
		sum = sum.Add(sum, x1)
	}

	sum = sum.Mul(sum, big.NewInt(100))
	a = new(big.Int).Mul(a, big.NewInt(100))
	one := constants.BigPows[20]
	if a.Cmp(a2) >= 0 {
		a = a.Mul(a, one).Quo(a, a2)
		sum = sum.Add(sum, x2)
	}
	if a.Cmp(a3) >= 0 {
		a = a.Mul(a, one).Quo(a, a3)
		sum = sum.Add(sum, x3)
	}
	if a.Cmp(a4) >= 0 {
		a = a.Mul(a, one).Quo(a, a4)
		sum = sum.Add(sum, x4)
	}
	if a.Cmp(a5) >= 0 {
		a = a.Mul(a, one).Quo(a, a5)
		sum = sum.Add(sum, x5)
	}
	if a.Cmp(a6) >= 0 {
		a = a.Mul(a, one).Quo(a, a6)
		sum = sum.Add(sum, x6)
	}
	if a.Cmp(a7) >= 0 {
		a = a.Mul(a, one).Quo(a, a7)
		sum = sum.Add(sum, x7)
	}
	if a.Cmp(a8) >= 0 {
		a = a.Mul(a, one).Quo(a, a8)
		sum = sum.Add(sum, x8)
	}
	if a.Cmp(a9) >= 0 {
		a = a.Mul(a, one).Quo(a, a9)
		sum = sum.Add(sum, x9)
	}
	if a.Cmp(a10) >= 0 {
		a = a.Mul(a, one).Quo(a, a10)
		sum = sum.Add(sum, x10)
	}
	if a.Cmp(a11) >= 0 {
		a = a.Mul(a, one).Quo(a, a11)
		sum = sum.Add(sum, x11)
	}

	z := new(big.Int).Sub(a, one)
	z = z.Mul(z, one).Quo(z, new(big.Int).Add(a, one))
	zs := new(big.Int).Mul(z, z)
	zs = zs.Quo(zs, one)

	serialSum := new(big.Int).Set(z)

	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(3)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(5)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(7)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(9)))
	z = z.Mul(z, zs).Quo(z, one)
	serialSum = serialSum.Add(serialSum, new(big.Int).Quo(z, big.NewInt(11)))

	serialSum = serialSum.Mul(serialSum, constants.BigTwo)

	return sum.Add(sum, serialSum).Quo(sum, big.NewInt(100))
}

func mulDivF(x, y, z *big.Int) (*big.Int, error) {
	hi, lo := mul512(x, y)
	if hi.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Div(lo, z), nil
	}
	if hi.Cmp(z) >= 0 {
		return nil, errOverflow
	}

	m := mulMod(x, y, z)
	hi, lo = sub512(hi, lo, m)
	if hi.Cmp(constants.BigZero) == 0 {
		return new(big.Int).Div(lo, z), nil
	}

	p := u256(new(big.Int).Sub(constants.BigZero, z))
	p = p.And(p, z)
	q := div512(hi, lo, p)
	r := inv256(new(big.Int).Div(z, p))
	return u256(q.Mul(q, r)), nil
}

func mul512(x, y *big.Int) (p, q *big.Int) {
	p = mulMod(x, y, math.MaxBig256)
	q = u256(new(big.Int).Mul(x, y))
	if p.Cmp(q) >= 0 {
		return p.Sub(p, q), q
	}
	p = u256(p.Sub(p, q))
	return p.Sub(p, constants.BigOne), q
}

func sub512(hi, lo, y *big.Int) (*big.Int, *big.Int) {
	if lo.Cmp(y) >= 0 {
		return hi, new(big.Int).Sub(lo, y)
	}
	return new(big.Int).Sub(hi, constants.BigOne), u256(new(big.Int).Sub(lo, y))
}

func div512(hi, lo, pow *big.Int) *big.Int {
	r := u256(new(big.Int).Sub(constants.BigZero, pow))
	r = u256(r.Div(r, pow).Add(r, constants.BigOne))
	r = u256(r.Mul(hi, r)).Or(r, new(big.Int).Div(lo, pow))
	return r
}

func inv256(d *big.Int) *big.Int {
	x := big.NewInt(1)
	for i := 0; i < 8; i++ {
		x = u256(x.Mul(x, u256(new(big.Int).Sub(big.NewInt(2), u256(new(big.Int).Mul(x, d))))))
	}
	return x
}

func mulMod(x, y, z *big.Int) *big.Int {
	r := new(big.Int).Set(x)
	return u256(r.Mul(r, y).Mod(r, z))
}

func u256(v *big.Int) *big.Int {
	if v.Cmp(constants.BigZero) < 0 || v.Cmp(math.MaxBig256) > 0 {
		// if overflow
		return math.U256(v)
	}
	return v
}
