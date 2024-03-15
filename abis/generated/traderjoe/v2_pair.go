// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package traderjoe

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// FeeHelperFeeParameters is an auto generated low-level Go binding around an user-defined struct.
type FeeHelperFeeParameters struct {
	BinStep                  uint16
	BaseFactor               uint16
	FilterPeriod             uint16
	DecayPeriod              uint16
	ReductionFactor          uint16
	VariableFeeControl       *big.Int
	ProtocolShare            uint16
	MaxVolatilityAccumulated *big.Int
	VolatilityAccumulated    *big.Int
	VolatilityReference      *big.Int
	IndexRef                 *big.Int
	Time                     *big.Int
}

// TraderJoeV2PairMetaData contains all meta data concerning the TraderJoeV2Pair contract.
var TraderJoeV2PairMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractILBFactory\",\"name\":\"_factory\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"bp\",\"type\":\"uint256\"}],\"name\":\"BinHelper__BinStepOverflows\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BinHelper__IdOverflows\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__AddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__AddressZeroOrThis\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__AlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"LBPair__CompositionFactorFlawed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__DistributionsOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__FlashLoanCallbackFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__FlashLoanInvalidBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__FlashLoanInvalidToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__InsufficientAmounts\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"LBPair__InsufficientLiquidityBurned\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"LBPair__InsufficientLiquidityMinted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__OnlyFactory\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"LBPair__OnlyFeeRecipient\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__OnlyStrictlyIncreasingId\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newSize\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oracleSize\",\"type\":\"uint256\"}],\"name\":\"LBPair__OracleNewSizeTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__WrongLengths\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"LBToken__BurnExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBToken__BurnFromAddress0\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"accountsLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"idsLength\",\"type\":\"uint256\"}],\"name\":\"LBToken__LengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBToken__MintToAddress0\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"LBToken__SelfApproval\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"LBToken__SpenderNotApproved\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"LBToken__TransferExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBToken__TransferFromOrToAddress0\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBToken__TransferToSelf\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"y\",\"type\":\"int256\"}],\"name\":\"Math128x128__PowerUnderflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"prod1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"denominator\",\"type\":\"uint256\"}],\"name\":\"Math512Bits__MulDivOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"prod1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"offset\",\"type\":\"uint256\"}],\"name\":\"Math512Bits__MulShiftOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"offset\",\"type\":\"uint256\"}],\"name\":\"Math512Bits__OffsetOverflows\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_lookUpTimestamp\",\"type\":\"uint256\"}],\"name\":\"Oracle__LookUpTimestampTooOld\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Oracle__NotInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardUpgradeable__AlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardUpgradeable__ReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"SafeCast__Exceeds112Bits\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"SafeCast__Exceeds128Bits\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"SafeCast__Exceeds24Bits\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"SafeCast__Exceeds40Bits\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TokenHelper__CallFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TokenHelper__NonContract\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TokenHelper__TransferFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TreeMath__ErrorDepthSearch\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feesX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feesY\",\"type\":\"uint256\"}],\"name\":\"CompositionFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"DepositedToBin\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"FeesCollected\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractILBFlashLoanCallback\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"FlashLoan\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"previousSize\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newSize\",\"type\":\"uint256\"}],\"name\":\"OracleSizeIncreased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"ProtocolFeesCollected\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"swapForY\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"volatilityAccumulated\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fees\",\"type\":\"uint256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"}],\"name\":\"TransferBatch\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"TransferSingle\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"WithdrawnFromBin\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_accounts\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_ids\",\"type\":\"uint256[]\"}],\"name\":\"balanceOfBatch\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"batchBalances\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"_ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"_ids\",\"type\":\"uint256[]\"}],\"name\":\"collectFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"collectProtocolFees\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"amountX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"amountY\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"contractILBFactory\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeParameters\",\"outputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"binStep\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"baseFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"filterPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"decayPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"reductionFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"variableFeeControl\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"protocolShare\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"maxVolatilityAccumulated\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"volatilityAccumulated\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"volatilityReference\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"indexRef\",\"type\":\"uint24\"},{\"internalType\":\"uint40\",\"name\":\"time\",\"type\":\"uint40\"}],\"internalType\":\"structFeeHelper.FeeParameters\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"_id\",\"type\":\"uint24\"},{\"internalType\":\"bool\",\"name\":\"_swapForY\",\"type\":\"bool\"}],\"name\":\"findFirstNonEmptyBinId\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractILBFlashLoanCallback\",\"name\":\"_receiver\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"forceDecay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"_id\",\"type\":\"uint24\"}],\"name\":\"getBin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"reserveX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveY\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getGlobalFees\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"feesXTotal\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"feesYTotal\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"feesXProtocol\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"feesYProtocol\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOracleParameters\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"oracleSampleLifetime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oracleSize\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oracleActiveSize\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oracleLastTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oracleId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_timeDelta\",\"type\":\"uint256\"}],\"name\":\"getOracleSampleFrom\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"cumulativeId\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"cumulativeVolatilityAccumulated\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"cumulativeBinCrossed\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReservesAndId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"reserveX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveY\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"activeId\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"_newLength\",\"type\":\"uint16\"}],\"name\":\"increaseOracleLength\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenX\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenY\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"_activeId\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"_sampleLifetime\",\"type\":\"uint16\"},{\"internalType\":\"bytes32\",\"name\":\"_packedFeeParameters\",\"type\":\"bytes32\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"_ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_distributionX\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_distributionY\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"liquidityMinted\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_account\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"_ids\",\"type\":\"uint256[]\"}],\"name\":\"pendingFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"_ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_amounts\",\"type\":\"uint256[]\"}],\"name\":\"safeBatchTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"safeTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_spender\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_approved\",\"type\":\"bool\"}],\"name\":\"setApprovalForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"_packedFeeParameters\",\"type\":\"bytes32\"}],\"name\":\"setFeesParameters\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"_interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_swapForY\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountXOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountYOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenX\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenY\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"}],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// TraderJoeV2PairABI is the input ABI used to generate the binding from.
// Deprecated: Use TraderJoeV2PairMetaData.ABI instead.
var TraderJoeV2PairABI = TraderJoeV2PairMetaData.ABI

// TraderJoeV2Pair is an auto generated Go binding around an Ethereum contract.
type TraderJoeV2Pair struct {
	TraderJoeV2PairCaller     // Read-only binding to the contract
	TraderJoeV2PairTransactor // Write-only binding to the contract
	TraderJoeV2PairFilterer   // Log filterer for contract events
}

// TraderJoeV2PairCaller is an auto generated read-only Go binding around an Ethereum contract.
type TraderJoeV2PairCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV2PairTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TraderJoeV2PairTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV2PairFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TraderJoeV2PairFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV2PairSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TraderJoeV2PairSession struct {
	Contract     *TraderJoeV2Pair  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TraderJoeV2PairCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TraderJoeV2PairCallerSession struct {
	Contract *TraderJoeV2PairCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// TraderJoeV2PairTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TraderJoeV2PairTransactorSession struct {
	Contract     *TraderJoeV2PairTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// TraderJoeV2PairRaw is an auto generated low-level Go binding around an Ethereum contract.
type TraderJoeV2PairRaw struct {
	Contract *TraderJoeV2Pair // Generic contract binding to access the raw methods on
}

// TraderJoeV2PairCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TraderJoeV2PairCallerRaw struct {
	Contract *TraderJoeV2PairCaller // Generic read-only contract binding to access the raw methods on
}

// TraderJoeV2PairTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TraderJoeV2PairTransactorRaw struct {
	Contract *TraderJoeV2PairTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTraderJoeV2Pair creates a new instance of TraderJoeV2Pair, bound to a specific deployed contract.
func NewTraderJoeV2Pair(address common.Address, backend bind.ContractBackend) (*TraderJoeV2Pair, error) {
	contract, err := bindTraderJoeV2Pair(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2Pair{TraderJoeV2PairCaller: TraderJoeV2PairCaller{contract: contract}, TraderJoeV2PairTransactor: TraderJoeV2PairTransactor{contract: contract}, TraderJoeV2PairFilterer: TraderJoeV2PairFilterer{contract: contract}}, nil
}

// NewTraderJoeV2PairCaller creates a new read-only instance of TraderJoeV2Pair, bound to a specific deployed contract.
func NewTraderJoeV2PairCaller(address common.Address, caller bind.ContractCaller) (*TraderJoeV2PairCaller, error) {
	contract, err := bindTraderJoeV2Pair(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairCaller{contract: contract}, nil
}

// NewTraderJoeV2PairTransactor creates a new write-only instance of TraderJoeV2Pair, bound to a specific deployed contract.
func NewTraderJoeV2PairTransactor(address common.Address, transactor bind.ContractTransactor) (*TraderJoeV2PairTransactor, error) {
	contract, err := bindTraderJoeV2Pair(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairTransactor{contract: contract}, nil
}

// NewTraderJoeV2PairFilterer creates a new log filterer instance of TraderJoeV2Pair, bound to a specific deployed contract.
func NewTraderJoeV2PairFilterer(address common.Address, filterer bind.ContractFilterer) (*TraderJoeV2PairFilterer, error) {
	contract, err := bindTraderJoeV2Pair(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairFilterer{contract: contract}, nil
}

// bindTraderJoeV2Pair binds a generic wrapper to an already deployed contract.
func bindTraderJoeV2Pair(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TraderJoeV2PairMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TraderJoeV2Pair *TraderJoeV2PairRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TraderJoeV2Pair.Contract.TraderJoeV2PairCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TraderJoeV2Pair *TraderJoeV2PairRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.TraderJoeV2PairTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TraderJoeV2Pair *TraderJoeV2PairRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.TraderJoeV2PairTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TraderJoeV2Pair *TraderJoeV2PairCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TraderJoeV2Pair.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.contract.Transact(opts, method, params...)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address _account, uint256 _id) view returns(uint256)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) BalanceOf(opts *bind.CallOpts, _account common.Address, _id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "balanceOf", _account, _id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address _account, uint256 _id) view returns(uint256)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) BalanceOf(_account common.Address, _id *big.Int) (*big.Int, error) {
	return _TraderJoeV2Pair.Contract.BalanceOf(&_TraderJoeV2Pair.CallOpts, _account, _id)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address _account, uint256 _id) view returns(uint256)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) BalanceOf(_account common.Address, _id *big.Int) (*big.Int, error) {
	return _TraderJoeV2Pair.Contract.BalanceOf(&_TraderJoeV2Pair.CallOpts, _account, _id)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] _accounts, uint256[] _ids) view returns(uint256[] batchBalances)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) BalanceOfBatch(opts *bind.CallOpts, _accounts []common.Address, _ids []*big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "balanceOfBatch", _accounts, _ids)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] _accounts, uint256[] _ids) view returns(uint256[] batchBalances)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) BalanceOfBatch(_accounts []common.Address, _ids []*big.Int) ([]*big.Int, error) {
	return _TraderJoeV2Pair.Contract.BalanceOfBatch(&_TraderJoeV2Pair.CallOpts, _accounts, _ids)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] _accounts, uint256[] _ids) view returns(uint256[] batchBalances)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) BalanceOfBatch(_accounts []common.Address, _ids []*big.Int) ([]*big.Int, error) {
	return _TraderJoeV2Pair.Contract.BalanceOfBatch(&_TraderJoeV2Pair.CallOpts, _accounts, _ids)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) Factory() (common.Address, error) {
	return _TraderJoeV2Pair.Contract.Factory(&_TraderJoeV2Pair.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) Factory() (common.Address, error) {
	return _TraderJoeV2Pair.Contract.Factory(&_TraderJoeV2Pair.CallOpts)
}

// FeeParameters is a free data retrieval call binding the contract method 0x98c7adf3.
//
// Solidity: function feeParameters() view returns((uint16,uint16,uint16,uint16,uint16,uint24,uint16,uint24,uint24,uint24,uint24,uint40))
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) FeeParameters(opts *bind.CallOpts) (FeeHelperFeeParameters, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "feeParameters")

	if err != nil {
		return *new(FeeHelperFeeParameters), err
	}

	out0 := *abi.ConvertType(out[0], new(FeeHelperFeeParameters)).(*FeeHelperFeeParameters)

	return out0, err

}

// FeeParameters is a free data retrieval call binding the contract method 0x98c7adf3.
//
// Solidity: function feeParameters() view returns((uint16,uint16,uint16,uint16,uint16,uint24,uint16,uint24,uint24,uint24,uint24,uint40))
func (_TraderJoeV2Pair *TraderJoeV2PairSession) FeeParameters() (FeeHelperFeeParameters, error) {
	return _TraderJoeV2Pair.Contract.FeeParameters(&_TraderJoeV2Pair.CallOpts)
}

// FeeParameters is a free data retrieval call binding the contract method 0x98c7adf3.
//
// Solidity: function feeParameters() view returns((uint16,uint16,uint16,uint16,uint16,uint24,uint16,uint24,uint24,uint24,uint24,uint40))
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) FeeParameters() (FeeHelperFeeParameters, error) {
	return _TraderJoeV2Pair.Contract.FeeParameters(&_TraderJoeV2Pair.CallOpts)
}

// FindFirstNonEmptyBinId is a free data retrieval call binding the contract method 0x8f919a83.
//
// Solidity: function findFirstNonEmptyBinId(uint24 _id, bool _swapForY) view returns(uint24)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) FindFirstNonEmptyBinId(opts *bind.CallOpts, _id *big.Int, _swapForY bool) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "findFirstNonEmptyBinId", _id, _swapForY)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FindFirstNonEmptyBinId is a free data retrieval call binding the contract method 0x8f919a83.
//
// Solidity: function findFirstNonEmptyBinId(uint24 _id, bool _swapForY) view returns(uint24)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) FindFirstNonEmptyBinId(_id *big.Int, _swapForY bool) (*big.Int, error) {
	return _TraderJoeV2Pair.Contract.FindFirstNonEmptyBinId(&_TraderJoeV2Pair.CallOpts, _id, _swapForY)
}

// FindFirstNonEmptyBinId is a free data retrieval call binding the contract method 0x8f919a83.
//
// Solidity: function findFirstNonEmptyBinId(uint24 _id, bool _swapForY) view returns(uint24)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) FindFirstNonEmptyBinId(_id *big.Int, _swapForY bool) (*big.Int, error) {
	return _TraderJoeV2Pair.Contract.FindFirstNonEmptyBinId(&_TraderJoeV2Pair.CallOpts, _id, _swapForY)
}

// GetBin is a free data retrieval call binding the contract method 0x0abe9688.
//
// Solidity: function getBin(uint24 _id) view returns(uint256 reserveX, uint256 reserveY)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) GetBin(opts *bind.CallOpts, _id *big.Int) (struct {
	ReserveX *big.Int
	ReserveY *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "getBin", _id)

	outstruct := new(struct {
		ReserveX *big.Int
		ReserveY *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReserveX = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ReserveY = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetBin is a free data retrieval call binding the contract method 0x0abe9688.
//
// Solidity: function getBin(uint24 _id) view returns(uint256 reserveX, uint256 reserveY)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) GetBin(_id *big.Int) (struct {
	ReserveX *big.Int
	ReserveY *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetBin(&_TraderJoeV2Pair.CallOpts, _id)
}

// GetBin is a free data retrieval call binding the contract method 0x0abe9688.
//
// Solidity: function getBin(uint24 _id) view returns(uint256 reserveX, uint256 reserveY)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) GetBin(_id *big.Int) (struct {
	ReserveX *big.Int
	ReserveY *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetBin(&_TraderJoeV2Pair.CallOpts, _id)
}

// GetGlobalFees is a free data retrieval call binding the contract method 0xa582cdaa.
//
// Solidity: function getGlobalFees() view returns(uint128 feesXTotal, uint128 feesYTotal, uint128 feesXProtocol, uint128 feesYProtocol)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) GetGlobalFees(opts *bind.CallOpts) (struct {
	FeesXTotal    *big.Int
	FeesYTotal    *big.Int
	FeesXProtocol *big.Int
	FeesYProtocol *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "getGlobalFees")

	outstruct := new(struct {
		FeesXTotal    *big.Int
		FeesYTotal    *big.Int
		FeesXProtocol *big.Int
		FeesYProtocol *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeesXTotal = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeesYTotal = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.FeesXProtocol = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.FeesYProtocol = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetGlobalFees is a free data retrieval call binding the contract method 0xa582cdaa.
//
// Solidity: function getGlobalFees() view returns(uint128 feesXTotal, uint128 feesYTotal, uint128 feesXProtocol, uint128 feesYProtocol)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) GetGlobalFees() (struct {
	FeesXTotal    *big.Int
	FeesYTotal    *big.Int
	FeesXProtocol *big.Int
	FeesYProtocol *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetGlobalFees(&_TraderJoeV2Pair.CallOpts)
}

// GetGlobalFees is a free data retrieval call binding the contract method 0xa582cdaa.
//
// Solidity: function getGlobalFees() view returns(uint128 feesXTotal, uint128 feesYTotal, uint128 feesXProtocol, uint128 feesYProtocol)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) GetGlobalFees() (struct {
	FeesXTotal    *big.Int
	FeesYTotal    *big.Int
	FeesXProtocol *big.Int
	FeesYProtocol *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetGlobalFees(&_TraderJoeV2Pair.CallOpts)
}

// GetOracleParameters is a free data retrieval call binding the contract method 0x55182894.
//
// Solidity: function getOracleParameters() view returns(uint256 oracleSampleLifetime, uint256 oracleSize, uint256 oracleActiveSize, uint256 oracleLastTimestamp, uint256 oracleId, uint256 min, uint256 max)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) GetOracleParameters(opts *bind.CallOpts) (struct {
	OracleSampleLifetime *big.Int
	OracleSize           *big.Int
	OracleActiveSize     *big.Int
	OracleLastTimestamp  *big.Int
	OracleId             *big.Int
	Min                  *big.Int
	Max                  *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "getOracleParameters")

	outstruct := new(struct {
		OracleSampleLifetime *big.Int
		OracleSize           *big.Int
		OracleActiveSize     *big.Int
		OracleLastTimestamp  *big.Int
		OracleId             *big.Int
		Min                  *big.Int
		Max                  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.OracleSampleLifetime = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.OracleSize = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.OracleActiveSize = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.OracleLastTimestamp = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.OracleId = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.Min = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.Max = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetOracleParameters is a free data retrieval call binding the contract method 0x55182894.
//
// Solidity: function getOracleParameters() view returns(uint256 oracleSampleLifetime, uint256 oracleSize, uint256 oracleActiveSize, uint256 oracleLastTimestamp, uint256 oracleId, uint256 min, uint256 max)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) GetOracleParameters() (struct {
	OracleSampleLifetime *big.Int
	OracleSize           *big.Int
	OracleActiveSize     *big.Int
	OracleLastTimestamp  *big.Int
	OracleId             *big.Int
	Min                  *big.Int
	Max                  *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetOracleParameters(&_TraderJoeV2Pair.CallOpts)
}

// GetOracleParameters is a free data retrieval call binding the contract method 0x55182894.
//
// Solidity: function getOracleParameters() view returns(uint256 oracleSampleLifetime, uint256 oracleSize, uint256 oracleActiveSize, uint256 oracleLastTimestamp, uint256 oracleId, uint256 min, uint256 max)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) GetOracleParameters() (struct {
	OracleSampleLifetime *big.Int
	OracleSize           *big.Int
	OracleActiveSize     *big.Int
	OracleLastTimestamp  *big.Int
	OracleId             *big.Int
	Min                  *big.Int
	Max                  *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetOracleParameters(&_TraderJoeV2Pair.CallOpts)
}

// GetOracleSampleFrom is a free data retrieval call binding the contract method 0xa21635a7.
//
// Solidity: function getOracleSampleFrom(uint256 _timeDelta) view returns(uint256 cumulativeId, uint256 cumulativeVolatilityAccumulated, uint256 cumulativeBinCrossed)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) GetOracleSampleFrom(opts *bind.CallOpts, _timeDelta *big.Int) (struct {
	CumulativeId                    *big.Int
	CumulativeVolatilityAccumulated *big.Int
	CumulativeBinCrossed            *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "getOracleSampleFrom", _timeDelta)

	outstruct := new(struct {
		CumulativeId                    *big.Int
		CumulativeVolatilityAccumulated *big.Int
		CumulativeBinCrossed            *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.CumulativeId = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.CumulativeVolatilityAccumulated = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.CumulativeBinCrossed = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetOracleSampleFrom is a free data retrieval call binding the contract method 0xa21635a7.
//
// Solidity: function getOracleSampleFrom(uint256 _timeDelta) view returns(uint256 cumulativeId, uint256 cumulativeVolatilityAccumulated, uint256 cumulativeBinCrossed)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) GetOracleSampleFrom(_timeDelta *big.Int) (struct {
	CumulativeId                    *big.Int
	CumulativeVolatilityAccumulated *big.Int
	CumulativeBinCrossed            *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetOracleSampleFrom(&_TraderJoeV2Pair.CallOpts, _timeDelta)
}

// GetOracleSampleFrom is a free data retrieval call binding the contract method 0xa21635a7.
//
// Solidity: function getOracleSampleFrom(uint256 _timeDelta) view returns(uint256 cumulativeId, uint256 cumulativeVolatilityAccumulated, uint256 cumulativeBinCrossed)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) GetOracleSampleFrom(_timeDelta *big.Int) (struct {
	CumulativeId                    *big.Int
	CumulativeVolatilityAccumulated *big.Int
	CumulativeBinCrossed            *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetOracleSampleFrom(&_TraderJoeV2Pair.CallOpts, _timeDelta)
}

// GetReservesAndId is a free data retrieval call binding the contract method 0x1b05b83e.
//
// Solidity: function getReservesAndId() view returns(uint256 reserveX, uint256 reserveY, uint256 activeId)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) GetReservesAndId(opts *bind.CallOpts) (struct {
	ReserveX *big.Int
	ReserveY *big.Int
	ActiveId *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "getReservesAndId")

	outstruct := new(struct {
		ReserveX *big.Int
		ReserveY *big.Int
		ActiveId *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReserveX = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ReserveY = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ActiveId = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetReservesAndId is a free data retrieval call binding the contract method 0x1b05b83e.
//
// Solidity: function getReservesAndId() view returns(uint256 reserveX, uint256 reserveY, uint256 activeId)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) GetReservesAndId() (struct {
	ReserveX *big.Int
	ReserveY *big.Int
	ActiveId *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetReservesAndId(&_TraderJoeV2Pair.CallOpts)
}

// GetReservesAndId is a free data retrieval call binding the contract method 0x1b05b83e.
//
// Solidity: function getReservesAndId() view returns(uint256 reserveX, uint256 reserveY, uint256 activeId)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) GetReservesAndId() (struct {
	ReserveX *big.Int
	ReserveY *big.Int
	ActiveId *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.GetReservesAndId(&_TraderJoeV2Pair.CallOpts)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address _owner, address _spender) view returns(bool)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) IsApprovedForAll(opts *bind.CallOpts, _owner common.Address, _spender common.Address) (bool, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "isApprovedForAll", _owner, _spender)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address _owner, address _spender) view returns(bool)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) IsApprovedForAll(_owner common.Address, _spender common.Address) (bool, error) {
	return _TraderJoeV2Pair.Contract.IsApprovedForAll(&_TraderJoeV2Pair.CallOpts, _owner, _spender)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address _owner, address _spender) view returns(bool)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) IsApprovedForAll(_owner common.Address, _spender common.Address) (bool, error) {
	return _TraderJoeV2Pair.Contract.IsApprovedForAll(&_TraderJoeV2Pair.CallOpts, _owner, _spender)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) Name() (string, error) {
	return _TraderJoeV2Pair.Contract.Name(&_TraderJoeV2Pair.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) Name() (string, error) {
	return _TraderJoeV2Pair.Contract.Name(&_TraderJoeV2Pair.CallOpts)
}

// PendingFees is a free data retrieval call binding the contract method 0xf7cff1f8.
//
// Solidity: function pendingFees(address _account, uint256[] _ids) view returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) PendingFees(opts *bind.CallOpts, _account common.Address, _ids []*big.Int) (struct {
	AmountX *big.Int
	AmountY *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "pendingFees", _account, _ids)

	outstruct := new(struct {
		AmountX *big.Int
		AmountY *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountX = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.AmountY = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PendingFees is a free data retrieval call binding the contract method 0xf7cff1f8.
//
// Solidity: function pendingFees(address _account, uint256[] _ids) view returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) PendingFees(_account common.Address, _ids []*big.Int) (struct {
	AmountX *big.Int
	AmountY *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.PendingFees(&_TraderJoeV2Pair.CallOpts, _account, _ids)
}

// PendingFees is a free data retrieval call binding the contract method 0xf7cff1f8.
//
// Solidity: function pendingFees(address _account, uint256[] _ids) view returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) PendingFees(_account common.Address, _ids []*big.Int) (struct {
	AmountX *big.Int
	AmountY *big.Int
}, error) {
	return _TraderJoeV2Pair.Contract.PendingFees(&_TraderJoeV2Pair.CallOpts, _account, _ids)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 _interfaceId) view returns(bool)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) SupportsInterface(opts *bind.CallOpts, _interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "supportsInterface", _interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 _interfaceId) view returns(bool)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) SupportsInterface(_interfaceId [4]byte) (bool, error) {
	return _TraderJoeV2Pair.Contract.SupportsInterface(&_TraderJoeV2Pair.CallOpts, _interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 _interfaceId) view returns(bool)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) SupportsInterface(_interfaceId [4]byte) (bool, error) {
	return _TraderJoeV2Pair.Contract.SupportsInterface(&_TraderJoeV2Pair.CallOpts, _interfaceId)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) Symbol() (string, error) {
	return _TraderJoeV2Pair.Contract.Symbol(&_TraderJoeV2Pair.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) Symbol() (string, error) {
	return _TraderJoeV2Pair.Contract.Symbol(&_TraderJoeV2Pair.CallOpts)
}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) TokenX(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "tokenX")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) TokenX() (common.Address, error) {
	return _TraderJoeV2Pair.Contract.TokenX(&_TraderJoeV2Pair.CallOpts)
}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) TokenX() (common.Address, error) {
	return _TraderJoeV2Pair.Contract.TokenX(&_TraderJoeV2Pair.CallOpts)
}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) TokenY(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "tokenY")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) TokenY() (common.Address, error) {
	return _TraderJoeV2Pair.Contract.TokenY(&_TraderJoeV2Pair.CallOpts)
}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) TokenY() (common.Address, error) {
	return _TraderJoeV2Pair.Contract.TokenY(&_TraderJoeV2Pair.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 _id) view returns(uint256)
func (_TraderJoeV2Pair *TraderJoeV2PairCaller) TotalSupply(opts *bind.CallOpts, _id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Pair.contract.Call(opts, &out, "totalSupply", _id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 _id) view returns(uint256)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) TotalSupply(_id *big.Int) (*big.Int, error) {
	return _TraderJoeV2Pair.Contract.TotalSupply(&_TraderJoeV2Pair.CallOpts, _id)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 _id) view returns(uint256)
func (_TraderJoeV2Pair *TraderJoeV2PairCallerSession) TotalSupply(_id *big.Int) (*big.Int, error) {
	return _TraderJoeV2Pair.Contract.TotalSupply(&_TraderJoeV2Pair.CallOpts, _id)
}

// Burn is a paid mutator transaction binding the contract method 0x0acd451d.
//
// Solidity: function burn(uint256[] _ids, uint256[] _amounts, address _to) returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) Burn(opts *bind.TransactOpts, _ids []*big.Int, _amounts []*big.Int, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "burn", _ids, _amounts, _to)
}

// Burn is a paid mutator transaction binding the contract method 0x0acd451d.
//
// Solidity: function burn(uint256[] _ids, uint256[] _amounts, address _to) returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) Burn(_ids []*big.Int, _amounts []*big.Int, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.Burn(&_TraderJoeV2Pair.TransactOpts, _ids, _amounts, _to)
}

// Burn is a paid mutator transaction binding the contract method 0x0acd451d.
//
// Solidity: function burn(uint256[] _ids, uint256[] _amounts, address _to) returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) Burn(_ids []*big.Int, _amounts []*big.Int, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.Burn(&_TraderJoeV2Pair.TransactOpts, _ids, _amounts, _to)
}

// CollectFees is a paid mutator transaction binding the contract method 0x225b20b9.
//
// Solidity: function collectFees(address _account, uint256[] _ids) returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) CollectFees(opts *bind.TransactOpts, _account common.Address, _ids []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "collectFees", _account, _ids)
}

// CollectFees is a paid mutator transaction binding the contract method 0x225b20b9.
//
// Solidity: function collectFees(address _account, uint256[] _ids) returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) CollectFees(_account common.Address, _ids []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.CollectFees(&_TraderJoeV2Pair.TransactOpts, _account, _ids)
}

// CollectFees is a paid mutator transaction binding the contract method 0x225b20b9.
//
// Solidity: function collectFees(address _account, uint256[] _ids) returns(uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) CollectFees(_account common.Address, _ids []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.CollectFees(&_TraderJoeV2Pair.TransactOpts, _account, _ids)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0xa1af5b9a.
//
// Solidity: function collectProtocolFees() returns(uint128 amountX, uint128 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) CollectProtocolFees(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "collectProtocolFees")
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0xa1af5b9a.
//
// Solidity: function collectProtocolFees() returns(uint128 amountX, uint128 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) CollectProtocolFees() (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.CollectProtocolFees(&_TraderJoeV2Pair.TransactOpts)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0xa1af5b9a.
//
// Solidity: function collectProtocolFees() returns(uint128 amountX, uint128 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) CollectProtocolFees() (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.CollectProtocolFees(&_TraderJoeV2Pair.TransactOpts)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address _receiver, address _token, uint256 _amount, bytes _data) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) FlashLoan(opts *bind.TransactOpts, _receiver common.Address, _token common.Address, _amount *big.Int, _data []byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "flashLoan", _receiver, _token, _amount, _data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address _receiver, address _token, uint256 _amount, bytes _data) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairSession) FlashLoan(_receiver common.Address, _token common.Address, _amount *big.Int, _data []byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.FlashLoan(&_TraderJoeV2Pair.TransactOpts, _receiver, _token, _amount, _data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0x5cffe9de.
//
// Solidity: function flashLoan(address _receiver, address _token, uint256 _amount, bytes _data) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) FlashLoan(_receiver common.Address, _token common.Address, _amount *big.Int, _data []byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.FlashLoan(&_TraderJoeV2Pair.TransactOpts, _receiver, _token, _amount, _data)
}

// ForceDecay is a paid mutator transaction binding the contract method 0xd3b9fbe4.
//
// Solidity: function forceDecay() returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) ForceDecay(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "forceDecay")
}

// ForceDecay is a paid mutator transaction binding the contract method 0xd3b9fbe4.
//
// Solidity: function forceDecay() returns()
func (_TraderJoeV2Pair *TraderJoeV2PairSession) ForceDecay() (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.ForceDecay(&_TraderJoeV2Pair.TransactOpts)
}

// ForceDecay is a paid mutator transaction binding the contract method 0xd3b9fbe4.
//
// Solidity: function forceDecay() returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) ForceDecay() (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.ForceDecay(&_TraderJoeV2Pair.TransactOpts)
}

// IncreaseOracleLength is a paid mutator transaction binding the contract method 0xc7bd6586.
//
// Solidity: function increaseOracleLength(uint16 _newLength) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) IncreaseOracleLength(opts *bind.TransactOpts, _newLength uint16) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "increaseOracleLength", _newLength)
}

// IncreaseOracleLength is a paid mutator transaction binding the contract method 0xc7bd6586.
//
// Solidity: function increaseOracleLength(uint16 _newLength) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairSession) IncreaseOracleLength(_newLength uint16) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.IncreaseOracleLength(&_TraderJoeV2Pair.TransactOpts, _newLength)
}

// IncreaseOracleLength is a paid mutator transaction binding the contract method 0xc7bd6586.
//
// Solidity: function increaseOracleLength(uint16 _newLength) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) IncreaseOracleLength(_newLength uint16) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.IncreaseOracleLength(&_TraderJoeV2Pair.TransactOpts, _newLength)
}

// Initialize is a paid mutator transaction binding the contract method 0xd32db437.
//
// Solidity: function initialize(address _tokenX, address _tokenY, uint24 _activeId, uint16 _sampleLifetime, bytes32 _packedFeeParameters) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) Initialize(opts *bind.TransactOpts, _tokenX common.Address, _tokenY common.Address, _activeId *big.Int, _sampleLifetime uint16, _packedFeeParameters [32]byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "initialize", _tokenX, _tokenY, _activeId, _sampleLifetime, _packedFeeParameters)
}

// Initialize is a paid mutator transaction binding the contract method 0xd32db437.
//
// Solidity: function initialize(address _tokenX, address _tokenY, uint24 _activeId, uint16 _sampleLifetime, bytes32 _packedFeeParameters) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairSession) Initialize(_tokenX common.Address, _tokenY common.Address, _activeId *big.Int, _sampleLifetime uint16, _packedFeeParameters [32]byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.Initialize(&_TraderJoeV2Pair.TransactOpts, _tokenX, _tokenY, _activeId, _sampleLifetime, _packedFeeParameters)
}

// Initialize is a paid mutator transaction binding the contract method 0xd32db437.
//
// Solidity: function initialize(address _tokenX, address _tokenY, uint24 _activeId, uint16 _sampleLifetime, bytes32 _packedFeeParameters) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) Initialize(_tokenX common.Address, _tokenY common.Address, _activeId *big.Int, _sampleLifetime uint16, _packedFeeParameters [32]byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.Initialize(&_TraderJoeV2Pair.TransactOpts, _tokenX, _tokenY, _activeId, _sampleLifetime, _packedFeeParameters)
}

// Mint is a paid mutator transaction binding the contract method 0x714c8592.
//
// Solidity: function mint(uint256[] _ids, uint256[] _distributionX, uint256[] _distributionY, address _to) returns(uint256, uint256, uint256[] liquidityMinted)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) Mint(opts *bind.TransactOpts, _ids []*big.Int, _distributionX []*big.Int, _distributionY []*big.Int, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "mint", _ids, _distributionX, _distributionY, _to)
}

// Mint is a paid mutator transaction binding the contract method 0x714c8592.
//
// Solidity: function mint(uint256[] _ids, uint256[] _distributionX, uint256[] _distributionY, address _to) returns(uint256, uint256, uint256[] liquidityMinted)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) Mint(_ids []*big.Int, _distributionX []*big.Int, _distributionY []*big.Int, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.Mint(&_TraderJoeV2Pair.TransactOpts, _ids, _distributionX, _distributionY, _to)
}

// Mint is a paid mutator transaction binding the contract method 0x714c8592.
//
// Solidity: function mint(uint256[] _ids, uint256[] _distributionX, uint256[] _distributionY, address _to) returns(uint256, uint256, uint256[] liquidityMinted)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) Mint(_ids []*big.Int, _distributionX []*big.Int, _distributionY []*big.Int, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.Mint(&_TraderJoeV2Pair.TransactOpts, _ids, _distributionX, _distributionY, _to)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0xfba0ee64.
//
// Solidity: function safeBatchTransferFrom(address _from, address _to, uint256[] _ids, uint256[] _amounts) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) SafeBatchTransferFrom(opts *bind.TransactOpts, _from common.Address, _to common.Address, _ids []*big.Int, _amounts []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "safeBatchTransferFrom", _from, _to, _ids, _amounts)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0xfba0ee64.
//
// Solidity: function safeBatchTransferFrom(address _from, address _to, uint256[] _ids, uint256[] _amounts) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairSession) SafeBatchTransferFrom(_from common.Address, _to common.Address, _ids []*big.Int, _amounts []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.SafeBatchTransferFrom(&_TraderJoeV2Pair.TransactOpts, _from, _to, _ids, _amounts)
}

// SafeBatchTransferFrom is a paid mutator transaction binding the contract method 0xfba0ee64.
//
// Solidity: function safeBatchTransferFrom(address _from, address _to, uint256[] _ids, uint256[] _amounts) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) SafeBatchTransferFrom(_from common.Address, _to common.Address, _ids []*big.Int, _amounts []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.SafeBatchTransferFrom(&_TraderJoeV2Pair.TransactOpts, _from, _to, _ids, _amounts)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x0febdd49.
//
// Solidity: function safeTransferFrom(address _from, address _to, uint256 _id, uint256 _amount) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) SafeTransferFrom(opts *bind.TransactOpts, _from common.Address, _to common.Address, _id *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "safeTransferFrom", _from, _to, _id, _amount)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x0febdd49.
//
// Solidity: function safeTransferFrom(address _from, address _to, uint256 _id, uint256 _amount) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairSession) SafeTransferFrom(_from common.Address, _to common.Address, _id *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.SafeTransferFrom(&_TraderJoeV2Pair.TransactOpts, _from, _to, _id, _amount)
}

// SafeTransferFrom is a paid mutator transaction binding the contract method 0x0febdd49.
//
// Solidity: function safeTransferFrom(address _from, address _to, uint256 _id, uint256 _amount) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) SafeTransferFrom(_from common.Address, _to common.Address, _id *big.Int, _amount *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.SafeTransferFrom(&_TraderJoeV2Pair.TransactOpts, _from, _to, _id, _amount)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address _spender, bool _approved) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) SetApprovalForAll(opts *bind.TransactOpts, _spender common.Address, _approved bool) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "setApprovalForAll", _spender, _approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address _spender, bool _approved) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairSession) SetApprovalForAll(_spender common.Address, _approved bool) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.SetApprovalForAll(&_TraderJoeV2Pair.TransactOpts, _spender, _approved)
}

// SetApprovalForAll is a paid mutator transaction binding the contract method 0xa22cb465.
//
// Solidity: function setApprovalForAll(address _spender, bool _approved) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) SetApprovalForAll(_spender common.Address, _approved bool) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.SetApprovalForAll(&_TraderJoeV2Pair.TransactOpts, _spender, _approved)
}

// SetFeesParameters is a paid mutator transaction binding the contract method 0x54b5fc87.
//
// Solidity: function setFeesParameters(bytes32 _packedFeeParameters) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) SetFeesParameters(opts *bind.TransactOpts, _packedFeeParameters [32]byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "setFeesParameters", _packedFeeParameters)
}

// SetFeesParameters is a paid mutator transaction binding the contract method 0x54b5fc87.
//
// Solidity: function setFeesParameters(bytes32 _packedFeeParameters) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairSession) SetFeesParameters(_packedFeeParameters [32]byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.SetFeesParameters(&_TraderJoeV2Pair.TransactOpts, _packedFeeParameters)
}

// SetFeesParameters is a paid mutator transaction binding the contract method 0x54b5fc87.
//
// Solidity: function setFeesParameters(bytes32 _packedFeeParameters) returns()
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) SetFeesParameters(_packedFeeParameters [32]byte) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.SetFeesParameters(&_TraderJoeV2Pair.TransactOpts, _packedFeeParameters)
}

// Swap is a paid mutator transaction binding the contract method 0x53c059a0.
//
// Solidity: function swap(bool _swapForY, address _to) returns(uint256 amountXOut, uint256 amountYOut)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactor) Swap(opts *bind.TransactOpts, _swapForY bool, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.contract.Transact(opts, "swap", _swapForY, _to)
}

// Swap is a paid mutator transaction binding the contract method 0x53c059a0.
//
// Solidity: function swap(bool _swapForY, address _to) returns(uint256 amountXOut, uint256 amountYOut)
func (_TraderJoeV2Pair *TraderJoeV2PairSession) Swap(_swapForY bool, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.Swap(&_TraderJoeV2Pair.TransactOpts, _swapForY, _to)
}

// Swap is a paid mutator transaction binding the contract method 0x53c059a0.
//
// Solidity: function swap(bool _swapForY, address _to) returns(uint256 amountXOut, uint256 amountYOut)
func (_TraderJoeV2Pair *TraderJoeV2PairTransactorSession) Swap(_swapForY bool, _to common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Pair.Contract.Swap(&_TraderJoeV2Pair.TransactOpts, _swapForY, _to)
}

// TraderJoeV2PairApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairApprovalForAllIterator struct {
	Event *TraderJoeV2PairApprovalForAll // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairApprovalForAll)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairApprovalForAll)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairApprovalForAll represents a ApprovalForAll event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairApprovalForAll struct {
	Account  common.Address
	Sender   common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed sender, bool approved)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterApprovalForAll(opts *bind.FilterOpts, account []common.Address, sender []common.Address) (*TraderJoeV2PairApprovalForAllIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "ApprovalForAll", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairApprovalForAllIterator{contract: _TraderJoeV2Pair.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed sender, bool approved)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairApprovalForAll, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "ApprovalForAll", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairApprovalForAll)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseApprovalForAll is a log parse operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed sender, bool approved)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseApprovalForAll(log types.Log) (*TraderJoeV2PairApprovalForAll, error) {
	event := new(TraderJoeV2PairApprovalForAll)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairCompositionFeeIterator is returned from FilterCompositionFee and is used to iterate over the raw logs and unpacked data for CompositionFee events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairCompositionFeeIterator struct {
	Event *TraderJoeV2PairCompositionFee // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairCompositionFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairCompositionFee)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairCompositionFee)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairCompositionFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairCompositionFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairCompositionFee represents a CompositionFee event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairCompositionFee struct {
	Sender    common.Address
	Recipient common.Address
	Id        *big.Int
	FeesX     *big.Int
	FeesY     *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCompositionFee is a free log retrieval operation binding the contract event 0x56f8e764728c77dd99ffbc1b64e6d02e227e6ec8214f165d4ef31351de136a0d.
//
// Solidity: event CompositionFee(address indexed sender, address indexed recipient, uint256 indexed id, uint256 feesX, uint256 feesY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterCompositionFee(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address, id []*big.Int) (*TraderJoeV2PairCompositionFeeIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "CompositionFee", senderRule, recipientRule, idRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairCompositionFeeIterator{contract: _TraderJoeV2Pair.contract, event: "CompositionFee", logs: logs, sub: sub}, nil
}

// WatchCompositionFee is a free log subscription operation binding the contract event 0x56f8e764728c77dd99ffbc1b64e6d02e227e6ec8214f165d4ef31351de136a0d.
//
// Solidity: event CompositionFee(address indexed sender, address indexed recipient, uint256 indexed id, uint256 feesX, uint256 feesY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchCompositionFee(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairCompositionFee, sender []common.Address, recipient []common.Address, id []*big.Int) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "CompositionFee", senderRule, recipientRule, idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairCompositionFee)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "CompositionFee", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCompositionFee is a log parse operation binding the contract event 0x56f8e764728c77dd99ffbc1b64e6d02e227e6ec8214f165d4ef31351de136a0d.
//
// Solidity: event CompositionFee(address indexed sender, address indexed recipient, uint256 indexed id, uint256 feesX, uint256 feesY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseCompositionFee(log types.Log) (*TraderJoeV2PairCompositionFee, error) {
	event := new(TraderJoeV2PairCompositionFee)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "CompositionFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairDepositedToBinIterator is returned from FilterDepositedToBin and is used to iterate over the raw logs and unpacked data for DepositedToBin events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairDepositedToBinIterator struct {
	Event *TraderJoeV2PairDepositedToBin // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairDepositedToBinIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairDepositedToBin)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairDepositedToBin)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairDepositedToBinIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairDepositedToBinIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairDepositedToBin represents a DepositedToBin event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairDepositedToBin struct {
	Sender    common.Address
	Recipient common.Address
	Id        *big.Int
	AmountX   *big.Int
	AmountY   *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDepositedToBin is a free log retrieval operation binding the contract event 0x4216cc3bd0c40a90259d92f800c06ede5c47765f41a488072b7e7104a1f95841.
//
// Solidity: event DepositedToBin(address indexed sender, address indexed recipient, uint256 indexed id, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterDepositedToBin(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address, id []*big.Int) (*TraderJoeV2PairDepositedToBinIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "DepositedToBin", senderRule, recipientRule, idRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairDepositedToBinIterator{contract: _TraderJoeV2Pair.contract, event: "DepositedToBin", logs: logs, sub: sub}, nil
}

// WatchDepositedToBin is a free log subscription operation binding the contract event 0x4216cc3bd0c40a90259d92f800c06ede5c47765f41a488072b7e7104a1f95841.
//
// Solidity: event DepositedToBin(address indexed sender, address indexed recipient, uint256 indexed id, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchDepositedToBin(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairDepositedToBin, sender []common.Address, recipient []common.Address, id []*big.Int) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "DepositedToBin", senderRule, recipientRule, idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairDepositedToBin)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "DepositedToBin", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDepositedToBin is a log parse operation binding the contract event 0x4216cc3bd0c40a90259d92f800c06ede5c47765f41a488072b7e7104a1f95841.
//
// Solidity: event DepositedToBin(address indexed sender, address indexed recipient, uint256 indexed id, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseDepositedToBin(log types.Log) (*TraderJoeV2PairDepositedToBin, error) {
	event := new(TraderJoeV2PairDepositedToBin)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "DepositedToBin", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairFeesCollectedIterator is returned from FilterFeesCollected and is used to iterate over the raw logs and unpacked data for FeesCollected events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairFeesCollectedIterator struct {
	Event *TraderJoeV2PairFeesCollected // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairFeesCollectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairFeesCollected)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairFeesCollected)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairFeesCollectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairFeesCollectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairFeesCollected represents a FeesCollected event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairFeesCollected struct {
	Sender    common.Address
	Recipient common.Address
	AmountX   *big.Int
	AmountY   *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFeesCollected is a free log retrieval operation binding the contract event 0x28a87b6059180e46de5fb9ab35eb043e8fe00ab45afcc7789e3934ecbbcde3ea.
//
// Solidity: event FeesCollected(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterFeesCollected(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*TraderJoeV2PairFeesCollectedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "FeesCollected", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairFeesCollectedIterator{contract: _TraderJoeV2Pair.contract, event: "FeesCollected", logs: logs, sub: sub}, nil
}

// WatchFeesCollected is a free log subscription operation binding the contract event 0x28a87b6059180e46de5fb9ab35eb043e8fe00ab45afcc7789e3934ecbbcde3ea.
//
// Solidity: event FeesCollected(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchFeesCollected(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairFeesCollected, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "FeesCollected", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairFeesCollected)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "FeesCollected", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFeesCollected is a log parse operation binding the contract event 0x28a87b6059180e46de5fb9ab35eb043e8fe00ab45afcc7789e3934ecbbcde3ea.
//
// Solidity: event FeesCollected(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseFeesCollected(log types.Log) (*TraderJoeV2PairFeesCollected, error) {
	event := new(TraderJoeV2PairFeesCollected)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "FeesCollected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairFlashLoanIterator is returned from FilterFlashLoan and is used to iterate over the raw logs and unpacked data for FlashLoan events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairFlashLoanIterator struct {
	Event *TraderJoeV2PairFlashLoan // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairFlashLoan)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairFlashLoan)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairFlashLoan represents a FlashLoan event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairFlashLoan struct {
	Sender   common.Address
	Receiver common.Address
	Token    common.Address
	Amount   *big.Int
	Fee      *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFlashLoan is a free log retrieval operation binding the contract event 0x3659d15bd4bb92ab352a8d35bc3119ec6e7e0ab48e4d46201c8a28e02b6a8a86.
//
// Solidity: event FlashLoan(address indexed sender, address indexed receiver, address token, uint256 amount, uint256 fee)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterFlashLoan(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address) (*TraderJoeV2PairFlashLoanIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "FlashLoan", senderRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairFlashLoanIterator{contract: _TraderJoeV2Pair.contract, event: "FlashLoan", logs: logs, sub: sub}, nil
}

// WatchFlashLoan is a free log subscription operation binding the contract event 0x3659d15bd4bb92ab352a8d35bc3119ec6e7e0ab48e4d46201c8a28e02b6a8a86.
//
// Solidity: event FlashLoan(address indexed sender, address indexed receiver, address token, uint256 amount, uint256 fee)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchFlashLoan(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairFlashLoan, sender []common.Address, receiver []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "FlashLoan", senderRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairFlashLoan)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "FlashLoan", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseFlashLoan is a log parse operation binding the contract event 0x3659d15bd4bb92ab352a8d35bc3119ec6e7e0ab48e4d46201c8a28e02b6a8a86.
//
// Solidity: event FlashLoan(address indexed sender, address indexed receiver, address token, uint256 amount, uint256 fee)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseFlashLoan(log types.Log) (*TraderJoeV2PairFlashLoan, error) {
	event := new(TraderJoeV2PairFlashLoan)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "FlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairOracleSizeIncreasedIterator is returned from FilterOracleSizeIncreased and is used to iterate over the raw logs and unpacked data for OracleSizeIncreased events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairOracleSizeIncreasedIterator struct {
	Event *TraderJoeV2PairOracleSizeIncreased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairOracleSizeIncreasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairOracleSizeIncreased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairOracleSizeIncreased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairOracleSizeIncreasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairOracleSizeIncreasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairOracleSizeIncreased represents a OracleSizeIncreased event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairOracleSizeIncreased struct {
	PreviousSize *big.Int
	NewSize      *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOracleSizeIncreased is a free log retrieval operation binding the contract event 0x525a4241308ea122822834c841f67b00d5efc977ad9118724750f974f7f6531c.
//
// Solidity: event OracleSizeIncreased(uint256 previousSize, uint256 newSize)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterOracleSizeIncreased(opts *bind.FilterOpts) (*TraderJoeV2PairOracleSizeIncreasedIterator, error) {

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "OracleSizeIncreased")
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairOracleSizeIncreasedIterator{contract: _TraderJoeV2Pair.contract, event: "OracleSizeIncreased", logs: logs, sub: sub}, nil
}

// WatchOracleSizeIncreased is a free log subscription operation binding the contract event 0x525a4241308ea122822834c841f67b00d5efc977ad9118724750f974f7f6531c.
//
// Solidity: event OracleSizeIncreased(uint256 previousSize, uint256 newSize)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchOracleSizeIncreased(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairOracleSizeIncreased) (event.Subscription, error) {

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "OracleSizeIncreased")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairOracleSizeIncreased)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "OracleSizeIncreased", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOracleSizeIncreased is a log parse operation binding the contract event 0x525a4241308ea122822834c841f67b00d5efc977ad9118724750f974f7f6531c.
//
// Solidity: event OracleSizeIncreased(uint256 previousSize, uint256 newSize)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseOracleSizeIncreased(log types.Log) (*TraderJoeV2PairOracleSizeIncreased, error) {
	event := new(TraderJoeV2PairOracleSizeIncreased)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "OracleSizeIncreased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairProtocolFeesCollectedIterator is returned from FilterProtocolFeesCollected and is used to iterate over the raw logs and unpacked data for ProtocolFeesCollected events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairProtocolFeesCollectedIterator struct {
	Event *TraderJoeV2PairProtocolFeesCollected // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairProtocolFeesCollectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairProtocolFeesCollected)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairProtocolFeesCollected)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairProtocolFeesCollectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairProtocolFeesCollectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairProtocolFeesCollected represents a ProtocolFeesCollected event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairProtocolFeesCollected struct {
	Sender    common.Address
	Recipient common.Address
	AmountX   *big.Int
	AmountY   *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeesCollected is a free log retrieval operation binding the contract event 0x26b782206d6b531bf95d487110cfefdc443291f176f1977e94abcb7e67bd1b79.
//
// Solidity: event ProtocolFeesCollected(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterProtocolFeesCollected(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*TraderJoeV2PairProtocolFeesCollectedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "ProtocolFeesCollected", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairProtocolFeesCollectedIterator{contract: _TraderJoeV2Pair.contract, event: "ProtocolFeesCollected", logs: logs, sub: sub}, nil
}

// WatchProtocolFeesCollected is a free log subscription operation binding the contract event 0x26b782206d6b531bf95d487110cfefdc443291f176f1977e94abcb7e67bd1b79.
//
// Solidity: event ProtocolFeesCollected(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchProtocolFeesCollected(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairProtocolFeesCollected, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "ProtocolFeesCollected", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairProtocolFeesCollected)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "ProtocolFeesCollected", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProtocolFeesCollected is a log parse operation binding the contract event 0x26b782206d6b531bf95d487110cfefdc443291f176f1977e94abcb7e67bd1b79.
//
// Solidity: event ProtocolFeesCollected(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseProtocolFeesCollected(log types.Log) (*TraderJoeV2PairProtocolFeesCollected, error) {
	event := new(TraderJoeV2PairProtocolFeesCollected)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "ProtocolFeesCollected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairSwapIterator struct {
	Event *TraderJoeV2PairSwap // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairSwap)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairSwap)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairSwap represents a Swap event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairSwap struct {
	Sender                common.Address
	Recipient             common.Address
	Id                    *big.Int
	SwapForY              bool
	AmountIn              *big.Int
	AmountOut             *big.Int
	VolatilityAccumulated *big.Int
	Fees                  *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xc528cda9e500228b16ce84fadae290d9a49aecb17483110004c5af0a07f6fd73.
//
// Solidity: event Swap(address indexed sender, address indexed recipient, uint256 indexed id, bool swapForY, uint256 amountIn, uint256 amountOut, uint256 volatilityAccumulated, uint256 fees)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address, id []*big.Int) (*TraderJoeV2PairSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "Swap", senderRule, recipientRule, idRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairSwapIterator{contract: _TraderJoeV2Pair.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xc528cda9e500228b16ce84fadae290d9a49aecb17483110004c5af0a07f6fd73.
//
// Solidity: event Swap(address indexed sender, address indexed recipient, uint256 indexed id, bool swapForY, uint256 amountIn, uint256 amountOut, uint256 volatilityAccumulated, uint256 fees)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairSwap, sender []common.Address, recipient []common.Address, id []*big.Int) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "Swap", senderRule, recipientRule, idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairSwap)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "Swap", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSwap is a log parse operation binding the contract event 0xc528cda9e500228b16ce84fadae290d9a49aecb17483110004c5af0a07f6fd73.
//
// Solidity: event Swap(address indexed sender, address indexed recipient, uint256 indexed id, bool swapForY, uint256 amountIn, uint256 amountOut, uint256 volatilityAccumulated, uint256 fees)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseSwap(log types.Log) (*TraderJoeV2PairSwap, error) {
	event := new(TraderJoeV2PairSwap)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairTransferBatchIterator is returned from FilterTransferBatch and is used to iterate over the raw logs and unpacked data for TransferBatch events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairTransferBatchIterator struct {
	Event *TraderJoeV2PairTransferBatch // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairTransferBatchIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairTransferBatch)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairTransferBatch)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairTransferBatchIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairTransferBatchIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairTransferBatch represents a TransferBatch event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairTransferBatch struct {
	Sender  common.Address
	From    common.Address
	To      common.Address
	Ids     []*big.Int
	Amounts []*big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterTransferBatch is a free log retrieval operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed sender, address indexed from, address indexed to, uint256[] ids, uint256[] amounts)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterTransferBatch(opts *bind.FilterOpts, sender []common.Address, from []common.Address, to []common.Address) (*TraderJoeV2PairTransferBatchIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "TransferBatch", senderRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairTransferBatchIterator{contract: _TraderJoeV2Pair.contract, event: "TransferBatch", logs: logs, sub: sub}, nil
}

// WatchTransferBatch is a free log subscription operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed sender, address indexed from, address indexed to, uint256[] ids, uint256[] amounts)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchTransferBatch(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairTransferBatch, sender []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "TransferBatch", senderRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairTransferBatch)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "TransferBatch", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransferBatch is a log parse operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed sender, address indexed from, address indexed to, uint256[] ids, uint256[] amounts)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseTransferBatch(log types.Log) (*TraderJoeV2PairTransferBatch, error) {
	event := new(TraderJoeV2PairTransferBatch)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "TransferBatch", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairTransferSingleIterator is returned from FilterTransferSingle and is used to iterate over the raw logs and unpacked data for TransferSingle events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairTransferSingleIterator struct {
	Event *TraderJoeV2PairTransferSingle // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairTransferSingleIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairTransferSingle)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairTransferSingle)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairTransferSingleIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairTransferSingleIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairTransferSingle represents a TransferSingle event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairTransferSingle struct {
	Sender common.Address
	From   common.Address
	To     common.Address
	Id     *big.Int
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransferSingle is a free log retrieval operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed sender, address indexed from, address indexed to, uint256 id, uint256 amount)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterTransferSingle(opts *bind.FilterOpts, sender []common.Address, from []common.Address, to []common.Address) (*TraderJoeV2PairTransferSingleIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "TransferSingle", senderRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairTransferSingleIterator{contract: _TraderJoeV2Pair.contract, event: "TransferSingle", logs: logs, sub: sub}, nil
}

// WatchTransferSingle is a free log subscription operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed sender, address indexed from, address indexed to, uint256 id, uint256 amount)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchTransferSingle(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairTransferSingle, sender []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "TransferSingle", senderRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairTransferSingle)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "TransferSingle", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTransferSingle is a log parse operation binding the contract event 0xc3d58168c5ae7397731d063d5bbf3d657854427343f4c083240f7aacaa2d0f62.
//
// Solidity: event TransferSingle(address indexed sender, address indexed from, address indexed to, uint256 id, uint256 amount)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseTransferSingle(log types.Log) (*TraderJoeV2PairTransferSingle, error) {
	event := new(TraderJoeV2PairTransferSingle)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "TransferSingle", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2PairWithdrawnFromBinIterator is returned from FilterWithdrawnFromBin and is used to iterate over the raw logs and unpacked data for WithdrawnFromBin events raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairWithdrawnFromBinIterator struct {
	Event *TraderJoeV2PairWithdrawnFromBin // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *TraderJoeV2PairWithdrawnFromBinIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2PairWithdrawnFromBin)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(TraderJoeV2PairWithdrawnFromBin)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *TraderJoeV2PairWithdrawnFromBinIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2PairWithdrawnFromBinIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2PairWithdrawnFromBin represents a WithdrawnFromBin event raised by the TraderJoeV2Pair contract.
type TraderJoeV2PairWithdrawnFromBin struct {
	Sender    common.Address
	Recipient common.Address
	Id        *big.Int
	AmountX   *big.Int
	AmountY   *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWithdrawnFromBin is a free log retrieval operation binding the contract event 0xda5e7177dface55f5e0eff7dfc67420a1db4243ddfcf0ecc84ed93e034dd8cc2.
//
// Solidity: event WithdrawnFromBin(address indexed sender, address indexed recipient, uint256 indexed id, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) FilterWithdrawnFromBin(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address, id []*big.Int) (*TraderJoeV2PairWithdrawnFromBinIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.FilterLogs(opts, "WithdrawnFromBin", senderRule, recipientRule, idRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2PairWithdrawnFromBinIterator{contract: _TraderJoeV2Pair.contract, event: "WithdrawnFromBin", logs: logs, sub: sub}, nil
}

// WatchWithdrawnFromBin is a free log subscription operation binding the contract event 0xda5e7177dface55f5e0eff7dfc67420a1db4243ddfcf0ecc84ed93e034dd8cc2.
//
// Solidity: event WithdrawnFromBin(address indexed sender, address indexed recipient, uint256 indexed id, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) WatchWithdrawnFromBin(opts *bind.WatchOpts, sink chan<- *TraderJoeV2PairWithdrawnFromBin, sender []common.Address, recipient []common.Address, id []*big.Int) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _TraderJoeV2Pair.contract.WatchLogs(opts, "WithdrawnFromBin", senderRule, recipientRule, idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2PairWithdrawnFromBin)
				if err := _TraderJoeV2Pair.contract.UnpackLog(event, "WithdrawnFromBin", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWithdrawnFromBin is a log parse operation binding the contract event 0xda5e7177dface55f5e0eff7dfc67420a1db4243ddfcf0ecc84ed93e034dd8cc2.
//
// Solidity: event WithdrawnFromBin(address indexed sender, address indexed recipient, uint256 indexed id, uint256 amountX, uint256 amountY)
func (_TraderJoeV2Pair *TraderJoeV2PairFilterer) ParseWithdrawnFromBin(log types.Log) (*TraderJoeV2PairWithdrawnFromBin, error) {
	event := new(TraderJoeV2PairWithdrawnFromBin)
	if err := _TraderJoeV2Pair.contract.UnpackLog(event, "WithdrawnFromBin", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
