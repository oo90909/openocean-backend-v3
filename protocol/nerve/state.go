package nerve

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

type nerveState struct {
	InitialA     *big.Int
	FutureA      *big.Int
	InitialATime *big.Int
	FutureATime  *big.Int
	SwapFee      *big.Int
	LpToken      common.Address
}
