package ambient

import (
	"math/big"

	"backend.v3/constants"
	"backend.v3/pkg/solidity"
)

func addLiquidity(x, y *big.Int) *big.Int {
	z := new(big.Int).Add(x, y)
	solidity.Require(z.Cmp(solidity.MaxUint128) <= 0)
	return z
}

func netLotsOnLiquidity(incrLots *big.Int, decrLots *big.Int) *big.Int {
	return new(big.Int).Sub(lotsToLiquidity(incrLots), lotsToLiquidity(decrLots))
}

func lotsToLiquidity(lots *big.Int) *big.Int {
	if lots == nil {
		return new(big.Int)
	}
	realLots := new(big.Int).And(lots, new(big.Int).Not(constants.BigOne))
	return realLots.Lsh(solidity.U128(realLots), 10)
}

func addDelta(x *big.Int, y *big.Int) *big.Int {
	r := new(big.Int).Add(x, y)
	solidity.Require(r.Cmp(constants.BigZero) >= 0 && r.Cmp(solidity.MaxUint128) <= 0)
	return r
}
