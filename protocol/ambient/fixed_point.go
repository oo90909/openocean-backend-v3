package ambient

import (
	"math/big"

	"backend.v3/pkg/solidity"
)

var (
	fixedPointQ48, _  = new(big.Int).SetString("1000000000000", 16)
	fixedPointQ128, _ = new(big.Int).SetString("100000000000000000000000000000000", 16)
)

func mulQ64(x, y *big.Int) *big.Int {
	z := new(big.Int).Mul(x, y)
	return z.Rsh(z, 64)
}

func divQ64(x, y *big.Int) *big.Int {
	z := new(big.Int).Set(x)
	return z.Lsh(z, 64).Quo(z, y)
}

func mulQ48(x *big.Int, y *big.Int) *big.Int {
	r := new(big.Int).Mul(x, y)
	return r.Rsh(r, 48)
}

func recipQ64(x *big.Int) *big.Int {
	r := new(big.Int).Div(fixedPointQ128, x)
	solidity.Require(r.Cmp(solidity.MaxUint128) <= 0)
	return r
}
