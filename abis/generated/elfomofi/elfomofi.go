// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package elfomofi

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

// IElfomoPricingTokenPair is an auto generated low-level Go binding around an user-defined struct.
type IElfomoPricingTokenPair struct {
	TokenA common.Address
	TokenB common.Address
}

// ElfomoFiMetaData contains all meta data concerning the ElfomoFi contract.
var ElfomoFiMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pricing\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_vault\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ExecutionFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"limitAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualAmount\",\"type\":\"uint256\"}],\"name\":\"InsufficientAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroBalance\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"quoteId\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"executor\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"}],\"name\":\"ElfomoTrade\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"}],\"name\":\"PairAdded\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"}],\"name\":\"addTokenPair\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"}],\"name\":\"getAmountIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"}],\"name\":\"getAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSupportedPairs\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"}],\"internalType\":\"structIElfomoPricing.TokenPair[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"specifiedAmount\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"limitAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"}],\"name\":\"swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"int256\",\"name\":\"specifiedAmount\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"limitAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"callbackData\",\"type\":\"bytes\"}],\"name\":\"swapWithCallback\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"partnerId\",\"type\":\"uint256\"}],\"name\":\"swapWithContractBalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ElfomoFiABI is the input ABI used to generate the binding from.
// Deprecated: Use ElfomoFiMetaData.ABI instead.
var ElfomoFiABI = ElfomoFiMetaData.ABI

// ElfomoFi is an auto generated Go binding around an Ethereum contract.
type ElfomoFi struct {
	ElfomoFiCaller     // Read-only binding to the contract
	ElfomoFiTransactor // Write-only binding to the contract
	ElfomoFiFilterer   // Log filterer for contract events
}

// ElfomoFiCaller is an auto generated read-only Go binding around an Ethereum contract.
type ElfomoFiCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ElfomoFiTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ElfomoFiTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ElfomoFiFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ElfomoFiFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ElfomoFiSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ElfomoFiSession struct {
	Contract     *ElfomoFi         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ElfomoFiCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ElfomoFiCallerSession struct {
	Contract *ElfomoFiCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// ElfomoFiTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ElfomoFiTransactorSession struct {
	Contract     *ElfomoFiTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// ElfomoFiRaw is an auto generated low-level Go binding around an Ethereum contract.
type ElfomoFiRaw struct {
	Contract *ElfomoFi // Generic contract binding to access the raw methods on
}

// ElfomoFiCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ElfomoFiCallerRaw struct {
	Contract *ElfomoFiCaller // Generic read-only contract binding to access the raw methods on
}

// ElfomoFiTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ElfomoFiTransactorRaw struct {
	Contract *ElfomoFiTransactor // Generic write-only contract binding to access the raw methods on
}

// NewElfomoFi creates a new instance of ElfomoFi, bound to a specific deployed contract.
func NewElfomoFi(address common.Address, backend bind.ContractBackend) (*ElfomoFi, error) {
	contract, err := bindElfomoFi(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ElfomoFi{ElfomoFiCaller: ElfomoFiCaller{contract: contract}, ElfomoFiTransactor: ElfomoFiTransactor{contract: contract}, ElfomoFiFilterer: ElfomoFiFilterer{contract: contract}}, nil
}

// NewElfomoFiCaller creates a new read-only instance of ElfomoFi, bound to a specific deployed contract.
func NewElfomoFiCaller(address common.Address, caller bind.ContractCaller) (*ElfomoFiCaller, error) {
	contract, err := bindElfomoFi(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ElfomoFiCaller{contract: contract}, nil
}

// NewElfomoFiTransactor creates a new write-only instance of ElfomoFi, bound to a specific deployed contract.
func NewElfomoFiTransactor(address common.Address, transactor bind.ContractTransactor) (*ElfomoFiTransactor, error) {
	contract, err := bindElfomoFi(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ElfomoFiTransactor{contract: contract}, nil
}

// NewElfomoFiFilterer creates a new log filterer instance of ElfomoFi, bound to a specific deployed contract.
func NewElfomoFiFilterer(address common.Address, filterer bind.ContractFilterer) (*ElfomoFiFilterer, error) {
	contract, err := bindElfomoFi(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ElfomoFiFilterer{contract: contract}, nil
}

// bindElfomoFi binds a generic wrapper to an already deployed contract.
func bindElfomoFi(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ElfomoFiMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ElfomoFi *ElfomoFiRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ElfomoFi.Contract.ElfomoFiCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ElfomoFi *ElfomoFiRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ElfomoFi.Contract.ElfomoFiTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ElfomoFi *ElfomoFiRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ElfomoFi.Contract.ElfomoFiTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ElfomoFi *ElfomoFiCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ElfomoFi.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ElfomoFi *ElfomoFiTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ElfomoFi.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ElfomoFi *ElfomoFiTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ElfomoFi.Contract.contract.Transact(opts, method, params...)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x53b609b5.
//
// Solidity: function getAmountIn(address fromToken, address toToken, uint256 toAmount) view returns(uint256 fromAmount)
func (_ElfomoFi *ElfomoFiCaller) GetAmountIn(opts *bind.CallOpts, fromToken common.Address, toToken common.Address, toAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _ElfomoFi.contract.Call(opts, &out, "getAmountIn", fromToken, toToken, toAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountIn is a free data retrieval call binding the contract method 0x53b609b5.
//
// Solidity: function getAmountIn(address fromToken, address toToken, uint256 toAmount) view returns(uint256 fromAmount)
func (_ElfomoFi *ElfomoFiSession) GetAmountIn(fromToken common.Address, toToken common.Address, toAmount *big.Int) (*big.Int, error) {
	return _ElfomoFi.Contract.GetAmountIn(&_ElfomoFi.CallOpts, fromToken, toToken, toAmount)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x53b609b5.
//
// Solidity: function getAmountIn(address fromToken, address toToken, uint256 toAmount) view returns(uint256 fromAmount)
func (_ElfomoFi *ElfomoFiCallerSession) GetAmountIn(fromToken common.Address, toToken common.Address, toAmount *big.Int) (*big.Int, error) {
	return _ElfomoFi.Contract.GetAmountIn(&_ElfomoFi.CallOpts, fromToken, toToken, toAmount)
}

// GetAmountOut is a free data retrieval call binding the contract method 0x4aa06652.
//
// Solidity: function getAmountOut(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_ElfomoFi *ElfomoFiCaller) GetAmountOut(opts *bind.CallOpts, fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _ElfomoFi.contract.Call(opts, &out, "getAmountOut", fromToken, toToken, fromAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0x4aa06652.
//
// Solidity: function getAmountOut(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_ElfomoFi *ElfomoFiSession) GetAmountOut(fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	return _ElfomoFi.Contract.GetAmountOut(&_ElfomoFi.CallOpts, fromToken, toToken, fromAmount)
}

// GetAmountOut is a free data retrieval call binding the contract method 0x4aa06652.
//
// Solidity: function getAmountOut(address fromToken, address toToken, uint256 fromAmount) view returns(uint256 toAmount)
func (_ElfomoFi *ElfomoFiCallerSession) GetAmountOut(fromToken common.Address, toToken common.Address, fromAmount *big.Int) (*big.Int, error) {
	return _ElfomoFi.Contract.GetAmountOut(&_ElfomoFi.CallOpts, fromToken, toToken, fromAmount)
}

// GetSupportedPairs is a free data retrieval call binding the contract method 0xd527c998.
//
// Solidity: function getSupportedPairs() view returns((address,address)[])
func (_ElfomoFi *ElfomoFiCaller) GetSupportedPairs(opts *bind.CallOpts) ([]IElfomoPricingTokenPair, error) {
	var out []interface{}
	err := _ElfomoFi.contract.Call(opts, &out, "getSupportedPairs")

	if err != nil {
		return *new([]IElfomoPricingTokenPair), err
	}

	out0 := *abi.ConvertType(out[0], new([]IElfomoPricingTokenPair)).(*[]IElfomoPricingTokenPair)

	return out0, err

}

// GetSupportedPairs is a free data retrieval call binding the contract method 0xd527c998.
//
// Solidity: function getSupportedPairs() view returns((address,address)[])
func (_ElfomoFi *ElfomoFiSession) GetSupportedPairs() ([]IElfomoPricingTokenPair, error) {
	return _ElfomoFi.Contract.GetSupportedPairs(&_ElfomoFi.CallOpts)
}

// GetSupportedPairs is a free data retrieval call binding the contract method 0xd527c998.
//
// Solidity: function getSupportedPairs() view returns((address,address)[])
func (_ElfomoFi *ElfomoFiCallerSession) GetSupportedPairs() ([]IElfomoPricingTokenPair, error) {
	return _ElfomoFi.Contract.GetSupportedPairs(&_ElfomoFi.CallOpts)
}

// AddTokenPair is a paid mutator transaction binding the contract method 0xa7c87ec2.
//
// Solidity: function addTokenPair(address tokenA, address tokenB) returns()
func (_ElfomoFi *ElfomoFiTransactor) AddTokenPair(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _ElfomoFi.contract.Transact(opts, "addTokenPair", tokenA, tokenB)
}

// AddTokenPair is a paid mutator transaction binding the contract method 0xa7c87ec2.
//
// Solidity: function addTokenPair(address tokenA, address tokenB) returns()
func (_ElfomoFi *ElfomoFiSession) AddTokenPair(tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _ElfomoFi.Contract.AddTokenPair(&_ElfomoFi.TransactOpts, tokenA, tokenB)
}

// AddTokenPair is a paid mutator transaction binding the contract method 0xa7c87ec2.
//
// Solidity: function addTokenPair(address tokenA, address tokenB) returns()
func (_ElfomoFi *ElfomoFiTransactorSession) AddTokenPair(tokenA common.Address, tokenB common.Address) (*types.Transaction, error) {
	return _ElfomoFi.Contract.AddTokenPair(&_ElfomoFi.TransactOpts, tokenA, tokenB)
}

// Swap is a paid mutator transaction binding the contract method 0x598edcad.
//
// Solidity: function swap(address fromToken, address toToken, int256 specifiedAmount, uint256 limitAmount, address receiver, uint256 partnerId) returns()
func (_ElfomoFi *ElfomoFiTransactor) Swap(opts *bind.TransactOpts, fromToken common.Address, toToken common.Address, specifiedAmount *big.Int, limitAmount *big.Int, receiver common.Address, partnerId *big.Int) (*types.Transaction, error) {
	return _ElfomoFi.contract.Transact(opts, "swap", fromToken, toToken, specifiedAmount, limitAmount, receiver, partnerId)
}

// Swap is a paid mutator transaction binding the contract method 0x598edcad.
//
// Solidity: function swap(address fromToken, address toToken, int256 specifiedAmount, uint256 limitAmount, address receiver, uint256 partnerId) returns()
func (_ElfomoFi *ElfomoFiSession) Swap(fromToken common.Address, toToken common.Address, specifiedAmount *big.Int, limitAmount *big.Int, receiver common.Address, partnerId *big.Int) (*types.Transaction, error) {
	return _ElfomoFi.Contract.Swap(&_ElfomoFi.TransactOpts, fromToken, toToken, specifiedAmount, limitAmount, receiver, partnerId)
}

// Swap is a paid mutator transaction binding the contract method 0x598edcad.
//
// Solidity: function swap(address fromToken, address toToken, int256 specifiedAmount, uint256 limitAmount, address receiver, uint256 partnerId) returns()
func (_ElfomoFi *ElfomoFiTransactorSession) Swap(fromToken common.Address, toToken common.Address, specifiedAmount *big.Int, limitAmount *big.Int, receiver common.Address, partnerId *big.Int) (*types.Transaction, error) {
	return _ElfomoFi.Contract.Swap(&_ElfomoFi.TransactOpts, fromToken, toToken, specifiedAmount, limitAmount, receiver, partnerId)
}

// SwapWithCallback is a paid mutator transaction binding the contract method 0xe9097b41.
//
// Solidity: function swapWithCallback(address fromToken, address toToken, int256 specifiedAmount, uint256 limitAmount, address receiver, uint256 partnerId, bytes callbackData) returns()
func (_ElfomoFi *ElfomoFiTransactor) SwapWithCallback(opts *bind.TransactOpts, fromToken common.Address, toToken common.Address, specifiedAmount *big.Int, limitAmount *big.Int, receiver common.Address, partnerId *big.Int, callbackData []byte) (*types.Transaction, error) {
	return _ElfomoFi.contract.Transact(opts, "swapWithCallback", fromToken, toToken, specifiedAmount, limitAmount, receiver, partnerId, callbackData)
}

// SwapWithCallback is a paid mutator transaction binding the contract method 0xe9097b41.
//
// Solidity: function swapWithCallback(address fromToken, address toToken, int256 specifiedAmount, uint256 limitAmount, address receiver, uint256 partnerId, bytes callbackData) returns()
func (_ElfomoFi *ElfomoFiSession) SwapWithCallback(fromToken common.Address, toToken common.Address, specifiedAmount *big.Int, limitAmount *big.Int, receiver common.Address, partnerId *big.Int, callbackData []byte) (*types.Transaction, error) {
	return _ElfomoFi.Contract.SwapWithCallback(&_ElfomoFi.TransactOpts, fromToken, toToken, specifiedAmount, limitAmount, receiver, partnerId, callbackData)
}

// SwapWithCallback is a paid mutator transaction binding the contract method 0xe9097b41.
//
// Solidity: function swapWithCallback(address fromToken, address toToken, int256 specifiedAmount, uint256 limitAmount, address receiver, uint256 partnerId, bytes callbackData) returns()
func (_ElfomoFi *ElfomoFiTransactorSession) SwapWithCallback(fromToken common.Address, toToken common.Address, specifiedAmount *big.Int, limitAmount *big.Int, receiver common.Address, partnerId *big.Int, callbackData []byte) (*types.Transaction, error) {
	return _ElfomoFi.Contract.SwapWithCallback(&_ElfomoFi.TransactOpts, fromToken, toToken, specifiedAmount, limitAmount, receiver, partnerId, callbackData)
}

// SwapWithContractBalance is a paid mutator transaction binding the contract method 0x9e61d496.
//
// Solidity: function swapWithContractBalance(address fromToken, address toToken, uint256 minAmountOut, address receiver, uint256 partnerId) returns()
func (_ElfomoFi *ElfomoFiTransactor) SwapWithContractBalance(opts *bind.TransactOpts, fromToken common.Address, toToken common.Address, minAmountOut *big.Int, receiver common.Address, partnerId *big.Int) (*types.Transaction, error) {
	return _ElfomoFi.contract.Transact(opts, "swapWithContractBalance", fromToken, toToken, minAmountOut, receiver, partnerId)
}

// SwapWithContractBalance is a paid mutator transaction binding the contract method 0x9e61d496.
//
// Solidity: function swapWithContractBalance(address fromToken, address toToken, uint256 minAmountOut, address receiver, uint256 partnerId) returns()
func (_ElfomoFi *ElfomoFiSession) SwapWithContractBalance(fromToken common.Address, toToken common.Address, minAmountOut *big.Int, receiver common.Address, partnerId *big.Int) (*types.Transaction, error) {
	return _ElfomoFi.Contract.SwapWithContractBalance(&_ElfomoFi.TransactOpts, fromToken, toToken, minAmountOut, receiver, partnerId)
}

// SwapWithContractBalance is a paid mutator transaction binding the contract method 0x9e61d496.
//
// Solidity: function swapWithContractBalance(address fromToken, address toToken, uint256 minAmountOut, address receiver, uint256 partnerId) returns()
func (_ElfomoFi *ElfomoFiTransactorSession) SwapWithContractBalance(fromToken common.Address, toToken common.Address, minAmountOut *big.Int, receiver common.Address, partnerId *big.Int) (*types.Transaction, error) {
	return _ElfomoFi.Contract.SwapWithContractBalance(&_ElfomoFi.TransactOpts, fromToken, toToken, minAmountOut, receiver, partnerId)
}

// ElfomoFiElfomoTradeIterator is returned from FilterElfomoTrade and is used to iterate over the raw logs and unpacked data for ElfomoTrade events raised by the ElfomoFi contract.
type ElfomoFiElfomoTradeIterator struct {
	Event *ElfomoFiElfomoTrade // Event containing the contract specifics and raw log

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
func (it *ElfomoFiElfomoTradeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ElfomoFiElfomoTrade)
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
		it.Event = new(ElfomoFiElfomoTrade)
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
func (it *ElfomoFiElfomoTradeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ElfomoFiElfomoTradeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ElfomoFiElfomoTrade represents a ElfomoTrade event raised by the ElfomoFi contract.
type ElfomoFiElfomoTrade struct {
	QuoteId    *big.Int
	PartnerId  *big.Int
	Executor   common.Address
	Receiver   common.Address
	FromToken  common.Address
	ToToken    common.Address
	FromAmount *big.Int
	ToAmount   *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterElfomoTrade is a free log retrieval operation binding the contract event 0xbe65a3f1f381da16732df786f571604a72b7c122cff3ae2b355566ddf01e2528.
//
// Solidity: event ElfomoTrade(uint256 indexed quoteId, uint256 indexed partnerId, address executor, address receiver, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount)
func (_ElfomoFi *ElfomoFiFilterer) FilterElfomoTrade(opts *bind.FilterOpts, quoteId []*big.Int, partnerId []*big.Int) (*ElfomoFiElfomoTradeIterator, error) {

	var quoteIdRule []interface{}
	for _, quoteIdItem := range quoteId {
		quoteIdRule = append(quoteIdRule, quoteIdItem)
	}
	var partnerIdRule []interface{}
	for _, partnerIdItem := range partnerId {
		partnerIdRule = append(partnerIdRule, partnerIdItem)
	}

	logs, sub, err := _ElfomoFi.contract.FilterLogs(opts, "ElfomoTrade", quoteIdRule, partnerIdRule)
	if err != nil {
		return nil, err
	}
	return &ElfomoFiElfomoTradeIterator{contract: _ElfomoFi.contract, event: "ElfomoTrade", logs: logs, sub: sub}, nil
}

// WatchElfomoTrade is a free log subscription operation binding the contract event 0xbe65a3f1f381da16732df786f571604a72b7c122cff3ae2b355566ddf01e2528.
//
// Solidity: event ElfomoTrade(uint256 indexed quoteId, uint256 indexed partnerId, address executor, address receiver, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount)
func (_ElfomoFi *ElfomoFiFilterer) WatchElfomoTrade(opts *bind.WatchOpts, sink chan<- *ElfomoFiElfomoTrade, quoteId []*big.Int, partnerId []*big.Int) (event.Subscription, error) {

	var quoteIdRule []interface{}
	for _, quoteIdItem := range quoteId {
		quoteIdRule = append(quoteIdRule, quoteIdItem)
	}
	var partnerIdRule []interface{}
	for _, partnerIdItem := range partnerId {
		partnerIdRule = append(partnerIdRule, partnerIdItem)
	}

	logs, sub, err := _ElfomoFi.contract.WatchLogs(opts, "ElfomoTrade", quoteIdRule, partnerIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ElfomoFiElfomoTrade)
				if err := _ElfomoFi.contract.UnpackLog(event, "ElfomoTrade", log); err != nil {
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

// ParseElfomoTrade is a log parse operation binding the contract event 0xbe65a3f1f381da16732df786f571604a72b7c122cff3ae2b355566ddf01e2528.
//
// Solidity: event ElfomoTrade(uint256 indexed quoteId, uint256 indexed partnerId, address executor, address receiver, address fromToken, address toToken, uint256 fromAmount, uint256 toAmount)
func (_ElfomoFi *ElfomoFiFilterer) ParseElfomoTrade(log types.Log) (*ElfomoFiElfomoTrade, error) {
	event := new(ElfomoFiElfomoTrade)
	if err := _ElfomoFi.contract.UnpackLog(event, "ElfomoTrade", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ElfomoFiPairAddedIterator is returned from FilterPairAdded and is used to iterate over the raw logs and unpacked data for PairAdded events raised by the ElfomoFi contract.
type ElfomoFiPairAddedIterator struct {
	Event *ElfomoFiPairAdded // Event containing the contract specifics and raw log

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
func (it *ElfomoFiPairAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ElfomoFiPairAdded)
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
		it.Event = new(ElfomoFiPairAdded)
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
func (it *ElfomoFiPairAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ElfomoFiPairAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ElfomoFiPairAdded represents a PairAdded event raised by the ElfomoFi contract.
type ElfomoFiPairAdded struct {
	TokenA common.Address
	TokenB common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPairAdded is a free log retrieval operation binding the contract event 0xc26cc79589f7c5b1fb18650002371abf239e6083ab356e4179c11da5185611ec.
//
// Solidity: event PairAdded(address tokenA, address tokenB)
func (_ElfomoFi *ElfomoFiFilterer) FilterPairAdded(opts *bind.FilterOpts) (*ElfomoFiPairAddedIterator, error) {

	logs, sub, err := _ElfomoFi.contract.FilterLogs(opts, "PairAdded")
	if err != nil {
		return nil, err
	}
	return &ElfomoFiPairAddedIterator{contract: _ElfomoFi.contract, event: "PairAdded", logs: logs, sub: sub}, nil
}

// WatchPairAdded is a free log subscription operation binding the contract event 0xc26cc79589f7c5b1fb18650002371abf239e6083ab356e4179c11da5185611ec.
//
// Solidity: event PairAdded(address tokenA, address tokenB)
func (_ElfomoFi *ElfomoFiFilterer) WatchPairAdded(opts *bind.WatchOpts, sink chan<- *ElfomoFiPairAdded) (event.Subscription, error) {

	logs, sub, err := _ElfomoFi.contract.WatchLogs(opts, "PairAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ElfomoFiPairAdded)
				if err := _ElfomoFi.contract.UnpackLog(event, "PairAdded", log); err != nil {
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

// ParsePairAdded is a log parse operation binding the contract event 0xc26cc79589f7c5b1fb18650002371abf239e6083ab356e4179c11da5185611ec.
//
// Solidity: event PairAdded(address tokenA, address tokenB)
func (_ElfomoFi *ElfomoFiFilterer) ParsePairAdded(log types.Log) (*ElfomoFiPairAdded, error) {
	event := new(ElfomoFiPairAdded)
	if err := _ElfomoFi.contract.UnpackLog(event, "PairAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
