package constants

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

const (
	PairSep = "_"
)

var (
	EthAddress   = common.HexToAddress("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	ZeroAddress  = common.HexToAddress("0x0000000000000000000000000000000000000000")
	MaticAddress = common.HexToAddress("0x0000000000000000000000000000000000001010")
)

var (
	BigNegOne = big.NewInt(-1)
	BigZero   = big.NewInt(0)
	BigPows   = make(map[int]*big.Int)
)

func init() {
	for i := 1; i <= 36; i++ {
		BigPows[i] = big.NewInt(1).Exp(big.NewInt(10), big.NewInt(int64(i)), nil)
	}
}
