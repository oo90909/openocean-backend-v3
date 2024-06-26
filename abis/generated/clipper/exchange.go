// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package clipper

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

// ClipperCommonExchangeSignature is an auto generated low-level Go binding around an user-defined struct.
type ClipperCommonExchangeSignature struct {
	V uint8
	R [32]byte
	S [32]byte
}

// ClipperExchangeMetaData contains all meta data concerning the ClipperExchange contract.
var ClipperExchangeMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"theSigner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"theWrapper\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ClipperDataValidation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ClipperInvariant\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ClipperTradeHalted\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"withdrawer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"poolTokens\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"assetAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assetAmount\",\"type\":\"uint256\"}],\"name\":\"AssetWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"depositor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"poolTokens\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"nDays\",\"type\":\"uint256\"}],\"name\":\"Deposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"inAsset\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"outAsset\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"inAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"outAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"auxiliaryData\",\"type\":\"bytes\"}],\"name\":\"Swapped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newAddress\",\"type\":\"address\"}],\"name\":\"TriageAddressChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"withdrawer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"poolTokens\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fractionOfPool\",\"type\":\"uint256\"}],\"name\":\"Withdrawn\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DESIGNATED_SIGNER\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"WRAPPER_CONTRACT\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"addAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allTokensBalance\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burnToWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"theAddress\",\"type\":\"address\"}],\"name\":\"canUnlockDeposit\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"depositAmounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"nDays\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"poolTokens\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"}],\"name\":\"deposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"inputToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"inputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nDays\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"poolTokens\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"}],\"name\":\"depositSingleAsset\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getLastBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"isToken\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isTradeHalted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"lastBalances\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"resumeTrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"outputToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"inputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destinationAddress\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"auxiliaryData\",\"type\":\"bytes\"}],\"name\":\"sellEthForToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"inputToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"inputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destinationAddress\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"auxiliaryData\",\"type\":\"bytes\"}],\"name\":\"sellTokenForEth\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newTriage\",\"type\":\"address\"}],\"name\":\"setTriageRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stopTrade\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"inputToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"outputToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"inputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destinationAddress\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"auxiliaryData\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"}],\"name\":\"tokenAt\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"depositAmounts\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"nDays\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"poolTokens\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"}],\"name\":\"transmitAndDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"inputToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"inputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nDays\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"poolTokens\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"}],\"name\":\"transmitAndDepositSingleAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"inputToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"inputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destinationAddress\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"auxiliaryData\",\"type\":\"bytes\"}],\"name\":\"transmitAndSellTokenForEth\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"inputToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"outputToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"inputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"destinationAddress\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"auxiliaryData\",\"type\":\"bytes\"}],\"name\":\"transmitAndSwap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"triageRole\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unlockDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"poolTokens\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"vestingDeposits\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lockedUntil\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"poolTokenAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenHolder\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"poolTokenAmountToBurn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"assetAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"assetAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"goodUntil\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structClipperCommonExchange.Signature\",\"name\":\"theSignature\",\"type\":\"tuple\"}],\"name\":\"withdrawSingleAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// ClipperExchangeABI is the input ABI used to generate the binding from.
// Deprecated: Use ClipperExchangeMetaData.ABI instead.
var ClipperExchangeABI = ClipperExchangeMetaData.ABI

// ClipperExchange is an auto generated Go binding around an Ethereum contract.
type ClipperExchange struct {
	ClipperExchangeCaller     // Read-only binding to the contract
	ClipperExchangeTransactor // Write-only binding to the contract
	ClipperExchangeFilterer   // Log filterer for contract events
}

// ClipperExchangeCaller is an auto generated read-only Go binding around an Ethereum contract.
type ClipperExchangeCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClipperExchangeTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ClipperExchangeTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClipperExchangeFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ClipperExchangeFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClipperExchangeSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ClipperExchangeSession struct {
	Contract     *ClipperExchange  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ClipperExchangeCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ClipperExchangeCallerSession struct {
	Contract *ClipperExchangeCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// ClipperExchangeTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ClipperExchangeTransactorSession struct {
	Contract     *ClipperExchangeTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// ClipperExchangeRaw is an auto generated low-level Go binding around an Ethereum contract.
type ClipperExchangeRaw struct {
	Contract *ClipperExchange // Generic contract binding to access the raw methods on
}

// ClipperExchangeCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ClipperExchangeCallerRaw struct {
	Contract *ClipperExchangeCaller // Generic read-only contract binding to access the raw methods on
}

// ClipperExchangeTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ClipperExchangeTransactorRaw struct {
	Contract *ClipperExchangeTransactor // Generic write-only contract binding to access the raw methods on
}

// NewClipperExchange creates a new instance of ClipperExchange, bound to a specific deployed contract.
func NewClipperExchange(address common.Address, backend bind.ContractBackend) (*ClipperExchange, error) {
	contract, err := bindClipperExchange(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ClipperExchange{ClipperExchangeCaller: ClipperExchangeCaller{contract: contract}, ClipperExchangeTransactor: ClipperExchangeTransactor{contract: contract}, ClipperExchangeFilterer: ClipperExchangeFilterer{contract: contract}}, nil
}

// NewClipperExchangeCaller creates a new read-only instance of ClipperExchange, bound to a specific deployed contract.
func NewClipperExchangeCaller(address common.Address, caller bind.ContractCaller) (*ClipperExchangeCaller, error) {
	contract, err := bindClipperExchange(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeCaller{contract: contract}, nil
}

// NewClipperExchangeTransactor creates a new write-only instance of ClipperExchange, bound to a specific deployed contract.
func NewClipperExchangeTransactor(address common.Address, transactor bind.ContractTransactor) (*ClipperExchangeTransactor, error) {
	contract, err := bindClipperExchange(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeTransactor{contract: contract}, nil
}

// NewClipperExchangeFilterer creates a new log filterer instance of ClipperExchange, bound to a specific deployed contract.
func NewClipperExchangeFilterer(address common.Address, filterer bind.ContractFilterer) (*ClipperExchangeFilterer, error) {
	contract, err := bindClipperExchange(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeFilterer{contract: contract}, nil
}

// bindClipperExchange binds a generic wrapper to an already deployed contract.
func bindClipperExchange(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ClipperExchangeMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClipperExchange *ClipperExchangeRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClipperExchange.Contract.ClipperExchangeCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClipperExchange *ClipperExchangeRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClipperExchange.Contract.ClipperExchangeTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClipperExchange *ClipperExchangeRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClipperExchange.Contract.ClipperExchangeTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClipperExchange *ClipperExchangeCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClipperExchange.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClipperExchange *ClipperExchangeTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClipperExchange.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClipperExchange *ClipperExchangeTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClipperExchange.Contract.contract.Transact(opts, method, params...)
}

// DESIGNATEDSIGNER is a free data retrieval call binding the contract method 0x8dda8f3f.
//
// Solidity: function DESIGNATED_SIGNER() view returns(address)
func (_ClipperExchange *ClipperExchangeCaller) DESIGNATEDSIGNER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "DESIGNATED_SIGNER")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DESIGNATEDSIGNER is a free data retrieval call binding the contract method 0x8dda8f3f.
//
// Solidity: function DESIGNATED_SIGNER() view returns(address)
func (_ClipperExchange *ClipperExchangeSession) DESIGNATEDSIGNER() (common.Address, error) {
	return _ClipperExchange.Contract.DESIGNATEDSIGNER(&_ClipperExchange.CallOpts)
}

// DESIGNATEDSIGNER is a free data retrieval call binding the contract method 0x8dda8f3f.
//
// Solidity: function DESIGNATED_SIGNER() view returns(address)
func (_ClipperExchange *ClipperExchangeCallerSession) DESIGNATEDSIGNER() (common.Address, error) {
	return _ClipperExchange.Contract.DESIGNATEDSIGNER(&_ClipperExchange.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_ClipperExchange *ClipperExchangeCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_ClipperExchange *ClipperExchangeSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _ClipperExchange.Contract.DOMAINSEPARATOR(&_ClipperExchange.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_ClipperExchange *ClipperExchangeCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _ClipperExchange.Contract.DOMAINSEPARATOR(&_ClipperExchange.CallOpts)
}

// WRAPPERCONTRACT is a free data retrieval call binding the contract method 0x5aecdda5.
//
// Solidity: function WRAPPER_CONTRACT() view returns(address)
func (_ClipperExchange *ClipperExchangeCaller) WRAPPERCONTRACT(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "WRAPPER_CONTRACT")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WRAPPERCONTRACT is a free data retrieval call binding the contract method 0x5aecdda5.
//
// Solidity: function WRAPPER_CONTRACT() view returns(address)
func (_ClipperExchange *ClipperExchangeSession) WRAPPERCONTRACT() (common.Address, error) {
	return _ClipperExchange.Contract.WRAPPERCONTRACT(&_ClipperExchange.CallOpts)
}

// WRAPPERCONTRACT is a free data retrieval call binding the contract method 0x5aecdda5.
//
// Solidity: function WRAPPER_CONTRACT() view returns(address)
func (_ClipperExchange *ClipperExchangeCallerSession) WRAPPERCONTRACT() (common.Address, error) {
	return _ClipperExchange.Contract.WRAPPERCONTRACT(&_ClipperExchange.CallOpts)
}

// AllTokensBalance is a free data retrieval call binding the contract method 0x1dc6f5a5.
//
// Solidity: function allTokensBalance() view returns(uint256[], address[], uint256)
func (_ClipperExchange *ClipperExchangeCaller) AllTokensBalance(opts *bind.CallOpts) ([]*big.Int, []common.Address, *big.Int, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "allTokensBalance")

	if err != nil {
		return *new([]*big.Int), *new([]common.Address), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	out1 := *abi.ConvertType(out[1], new([]common.Address)).(*[]common.Address)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return out0, out1, out2, err

}

// AllTokensBalance is a free data retrieval call binding the contract method 0x1dc6f5a5.
//
// Solidity: function allTokensBalance() view returns(uint256[], address[], uint256)
func (_ClipperExchange *ClipperExchangeSession) AllTokensBalance() ([]*big.Int, []common.Address, *big.Int, error) {
	return _ClipperExchange.Contract.AllTokensBalance(&_ClipperExchange.CallOpts)
}

// AllTokensBalance is a free data retrieval call binding the contract method 0x1dc6f5a5.
//
// Solidity: function allTokensBalance() view returns(uint256[], address[], uint256)
func (_ClipperExchange *ClipperExchangeCallerSession) AllTokensBalance() ([]*big.Int, []common.Address, *big.Int, error) {
	return _ClipperExchange.Contract.AllTokensBalance(&_ClipperExchange.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_ClipperExchange *ClipperExchangeSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.Allowance(&_ClipperExchange.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.Allowance(&_ClipperExchange.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_ClipperExchange *ClipperExchangeSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.BalanceOf(&_ClipperExchange.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.BalanceOf(&_ClipperExchange.CallOpts, account)
}

// CanUnlockDeposit is a free data retrieval call binding the contract method 0xeb1c6453.
//
// Solidity: function canUnlockDeposit(address theAddress) view returns(bool)
func (_ClipperExchange *ClipperExchangeCaller) CanUnlockDeposit(opts *bind.CallOpts, theAddress common.Address) (bool, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "canUnlockDeposit", theAddress)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanUnlockDeposit is a free data retrieval call binding the contract method 0xeb1c6453.
//
// Solidity: function canUnlockDeposit(address theAddress) view returns(bool)
func (_ClipperExchange *ClipperExchangeSession) CanUnlockDeposit(theAddress common.Address) (bool, error) {
	return _ClipperExchange.Contract.CanUnlockDeposit(&_ClipperExchange.CallOpts, theAddress)
}

// CanUnlockDeposit is a free data retrieval call binding the contract method 0xeb1c6453.
//
// Solidity: function canUnlockDeposit(address theAddress) view returns(bool)
func (_ClipperExchange *ClipperExchangeCallerSession) CanUnlockDeposit(theAddress common.Address) (bool, error) {
	return _ClipperExchange.Contract.CanUnlockDeposit(&_ClipperExchange.CallOpts, theAddress)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ClipperExchange *ClipperExchangeCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ClipperExchange *ClipperExchangeSession) Decimals() (uint8, error) {
	return _ClipperExchange.Contract.Decimals(&_ClipperExchange.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_ClipperExchange *ClipperExchangeCallerSession) Decimals() (uint8, error) {
	return _ClipperExchange.Contract.Decimals(&_ClipperExchange.CallOpts)
}

// GetLastBalance is a free data retrieval call binding the contract method 0x34cb3d7f.
//
// Solidity: function getLastBalance(address token) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCaller) GetLastBalance(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "getLastBalance", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLastBalance is a free data retrieval call binding the contract method 0x34cb3d7f.
//
// Solidity: function getLastBalance(address token) view returns(uint256)
func (_ClipperExchange *ClipperExchangeSession) GetLastBalance(token common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.GetLastBalance(&_ClipperExchange.CallOpts, token)
}

// GetLastBalance is a free data retrieval call binding the contract method 0x34cb3d7f.
//
// Solidity: function getLastBalance(address token) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCallerSession) GetLastBalance(token common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.GetLastBalance(&_ClipperExchange.CallOpts, token)
}

// IsToken is a free data retrieval call binding the contract method 0x19f37361.
//
// Solidity: function isToken(address token) view returns(bool)
func (_ClipperExchange *ClipperExchangeCaller) IsToken(opts *bind.CallOpts, token common.Address) (bool, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "isToken", token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsToken is a free data retrieval call binding the contract method 0x19f37361.
//
// Solidity: function isToken(address token) view returns(bool)
func (_ClipperExchange *ClipperExchangeSession) IsToken(token common.Address) (bool, error) {
	return _ClipperExchange.Contract.IsToken(&_ClipperExchange.CallOpts, token)
}

// IsToken is a free data retrieval call binding the contract method 0x19f37361.
//
// Solidity: function isToken(address token) view returns(bool)
func (_ClipperExchange *ClipperExchangeCallerSession) IsToken(token common.Address) (bool, error) {
	return _ClipperExchange.Contract.IsToken(&_ClipperExchange.CallOpts, token)
}

// IsTradeHalted is a free data retrieval call binding the contract method 0x26d9b5b3.
//
// Solidity: function isTradeHalted() view returns(bool)
func (_ClipperExchange *ClipperExchangeCaller) IsTradeHalted(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "isTradeHalted")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTradeHalted is a free data retrieval call binding the contract method 0x26d9b5b3.
//
// Solidity: function isTradeHalted() view returns(bool)
func (_ClipperExchange *ClipperExchangeSession) IsTradeHalted() (bool, error) {
	return _ClipperExchange.Contract.IsTradeHalted(&_ClipperExchange.CallOpts)
}

// IsTradeHalted is a free data retrieval call binding the contract method 0x26d9b5b3.
//
// Solidity: function isTradeHalted() view returns(bool)
func (_ClipperExchange *ClipperExchangeCallerSession) IsTradeHalted() (bool, error) {
	return _ClipperExchange.Contract.IsTradeHalted(&_ClipperExchange.CallOpts)
}

// LastBalances is a free data retrieval call binding the contract method 0xecc7633d.
//
// Solidity: function lastBalances(address ) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCaller) LastBalances(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "lastBalances", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastBalances is a free data retrieval call binding the contract method 0xecc7633d.
//
// Solidity: function lastBalances(address ) view returns(uint256)
func (_ClipperExchange *ClipperExchangeSession) LastBalances(arg0 common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.LastBalances(&_ClipperExchange.CallOpts, arg0)
}

// LastBalances is a free data retrieval call binding the contract method 0xecc7633d.
//
// Solidity: function lastBalances(address ) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCallerSession) LastBalances(arg0 common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.LastBalances(&_ClipperExchange.CallOpts, arg0)
}

// NTokens is a free data retrieval call binding the contract method 0x1b6a8759.
//
// Solidity: function nTokens() view returns(uint256)
func (_ClipperExchange *ClipperExchangeCaller) NTokens(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "nTokens")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NTokens is a free data retrieval call binding the contract method 0x1b6a8759.
//
// Solidity: function nTokens() view returns(uint256)
func (_ClipperExchange *ClipperExchangeSession) NTokens() (*big.Int, error) {
	return _ClipperExchange.Contract.NTokens(&_ClipperExchange.CallOpts)
}

// NTokens is a free data retrieval call binding the contract method 0x1b6a8759.
//
// Solidity: function nTokens() view returns(uint256)
func (_ClipperExchange *ClipperExchangeCallerSession) NTokens() (*big.Int, error) {
	return _ClipperExchange.Contract.NTokens(&_ClipperExchange.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ClipperExchange *ClipperExchangeCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ClipperExchange *ClipperExchangeSession) Name() (string, error) {
	return _ClipperExchange.Contract.Name(&_ClipperExchange.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_ClipperExchange *ClipperExchangeCallerSession) Name() (string, error) {
	return _ClipperExchange.Contract.Name(&_ClipperExchange.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_ClipperExchange *ClipperExchangeSession) Nonces(owner common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.Nonces(&_ClipperExchange.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_ClipperExchange *ClipperExchangeCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _ClipperExchange.Contract.Nonces(&_ClipperExchange.CallOpts, owner)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClipperExchange *ClipperExchangeCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClipperExchange *ClipperExchangeSession) Owner() (common.Address, error) {
	return _ClipperExchange.Contract.Owner(&_ClipperExchange.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ClipperExchange *ClipperExchangeCallerSession) Owner() (common.Address, error) {
	return _ClipperExchange.Contract.Owner(&_ClipperExchange.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ClipperExchange *ClipperExchangeCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ClipperExchange *ClipperExchangeSession) Symbol() (string, error) {
	return _ClipperExchange.Contract.Symbol(&_ClipperExchange.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_ClipperExchange *ClipperExchangeCallerSession) Symbol() (string, error) {
	return _ClipperExchange.Contract.Symbol(&_ClipperExchange.CallOpts)
}

// TokenAt is a free data retrieval call binding the contract method 0x92a91a3a.
//
// Solidity: function tokenAt(uint256 i) view returns(address)
func (_ClipperExchange *ClipperExchangeCaller) TokenAt(opts *bind.CallOpts, i *big.Int) (common.Address, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "tokenAt", i)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenAt is a free data retrieval call binding the contract method 0x92a91a3a.
//
// Solidity: function tokenAt(uint256 i) view returns(address)
func (_ClipperExchange *ClipperExchangeSession) TokenAt(i *big.Int) (common.Address, error) {
	return _ClipperExchange.Contract.TokenAt(&_ClipperExchange.CallOpts, i)
}

// TokenAt is a free data retrieval call binding the contract method 0x92a91a3a.
//
// Solidity: function tokenAt(uint256 i) view returns(address)
func (_ClipperExchange *ClipperExchangeCallerSession) TokenAt(i *big.Int) (common.Address, error) {
	return _ClipperExchange.Contract.TokenAt(&_ClipperExchange.CallOpts, i)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ClipperExchange *ClipperExchangeCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ClipperExchange *ClipperExchangeSession) TotalSupply() (*big.Int, error) {
	return _ClipperExchange.Contract.TotalSupply(&_ClipperExchange.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_ClipperExchange *ClipperExchangeCallerSession) TotalSupply() (*big.Int, error) {
	return _ClipperExchange.Contract.TotalSupply(&_ClipperExchange.CallOpts)
}

// TriageRole is a free data retrieval call binding the contract method 0xda5014c5.
//
// Solidity: function triageRole() view returns(address)
func (_ClipperExchange *ClipperExchangeCaller) TriageRole(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "triageRole")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TriageRole is a free data retrieval call binding the contract method 0xda5014c5.
//
// Solidity: function triageRole() view returns(address)
func (_ClipperExchange *ClipperExchangeSession) TriageRole() (common.Address, error) {
	return _ClipperExchange.Contract.TriageRole(&_ClipperExchange.CallOpts)
}

// TriageRole is a free data retrieval call binding the contract method 0xda5014c5.
//
// Solidity: function triageRole() view returns(address)
func (_ClipperExchange *ClipperExchangeCallerSession) TriageRole() (common.Address, error) {
	return _ClipperExchange.Contract.TriageRole(&_ClipperExchange.CallOpts)
}

// VestingDeposits is a free data retrieval call binding the contract method 0xc325a549.
//
// Solidity: function vestingDeposits(address ) view returns(uint256 lockedUntil, uint256 poolTokenAmount)
func (_ClipperExchange *ClipperExchangeCaller) VestingDeposits(opts *bind.CallOpts, arg0 common.Address) (struct {
	LockedUntil     *big.Int
	PoolTokenAmount *big.Int
}, error) {
	var out []interface{}
	err := _ClipperExchange.contract.Call(opts, &out, "vestingDeposits", arg0)

	outstruct := new(struct {
		LockedUntil     *big.Int
		PoolTokenAmount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LockedUntil = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.PoolTokenAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// VestingDeposits is a free data retrieval call binding the contract method 0xc325a549.
//
// Solidity: function vestingDeposits(address ) view returns(uint256 lockedUntil, uint256 poolTokenAmount)
func (_ClipperExchange *ClipperExchangeSession) VestingDeposits(arg0 common.Address) (struct {
	LockedUntil     *big.Int
	PoolTokenAmount *big.Int
}, error) {
	return _ClipperExchange.Contract.VestingDeposits(&_ClipperExchange.CallOpts, arg0)
}

// VestingDeposits is a free data retrieval call binding the contract method 0xc325a549.
//
// Solidity: function vestingDeposits(address ) view returns(uint256 lockedUntil, uint256 poolTokenAmount)
func (_ClipperExchange *ClipperExchangeCallerSession) VestingDeposits(arg0 common.Address) (struct {
	LockedUntil     *big.Int
	PoolTokenAmount *big.Int
}, error) {
	return _ClipperExchange.Contract.VestingDeposits(&_ClipperExchange.CallOpts, arg0)
}

// AddAsset is a paid mutator transaction binding the contract method 0x298410e5.
//
// Solidity: function addAsset(address token) returns()
func (_ClipperExchange *ClipperExchangeTransactor) AddAsset(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "addAsset", token)
}

// AddAsset is a paid mutator transaction binding the contract method 0x298410e5.
//
// Solidity: function addAsset(address token) returns()
func (_ClipperExchange *ClipperExchangeSession) AddAsset(token common.Address) (*types.Transaction, error) {
	return _ClipperExchange.Contract.AddAsset(&_ClipperExchange.TransactOpts, token)
}

// AddAsset is a paid mutator transaction binding the contract method 0x298410e5.
//
// Solidity: function addAsset(address token) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) AddAsset(token common.Address) (*types.Transaction, error) {
	return _ClipperExchange.Contract.AddAsset(&_ClipperExchange.TransactOpts, token)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Approve(&_ClipperExchange.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Approve(&_ClipperExchange.TransactOpts, spender, amount)
}

// BurnToWithdraw is a paid mutator transaction binding the contract method 0x368dfc18.
//
// Solidity: function burnToWithdraw(uint256 amount) returns()
func (_ClipperExchange *ClipperExchangeTransactor) BurnToWithdraw(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "burnToWithdraw", amount)
}

// BurnToWithdraw is a paid mutator transaction binding the contract method 0x368dfc18.
//
// Solidity: function burnToWithdraw(uint256 amount) returns()
func (_ClipperExchange *ClipperExchangeSession) BurnToWithdraw(amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.BurnToWithdraw(&_ClipperExchange.TransactOpts, amount)
}

// BurnToWithdraw is a paid mutator transaction binding the contract method 0x368dfc18.
//
// Solidity: function burnToWithdraw(uint256 amount) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) BurnToWithdraw(amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.BurnToWithdraw(&_ClipperExchange.TransactOpts, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_ClipperExchange *ClipperExchangeSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.DecreaseAllowance(&_ClipperExchange.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.DecreaseAllowance(&_ClipperExchange.TransactOpts, spender, subtractedValue)
}

// Deposit is a paid mutator transaction binding the contract method 0x5250d730.
//
// Solidity: function deposit(address sender, uint256[] depositAmounts, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) payable returns()
func (_ClipperExchange *ClipperExchangeTransactor) Deposit(opts *bind.TransactOpts, sender common.Address, depositAmounts []*big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "deposit", sender, depositAmounts, nDays, poolTokens, goodUntil, theSignature)
}

// Deposit is a paid mutator transaction binding the contract method 0x5250d730.
//
// Solidity: function deposit(address sender, uint256[] depositAmounts, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) payable returns()
func (_ClipperExchange *ClipperExchangeSession) Deposit(sender common.Address, depositAmounts []*big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Deposit(&_ClipperExchange.TransactOpts, sender, depositAmounts, nDays, poolTokens, goodUntil, theSignature)
}

// Deposit is a paid mutator transaction binding the contract method 0x5250d730.
//
// Solidity: function deposit(address sender, uint256[] depositAmounts, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) payable returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) Deposit(sender common.Address, depositAmounts []*big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Deposit(&_ClipperExchange.TransactOpts, sender, depositAmounts, nDays, poolTokens, goodUntil, theSignature)
}

// DepositSingleAsset is a paid mutator transaction binding the contract method 0x87e08c25.
//
// Solidity: function depositSingleAsset(address sender, address inputToken, uint256 inputAmount, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) payable returns()
func (_ClipperExchange *ClipperExchangeTransactor) DepositSingleAsset(opts *bind.TransactOpts, sender common.Address, inputToken common.Address, inputAmount *big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "depositSingleAsset", sender, inputToken, inputAmount, nDays, poolTokens, goodUntil, theSignature)
}

// DepositSingleAsset is a paid mutator transaction binding the contract method 0x87e08c25.
//
// Solidity: function depositSingleAsset(address sender, address inputToken, uint256 inputAmount, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) payable returns()
func (_ClipperExchange *ClipperExchangeSession) DepositSingleAsset(sender common.Address, inputToken common.Address, inputAmount *big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.DepositSingleAsset(&_ClipperExchange.TransactOpts, sender, inputToken, inputAmount, nDays, poolTokens, goodUntil, theSignature)
}

// DepositSingleAsset is a paid mutator transaction binding the contract method 0x87e08c25.
//
// Solidity: function depositSingleAsset(address sender, address inputToken, uint256 inputAmount, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) payable returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) DepositSingleAsset(sender common.Address, inputToken common.Address, inputAmount *big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.DepositSingleAsset(&_ClipperExchange.TransactOpts, sender, inputToken, inputAmount, nDays, poolTokens, goodUntil, theSignature)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_ClipperExchange *ClipperExchangeSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.IncreaseAllowance(&_ClipperExchange.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.IncreaseAllowance(&_ClipperExchange.TransactOpts, spender, addedValue)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_ClipperExchange *ClipperExchangeTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_ClipperExchange *ClipperExchangeSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Permit(&_ClipperExchange.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Permit(&_ClipperExchange.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ClipperExchange *ClipperExchangeTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ClipperExchange *ClipperExchangeSession) RenounceOwnership() (*types.Transaction, error) {
	return _ClipperExchange.Contract.RenounceOwnership(&_ClipperExchange.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _ClipperExchange.Contract.RenounceOwnership(&_ClipperExchange.TransactOpts)
}

// ResumeTrade is a paid mutator transaction binding the contract method 0x2e7e1bd3.
//
// Solidity: function resumeTrade() returns()
func (_ClipperExchange *ClipperExchangeTransactor) ResumeTrade(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "resumeTrade")
}

// ResumeTrade is a paid mutator transaction binding the contract method 0x2e7e1bd3.
//
// Solidity: function resumeTrade() returns()
func (_ClipperExchange *ClipperExchangeSession) ResumeTrade() (*types.Transaction, error) {
	return _ClipperExchange.Contract.ResumeTrade(&_ClipperExchange.TransactOpts)
}

// ResumeTrade is a paid mutator transaction binding the contract method 0x2e7e1bd3.
//
// Solidity: function resumeTrade() returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) ResumeTrade() (*types.Transaction, error) {
	return _ClipperExchange.Contract.ResumeTrade(&_ClipperExchange.TransactOpts)
}

// SellEthForToken is a paid mutator transaction binding the contract method 0x27a9b424.
//
// Solidity: function sellEthForToken(address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) payable returns()
func (_ClipperExchange *ClipperExchangeTransactor) SellEthForToken(opts *bind.TransactOpts, outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "sellEthForToken", outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// SellEthForToken is a paid mutator transaction binding the contract method 0x27a9b424.
//
// Solidity: function sellEthForToken(address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) payable returns()
func (_ClipperExchange *ClipperExchangeSession) SellEthForToken(outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.SellEthForToken(&_ClipperExchange.TransactOpts, outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// SellEthForToken is a paid mutator transaction binding the contract method 0x27a9b424.
//
// Solidity: function sellEthForToken(address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) payable returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) SellEthForToken(outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.SellEthForToken(&_ClipperExchange.TransactOpts, outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// SellTokenForEth is a paid mutator transaction binding the contract method 0x4cb6864c.
//
// Solidity: function sellTokenForEth(address inputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeTransactor) SellTokenForEth(opts *bind.TransactOpts, inputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "sellTokenForEth", inputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// SellTokenForEth is a paid mutator transaction binding the contract method 0x4cb6864c.
//
// Solidity: function sellTokenForEth(address inputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeSession) SellTokenForEth(inputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.SellTokenForEth(&_ClipperExchange.TransactOpts, inputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// SellTokenForEth is a paid mutator transaction binding the contract method 0x4cb6864c.
//
// Solidity: function sellTokenForEth(address inputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) SellTokenForEth(inputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.SellTokenForEth(&_ClipperExchange.TransactOpts, inputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// SetTriageRole is a paid mutator transaction binding the contract method 0xceaf4339.
//
// Solidity: function setTriageRole(address newTriage) returns()
func (_ClipperExchange *ClipperExchangeTransactor) SetTriageRole(opts *bind.TransactOpts, newTriage common.Address) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "setTriageRole", newTriage)
}

// SetTriageRole is a paid mutator transaction binding the contract method 0xceaf4339.
//
// Solidity: function setTriageRole(address newTriage) returns()
func (_ClipperExchange *ClipperExchangeSession) SetTriageRole(newTriage common.Address) (*types.Transaction, error) {
	return _ClipperExchange.Contract.SetTriageRole(&_ClipperExchange.TransactOpts, newTriage)
}

// SetTriageRole is a paid mutator transaction binding the contract method 0xceaf4339.
//
// Solidity: function setTriageRole(address newTriage) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) SetTriageRole(newTriage common.Address) (*types.Transaction, error) {
	return _ClipperExchange.Contract.SetTriageRole(&_ClipperExchange.TransactOpts, newTriage)
}

// StopTrade is a paid mutator transaction binding the contract method 0x8baeefce.
//
// Solidity: function stopTrade() returns()
func (_ClipperExchange *ClipperExchangeTransactor) StopTrade(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "stopTrade")
}

// StopTrade is a paid mutator transaction binding the contract method 0x8baeefce.
//
// Solidity: function stopTrade() returns()
func (_ClipperExchange *ClipperExchangeSession) StopTrade() (*types.Transaction, error) {
	return _ClipperExchange.Contract.StopTrade(&_ClipperExchange.TransactOpts)
}

// StopTrade is a paid mutator transaction binding the contract method 0x8baeefce.
//
// Solidity: function stopTrade() returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) StopTrade() (*types.Transaction, error) {
	return _ClipperExchange.Contract.StopTrade(&_ClipperExchange.TransactOpts)
}

// Swap is a paid mutator transaction binding the contract method 0x2b651a6c.
//
// Solidity: function swap(address inputToken, address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeTransactor) Swap(opts *bind.TransactOpts, inputToken common.Address, outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "swap", inputToken, outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// Swap is a paid mutator transaction binding the contract method 0x2b651a6c.
//
// Solidity: function swap(address inputToken, address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeSession) Swap(inputToken common.Address, outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Swap(&_ClipperExchange.TransactOpts, inputToken, outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// Swap is a paid mutator transaction binding the contract method 0x2b651a6c.
//
// Solidity: function swap(address inputToken, address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) Swap(inputToken common.Address, outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Swap(&_ClipperExchange.TransactOpts, inputToken, outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Transfer(&_ClipperExchange.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.Transfer(&_ClipperExchange.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransferFrom(&_ClipperExchange.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_ClipperExchange *ClipperExchangeTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransferFrom(&_ClipperExchange.TransactOpts, from, to, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ClipperExchange *ClipperExchangeTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ClipperExchange *ClipperExchangeSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransferOwnership(&_ClipperExchange.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransferOwnership(&_ClipperExchange.TransactOpts, newOwner)
}

// TransmitAndDeposit is a paid mutator transaction binding the contract method 0x29d0c8fc.
//
// Solidity: function transmitAndDeposit(uint256[] depositAmounts, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeTransactor) TransmitAndDeposit(opts *bind.TransactOpts, depositAmounts []*big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "transmitAndDeposit", depositAmounts, nDays, poolTokens, goodUntil, theSignature)
}

// TransmitAndDeposit is a paid mutator transaction binding the contract method 0x29d0c8fc.
//
// Solidity: function transmitAndDeposit(uint256[] depositAmounts, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeSession) TransmitAndDeposit(depositAmounts []*big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransmitAndDeposit(&_ClipperExchange.TransactOpts, depositAmounts, nDays, poolTokens, goodUntil, theSignature)
}

// TransmitAndDeposit is a paid mutator transaction binding the contract method 0x29d0c8fc.
//
// Solidity: function transmitAndDeposit(uint256[] depositAmounts, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) TransmitAndDeposit(depositAmounts []*big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransmitAndDeposit(&_ClipperExchange.TransactOpts, depositAmounts, nDays, poolTokens, goodUntil, theSignature)
}

// TransmitAndDepositSingleAsset is a paid mutator transaction binding the contract method 0xc0d5ebfd.
//
// Solidity: function transmitAndDepositSingleAsset(address inputToken, uint256 inputAmount, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeTransactor) TransmitAndDepositSingleAsset(opts *bind.TransactOpts, inputToken common.Address, inputAmount *big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "transmitAndDepositSingleAsset", inputToken, inputAmount, nDays, poolTokens, goodUntil, theSignature)
}

// TransmitAndDepositSingleAsset is a paid mutator transaction binding the contract method 0xc0d5ebfd.
//
// Solidity: function transmitAndDepositSingleAsset(address inputToken, uint256 inputAmount, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeSession) TransmitAndDepositSingleAsset(inputToken common.Address, inputAmount *big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransmitAndDepositSingleAsset(&_ClipperExchange.TransactOpts, inputToken, inputAmount, nDays, poolTokens, goodUntil, theSignature)
}

// TransmitAndDepositSingleAsset is a paid mutator transaction binding the contract method 0xc0d5ebfd.
//
// Solidity: function transmitAndDepositSingleAsset(address inputToken, uint256 inputAmount, uint256 nDays, uint256 poolTokens, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) TransmitAndDepositSingleAsset(inputToken common.Address, inputAmount *big.Int, nDays *big.Int, poolTokens *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransmitAndDepositSingleAsset(&_ClipperExchange.TransactOpts, inputToken, inputAmount, nDays, poolTokens, goodUntil, theSignature)
}

// TransmitAndSellTokenForEth is a paid mutator transaction binding the contract method 0xc72da66a.
//
// Solidity: function transmitAndSellTokenForEth(address inputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeTransactor) TransmitAndSellTokenForEth(opts *bind.TransactOpts, inputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "transmitAndSellTokenForEth", inputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// TransmitAndSellTokenForEth is a paid mutator transaction binding the contract method 0xc72da66a.
//
// Solidity: function transmitAndSellTokenForEth(address inputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeSession) TransmitAndSellTokenForEth(inputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransmitAndSellTokenForEth(&_ClipperExchange.TransactOpts, inputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// TransmitAndSellTokenForEth is a paid mutator transaction binding the contract method 0xc72da66a.
//
// Solidity: function transmitAndSellTokenForEth(address inputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) TransmitAndSellTokenForEth(inputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransmitAndSellTokenForEth(&_ClipperExchange.TransactOpts, inputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// TransmitAndSwap is a paid mutator transaction binding the contract method 0x3b26e4eb.
//
// Solidity: function transmitAndSwap(address inputToken, address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeTransactor) TransmitAndSwap(opts *bind.TransactOpts, inputToken common.Address, outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "transmitAndSwap", inputToken, outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// TransmitAndSwap is a paid mutator transaction binding the contract method 0x3b26e4eb.
//
// Solidity: function transmitAndSwap(address inputToken, address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeSession) TransmitAndSwap(inputToken common.Address, outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransmitAndSwap(&_ClipperExchange.TransactOpts, inputToken, outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// TransmitAndSwap is a paid mutator transaction binding the contract method 0x3b26e4eb.
//
// Solidity: function transmitAndSwap(address inputToken, address outputToken, uint256 inputAmount, uint256 outputAmount, uint256 goodUntil, address destinationAddress, (uint8,bytes32,bytes32) theSignature, bytes auxiliaryData) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) TransmitAndSwap(inputToken common.Address, outputToken common.Address, inputAmount *big.Int, outputAmount *big.Int, goodUntil *big.Int, destinationAddress common.Address, theSignature ClipperCommonExchangeSignature, auxiliaryData []byte) (*types.Transaction, error) {
	return _ClipperExchange.Contract.TransmitAndSwap(&_ClipperExchange.TransactOpts, inputToken, outputToken, inputAmount, outputAmount, goodUntil, destinationAddress, theSignature, auxiliaryData)
}

// UnlockDeposit is a paid mutator transaction binding the contract method 0x377a368c.
//
// Solidity: function unlockDeposit() returns(uint256 poolTokens)
func (_ClipperExchange *ClipperExchangeTransactor) UnlockDeposit(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "unlockDeposit")
}

// UnlockDeposit is a paid mutator transaction binding the contract method 0x377a368c.
//
// Solidity: function unlockDeposit() returns(uint256 poolTokens)
func (_ClipperExchange *ClipperExchangeSession) UnlockDeposit() (*types.Transaction, error) {
	return _ClipperExchange.Contract.UnlockDeposit(&_ClipperExchange.TransactOpts)
}

// UnlockDeposit is a paid mutator transaction binding the contract method 0x377a368c.
//
// Solidity: function unlockDeposit() returns(uint256 poolTokens)
func (_ClipperExchange *ClipperExchangeTransactorSession) UnlockDeposit() (*types.Transaction, error) {
	return _ClipperExchange.Contract.UnlockDeposit(&_ClipperExchange.TransactOpts)
}

// WithdrawSingleAsset is a paid mutator transaction binding the contract method 0x62fb4e01.
//
// Solidity: function withdrawSingleAsset(address tokenHolder, uint256 poolTokenAmountToBurn, address assetAddress, uint256 assetAmount, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeTransactor) WithdrawSingleAsset(opts *bind.TransactOpts, tokenHolder common.Address, poolTokenAmountToBurn *big.Int, assetAddress common.Address, assetAmount *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.contract.Transact(opts, "withdrawSingleAsset", tokenHolder, poolTokenAmountToBurn, assetAddress, assetAmount, goodUntil, theSignature)
}

// WithdrawSingleAsset is a paid mutator transaction binding the contract method 0x62fb4e01.
//
// Solidity: function withdrawSingleAsset(address tokenHolder, uint256 poolTokenAmountToBurn, address assetAddress, uint256 assetAmount, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeSession) WithdrawSingleAsset(tokenHolder common.Address, poolTokenAmountToBurn *big.Int, assetAddress common.Address, assetAmount *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.WithdrawSingleAsset(&_ClipperExchange.TransactOpts, tokenHolder, poolTokenAmountToBurn, assetAddress, assetAmount, goodUntil, theSignature)
}

// WithdrawSingleAsset is a paid mutator transaction binding the contract method 0x62fb4e01.
//
// Solidity: function withdrawSingleAsset(address tokenHolder, uint256 poolTokenAmountToBurn, address assetAddress, uint256 assetAmount, uint256 goodUntil, (uint8,bytes32,bytes32) theSignature) returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) WithdrawSingleAsset(tokenHolder common.Address, poolTokenAmountToBurn *big.Int, assetAddress common.Address, assetAmount *big.Int, goodUntil *big.Int, theSignature ClipperCommonExchangeSignature) (*types.Transaction, error) {
	return _ClipperExchange.Contract.WithdrawSingleAsset(&_ClipperExchange.TransactOpts, tokenHolder, poolTokenAmountToBurn, assetAddress, assetAmount, goodUntil, theSignature)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_ClipperExchange *ClipperExchangeTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClipperExchange.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_ClipperExchange *ClipperExchangeSession) Receive() (*types.Transaction, error) {
	return _ClipperExchange.Contract.Receive(&_ClipperExchange.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_ClipperExchange *ClipperExchangeTransactorSession) Receive() (*types.Transaction, error) {
	return _ClipperExchange.Contract.Receive(&_ClipperExchange.TransactOpts)
}

// ClipperExchangeApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the ClipperExchange contract.
type ClipperExchangeApprovalIterator struct {
	Event *ClipperExchangeApproval // Event containing the contract specifics and raw log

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
func (it *ClipperExchangeApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClipperExchangeApproval)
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
		it.Event = new(ClipperExchangeApproval)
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
func (it *ClipperExchangeApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClipperExchangeApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClipperExchangeApproval represents a Approval event raised by the ClipperExchange contract.
type ClipperExchangeApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_ClipperExchange *ClipperExchangeFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*ClipperExchangeApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _ClipperExchange.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeApprovalIterator{contract: _ClipperExchange.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_ClipperExchange *ClipperExchangeFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *ClipperExchangeApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _ClipperExchange.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClipperExchangeApproval)
				if err := _ClipperExchange.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_ClipperExchange *ClipperExchangeFilterer) ParseApproval(log types.Log) (*ClipperExchangeApproval, error) {
	event := new(ClipperExchangeApproval)
	if err := _ClipperExchange.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClipperExchangeAssetWithdrawnIterator is returned from FilterAssetWithdrawn and is used to iterate over the raw logs and unpacked data for AssetWithdrawn events raised by the ClipperExchange contract.
type ClipperExchangeAssetWithdrawnIterator struct {
	Event *ClipperExchangeAssetWithdrawn // Event containing the contract specifics and raw log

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
func (it *ClipperExchangeAssetWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClipperExchangeAssetWithdrawn)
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
		it.Event = new(ClipperExchangeAssetWithdrawn)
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
func (it *ClipperExchangeAssetWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClipperExchangeAssetWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClipperExchangeAssetWithdrawn represents a AssetWithdrawn event raised by the ClipperExchange contract.
type ClipperExchangeAssetWithdrawn struct {
	Withdrawer   common.Address
	PoolTokens   *big.Int
	AssetAddress common.Address
	AssetAmount  *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAssetWithdrawn is a free log retrieval operation binding the contract event 0x41e79959bad1d45680578f8a544fb5af76d72b04090e65a51b4d0eaab959a9ab.
//
// Solidity: event AssetWithdrawn(address indexed withdrawer, uint256 poolTokens, address indexed assetAddress, uint256 assetAmount)
func (_ClipperExchange *ClipperExchangeFilterer) FilterAssetWithdrawn(opts *bind.FilterOpts, withdrawer []common.Address, assetAddress []common.Address) (*ClipperExchangeAssetWithdrawnIterator, error) {

	var withdrawerRule []interface{}
	for _, withdrawerItem := range withdrawer {
		withdrawerRule = append(withdrawerRule, withdrawerItem)
	}

	var assetAddressRule []interface{}
	for _, assetAddressItem := range assetAddress {
		assetAddressRule = append(assetAddressRule, assetAddressItem)
	}

	logs, sub, err := _ClipperExchange.contract.FilterLogs(opts, "AssetWithdrawn", withdrawerRule, assetAddressRule)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeAssetWithdrawnIterator{contract: _ClipperExchange.contract, event: "AssetWithdrawn", logs: logs, sub: sub}, nil
}

// WatchAssetWithdrawn is a free log subscription operation binding the contract event 0x41e79959bad1d45680578f8a544fb5af76d72b04090e65a51b4d0eaab959a9ab.
//
// Solidity: event AssetWithdrawn(address indexed withdrawer, uint256 poolTokens, address indexed assetAddress, uint256 assetAmount)
func (_ClipperExchange *ClipperExchangeFilterer) WatchAssetWithdrawn(opts *bind.WatchOpts, sink chan<- *ClipperExchangeAssetWithdrawn, withdrawer []common.Address, assetAddress []common.Address) (event.Subscription, error) {

	var withdrawerRule []interface{}
	for _, withdrawerItem := range withdrawer {
		withdrawerRule = append(withdrawerRule, withdrawerItem)
	}

	var assetAddressRule []interface{}
	for _, assetAddressItem := range assetAddress {
		assetAddressRule = append(assetAddressRule, assetAddressItem)
	}

	logs, sub, err := _ClipperExchange.contract.WatchLogs(opts, "AssetWithdrawn", withdrawerRule, assetAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClipperExchangeAssetWithdrawn)
				if err := _ClipperExchange.contract.UnpackLog(event, "AssetWithdrawn", log); err != nil {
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

// ParseAssetWithdrawn is a log parse operation binding the contract event 0x41e79959bad1d45680578f8a544fb5af76d72b04090e65a51b4d0eaab959a9ab.
//
// Solidity: event AssetWithdrawn(address indexed withdrawer, uint256 poolTokens, address indexed assetAddress, uint256 assetAmount)
func (_ClipperExchange *ClipperExchangeFilterer) ParseAssetWithdrawn(log types.Log) (*ClipperExchangeAssetWithdrawn, error) {
	event := new(ClipperExchangeAssetWithdrawn)
	if err := _ClipperExchange.contract.UnpackLog(event, "AssetWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClipperExchangeDepositedIterator is returned from FilterDeposited and is used to iterate over the raw logs and unpacked data for Deposited events raised by the ClipperExchange contract.
type ClipperExchangeDepositedIterator struct {
	Event *ClipperExchangeDeposited // Event containing the contract specifics and raw log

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
func (it *ClipperExchangeDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClipperExchangeDeposited)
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
		it.Event = new(ClipperExchangeDeposited)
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
func (it *ClipperExchangeDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClipperExchangeDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClipperExchangeDeposited represents a Deposited event raised by the ClipperExchange contract.
type ClipperExchangeDeposited struct {
	Depositor  common.Address
	PoolTokens *big.Int
	NDays      *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDeposited is a free log retrieval operation binding the contract event 0x73a19dd210f1a7f902193214c0ee91dd35ee5b4d920cba8d519eca65a7b488ca.
//
// Solidity: event Deposited(address indexed depositor, uint256 poolTokens, uint256 nDays)
func (_ClipperExchange *ClipperExchangeFilterer) FilterDeposited(opts *bind.FilterOpts, depositor []common.Address) (*ClipperExchangeDepositedIterator, error) {

	var depositorRule []interface{}
	for _, depositorItem := range depositor {
		depositorRule = append(depositorRule, depositorItem)
	}

	logs, sub, err := _ClipperExchange.contract.FilterLogs(opts, "Deposited", depositorRule)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeDepositedIterator{contract: _ClipperExchange.contract, event: "Deposited", logs: logs, sub: sub}, nil
}

// WatchDeposited is a free log subscription operation binding the contract event 0x73a19dd210f1a7f902193214c0ee91dd35ee5b4d920cba8d519eca65a7b488ca.
//
// Solidity: event Deposited(address indexed depositor, uint256 poolTokens, uint256 nDays)
func (_ClipperExchange *ClipperExchangeFilterer) WatchDeposited(opts *bind.WatchOpts, sink chan<- *ClipperExchangeDeposited, depositor []common.Address) (event.Subscription, error) {

	var depositorRule []interface{}
	for _, depositorItem := range depositor {
		depositorRule = append(depositorRule, depositorItem)
	}

	logs, sub, err := _ClipperExchange.contract.WatchLogs(opts, "Deposited", depositorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClipperExchangeDeposited)
				if err := _ClipperExchange.contract.UnpackLog(event, "Deposited", log); err != nil {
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

// ParseDeposited is a log parse operation binding the contract event 0x73a19dd210f1a7f902193214c0ee91dd35ee5b4d920cba8d519eca65a7b488ca.
//
// Solidity: event Deposited(address indexed depositor, uint256 poolTokens, uint256 nDays)
func (_ClipperExchange *ClipperExchangeFilterer) ParseDeposited(log types.Log) (*ClipperExchangeDeposited, error) {
	event := new(ClipperExchangeDeposited)
	if err := _ClipperExchange.contract.UnpackLog(event, "Deposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClipperExchangeOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the ClipperExchange contract.
type ClipperExchangeOwnershipTransferredIterator struct {
	Event *ClipperExchangeOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *ClipperExchangeOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClipperExchangeOwnershipTransferred)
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
		it.Event = new(ClipperExchangeOwnershipTransferred)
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
func (it *ClipperExchangeOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClipperExchangeOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClipperExchangeOwnershipTransferred represents a OwnershipTransferred event raised by the ClipperExchange contract.
type ClipperExchangeOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ClipperExchange *ClipperExchangeFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ClipperExchangeOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ClipperExchange.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeOwnershipTransferredIterator{contract: _ClipperExchange.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ClipperExchange *ClipperExchangeFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *ClipperExchangeOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ClipperExchange.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClipperExchangeOwnershipTransferred)
				if err := _ClipperExchange.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_ClipperExchange *ClipperExchangeFilterer) ParseOwnershipTransferred(log types.Log) (*ClipperExchangeOwnershipTransferred, error) {
	event := new(ClipperExchangeOwnershipTransferred)
	if err := _ClipperExchange.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClipperExchangeSwappedIterator is returned from FilterSwapped and is used to iterate over the raw logs and unpacked data for Swapped events raised by the ClipperExchange contract.
type ClipperExchangeSwappedIterator struct {
	Event *ClipperExchangeSwapped // Event containing the contract specifics and raw log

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
func (it *ClipperExchangeSwappedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClipperExchangeSwapped)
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
		it.Event = new(ClipperExchangeSwapped)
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
func (it *ClipperExchangeSwappedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClipperExchangeSwappedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClipperExchangeSwapped represents a Swapped event raised by the ClipperExchange contract.
type ClipperExchangeSwapped struct {
	InAsset       common.Address
	OutAsset      common.Address
	Recipient     common.Address
	InAmount      *big.Int
	OutAmount     *big.Int
	AuxiliaryData []byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSwapped is a free log retrieval operation binding the contract event 0x4be05c8d54f5e056ab2cfa033e9f582057001268c3e28561bb999d35d2c8f2c8.
//
// Solidity: event Swapped(address indexed inAsset, address indexed outAsset, address indexed recipient, uint256 inAmount, uint256 outAmount, bytes auxiliaryData)
func (_ClipperExchange *ClipperExchangeFilterer) FilterSwapped(opts *bind.FilterOpts, inAsset []common.Address, outAsset []common.Address, recipient []common.Address) (*ClipperExchangeSwappedIterator, error) {

	var inAssetRule []interface{}
	for _, inAssetItem := range inAsset {
		inAssetRule = append(inAssetRule, inAssetItem)
	}
	var outAssetRule []interface{}
	for _, outAssetItem := range outAsset {
		outAssetRule = append(outAssetRule, outAssetItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _ClipperExchange.contract.FilterLogs(opts, "Swapped", inAssetRule, outAssetRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeSwappedIterator{contract: _ClipperExchange.contract, event: "Swapped", logs: logs, sub: sub}, nil
}

// WatchSwapped is a free log subscription operation binding the contract event 0x4be05c8d54f5e056ab2cfa033e9f582057001268c3e28561bb999d35d2c8f2c8.
//
// Solidity: event Swapped(address indexed inAsset, address indexed outAsset, address indexed recipient, uint256 inAmount, uint256 outAmount, bytes auxiliaryData)
func (_ClipperExchange *ClipperExchangeFilterer) WatchSwapped(opts *bind.WatchOpts, sink chan<- *ClipperExchangeSwapped, inAsset []common.Address, outAsset []common.Address, recipient []common.Address) (event.Subscription, error) {

	var inAssetRule []interface{}
	for _, inAssetItem := range inAsset {
		inAssetRule = append(inAssetRule, inAssetItem)
	}
	var outAssetRule []interface{}
	for _, outAssetItem := range outAsset {
		outAssetRule = append(outAssetRule, outAssetItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _ClipperExchange.contract.WatchLogs(opts, "Swapped", inAssetRule, outAssetRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClipperExchangeSwapped)
				if err := _ClipperExchange.contract.UnpackLog(event, "Swapped", log); err != nil {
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

// ParseSwapped is a log parse operation binding the contract event 0x4be05c8d54f5e056ab2cfa033e9f582057001268c3e28561bb999d35d2c8f2c8.
//
// Solidity: event Swapped(address indexed inAsset, address indexed outAsset, address indexed recipient, uint256 inAmount, uint256 outAmount, bytes auxiliaryData)
func (_ClipperExchange *ClipperExchangeFilterer) ParseSwapped(log types.Log) (*ClipperExchangeSwapped, error) {
	event := new(ClipperExchangeSwapped)
	if err := _ClipperExchange.contract.UnpackLog(event, "Swapped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClipperExchangeTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the ClipperExchange contract.
type ClipperExchangeTransferIterator struct {
	Event *ClipperExchangeTransfer // Event containing the contract specifics and raw log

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
func (it *ClipperExchangeTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClipperExchangeTransfer)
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
		it.Event = new(ClipperExchangeTransfer)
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
func (it *ClipperExchangeTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClipperExchangeTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClipperExchangeTransfer represents a Transfer event raised by the ClipperExchange contract.
type ClipperExchangeTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_ClipperExchange *ClipperExchangeFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*ClipperExchangeTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _ClipperExchange.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeTransferIterator{contract: _ClipperExchange.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_ClipperExchange *ClipperExchangeFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *ClipperExchangeTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _ClipperExchange.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClipperExchangeTransfer)
				if err := _ClipperExchange.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_ClipperExchange *ClipperExchangeFilterer) ParseTransfer(log types.Log) (*ClipperExchangeTransfer, error) {
	event := new(ClipperExchangeTransfer)
	if err := _ClipperExchange.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClipperExchangeTriageAddressChangedIterator is returned from FilterTriageAddressChanged and is used to iterate over the raw logs and unpacked data for TriageAddressChanged events raised by the ClipperExchange contract.
type ClipperExchangeTriageAddressChangedIterator struct {
	Event *ClipperExchangeTriageAddressChanged // Event containing the contract specifics and raw log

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
func (it *ClipperExchangeTriageAddressChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClipperExchangeTriageAddressChanged)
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
		it.Event = new(ClipperExchangeTriageAddressChanged)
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
func (it *ClipperExchangeTriageAddressChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClipperExchangeTriageAddressChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClipperExchangeTriageAddressChanged represents a TriageAddressChanged event raised by the ClipperExchange contract.
type ClipperExchangeTriageAddressChanged struct {
	NewAddress common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterTriageAddressChanged is a free log retrieval operation binding the contract event 0x7fb818801719b0f482b3e69a97fd8c5a1bddd186808ae2a83bdf1dac62c550ec.
//
// Solidity: event TriageAddressChanged(address indexed newAddress)
func (_ClipperExchange *ClipperExchangeFilterer) FilterTriageAddressChanged(opts *bind.FilterOpts, newAddress []common.Address) (*ClipperExchangeTriageAddressChangedIterator, error) {

	var newAddressRule []interface{}
	for _, newAddressItem := range newAddress {
		newAddressRule = append(newAddressRule, newAddressItem)
	}

	logs, sub, err := _ClipperExchange.contract.FilterLogs(opts, "TriageAddressChanged", newAddressRule)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeTriageAddressChangedIterator{contract: _ClipperExchange.contract, event: "TriageAddressChanged", logs: logs, sub: sub}, nil
}

// WatchTriageAddressChanged is a free log subscription operation binding the contract event 0x7fb818801719b0f482b3e69a97fd8c5a1bddd186808ae2a83bdf1dac62c550ec.
//
// Solidity: event TriageAddressChanged(address indexed newAddress)
func (_ClipperExchange *ClipperExchangeFilterer) WatchTriageAddressChanged(opts *bind.WatchOpts, sink chan<- *ClipperExchangeTriageAddressChanged, newAddress []common.Address) (event.Subscription, error) {

	var newAddressRule []interface{}
	for _, newAddressItem := range newAddress {
		newAddressRule = append(newAddressRule, newAddressItem)
	}

	logs, sub, err := _ClipperExchange.contract.WatchLogs(opts, "TriageAddressChanged", newAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClipperExchangeTriageAddressChanged)
				if err := _ClipperExchange.contract.UnpackLog(event, "TriageAddressChanged", log); err != nil {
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

// ParseTriageAddressChanged is a log parse operation binding the contract event 0x7fb818801719b0f482b3e69a97fd8c5a1bddd186808ae2a83bdf1dac62c550ec.
//
// Solidity: event TriageAddressChanged(address indexed newAddress)
func (_ClipperExchange *ClipperExchangeFilterer) ParseTriageAddressChanged(log types.Log) (*ClipperExchangeTriageAddressChanged, error) {
	event := new(ClipperExchangeTriageAddressChanged)
	if err := _ClipperExchange.contract.UnpackLog(event, "TriageAddressChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClipperExchangeWithdrawnIterator is returned from FilterWithdrawn and is used to iterate over the raw logs and unpacked data for Withdrawn events raised by the ClipperExchange contract.
type ClipperExchangeWithdrawnIterator struct {
	Event *ClipperExchangeWithdrawn // Event containing the contract specifics and raw log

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
func (it *ClipperExchangeWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClipperExchangeWithdrawn)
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
		it.Event = new(ClipperExchangeWithdrawn)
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
func (it *ClipperExchangeWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClipperExchangeWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClipperExchangeWithdrawn represents a Withdrawn event raised by the ClipperExchange contract.
type ClipperExchangeWithdrawn struct {
	Withdrawer     common.Address
	PoolTokens     *big.Int
	FractionOfPool *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterWithdrawn is a free log retrieval operation binding the contract event 0x92ccf450a286a957af52509bc1c9939d1a6a481783e142e41e2499f0bb66ebc6.
//
// Solidity: event Withdrawn(address indexed withdrawer, uint256 poolTokens, uint256 fractionOfPool)
func (_ClipperExchange *ClipperExchangeFilterer) FilterWithdrawn(opts *bind.FilterOpts, withdrawer []common.Address) (*ClipperExchangeWithdrawnIterator, error) {

	var withdrawerRule []interface{}
	for _, withdrawerItem := range withdrawer {
		withdrawerRule = append(withdrawerRule, withdrawerItem)
	}

	logs, sub, err := _ClipperExchange.contract.FilterLogs(opts, "Withdrawn", withdrawerRule)
	if err != nil {
		return nil, err
	}
	return &ClipperExchangeWithdrawnIterator{contract: _ClipperExchange.contract, event: "Withdrawn", logs: logs, sub: sub}, nil
}

// WatchWithdrawn is a free log subscription operation binding the contract event 0x92ccf450a286a957af52509bc1c9939d1a6a481783e142e41e2499f0bb66ebc6.
//
// Solidity: event Withdrawn(address indexed withdrawer, uint256 poolTokens, uint256 fractionOfPool)
func (_ClipperExchange *ClipperExchangeFilterer) WatchWithdrawn(opts *bind.WatchOpts, sink chan<- *ClipperExchangeWithdrawn, withdrawer []common.Address) (event.Subscription, error) {

	var withdrawerRule []interface{}
	for _, withdrawerItem := range withdrawer {
		withdrawerRule = append(withdrawerRule, withdrawerItem)
	}

	logs, sub, err := _ClipperExchange.contract.WatchLogs(opts, "Withdrawn", withdrawerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClipperExchangeWithdrawn)
				if err := _ClipperExchange.contract.UnpackLog(event, "Withdrawn", log); err != nil {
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

// ParseWithdrawn is a log parse operation binding the contract event 0x92ccf450a286a957af52509bc1c9939d1a6a481783e142e41e2499f0bb66ebc6.
//
// Solidity: event Withdrawn(address indexed withdrawer, uint256 poolTokens, uint256 fractionOfPool)
func (_ClipperExchange *ClipperExchangeFilterer) ParseWithdrawn(log types.Log) (*ClipperExchangeWithdrawn, error) {
	event := new(ClipperExchangeWithdrawn)
	if err := _ClipperExchange.contract.UnpackLog(event, "Withdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
