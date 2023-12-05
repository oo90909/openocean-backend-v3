package trade

import (
	"math/big"

	"backend.v3/constants"
)

type CallDistribution *big.Int

var (
	CallDistributionAll    CallDistribution = constants.BigZero
	CallDistributionDirect CallDistribution = new(big.Int).Add(new(big.Int).Lsh(constants.BigOne, 128), constants.BigOne) // (1<<128)+1
)

type CallsBuilder struct {
}
