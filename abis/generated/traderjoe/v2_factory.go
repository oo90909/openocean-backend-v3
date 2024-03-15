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

// ILBFactoryLBPairV2Information is an auto generated low-level Go binding around an user-defined struct.
type ILBFactoryLBPairV2Information struct {
	BinStep           uint16
	LBPair            common.Address
	CreatedByOwner    bool
	IgnoredForRouting bool
}

// TraderJoeV2FactoryMetaData contains all meta data concerning the TraderJoeV2Factory contract.
var TraderJoeV2FactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeRecipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_flashLoanFee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"bp\",\"type\":\"uint256\"}],\"name\":\"BinHelper__BinStepOverflows\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BinHelper__IdOverflows\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBFactory__AddressZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"binStep\",\"type\":\"uint256\"}],\"name\":\"LBFactory__BinStepHasNoPreset\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"lowerBound\",\"type\":\"uint256\"},{\"internalType\":\"uint16\",\"name\":\"binStep\",\"type\":\"uint16\"},{\"internalType\":\"uint256\",\"name\":\"higherBound\",\"type\":\"uint256\"}],\"name\":\"LBFactory__BinStepRequirementsBreached\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"filterPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"decayPeriod\",\"type\":\"uint16\"}],\"name\":\"LBFactory__DecreasingPeriods\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBFactory__FactoryLockIsAlreadyInTheSameState\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"fees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxFees\",\"type\":\"uint256\"}],\"name\":\"LBFactory__FeesAboveMax\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"fees\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxFees\",\"type\":\"uint256\"}],\"name\":\"LBFactory__FlashLoanFeeAboveMax\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"LBFactory__FunctionIsLockedForUsers\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"LBFactory__IdenticalAddresses\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBFactory__ImplementationNotSet\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenX\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenY\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_binStep\",\"type\":\"uint256\"}],\"name\":\"LBFactory__LBPairAlreadyExists\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LBFactory__LBPairIgnoredIsAlreadyInTheSameState\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenX\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenY\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"binStep\",\"type\":\"uint256\"}],\"name\":\"LBFactory__LBPairNotCreated\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"LBPairImplementation\",\"type\":\"address\"}],\"name\":\"LBFactory__LBPairSafetyCheckFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"protocolShare\",\"type\":\"uint16\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"LBFactory__ProtocolShareOverflows\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"quoteAsset\",\"type\":\"address\"}],\"name\":\"LBFactory__QuoteAssetAlreadyWhitelisted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"quoteAsset\",\"type\":\"address\"}],\"name\":\"LBFactory__QuoteAssetNotWhitelisted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"reductionFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"LBFactory__ReductionFactorOverflows\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"feeRecipient\",\"type\":\"address\"}],\"name\":\"LBFactory__SameFeeRecipient\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"flashLoanFee\",\"type\":\"uint256\"}],\"name\":\"LBFactory__SameFlashLoanFee\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"LBPairImplementation\",\"type\":\"address\"}],\"name\":\"LBFactory__SameImplementation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"y\",\"type\":\"int256\"}],\"name\":\"Math128x128__PowerUnderflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PendingOwnable__AddressZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PendingOwnable__NoPendingOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PendingOwnable__NotOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PendingOwnable__NotPendingOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PendingOwnable__PendingOwnerAlreadySet\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"SafeCast__Exceeds16Bits\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"name\":\"FactoryLockedStatusUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractILBPair\",\"name\":\"LBPair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"binStep\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"baseFactor\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"filterPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"decayPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reductionFactor\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"variableFeeControl\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolShare\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"maxVolatilityAccumulated\",\"type\":\"uint256\"}],\"name\":\"FeeParametersSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldRecipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newRecipient\",\"type\":\"address\"}],\"name\":\"FeeRecipientSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldFlashLoanFee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFlashLoanFee\",\"type\":\"uint256\"}],\"name\":\"FlashLoanFeeSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"tokenX\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"tokenY\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"binStep\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"contractILBPair\",\"name\":\"LBPair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"pid\",\"type\":\"uint256\"}],\"name\":\"LBPairCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractILBPair\",\"name\":\"LBPair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"ignored\",\"type\":\"bool\"}],\"name\":\"LBPairIgnoredStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldLBPairImplementation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"LBPairImplementation\",\"type\":\"address\"}],\"name\":\"LBPairImplementationSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"PendingOwnerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"binStep\",\"type\":\"uint256\"}],\"name\":\"PresetRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"binStep\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"baseFactor\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"filterPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"decayPeriod\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reductionFactor\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"variableFeeControl\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolShare\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"maxVolatilityAccumulated\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"sampleLifetime\",\"type\":\"uint256\"}],\"name\":\"PresetSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"quoteAsset\",\"type\":\"address\"}],\"name\":\"QuoteAssetAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"quoteAsset\",\"type\":\"address\"}],\"name\":\"QuoteAssetRemoved\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"LBPairImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_BIN_STEP\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_FEE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_PROTOCOL_SHARE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_BIN_STEP\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_quoteAsset\",\"type\":\"address\"}],\"name\":\"addQuoteAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allLBPairs\",\"outputs\":[{\"internalType\":\"contractILBPair\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"becomeOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenX\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenY\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"_activeId\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"_binStep\",\"type\":\"uint16\"}],\"name\":\"createLBPair\",\"outputs\":[{\"internalType\":\"contractILBPair\",\"name\":\"_LBPair\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"creationUnlocked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeRecipient\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"flashLoanFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractILBPair\",\"name\":\"_LBPair\",\"type\":\"address\"}],\"name\":\"forceDecay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAllBinSteps\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"presetsBinStep\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenX\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenY\",\"type\":\"address\"}],\"name\":\"getAllLBPairs\",\"outputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"binStep\",\"type\":\"uint16\"},{\"internalType\":\"contractILBPair\",\"name\":\"LBPair\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"createdByOwner\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"ignoredForRouting\",\"type\":\"bool\"}],\"internalType\":\"structILBFactory.LBPairV2Information[]\",\"name\":\"LBPairsAvailable\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenB\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_binStep\",\"type\":\"uint256\"}],\"name\":\"getLBPairInformation\",\"outputs\":[{\"components\":[{\"internalType\":\"uint16\",\"name\":\"binStep\",\"type\":\"uint16\"},{\"internalType\":\"contractILBPair\",\"name\":\"LBPair\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"createdByOwner\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"ignoredForRouting\",\"type\":\"bool\"}],\"internalType\":\"structILBFactory.LBPairV2Information\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNumberOfLBPairs\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNumberOfQuoteAssets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"_binStep\",\"type\":\"uint16\"}],\"name\":\"getPreset\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"baseFactor\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"filterPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"decayPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reductionFactor\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"variableFeeControl\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolShare\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxVolatilityAccumulated\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sampleLifetime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"getQuoteAsset\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"isQuoteAsset\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"_binStep\",\"type\":\"uint16\"}],\"name\":\"removePreset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_quoteAsset\",\"type\":\"address\"}],\"name\":\"removeQuoteAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"revokePendingOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_locked\",\"type\":\"bool\"}],\"name\":\"setFactoryLockedState\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeRecipient\",\"type\":\"address\"}],\"name\":\"setFeeRecipient\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenX\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenY\",\"type\":\"address\"},{\"internalType\":\"uint16\",\"name\":\"_binStep\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_baseFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_filterPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_decayPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_reductionFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"_variableFeeControl\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"_protocolShare\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"_maxVolatilityAccumulated\",\"type\":\"uint24\"}],\"name\":\"setFeesParametersOnPair\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_flashLoanFee\",\"type\":\"uint256\"}],\"name\":\"setFlashLoanFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"_tokenX\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"_tokenY\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_binStep\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_ignored\",\"type\":\"bool\"}],\"name\":\"setLBPairIgnored\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_LBPairImplementation\",\"type\":\"address\"}],\"name\":\"setLBPairImplementation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingOwner_\",\"type\":\"address\"}],\"name\":\"setPendingOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"_binStep\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_baseFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_filterPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_decayPeriod\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"_reductionFactor\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"_variableFeeControl\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"_protocolShare\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"_maxVolatilityAccumulated\",\"type\":\"uint24\"},{\"internalType\":\"uint16\",\"name\":\"_sampleLifetime\",\"type\":\"uint16\"}],\"name\":\"setPreset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// TraderJoeV2FactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use TraderJoeV2FactoryMetaData.ABI instead.
var TraderJoeV2FactoryABI = TraderJoeV2FactoryMetaData.ABI

// TraderJoeV2Factory is an auto generated Go binding around an Ethereum contract.
type TraderJoeV2Factory struct {
	TraderJoeV2FactoryCaller     // Read-only binding to the contract
	TraderJoeV2FactoryTransactor // Write-only binding to the contract
	TraderJoeV2FactoryFilterer   // Log filterer for contract events
}

// TraderJoeV2FactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type TraderJoeV2FactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV2FactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TraderJoeV2FactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV2FactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TraderJoeV2FactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeV2FactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TraderJoeV2FactorySession struct {
	Contract     *TraderJoeV2Factory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// TraderJoeV2FactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TraderJoeV2FactoryCallerSession struct {
	Contract *TraderJoeV2FactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// TraderJoeV2FactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TraderJoeV2FactoryTransactorSession struct {
	Contract     *TraderJoeV2FactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// TraderJoeV2FactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type TraderJoeV2FactoryRaw struct {
	Contract *TraderJoeV2Factory // Generic contract binding to access the raw methods on
}

// TraderJoeV2FactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TraderJoeV2FactoryCallerRaw struct {
	Contract *TraderJoeV2FactoryCaller // Generic read-only contract binding to access the raw methods on
}

// TraderJoeV2FactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TraderJoeV2FactoryTransactorRaw struct {
	Contract *TraderJoeV2FactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTraderJoeV2Factory creates a new instance of TraderJoeV2Factory, bound to a specific deployed contract.
func NewTraderJoeV2Factory(address common.Address, backend bind.ContractBackend) (*TraderJoeV2Factory, error) {
	contract, err := bindTraderJoeV2Factory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2Factory{TraderJoeV2FactoryCaller: TraderJoeV2FactoryCaller{contract: contract}, TraderJoeV2FactoryTransactor: TraderJoeV2FactoryTransactor{contract: contract}, TraderJoeV2FactoryFilterer: TraderJoeV2FactoryFilterer{contract: contract}}, nil
}

// NewTraderJoeV2FactoryCaller creates a new read-only instance of TraderJoeV2Factory, bound to a specific deployed contract.
func NewTraderJoeV2FactoryCaller(address common.Address, caller bind.ContractCaller) (*TraderJoeV2FactoryCaller, error) {
	contract, err := bindTraderJoeV2Factory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryCaller{contract: contract}, nil
}

// NewTraderJoeV2FactoryTransactor creates a new write-only instance of TraderJoeV2Factory, bound to a specific deployed contract.
func NewTraderJoeV2FactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*TraderJoeV2FactoryTransactor, error) {
	contract, err := bindTraderJoeV2Factory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryTransactor{contract: contract}, nil
}

// NewTraderJoeV2FactoryFilterer creates a new log filterer instance of TraderJoeV2Factory, bound to a specific deployed contract.
func NewTraderJoeV2FactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*TraderJoeV2FactoryFilterer, error) {
	contract, err := bindTraderJoeV2Factory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryFilterer{contract: contract}, nil
}

// bindTraderJoeV2Factory binds a generic wrapper to an already deployed contract.
func bindTraderJoeV2Factory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TraderJoeV2FactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TraderJoeV2Factory *TraderJoeV2FactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TraderJoeV2Factory.Contract.TraderJoeV2FactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TraderJoeV2Factory *TraderJoeV2FactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.TraderJoeV2FactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TraderJoeV2Factory *TraderJoeV2FactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.TraderJoeV2FactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TraderJoeV2Factory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.contract.Transact(opts, method, params...)
}

// LBPairImplementation is a free data retrieval call binding the contract method 0x509ceb90.
//
// Solidity: function LBPairImplementation() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) LBPairImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "LBPairImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LBPairImplementation is a free data retrieval call binding the contract method 0x509ceb90.
//
// Solidity: function LBPairImplementation() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) LBPairImplementation() (common.Address, error) {
	return _TraderJoeV2Factory.Contract.LBPairImplementation(&_TraderJoeV2Factory.CallOpts)
}

// LBPairImplementation is a free data retrieval call binding the contract method 0x509ceb90.
//
// Solidity: function LBPairImplementation() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) LBPairImplementation() (common.Address, error) {
	return _TraderJoeV2Factory.Contract.LBPairImplementation(&_TraderJoeV2Factory.CallOpts)
}

// MAXBINSTEP is a free data retrieval call binding the contract method 0x10e9ec4a.
//
// Solidity: function MAX_BIN_STEP() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) MAXBINSTEP(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "MAX_BIN_STEP")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXBINSTEP is a free data retrieval call binding the contract method 0x10e9ec4a.
//
// Solidity: function MAX_BIN_STEP() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) MAXBINSTEP() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.MAXBINSTEP(&_TraderJoeV2Factory.CallOpts)
}

// MAXBINSTEP is a free data retrieval call binding the contract method 0x10e9ec4a.
//
// Solidity: function MAX_BIN_STEP() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) MAXBINSTEP() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.MAXBINSTEP(&_TraderJoeV2Factory.CallOpts)
}

// MAXFEE is a free data retrieval call binding the contract method 0xbc063e1a.
//
// Solidity: function MAX_FEE() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) MAXFEE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "MAX_FEE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXFEE is a free data retrieval call binding the contract method 0xbc063e1a.
//
// Solidity: function MAX_FEE() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) MAXFEE() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.MAXFEE(&_TraderJoeV2Factory.CallOpts)
}

// MAXFEE is a free data retrieval call binding the contract method 0xbc063e1a.
//
// Solidity: function MAX_FEE() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) MAXFEE() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.MAXFEE(&_TraderJoeV2Factory.CallOpts)
}

// MAXPROTOCOLSHARE is a free data retrieval call binding the contract method 0xa931208f.
//
// Solidity: function MAX_PROTOCOL_SHARE() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) MAXPROTOCOLSHARE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "MAX_PROTOCOL_SHARE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXPROTOCOLSHARE is a free data retrieval call binding the contract method 0xa931208f.
//
// Solidity: function MAX_PROTOCOL_SHARE() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) MAXPROTOCOLSHARE() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.MAXPROTOCOLSHARE(&_TraderJoeV2Factory.CallOpts)
}

// MAXPROTOCOLSHARE is a free data retrieval call binding the contract method 0xa931208f.
//
// Solidity: function MAX_PROTOCOL_SHARE() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) MAXPROTOCOLSHARE() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.MAXPROTOCOLSHARE(&_TraderJoeV2Factory.CallOpts)
}

// MINBINSTEP is a free data retrieval call binding the contract method 0x7df880e3.
//
// Solidity: function MIN_BIN_STEP() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) MINBINSTEP(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "MIN_BIN_STEP")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINBINSTEP is a free data retrieval call binding the contract method 0x7df880e3.
//
// Solidity: function MIN_BIN_STEP() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) MINBINSTEP() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.MINBINSTEP(&_TraderJoeV2Factory.CallOpts)
}

// MINBINSTEP is a free data retrieval call binding the contract method 0x7df880e3.
//
// Solidity: function MIN_BIN_STEP() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) MINBINSTEP() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.MINBINSTEP(&_TraderJoeV2Factory.CallOpts)
}

// AllLBPairs is a free data retrieval call binding the contract method 0x72e47b8c.
//
// Solidity: function allLBPairs(uint256 ) view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) AllLBPairs(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "allLBPairs", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllLBPairs is a free data retrieval call binding the contract method 0x72e47b8c.
//
// Solidity: function allLBPairs(uint256 ) view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) AllLBPairs(arg0 *big.Int) (common.Address, error) {
	return _TraderJoeV2Factory.Contract.AllLBPairs(&_TraderJoeV2Factory.CallOpts, arg0)
}

// AllLBPairs is a free data retrieval call binding the contract method 0x72e47b8c.
//
// Solidity: function allLBPairs(uint256 ) view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) AllLBPairs(arg0 *big.Int) (common.Address, error) {
	return _TraderJoeV2Factory.Contract.AllLBPairs(&_TraderJoeV2Factory.CallOpts, arg0)
}

// CreationUnlocked is a free data retrieval call binding the contract method 0x5c779d6d.
//
// Solidity: function creationUnlocked() view returns(bool)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) CreationUnlocked(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "creationUnlocked")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CreationUnlocked is a free data retrieval call binding the contract method 0x5c779d6d.
//
// Solidity: function creationUnlocked() view returns(bool)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) CreationUnlocked() (bool, error) {
	return _TraderJoeV2Factory.Contract.CreationUnlocked(&_TraderJoeV2Factory.CallOpts)
}

// CreationUnlocked is a free data retrieval call binding the contract method 0x5c779d6d.
//
// Solidity: function creationUnlocked() view returns(bool)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) CreationUnlocked() (bool, error) {
	return _TraderJoeV2Factory.Contract.CreationUnlocked(&_TraderJoeV2Factory.CallOpts)
}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) FeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "feeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) FeeRecipient() (common.Address, error) {
	return _TraderJoeV2Factory.Contract.FeeRecipient(&_TraderJoeV2Factory.CallOpts)
}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) FeeRecipient() (common.Address, error) {
	return _TraderJoeV2Factory.Contract.FeeRecipient(&_TraderJoeV2Factory.CallOpts)
}

// FlashLoanFee is a free data retrieval call binding the contract method 0x4847cdc8.
//
// Solidity: function flashLoanFee() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) FlashLoanFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "flashLoanFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FlashLoanFee is a free data retrieval call binding the contract method 0x4847cdc8.
//
// Solidity: function flashLoanFee() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) FlashLoanFee() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.FlashLoanFee(&_TraderJoeV2Factory.CallOpts)
}

// FlashLoanFee is a free data retrieval call binding the contract method 0x4847cdc8.
//
// Solidity: function flashLoanFee() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) FlashLoanFee() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.FlashLoanFee(&_TraderJoeV2Factory.CallOpts)
}

// GetAllBinSteps is a free data retrieval call binding the contract method 0x5b35875c.
//
// Solidity: function getAllBinSteps() view returns(uint256[] presetsBinStep)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) GetAllBinSteps(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "getAllBinSteps")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetAllBinSteps is a free data retrieval call binding the contract method 0x5b35875c.
//
// Solidity: function getAllBinSteps() view returns(uint256[] presetsBinStep)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) GetAllBinSteps() ([]*big.Int, error) {
	return _TraderJoeV2Factory.Contract.GetAllBinSteps(&_TraderJoeV2Factory.CallOpts)
}

// GetAllBinSteps is a free data retrieval call binding the contract method 0x5b35875c.
//
// Solidity: function getAllBinSteps() view returns(uint256[] presetsBinStep)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) GetAllBinSteps() ([]*big.Int, error) {
	return _TraderJoeV2Factory.Contract.GetAllBinSteps(&_TraderJoeV2Factory.CallOpts)
}

// GetAllLBPairs is a free data retrieval call binding the contract method 0x6622e0d7.
//
// Solidity: function getAllLBPairs(address _tokenX, address _tokenY) view returns((uint16,address,bool,bool)[] LBPairsAvailable)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) GetAllLBPairs(opts *bind.CallOpts, _tokenX common.Address, _tokenY common.Address) ([]ILBFactoryLBPairV2Information, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "getAllLBPairs", _tokenX, _tokenY)

	if err != nil {
		return *new([]ILBFactoryLBPairV2Information), err
	}

	out0 := *abi.ConvertType(out[0], new([]ILBFactoryLBPairV2Information)).(*[]ILBFactoryLBPairV2Information)

	return out0, err

}

// GetAllLBPairs is a free data retrieval call binding the contract method 0x6622e0d7.
//
// Solidity: function getAllLBPairs(address _tokenX, address _tokenY) view returns((uint16,address,bool,bool)[] LBPairsAvailable)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) GetAllLBPairs(_tokenX common.Address, _tokenY common.Address) ([]ILBFactoryLBPairV2Information, error) {
	return _TraderJoeV2Factory.Contract.GetAllLBPairs(&_TraderJoeV2Factory.CallOpts, _tokenX, _tokenY)
}

// GetAllLBPairs is a free data retrieval call binding the contract method 0x6622e0d7.
//
// Solidity: function getAllLBPairs(address _tokenX, address _tokenY) view returns((uint16,address,bool,bool)[] LBPairsAvailable)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) GetAllLBPairs(_tokenX common.Address, _tokenY common.Address) ([]ILBFactoryLBPairV2Information, error) {
	return _TraderJoeV2Factory.Contract.GetAllLBPairs(&_TraderJoeV2Factory.CallOpts, _tokenX, _tokenY)
}

// GetLBPairInformation is a free data retrieval call binding the contract method 0x704037bd.
//
// Solidity: function getLBPairInformation(address _tokenA, address _tokenB, uint256 _binStep) view returns((uint16,address,bool,bool))
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) GetLBPairInformation(opts *bind.CallOpts, _tokenA common.Address, _tokenB common.Address, _binStep *big.Int) (ILBFactoryLBPairV2Information, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "getLBPairInformation", _tokenA, _tokenB, _binStep)

	if err != nil {
		return *new(ILBFactoryLBPairV2Information), err
	}

	out0 := *abi.ConvertType(out[0], new(ILBFactoryLBPairV2Information)).(*ILBFactoryLBPairV2Information)

	return out0, err

}

// GetLBPairInformation is a free data retrieval call binding the contract method 0x704037bd.
//
// Solidity: function getLBPairInformation(address _tokenA, address _tokenB, uint256 _binStep) view returns((uint16,address,bool,bool))
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) GetLBPairInformation(_tokenA common.Address, _tokenB common.Address, _binStep *big.Int) (ILBFactoryLBPairV2Information, error) {
	return _TraderJoeV2Factory.Contract.GetLBPairInformation(&_TraderJoeV2Factory.CallOpts, _tokenA, _tokenB, _binStep)
}

// GetLBPairInformation is a free data retrieval call binding the contract method 0x704037bd.
//
// Solidity: function getLBPairInformation(address _tokenA, address _tokenB, uint256 _binStep) view returns((uint16,address,bool,bool))
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) GetLBPairInformation(_tokenA common.Address, _tokenB common.Address, _binStep *big.Int) (ILBFactoryLBPairV2Information, error) {
	return _TraderJoeV2Factory.Contract.GetLBPairInformation(&_TraderJoeV2Factory.CallOpts, _tokenA, _tokenB, _binStep)
}

// GetNumberOfLBPairs is a free data retrieval call binding the contract method 0x4e937c3a.
//
// Solidity: function getNumberOfLBPairs() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) GetNumberOfLBPairs(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "getNumberOfLBPairs")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNumberOfLBPairs is a free data retrieval call binding the contract method 0x4e937c3a.
//
// Solidity: function getNumberOfLBPairs() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) GetNumberOfLBPairs() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.GetNumberOfLBPairs(&_TraderJoeV2Factory.CallOpts)
}

// GetNumberOfLBPairs is a free data retrieval call binding the contract method 0x4e937c3a.
//
// Solidity: function getNumberOfLBPairs() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) GetNumberOfLBPairs() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.GetNumberOfLBPairs(&_TraderJoeV2Factory.CallOpts)
}

// GetNumberOfQuoteAssets is a free data retrieval call binding the contract method 0x80c5061e.
//
// Solidity: function getNumberOfQuoteAssets() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) GetNumberOfQuoteAssets(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "getNumberOfQuoteAssets")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNumberOfQuoteAssets is a free data retrieval call binding the contract method 0x80c5061e.
//
// Solidity: function getNumberOfQuoteAssets() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) GetNumberOfQuoteAssets() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.GetNumberOfQuoteAssets(&_TraderJoeV2Factory.CallOpts)
}

// GetNumberOfQuoteAssets is a free data retrieval call binding the contract method 0x80c5061e.
//
// Solidity: function getNumberOfQuoteAssets() view returns(uint256)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) GetNumberOfQuoteAssets() (*big.Int, error) {
	return _TraderJoeV2Factory.Contract.GetNumberOfQuoteAssets(&_TraderJoeV2Factory.CallOpts)
}

// GetPreset is a free data retrieval call binding the contract method 0x935ea51b.
//
// Solidity: function getPreset(uint16 _binStep) view returns(uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated, uint256 sampleLifetime)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) GetPreset(opts *bind.CallOpts, _binStep uint16) (struct {
	BaseFactor               *big.Int
	FilterPeriod             *big.Int
	DecayPeriod              *big.Int
	ReductionFactor          *big.Int
	VariableFeeControl       *big.Int
	ProtocolShare            *big.Int
	MaxVolatilityAccumulated *big.Int
	SampleLifetime           *big.Int
}, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "getPreset", _binStep)

	outstruct := new(struct {
		BaseFactor               *big.Int
		FilterPeriod             *big.Int
		DecayPeriod              *big.Int
		ReductionFactor          *big.Int
		VariableFeeControl       *big.Int
		ProtocolShare            *big.Int
		MaxVolatilityAccumulated *big.Int
		SampleLifetime           *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BaseFactor = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FilterPeriod = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.DecayPeriod = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ReductionFactor = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VariableFeeControl = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.ProtocolShare = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.MaxVolatilityAccumulated = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	outstruct.SampleLifetime = *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPreset is a free data retrieval call binding the contract method 0x935ea51b.
//
// Solidity: function getPreset(uint16 _binStep) view returns(uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated, uint256 sampleLifetime)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) GetPreset(_binStep uint16) (struct {
	BaseFactor               *big.Int
	FilterPeriod             *big.Int
	DecayPeriod              *big.Int
	ReductionFactor          *big.Int
	VariableFeeControl       *big.Int
	ProtocolShare            *big.Int
	MaxVolatilityAccumulated *big.Int
	SampleLifetime           *big.Int
}, error) {
	return _TraderJoeV2Factory.Contract.GetPreset(&_TraderJoeV2Factory.CallOpts, _binStep)
}

// GetPreset is a free data retrieval call binding the contract method 0x935ea51b.
//
// Solidity: function getPreset(uint16 _binStep) view returns(uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated, uint256 sampleLifetime)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) GetPreset(_binStep uint16) (struct {
	BaseFactor               *big.Int
	FilterPeriod             *big.Int
	DecayPeriod              *big.Int
	ReductionFactor          *big.Int
	VariableFeeControl       *big.Int
	ProtocolShare            *big.Int
	MaxVolatilityAccumulated *big.Int
	SampleLifetime           *big.Int
}, error) {
	return _TraderJoeV2Factory.Contract.GetPreset(&_TraderJoeV2Factory.CallOpts, _binStep)
}

// GetQuoteAsset is a free data retrieval call binding the contract method 0xf89a4cd5.
//
// Solidity: function getQuoteAsset(uint256 _index) view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) GetQuoteAsset(opts *bind.CallOpts, _index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "getQuoteAsset", _index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetQuoteAsset is a free data retrieval call binding the contract method 0xf89a4cd5.
//
// Solidity: function getQuoteAsset(uint256 _index) view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) GetQuoteAsset(_index *big.Int) (common.Address, error) {
	return _TraderJoeV2Factory.Contract.GetQuoteAsset(&_TraderJoeV2Factory.CallOpts, _index)
}

// GetQuoteAsset is a free data retrieval call binding the contract method 0xf89a4cd5.
//
// Solidity: function getQuoteAsset(uint256 _index) view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) GetQuoteAsset(_index *big.Int) (common.Address, error) {
	return _TraderJoeV2Factory.Contract.GetQuoteAsset(&_TraderJoeV2Factory.CallOpts, _index)
}

// IsQuoteAsset is a free data retrieval call binding the contract method 0x27721842.
//
// Solidity: function isQuoteAsset(address _token) view returns(bool)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) IsQuoteAsset(opts *bind.CallOpts, _token common.Address) (bool, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "isQuoteAsset", _token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsQuoteAsset is a free data retrieval call binding the contract method 0x27721842.
//
// Solidity: function isQuoteAsset(address _token) view returns(bool)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) IsQuoteAsset(_token common.Address) (bool, error) {
	return _TraderJoeV2Factory.Contract.IsQuoteAsset(&_TraderJoeV2Factory.CallOpts, _token)
}

// IsQuoteAsset is a free data retrieval call binding the contract method 0x27721842.
//
// Solidity: function isQuoteAsset(address _token) view returns(bool)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) IsQuoteAsset(_token common.Address) (bool, error) {
	return _TraderJoeV2Factory.Contract.IsQuoteAsset(&_TraderJoeV2Factory.CallOpts, _token)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) Owner() (common.Address, error) {
	return _TraderJoeV2Factory.Contract.Owner(&_TraderJoeV2Factory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) Owner() (common.Address, error) {
	return _TraderJoeV2Factory.Contract.Owner(&_TraderJoeV2Factory.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TraderJoeV2Factory.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) PendingOwner() (common.Address, error) {
	return _TraderJoeV2Factory.Contract.PendingOwner(&_TraderJoeV2Factory.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_TraderJoeV2Factory *TraderJoeV2FactoryCallerSession) PendingOwner() (common.Address, error) {
	return _TraderJoeV2Factory.Contract.PendingOwner(&_TraderJoeV2Factory.CallOpts)
}

// AddQuoteAsset is a paid mutator transaction binding the contract method 0x5a440923.
//
// Solidity: function addQuoteAsset(address _quoteAsset) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) AddQuoteAsset(opts *bind.TransactOpts, _quoteAsset common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "addQuoteAsset", _quoteAsset)
}

// AddQuoteAsset is a paid mutator transaction binding the contract method 0x5a440923.
//
// Solidity: function addQuoteAsset(address _quoteAsset) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) AddQuoteAsset(_quoteAsset common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.AddQuoteAsset(&_TraderJoeV2Factory.TransactOpts, _quoteAsset)
}

// AddQuoteAsset is a paid mutator transaction binding the contract method 0x5a440923.
//
// Solidity: function addQuoteAsset(address _quoteAsset) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) AddQuoteAsset(_quoteAsset common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.AddQuoteAsset(&_TraderJoeV2Factory.TransactOpts, _quoteAsset)
}

// BecomeOwner is a paid mutator transaction binding the contract method 0xf9dca989.
//
// Solidity: function becomeOwner() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) BecomeOwner(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "becomeOwner")
}

// BecomeOwner is a paid mutator transaction binding the contract method 0xf9dca989.
//
// Solidity: function becomeOwner() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) BecomeOwner() (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.BecomeOwner(&_TraderJoeV2Factory.TransactOpts)
}

// BecomeOwner is a paid mutator transaction binding the contract method 0xf9dca989.
//
// Solidity: function becomeOwner() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) BecomeOwner() (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.BecomeOwner(&_TraderJoeV2Factory.TransactOpts)
}

// CreateLBPair is a paid mutator transaction binding the contract method 0x659ac74b.
//
// Solidity: function createLBPair(address _tokenX, address _tokenY, uint24 _activeId, uint16 _binStep) returns(address _LBPair)
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) CreateLBPair(opts *bind.TransactOpts, _tokenX common.Address, _tokenY common.Address, _activeId *big.Int, _binStep uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "createLBPair", _tokenX, _tokenY, _activeId, _binStep)
}

// CreateLBPair is a paid mutator transaction binding the contract method 0x659ac74b.
//
// Solidity: function createLBPair(address _tokenX, address _tokenY, uint24 _activeId, uint16 _binStep) returns(address _LBPair)
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) CreateLBPair(_tokenX common.Address, _tokenY common.Address, _activeId *big.Int, _binStep uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.CreateLBPair(&_TraderJoeV2Factory.TransactOpts, _tokenX, _tokenY, _activeId, _binStep)
}

// CreateLBPair is a paid mutator transaction binding the contract method 0x659ac74b.
//
// Solidity: function createLBPair(address _tokenX, address _tokenY, uint24 _activeId, uint16 _binStep) returns(address _LBPair)
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) CreateLBPair(_tokenX common.Address, _tokenY common.Address, _activeId *big.Int, _binStep uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.CreateLBPair(&_TraderJoeV2Factory.TransactOpts, _tokenX, _tokenY, _activeId, _binStep)
}

// ForceDecay is a paid mutator transaction binding the contract method 0x3c78a941.
//
// Solidity: function forceDecay(address _LBPair) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) ForceDecay(opts *bind.TransactOpts, _LBPair common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "forceDecay", _LBPair)
}

// ForceDecay is a paid mutator transaction binding the contract method 0x3c78a941.
//
// Solidity: function forceDecay(address _LBPair) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) ForceDecay(_LBPair common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.ForceDecay(&_TraderJoeV2Factory.TransactOpts, _LBPair)
}

// ForceDecay is a paid mutator transaction binding the contract method 0x3c78a941.
//
// Solidity: function forceDecay(address _LBPair) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) ForceDecay(_LBPair common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.ForceDecay(&_TraderJoeV2Factory.TransactOpts, _LBPair)
}

// RemovePreset is a paid mutator transaction binding the contract method 0xe203a31f.
//
// Solidity: function removePreset(uint16 _binStep) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) RemovePreset(opts *bind.TransactOpts, _binStep uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "removePreset", _binStep)
}

// RemovePreset is a paid mutator transaction binding the contract method 0xe203a31f.
//
// Solidity: function removePreset(uint16 _binStep) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) RemovePreset(_binStep uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.RemovePreset(&_TraderJoeV2Factory.TransactOpts, _binStep)
}

// RemovePreset is a paid mutator transaction binding the contract method 0xe203a31f.
//
// Solidity: function removePreset(uint16 _binStep) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) RemovePreset(_binStep uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.RemovePreset(&_TraderJoeV2Factory.TransactOpts, _binStep)
}

// RemoveQuoteAsset is a paid mutator transaction binding the contract method 0xddbfd941.
//
// Solidity: function removeQuoteAsset(address _quoteAsset) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) RemoveQuoteAsset(opts *bind.TransactOpts, _quoteAsset common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "removeQuoteAsset", _quoteAsset)
}

// RemoveQuoteAsset is a paid mutator transaction binding the contract method 0xddbfd941.
//
// Solidity: function removeQuoteAsset(address _quoteAsset) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) RemoveQuoteAsset(_quoteAsset common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.RemoveQuoteAsset(&_TraderJoeV2Factory.TransactOpts, _quoteAsset)
}

// RemoveQuoteAsset is a paid mutator transaction binding the contract method 0xddbfd941.
//
// Solidity: function removeQuoteAsset(address _quoteAsset) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) RemoveQuoteAsset(_quoteAsset common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.RemoveQuoteAsset(&_TraderJoeV2Factory.TransactOpts, _quoteAsset)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) RenounceOwnership() (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.RenounceOwnership(&_TraderJoeV2Factory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.RenounceOwnership(&_TraderJoeV2Factory.TransactOpts)
}

// RevokePendingOwner is a paid mutator transaction binding the contract method 0x67ab8a4e.
//
// Solidity: function revokePendingOwner() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) RevokePendingOwner(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "revokePendingOwner")
}

// RevokePendingOwner is a paid mutator transaction binding the contract method 0x67ab8a4e.
//
// Solidity: function revokePendingOwner() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) RevokePendingOwner() (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.RevokePendingOwner(&_TraderJoeV2Factory.TransactOpts)
}

// RevokePendingOwner is a paid mutator transaction binding the contract method 0x67ab8a4e.
//
// Solidity: function revokePendingOwner() returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) RevokePendingOwner() (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.RevokePendingOwner(&_TraderJoeV2Factory.TransactOpts)
}

// SetFactoryLockedState is a paid mutator transaction binding the contract method 0x22f3fe14.
//
// Solidity: function setFactoryLockedState(bool _locked) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) SetFactoryLockedState(opts *bind.TransactOpts, _locked bool) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "setFactoryLockedState", _locked)
}

// SetFactoryLockedState is a paid mutator transaction binding the contract method 0x22f3fe14.
//
// Solidity: function setFactoryLockedState(bool _locked) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) SetFactoryLockedState(_locked bool) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetFactoryLockedState(&_TraderJoeV2Factory.TransactOpts, _locked)
}

// SetFactoryLockedState is a paid mutator transaction binding the contract method 0x22f3fe14.
//
// Solidity: function setFactoryLockedState(bool _locked) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) SetFactoryLockedState(_locked bool) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetFactoryLockedState(&_TraderJoeV2Factory.TransactOpts, _locked)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address _feeRecipient) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) SetFeeRecipient(opts *bind.TransactOpts, _feeRecipient common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "setFeeRecipient", _feeRecipient)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address _feeRecipient) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) SetFeeRecipient(_feeRecipient common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetFeeRecipient(&_TraderJoeV2Factory.TransactOpts, _feeRecipient)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address _feeRecipient) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) SetFeeRecipient(_feeRecipient common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetFeeRecipient(&_TraderJoeV2Factory.TransactOpts, _feeRecipient)
}

// SetFeesParametersOnPair is a paid mutator transaction binding the contract method 0x093ff769.
//
// Solidity: function setFeesParametersOnPair(address _tokenX, address _tokenY, uint16 _binStep, uint16 _baseFactor, uint16 _filterPeriod, uint16 _decayPeriod, uint16 _reductionFactor, uint24 _variableFeeControl, uint16 _protocolShare, uint24 _maxVolatilityAccumulated) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) SetFeesParametersOnPair(opts *bind.TransactOpts, _tokenX common.Address, _tokenY common.Address, _binStep uint16, _baseFactor uint16, _filterPeriod uint16, _decayPeriod uint16, _reductionFactor uint16, _variableFeeControl *big.Int, _protocolShare uint16, _maxVolatilityAccumulated *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "setFeesParametersOnPair", _tokenX, _tokenY, _binStep, _baseFactor, _filterPeriod, _decayPeriod, _reductionFactor, _variableFeeControl, _protocolShare, _maxVolatilityAccumulated)
}

// SetFeesParametersOnPair is a paid mutator transaction binding the contract method 0x093ff769.
//
// Solidity: function setFeesParametersOnPair(address _tokenX, address _tokenY, uint16 _binStep, uint16 _baseFactor, uint16 _filterPeriod, uint16 _decayPeriod, uint16 _reductionFactor, uint24 _variableFeeControl, uint16 _protocolShare, uint24 _maxVolatilityAccumulated) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) SetFeesParametersOnPair(_tokenX common.Address, _tokenY common.Address, _binStep uint16, _baseFactor uint16, _filterPeriod uint16, _decayPeriod uint16, _reductionFactor uint16, _variableFeeControl *big.Int, _protocolShare uint16, _maxVolatilityAccumulated *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetFeesParametersOnPair(&_TraderJoeV2Factory.TransactOpts, _tokenX, _tokenY, _binStep, _baseFactor, _filterPeriod, _decayPeriod, _reductionFactor, _variableFeeControl, _protocolShare, _maxVolatilityAccumulated)
}

// SetFeesParametersOnPair is a paid mutator transaction binding the contract method 0x093ff769.
//
// Solidity: function setFeesParametersOnPair(address _tokenX, address _tokenY, uint16 _binStep, uint16 _baseFactor, uint16 _filterPeriod, uint16 _decayPeriod, uint16 _reductionFactor, uint24 _variableFeeControl, uint16 _protocolShare, uint24 _maxVolatilityAccumulated) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) SetFeesParametersOnPair(_tokenX common.Address, _tokenY common.Address, _binStep uint16, _baseFactor uint16, _filterPeriod uint16, _decayPeriod uint16, _reductionFactor uint16, _variableFeeControl *big.Int, _protocolShare uint16, _maxVolatilityAccumulated *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetFeesParametersOnPair(&_TraderJoeV2Factory.TransactOpts, _tokenX, _tokenY, _binStep, _baseFactor, _filterPeriod, _decayPeriod, _reductionFactor, _variableFeeControl, _protocolShare, _maxVolatilityAccumulated)
}

// SetFlashLoanFee is a paid mutator transaction binding the contract method 0xe92d0d5d.
//
// Solidity: function setFlashLoanFee(uint256 _flashLoanFee) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) SetFlashLoanFee(opts *bind.TransactOpts, _flashLoanFee *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "setFlashLoanFee", _flashLoanFee)
}

// SetFlashLoanFee is a paid mutator transaction binding the contract method 0xe92d0d5d.
//
// Solidity: function setFlashLoanFee(uint256 _flashLoanFee) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) SetFlashLoanFee(_flashLoanFee *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetFlashLoanFee(&_TraderJoeV2Factory.TransactOpts, _flashLoanFee)
}

// SetFlashLoanFee is a paid mutator transaction binding the contract method 0xe92d0d5d.
//
// Solidity: function setFlashLoanFee(uint256 _flashLoanFee) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) SetFlashLoanFee(_flashLoanFee *big.Int) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetFlashLoanFee(&_TraderJoeV2Factory.TransactOpts, _flashLoanFee)
}

// SetLBPairIgnored is a paid mutator transaction binding the contract method 0x200aa7e3.
//
// Solidity: function setLBPairIgnored(address _tokenX, address _tokenY, uint256 _binStep, bool _ignored) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) SetLBPairIgnored(opts *bind.TransactOpts, _tokenX common.Address, _tokenY common.Address, _binStep *big.Int, _ignored bool) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "setLBPairIgnored", _tokenX, _tokenY, _binStep, _ignored)
}

// SetLBPairIgnored is a paid mutator transaction binding the contract method 0x200aa7e3.
//
// Solidity: function setLBPairIgnored(address _tokenX, address _tokenY, uint256 _binStep, bool _ignored) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) SetLBPairIgnored(_tokenX common.Address, _tokenY common.Address, _binStep *big.Int, _ignored bool) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetLBPairIgnored(&_TraderJoeV2Factory.TransactOpts, _tokenX, _tokenY, _binStep, _ignored)
}

// SetLBPairIgnored is a paid mutator transaction binding the contract method 0x200aa7e3.
//
// Solidity: function setLBPairIgnored(address _tokenX, address _tokenY, uint256 _binStep, bool _ignored) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) SetLBPairIgnored(_tokenX common.Address, _tokenY common.Address, _binStep *big.Int, _ignored bool) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetLBPairIgnored(&_TraderJoeV2Factory.TransactOpts, _tokenX, _tokenY, _binStep, _ignored)
}

// SetLBPairImplementation is a paid mutator transaction binding the contract method 0xb0384781.
//
// Solidity: function setLBPairImplementation(address _LBPairImplementation) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) SetLBPairImplementation(opts *bind.TransactOpts, _LBPairImplementation common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "setLBPairImplementation", _LBPairImplementation)
}

// SetLBPairImplementation is a paid mutator transaction binding the contract method 0xb0384781.
//
// Solidity: function setLBPairImplementation(address _LBPairImplementation) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) SetLBPairImplementation(_LBPairImplementation common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetLBPairImplementation(&_TraderJoeV2Factory.TransactOpts, _LBPairImplementation)
}

// SetLBPairImplementation is a paid mutator transaction binding the contract method 0xb0384781.
//
// Solidity: function setLBPairImplementation(address _LBPairImplementation) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) SetLBPairImplementation(_LBPairImplementation common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetLBPairImplementation(&_TraderJoeV2Factory.TransactOpts, _LBPairImplementation)
}

// SetPendingOwner is a paid mutator transaction binding the contract method 0xc42069ec.
//
// Solidity: function setPendingOwner(address pendingOwner_) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) SetPendingOwner(opts *bind.TransactOpts, pendingOwner_ common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "setPendingOwner", pendingOwner_)
}

// SetPendingOwner is a paid mutator transaction binding the contract method 0xc42069ec.
//
// Solidity: function setPendingOwner(address pendingOwner_) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) SetPendingOwner(pendingOwner_ common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetPendingOwner(&_TraderJoeV2Factory.TransactOpts, pendingOwner_)
}

// SetPendingOwner is a paid mutator transaction binding the contract method 0xc42069ec.
//
// Solidity: function setPendingOwner(address pendingOwner_) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) SetPendingOwner(pendingOwner_ common.Address) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetPendingOwner(&_TraderJoeV2Factory.TransactOpts, pendingOwner_)
}

// SetPreset is a paid mutator transaction binding the contract method 0x0af97c9a.
//
// Solidity: function setPreset(uint16 _binStep, uint16 _baseFactor, uint16 _filterPeriod, uint16 _decayPeriod, uint16 _reductionFactor, uint24 _variableFeeControl, uint16 _protocolShare, uint24 _maxVolatilityAccumulated, uint16 _sampleLifetime) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactor) SetPreset(opts *bind.TransactOpts, _binStep uint16, _baseFactor uint16, _filterPeriod uint16, _decayPeriod uint16, _reductionFactor uint16, _variableFeeControl *big.Int, _protocolShare uint16, _maxVolatilityAccumulated *big.Int, _sampleLifetime uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.contract.Transact(opts, "setPreset", _binStep, _baseFactor, _filterPeriod, _decayPeriod, _reductionFactor, _variableFeeControl, _protocolShare, _maxVolatilityAccumulated, _sampleLifetime)
}

// SetPreset is a paid mutator transaction binding the contract method 0x0af97c9a.
//
// Solidity: function setPreset(uint16 _binStep, uint16 _baseFactor, uint16 _filterPeriod, uint16 _decayPeriod, uint16 _reductionFactor, uint24 _variableFeeControl, uint16 _protocolShare, uint24 _maxVolatilityAccumulated, uint16 _sampleLifetime) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactorySession) SetPreset(_binStep uint16, _baseFactor uint16, _filterPeriod uint16, _decayPeriod uint16, _reductionFactor uint16, _variableFeeControl *big.Int, _protocolShare uint16, _maxVolatilityAccumulated *big.Int, _sampleLifetime uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetPreset(&_TraderJoeV2Factory.TransactOpts, _binStep, _baseFactor, _filterPeriod, _decayPeriod, _reductionFactor, _variableFeeControl, _protocolShare, _maxVolatilityAccumulated, _sampleLifetime)
}

// SetPreset is a paid mutator transaction binding the contract method 0x0af97c9a.
//
// Solidity: function setPreset(uint16 _binStep, uint16 _baseFactor, uint16 _filterPeriod, uint16 _decayPeriod, uint16 _reductionFactor, uint24 _variableFeeControl, uint16 _protocolShare, uint24 _maxVolatilityAccumulated, uint16 _sampleLifetime) returns()
func (_TraderJoeV2Factory *TraderJoeV2FactoryTransactorSession) SetPreset(_binStep uint16, _baseFactor uint16, _filterPeriod uint16, _decayPeriod uint16, _reductionFactor uint16, _variableFeeControl *big.Int, _protocolShare uint16, _maxVolatilityAccumulated *big.Int, _sampleLifetime uint16) (*types.Transaction, error) {
	return _TraderJoeV2Factory.Contract.SetPreset(&_TraderJoeV2Factory.TransactOpts, _binStep, _baseFactor, _filterPeriod, _decayPeriod, _reductionFactor, _variableFeeControl, _protocolShare, _maxVolatilityAccumulated, _sampleLifetime)
}

// TraderJoeV2FactoryFactoryLockedStatusUpdatedIterator is returned from FilterFactoryLockedStatusUpdated and is used to iterate over the raw logs and unpacked data for FactoryLockedStatusUpdated events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryFactoryLockedStatusUpdatedIterator struct {
	Event *TraderJoeV2FactoryFactoryLockedStatusUpdated // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryFactoryLockedStatusUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryFactoryLockedStatusUpdated)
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
		it.Event = new(TraderJoeV2FactoryFactoryLockedStatusUpdated)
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
func (it *TraderJoeV2FactoryFactoryLockedStatusUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryFactoryLockedStatusUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryFactoryLockedStatusUpdated represents a FactoryLockedStatusUpdated event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryFactoryLockedStatusUpdated struct {
	Unlocked bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFactoryLockedStatusUpdated is a free log retrieval operation binding the contract event 0xcdee7bf87b7a743b4cbe1d2d534c5248621b76f58460337e7fda92d5d23f4124.
//
// Solidity: event FactoryLockedStatusUpdated(bool unlocked)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterFactoryLockedStatusUpdated(opts *bind.FilterOpts) (*TraderJoeV2FactoryFactoryLockedStatusUpdatedIterator, error) {

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "FactoryLockedStatusUpdated")
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryFactoryLockedStatusUpdatedIterator{contract: _TraderJoeV2Factory.contract, event: "FactoryLockedStatusUpdated", logs: logs, sub: sub}, nil
}

// WatchFactoryLockedStatusUpdated is a free log subscription operation binding the contract event 0xcdee7bf87b7a743b4cbe1d2d534c5248621b76f58460337e7fda92d5d23f4124.
//
// Solidity: event FactoryLockedStatusUpdated(bool unlocked)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchFactoryLockedStatusUpdated(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryFactoryLockedStatusUpdated) (event.Subscription, error) {

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "FactoryLockedStatusUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryFactoryLockedStatusUpdated)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "FactoryLockedStatusUpdated", log); err != nil {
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

// ParseFactoryLockedStatusUpdated is a log parse operation binding the contract event 0xcdee7bf87b7a743b4cbe1d2d534c5248621b76f58460337e7fda92d5d23f4124.
//
// Solidity: event FactoryLockedStatusUpdated(bool unlocked)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseFactoryLockedStatusUpdated(log types.Log) (*TraderJoeV2FactoryFactoryLockedStatusUpdated, error) {
	event := new(TraderJoeV2FactoryFactoryLockedStatusUpdated)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "FactoryLockedStatusUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryFeeParametersSetIterator is returned from FilterFeeParametersSet and is used to iterate over the raw logs and unpacked data for FeeParametersSet events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryFeeParametersSetIterator struct {
	Event *TraderJoeV2FactoryFeeParametersSet // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryFeeParametersSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryFeeParametersSet)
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
		it.Event = new(TraderJoeV2FactoryFeeParametersSet)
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
func (it *TraderJoeV2FactoryFeeParametersSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryFeeParametersSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryFeeParametersSet represents a FeeParametersSet event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryFeeParametersSet struct {
	Sender                   common.Address
	LBPair                   common.Address
	BinStep                  *big.Int
	BaseFactor               *big.Int
	FilterPeriod             *big.Int
	DecayPeriod              *big.Int
	ReductionFactor          *big.Int
	VariableFeeControl       *big.Int
	ProtocolShare            *big.Int
	MaxVolatilityAccumulated *big.Int
	Raw                      types.Log // Blockchain specific contextual infos
}

// FilterFeeParametersSet is a free log retrieval operation binding the contract event 0x63a7af39b7b68b9c3f2dfe93e5f32d9faecb4c6c98733bb608f757e62f816c0d.
//
// Solidity: event FeeParametersSet(address indexed sender, address indexed LBPair, uint256 binStep, uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterFeeParametersSet(opts *bind.FilterOpts, sender []common.Address, LBPair []common.Address) (*TraderJoeV2FactoryFeeParametersSetIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var LBPairRule []interface{}
	for _, LBPairItem := range LBPair {
		LBPairRule = append(LBPairRule, LBPairItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "FeeParametersSet", senderRule, LBPairRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryFeeParametersSetIterator{contract: _TraderJoeV2Factory.contract, event: "FeeParametersSet", logs: logs, sub: sub}, nil
}

// WatchFeeParametersSet is a free log subscription operation binding the contract event 0x63a7af39b7b68b9c3f2dfe93e5f32d9faecb4c6c98733bb608f757e62f816c0d.
//
// Solidity: event FeeParametersSet(address indexed sender, address indexed LBPair, uint256 binStep, uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchFeeParametersSet(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryFeeParametersSet, sender []common.Address, LBPair []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var LBPairRule []interface{}
	for _, LBPairItem := range LBPair {
		LBPairRule = append(LBPairRule, LBPairItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "FeeParametersSet", senderRule, LBPairRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryFeeParametersSet)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "FeeParametersSet", log); err != nil {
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

// ParseFeeParametersSet is a log parse operation binding the contract event 0x63a7af39b7b68b9c3f2dfe93e5f32d9faecb4c6c98733bb608f757e62f816c0d.
//
// Solidity: event FeeParametersSet(address indexed sender, address indexed LBPair, uint256 binStep, uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseFeeParametersSet(log types.Log) (*TraderJoeV2FactoryFeeParametersSet, error) {
	event := new(TraderJoeV2FactoryFeeParametersSet)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "FeeParametersSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryFeeRecipientSetIterator is returned from FilterFeeRecipientSet and is used to iterate over the raw logs and unpacked data for FeeRecipientSet events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryFeeRecipientSetIterator struct {
	Event *TraderJoeV2FactoryFeeRecipientSet // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryFeeRecipientSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryFeeRecipientSet)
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
		it.Event = new(TraderJoeV2FactoryFeeRecipientSet)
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
func (it *TraderJoeV2FactoryFeeRecipientSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryFeeRecipientSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryFeeRecipientSet represents a FeeRecipientSet event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryFeeRecipientSet struct {
	OldRecipient common.Address
	NewRecipient common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterFeeRecipientSet is a free log retrieval operation binding the contract event 0x15d80a013f22151bc7246e3bc132e12828cde19de98870475e3fa70840152721.
//
// Solidity: event FeeRecipientSet(address oldRecipient, address newRecipient)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterFeeRecipientSet(opts *bind.FilterOpts) (*TraderJoeV2FactoryFeeRecipientSetIterator, error) {

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "FeeRecipientSet")
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryFeeRecipientSetIterator{contract: _TraderJoeV2Factory.contract, event: "FeeRecipientSet", logs: logs, sub: sub}, nil
}

// WatchFeeRecipientSet is a free log subscription operation binding the contract event 0x15d80a013f22151bc7246e3bc132e12828cde19de98870475e3fa70840152721.
//
// Solidity: event FeeRecipientSet(address oldRecipient, address newRecipient)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchFeeRecipientSet(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryFeeRecipientSet) (event.Subscription, error) {

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "FeeRecipientSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryFeeRecipientSet)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "FeeRecipientSet", log); err != nil {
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

// ParseFeeRecipientSet is a log parse operation binding the contract event 0x15d80a013f22151bc7246e3bc132e12828cde19de98870475e3fa70840152721.
//
// Solidity: event FeeRecipientSet(address oldRecipient, address newRecipient)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseFeeRecipientSet(log types.Log) (*TraderJoeV2FactoryFeeRecipientSet, error) {
	event := new(TraderJoeV2FactoryFeeRecipientSet)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "FeeRecipientSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryFlashLoanFeeSetIterator is returned from FilterFlashLoanFeeSet and is used to iterate over the raw logs and unpacked data for FlashLoanFeeSet events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryFlashLoanFeeSetIterator struct {
	Event *TraderJoeV2FactoryFlashLoanFeeSet // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryFlashLoanFeeSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryFlashLoanFeeSet)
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
		it.Event = new(TraderJoeV2FactoryFlashLoanFeeSet)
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
func (it *TraderJoeV2FactoryFlashLoanFeeSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryFlashLoanFeeSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryFlashLoanFeeSet represents a FlashLoanFeeSet event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryFlashLoanFeeSet struct {
	OldFlashLoanFee *big.Int
	NewFlashLoanFee *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterFlashLoanFeeSet is a free log retrieval operation binding the contract event 0x5c34e91c94c78b662a45d0bd4a25a4e32c584c54a45a76e4a4d43be27ba40e50.
//
// Solidity: event FlashLoanFeeSet(uint256 oldFlashLoanFee, uint256 newFlashLoanFee)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterFlashLoanFeeSet(opts *bind.FilterOpts) (*TraderJoeV2FactoryFlashLoanFeeSetIterator, error) {

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "FlashLoanFeeSet")
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryFlashLoanFeeSetIterator{contract: _TraderJoeV2Factory.contract, event: "FlashLoanFeeSet", logs: logs, sub: sub}, nil
}

// WatchFlashLoanFeeSet is a free log subscription operation binding the contract event 0x5c34e91c94c78b662a45d0bd4a25a4e32c584c54a45a76e4a4d43be27ba40e50.
//
// Solidity: event FlashLoanFeeSet(uint256 oldFlashLoanFee, uint256 newFlashLoanFee)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchFlashLoanFeeSet(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryFlashLoanFeeSet) (event.Subscription, error) {

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "FlashLoanFeeSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryFlashLoanFeeSet)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "FlashLoanFeeSet", log); err != nil {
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

// ParseFlashLoanFeeSet is a log parse operation binding the contract event 0x5c34e91c94c78b662a45d0bd4a25a4e32c584c54a45a76e4a4d43be27ba40e50.
//
// Solidity: event FlashLoanFeeSet(uint256 oldFlashLoanFee, uint256 newFlashLoanFee)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseFlashLoanFeeSet(log types.Log) (*TraderJoeV2FactoryFlashLoanFeeSet, error) {
	event := new(TraderJoeV2FactoryFlashLoanFeeSet)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "FlashLoanFeeSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryLBPairCreatedIterator is returned from FilterLBPairCreated and is used to iterate over the raw logs and unpacked data for LBPairCreated events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryLBPairCreatedIterator struct {
	Event *TraderJoeV2FactoryLBPairCreated // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryLBPairCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryLBPairCreated)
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
		it.Event = new(TraderJoeV2FactoryLBPairCreated)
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
func (it *TraderJoeV2FactoryLBPairCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryLBPairCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryLBPairCreated represents a LBPairCreated event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryLBPairCreated struct {
	TokenX  common.Address
	TokenY  common.Address
	BinStep *big.Int
	LBPair  common.Address
	Pid     *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLBPairCreated is a free log retrieval operation binding the contract event 0x2c8d104b27c6b7f4492017a6f5cf3803043688934ebcaa6a03540beeaf976aff.
//
// Solidity: event LBPairCreated(address indexed tokenX, address indexed tokenY, uint256 indexed binStep, address LBPair, uint256 pid)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterLBPairCreated(opts *bind.FilterOpts, tokenX []common.Address, tokenY []common.Address, binStep []*big.Int) (*TraderJoeV2FactoryLBPairCreatedIterator, error) {

	var tokenXRule []interface{}
	for _, tokenXItem := range tokenX {
		tokenXRule = append(tokenXRule, tokenXItem)
	}
	var tokenYRule []interface{}
	for _, tokenYItem := range tokenY {
		tokenYRule = append(tokenYRule, tokenYItem)
	}
	var binStepRule []interface{}
	for _, binStepItem := range binStep {
		binStepRule = append(binStepRule, binStepItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "LBPairCreated", tokenXRule, tokenYRule, binStepRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryLBPairCreatedIterator{contract: _TraderJoeV2Factory.contract, event: "LBPairCreated", logs: logs, sub: sub}, nil
}

// WatchLBPairCreated is a free log subscription operation binding the contract event 0x2c8d104b27c6b7f4492017a6f5cf3803043688934ebcaa6a03540beeaf976aff.
//
// Solidity: event LBPairCreated(address indexed tokenX, address indexed tokenY, uint256 indexed binStep, address LBPair, uint256 pid)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchLBPairCreated(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryLBPairCreated, tokenX []common.Address, tokenY []common.Address, binStep []*big.Int) (event.Subscription, error) {

	var tokenXRule []interface{}
	for _, tokenXItem := range tokenX {
		tokenXRule = append(tokenXRule, tokenXItem)
	}
	var tokenYRule []interface{}
	for _, tokenYItem := range tokenY {
		tokenYRule = append(tokenYRule, tokenYItem)
	}
	var binStepRule []interface{}
	for _, binStepItem := range binStep {
		binStepRule = append(binStepRule, binStepItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "LBPairCreated", tokenXRule, tokenYRule, binStepRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryLBPairCreated)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "LBPairCreated", log); err != nil {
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

// ParseLBPairCreated is a log parse operation binding the contract event 0x2c8d104b27c6b7f4492017a6f5cf3803043688934ebcaa6a03540beeaf976aff.
//
// Solidity: event LBPairCreated(address indexed tokenX, address indexed tokenY, uint256 indexed binStep, address LBPair, uint256 pid)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseLBPairCreated(log types.Log) (*TraderJoeV2FactoryLBPairCreated, error) {
	event := new(TraderJoeV2FactoryLBPairCreated)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "LBPairCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryLBPairIgnoredStateChangedIterator is returned from FilterLBPairIgnoredStateChanged and is used to iterate over the raw logs and unpacked data for LBPairIgnoredStateChanged events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryLBPairIgnoredStateChangedIterator struct {
	Event *TraderJoeV2FactoryLBPairIgnoredStateChanged // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryLBPairIgnoredStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryLBPairIgnoredStateChanged)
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
		it.Event = new(TraderJoeV2FactoryLBPairIgnoredStateChanged)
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
func (it *TraderJoeV2FactoryLBPairIgnoredStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryLBPairIgnoredStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryLBPairIgnoredStateChanged represents a LBPairIgnoredStateChanged event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryLBPairIgnoredStateChanged struct {
	LBPair  common.Address
	Ignored bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLBPairIgnoredStateChanged is a free log retrieval operation binding the contract event 0x44cf35361c9ff3c8c1397ec6410d5495cc481feaef35c9af11da1a637107de4f.
//
// Solidity: event LBPairIgnoredStateChanged(address indexed LBPair, bool ignored)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterLBPairIgnoredStateChanged(opts *bind.FilterOpts, LBPair []common.Address) (*TraderJoeV2FactoryLBPairIgnoredStateChangedIterator, error) {

	var LBPairRule []interface{}
	for _, LBPairItem := range LBPair {
		LBPairRule = append(LBPairRule, LBPairItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "LBPairIgnoredStateChanged", LBPairRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryLBPairIgnoredStateChangedIterator{contract: _TraderJoeV2Factory.contract, event: "LBPairIgnoredStateChanged", logs: logs, sub: sub}, nil
}

// WatchLBPairIgnoredStateChanged is a free log subscription operation binding the contract event 0x44cf35361c9ff3c8c1397ec6410d5495cc481feaef35c9af11da1a637107de4f.
//
// Solidity: event LBPairIgnoredStateChanged(address indexed LBPair, bool ignored)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchLBPairIgnoredStateChanged(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryLBPairIgnoredStateChanged, LBPair []common.Address) (event.Subscription, error) {

	var LBPairRule []interface{}
	for _, LBPairItem := range LBPair {
		LBPairRule = append(LBPairRule, LBPairItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "LBPairIgnoredStateChanged", LBPairRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryLBPairIgnoredStateChanged)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "LBPairIgnoredStateChanged", log); err != nil {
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

// ParseLBPairIgnoredStateChanged is a log parse operation binding the contract event 0x44cf35361c9ff3c8c1397ec6410d5495cc481feaef35c9af11da1a637107de4f.
//
// Solidity: event LBPairIgnoredStateChanged(address indexed LBPair, bool ignored)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseLBPairIgnoredStateChanged(log types.Log) (*TraderJoeV2FactoryLBPairIgnoredStateChanged, error) {
	event := new(TraderJoeV2FactoryLBPairIgnoredStateChanged)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "LBPairIgnoredStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryLBPairImplementationSetIterator is returned from FilterLBPairImplementationSet and is used to iterate over the raw logs and unpacked data for LBPairImplementationSet events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryLBPairImplementationSetIterator struct {
	Event *TraderJoeV2FactoryLBPairImplementationSet // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryLBPairImplementationSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryLBPairImplementationSet)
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
		it.Event = new(TraderJoeV2FactoryLBPairImplementationSet)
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
func (it *TraderJoeV2FactoryLBPairImplementationSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryLBPairImplementationSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryLBPairImplementationSet represents a LBPairImplementationSet event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryLBPairImplementationSet struct {
	OldLBPairImplementation common.Address
	LBPairImplementation    common.Address
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterLBPairImplementationSet is a free log retrieval operation binding the contract event 0x900d0e3d359f50e4f923ecdc06b401e07dbb9f485e17b07bcfc91a13000b277e.
//
// Solidity: event LBPairImplementationSet(address oldLBPairImplementation, address LBPairImplementation)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterLBPairImplementationSet(opts *bind.FilterOpts) (*TraderJoeV2FactoryLBPairImplementationSetIterator, error) {

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "LBPairImplementationSet")
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryLBPairImplementationSetIterator{contract: _TraderJoeV2Factory.contract, event: "LBPairImplementationSet", logs: logs, sub: sub}, nil
}

// WatchLBPairImplementationSet is a free log subscription operation binding the contract event 0x900d0e3d359f50e4f923ecdc06b401e07dbb9f485e17b07bcfc91a13000b277e.
//
// Solidity: event LBPairImplementationSet(address oldLBPairImplementation, address LBPairImplementation)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchLBPairImplementationSet(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryLBPairImplementationSet) (event.Subscription, error) {

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "LBPairImplementationSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryLBPairImplementationSet)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "LBPairImplementationSet", log); err != nil {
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

// ParseLBPairImplementationSet is a log parse operation binding the contract event 0x900d0e3d359f50e4f923ecdc06b401e07dbb9f485e17b07bcfc91a13000b277e.
//
// Solidity: event LBPairImplementationSet(address oldLBPairImplementation, address LBPairImplementation)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseLBPairImplementationSet(log types.Log) (*TraderJoeV2FactoryLBPairImplementationSet, error) {
	event := new(TraderJoeV2FactoryLBPairImplementationSet)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "LBPairImplementationSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryOwnershipTransferredIterator struct {
	Event *TraderJoeV2FactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryOwnershipTransferred)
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
		it.Event = new(TraderJoeV2FactoryOwnershipTransferred)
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
func (it *TraderJoeV2FactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryOwnershipTransferred represents a OwnershipTransferred event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*TraderJoeV2FactoryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryOwnershipTransferredIterator{contract: _TraderJoeV2Factory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryOwnershipTransferred)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseOwnershipTransferred(log types.Log) (*TraderJoeV2FactoryOwnershipTransferred, error) {
	event := new(TraderJoeV2FactoryOwnershipTransferred)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryPendingOwnerSetIterator is returned from FilterPendingOwnerSet and is used to iterate over the raw logs and unpacked data for PendingOwnerSet events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryPendingOwnerSetIterator struct {
	Event *TraderJoeV2FactoryPendingOwnerSet // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryPendingOwnerSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryPendingOwnerSet)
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
		it.Event = new(TraderJoeV2FactoryPendingOwnerSet)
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
func (it *TraderJoeV2FactoryPendingOwnerSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryPendingOwnerSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryPendingOwnerSet represents a PendingOwnerSet event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryPendingOwnerSet struct {
	PendingOwner common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPendingOwnerSet is a free log retrieval operation binding the contract event 0x68f49b346b94582a8b5f9d10e3fe3365318fe8f191ff8dce7c59c6cad06b02f5.
//
// Solidity: event PendingOwnerSet(address indexed pendingOwner)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterPendingOwnerSet(opts *bind.FilterOpts, pendingOwner []common.Address) (*TraderJoeV2FactoryPendingOwnerSetIterator, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "PendingOwnerSet", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryPendingOwnerSetIterator{contract: _TraderJoeV2Factory.contract, event: "PendingOwnerSet", logs: logs, sub: sub}, nil
}

// WatchPendingOwnerSet is a free log subscription operation binding the contract event 0x68f49b346b94582a8b5f9d10e3fe3365318fe8f191ff8dce7c59c6cad06b02f5.
//
// Solidity: event PendingOwnerSet(address indexed pendingOwner)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchPendingOwnerSet(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryPendingOwnerSet, pendingOwner []common.Address) (event.Subscription, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "PendingOwnerSet", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryPendingOwnerSet)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "PendingOwnerSet", log); err != nil {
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

// ParsePendingOwnerSet is a log parse operation binding the contract event 0x68f49b346b94582a8b5f9d10e3fe3365318fe8f191ff8dce7c59c6cad06b02f5.
//
// Solidity: event PendingOwnerSet(address indexed pendingOwner)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParsePendingOwnerSet(log types.Log) (*TraderJoeV2FactoryPendingOwnerSet, error) {
	event := new(TraderJoeV2FactoryPendingOwnerSet)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "PendingOwnerSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryPresetRemovedIterator is returned from FilterPresetRemoved and is used to iterate over the raw logs and unpacked data for PresetRemoved events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryPresetRemovedIterator struct {
	Event *TraderJoeV2FactoryPresetRemoved // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryPresetRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryPresetRemoved)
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
		it.Event = new(TraderJoeV2FactoryPresetRemoved)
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
func (it *TraderJoeV2FactoryPresetRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryPresetRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryPresetRemoved represents a PresetRemoved event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryPresetRemoved struct {
	BinStep *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPresetRemoved is a free log retrieval operation binding the contract event 0xdd86b848bb56ff540caa68683fa467d0e7eb5f8b2d44e4ee435742eeeae9be13.
//
// Solidity: event PresetRemoved(uint256 indexed binStep)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterPresetRemoved(opts *bind.FilterOpts, binStep []*big.Int) (*TraderJoeV2FactoryPresetRemovedIterator, error) {

	var binStepRule []interface{}
	for _, binStepItem := range binStep {
		binStepRule = append(binStepRule, binStepItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "PresetRemoved", binStepRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryPresetRemovedIterator{contract: _TraderJoeV2Factory.contract, event: "PresetRemoved", logs: logs, sub: sub}, nil
}

// WatchPresetRemoved is a free log subscription operation binding the contract event 0xdd86b848bb56ff540caa68683fa467d0e7eb5f8b2d44e4ee435742eeeae9be13.
//
// Solidity: event PresetRemoved(uint256 indexed binStep)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchPresetRemoved(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryPresetRemoved, binStep []*big.Int) (event.Subscription, error) {

	var binStepRule []interface{}
	for _, binStepItem := range binStep {
		binStepRule = append(binStepRule, binStepItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "PresetRemoved", binStepRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryPresetRemoved)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "PresetRemoved", log); err != nil {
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

// ParsePresetRemoved is a log parse operation binding the contract event 0xdd86b848bb56ff540caa68683fa467d0e7eb5f8b2d44e4ee435742eeeae9be13.
//
// Solidity: event PresetRemoved(uint256 indexed binStep)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParsePresetRemoved(log types.Log) (*TraderJoeV2FactoryPresetRemoved, error) {
	event := new(TraderJoeV2FactoryPresetRemoved)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "PresetRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryPresetSetIterator is returned from FilterPresetSet and is used to iterate over the raw logs and unpacked data for PresetSet events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryPresetSetIterator struct {
	Event *TraderJoeV2FactoryPresetSet // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryPresetSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryPresetSet)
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
		it.Event = new(TraderJoeV2FactoryPresetSet)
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
func (it *TraderJoeV2FactoryPresetSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryPresetSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryPresetSet represents a PresetSet event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryPresetSet struct {
	BinStep                  *big.Int
	BaseFactor               *big.Int
	FilterPeriod             *big.Int
	DecayPeriod              *big.Int
	ReductionFactor          *big.Int
	VariableFeeControl       *big.Int
	ProtocolShare            *big.Int
	MaxVolatilityAccumulated *big.Int
	SampleLifetime           *big.Int
	Raw                      types.Log // Blockchain specific contextual infos
}

// FilterPresetSet is a free log retrieval operation binding the contract event 0x2f6cfdcc0e02e7355350f527dd3b5a957787b96f231165e48a3fdf90332a40cb.
//
// Solidity: event PresetSet(uint256 indexed binStep, uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated, uint256 sampleLifetime)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterPresetSet(opts *bind.FilterOpts, binStep []*big.Int) (*TraderJoeV2FactoryPresetSetIterator, error) {

	var binStepRule []interface{}
	for _, binStepItem := range binStep {
		binStepRule = append(binStepRule, binStepItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "PresetSet", binStepRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryPresetSetIterator{contract: _TraderJoeV2Factory.contract, event: "PresetSet", logs: logs, sub: sub}, nil
}

// WatchPresetSet is a free log subscription operation binding the contract event 0x2f6cfdcc0e02e7355350f527dd3b5a957787b96f231165e48a3fdf90332a40cb.
//
// Solidity: event PresetSet(uint256 indexed binStep, uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated, uint256 sampleLifetime)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchPresetSet(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryPresetSet, binStep []*big.Int) (event.Subscription, error) {

	var binStepRule []interface{}
	for _, binStepItem := range binStep {
		binStepRule = append(binStepRule, binStepItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "PresetSet", binStepRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryPresetSet)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "PresetSet", log); err != nil {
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

// ParsePresetSet is a log parse operation binding the contract event 0x2f6cfdcc0e02e7355350f527dd3b5a957787b96f231165e48a3fdf90332a40cb.
//
// Solidity: event PresetSet(uint256 indexed binStep, uint256 baseFactor, uint256 filterPeriod, uint256 decayPeriod, uint256 reductionFactor, uint256 variableFeeControl, uint256 protocolShare, uint256 maxVolatilityAccumulated, uint256 sampleLifetime)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParsePresetSet(log types.Log) (*TraderJoeV2FactoryPresetSet, error) {
	event := new(TraderJoeV2FactoryPresetSet)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "PresetSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryQuoteAssetAddedIterator is returned from FilterQuoteAssetAdded and is used to iterate over the raw logs and unpacked data for QuoteAssetAdded events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryQuoteAssetAddedIterator struct {
	Event *TraderJoeV2FactoryQuoteAssetAdded // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryQuoteAssetAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryQuoteAssetAdded)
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
		it.Event = new(TraderJoeV2FactoryQuoteAssetAdded)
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
func (it *TraderJoeV2FactoryQuoteAssetAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryQuoteAssetAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryQuoteAssetAdded represents a QuoteAssetAdded event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryQuoteAssetAdded struct {
	QuoteAsset common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterQuoteAssetAdded is a free log retrieval operation binding the contract event 0x84cc2115995684dcb0cd3d3a9565e3d32f075de81db70c8dc3a719b2a47af67e.
//
// Solidity: event QuoteAssetAdded(address indexed quoteAsset)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterQuoteAssetAdded(opts *bind.FilterOpts, quoteAsset []common.Address) (*TraderJoeV2FactoryQuoteAssetAddedIterator, error) {

	var quoteAssetRule []interface{}
	for _, quoteAssetItem := range quoteAsset {
		quoteAssetRule = append(quoteAssetRule, quoteAssetItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "QuoteAssetAdded", quoteAssetRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryQuoteAssetAddedIterator{contract: _TraderJoeV2Factory.contract, event: "QuoteAssetAdded", logs: logs, sub: sub}, nil
}

// WatchQuoteAssetAdded is a free log subscription operation binding the contract event 0x84cc2115995684dcb0cd3d3a9565e3d32f075de81db70c8dc3a719b2a47af67e.
//
// Solidity: event QuoteAssetAdded(address indexed quoteAsset)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchQuoteAssetAdded(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryQuoteAssetAdded, quoteAsset []common.Address) (event.Subscription, error) {

	var quoteAssetRule []interface{}
	for _, quoteAssetItem := range quoteAsset {
		quoteAssetRule = append(quoteAssetRule, quoteAssetItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "QuoteAssetAdded", quoteAssetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryQuoteAssetAdded)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "QuoteAssetAdded", log); err != nil {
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

// ParseQuoteAssetAdded is a log parse operation binding the contract event 0x84cc2115995684dcb0cd3d3a9565e3d32f075de81db70c8dc3a719b2a47af67e.
//
// Solidity: event QuoteAssetAdded(address indexed quoteAsset)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseQuoteAssetAdded(log types.Log) (*TraderJoeV2FactoryQuoteAssetAdded, error) {
	event := new(TraderJoeV2FactoryQuoteAssetAdded)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "QuoteAssetAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// TraderJoeV2FactoryQuoteAssetRemovedIterator is returned from FilterQuoteAssetRemoved and is used to iterate over the raw logs and unpacked data for QuoteAssetRemoved events raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryQuoteAssetRemovedIterator struct {
	Event *TraderJoeV2FactoryQuoteAssetRemoved // Event containing the contract specifics and raw log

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
func (it *TraderJoeV2FactoryQuoteAssetRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(TraderJoeV2FactoryQuoteAssetRemoved)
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
		it.Event = new(TraderJoeV2FactoryQuoteAssetRemoved)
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
func (it *TraderJoeV2FactoryQuoteAssetRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *TraderJoeV2FactoryQuoteAssetRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// TraderJoeV2FactoryQuoteAssetRemoved represents a QuoteAssetRemoved event raised by the TraderJoeV2Factory contract.
type TraderJoeV2FactoryQuoteAssetRemoved struct {
	QuoteAsset common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterQuoteAssetRemoved is a free log retrieval operation binding the contract event 0x0b767739217755d8af5a2ba75b181a19fa1750f8bb701f09311cb19a90140cb3.
//
// Solidity: event QuoteAssetRemoved(address indexed quoteAsset)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) FilterQuoteAssetRemoved(opts *bind.FilterOpts, quoteAsset []common.Address) (*TraderJoeV2FactoryQuoteAssetRemovedIterator, error) {

	var quoteAssetRule []interface{}
	for _, quoteAssetItem := range quoteAsset {
		quoteAssetRule = append(quoteAssetRule, quoteAssetItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.FilterLogs(opts, "QuoteAssetRemoved", quoteAssetRule)
	if err != nil {
		return nil, err
	}
	return &TraderJoeV2FactoryQuoteAssetRemovedIterator{contract: _TraderJoeV2Factory.contract, event: "QuoteAssetRemoved", logs: logs, sub: sub}, nil
}

// WatchQuoteAssetRemoved is a free log subscription operation binding the contract event 0x0b767739217755d8af5a2ba75b181a19fa1750f8bb701f09311cb19a90140cb3.
//
// Solidity: event QuoteAssetRemoved(address indexed quoteAsset)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) WatchQuoteAssetRemoved(opts *bind.WatchOpts, sink chan<- *TraderJoeV2FactoryQuoteAssetRemoved, quoteAsset []common.Address) (event.Subscription, error) {

	var quoteAssetRule []interface{}
	for _, quoteAssetItem := range quoteAsset {
		quoteAssetRule = append(quoteAssetRule, quoteAssetItem)
	}

	logs, sub, err := _TraderJoeV2Factory.contract.WatchLogs(opts, "QuoteAssetRemoved", quoteAssetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(TraderJoeV2FactoryQuoteAssetRemoved)
				if err := _TraderJoeV2Factory.contract.UnpackLog(event, "QuoteAssetRemoved", log); err != nil {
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

// ParseQuoteAssetRemoved is a log parse operation binding the contract event 0x0b767739217755d8af5a2ba75b181a19fa1750f8bb701f09311cb19a90140cb3.
//
// Solidity: event QuoteAssetRemoved(address indexed quoteAsset)
func (_TraderJoeV2Factory *TraderJoeV2FactoryFilterer) ParseQuoteAssetRemoved(log types.Log) (*TraderJoeV2FactoryQuoteAssetRemoved, error) {
	event := new(TraderJoeV2FactoryQuoteAssetRemoved)
	if err := _TraderJoeV2Factory.contract.UnpackLog(event, "QuoteAssetRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
