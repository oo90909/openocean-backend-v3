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

// TraderJoeV21PairMetaData contains all meta data concerning the TraderJoeV21Pair contract.
var TraderJoeV21PairMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractILBFactory\",\"name\":\"factory_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AddressHelper__CallFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AddressHelper__NonContract\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"BinHelper__CompositionFactorFlawed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BinHelper__LiquidityOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FeeHelper__FeeTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__AddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__AlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__EmptyMarketConfigs\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__FlashLoanCallbackFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__FlashLoanInsufficientAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__InsufficientAmountIn\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__InsufficientAmountOut\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__InvalidInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__InvalidStaticFeeParameters\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__MaxTotalFeeExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__OnlyFactory\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__OnlyProtocolFeeRecipient\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__OutOfLiquidity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__TokenNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"LBPair__ZeroAmount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"LBPair__ZeroAmountsOut\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBPair__ZeroBorrowAmount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"LBPair__ZeroShares\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBToken__AddressThisOrZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"LBToken__BurnExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBToken__InvalidLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"LBToken__SelfApproval\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"LBToken__SpenderNotApproved\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"LBToken__TransferExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LiquidityConfigurations__InvalidConfig\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OracleHelper__InvalidOracleId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OracleHelper__LookUpTimestampTooOld\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OracleHelper__NewLengthTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PackedUint128Math__AddOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PackedUint128Math__MultiplierTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PackedUint128Math__SubUnderflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PairParametersHelper__InvalidParameter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuard__ReentrantCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SafeCast__Exceeds128Bits\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SafeCast__Exceeds24Bits\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SafeCast__Exceeds40Bits\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TokenHelper__TransferFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Uint128x128Math__LogUnderflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"y\",\"type\":\"int256\"}],\"name\":\"Uint128x128Math__PowUnderflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Uint256x256Math__MulDivOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Uint256x256Math__MulShiftOverflow\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"ApprovalForAll\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"protocolFees\",\"type\":\"bytes32\"}],\"name\":\"CollectedProtocolFees\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"totalFees\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"protocolFees\",\"type\":\"bytes32\"}],\"name\":\"CompositionFees\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"amounts\",\"type\":\"bytes32[]\"}],\"name\":\"DepositedToBins\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractILBFlashLoanCallback\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"activeId\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"amounts\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"totalFees\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"protocolFees\",\"type\":\"bytes32\"}],\"name\":\"FlashLoan\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"idReference\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"volatilityReference\",\"type\":\"uint24\"}],\"name\":\"ForcedDecay\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"oracleLength\",\"type\":\"uint16\"}],\"name\":\"OracleLengthIncreased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"baseFactor\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"filterPeriod\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"decayPeriod\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"reductionFactor\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"variableFeeControl\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"protocolShare\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"maxVolatilityAccumulator\",\"type\":\"uint24\"}],\"name\":\"StaticFeeParametersSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"amountsIn\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"amountsOut\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"volatilityAccumulator\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"totalFees\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"protocolFees\",\"type\":\"bytes32\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"}],\"name\":\"TransferBatch\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"amounts\",\"type\":\"bytes32[]\"}],\"name\":\"WithdrawnFromBins\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"approved\",\"type\":\"bool\"}],\"name\":\"approveForAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"accounts\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"}],\"name\":\"balanceOfBatch\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"batchBalances\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"}],\"name\":\"batchTransferFrom\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsToBurn\",\"type\":\"uint256[]\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"amounts\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"collectProtocolFees\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"collectedProtocolFees\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractILBFlashLoanCallback\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"amounts\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"forceDecay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getActiveId\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"activeId\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"getBin\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"binReserveX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"binReserveY\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBinStep\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFactory\",\"outputs\":[{\"internalType\":\"contractILBFactory\",\"name\":\"factory\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"}],\"name\":\"getIdFromPrice\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"swapForY\",\"type\":\"bool\"},{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"getNextNonEmptyBin\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"nextId\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOracleParameters\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"sampleLifetime\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"size\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"activeSize\",\"type\":\"uint16\"},{\"internalType\":\"uint40\",\"name\":\"lastUpdated\",\"type\":\"uint40\"},{\"internalType\":\"uint40\",\"name\":\"firstTimestamp\",\"type\":\"uint40\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint40\",\"name\":\"lookupTimestamp\",\"type\":\"uint40\"}],\"name\":\"getOracleSampleAt\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"cumulativeId\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"cumulativeVolatility\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"cumulativeBinCrossed\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"getPriceFromId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolFees\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"protocolFeeX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"protocolFeeY\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"reserveX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveY\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStaticFeeParameters\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"baseFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"filterPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"decayPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"reductionFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"variableFeeControl\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"protocolShare\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"maxVolatilityAccumulator\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"amountOut\",\"type\":\"uint128\"},{\"internalType\":\"bool\",\"name\":\"swapForY\",\"type\":\"bool\"}],\"name\":\"getSwapIn\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"amountIn\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"amountOutLeft\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"amountIn\",\"type\":\"uint128\"},{\"internalType\":\"bool\",\"name\":\"swapForY\",\"type\":\"bool\"}],\"name\":\"getSwapOut\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"amountInLeft\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"amountOut\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"fee\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenX\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenX\",\"type\":\"address\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokenY\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenY\",\"type\":\"address\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVariableFeeParameters\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"volatilityAccumulator\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"volatilityReference\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"idReference\",\"type\":\"uint24\"},{\"internalType\":\"uint40\",\"name\":\"timeOfLastUpdate\",\"type\":\"uint40\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"newLength\",\"type\":\"uint16\"}],\"name\":\"increaseOracleLength\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"baseFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"filterPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"decayPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"reductionFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"variableFeeControl\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"protocolShare\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"maxVolatilityAccumulator\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"activeId\",\"type\":\"uint24\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"isApprovedForAll\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"bytes32[]\",\"name\":\"liquidityConfigs\",\"type\":\"bytes32[]\"},{\"internalType\":\"address\",\"name\":\"refundTo\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"amountsReceived\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"amountsLeft\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"liquidityMinted\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"baseFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"filterPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"decayPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"reductionFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"variableFeeControl\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"protocolShare\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"maxVolatilityAccumulator\",\"type\":\"uint24\"}],\"name\":\"setStaticFeeParameters\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"swapForY\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"amountsOut\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// TraderJoeV21PairABI is the input ABI used to generate the binding from.
// Deprecated: Use TraderJoeV21PairMetaData.ABI instead.
var TraderJoeV21PairABI = TraderJoeV21PairMetaData.ABI

// TraderJoeV21Pair is an auto generated Go binding around an Ethereum contract.
type TraderJoeV21Pair struct {
	TraderJoeV21PairCaller     // Read-only binding to the contract
	TraderJoeV21PairTransactor // Write-only binding to the contract
	TraderJoeV21PairFilterer   // Log filterer for contract events
}

// TraderJoeV21PairCaller is an auto generated read-only Go binding around an Ethereum contract.
type TraderJoeV21PairCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV21PairTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TraderJoeV21PairTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV21PairFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TraderJoeV21PairFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV21PairSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TraderJoeV21PairSession struct {
	Contract     *TraderJoeV21Pair // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TraderJoeV21PairCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TraderJoeV21PairCallerSession struct {
	Contract *TraderJoeV21PairCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// TraderJoeV21PairTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TraderJoeV21PairTransactorSession struct {
	Contract     *TraderJoeV21PairTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// TraderJoeV21PairRaw is an auto generated low-level Go binding around an Ethereum contract.
type TraderJoeV21PairRaw struct {
	Contract *TraderJoeV21Pair // Generic contract binding to access the raw methods on
}

// TraderJoeV21PairCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TraderJoeV21PairCallerRaw struct {
	Contract *TraderJoeV21PairCaller // Generic read-only contract binding to access the raw methods on
}

// TraderJoeV21PairTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TraderJoeV21PairTransactorRaw struct {
	Contract *TraderJoeV21PairTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTraderJoeV21Pair creates a new instance of TraderJoeV21Pair, bound to a specific deployed contract.
func NewTraderJoeV21Pair(address common.Address, backend bind.ContractBackend) (*TraderJoeV21Pair, error) {
	contract, err := bindTraderJoeV21Pair(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21Pair{TraderJoeV21PairCaller: TraderJoeV21PairCaller{contract: contract}, TraderJoeV21PairTransactor: TraderJoeV21PairTransactor{contract: contract}, TraderJoeV21PairFilterer: TraderJoeV21PairFilterer{contract: contract}}, nil
}

// NewTraderJoeV21PairCaller creates a new read-only instance of TraderJoeV21Pair, bound to a specific deployed contract.
func NewTraderJoeV21PairCaller(address common.Address, caller bind.ContractCaller) (*TraderJoeV21PairCaller, error) {
	contract, err := bindTraderJoeV21Pair(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairCaller{contract: contract}, nil
}

// NewTraderJoeV21PairTransactor creates a new write-only instance of TraderJoeV21Pair, bound to a specific deployed contract.
func NewTraderJoeV21PairTransactor(address common.Address, transactor bind.ContractTransactor) (*TraderJoeV21PairTransactor, error) {
	contract, err := bindTraderJoeV21Pair(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairTransactor{contract: contract}, nil
}

// NewTraderJoeV21PairFilterer creates a new log filterer instance of TraderJoeV21Pair, bound to a specific deployed contract.
func NewTraderJoeV21PairFilterer(address common.Address, filterer bind.ContractFilterer) (*TraderJoeV21PairFilterer, error) {
	contract, err := bindTraderJoeV21Pair(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairFilterer{contract: contract}, nil
}

// bindTraderJoeV21Pair binds a generic wrapper to an already deployed contract.
func bindTraderJoeV21Pair(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TraderJoeV21PairMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TraderJoeV21Pair *TraderJoeV21PairRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TraderJoeV21Pair.Contract.TraderJoeV21PairCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TraderJoeV21Pair *TraderJoeV21PairRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.TraderJoeV21PairTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TraderJoeV21Pair *TraderJoeV21PairRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.TraderJoeV21PairTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TraderJoeV21Pair *TraderJoeV21PairCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TraderJoeV21Pair.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.contract.Transact(opts, method, params...)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) BalanceOf(opts *bind.CallOpts, account common.Address, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "balanceOf", account, id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.BalanceOf(&_TraderJoeV21Pair.CallOpts, account, id)
}

// BalanceOf is a free data retrieval call binding the contract method 0x00fdd58e.
//
// Solidity: function balanceOf(address account, uint256 id) view returns(uint256)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) BalanceOf(account common.Address, id *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.BalanceOf(&_TraderJoeV21Pair.CallOpts, account, id)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[] batchBalances)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) BalanceOfBatch(opts *bind.CallOpts, accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "balanceOfBatch", accounts, ids)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[] batchBalances)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _TraderJoeV21Pair.Contract.BalanceOfBatch(&_TraderJoeV21Pair.CallOpts, accounts, ids)
}

// BalanceOfBatch is a free data retrieval call binding the contract method 0x4e1273f4.
//
// Solidity: function balanceOfBatch(address[] accounts, uint256[] ids) view returns(uint256[] batchBalances)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) BalanceOfBatch(accounts []common.Address, ids []*big.Int) ([]*big.Int, error) {
	return _TraderJoeV21Pair.Contract.BalanceOfBatch(&_TraderJoeV21Pair.CallOpts, accounts, ids)
}

// GetActiveId is a free data retrieval call binding the contract method 0xdbe65edc.
//
// Solidity: function getActiveId() view returns(uint24 activeId)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetActiveId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getActiveId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetActiveId is a free data retrieval call binding the contract method 0xdbe65edc.
//
// Solidity: function getActiveId() view returns(uint24 activeId)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetActiveId() (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.GetActiveId(&_TraderJoeV21Pair.CallOpts)
}

// GetActiveId is a free data retrieval call binding the contract method 0xdbe65edc.
//
// Solidity: function getActiveId() view returns(uint24 activeId)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetActiveId() (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.GetActiveId(&_TraderJoeV21Pair.CallOpts)
}

// GetBin is a free data retrieval call binding the contract method 0x0abe9688.
//
// Solidity: function getBin(uint24 id) view returns(uint128 binReserveX, uint128 binReserveY)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetBin(opts *bind.CallOpts, id *big.Int) (struct {
	BinReserveX *big.Int
	BinReserveY *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getBin", id)

	outstruct := new(struct {
		BinReserveX *big.Int
		BinReserveY *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BinReserveX = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.BinReserveY = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetBin is a free data retrieval call binding the contract method 0x0abe9688.
//
// Solidity: function getBin(uint24 id) view returns(uint128 binReserveX, uint128 binReserveY)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetBin(id *big.Int) (struct {
	BinReserveX *big.Int
	BinReserveY *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetBin(&_TraderJoeV21Pair.CallOpts, id)
}

// GetBin is a free data retrieval call binding the contract method 0x0abe9688.
//
// Solidity: function getBin(uint24 id) view returns(uint128 binReserveX, uint128 binReserveY)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetBin(id *big.Int) (struct {
	BinReserveX *big.Int
	BinReserveY *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetBin(&_TraderJoeV21Pair.CallOpts, id)
}

// GetBinStep is a free data retrieval call binding the contract method 0x17f11ecc.
//
// Solidity: function getBinStep() pure returns(uint16)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetBinStep(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getBinStep")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// GetBinStep is a free data retrieval call binding the contract method 0x17f11ecc.
//
// Solidity: function getBinStep() pure returns(uint16)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetBinStep() (uint16, error) {
	return _TraderJoeV21Pair.Contract.GetBinStep(&_TraderJoeV21Pair.CallOpts)
}

// GetBinStep is a free data retrieval call binding the contract method 0x17f11ecc.
//
// Solidity: function getBinStep() pure returns(uint16)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetBinStep() (uint16, error) {
	return _TraderJoeV21Pair.Contract.GetBinStep(&_TraderJoeV21Pair.CallOpts)
}

// GetFactory is a free data retrieval call binding the contract method 0x88cc58e4.
//
// Solidity: function getFactory() view returns(address factory)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetFactory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getFactory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetFactory is a free data retrieval call binding the contract method 0x88cc58e4.
//
// Solidity: function getFactory() view returns(address factory)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetFactory() (common.Address, error) {
	return _TraderJoeV21Pair.Contract.GetFactory(&_TraderJoeV21Pair.CallOpts)
}

// GetFactory is a free data retrieval call binding the contract method 0x88cc58e4.
//
// Solidity: function getFactory() view returns(address factory)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetFactory() (common.Address, error) {
	return _TraderJoeV21Pair.Contract.GetFactory(&_TraderJoeV21Pair.CallOpts)
}

// GetIdFromPrice is a free data retrieval call binding the contract method 0xf5e29329.
//
// Solidity: function getIdFromPrice(uint256 price) pure returns(uint24 id)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetIdFromPrice(opts *bind.CallOpts, price *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getIdFromPrice", price)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetIdFromPrice is a free data retrieval call binding the contract method 0xf5e29329.
//
// Solidity: function getIdFromPrice(uint256 price) pure returns(uint24 id)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetIdFromPrice(price *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.GetIdFromPrice(&_TraderJoeV21Pair.CallOpts, price)
}

// GetIdFromPrice is a free data retrieval call binding the contract method 0xf5e29329.
//
// Solidity: function getIdFromPrice(uint256 price) pure returns(uint24 id)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetIdFromPrice(price *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.GetIdFromPrice(&_TraderJoeV21Pair.CallOpts, price)
}

// GetNextNonEmptyBin is a free data retrieval call binding the contract method 0xa41a01fb.
//
// Solidity: function getNextNonEmptyBin(bool swapForY, uint24 id) view returns(uint24 nextId)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetNextNonEmptyBin(opts *bind.CallOpts, swapForY bool, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getNextNonEmptyBin", swapForY, id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNextNonEmptyBin is a free data retrieval call binding the contract method 0xa41a01fb.
//
// Solidity: function getNextNonEmptyBin(bool swapForY, uint24 id) view returns(uint24 nextId)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetNextNonEmptyBin(swapForY bool, id *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.GetNextNonEmptyBin(&_TraderJoeV21Pair.CallOpts, swapForY, id)
}

// GetNextNonEmptyBin is a free data retrieval call binding the contract method 0xa41a01fb.
//
// Solidity: function getNextNonEmptyBin(bool swapForY, uint24 id) view returns(uint24 nextId)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetNextNonEmptyBin(swapForY bool, id *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.GetNextNonEmptyBin(&_TraderJoeV21Pair.CallOpts, swapForY, id)
}

// GetOracleParameters is a free data retrieval call binding the contract method 0x55182894.
//
// Solidity: function getOracleParameters() view returns(uint8 sampleLifetime, uint16 size, uint16 activeSize, uint40 lastUpdated, uint40 firstTimestamp)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetOracleParameters(opts *bind.CallOpts) (struct {
	SampleLifetime uint8
	Size           uint16
	ActiveSize     uint16
	LastUpdated    *big.Int
	FirstTimestamp *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getOracleParameters")

	outstruct := new(struct {
		SampleLifetime uint8
		Size           uint16
		ActiveSize     uint16
		LastUpdated    *big.Int
		FirstTimestamp *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SampleLifetime = *abi.ConvertType(out[0], new(uint8)).(*uint8)
	outstruct.Size = *abi.ConvertType(out[1], new(uint16)).(*uint16)
	outstruct.ActiveSize = *abi.ConvertType(out[2], new(uint16)).(*uint16)
	outstruct.LastUpdated = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.FirstTimestamp = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetOracleParameters is a free data retrieval call binding the contract method 0x55182894.
//
// Solidity: function getOracleParameters() view returns(uint8 sampleLifetime, uint16 size, uint16 activeSize, uint40 lastUpdated, uint40 firstTimestamp)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetOracleParameters() (struct {
	SampleLifetime uint8
	Size           uint16
	ActiveSize     uint16
	LastUpdated    *big.Int
	FirstTimestamp *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetOracleParameters(&_TraderJoeV21Pair.CallOpts)
}

// GetOracleParameters is a free data retrieval call binding the contract method 0x55182894.
//
// Solidity: function getOracleParameters() view returns(uint8 sampleLifetime, uint16 size, uint16 activeSize, uint40 lastUpdated, uint40 firstTimestamp)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetOracleParameters() (struct {
	SampleLifetime uint8
	Size           uint16
	ActiveSize     uint16
	LastUpdated    *big.Int
	FirstTimestamp *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetOracleParameters(&_TraderJoeV21Pair.CallOpts)
}

// GetOracleSampleAt is a free data retrieval call binding the contract method 0x8940a16a.
//
// Solidity: function getOracleSampleAt(uint40 lookupTimestamp) view returns(uint64 cumulativeId, uint64 cumulativeVolatility, uint64 cumulativeBinCrossed)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetOracleSampleAt(opts *bind.CallOpts, lookupTimestamp *big.Int) (struct {
	CumulativeId         uint64
	CumulativeVolatility uint64
	CumulativeBinCrossed uint64
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getOracleSampleAt", lookupTimestamp)

	outstruct := new(struct {
		CumulativeId         uint64
		CumulativeVolatility uint64
		CumulativeBinCrossed uint64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.CumulativeId = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.CumulativeVolatility = *abi.ConvertType(out[1], new(uint64)).(*uint64)
	outstruct.CumulativeBinCrossed = *abi.ConvertType(out[2], new(uint64)).(*uint64)

	return *outstruct, err

}

// GetOracleSampleAt is a free data retrieval call binding the contract method 0x8940a16a.
//
// Solidity: function getOracleSampleAt(uint40 lookupTimestamp) view returns(uint64 cumulativeId, uint64 cumulativeVolatility, uint64 cumulativeBinCrossed)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetOracleSampleAt(lookupTimestamp *big.Int) (struct {
	CumulativeId         uint64
	CumulativeVolatility uint64
	CumulativeBinCrossed uint64
}, error) {
	return _TraderJoeV21Pair.Contract.GetOracleSampleAt(&_TraderJoeV21Pair.CallOpts, lookupTimestamp)
}

// GetOracleSampleAt is a free data retrieval call binding the contract method 0x8940a16a.
//
// Solidity: function getOracleSampleAt(uint40 lookupTimestamp) view returns(uint64 cumulativeId, uint64 cumulativeVolatility, uint64 cumulativeBinCrossed)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetOracleSampleAt(lookupTimestamp *big.Int) (struct {
	CumulativeId         uint64
	CumulativeVolatility uint64
	CumulativeBinCrossed uint64
}, error) {
	return _TraderJoeV21Pair.Contract.GetOracleSampleAt(&_TraderJoeV21Pair.CallOpts, lookupTimestamp)
}

// GetPriceFromId is a free data retrieval call binding the contract method 0x4c7cffbd.
//
// Solidity: function getPriceFromId(uint24 id) pure returns(uint256 price)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetPriceFromId(opts *bind.CallOpts, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getPriceFromId", id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPriceFromId is a free data retrieval call binding the contract method 0x4c7cffbd.
//
// Solidity: function getPriceFromId(uint24 id) pure returns(uint256 price)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetPriceFromId(id *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.GetPriceFromId(&_TraderJoeV21Pair.CallOpts, id)
}

// GetPriceFromId is a free data retrieval call binding the contract method 0x4c7cffbd.
//
// Solidity: function getPriceFromId(uint24 id) pure returns(uint256 price)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetPriceFromId(id *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.GetPriceFromId(&_TraderJoeV21Pair.CallOpts, id)
}

// GetProtocolFees is a free data retrieval call binding the contract method 0xd8dfcea0.
//
// Solidity: function getProtocolFees() view returns(uint128 protocolFeeX, uint128 protocolFeeY)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetProtocolFees(opts *bind.CallOpts) (struct {
	ProtocolFeeX *big.Int
	ProtocolFeeY *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getProtocolFees")

	outstruct := new(struct {
		ProtocolFeeX *big.Int
		ProtocolFeeY *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ProtocolFeeX = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ProtocolFeeY = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetProtocolFees is a free data retrieval call binding the contract method 0xd8dfcea0.
//
// Solidity: function getProtocolFees() view returns(uint128 protocolFeeX, uint128 protocolFeeY)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetProtocolFees() (struct {
	ProtocolFeeX *big.Int
	ProtocolFeeY *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetProtocolFees(&_TraderJoeV21Pair.CallOpts)
}

// GetProtocolFees is a free data retrieval call binding the contract method 0xd8dfcea0.
//
// Solidity: function getProtocolFees() view returns(uint128 protocolFeeX, uint128 protocolFeeY)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetProtocolFees() (struct {
	ProtocolFeeX *big.Int
	ProtocolFeeY *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetProtocolFees(&_TraderJoeV21Pair.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint128 reserveX, uint128 reserveY)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetReserves(opts *bind.CallOpts) (struct {
	ReserveX *big.Int
	ReserveY *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getReserves")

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

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint128 reserveX, uint128 reserveY)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetReserves() (struct {
	ReserveX *big.Int
	ReserveY *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetReserves(&_TraderJoeV21Pair.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint128 reserveX, uint128 reserveY)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetReserves() (struct {
	ReserveX *big.Int
	ReserveY *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetReserves(&_TraderJoeV21Pair.CallOpts)
}

// GetStaticFeeParameters is a free data retrieval call binding the contract method 0x7ca0de30.
//
// Solidity: function getStaticFeeParameters() view returns(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetStaticFeeParameters(opts *bind.CallOpts) (struct {
	BaseFactor               uint16
	FilterPeriod             uint16
	DecayPeriod              uint16
	ReductionFactor          uint16
	VariableFeeControl       *big.Int
	ProtocolShare            uint16
	MaxVolatilityAccumulator *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getStaticFeeParameters")

	outstruct := new(struct {
		BaseFactor               uint16
		FilterPeriod             uint16
		DecayPeriod              uint16
		ReductionFactor          uint16
		VariableFeeControl       *big.Int
		ProtocolShare            uint16
		MaxVolatilityAccumulator *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BaseFactor = *abi.ConvertType(out[0], new(uint16)).(*uint16)
	outstruct.FilterPeriod = *abi.ConvertType(out[1], new(uint16)).(*uint16)
	outstruct.DecayPeriod = *abi.ConvertType(out[2], new(uint16)).(*uint16)
	outstruct.ReductionFactor = *abi.ConvertType(out[3], new(uint16)).(*uint16)
	outstruct.VariableFeeControl = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.ProtocolShare = *abi.ConvertType(out[5], new(uint16)).(*uint16)
	outstruct.MaxVolatilityAccumulator = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetStaticFeeParameters is a free data retrieval call binding the contract method 0x7ca0de30.
//
// Solidity: function getStaticFeeParameters() view returns(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetStaticFeeParameters() (struct {
	BaseFactor               uint16
	FilterPeriod             uint16
	DecayPeriod              uint16
	ReductionFactor          uint16
	VariableFeeControl       *big.Int
	ProtocolShare            uint16
	MaxVolatilityAccumulator *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetStaticFeeParameters(&_TraderJoeV21Pair.CallOpts)
}

// GetStaticFeeParameters is a free data retrieval call binding the contract method 0x7ca0de30.
//
// Solidity: function getStaticFeeParameters() view returns(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetStaticFeeParameters() (struct {
	BaseFactor               uint16
	FilterPeriod             uint16
	DecayPeriod              uint16
	ReductionFactor          uint16
	VariableFeeControl       *big.Int
	ProtocolShare            uint16
	MaxVolatilityAccumulator *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetStaticFeeParameters(&_TraderJoeV21Pair.CallOpts)
}

// GetSwapIn is a free data retrieval call binding the contract method 0xabcd7830.
//
// Solidity: function getSwapIn(uint128 amountOut, bool swapForY) view returns(uint128 amountIn, uint128 amountOutLeft, uint128 fee)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetSwapIn(opts *bind.CallOpts, amountOut *big.Int, swapForY bool) (struct {
	AmountIn      *big.Int
	AmountOutLeft *big.Int
	Fee           *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getSwapIn", amountOut, swapForY)

	outstruct := new(struct {
		AmountIn      *big.Int
		AmountOutLeft *big.Int
		Fee           *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountIn = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.AmountOutLeft = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Fee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetSwapIn is a free data retrieval call binding the contract method 0xabcd7830.
//
// Solidity: function getSwapIn(uint128 amountOut, bool swapForY) view returns(uint128 amountIn, uint128 amountOutLeft, uint128 fee)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetSwapIn(amountOut *big.Int, swapForY bool) (struct {
	AmountIn      *big.Int
	AmountOutLeft *big.Int
	Fee           *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetSwapIn(&_TraderJoeV21Pair.CallOpts, amountOut, swapForY)
}

// GetSwapIn is a free data retrieval call binding the contract method 0xabcd7830.
//
// Solidity: function getSwapIn(uint128 amountOut, bool swapForY) view returns(uint128 amountIn, uint128 amountOutLeft, uint128 fee)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetSwapIn(amountOut *big.Int, swapForY bool) (struct {
	AmountIn      *big.Int
	AmountOutLeft *big.Int
	Fee           *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetSwapIn(&_TraderJoeV21Pair.CallOpts, amountOut, swapForY)
}

// GetSwapOut is a free data retrieval call binding the contract method 0xe77366f8.
//
// Solidity: function getSwapOut(uint128 amountIn, bool swapForY) view returns(uint128 amountInLeft, uint128 amountOut, uint128 fee)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetSwapOut(opts *bind.CallOpts, amountIn *big.Int, swapForY bool) (struct {
	AmountInLeft *big.Int
	AmountOut    *big.Int
	Fee          *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getSwapOut", amountIn, swapForY)

	outstruct := new(struct {
		AmountInLeft *big.Int
		AmountOut    *big.Int
		Fee          *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountInLeft = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.AmountOut = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Fee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetSwapOut is a free data retrieval call binding the contract method 0xe77366f8.
//
// Solidity: function getSwapOut(uint128 amountIn, bool swapForY) view returns(uint128 amountInLeft, uint128 amountOut, uint128 fee)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetSwapOut(amountIn *big.Int, swapForY bool) (struct {
	AmountInLeft *big.Int
	AmountOut    *big.Int
	Fee          *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetSwapOut(&_TraderJoeV21Pair.CallOpts, amountIn, swapForY)
}

// GetSwapOut is a free data retrieval call binding the contract method 0xe77366f8.
//
// Solidity: function getSwapOut(uint128 amountIn, bool swapForY) view returns(uint128 amountInLeft, uint128 amountOut, uint128 fee)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetSwapOut(amountIn *big.Int, swapForY bool) (struct {
	AmountInLeft *big.Int
	AmountOut    *big.Int
	Fee          *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetSwapOut(&_TraderJoeV21Pair.CallOpts, amountIn, swapForY)
}

// GetTokenX is a free data retrieval call binding the contract method 0x05e8746d.
//
// Solidity: function getTokenX() pure returns(address tokenX)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetTokenX(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getTokenX")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTokenX is a free data retrieval call binding the contract method 0x05e8746d.
//
// Solidity: function getTokenX() pure returns(address tokenX)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetTokenX() (common.Address, error) {
	return _TraderJoeV21Pair.Contract.GetTokenX(&_TraderJoeV21Pair.CallOpts)
}

// GetTokenX is a free data retrieval call binding the contract method 0x05e8746d.
//
// Solidity: function getTokenX() pure returns(address tokenX)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetTokenX() (common.Address, error) {
	return _TraderJoeV21Pair.Contract.GetTokenX(&_TraderJoeV21Pair.CallOpts)
}

// GetTokenY is a free data retrieval call binding the contract method 0xda10610c.
//
// Solidity: function getTokenY() pure returns(address tokenY)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetTokenY(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getTokenY")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTokenY is a free data retrieval call binding the contract method 0xda10610c.
//
// Solidity: function getTokenY() pure returns(address tokenY)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetTokenY() (common.Address, error) {
	return _TraderJoeV21Pair.Contract.GetTokenY(&_TraderJoeV21Pair.CallOpts)
}

// GetTokenY is a free data retrieval call binding the contract method 0xda10610c.
//
// Solidity: function getTokenY() pure returns(address tokenY)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetTokenY() (common.Address, error) {
	return _TraderJoeV21Pair.Contract.GetTokenY(&_TraderJoeV21Pair.CallOpts)
}

// GetVariableFeeParameters is a free data retrieval call binding the contract method 0x8d7024e5.
//
// Solidity: function getVariableFeeParameters() view returns(uint24 volatilityAccumulator, uint24 volatilityReference, uint24 idReference, uint40 timeOfLastUpdate)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) GetVariableFeeParameters(opts *bind.CallOpts) (struct {
	VolatilityAccumulator *big.Int
	VolatilityReference   *big.Int
	IdReference           *big.Int
	TimeOfLastUpdate      *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "getVariableFeeParameters")

	outstruct := new(struct {
		VolatilityAccumulator *big.Int
		VolatilityReference   *big.Int
		IdReference           *big.Int
		TimeOfLastUpdate      *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.VolatilityAccumulator = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.VolatilityReference = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.IdReference = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.TimeOfLastUpdate = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetVariableFeeParameters is a free data retrieval call binding the contract method 0x8d7024e5.
//
// Solidity: function getVariableFeeParameters() view returns(uint24 volatilityAccumulator, uint24 volatilityReference, uint24 idReference, uint40 timeOfLastUpdate)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) GetVariableFeeParameters() (struct {
	VolatilityAccumulator *big.Int
	VolatilityReference   *big.Int
	IdReference           *big.Int
	TimeOfLastUpdate      *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetVariableFeeParameters(&_TraderJoeV21Pair.CallOpts)
}

// GetVariableFeeParameters is a free data retrieval call binding the contract method 0x8d7024e5.
//
// Solidity: function getVariableFeeParameters() view returns(uint24 volatilityAccumulator, uint24 volatilityReference, uint24 idReference, uint40 timeOfLastUpdate)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) GetVariableFeeParameters() (struct {
	VolatilityAccumulator *big.Int
	VolatilityReference   *big.Int
	IdReference           *big.Int
	TimeOfLastUpdate      *big.Int
}, error) {
	return _TraderJoeV21Pair.Contract.GetVariableFeeParameters(&_TraderJoeV21Pair.CallOpts)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address spender) view returns(bool)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) IsApprovedForAll(opts *bind.CallOpts, owner common.Address, spender common.Address) (bool, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "isApprovedForAll", owner, spender)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address spender) view returns(bool)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) IsApprovedForAll(owner common.Address, spender common.Address) (bool, error) {
	return _TraderJoeV21Pair.Contract.IsApprovedForAll(&_TraderJoeV21Pair.CallOpts, owner, spender)
}

// IsApprovedForAll is a free data retrieval call binding the contract method 0xe985e9c5.
//
// Solidity: function isApprovedForAll(address owner, address spender) view returns(bool)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) IsApprovedForAll(owner common.Address, spender common.Address) (bool, error) {
	return _TraderJoeV21Pair.Contract.IsApprovedForAll(&_TraderJoeV21Pair.CallOpts, owner, spender)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) Name() (string, error) {
	return _TraderJoeV21Pair.Contract.Name(&_TraderJoeV21Pair.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) Name() (string, error) {
	return _TraderJoeV21Pair.Contract.Name(&_TraderJoeV21Pair.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) Symbol() (string, error) {
	return _TraderJoeV21Pair.Contract.Symbol(&_TraderJoeV21Pair.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) Symbol() (string, error) {
	return _TraderJoeV21Pair.Contract.Symbol(&_TraderJoeV21Pair.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_TraderJoeV21Pair *TraderJoeV21PairCaller) TotalSupply(opts *bind.CallOpts, id *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV21Pair.contract.Call(opts, &out, "totalSupply", id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) TotalSupply(id *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.TotalSupply(&_TraderJoeV21Pair.CallOpts, id)
}

// TotalSupply is a free data retrieval call binding the contract method 0xbd85b039.
//
// Solidity: function totalSupply(uint256 id) view returns(uint256)
func (_TraderJoeV21Pair *TraderJoeV21PairCallerSession) TotalSupply(id *big.Int) (*big.Int, error) {
	return _TraderJoeV21Pair.Contract.TotalSupply(&_TraderJoeV21Pair.CallOpts, id)
}

// ApproveForAll is a paid mutator transaction binding the contract method 0xe584b654.
//
// Solidity: function approveForAll(address spender, bool approved) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) ApproveForAll(opts *bind.TransactOpts, spender common.Address, approved bool) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "approveForAll", spender, approved)
}

// ApproveForAll is a paid mutator transaction binding the contract method 0xe584b654.
//
// Solidity: function approveForAll(address spender, bool approved) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairSession) ApproveForAll(spender common.Address, approved bool) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.ApproveForAll(&_TraderJoeV21Pair.TransactOpts, spender, approved)
}

// ApproveForAll is a paid mutator transaction binding the contract method 0xe584b654.
//
// Solidity: function approveForAll(address spender, bool approved) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) ApproveForAll(spender common.Address, approved bool) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.ApproveForAll(&_TraderJoeV21Pair.TransactOpts, spender, approved)
}

// BatchTransferFrom is a paid mutator transaction binding the contract method 0x17fad7fc.
//
// Solidity: function batchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) BatchTransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "batchTransferFrom", from, to, ids, amounts)
}

// BatchTransferFrom is a paid mutator transaction binding the contract method 0x17fad7fc.
//
// Solidity: function batchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairSession) BatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.BatchTransferFrom(&_TraderJoeV21Pair.TransactOpts, from, to, ids, amounts)
}

// BatchTransferFrom is a paid mutator transaction binding the contract method 0x17fad7fc.
//
// Solidity: function batchTransferFrom(address from, address to, uint256[] ids, uint256[] amounts) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) BatchTransferFrom(from common.Address, to common.Address, ids []*big.Int, amounts []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.BatchTransferFrom(&_TraderJoeV21Pair.TransactOpts, from, to, ids, amounts)
}

// Burn is a paid mutator transaction binding the contract method 0xc9939f5e.
//
// Solidity: function burn(address from, address to, uint256[] ids, uint256[] amountsToBurn) returns(bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) Burn(opts *bind.TransactOpts, from common.Address, to common.Address, ids []*big.Int, amountsToBurn []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "burn", from, to, ids, amountsToBurn)
}

// Burn is a paid mutator transaction binding the contract method 0xc9939f5e.
//
// Solidity: function burn(address from, address to, uint256[] ids, uint256[] amountsToBurn) returns(bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) Burn(from common.Address, to common.Address, ids []*big.Int, amountsToBurn []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.Burn(&_TraderJoeV21Pair.TransactOpts, from, to, ids, amountsToBurn)
}

// Burn is a paid mutator transaction binding the contract method 0xc9939f5e.
//
// Solidity: function burn(address from, address to, uint256[] ids, uint256[] amountsToBurn) returns(bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) Burn(from common.Address, to common.Address, ids []*big.Int, amountsToBurn []*big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.Burn(&_TraderJoeV21Pair.TransactOpts, from, to, ids, amountsToBurn)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0xa1af5b9a.
//
// Solidity: function collectProtocolFees() returns(bytes32 collectedProtocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) CollectProtocolFees(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "collectProtocolFees")
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0xa1af5b9a.
//
// Solidity: function collectProtocolFees() returns(bytes32 collectedProtocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) CollectProtocolFees() (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.CollectProtocolFees(&_TraderJoeV21Pair.TransactOpts)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0xa1af5b9a.
//
// Solidity: function collectProtocolFees() returns(bytes32 collectedProtocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) CollectProtocolFees() (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.CollectProtocolFees(&_TraderJoeV21Pair.TransactOpts)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xea3446bf.
//
// Solidity: function flashLoan(address receiver, bytes32 amounts, bytes data) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) FlashLoan(opts *bind.TransactOpts, receiver common.Address, amounts [32]byte, data []byte) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "flashLoan", receiver, amounts, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xea3446bf.
//
// Solidity: function flashLoan(address receiver, bytes32 amounts, bytes data) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairSession) FlashLoan(receiver common.Address, amounts [32]byte, data []byte) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.FlashLoan(&_TraderJoeV21Pair.TransactOpts, receiver, amounts, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xea3446bf.
//
// Solidity: function flashLoan(address receiver, bytes32 amounts, bytes data) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) FlashLoan(receiver common.Address, amounts [32]byte, data []byte) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.FlashLoan(&_TraderJoeV21Pair.TransactOpts, receiver, amounts, data)
}

// ForceDecay is a paid mutator transaction binding the contract method 0xd3b9fbe4.
//
// Solidity: function forceDecay() returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) ForceDecay(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "forceDecay")
}

// ForceDecay is a paid mutator transaction binding the contract method 0xd3b9fbe4.
//
// Solidity: function forceDecay() returns()
func (_TraderJoeV21Pair *TraderJoeV21PairSession) ForceDecay() (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.ForceDecay(&_TraderJoeV21Pair.TransactOpts)
}

// ForceDecay is a paid mutator transaction binding the contract method 0xd3b9fbe4.
//
// Solidity: function forceDecay() returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) ForceDecay() (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.ForceDecay(&_TraderJoeV21Pair.TransactOpts)
}

// IncreaseOracleLength is a paid mutator transaction binding the contract method 0xc7bd6586.
//
// Solidity: function increaseOracleLength(uint16 newLength) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) IncreaseOracleLength(opts *bind.TransactOpts, newLength uint16) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "increaseOracleLength", newLength)
}

// IncreaseOracleLength is a paid mutator transaction binding the contract method 0xc7bd6586.
//
// Solidity: function increaseOracleLength(uint16 newLength) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairSession) IncreaseOracleLength(newLength uint16) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.IncreaseOracleLength(&_TraderJoeV21Pair.TransactOpts, newLength)
}

// IncreaseOracleLength is a paid mutator transaction binding the contract method 0xc7bd6586.
//
// Solidity: function increaseOracleLength(uint16 newLength) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) IncreaseOracleLength(newLength uint16) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.IncreaseOracleLength(&_TraderJoeV21Pair.TransactOpts, newLength)
}

// Initialize is a paid mutator transaction binding the contract method 0x47973bff.
//
// Solidity: function initialize(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator, uint24 activeId) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) Initialize(opts *bind.TransactOpts, baseFactor uint16, filterPeriod uint16, decayPeriod uint16, reductionFactor uint16, variableFeeControl *big.Int, protocolShare uint16, maxVolatilityAccumulator *big.Int, activeId *big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "initialize", baseFactor, filterPeriod, decayPeriod, reductionFactor, variableFeeControl, protocolShare, maxVolatilityAccumulator, activeId)
}

// Initialize is a paid mutator transaction binding the contract method 0x47973bff.
//
// Solidity: function initialize(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator, uint24 activeId) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairSession) Initialize(baseFactor uint16, filterPeriod uint16, decayPeriod uint16, reductionFactor uint16, variableFeeControl *big.Int, protocolShare uint16, maxVolatilityAccumulator *big.Int, activeId *big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.Initialize(&_TraderJoeV21Pair.TransactOpts, baseFactor, filterPeriod, decayPeriod, reductionFactor, variableFeeControl, protocolShare, maxVolatilityAccumulator, activeId)
}

// Initialize is a paid mutator transaction binding the contract method 0x47973bff.
//
// Solidity: function initialize(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator, uint24 activeId) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) Initialize(baseFactor uint16, filterPeriod uint16, decayPeriod uint16, reductionFactor uint16, variableFeeControl *big.Int, protocolShare uint16, maxVolatilityAccumulator *big.Int, activeId *big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.Initialize(&_TraderJoeV21Pair.TransactOpts, baseFactor, filterPeriod, decayPeriod, reductionFactor, variableFeeControl, protocolShare, maxVolatilityAccumulator, activeId)
}

// Mint is a paid mutator transaction binding the contract method 0x383d15c5.
//
// Solidity: function mint(address to, bytes32[] liquidityConfigs, address refundTo) returns(bytes32 amountsReceived, bytes32 amountsLeft, uint256[] liquidityMinted)
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) Mint(opts *bind.TransactOpts, to common.Address, liquidityConfigs [][32]byte, refundTo common.Address) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "mint", to, liquidityConfigs, refundTo)
}

// Mint is a paid mutator transaction binding the contract method 0x383d15c5.
//
// Solidity: function mint(address to, bytes32[] liquidityConfigs, address refundTo) returns(bytes32 amountsReceived, bytes32 amountsLeft, uint256[] liquidityMinted)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) Mint(to common.Address, liquidityConfigs [][32]byte, refundTo common.Address) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.Mint(&_TraderJoeV21Pair.TransactOpts, to, liquidityConfigs, refundTo)
}

// Mint is a paid mutator transaction binding the contract method 0x383d15c5.
//
// Solidity: function mint(address to, bytes32[] liquidityConfigs, address refundTo) returns(bytes32 amountsReceived, bytes32 amountsLeft, uint256[] liquidityMinted)
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) Mint(to common.Address, liquidityConfigs [][32]byte, refundTo common.Address) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.Mint(&_TraderJoeV21Pair.TransactOpts, to, liquidityConfigs, refundTo)
}

// SetStaticFeeParameters is a paid mutator transaction binding the contract method 0x6653851a.
//
// Solidity: function setStaticFeeParameters(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) SetStaticFeeParameters(opts *bind.TransactOpts, baseFactor uint16, filterPeriod uint16, decayPeriod uint16, reductionFactor uint16, variableFeeControl *big.Int, protocolShare uint16, maxVolatilityAccumulator *big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "setStaticFeeParameters", baseFactor, filterPeriod, decayPeriod, reductionFactor, variableFeeControl, protocolShare, maxVolatilityAccumulator)
}

// SetStaticFeeParameters is a paid mutator transaction binding the contract method 0x6653851a.
//
// Solidity: function setStaticFeeParameters(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairSession) SetStaticFeeParameters(baseFactor uint16, filterPeriod uint16, decayPeriod uint16, reductionFactor uint16, variableFeeControl *big.Int, protocolShare uint16, maxVolatilityAccumulator *big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.SetStaticFeeParameters(&_TraderJoeV21Pair.TransactOpts, baseFactor, filterPeriod, decayPeriod, reductionFactor, variableFeeControl, protocolShare, maxVolatilityAccumulator)
}

// SetStaticFeeParameters is a paid mutator transaction binding the contract method 0x6653851a.
//
// Solidity: function setStaticFeeParameters(uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator) returns()
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) SetStaticFeeParameters(baseFactor uint16, filterPeriod uint16, decayPeriod uint16, reductionFactor uint16, variableFeeControl *big.Int, protocolShare uint16, maxVolatilityAccumulator *big.Int) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.SetStaticFeeParameters(&_TraderJoeV21Pair.TransactOpts, baseFactor, filterPeriod, decayPeriod, reductionFactor, variableFeeControl, protocolShare, maxVolatilityAccumulator)
}

// Swap is a paid mutator transaction binding the contract method 0x53c059a0.
//
// Solidity: function swap(bool swapForY, address to) returns(bytes32 amountsOut)
func (_TraderJoeV21Pair *TraderJoeV21PairTransactor) Swap(opts *bind.TransactOpts, swapForY bool, to common.Address) (*types.Transaction, error) {
	return _TraderJoeV21Pair.contract.Transact(opts, "swap", swapForY, to)
}

// Swap is a paid mutator transaction binding the contract method 0x53c059a0.
//
// Solidity: function swap(bool swapForY, address to) returns(bytes32 amountsOut)
func (_TraderJoeV21Pair *TraderJoeV21PairSession) Swap(swapForY bool, to common.Address) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.Swap(&_TraderJoeV21Pair.TransactOpts, swapForY, to)
}

// Swap is a paid mutator transaction binding the contract method 0x53c059a0.
//
// Solidity: function swap(bool swapForY, address to) returns(bytes32 amountsOut)
func (_TraderJoeV21Pair *TraderJoeV21PairTransactorSession) Swap(swapForY bool, to common.Address) (*types.Transaction, error) {
	return _TraderJoeV21Pair.Contract.Swap(&_TraderJoeV21Pair.TransactOpts, swapForY, to)
}

// TraderJoeV21PairApprovalForAllIterator is returned from FilterApprovalForAll and is used to iterate over the raw logs and unpacked data for ApprovalForAll events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairApprovalForAllIterator struct {
	Event *TraderJoeV21PairApprovalForAll // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairApprovalForAllIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairApprovalForAll)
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
		it.Event = new(TraderJoeV21PairApprovalForAll)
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
func (it *TraderJoeV21PairApprovalForAllIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairApprovalForAllIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairApprovalForAll represents a ApprovalForAll event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairApprovalForAll struct {
	Account  common.Address
	Sender   common.Address
	Approved bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterApprovalForAll is a free log retrieval operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed sender, bool approved)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterApprovalForAll(opts *bind.FilterOpts, account []common.Address, sender []common.Address) (*TraderJoeV21PairApprovalForAllIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "ApprovalForAll", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairApprovalForAllIterator{contract: _TraderJoeV21Pair.contract, event: "ApprovalForAll", logs: logs, sub: sub}, nil
}

// WatchApprovalForAll is a free log subscription operation binding the contract event 0x17307eab39ab6107e8899845ad3d59bd9653f200f220920489ca2b5937696c31.
//
// Solidity: event ApprovalForAll(address indexed account, address indexed sender, bool approved)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchApprovalForAll(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairApprovalForAll, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "ApprovalForAll", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairApprovalForAll)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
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
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseApprovalForAll(log types.Log) (*TraderJoeV21PairApprovalForAll, error) {
	event := new(TraderJoeV21PairApprovalForAll)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "ApprovalForAll", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairCollectedProtocolFeesIterator is returned from FilterCollectedProtocolFees and is used to iterate over the raw logs and unpacked data for CollectedProtocolFees events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairCollectedProtocolFeesIterator struct {
	Event *TraderJoeV21PairCollectedProtocolFees // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairCollectedProtocolFeesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairCollectedProtocolFees)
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
		it.Event = new(TraderJoeV21PairCollectedProtocolFees)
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
func (it *TraderJoeV21PairCollectedProtocolFeesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairCollectedProtocolFeesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairCollectedProtocolFees represents a CollectedProtocolFees event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairCollectedProtocolFees struct {
	FeeRecipient common.Address
	ProtocolFees [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCollectedProtocolFees is a free log retrieval operation binding the contract event 0x3f41a5ddc53701cc7db577ade4f1fca9838a8ec0b5ea50b9f0f5d17bc4554e32.
//
// Solidity: event CollectedProtocolFees(address indexed feeRecipient, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterCollectedProtocolFees(opts *bind.FilterOpts, feeRecipient []common.Address) (*TraderJoeV21PairCollectedProtocolFeesIterator, error) {

	var feeRecipientRule []interface{}
	for _, feeRecipientItem := range feeRecipient {
		feeRecipientRule = append(feeRecipientRule, feeRecipientItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "CollectedProtocolFees", feeRecipientRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairCollectedProtocolFeesIterator{contract: _TraderJoeV21Pair.contract, event: "CollectedProtocolFees", logs: logs, sub: sub}, nil
}

// WatchCollectedProtocolFees is a free log subscription operation binding the contract event 0x3f41a5ddc53701cc7db577ade4f1fca9838a8ec0b5ea50b9f0f5d17bc4554e32.
//
// Solidity: event CollectedProtocolFees(address indexed feeRecipient, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchCollectedProtocolFees(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairCollectedProtocolFees, feeRecipient []common.Address) (event.Subscription, error) {

	var feeRecipientRule []interface{}
	for _, feeRecipientItem := range feeRecipient {
		feeRecipientRule = append(feeRecipientRule, feeRecipientItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "CollectedProtocolFees", feeRecipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairCollectedProtocolFees)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "CollectedProtocolFees", log); err != nil {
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

// ParseCollectedProtocolFees is a log parse operation binding the contract event 0x3f41a5ddc53701cc7db577ade4f1fca9838a8ec0b5ea50b9f0f5d17bc4554e32.
//
// Solidity: event CollectedProtocolFees(address indexed feeRecipient, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseCollectedProtocolFees(log types.Log) (*TraderJoeV21PairCollectedProtocolFees, error) {
	event := new(TraderJoeV21PairCollectedProtocolFees)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "CollectedProtocolFees", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairCompositionFeesIterator is returned from FilterCompositionFees and is used to iterate over the raw logs and unpacked data for CompositionFees events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairCompositionFeesIterator struct {
	Event *TraderJoeV21PairCompositionFees // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairCompositionFeesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairCompositionFees)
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
		it.Event = new(TraderJoeV21PairCompositionFees)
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
func (it *TraderJoeV21PairCompositionFeesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairCompositionFeesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairCompositionFees represents a CompositionFees event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairCompositionFees struct {
	Sender       common.Address
	Id           *big.Int
	TotalFees    [32]byte
	ProtocolFees [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCompositionFees is a free log retrieval operation binding the contract event 0x3f0b46725027bb418b2005f4683538eccdbcdf1de2b8649a29dbd9c507d16ff4.
//
// Solidity: event CompositionFees(address indexed sender, uint24 id, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterCompositionFees(opts *bind.FilterOpts, sender []common.Address) (*TraderJoeV21PairCompositionFeesIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "CompositionFees", senderRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairCompositionFeesIterator{contract: _TraderJoeV21Pair.contract, event: "CompositionFees", logs: logs, sub: sub}, nil
}

// WatchCompositionFees is a free log subscription operation binding the contract event 0x3f0b46725027bb418b2005f4683538eccdbcdf1de2b8649a29dbd9c507d16ff4.
//
// Solidity: event CompositionFees(address indexed sender, uint24 id, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchCompositionFees(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairCompositionFees, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "CompositionFees", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairCompositionFees)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "CompositionFees", log); err != nil {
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

// ParseCompositionFees is a log parse operation binding the contract event 0x3f0b46725027bb418b2005f4683538eccdbcdf1de2b8649a29dbd9c507d16ff4.
//
// Solidity: event CompositionFees(address indexed sender, uint24 id, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseCompositionFees(log types.Log) (*TraderJoeV21PairCompositionFees, error) {
	event := new(TraderJoeV21PairCompositionFees)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "CompositionFees", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairDepositedToBinsIterator is returned from FilterDepositedToBins and is used to iterate over the raw logs and unpacked data for DepositedToBins events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairDepositedToBinsIterator struct {
	Event *TraderJoeV21PairDepositedToBins // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairDepositedToBinsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairDepositedToBins)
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
		it.Event = new(TraderJoeV21PairDepositedToBins)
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
func (it *TraderJoeV21PairDepositedToBinsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairDepositedToBinsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairDepositedToBins represents a DepositedToBins event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairDepositedToBins struct {
	Sender  common.Address
	To      common.Address
	Ids     []*big.Int
	Amounts [][32]byte
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterDepositedToBins is a free log retrieval operation binding the contract event 0x87f1f9dcf5e8089a3e00811b6a008d8f30293a3da878cb1fe8c90ca376402f8a.
//
// Solidity: event DepositedToBins(address indexed sender, address indexed to, uint256[] ids, bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterDepositedToBins(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*TraderJoeV21PairDepositedToBinsIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "DepositedToBins", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairDepositedToBinsIterator{contract: _TraderJoeV21Pair.contract, event: "DepositedToBins", logs: logs, sub: sub}, nil
}

// WatchDepositedToBins is a free log subscription operation binding the contract event 0x87f1f9dcf5e8089a3e00811b6a008d8f30293a3da878cb1fe8c90ca376402f8a.
//
// Solidity: event DepositedToBins(address indexed sender, address indexed to, uint256[] ids, bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchDepositedToBins(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairDepositedToBins, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "DepositedToBins", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairDepositedToBins)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "DepositedToBins", log); err != nil {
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

// ParseDepositedToBins is a log parse operation binding the contract event 0x87f1f9dcf5e8089a3e00811b6a008d8f30293a3da878cb1fe8c90ca376402f8a.
//
// Solidity: event DepositedToBins(address indexed sender, address indexed to, uint256[] ids, bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseDepositedToBins(log types.Log) (*TraderJoeV21PairDepositedToBins, error) {
	event := new(TraderJoeV21PairDepositedToBins)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "DepositedToBins", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairFlashLoanIterator is returned from FilterFlashLoan and is used to iterate over the raw logs and unpacked data for FlashLoan events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairFlashLoanIterator struct {
	Event *TraderJoeV21PairFlashLoan // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairFlashLoan)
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
		it.Event = new(TraderJoeV21PairFlashLoan)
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
func (it *TraderJoeV21PairFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairFlashLoan represents a FlashLoan event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairFlashLoan struct {
	Sender       common.Address
	Receiver     common.Address
	ActiveId     *big.Int
	Amounts      [32]byte
	TotalFees    [32]byte
	ProtocolFees [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterFlashLoan is a free log retrieval operation binding the contract event 0xd126bd9d94daca8e55ffd8283fac05394aec8326c6b1639e1e8a445fbe8bbc7d.
//
// Solidity: event FlashLoan(address indexed sender, address indexed receiver, uint24 activeId, bytes32 amounts, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterFlashLoan(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address) (*TraderJoeV21PairFlashLoanIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "FlashLoan", senderRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairFlashLoanIterator{contract: _TraderJoeV21Pair.contract, event: "FlashLoan", logs: logs, sub: sub}, nil
}

// WatchFlashLoan is a free log subscription operation binding the contract event 0xd126bd9d94daca8e55ffd8283fac05394aec8326c6b1639e1e8a445fbe8bbc7d.
//
// Solidity: event FlashLoan(address indexed sender, address indexed receiver, uint24 activeId, bytes32 amounts, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchFlashLoan(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairFlashLoan, sender []common.Address, receiver []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "FlashLoan", senderRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairFlashLoan)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "FlashLoan", log); err != nil {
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

// ParseFlashLoan is a log parse operation binding the contract event 0xd126bd9d94daca8e55ffd8283fac05394aec8326c6b1639e1e8a445fbe8bbc7d.
//
// Solidity: event FlashLoan(address indexed sender, address indexed receiver, uint24 activeId, bytes32 amounts, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseFlashLoan(log types.Log) (*TraderJoeV21PairFlashLoan, error) {
	event := new(TraderJoeV21PairFlashLoan)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "FlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairForcedDecayIterator is returned from FilterForcedDecay and is used to iterate over the raw logs and unpacked data for ForcedDecay events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairForcedDecayIterator struct {
	Event *TraderJoeV21PairForcedDecay // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairForcedDecayIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairForcedDecay)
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
		it.Event = new(TraderJoeV21PairForcedDecay)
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
func (it *TraderJoeV21PairForcedDecayIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairForcedDecayIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairForcedDecay represents a ForcedDecay event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairForcedDecay struct {
	Sender              common.Address
	IdReference         *big.Int
	VolatilityReference *big.Int
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterForcedDecay is a free log retrieval operation binding the contract event 0x282afaeeae84c1d85ad1424a3aa2ddbedaeefca3b1e53d889d15265fe44db7fc.
//
// Solidity: event ForcedDecay(address indexed sender, uint24 idReference, uint24 volatilityReference)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterForcedDecay(opts *bind.FilterOpts, sender []common.Address) (*TraderJoeV21PairForcedDecayIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "ForcedDecay", senderRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairForcedDecayIterator{contract: _TraderJoeV21Pair.contract, event: "ForcedDecay", logs: logs, sub: sub}, nil
}

// WatchForcedDecay is a free log subscription operation binding the contract event 0x282afaeeae84c1d85ad1424a3aa2ddbedaeefca3b1e53d889d15265fe44db7fc.
//
// Solidity: event ForcedDecay(address indexed sender, uint24 idReference, uint24 volatilityReference)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchForcedDecay(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairForcedDecay, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "ForcedDecay", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairForcedDecay)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "ForcedDecay", log); err != nil {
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

// ParseForcedDecay is a log parse operation binding the contract event 0x282afaeeae84c1d85ad1424a3aa2ddbedaeefca3b1e53d889d15265fe44db7fc.
//
// Solidity: event ForcedDecay(address indexed sender, uint24 idReference, uint24 volatilityReference)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseForcedDecay(log types.Log) (*TraderJoeV21PairForcedDecay, error) {
	event := new(TraderJoeV21PairForcedDecay)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "ForcedDecay", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairOracleLengthIncreasedIterator is returned from FilterOracleLengthIncreased and is used to iterate over the raw logs and unpacked data for OracleLengthIncreased events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairOracleLengthIncreasedIterator struct {
	Event *TraderJoeV21PairOracleLengthIncreased // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairOracleLengthIncreasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairOracleLengthIncreased)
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
		it.Event = new(TraderJoeV21PairOracleLengthIncreased)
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
func (it *TraderJoeV21PairOracleLengthIncreasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairOracleLengthIncreasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairOracleLengthIncreased represents a OracleLengthIncreased event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairOracleLengthIncreased struct {
	Sender       common.Address
	OracleLength uint16
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOracleLengthIncreased is a free log retrieval operation binding the contract event 0xc975541e72d695746a43ba65745d79963a23082637c8f4609354d9bcf70194d6.
//
// Solidity: event OracleLengthIncreased(address indexed sender, uint16 oracleLength)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterOracleLengthIncreased(opts *bind.FilterOpts, sender []common.Address) (*TraderJoeV21PairOracleLengthIncreasedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "OracleLengthIncreased", senderRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairOracleLengthIncreasedIterator{contract: _TraderJoeV21Pair.contract, event: "OracleLengthIncreased", logs: logs, sub: sub}, nil
}

// WatchOracleLengthIncreased is a free log subscription operation binding the contract event 0xc975541e72d695746a43ba65745d79963a23082637c8f4609354d9bcf70194d6.
//
// Solidity: event OracleLengthIncreased(address indexed sender, uint16 oracleLength)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchOracleLengthIncreased(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairOracleLengthIncreased, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "OracleLengthIncreased", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairOracleLengthIncreased)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "OracleLengthIncreased", log); err != nil {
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

// ParseOracleLengthIncreased is a log parse operation binding the contract event 0xc975541e72d695746a43ba65745d79963a23082637c8f4609354d9bcf70194d6.
//
// Solidity: event OracleLengthIncreased(address indexed sender, uint16 oracleLength)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseOracleLengthIncreased(log types.Log) (*TraderJoeV21PairOracleLengthIncreased, error) {
	event := new(TraderJoeV21PairOracleLengthIncreased)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "OracleLengthIncreased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairStaticFeeParametersSetIterator is returned from FilterStaticFeeParametersSet and is used to iterate over the raw logs and unpacked data for StaticFeeParametersSet events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairStaticFeeParametersSetIterator struct {
	Event *TraderJoeV21PairStaticFeeParametersSet // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairStaticFeeParametersSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairStaticFeeParametersSet)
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
		it.Event = new(TraderJoeV21PairStaticFeeParametersSet)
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
func (it *TraderJoeV21PairStaticFeeParametersSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairStaticFeeParametersSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairStaticFeeParametersSet represents a StaticFeeParametersSet event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairStaticFeeParametersSet struct {
	Sender                   common.Address
	BaseFactor               uint16
	FilterPeriod             uint16
	DecayPeriod              uint16
	ReductionFactor          uint16
	VariableFeeControl       *big.Int
	ProtocolShare            uint16
	MaxVolatilityAccumulator *big.Int
	Raw                      types.Log // Blockchain specific contextual infos
}

// FilterStaticFeeParametersSet is a free log retrieval operation binding the contract event 0xd09e5ddc721ff14c5c1e66a305cbba1fd70b82c5232bc391aad6f55e62e4b046.
//
// Solidity: event StaticFeeParametersSet(address indexed sender, uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterStaticFeeParametersSet(opts *bind.FilterOpts, sender []common.Address) (*TraderJoeV21PairStaticFeeParametersSetIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "StaticFeeParametersSet", senderRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairStaticFeeParametersSetIterator{contract: _TraderJoeV21Pair.contract, event: "StaticFeeParametersSet", logs: logs, sub: sub}, nil
}

// WatchStaticFeeParametersSet is a free log subscription operation binding the contract event 0xd09e5ddc721ff14c5c1e66a305cbba1fd70b82c5232bc391aad6f55e62e4b046.
//
// Solidity: event StaticFeeParametersSet(address indexed sender, uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchStaticFeeParametersSet(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairStaticFeeParametersSet, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "StaticFeeParametersSet", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairStaticFeeParametersSet)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "StaticFeeParametersSet", log); err != nil {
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

// ParseStaticFeeParametersSet is a log parse operation binding the contract event 0xd09e5ddc721ff14c5c1e66a305cbba1fd70b82c5232bc391aad6f55e62e4b046.
//
// Solidity: event StaticFeeParametersSet(address indexed sender, uint16 baseFactor, uint16 filterPeriod, uint16 decayPeriod, uint16 reductionFactor, uint24 variableFeeControl, uint16 protocolShare, uint24 maxVolatilityAccumulator)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseStaticFeeParametersSet(log types.Log) (*TraderJoeV21PairStaticFeeParametersSet, error) {
	event := new(TraderJoeV21PairStaticFeeParametersSet)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "StaticFeeParametersSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairSwapIterator struct {
	Event *TraderJoeV21PairSwap // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairSwap)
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
		it.Event = new(TraderJoeV21PairSwap)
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
func (it *TraderJoeV21PairSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairSwap represents a Swap event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairSwap struct {
	Sender                common.Address
	To                    common.Address
	Id                    *big.Int
	AmountsIn             [32]byte
	AmountsOut            [32]byte
	VolatilityAccumulator *big.Int
	TotalFees             [32]byte
	ProtocolFees          [32]byte
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xad7d6f97abf51ce18e17a38f4d70e975be9c0708474987bb3e26ad21bd93ca70.
//
// Solidity: event Swap(address indexed sender, address indexed to, uint24 id, bytes32 amountsIn, bytes32 amountsOut, uint24 volatilityAccumulator, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*TraderJoeV21PairSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairSwapIterator{contract: _TraderJoeV21Pair.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xad7d6f97abf51ce18e17a38f4d70e975be9c0708474987bb3e26ad21bd93ca70.
//
// Solidity: event Swap(address indexed sender, address indexed to, uint24 id, bytes32 amountsIn, bytes32 amountsOut, uint24 volatilityAccumulator, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairSwap)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xad7d6f97abf51ce18e17a38f4d70e975be9c0708474987bb3e26ad21bd93ca70.
//
// Solidity: event Swap(address indexed sender, address indexed to, uint24 id, bytes32 amountsIn, bytes32 amountsOut, uint24 volatilityAccumulator, bytes32 totalFees, bytes32 protocolFees)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseSwap(log types.Log) (*TraderJoeV21PairSwap, error) {
	event := new(TraderJoeV21PairSwap)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairTransferBatchIterator is returned from FilterTransferBatch and is used to iterate over the raw logs and unpacked data for TransferBatch events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairTransferBatchIterator struct {
	Event *TraderJoeV21PairTransferBatch // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairTransferBatchIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairTransferBatch)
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
		it.Event = new(TraderJoeV21PairTransferBatch)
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
func (it *TraderJoeV21PairTransferBatchIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairTransferBatchIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairTransferBatch represents a TransferBatch event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairTransferBatch struct {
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
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterTransferBatch(opts *bind.FilterOpts, sender []common.Address, from []common.Address, to []common.Address) (*TraderJoeV21PairTransferBatchIterator, error) {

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

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "TransferBatch", senderRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairTransferBatchIterator{contract: _TraderJoeV21Pair.contract, event: "TransferBatch", logs: logs, sub: sub}, nil
}

// WatchTransferBatch is a free log subscription operation binding the contract event 0x4a39dc06d4c0dbc64b70af90fd698a233a518aa5d07e595d983b8c0526c8f7fb.
//
// Solidity: event TransferBatch(address indexed sender, address indexed from, address indexed to, uint256[] ids, uint256[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchTransferBatch(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairTransferBatch, sender []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "TransferBatch", senderRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairTransferBatch)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "TransferBatch", log); err != nil {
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
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseTransferBatch(log types.Log) (*TraderJoeV21PairTransferBatch, error) {
	event := new(TraderJoeV21PairTransferBatch)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "TransferBatch", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV21PairWithdrawnFromBinsIterator is returned from FilterWithdrawnFromBins and is used to iterate over the raw logs and unpacked data for WithdrawnFromBins events raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairWithdrawnFromBinsIterator struct {
	Event *TraderJoeV21PairWithdrawnFromBins // Event containing the contract specifics and raw log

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
func (it *TraderJoeV21PairWithdrawnFromBinsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV21PairWithdrawnFromBins)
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
		it.Event = new(TraderJoeV21PairWithdrawnFromBins)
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
func (it *TraderJoeV21PairWithdrawnFromBinsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV21PairWithdrawnFromBinsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV21PairWithdrawnFromBins represents a WithdrawnFromBins event raised by the TraderJoeV21Pair contract.
type TraderJoeV21PairWithdrawnFromBins struct {
	Sender  common.Address
	To      common.Address
	Ids     []*big.Int
	Amounts [][32]byte
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterWithdrawnFromBins is a free log retrieval operation binding the contract event 0xa32e146844d6144a22e94c586715a1317d58a8aa3581ec33d040113ddcb24350.
//
// Solidity: event WithdrawnFromBins(address indexed sender, address indexed to, uint256[] ids, bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) FilterWithdrawnFromBins(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*TraderJoeV21PairWithdrawnFromBinsIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.FilterLogs(opts, "WithdrawnFromBins", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV21PairWithdrawnFromBinsIterator{contract: _TraderJoeV21Pair.contract, event: "WithdrawnFromBins", logs: logs, sub: sub}, nil
}

// WatchWithdrawnFromBins is a free log subscription operation binding the contract event 0xa32e146844d6144a22e94c586715a1317d58a8aa3581ec33d040113ddcb24350.
//
// Solidity: event WithdrawnFromBins(address indexed sender, address indexed to, uint256[] ids, bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) WatchWithdrawnFromBins(opts *bind.WatchOpts, sink chan<- *TraderJoeV21PairWithdrawnFromBins, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _TraderJoeV21Pair.contract.WatchLogs(opts, "WithdrawnFromBins", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV21PairWithdrawnFromBins)
				if err := _TraderJoeV21Pair.contract.UnpackLog(event, "WithdrawnFromBins", log); err != nil {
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

// ParseWithdrawnFromBins is a log parse operation binding the contract event 0xa32e146844d6144a22e94c586715a1317d58a8aa3581ec33d040113ddcb24350.
//
// Solidity: event WithdrawnFromBins(address indexed sender, address indexed to, uint256[] ids, bytes32[] amounts)
func (_TraderJoeV21Pair *TraderJoeV21PairFilterer) ParseWithdrawnFromBins(log types.Log) (*TraderJoeV21PairWithdrawnFromBins, error) {
	event := new(TraderJoeV21PairWithdrawnFromBins)
	if err := _TraderJoeV21Pair.contract.UnpackLog(event, "WithdrawnFromBins", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
