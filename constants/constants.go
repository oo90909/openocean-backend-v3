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
	BigOne    = big.NewInt(1)
	BigTwo    = big.NewInt(2)
	BigPows   = make(map[uint8]*big.Int)
)

var (
	Deadline = big.NewInt(4294967295)
)

var (
	Q96  = new(big.Int).Exp(big.NewInt(2), big.NewInt(96), nil)
	Q192 = new(big.Int).Exp(Q96, big.NewInt(2), nil)
)

func init() {
	for i := uint8(0); i <= 36; i++ {
		BigPows[i] = new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(i)), nil)
	}
}
