// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package venus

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

// IAbstractTokenConverterConversionConfig is an auto generated low-level Go binding around an user-defined struct.
type IAbstractTokenConverterConversionConfig struct {
	Incentive        *big.Int
	ConversionAccess uint8
}

// VenusSingleTokenConverterMetaData contains all meta data concerning the VenusSingleTokenConverter contract.
var VenusSingleTokenConverterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountInMaxMantissa\",\"type\":\"uint256\"}],\"name\":\"AmountInHigherThanMax\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountInMismatched\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOutMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinMantissa\",\"type\":\"uint256\"}],\"name\":\"AmountOutLowerThanMinRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountOutMismatched\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConversionConfigNotEnabled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConversionEnabledOnlyForPrivateConversions\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConversionTokensActive\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ConversionTokensPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DeflationaryTokenNotSupported\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"incentive\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxIncentive\",\"type\":\"uint256\"}],\"name\":\"IncentiveTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InputLengthMisMatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientInputAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientOutputAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientPoolLiquidity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidConverterNetwork\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidMinimumAmountToConvert\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidToAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTokenConfigAddresses\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NonZeroIncentiveForPrivateConversion\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"calledContract\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"methodSignature\",\"type\":\"string\"}],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddressNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroValueNotAllowed\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"comptroller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"AssetTransferredToDestination\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldBaseAsset\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newBaseAsset\",\"type\":\"address\"}],\"name\":\"BaseAssetUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldIncentive\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newIncentive\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"enumIAbstractTokenConverter.ConversionAccessibility\",\"name\":\"oldAccess\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"enumIAbstractTokenConverter.ConversionAccessibility\",\"name\":\"newAccess\",\"type\":\"uint8\"}],\"name\":\"ConversionConfigUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ConversionPaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ConversionResumed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"ConvertedExactTokens\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"ConvertedExactTokensSupportingFeeOnTransferTokens\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"ConvertedForExactTokens\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"name\":\"ConvertedForExactTokensSupportingFeeOnTransferTokens\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldConverterNetwork\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"converterNetwork\",\"type\":\"address\"}],\"name\":\"ConverterNetworkAddressUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldDestinationAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"destinationAddress\",\"type\":\"address\"}],\"name\":\"DestinationAddressUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldMinAmountToConvert\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newMinAmountToConvert\",\"type\":\"uint256\"}],\"name\":\"MinAmountToConvertUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldAccessControlManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAccessControlManager\",\"type\":\"address\"}],\"name\":\"NewAccessControlManager\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractResilientOracle\",\"name\":\"oldPriceOracle\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractResilientOracle\",\"name\":\"priceOracle\",\"type\":\"address\"}],\"name\":\"PriceOracleUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"SweepToken\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_INCENTIVE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"accessControlManager\",\"outputs\":[{\"internalType\":\"contractIAccessControlManagerV8\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenBalance\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseAsset\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"conversionConfigurations\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"incentive\",\"type\":\"uint256\"},{\"internalType\":\"enumIAbstractTokenConverter.ConversionAccessibility\",\"name\":\"conversionAccess\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"conversionPaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinMantissa\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"convertExactTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"actualAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMinMantissa\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"convertExactTokensSupportingFeeOnTransferTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"actualAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInMaxMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMantissa\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"convertForExactTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"actualAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInMaxMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMantissa\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"convertForExactTokensSupportingFeeOnTransferTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"actualAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"converterNetwork\",\"outputs\":[{\"internalType\":\"contractIConverterNetwork\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"destinationAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOutMantissa\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"}],\"name\":\"getAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountConvertedMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountInMantissa\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInMantissa\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"}],\"name\":\"getAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountConvertedMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMantissa\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOutMantissa\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"}],\"name\":\"getUpdatedAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountConvertedMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountInMantissa\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInMantissa\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"}],\"name\":\"getUpdatedAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountConvertedMantissa\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMantissa\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"accessControlManager_\",\"type\":\"address\"},{\"internalType\":\"contractResilientOracle\",\"name\":\"priceOracle_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"destinationAddress_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"baseAsset_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minAmountToConvert_\",\"type\":\"uint256\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minAmountToConvert\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauseConversion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceOracle\",\"outputs\":[{\"internalType\":\"contractResilientOracle\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"resumeConversion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"accessControlManager_\",\"type\":\"address\"}],\"name\":\"setAccessControlManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"baseAsset_\",\"type\":\"address\"}],\"name\":\"setBaseAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenAddressOut\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"incentive\",\"type\":\"uint256\"},{\"internalType\":\"enumIAbstractTokenConverter.ConversionAccessibility\",\"name\":\"conversionAccess\",\"type\":\"uint8\"}],\"internalType\":\"structIAbstractTokenConverter.ConversionConfig\",\"name\":\"conversionConfig\",\"type\":\"tuple\"}],\"name\":\"setConversionConfig\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddressIn\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"tokenAddressesOut\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"incentive\",\"type\":\"uint256\"},{\"internalType\":\"enumIAbstractTokenConverter.ConversionAccessibility\",\"name\":\"conversionAccess\",\"type\":\"uint8\"}],\"internalType\":\"structIAbstractTokenConverter.ConversionConfig[]\",\"name\":\"conversionConfigs\",\"type\":\"tuple[]\"}],\"name\":\"setConversionConfigs\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIConverterNetwork\",\"name\":\"converterNetwork_\",\"type\":\"address\"}],\"name\":\"setConverterNetwork\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"destinationAddress_\",\"type\":\"address\"}],\"name\":\"setDestination\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"minAmountToConvert_\",\"type\":\"uint256\"}],\"name\":\"setMinAmountToConvert\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractResilientOracle\",\"name\":\"priceOracle_\",\"type\":\"address\"}],\"name\":\"setPriceOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"sweepToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"comptroller\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"updateAssetsState\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// VenusSingleTokenConverterABI is the input ABI used to generate the binding from.
// Deprecated: Use VenusSingleTokenConverterMetaData.ABI instead.
var VenusSingleTokenConverterABI = VenusSingleTokenConverterMetaData.ABI

// VenusSingleTokenConverter is an auto generated Go binding around an Ethereum contract.
type VenusSingleTokenConverter struct {
	VenusSingleTokenConverterCaller     // Read-only binding to the contract
	VenusSingleTokenConverterTransactor // Write-only binding to the contract
	VenusSingleTokenConverterFilterer   // Log filterer for contract events
}

// VenusSingleTokenConverterCaller is an auto generated read-only Go binding around an Ethereum contract.
type VenusSingleTokenConverterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VenusSingleTokenConverterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type VenusSingleTokenConverterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VenusSingleTokenConverterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type VenusSingleTokenConverterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// VenusSingleTokenConverterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type VenusSingleTokenConverterSession struct {
	Contract     *VenusSingleTokenConverter // Generic contract binding to set the session for
	CallOpts     bind.CallOpts              // Call options to use throughout this session
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// VenusSingleTokenConverterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type VenusSingleTokenConverterCallerSession struct {
	Contract *VenusSingleTokenConverterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                    // Call options to use throughout this session
}

// VenusSingleTokenConverterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type VenusSingleTokenConverterTransactorSession struct {
	Contract     *VenusSingleTokenConverterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                    // Transaction auth options to use throughout this session
}

// VenusSingleTokenConverterRaw is an auto generated low-level Go binding around an Ethereum contract.
type VenusSingleTokenConverterRaw struct {
	Contract *VenusSingleTokenConverter // Generic contract binding to access the raw methods on
}

// VenusSingleTokenConverterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type VenusSingleTokenConverterCallerRaw struct {
	Contract *VenusSingleTokenConverterCaller // Generic read-only contract binding to access the raw methods on
}

// VenusSingleTokenConverterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type VenusSingleTokenConverterTransactorRaw struct {
	Contract *VenusSingleTokenConverterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewVenusSingleTokenConverter creates a new instance of VenusSingleTokenConverter, bound to a specific deployed contract.
func NewVenusSingleTokenConverter(address common.Address, backend bind.ContractBackend) (*VenusSingleTokenConverter, error) {
	contract, err := bindVenusSingleTokenConverter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverter{VenusSingleTokenConverterCaller: VenusSingleTokenConverterCaller{contract: contract}, VenusSingleTokenConverterTransactor: VenusSingleTokenConverterTransactor{contract: contract}, VenusSingleTokenConverterFilterer: VenusSingleTokenConverterFilterer{contract: contract}}, nil
}

// NewVenusSingleTokenConverterCaller creates a new read-only instance of VenusSingleTokenConverter, bound to a specific deployed contract.
func NewVenusSingleTokenConverterCaller(address common.Address, caller bind.ContractCaller) (*VenusSingleTokenConverterCaller, error) {
	contract, err := bindVenusSingleTokenConverter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterCaller{contract: contract}, nil
}

// NewVenusSingleTokenConverterTransactor creates a new write-only instance of VenusSingleTokenConverter, bound to a specific deployed contract.
func NewVenusSingleTokenConverterTransactor(address common.Address, transactor bind.ContractTransactor) (*VenusSingleTokenConverterTransactor, error) {
	contract, err := bindVenusSingleTokenConverter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterTransactor{contract: contract}, nil
}

// NewVenusSingleTokenConverterFilterer creates a new log filterer instance of VenusSingleTokenConverter, bound to a specific deployed contract.
func NewVenusSingleTokenConverterFilterer(address common.Address, filterer bind.ContractFilterer) (*VenusSingleTokenConverterFilterer, error) {
	contract, err := bindVenusSingleTokenConverter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterFilterer{contract: contract}, nil
}

// bindVenusSingleTokenConverter binds a generic wrapper to an already deployed contract.
func bindVenusSingleTokenConverter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := VenusSingleTokenConverterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VenusSingleTokenConverter *VenusSingleTokenConverterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VenusSingleTokenConverter.Contract.VenusSingleTokenConverterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VenusSingleTokenConverter *VenusSingleTokenConverterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.VenusSingleTokenConverterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VenusSingleTokenConverter *VenusSingleTokenConverterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.VenusSingleTokenConverterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _VenusSingleTokenConverter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.contract.Transact(opts, method, params...)
}

// MAXINCENTIVE is a free data retrieval call binding the contract method 0xe2ff7ea2.
//
// Solidity: function MAX_INCENTIVE() view returns(uint256)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) MAXINCENTIVE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "MAX_INCENTIVE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXINCENTIVE is a free data retrieval call binding the contract method 0xe2ff7ea2.
//
// Solidity: function MAX_INCENTIVE() view returns(uint256)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) MAXINCENTIVE() (*big.Int, error) {
	return _VenusSingleTokenConverter.Contract.MAXINCENTIVE(&_VenusSingleTokenConverter.CallOpts)
}

// MAXINCENTIVE is a free data retrieval call binding the contract method 0xe2ff7ea2.
//
// Solidity: function MAX_INCENTIVE() view returns(uint256)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) MAXINCENTIVE() (*big.Int, error) {
	return _VenusSingleTokenConverter.Contract.MAXINCENTIVE(&_VenusSingleTokenConverter.CallOpts)
}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) AccessControlManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "accessControlManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) AccessControlManager() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.AccessControlManager(&_VenusSingleTokenConverter.CallOpts)
}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) AccessControlManager() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.AccessControlManager(&_VenusSingleTokenConverter.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address tokenAddress) view returns(uint256 tokenBalance)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) BalanceOf(opts *bind.CallOpts, tokenAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "balanceOf", tokenAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address tokenAddress) view returns(uint256 tokenBalance)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) BalanceOf(tokenAddress common.Address) (*big.Int, error) {
	return _VenusSingleTokenConverter.Contract.BalanceOf(&_VenusSingleTokenConverter.CallOpts, tokenAddress)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address tokenAddress) view returns(uint256 tokenBalance)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) BalanceOf(tokenAddress common.Address) (*big.Int, error) {
	return _VenusSingleTokenConverter.Contract.BalanceOf(&_VenusSingleTokenConverter.CallOpts, tokenAddress)
}

// BaseAsset is a free data retrieval call binding the contract method 0xcdf456e1.
//
// Solidity: function baseAsset() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) BaseAsset(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "baseAsset")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BaseAsset is a free data retrieval call binding the contract method 0xcdf456e1.
//
// Solidity: function baseAsset() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) BaseAsset() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.BaseAsset(&_VenusSingleTokenConverter.CallOpts)
}

// BaseAsset is a free data retrieval call binding the contract method 0xcdf456e1.
//
// Solidity: function baseAsset() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) BaseAsset() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.BaseAsset(&_VenusSingleTokenConverter.CallOpts)
}

// ConversionConfigurations is a free data retrieval call binding the contract method 0xb491ddf7.
//
// Solidity: function conversionConfigurations(address , address ) view returns(uint256 incentive, uint8 conversionAccess)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) ConversionConfigurations(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (struct {
	Incentive        *big.Int
	ConversionAccess uint8
}, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "conversionConfigurations", arg0, arg1)

	outstruct := new(struct {
		Incentive        *big.Int
		ConversionAccess uint8
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Incentive = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ConversionAccess = *abi.ConvertType(out[1], new(uint8)).(*uint8)

	return *outstruct, err

}

// ConversionConfigurations is a free data retrieval call binding the contract method 0xb491ddf7.
//
// Solidity: function conversionConfigurations(address , address ) view returns(uint256 incentive, uint8 conversionAccess)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) ConversionConfigurations(arg0 common.Address, arg1 common.Address) (struct {
	Incentive        *big.Int
	ConversionAccess uint8
}, error) {
	return _VenusSingleTokenConverter.Contract.ConversionConfigurations(&_VenusSingleTokenConverter.CallOpts, arg0, arg1)
}

// ConversionConfigurations is a free data retrieval call binding the contract method 0xb491ddf7.
//
// Solidity: function conversionConfigurations(address , address ) view returns(uint256 incentive, uint8 conversionAccess)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) ConversionConfigurations(arg0 common.Address, arg1 common.Address) (struct {
	Incentive        *big.Int
	ConversionAccess uint8
}, error) {
	return _VenusSingleTokenConverter.Contract.ConversionConfigurations(&_VenusSingleTokenConverter.CallOpts, arg0, arg1)
}

// ConversionPaused is a free data retrieval call binding the contract method 0x07aa239e.
//
// Solidity: function conversionPaused() view returns(bool)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) ConversionPaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "conversionPaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ConversionPaused is a free data retrieval call binding the contract method 0x07aa239e.
//
// Solidity: function conversionPaused() view returns(bool)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) ConversionPaused() (bool, error) {
	return _VenusSingleTokenConverter.Contract.ConversionPaused(&_VenusSingleTokenConverter.CallOpts)
}

// ConversionPaused is a free data retrieval call binding the contract method 0x07aa239e.
//
// Solidity: function conversionPaused() view returns(bool)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) ConversionPaused() (bool, error) {
	return _VenusSingleTokenConverter.Contract.ConversionPaused(&_VenusSingleTokenConverter.CallOpts)
}

// ConverterNetwork is a free data retrieval call binding the contract method 0x01e20178.
//
// Solidity: function converterNetwork() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) ConverterNetwork(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "converterNetwork")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ConverterNetwork is a free data retrieval call binding the contract method 0x01e20178.
//
// Solidity: function converterNetwork() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) ConverterNetwork() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.ConverterNetwork(&_VenusSingleTokenConverter.CallOpts)
}

// ConverterNetwork is a free data retrieval call binding the contract method 0x01e20178.
//
// Solidity: function converterNetwork() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) ConverterNetwork() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.ConverterNetwork(&_VenusSingleTokenConverter.CallOpts)
}

// DestinationAddress is a free data retrieval call binding the contract method 0xca325469.
//
// Solidity: function destinationAddress() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) DestinationAddress(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "destinationAddress")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DestinationAddress is a free data retrieval call binding the contract method 0xca325469.
//
// Solidity: function destinationAddress() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) DestinationAddress() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.DestinationAddress(&_VenusSingleTokenConverter.CallOpts)
}

// DestinationAddress is a free data retrieval call binding the contract method 0xca325469.
//
// Solidity: function destinationAddress() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) DestinationAddress() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.DestinationAddress(&_VenusSingleTokenConverter.CallOpts)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x0a9a2b72.
//
// Solidity: function getAmountIn(uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut) view returns(uint256 amountConvertedMantissa, uint256 amountInMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) GetAmountIn(opts *bind.CallOpts, amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (struct {
	AmountConvertedMantissa *big.Int
	AmountInMantissa        *big.Int
}, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "getAmountIn", amountOutMantissa, tokenAddressIn, tokenAddressOut)

	outstruct := new(struct {
		AmountConvertedMantissa *big.Int
		AmountInMantissa        *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountConvertedMantissa = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.AmountInMantissa = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetAmountIn is a free data retrieval call binding the contract method 0x0a9a2b72.
//
// Solidity: function getAmountIn(uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut) view returns(uint256 amountConvertedMantissa, uint256 amountInMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) GetAmountIn(amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (struct {
	AmountConvertedMantissa *big.Int
	AmountInMantissa        *big.Int
}, error) {
	return _VenusSingleTokenConverter.Contract.GetAmountIn(&_VenusSingleTokenConverter.CallOpts, amountOutMantissa, tokenAddressIn, tokenAddressOut)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x0a9a2b72.
//
// Solidity: function getAmountIn(uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut) view returns(uint256 amountConvertedMantissa, uint256 amountInMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) GetAmountIn(amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (struct {
	AmountConvertedMantissa *big.Int
	AmountInMantissa        *big.Int
}, error) {
	return _VenusSingleTokenConverter.Contract.GetAmountIn(&_VenusSingleTokenConverter.CallOpts, amountOutMantissa, tokenAddressIn, tokenAddressOut)
}

// GetAmountOut is a free data retrieval call binding the contract method 0x5e1e6325.
//
// Solidity: function getAmountOut(uint256 amountInMantissa, address tokenAddressIn, address tokenAddressOut) view returns(uint256 amountConvertedMantissa, uint256 amountOutMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) GetAmountOut(opts *bind.CallOpts, amountInMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (struct {
	AmountConvertedMantissa *big.Int
	AmountOutMantissa       *big.Int
}, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "getAmountOut", amountInMantissa, tokenAddressIn, tokenAddressOut)

	outstruct := new(struct {
		AmountConvertedMantissa *big.Int
		AmountOutMantissa       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountConvertedMantissa = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.AmountOutMantissa = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0x5e1e6325.
//
// Solidity: function getAmountOut(uint256 amountInMantissa, address tokenAddressIn, address tokenAddressOut) view returns(uint256 amountConvertedMantissa, uint256 amountOutMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) GetAmountOut(amountInMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (struct {
	AmountConvertedMantissa *big.Int
	AmountOutMantissa       *big.Int
}, error) {
	return _VenusSingleTokenConverter.Contract.GetAmountOut(&_VenusSingleTokenConverter.CallOpts, amountInMantissa, tokenAddressIn, tokenAddressOut)
}

// GetAmountOut is a free data retrieval call binding the contract method 0x5e1e6325.
//
// Solidity: function getAmountOut(uint256 amountInMantissa, address tokenAddressIn, address tokenAddressOut) view returns(uint256 amountConvertedMantissa, uint256 amountOutMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) GetAmountOut(amountInMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (struct {
	AmountConvertedMantissa *big.Int
	AmountOutMantissa       *big.Int
}, error) {
	return _VenusSingleTokenConverter.Contract.GetAmountOut(&_VenusSingleTokenConverter.CallOpts, amountInMantissa, tokenAddressIn, tokenAddressOut)
}

// MinAmountToConvert is a free data retrieval call binding the contract method 0xfe3da984.
//
// Solidity: function minAmountToConvert() view returns(uint256)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) MinAmountToConvert(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "minAmountToConvert")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinAmountToConvert is a free data retrieval call binding the contract method 0xfe3da984.
//
// Solidity: function minAmountToConvert() view returns(uint256)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) MinAmountToConvert() (*big.Int, error) {
	return _VenusSingleTokenConverter.Contract.MinAmountToConvert(&_VenusSingleTokenConverter.CallOpts)
}

// MinAmountToConvert is a free data retrieval call binding the contract method 0xfe3da984.
//
// Solidity: function minAmountToConvert() view returns(uint256)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) MinAmountToConvert() (*big.Int, error) {
	return _VenusSingleTokenConverter.Contract.MinAmountToConvert(&_VenusSingleTokenConverter.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) Owner() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.Owner(&_VenusSingleTokenConverter.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) Owner() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.Owner(&_VenusSingleTokenConverter.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) PendingOwner() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.PendingOwner(&_VenusSingleTokenConverter.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) PendingOwner() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.PendingOwner(&_VenusSingleTokenConverter.CallOpts)
}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCaller) PriceOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _VenusSingleTokenConverter.contract.Call(opts, &out, "priceOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) PriceOracle() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.PriceOracle(&_VenusSingleTokenConverter.CallOpts)
}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterCallerSession) PriceOracle() (common.Address, error) {
	return _VenusSingleTokenConverter.Contract.PriceOracle(&_VenusSingleTokenConverter.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) AcceptOwnership() (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.AcceptOwnership(&_VenusSingleTokenConverter.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.AcceptOwnership(&_VenusSingleTokenConverter.TransactOpts)
}

// ConvertExactTokens is a paid mutator transaction binding the contract method 0x439727a5.
//
// Solidity: function convertExactTokens(uint256 amountInMantissa, uint256 amountOutMinMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) ConvertExactTokens(opts *bind.TransactOpts, amountInMantissa *big.Int, amountOutMinMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "convertExactTokens", amountInMantissa, amountOutMinMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertExactTokens is a paid mutator transaction binding the contract method 0x439727a5.
//
// Solidity: function convertExactTokens(uint256 amountInMantissa, uint256 amountOutMinMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) ConvertExactTokens(amountInMantissa *big.Int, amountOutMinMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ConvertExactTokens(&_VenusSingleTokenConverter.TransactOpts, amountInMantissa, amountOutMinMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertExactTokens is a paid mutator transaction binding the contract method 0x439727a5.
//
// Solidity: function convertExactTokens(uint256 amountInMantissa, uint256 amountOutMinMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) ConvertExactTokens(amountInMantissa *big.Int, amountOutMinMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ConvertExactTokens(&_VenusSingleTokenConverter.TransactOpts, amountInMantissa, amountOutMinMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertExactTokensSupportingFeeOnTransferTokens is a paid mutator transaction binding the contract method 0x90fa7b54.
//
// Solidity: function convertExactTokensSupportingFeeOnTransferTokens(uint256 amountInMantissa, uint256 amountOutMinMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) ConvertExactTokensSupportingFeeOnTransferTokens(opts *bind.TransactOpts, amountInMantissa *big.Int, amountOutMinMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "convertExactTokensSupportingFeeOnTransferTokens", amountInMantissa, amountOutMinMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertExactTokensSupportingFeeOnTransferTokens is a paid mutator transaction binding the contract method 0x90fa7b54.
//
// Solidity: function convertExactTokensSupportingFeeOnTransferTokens(uint256 amountInMantissa, uint256 amountOutMinMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) ConvertExactTokensSupportingFeeOnTransferTokens(amountInMantissa *big.Int, amountOutMinMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ConvertExactTokensSupportingFeeOnTransferTokens(&_VenusSingleTokenConverter.TransactOpts, amountInMantissa, amountOutMinMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertExactTokensSupportingFeeOnTransferTokens is a paid mutator transaction binding the contract method 0x90fa7b54.
//
// Solidity: function convertExactTokensSupportingFeeOnTransferTokens(uint256 amountInMantissa, uint256 amountOutMinMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) ConvertExactTokensSupportingFeeOnTransferTokens(amountInMantissa *big.Int, amountOutMinMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ConvertExactTokensSupportingFeeOnTransferTokens(&_VenusSingleTokenConverter.TransactOpts, amountInMantissa, amountOutMinMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertForExactTokens is a paid mutator transaction binding the contract method 0xf04c3187.
//
// Solidity: function convertForExactTokens(uint256 amountInMaxMantissa, uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) ConvertForExactTokens(opts *bind.TransactOpts, amountInMaxMantissa *big.Int, amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "convertForExactTokens", amountInMaxMantissa, amountOutMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertForExactTokens is a paid mutator transaction binding the contract method 0xf04c3187.
//
// Solidity: function convertForExactTokens(uint256 amountInMaxMantissa, uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) ConvertForExactTokens(amountInMaxMantissa *big.Int, amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ConvertForExactTokens(&_VenusSingleTokenConverter.TransactOpts, amountInMaxMantissa, amountOutMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertForExactTokens is a paid mutator transaction binding the contract method 0xf04c3187.
//
// Solidity: function convertForExactTokens(uint256 amountInMaxMantissa, uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) ConvertForExactTokens(amountInMaxMantissa *big.Int, amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ConvertForExactTokens(&_VenusSingleTokenConverter.TransactOpts, amountInMaxMantissa, amountOutMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertForExactTokensSupportingFeeOnTransferTokens is a paid mutator transaction binding the contract method 0xb6828c57.
//
// Solidity: function convertForExactTokensSupportingFeeOnTransferTokens(uint256 amountInMaxMantissa, uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) ConvertForExactTokensSupportingFeeOnTransferTokens(opts *bind.TransactOpts, amountInMaxMantissa *big.Int, amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "convertForExactTokensSupportingFeeOnTransferTokens", amountInMaxMantissa, amountOutMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertForExactTokensSupportingFeeOnTransferTokens is a paid mutator transaction binding the contract method 0xb6828c57.
//
// Solidity: function convertForExactTokensSupportingFeeOnTransferTokens(uint256 amountInMaxMantissa, uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) ConvertForExactTokensSupportingFeeOnTransferTokens(amountInMaxMantissa *big.Int, amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ConvertForExactTokensSupportingFeeOnTransferTokens(&_VenusSingleTokenConverter.TransactOpts, amountInMaxMantissa, amountOutMantissa, tokenAddressIn, tokenAddressOut, to)
}

// ConvertForExactTokensSupportingFeeOnTransferTokens is a paid mutator transaction binding the contract method 0xb6828c57.
//
// Solidity: function convertForExactTokensSupportingFeeOnTransferTokens(uint256 amountInMaxMantissa, uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut, address to) returns(uint256 actualAmountIn, uint256 actualAmountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) ConvertForExactTokensSupportingFeeOnTransferTokens(amountInMaxMantissa *big.Int, amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address, to common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ConvertForExactTokensSupportingFeeOnTransferTokens(&_VenusSingleTokenConverter.TransactOpts, amountInMaxMantissa, amountOutMantissa, tokenAddressIn, tokenAddressOut, to)
}

// GetUpdatedAmountIn is a paid mutator transaction binding the contract method 0x6f1a30a8.
//
// Solidity: function getUpdatedAmountIn(uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut) returns(uint256 amountConvertedMantissa, uint256 amountInMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) GetUpdatedAmountIn(opts *bind.TransactOpts, amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "getUpdatedAmountIn", amountOutMantissa, tokenAddressIn, tokenAddressOut)
}

// GetUpdatedAmountIn is a paid mutator transaction binding the contract method 0x6f1a30a8.
//
// Solidity: function getUpdatedAmountIn(uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut) returns(uint256 amountConvertedMantissa, uint256 amountInMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) GetUpdatedAmountIn(amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.GetUpdatedAmountIn(&_VenusSingleTokenConverter.TransactOpts, amountOutMantissa, tokenAddressIn, tokenAddressOut)
}

// GetUpdatedAmountIn is a paid mutator transaction binding the contract method 0x6f1a30a8.
//
// Solidity: function getUpdatedAmountIn(uint256 amountOutMantissa, address tokenAddressIn, address tokenAddressOut) returns(uint256 amountConvertedMantissa, uint256 amountInMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) GetUpdatedAmountIn(amountOutMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.GetUpdatedAmountIn(&_VenusSingleTokenConverter.TransactOpts, amountOutMantissa, tokenAddressIn, tokenAddressOut)
}

// GetUpdatedAmountOut is a paid mutator transaction binding the contract method 0x6daa463b.
//
// Solidity: function getUpdatedAmountOut(uint256 amountInMantissa, address tokenAddressIn, address tokenAddressOut) returns(uint256 amountConvertedMantissa, uint256 amountOutMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) GetUpdatedAmountOut(opts *bind.TransactOpts, amountInMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "getUpdatedAmountOut", amountInMantissa, tokenAddressIn, tokenAddressOut)
}

// GetUpdatedAmountOut is a paid mutator transaction binding the contract method 0x6daa463b.
//
// Solidity: function getUpdatedAmountOut(uint256 amountInMantissa, address tokenAddressIn, address tokenAddressOut) returns(uint256 amountConvertedMantissa, uint256 amountOutMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) GetUpdatedAmountOut(amountInMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.GetUpdatedAmountOut(&_VenusSingleTokenConverter.TransactOpts, amountInMantissa, tokenAddressIn, tokenAddressOut)
}

// GetUpdatedAmountOut is a paid mutator transaction binding the contract method 0x6daa463b.
//
// Solidity: function getUpdatedAmountOut(uint256 amountInMantissa, address tokenAddressIn, address tokenAddressOut) returns(uint256 amountConvertedMantissa, uint256 amountOutMantissa)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) GetUpdatedAmountOut(amountInMantissa *big.Int, tokenAddressIn common.Address, tokenAddressOut common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.GetUpdatedAmountOut(&_VenusSingleTokenConverter.TransactOpts, amountInMantissa, tokenAddressIn, tokenAddressOut)
}

// Initialize is a paid mutator transaction binding the contract method 0xf7013ef6.
//
// Solidity: function initialize(address accessControlManager_, address priceOracle_, address destinationAddress_, address baseAsset_, uint256 minAmountToConvert_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) Initialize(opts *bind.TransactOpts, accessControlManager_ common.Address, priceOracle_ common.Address, destinationAddress_ common.Address, baseAsset_ common.Address, minAmountToConvert_ *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "initialize", accessControlManager_, priceOracle_, destinationAddress_, baseAsset_, minAmountToConvert_)
}

// Initialize is a paid mutator transaction binding the contract method 0xf7013ef6.
//
// Solidity: function initialize(address accessControlManager_, address priceOracle_, address destinationAddress_, address baseAsset_, uint256 minAmountToConvert_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) Initialize(accessControlManager_ common.Address, priceOracle_ common.Address, destinationAddress_ common.Address, baseAsset_ common.Address, minAmountToConvert_ *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.Initialize(&_VenusSingleTokenConverter.TransactOpts, accessControlManager_, priceOracle_, destinationAddress_, baseAsset_, minAmountToConvert_)
}

// Initialize is a paid mutator transaction binding the contract method 0xf7013ef6.
//
// Solidity: function initialize(address accessControlManager_, address priceOracle_, address destinationAddress_, address baseAsset_, uint256 minAmountToConvert_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) Initialize(accessControlManager_ common.Address, priceOracle_ common.Address, destinationAddress_ common.Address, baseAsset_ common.Address, minAmountToConvert_ *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.Initialize(&_VenusSingleTokenConverter.TransactOpts, accessControlManager_, priceOracle_, destinationAddress_, baseAsset_, minAmountToConvert_)
}

// PauseConversion is a paid mutator transaction binding the contract method 0xbc368b04.
//
// Solidity: function pauseConversion() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) PauseConversion(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "pauseConversion")
}

// PauseConversion is a paid mutator transaction binding the contract method 0xbc368b04.
//
// Solidity: function pauseConversion() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) PauseConversion() (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.PauseConversion(&_VenusSingleTokenConverter.TransactOpts)
}

// PauseConversion is a paid mutator transaction binding the contract method 0xbc368b04.
//
// Solidity: function pauseConversion() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) PauseConversion() (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.PauseConversion(&_VenusSingleTokenConverter.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) RenounceOwnership() (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.RenounceOwnership(&_VenusSingleTokenConverter.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.RenounceOwnership(&_VenusSingleTokenConverter.TransactOpts)
}

// ResumeConversion is a paid mutator transaction binding the contract method 0x58b904df.
//
// Solidity: function resumeConversion() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) ResumeConversion(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "resumeConversion")
}

// ResumeConversion is a paid mutator transaction binding the contract method 0x58b904df.
//
// Solidity: function resumeConversion() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) ResumeConversion() (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ResumeConversion(&_VenusSingleTokenConverter.TransactOpts)
}

// ResumeConversion is a paid mutator transaction binding the contract method 0x58b904df.
//
// Solidity: function resumeConversion() returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) ResumeConversion() (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.ResumeConversion(&_VenusSingleTokenConverter.TransactOpts)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address accessControlManager_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SetAccessControlManager(opts *bind.TransactOpts, accessControlManager_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "setAccessControlManager", accessControlManager_)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address accessControlManager_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SetAccessControlManager(accessControlManager_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetAccessControlManager(&_VenusSingleTokenConverter.TransactOpts, accessControlManager_)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address accessControlManager_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SetAccessControlManager(accessControlManager_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetAccessControlManager(&_VenusSingleTokenConverter.TransactOpts, accessControlManager_)
}

// SetBaseAsset is a paid mutator transaction binding the contract method 0x3606b26c.
//
// Solidity: function setBaseAsset(address baseAsset_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SetBaseAsset(opts *bind.TransactOpts, baseAsset_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "setBaseAsset", baseAsset_)
}

// SetBaseAsset is a paid mutator transaction binding the contract method 0x3606b26c.
//
// Solidity: function setBaseAsset(address baseAsset_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SetBaseAsset(baseAsset_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetBaseAsset(&_VenusSingleTokenConverter.TransactOpts, baseAsset_)
}

// SetBaseAsset is a paid mutator transaction binding the contract method 0x3606b26c.
//
// Solidity: function setBaseAsset(address baseAsset_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SetBaseAsset(baseAsset_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetBaseAsset(&_VenusSingleTokenConverter.TransactOpts, baseAsset_)
}

// SetConversionConfig is a paid mutator transaction binding the contract method 0xf0dc7e9d.
//
// Solidity: function setConversionConfig(address tokenAddressIn, address tokenAddressOut, (uint256,uint8) conversionConfig) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SetConversionConfig(opts *bind.TransactOpts, tokenAddressIn common.Address, tokenAddressOut common.Address, conversionConfig IAbstractTokenConverterConversionConfig) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "setConversionConfig", tokenAddressIn, tokenAddressOut, conversionConfig)
}

// SetConversionConfig is a paid mutator transaction binding the contract method 0xf0dc7e9d.
//
// Solidity: function setConversionConfig(address tokenAddressIn, address tokenAddressOut, (uint256,uint8) conversionConfig) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SetConversionConfig(tokenAddressIn common.Address, tokenAddressOut common.Address, conversionConfig IAbstractTokenConverterConversionConfig) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetConversionConfig(&_VenusSingleTokenConverter.TransactOpts, tokenAddressIn, tokenAddressOut, conversionConfig)
}

// SetConversionConfig is a paid mutator transaction binding the contract method 0xf0dc7e9d.
//
// Solidity: function setConversionConfig(address tokenAddressIn, address tokenAddressOut, (uint256,uint8) conversionConfig) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SetConversionConfig(tokenAddressIn common.Address, tokenAddressOut common.Address, conversionConfig IAbstractTokenConverterConversionConfig) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetConversionConfig(&_VenusSingleTokenConverter.TransactOpts, tokenAddressIn, tokenAddressOut, conversionConfig)
}

// SetConversionConfigs is a paid mutator transaction binding the contract method 0xc0654646.
//
// Solidity: function setConversionConfigs(address tokenAddressIn, address[] tokenAddressesOut, (uint256,uint8)[] conversionConfigs) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SetConversionConfigs(opts *bind.TransactOpts, tokenAddressIn common.Address, tokenAddressesOut []common.Address, conversionConfigs []IAbstractTokenConverterConversionConfig) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "setConversionConfigs", tokenAddressIn, tokenAddressesOut, conversionConfigs)
}

// SetConversionConfigs is a paid mutator transaction binding the contract method 0xc0654646.
//
// Solidity: function setConversionConfigs(address tokenAddressIn, address[] tokenAddressesOut, (uint256,uint8)[] conversionConfigs) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SetConversionConfigs(tokenAddressIn common.Address, tokenAddressesOut []common.Address, conversionConfigs []IAbstractTokenConverterConversionConfig) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetConversionConfigs(&_VenusSingleTokenConverter.TransactOpts, tokenAddressIn, tokenAddressesOut, conversionConfigs)
}

// SetConversionConfigs is a paid mutator transaction binding the contract method 0xc0654646.
//
// Solidity: function setConversionConfigs(address tokenAddressIn, address[] tokenAddressesOut, (uint256,uint8)[] conversionConfigs) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SetConversionConfigs(tokenAddressIn common.Address, tokenAddressesOut []common.Address, conversionConfigs []IAbstractTokenConverterConversionConfig) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetConversionConfigs(&_VenusSingleTokenConverter.TransactOpts, tokenAddressIn, tokenAddressesOut, conversionConfigs)
}

// SetConverterNetwork is a paid mutator transaction binding the contract method 0x52e21a18.
//
// Solidity: function setConverterNetwork(address converterNetwork_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SetConverterNetwork(opts *bind.TransactOpts, converterNetwork_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "setConverterNetwork", converterNetwork_)
}

// SetConverterNetwork is a paid mutator transaction binding the contract method 0x52e21a18.
//
// Solidity: function setConverterNetwork(address converterNetwork_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SetConverterNetwork(converterNetwork_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetConverterNetwork(&_VenusSingleTokenConverter.TransactOpts, converterNetwork_)
}

// SetConverterNetwork is a paid mutator transaction binding the contract method 0x52e21a18.
//
// Solidity: function setConverterNetwork(address converterNetwork_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SetConverterNetwork(converterNetwork_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetConverterNetwork(&_VenusSingleTokenConverter.TransactOpts, converterNetwork_)
}

// SetDestination is a paid mutator transaction binding the contract method 0x0a0a05e6.
//
// Solidity: function setDestination(address destinationAddress_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SetDestination(opts *bind.TransactOpts, destinationAddress_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "setDestination", destinationAddress_)
}

// SetDestination is a paid mutator transaction binding the contract method 0x0a0a05e6.
//
// Solidity: function setDestination(address destinationAddress_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SetDestination(destinationAddress_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetDestination(&_VenusSingleTokenConverter.TransactOpts, destinationAddress_)
}

// SetDestination is a paid mutator transaction binding the contract method 0x0a0a05e6.
//
// Solidity: function setDestination(address destinationAddress_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SetDestination(destinationAddress_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetDestination(&_VenusSingleTokenConverter.TransactOpts, destinationAddress_)
}

// SetMinAmountToConvert is a paid mutator transaction binding the contract method 0x746460a9.
//
// Solidity: function setMinAmountToConvert(uint256 minAmountToConvert_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SetMinAmountToConvert(opts *bind.TransactOpts, minAmountToConvert_ *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "setMinAmountToConvert", minAmountToConvert_)
}

// SetMinAmountToConvert is a paid mutator transaction binding the contract method 0x746460a9.
//
// Solidity: function setMinAmountToConvert(uint256 minAmountToConvert_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SetMinAmountToConvert(minAmountToConvert_ *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetMinAmountToConvert(&_VenusSingleTokenConverter.TransactOpts, minAmountToConvert_)
}

// SetMinAmountToConvert is a paid mutator transaction binding the contract method 0x746460a9.
//
// Solidity: function setMinAmountToConvert(uint256 minAmountToConvert_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SetMinAmountToConvert(minAmountToConvert_ *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetMinAmountToConvert(&_VenusSingleTokenConverter.TransactOpts, minAmountToConvert_)
}

// SetPriceOracle is a paid mutator transaction binding the contract method 0x530e784f.
//
// Solidity: function setPriceOracle(address priceOracle_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SetPriceOracle(opts *bind.TransactOpts, priceOracle_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "setPriceOracle", priceOracle_)
}

// SetPriceOracle is a paid mutator transaction binding the contract method 0x530e784f.
//
// Solidity: function setPriceOracle(address priceOracle_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SetPriceOracle(priceOracle_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetPriceOracle(&_VenusSingleTokenConverter.TransactOpts, priceOracle_)
}

// SetPriceOracle is a paid mutator transaction binding the contract method 0x530e784f.
//
// Solidity: function setPriceOracle(address priceOracle_) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SetPriceOracle(priceOracle_ common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SetPriceOracle(&_VenusSingleTokenConverter.TransactOpts, priceOracle_)
}

// SweepToken is a paid mutator transaction binding the contract method 0x64aff9ec.
//
// Solidity: function sweepToken(address tokenAddress, address to, uint256 amount) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) SweepToken(opts *bind.TransactOpts, tokenAddress common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "sweepToken", tokenAddress, to, amount)
}

// SweepToken is a paid mutator transaction binding the contract method 0x64aff9ec.
//
// Solidity: function sweepToken(address tokenAddress, address to, uint256 amount) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) SweepToken(tokenAddress common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SweepToken(&_VenusSingleTokenConverter.TransactOpts, tokenAddress, to, amount)
}

// SweepToken is a paid mutator transaction binding the contract method 0x64aff9ec.
//
// Solidity: function sweepToken(address tokenAddress, address to, uint256 amount) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) SweepToken(tokenAddress common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.SweepToken(&_VenusSingleTokenConverter.TransactOpts, tokenAddress, to, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.TransferOwnership(&_VenusSingleTokenConverter.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.TransferOwnership(&_VenusSingleTokenConverter.TransactOpts, newOwner)
}

// UpdateAssetsState is a paid mutator transaction binding the contract method 0xaac59a75.
//
// Solidity: function updateAssetsState(address comptroller, address asset) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactor) UpdateAssetsState(opts *bind.TransactOpts, comptroller common.Address, asset common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.contract.Transact(opts, "updateAssetsState", comptroller, asset)
}

// UpdateAssetsState is a paid mutator transaction binding the contract method 0xaac59a75.
//
// Solidity: function updateAssetsState(address comptroller, address asset) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterSession) UpdateAssetsState(comptroller common.Address, asset common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.UpdateAssetsState(&_VenusSingleTokenConverter.TransactOpts, comptroller, asset)
}

// UpdateAssetsState is a paid mutator transaction binding the contract method 0xaac59a75.
//
// Solidity: function updateAssetsState(address comptroller, address asset) returns()
func (_VenusSingleTokenConverter *VenusSingleTokenConverterTransactorSession) UpdateAssetsState(comptroller common.Address, asset common.Address) (*types.Transaction, error) {
	return _VenusSingleTokenConverter.Contract.UpdateAssetsState(&_VenusSingleTokenConverter.TransactOpts, comptroller, asset)
}

// VenusSingleTokenConverterAssetTransferredToDestinationIterator is returned from FilterAssetTransferredToDestination and is used to iterate over the raw logs and unpacked data for AssetTransferredToDestination events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterAssetTransferredToDestinationIterator struct {
	Event *VenusSingleTokenConverterAssetTransferredToDestination // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterAssetTransferredToDestinationIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterAssetTransferredToDestination)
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
		it.Event = new(VenusSingleTokenConverterAssetTransferredToDestination)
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
func (it *VenusSingleTokenConverterAssetTransferredToDestinationIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterAssetTransferredToDestinationIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterAssetTransferredToDestination represents a AssetTransferredToDestination event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterAssetTransferredToDestination struct {
	Receiver    common.Address
	Comptroller common.Address
	Asset       common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAssetTransferredToDestination is a free log retrieval operation binding the contract event 0xadc20ad416881f76b4304665c35f5be8592297bcdfe4f0bb087b9d254222af55.
//
// Solidity: event AssetTransferredToDestination(address indexed receiver, address indexed comptroller, address indexed asset, uint256 amount)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterAssetTransferredToDestination(opts *bind.FilterOpts, receiver []common.Address, comptroller []common.Address, asset []common.Address) (*VenusSingleTokenConverterAssetTransferredToDestinationIterator, error) {

	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var comptrollerRule []interface{}
	for _, comptrollerItem := range comptroller {
		comptrollerRule = append(comptrollerRule, comptrollerItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "AssetTransferredToDestination", receiverRule, comptrollerRule, assetRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterAssetTransferredToDestinationIterator{contract: _VenusSingleTokenConverter.contract, event: "AssetTransferredToDestination", logs: logs, sub: sub}, nil
}

// WatchAssetTransferredToDestination is a free log subscription operation binding the contract event 0xadc20ad416881f76b4304665c35f5be8592297bcdfe4f0bb087b9d254222af55.
//
// Solidity: event AssetTransferredToDestination(address indexed receiver, address indexed comptroller, address indexed asset, uint256 amount)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchAssetTransferredToDestination(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterAssetTransferredToDestination, receiver []common.Address, comptroller []common.Address, asset []common.Address) (event.Subscription, error) {

	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var comptrollerRule []interface{}
	for _, comptrollerItem := range comptroller {
		comptrollerRule = append(comptrollerRule, comptrollerItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "AssetTransferredToDestination", receiverRule, comptrollerRule, assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterAssetTransferredToDestination)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "AssetTransferredToDestination", log); err != nil {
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

// ParseAssetTransferredToDestination is a log parse operation binding the contract event 0xadc20ad416881f76b4304665c35f5be8592297bcdfe4f0bb087b9d254222af55.
//
// Solidity: event AssetTransferredToDestination(address indexed receiver, address indexed comptroller, address indexed asset, uint256 amount)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseAssetTransferredToDestination(log types.Log) (*VenusSingleTokenConverterAssetTransferredToDestination, error) {
	event := new(VenusSingleTokenConverterAssetTransferredToDestination)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "AssetTransferredToDestination", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterBaseAssetUpdatedIterator is returned from FilterBaseAssetUpdated and is used to iterate over the raw logs and unpacked data for BaseAssetUpdated events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterBaseAssetUpdatedIterator struct {
	Event *VenusSingleTokenConverterBaseAssetUpdated // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterBaseAssetUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterBaseAssetUpdated)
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
		it.Event = new(VenusSingleTokenConverterBaseAssetUpdated)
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
func (it *VenusSingleTokenConverterBaseAssetUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterBaseAssetUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterBaseAssetUpdated represents a BaseAssetUpdated event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterBaseAssetUpdated struct {
	OldBaseAsset common.Address
	NewBaseAsset common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterBaseAssetUpdated is a free log retrieval operation binding the contract event 0x4fe44995ca2482562846e3c0413d9bd6147e9ce1881c66a8765e8542fef99f42.
//
// Solidity: event BaseAssetUpdated(address indexed oldBaseAsset, address indexed newBaseAsset)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterBaseAssetUpdated(opts *bind.FilterOpts, oldBaseAsset []common.Address, newBaseAsset []common.Address) (*VenusSingleTokenConverterBaseAssetUpdatedIterator, error) {

	var oldBaseAssetRule []interface{}
	for _, oldBaseAssetItem := range oldBaseAsset {
		oldBaseAssetRule = append(oldBaseAssetRule, oldBaseAssetItem)
	}
	var newBaseAssetRule []interface{}
	for _, newBaseAssetItem := range newBaseAsset {
		newBaseAssetRule = append(newBaseAssetRule, newBaseAssetItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "BaseAssetUpdated", oldBaseAssetRule, newBaseAssetRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterBaseAssetUpdatedIterator{contract: _VenusSingleTokenConverter.contract, event: "BaseAssetUpdated", logs: logs, sub: sub}, nil
}

// WatchBaseAssetUpdated is a free log subscription operation binding the contract event 0x4fe44995ca2482562846e3c0413d9bd6147e9ce1881c66a8765e8542fef99f42.
//
// Solidity: event BaseAssetUpdated(address indexed oldBaseAsset, address indexed newBaseAsset)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchBaseAssetUpdated(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterBaseAssetUpdated, oldBaseAsset []common.Address, newBaseAsset []common.Address) (event.Subscription, error) {

	var oldBaseAssetRule []interface{}
	for _, oldBaseAssetItem := range oldBaseAsset {
		oldBaseAssetRule = append(oldBaseAssetRule, oldBaseAssetItem)
	}
	var newBaseAssetRule []interface{}
	for _, newBaseAssetItem := range newBaseAsset {
		newBaseAssetRule = append(newBaseAssetRule, newBaseAssetItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "BaseAssetUpdated", oldBaseAssetRule, newBaseAssetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterBaseAssetUpdated)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "BaseAssetUpdated", log); err != nil {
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

// ParseBaseAssetUpdated is a log parse operation binding the contract event 0x4fe44995ca2482562846e3c0413d9bd6147e9ce1881c66a8765e8542fef99f42.
//
// Solidity: event BaseAssetUpdated(address indexed oldBaseAsset, address indexed newBaseAsset)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseBaseAssetUpdated(log types.Log) (*VenusSingleTokenConverterBaseAssetUpdated, error) {
	event := new(VenusSingleTokenConverterBaseAssetUpdated)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "BaseAssetUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterConversionConfigUpdatedIterator is returned from FilterConversionConfigUpdated and is used to iterate over the raw logs and unpacked data for ConversionConfigUpdated events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConversionConfigUpdatedIterator struct {
	Event *VenusSingleTokenConverterConversionConfigUpdated // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterConversionConfigUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterConversionConfigUpdated)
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
		it.Event = new(VenusSingleTokenConverterConversionConfigUpdated)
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
func (it *VenusSingleTokenConverterConversionConfigUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterConversionConfigUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterConversionConfigUpdated represents a ConversionConfigUpdated event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConversionConfigUpdated struct {
	TokenAddressIn  common.Address
	TokenAddressOut common.Address
	OldIncentive    *big.Int
	NewIncentive    *big.Int
	OldAccess       uint8
	NewAccess       uint8
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterConversionConfigUpdated is a free log retrieval operation binding the contract event 0x39fbfdd5da133303ed31b1b65e30a0ddf7a9236573368c66c859dceccc1dd12a.
//
// Solidity: event ConversionConfigUpdated(address indexed tokenAddressIn, address indexed tokenAddressOut, uint256 oldIncentive, uint256 newIncentive, uint8 oldAccess, uint8 newAccess)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterConversionConfigUpdated(opts *bind.FilterOpts, tokenAddressIn []common.Address, tokenAddressOut []common.Address) (*VenusSingleTokenConverterConversionConfigUpdatedIterator, error) {

	var tokenAddressInRule []interface{}
	for _, tokenAddressInItem := range tokenAddressIn {
		tokenAddressInRule = append(tokenAddressInRule, tokenAddressInItem)
	}
	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "ConversionConfigUpdated", tokenAddressInRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterConversionConfigUpdatedIterator{contract: _VenusSingleTokenConverter.contract, event: "ConversionConfigUpdated", logs: logs, sub: sub}, nil
}

// WatchConversionConfigUpdated is a free log subscription operation binding the contract event 0x39fbfdd5da133303ed31b1b65e30a0ddf7a9236573368c66c859dceccc1dd12a.
//
// Solidity: event ConversionConfigUpdated(address indexed tokenAddressIn, address indexed tokenAddressOut, uint256 oldIncentive, uint256 newIncentive, uint8 oldAccess, uint8 newAccess)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchConversionConfigUpdated(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterConversionConfigUpdated, tokenAddressIn []common.Address, tokenAddressOut []common.Address) (event.Subscription, error) {

	var tokenAddressInRule []interface{}
	for _, tokenAddressInItem := range tokenAddressIn {
		tokenAddressInRule = append(tokenAddressInRule, tokenAddressInItem)
	}
	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "ConversionConfigUpdated", tokenAddressInRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterConversionConfigUpdated)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConversionConfigUpdated", log); err != nil {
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

// ParseConversionConfigUpdated is a log parse operation binding the contract event 0x39fbfdd5da133303ed31b1b65e30a0ddf7a9236573368c66c859dceccc1dd12a.
//
// Solidity: event ConversionConfigUpdated(address indexed tokenAddressIn, address indexed tokenAddressOut, uint256 oldIncentive, uint256 newIncentive, uint8 oldAccess, uint8 newAccess)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseConversionConfigUpdated(log types.Log) (*VenusSingleTokenConverterConversionConfigUpdated, error) {
	event := new(VenusSingleTokenConverterConversionConfigUpdated)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConversionConfigUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterConversionPausedIterator is returned from FilterConversionPaused and is used to iterate over the raw logs and unpacked data for ConversionPaused events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConversionPausedIterator struct {
	Event *VenusSingleTokenConverterConversionPaused // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterConversionPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterConversionPaused)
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
		it.Event = new(VenusSingleTokenConverterConversionPaused)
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
func (it *VenusSingleTokenConverterConversionPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterConversionPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterConversionPaused represents a ConversionPaused event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConversionPaused struct {
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterConversionPaused is a free log retrieval operation binding the contract event 0x490bc639fd0d96f19c8adf77bc98d17fbefdee2e1e1864d21f041360d0ee065a.
//
// Solidity: event ConversionPaused(address indexed sender)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterConversionPaused(opts *bind.FilterOpts, sender []common.Address) (*VenusSingleTokenConverterConversionPausedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "ConversionPaused", senderRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterConversionPausedIterator{contract: _VenusSingleTokenConverter.contract, event: "ConversionPaused", logs: logs, sub: sub}, nil
}

// WatchConversionPaused is a free log subscription operation binding the contract event 0x490bc639fd0d96f19c8adf77bc98d17fbefdee2e1e1864d21f041360d0ee065a.
//
// Solidity: event ConversionPaused(address indexed sender)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchConversionPaused(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterConversionPaused, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "ConversionPaused", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterConversionPaused)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConversionPaused", log); err != nil {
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

// ParseConversionPaused is a log parse operation binding the contract event 0x490bc639fd0d96f19c8adf77bc98d17fbefdee2e1e1864d21f041360d0ee065a.
//
// Solidity: event ConversionPaused(address indexed sender)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseConversionPaused(log types.Log) (*VenusSingleTokenConverterConversionPaused, error) {
	event := new(VenusSingleTokenConverterConversionPaused)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConversionPaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterConversionResumedIterator is returned from FilterConversionResumed and is used to iterate over the raw logs and unpacked data for ConversionResumed events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConversionResumedIterator struct {
	Event *VenusSingleTokenConverterConversionResumed // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterConversionResumedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterConversionResumed)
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
		it.Event = new(VenusSingleTokenConverterConversionResumed)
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
func (it *VenusSingleTokenConverterConversionResumedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterConversionResumedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterConversionResumed represents a ConversionResumed event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConversionResumed struct {
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterConversionResumed is a free log retrieval operation binding the contract event 0x89b79206f08dadd78502cff5075d2b094fa0abea0b063cfafe4475e2a380c51f.
//
// Solidity: event ConversionResumed(address indexed sender)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterConversionResumed(opts *bind.FilterOpts, sender []common.Address) (*VenusSingleTokenConverterConversionResumedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "ConversionResumed", senderRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterConversionResumedIterator{contract: _VenusSingleTokenConverter.contract, event: "ConversionResumed", logs: logs, sub: sub}, nil
}

// WatchConversionResumed is a free log subscription operation binding the contract event 0x89b79206f08dadd78502cff5075d2b094fa0abea0b063cfafe4475e2a380c51f.
//
// Solidity: event ConversionResumed(address indexed sender)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchConversionResumed(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterConversionResumed, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "ConversionResumed", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterConversionResumed)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConversionResumed", log); err != nil {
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

// ParseConversionResumed is a log parse operation binding the contract event 0x89b79206f08dadd78502cff5075d2b094fa0abea0b063cfafe4475e2a380c51f.
//
// Solidity: event ConversionResumed(address indexed sender)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseConversionResumed(log types.Log) (*VenusSingleTokenConverterConversionResumed, error) {
	event := new(VenusSingleTokenConverterConversionResumed)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConversionResumed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterConvertedExactTokensIterator is returned from FilterConvertedExactTokens and is used to iterate over the raw logs and unpacked data for ConvertedExactTokens events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConvertedExactTokensIterator struct {
	Event *VenusSingleTokenConverterConvertedExactTokens // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterConvertedExactTokensIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterConvertedExactTokens)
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
		it.Event = new(VenusSingleTokenConverterConvertedExactTokens)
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
func (it *VenusSingleTokenConverterConvertedExactTokensIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterConvertedExactTokensIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterConvertedExactTokens represents a ConvertedExactTokens event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConvertedExactTokens struct {
	Sender          common.Address
	Receiver        common.Address
	TokenAddressIn  common.Address
	TokenAddressOut common.Address
	AmountIn        *big.Int
	AmountOut       *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterConvertedExactTokens is a free log retrieval operation binding the contract event 0x795a235be939acb902ac69562805f86e1341a9b019c351b996e2aa2dfc34c67c.
//
// Solidity: event ConvertedExactTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterConvertedExactTokens(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address, tokenAddressOut []common.Address) (*VenusSingleTokenConverterConvertedExactTokensIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "ConvertedExactTokens", senderRule, receiverRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterConvertedExactTokensIterator{contract: _VenusSingleTokenConverter.contract, event: "ConvertedExactTokens", logs: logs, sub: sub}, nil
}

// WatchConvertedExactTokens is a free log subscription operation binding the contract event 0x795a235be939acb902ac69562805f86e1341a9b019c351b996e2aa2dfc34c67c.
//
// Solidity: event ConvertedExactTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchConvertedExactTokens(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterConvertedExactTokens, sender []common.Address, receiver []common.Address, tokenAddressOut []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "ConvertedExactTokens", senderRule, receiverRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterConvertedExactTokens)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConvertedExactTokens", log); err != nil {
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

// ParseConvertedExactTokens is a log parse operation binding the contract event 0x795a235be939acb902ac69562805f86e1341a9b019c351b996e2aa2dfc34c67c.
//
// Solidity: event ConvertedExactTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseConvertedExactTokens(log types.Log) (*VenusSingleTokenConverterConvertedExactTokens, error) {
	event := new(VenusSingleTokenConverterConvertedExactTokens)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConvertedExactTokens", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokensIterator is returned from FilterConvertedExactTokensSupportingFeeOnTransferTokens and is used to iterate over the raw logs and unpacked data for ConvertedExactTokensSupportingFeeOnTransferTokens events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokensIterator struct {
	Event *VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokensIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens)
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
		it.Event = new(VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens)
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
func (it *VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokensIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokensIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens represents a ConvertedExactTokensSupportingFeeOnTransferTokens event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens struct {
	Sender          common.Address
	Receiver        common.Address
	TokenAddressIn  common.Address
	TokenAddressOut common.Address
	AmountIn        *big.Int
	AmountOut       *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterConvertedExactTokensSupportingFeeOnTransferTokens is a free log retrieval operation binding the contract event 0x93b7ba2a2b0e36320375853d7466af5685c07567804b871b4fdfd31e3bb77154.
//
// Solidity: event ConvertedExactTokensSupportingFeeOnTransferTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterConvertedExactTokensSupportingFeeOnTransferTokens(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address, tokenAddressOut []common.Address) (*VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokensIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "ConvertedExactTokensSupportingFeeOnTransferTokens", senderRule, receiverRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokensIterator{contract: _VenusSingleTokenConverter.contract, event: "ConvertedExactTokensSupportingFeeOnTransferTokens", logs: logs, sub: sub}, nil
}

// WatchConvertedExactTokensSupportingFeeOnTransferTokens is a free log subscription operation binding the contract event 0x93b7ba2a2b0e36320375853d7466af5685c07567804b871b4fdfd31e3bb77154.
//
// Solidity: event ConvertedExactTokensSupportingFeeOnTransferTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchConvertedExactTokensSupportingFeeOnTransferTokens(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens, sender []common.Address, receiver []common.Address, tokenAddressOut []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "ConvertedExactTokensSupportingFeeOnTransferTokens", senderRule, receiverRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConvertedExactTokensSupportingFeeOnTransferTokens", log); err != nil {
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

// ParseConvertedExactTokensSupportingFeeOnTransferTokens is a log parse operation binding the contract event 0x93b7ba2a2b0e36320375853d7466af5685c07567804b871b4fdfd31e3bb77154.
//
// Solidity: event ConvertedExactTokensSupportingFeeOnTransferTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseConvertedExactTokensSupportingFeeOnTransferTokens(log types.Log) (*VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens, error) {
	event := new(VenusSingleTokenConverterConvertedExactTokensSupportingFeeOnTransferTokens)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConvertedExactTokensSupportingFeeOnTransferTokens", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterConvertedForExactTokensIterator is returned from FilterConvertedForExactTokens and is used to iterate over the raw logs and unpacked data for ConvertedForExactTokens events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConvertedForExactTokensIterator struct {
	Event *VenusSingleTokenConverterConvertedForExactTokens // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterConvertedForExactTokensIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterConvertedForExactTokens)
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
		it.Event = new(VenusSingleTokenConverterConvertedForExactTokens)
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
func (it *VenusSingleTokenConverterConvertedForExactTokensIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterConvertedForExactTokensIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterConvertedForExactTokens represents a ConvertedForExactTokens event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConvertedForExactTokens struct {
	Sender          common.Address
	Receiver        common.Address
	TokenAddressIn  common.Address
	TokenAddressOut common.Address
	AmountIn        *big.Int
	AmountOut       *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterConvertedForExactTokens is a free log retrieval operation binding the contract event 0xcb4ea7de8d069b0f443b792cba6c6df5096508951bbc75c04ac42c9251efe076.
//
// Solidity: event ConvertedForExactTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterConvertedForExactTokens(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address, tokenAddressOut []common.Address) (*VenusSingleTokenConverterConvertedForExactTokensIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "ConvertedForExactTokens", senderRule, receiverRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterConvertedForExactTokensIterator{contract: _VenusSingleTokenConverter.contract, event: "ConvertedForExactTokens", logs: logs, sub: sub}, nil
}

// WatchConvertedForExactTokens is a free log subscription operation binding the contract event 0xcb4ea7de8d069b0f443b792cba6c6df5096508951bbc75c04ac42c9251efe076.
//
// Solidity: event ConvertedForExactTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchConvertedForExactTokens(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterConvertedForExactTokens, sender []common.Address, receiver []common.Address, tokenAddressOut []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "ConvertedForExactTokens", senderRule, receiverRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterConvertedForExactTokens)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConvertedForExactTokens", log); err != nil {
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

// ParseConvertedForExactTokens is a log parse operation binding the contract event 0xcb4ea7de8d069b0f443b792cba6c6df5096508951bbc75c04ac42c9251efe076.
//
// Solidity: event ConvertedForExactTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseConvertedForExactTokens(log types.Log) (*VenusSingleTokenConverterConvertedForExactTokens, error) {
	event := new(VenusSingleTokenConverterConvertedForExactTokens)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConvertedForExactTokens", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokensIterator is returned from FilterConvertedForExactTokensSupportingFeeOnTransferTokens and is used to iterate over the raw logs and unpacked data for ConvertedForExactTokensSupportingFeeOnTransferTokens events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokensIterator struct {
	Event *VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokensIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens)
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
		it.Event = new(VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens)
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
func (it *VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokensIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokensIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens represents a ConvertedForExactTokensSupportingFeeOnTransferTokens event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens struct {
	Sender          common.Address
	Receiver        common.Address
	TokenAddressIn  common.Address
	TokenAddressOut common.Address
	AmountIn        *big.Int
	AmountOut       *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterConvertedForExactTokensSupportingFeeOnTransferTokens is a free log retrieval operation binding the contract event 0x9b7dc1d7d2974d015b4fc39889a09f3a3923add808f5863158f3162d997d4e82.
//
// Solidity: event ConvertedForExactTokensSupportingFeeOnTransferTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterConvertedForExactTokensSupportingFeeOnTransferTokens(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address, tokenAddressOut []common.Address) (*VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokensIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "ConvertedForExactTokensSupportingFeeOnTransferTokens", senderRule, receiverRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokensIterator{contract: _VenusSingleTokenConverter.contract, event: "ConvertedForExactTokensSupportingFeeOnTransferTokens", logs: logs, sub: sub}, nil
}

// WatchConvertedForExactTokensSupportingFeeOnTransferTokens is a free log subscription operation binding the contract event 0x9b7dc1d7d2974d015b4fc39889a09f3a3923add808f5863158f3162d997d4e82.
//
// Solidity: event ConvertedForExactTokensSupportingFeeOnTransferTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchConvertedForExactTokensSupportingFeeOnTransferTokens(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens, sender []common.Address, receiver []common.Address, tokenAddressOut []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	var tokenAddressOutRule []interface{}
	for _, tokenAddressOutItem := range tokenAddressOut {
		tokenAddressOutRule = append(tokenAddressOutRule, tokenAddressOutItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "ConvertedForExactTokensSupportingFeeOnTransferTokens", senderRule, receiverRule, tokenAddressOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConvertedForExactTokensSupportingFeeOnTransferTokens", log); err != nil {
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

// ParseConvertedForExactTokensSupportingFeeOnTransferTokens is a log parse operation binding the contract event 0x9b7dc1d7d2974d015b4fc39889a09f3a3923add808f5863158f3162d997d4e82.
//
// Solidity: event ConvertedForExactTokensSupportingFeeOnTransferTokens(address indexed sender, address indexed receiver, address tokenAddressIn, address indexed tokenAddressOut, uint256 amountIn, uint256 amountOut)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseConvertedForExactTokensSupportingFeeOnTransferTokens(log types.Log) (*VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens, error) {
	event := new(VenusSingleTokenConverterConvertedForExactTokensSupportingFeeOnTransferTokens)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConvertedForExactTokensSupportingFeeOnTransferTokens", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterConverterNetworkAddressUpdatedIterator is returned from FilterConverterNetworkAddressUpdated and is used to iterate over the raw logs and unpacked data for ConverterNetworkAddressUpdated events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConverterNetworkAddressUpdatedIterator struct {
	Event *VenusSingleTokenConverterConverterNetworkAddressUpdated // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterConverterNetworkAddressUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterConverterNetworkAddressUpdated)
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
		it.Event = new(VenusSingleTokenConverterConverterNetworkAddressUpdated)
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
func (it *VenusSingleTokenConverterConverterNetworkAddressUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterConverterNetworkAddressUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterConverterNetworkAddressUpdated represents a ConverterNetworkAddressUpdated event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterConverterNetworkAddressUpdated struct {
	OldConverterNetwork common.Address
	ConverterNetwork    common.Address
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterConverterNetworkAddressUpdated is a free log retrieval operation binding the contract event 0x50f1a16bf24734355b14ff800d132cc0a934808b8621d5623b41bc67f2048817.
//
// Solidity: event ConverterNetworkAddressUpdated(address indexed oldConverterNetwork, address indexed converterNetwork)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterConverterNetworkAddressUpdated(opts *bind.FilterOpts, oldConverterNetwork []common.Address, converterNetwork []common.Address) (*VenusSingleTokenConverterConverterNetworkAddressUpdatedIterator, error) {

	var oldConverterNetworkRule []interface{}
	for _, oldConverterNetworkItem := range oldConverterNetwork {
		oldConverterNetworkRule = append(oldConverterNetworkRule, oldConverterNetworkItem)
	}
	var converterNetworkRule []interface{}
	for _, converterNetworkItem := range converterNetwork {
		converterNetworkRule = append(converterNetworkRule, converterNetworkItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "ConverterNetworkAddressUpdated", oldConverterNetworkRule, converterNetworkRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterConverterNetworkAddressUpdatedIterator{contract: _VenusSingleTokenConverter.contract, event: "ConverterNetworkAddressUpdated", logs: logs, sub: sub}, nil
}

// WatchConverterNetworkAddressUpdated is a free log subscription operation binding the contract event 0x50f1a16bf24734355b14ff800d132cc0a934808b8621d5623b41bc67f2048817.
//
// Solidity: event ConverterNetworkAddressUpdated(address indexed oldConverterNetwork, address indexed converterNetwork)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchConverterNetworkAddressUpdated(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterConverterNetworkAddressUpdated, oldConverterNetwork []common.Address, converterNetwork []common.Address) (event.Subscription, error) {

	var oldConverterNetworkRule []interface{}
	for _, oldConverterNetworkItem := range oldConverterNetwork {
		oldConverterNetworkRule = append(oldConverterNetworkRule, oldConverterNetworkItem)
	}
	var converterNetworkRule []interface{}
	for _, converterNetworkItem := range converterNetwork {
		converterNetworkRule = append(converterNetworkRule, converterNetworkItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "ConverterNetworkAddressUpdated", oldConverterNetworkRule, converterNetworkRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterConverterNetworkAddressUpdated)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConverterNetworkAddressUpdated", log); err != nil {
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

// ParseConverterNetworkAddressUpdated is a log parse operation binding the contract event 0x50f1a16bf24734355b14ff800d132cc0a934808b8621d5623b41bc67f2048817.
//
// Solidity: event ConverterNetworkAddressUpdated(address indexed oldConverterNetwork, address indexed converterNetwork)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseConverterNetworkAddressUpdated(log types.Log) (*VenusSingleTokenConverterConverterNetworkAddressUpdated, error) {
	event := new(VenusSingleTokenConverterConverterNetworkAddressUpdated)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "ConverterNetworkAddressUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterDestinationAddressUpdatedIterator is returned from FilterDestinationAddressUpdated and is used to iterate over the raw logs and unpacked data for DestinationAddressUpdated events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterDestinationAddressUpdatedIterator struct {
	Event *VenusSingleTokenConverterDestinationAddressUpdated // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterDestinationAddressUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterDestinationAddressUpdated)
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
		it.Event = new(VenusSingleTokenConverterDestinationAddressUpdated)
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
func (it *VenusSingleTokenConverterDestinationAddressUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterDestinationAddressUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterDestinationAddressUpdated represents a DestinationAddressUpdated event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterDestinationAddressUpdated struct {
	OldDestinationAddress common.Address
	DestinationAddress    common.Address
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterDestinationAddressUpdated is a free log retrieval operation binding the contract event 0x9be3097b5c8b276786be52a244ee90d66efd34805d9eb16f168fb2b4aaae9a2b.
//
// Solidity: event DestinationAddressUpdated(address indexed oldDestinationAddress, address indexed destinationAddress)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterDestinationAddressUpdated(opts *bind.FilterOpts, oldDestinationAddress []common.Address, destinationAddress []common.Address) (*VenusSingleTokenConverterDestinationAddressUpdatedIterator, error) {

	var oldDestinationAddressRule []interface{}
	for _, oldDestinationAddressItem := range oldDestinationAddress {
		oldDestinationAddressRule = append(oldDestinationAddressRule, oldDestinationAddressItem)
	}
	var destinationAddressRule []interface{}
	for _, destinationAddressItem := range destinationAddress {
		destinationAddressRule = append(destinationAddressRule, destinationAddressItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "DestinationAddressUpdated", oldDestinationAddressRule, destinationAddressRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterDestinationAddressUpdatedIterator{contract: _VenusSingleTokenConverter.contract, event: "DestinationAddressUpdated", logs: logs, sub: sub}, nil
}

// WatchDestinationAddressUpdated is a free log subscription operation binding the contract event 0x9be3097b5c8b276786be52a244ee90d66efd34805d9eb16f168fb2b4aaae9a2b.
//
// Solidity: event DestinationAddressUpdated(address indexed oldDestinationAddress, address indexed destinationAddress)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchDestinationAddressUpdated(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterDestinationAddressUpdated, oldDestinationAddress []common.Address, destinationAddress []common.Address) (event.Subscription, error) {

	var oldDestinationAddressRule []interface{}
	for _, oldDestinationAddressItem := range oldDestinationAddress {
		oldDestinationAddressRule = append(oldDestinationAddressRule, oldDestinationAddressItem)
	}
	var destinationAddressRule []interface{}
	for _, destinationAddressItem := range destinationAddress {
		destinationAddressRule = append(destinationAddressRule, destinationAddressItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "DestinationAddressUpdated", oldDestinationAddressRule, destinationAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterDestinationAddressUpdated)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "DestinationAddressUpdated", log); err != nil {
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

// ParseDestinationAddressUpdated is a log parse operation binding the contract event 0x9be3097b5c8b276786be52a244ee90d66efd34805d9eb16f168fb2b4aaae9a2b.
//
// Solidity: event DestinationAddressUpdated(address indexed oldDestinationAddress, address indexed destinationAddress)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseDestinationAddressUpdated(log types.Log) (*VenusSingleTokenConverterDestinationAddressUpdated, error) {
	event := new(VenusSingleTokenConverterDestinationAddressUpdated)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "DestinationAddressUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterInitializedIterator struct {
	Event *VenusSingleTokenConverterInitialized // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterInitialized)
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
		it.Event = new(VenusSingleTokenConverterInitialized)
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
func (it *VenusSingleTokenConverterInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterInitialized represents a Initialized event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterInitialized(opts *bind.FilterOpts) (*VenusSingleTokenConverterInitializedIterator, error) {

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterInitializedIterator{contract: _VenusSingleTokenConverter.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterInitialized) (event.Subscription, error) {

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterInitialized)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseInitialized(log types.Log) (*VenusSingleTokenConverterInitialized, error) {
	event := new(VenusSingleTokenConverterInitialized)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterMinAmountToConvertUpdatedIterator is returned from FilterMinAmountToConvertUpdated and is used to iterate over the raw logs and unpacked data for MinAmountToConvertUpdated events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterMinAmountToConvertUpdatedIterator struct {
	Event *VenusSingleTokenConverterMinAmountToConvertUpdated // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterMinAmountToConvertUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterMinAmountToConvertUpdated)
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
		it.Event = new(VenusSingleTokenConverterMinAmountToConvertUpdated)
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
func (it *VenusSingleTokenConverterMinAmountToConvertUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterMinAmountToConvertUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterMinAmountToConvertUpdated represents a MinAmountToConvertUpdated event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterMinAmountToConvertUpdated struct {
	OldMinAmountToConvert *big.Int
	NewMinAmountToConvert *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterMinAmountToConvertUpdated is a free log retrieval operation binding the contract event 0xada67d0d38fa20c8ae6a5c17cb9d60b0fe7f2d4e4f27ac9ee55e54ac88de9d8d.
//
// Solidity: event MinAmountToConvertUpdated(uint256 oldMinAmountToConvert, uint256 newMinAmountToConvert)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterMinAmountToConvertUpdated(opts *bind.FilterOpts) (*VenusSingleTokenConverterMinAmountToConvertUpdatedIterator, error) {

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "MinAmountToConvertUpdated")
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterMinAmountToConvertUpdatedIterator{contract: _VenusSingleTokenConverter.contract, event: "MinAmountToConvertUpdated", logs: logs, sub: sub}, nil
}

// WatchMinAmountToConvertUpdated is a free log subscription operation binding the contract event 0xada67d0d38fa20c8ae6a5c17cb9d60b0fe7f2d4e4f27ac9ee55e54ac88de9d8d.
//
// Solidity: event MinAmountToConvertUpdated(uint256 oldMinAmountToConvert, uint256 newMinAmountToConvert)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchMinAmountToConvertUpdated(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterMinAmountToConvertUpdated) (event.Subscription, error) {

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "MinAmountToConvertUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterMinAmountToConvertUpdated)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "MinAmountToConvertUpdated", log); err != nil {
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

// ParseMinAmountToConvertUpdated is a log parse operation binding the contract event 0xada67d0d38fa20c8ae6a5c17cb9d60b0fe7f2d4e4f27ac9ee55e54ac88de9d8d.
//
// Solidity: event MinAmountToConvertUpdated(uint256 oldMinAmountToConvert, uint256 newMinAmountToConvert)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseMinAmountToConvertUpdated(log types.Log) (*VenusSingleTokenConverterMinAmountToConvertUpdated, error) {
	event := new(VenusSingleTokenConverterMinAmountToConvertUpdated)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "MinAmountToConvertUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterNewAccessControlManagerIterator is returned from FilterNewAccessControlManager and is used to iterate over the raw logs and unpacked data for NewAccessControlManager events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterNewAccessControlManagerIterator struct {
	Event *VenusSingleTokenConverterNewAccessControlManager // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterNewAccessControlManagerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterNewAccessControlManager)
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
		it.Event = new(VenusSingleTokenConverterNewAccessControlManager)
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
func (it *VenusSingleTokenConverterNewAccessControlManagerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterNewAccessControlManagerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterNewAccessControlManager represents a NewAccessControlManager event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterNewAccessControlManager struct {
	OldAccessControlManager common.Address
	NewAccessControlManager common.Address
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterNewAccessControlManager is a free log retrieval operation binding the contract event 0x66fd58e82f7b31a2a5c30e0888f3093efe4e111b00cd2b0c31fe014601293aa0.
//
// Solidity: event NewAccessControlManager(address oldAccessControlManager, address newAccessControlManager)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterNewAccessControlManager(opts *bind.FilterOpts) (*VenusSingleTokenConverterNewAccessControlManagerIterator, error) {

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "NewAccessControlManager")
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterNewAccessControlManagerIterator{contract: _VenusSingleTokenConverter.contract, event: "NewAccessControlManager", logs: logs, sub: sub}, nil
}

// WatchNewAccessControlManager is a free log subscription operation binding the contract event 0x66fd58e82f7b31a2a5c30e0888f3093efe4e111b00cd2b0c31fe014601293aa0.
//
// Solidity: event NewAccessControlManager(address oldAccessControlManager, address newAccessControlManager)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchNewAccessControlManager(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterNewAccessControlManager) (event.Subscription, error) {

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "NewAccessControlManager")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterNewAccessControlManager)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "NewAccessControlManager", log); err != nil {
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

// ParseNewAccessControlManager is a log parse operation binding the contract event 0x66fd58e82f7b31a2a5c30e0888f3093efe4e111b00cd2b0c31fe014601293aa0.
//
// Solidity: event NewAccessControlManager(address oldAccessControlManager, address newAccessControlManager)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseNewAccessControlManager(log types.Log) (*VenusSingleTokenConverterNewAccessControlManager, error) {
	event := new(VenusSingleTokenConverterNewAccessControlManager)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "NewAccessControlManager", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterOwnershipTransferStartedIterator struct {
	Event *VenusSingleTokenConverterOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterOwnershipTransferStarted)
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
		it.Event = new(VenusSingleTokenConverterOwnershipTransferStarted)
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
func (it *VenusSingleTokenConverterOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VenusSingleTokenConverterOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterOwnershipTransferStartedIterator{contract: _VenusSingleTokenConverter.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterOwnershipTransferStarted)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseOwnershipTransferStarted(log types.Log) (*VenusSingleTokenConverterOwnershipTransferStarted, error) {
	event := new(VenusSingleTokenConverterOwnershipTransferStarted)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterOwnershipTransferredIterator struct {
	Event *VenusSingleTokenConverterOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterOwnershipTransferred)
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
		it.Event = new(VenusSingleTokenConverterOwnershipTransferred)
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
func (it *VenusSingleTokenConverterOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterOwnershipTransferred represents a OwnershipTransferred event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*VenusSingleTokenConverterOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterOwnershipTransferredIterator{contract: _VenusSingleTokenConverter.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterOwnershipTransferred)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseOwnershipTransferred(log types.Log) (*VenusSingleTokenConverterOwnershipTransferred, error) {
	event := new(VenusSingleTokenConverterOwnershipTransferred)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterPriceOracleUpdatedIterator is returned from FilterPriceOracleUpdated and is used to iterate over the raw logs and unpacked data for PriceOracleUpdated events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterPriceOracleUpdatedIterator struct {
	Event *VenusSingleTokenConverterPriceOracleUpdated // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterPriceOracleUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterPriceOracleUpdated)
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
		it.Event = new(VenusSingleTokenConverterPriceOracleUpdated)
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
func (it *VenusSingleTokenConverterPriceOracleUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterPriceOracleUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterPriceOracleUpdated represents a PriceOracleUpdated event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterPriceOracleUpdated struct {
	OldPriceOracle common.Address
	PriceOracle    common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterPriceOracleUpdated is a free log retrieval operation binding the contract event 0x56b5f80d8cac1479698aa7d01605fd6111e90b15fc4d2b377417f46034876cbd.
//
// Solidity: event PriceOracleUpdated(address indexed oldPriceOracle, address indexed priceOracle)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterPriceOracleUpdated(opts *bind.FilterOpts, oldPriceOracle []common.Address, priceOracle []common.Address) (*VenusSingleTokenConverterPriceOracleUpdatedIterator, error) {

	var oldPriceOracleRule []interface{}
	for _, oldPriceOracleItem := range oldPriceOracle {
		oldPriceOracleRule = append(oldPriceOracleRule, oldPriceOracleItem)
	}
	var priceOracleRule []interface{}
	for _, priceOracleItem := range priceOracle {
		priceOracleRule = append(priceOracleRule, priceOracleItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "PriceOracleUpdated", oldPriceOracleRule, priceOracleRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterPriceOracleUpdatedIterator{contract: _VenusSingleTokenConverter.contract, event: "PriceOracleUpdated", logs: logs, sub: sub}, nil
}

// WatchPriceOracleUpdated is a free log subscription operation binding the contract event 0x56b5f80d8cac1479698aa7d01605fd6111e90b15fc4d2b377417f46034876cbd.
//
// Solidity: event PriceOracleUpdated(address indexed oldPriceOracle, address indexed priceOracle)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchPriceOracleUpdated(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterPriceOracleUpdated, oldPriceOracle []common.Address, priceOracle []common.Address) (event.Subscription, error) {

	var oldPriceOracleRule []interface{}
	for _, oldPriceOracleItem := range oldPriceOracle {
		oldPriceOracleRule = append(oldPriceOracleRule, oldPriceOracleItem)
	}
	var priceOracleRule []interface{}
	for _, priceOracleItem := range priceOracle {
		priceOracleRule = append(priceOracleRule, priceOracleItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "PriceOracleUpdated", oldPriceOracleRule, priceOracleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterPriceOracleUpdated)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "PriceOracleUpdated", log); err != nil {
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

// ParsePriceOracleUpdated is a log parse operation binding the contract event 0x56b5f80d8cac1479698aa7d01605fd6111e90b15fc4d2b377417f46034876cbd.
//
// Solidity: event PriceOracleUpdated(address indexed oldPriceOracle, address indexed priceOracle)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParsePriceOracleUpdated(log types.Log) (*VenusSingleTokenConverterPriceOracleUpdated, error) {
	event := new(VenusSingleTokenConverterPriceOracleUpdated)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "PriceOracleUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// VenusSingleTokenConverterSweepTokenIterator is returned from FilterSweepToken and is used to iterate over the raw logs and unpacked data for SweepToken events raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterSweepTokenIterator struct {
	Event *VenusSingleTokenConverterSweepToken // Event containing the contract specifics and raw log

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
func (it *VenusSingleTokenConverterSweepTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(VenusSingleTokenConverterSweepToken)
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
		it.Event = new(VenusSingleTokenConverterSweepToken)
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
func (it *VenusSingleTokenConverterSweepTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *VenusSingleTokenConverterSweepTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// VenusSingleTokenConverterSweepToken represents a SweepToken event raised by the VenusSingleTokenConverter contract.
type VenusSingleTokenConverterSweepToken struct {
	Token  common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSweepToken is a free log retrieval operation binding the contract event 0x6d25be279134f4ecaa4770aff0c3d916d9e7c5ef37b65ed95dbdba411f5d54d5.
//
// Solidity: event SweepToken(address indexed token, address indexed to, uint256 amount)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) FilterSweepToken(opts *bind.FilterOpts, token []common.Address, to []common.Address) (*VenusSingleTokenConverterSweepTokenIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.FilterLogs(opts, "SweepToken", tokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return &VenusSingleTokenConverterSweepTokenIterator{contract: _VenusSingleTokenConverter.contract, event: "SweepToken", logs: logs, sub: sub}, nil
}

// WatchSweepToken is a free log subscription operation binding the contract event 0x6d25be279134f4ecaa4770aff0c3d916d9e7c5ef37b65ed95dbdba411f5d54d5.
//
// Solidity: event SweepToken(address indexed token, address indexed to, uint256 amount)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) WatchSweepToken(opts *bind.WatchOpts, sink chan<- *VenusSingleTokenConverterSweepToken, token []common.Address, to []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _VenusSingleTokenConverter.contract.WatchLogs(opts, "SweepToken", tokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(VenusSingleTokenConverterSweepToken)
				if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "SweepToken", log); err != nil {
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

// ParseSweepToken is a log parse operation binding the contract event 0x6d25be279134f4ecaa4770aff0c3d916d9e7c5ef37b65ed95dbdba411f5d54d5.
//
// Solidity: event SweepToken(address indexed token, address indexed to, uint256 amount)
func (_VenusSingleTokenConverter *VenusSingleTokenConverterFilterer) ParseSweepToken(log types.Log) (*VenusSingleTokenConverterSweepToken, error) {
	event := new(VenusSingleTokenConverterSweepToken)
	if err := _VenusSingleTokenConverter.contract.UnpackLog(event, "SweepToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
