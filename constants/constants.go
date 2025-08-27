package constants

import (
	"math/big"
	"time"

	"backend.v3/abis"
	"github.com/KyberNetwork/int256"
	"github.com/ethereum/go-ethereum/common"
	"github.com/holiman/uint256"
)

const (
	PairSep = "_"
)

var (
	EthAddress   = common.HexToAddress("0xEeeeeEeeeEeEeeEeEeEeeEEEeeeeEeeeeeeeEEeE")
	ZeroAddress  = common.HexToAddress("0x0000000000000000000000000000000000000000")
	MaticAddress = common.HexToAddress("0x0000000000000000000000000000000000001010")
	DeadAddress  = common.HexToAddress("0xDeadDeAddeAddEAddeadDEaDDEAdDeaDDeAD0000")

	ZeroAddressHex = ZeroAddress.Hex()
	EthAddressHex  = EthAddress.Hex()

	FeeCollector  = common.HexToAddress("0x922164BBBd36Acf9E854AcBbF32faCC949fCAEef")
	RebateAccount = FeeCollector

	PancakePermit2 = common.HexToAddress("0x31c2F6fcFf4F8759b3Bd5Bf0e1084A055615c768")
)

var (
	ChainlinkAnswerUpdatedEventId = common.HexToHash("0x0559884fd3a460db3073b7fc896cc77986f16e378210ded43186175bf646fc5f")
)

var (
	BigNegOne = big.NewInt(-1)           // -1
	BigZero   = big.NewInt(0)            // 0
	BigOne    = big.NewInt(1)            // 1
	BigTwo    = big.NewInt(2)            // 2
	BigPows   = make(map[uint8]*big.Int) // 10 ** (0 ~ 36)

	FloatOne = big.NewFloat(1)

	FeeDenominator = big.NewInt(10000)
)

var (
	U256Zero = uint256.NewInt(0)
	U256One  = uint256.NewInt(1)
	U256Two  = uint256.NewInt(2)
	U256Pows = make(map[uint8]*abis.Uint256) // 10 ** (0 ~ 36)

	MaxU256 = uint256.MustFromHex("0xffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffffff")
)

var (
	I256Hundred = int256.NewInt(100)
	I256Pows    = make(map[uint8]*abis.Int256) // 10 ** (0 ~ 36)
	I256Counts  = make(map[uint8]*abis.Int256) // 0 ~ 36
)

var (
	Deadline     = big.NewInt(4294967295)
	DeadlineTime = time.Unix(Deadline.Int64(), 0)
)

var (
	Q96        = new(big.Int).Exp(big.NewInt(2), big.NewInt(96), nil)
	Q192       = new(big.Int).Exp(Q96, big.NewInt(2), nil)
	MaxUint112 = new(big.Int).Sub(new(big.Int).Lsh(BigOne, 112), BigOne)
	MaxUint160 = new(big.Int).Sub(new(big.Int).Exp(big.NewInt(2), big.NewInt(160), nil), BigOne)
)

var (
	Q96U256        = uint256.MustFromBig(Q96)
	MaxUint160U256 = uint256.MustFromBig(MaxUint160)
)

func init() {
	for i := uint8(0); i <= 36; i++ {
		BigPows[i] = new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(i)), nil)
		U256Pows[i] = uint256.MustFromBig(BigPows[i])
		I256Pows[i] = int256.MustFromBig(BigPows[i])
		I256Counts[i] = int256.NewInt(int64(i))
	}
}
