// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package uniswap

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

// FeeFactoryMetaData contains all meta data concerning the FeeFactory contract.
var FeeFactoryMetaData = &bind.MetaData{
	ABI: "[{\"constant\":true,\"inputs\":[{\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"}],\"name\":\"getPairFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"swapFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_msgSender\",\"type\":\"address\"}],\"name\":\"transactionFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeBase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// FeeFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use FeeFactoryMetaData.ABI instead.
var FeeFactoryABI = FeeFactoryMetaData.ABI

// FeeFactory is an auto generated Go binding around an Ethereum contract.
type FeeFactory struct {
	FeeFactoryCaller     // Read-only binding to the contract
	FeeFactoryTransactor // Write-only binding to the contract
	FeeFactoryFilterer   // Log filterer for contract events
}

// FeeFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type FeeFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FeeFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FeeFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FeeFactorySession struct {
	Contract     *FeeFactory       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FeeFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FeeFactoryCallerSession struct {
	Contract *FeeFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// FeeFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FeeFactoryTransactorSession struct {
	Contract     *FeeFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// FeeFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type FeeFactoryRaw struct {
	Contract *FeeFactory // Generic contract binding to access the raw methods on
}

// FeeFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FeeFactoryCallerRaw struct {
	Contract *FeeFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// FeeFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FeeFactoryTransactorRaw struct {
	Contract *FeeFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFeeFactory creates a new instance of FeeFactory, bound to a specific deployed contract.
func NewFeeFactory(address common.Address, backend bind.ContractBackend) (*FeeFactory, error) {
	contract, err := bindFeeFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FeeFactory{FeeFactoryCaller: FeeFactoryCaller{contract: contract}, FeeFactoryTransactor: FeeFactoryTransactor{contract: contract}, FeeFactoryFilterer: FeeFactoryFilterer{contract: contract}}, nil
}

// NewFeeFactoryCaller creates a new read-only instance of FeeFactory, bound to a specific deployed contract.
func NewFeeFactoryCaller(address common.Address, caller bind.ContractCaller) (*FeeFactoryCaller, error) {
	contract, err := bindFeeFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FeeFactoryCaller{contract: contract}, nil
}

// NewFeeFactoryTransactor creates a new write-only instance of FeeFactory, bound to a specific deployed contract.
func NewFeeFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*FeeFactoryTransactor, error) {
	contract, err := bindFeeFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FeeFactoryTransactor{contract: contract}, nil
}

// NewFeeFactoryFilterer creates a new log filterer instance of FeeFactory, bound to a specific deployed contract.
func NewFeeFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*FeeFactoryFilterer, error) {
	contract, err := bindFeeFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FeeFactoryFilterer{contract: contract}, nil
}

// bindFeeFactory binds a generic wrapper to an already deployed contract.
func bindFeeFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FeeFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeeFactory *FeeFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeeFactory.Contract.FeeFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeeFactory *FeeFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeeFactory.Contract.FeeFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeeFactory *FeeFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeeFactory.Contract.FeeFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeeFactory *FeeFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeeFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeeFactory *FeeFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeeFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeeFactory *FeeFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeeFactory.Contract.contract.Transact(opts, method, params...)
}

// FeeBase is a free data retrieval call binding the contract method 0x95e911a8.
//
// Solidity: function feeBase() view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) FeeBase(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "feeBase")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeBase is a free data retrieval call binding the contract method 0x95e911a8.
//
// Solidity: function feeBase() view returns(uint256)
func (_FeeFactory *FeeFactorySession) FeeBase() (*big.Int, error) {
	return _FeeFactory.Contract.FeeBase(&_FeeFactory.CallOpts)
}

// FeeBase is a free data retrieval call binding the contract method 0x95e911a8.
//
// Solidity: function feeBase() view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) FeeBase() (*big.Int, error) {
	return _FeeFactory.Contract.FeeBase(&_FeeFactory.CallOpts)
}

// GetPairFees is a free data retrieval call binding the contract method 0x4c2fc06f.
//
// Solidity: function getPairFees(address pair) view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) GetPairFees(opts *bind.CallOpts, pair common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "getPairFees", pair)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPairFees is a free data retrieval call binding the contract method 0x4c2fc06f.
//
// Solidity: function getPairFees(address pair) view returns(uint256)
func (_FeeFactory *FeeFactorySession) GetPairFees(pair common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.GetPairFees(&_FeeFactory.CallOpts, pair)
}

// GetPairFees is a free data retrieval call binding the contract method 0x4c2fc06f.
//
// Solidity: function getPairFees(address pair) view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) GetPairFees(pair common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.GetPairFees(&_FeeFactory.CallOpts, pair)
}

// SwapFee is a free data retrieval call binding the contract method 0xa6ae80e2.
//
// Solidity: function swapFee(address ) view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) SwapFee(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "swapFee", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SwapFee is a free data retrieval call binding the contract method 0xa6ae80e2.
//
// Solidity: function swapFee(address ) view returns(uint256)
func (_FeeFactory *FeeFactorySession) SwapFee(arg0 common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.SwapFee(&_FeeFactory.CallOpts, arg0)
}

// SwapFee is a free data retrieval call binding the contract method 0xa6ae80e2.
//
// Solidity: function swapFee(address ) view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) SwapFee(arg0 common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.SwapFee(&_FeeFactory.CallOpts, arg0)
}

// TransactionFee is a free data retrieval call binding the contract method 0x8377406c.
//
// Solidity: function transactionFee(address _tokenIn, address _tokenOut, address _msgSender) view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) TransactionFee(opts *bind.CallOpts, _tokenIn common.Address, _tokenOut common.Address, _msgSender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "transactionFee", _tokenIn, _tokenOut, _msgSender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TransactionFee is a free data retrieval call binding the contract method 0x8377406c.
//
// Solidity: function transactionFee(address _tokenIn, address _tokenOut, address _msgSender) view returns(uint256)
func (_FeeFactory *FeeFactorySession) TransactionFee(_tokenIn common.Address, _tokenOut common.Address, _msgSender common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.TransactionFee(&_FeeFactory.CallOpts, _tokenIn, _tokenOut, _msgSender)
}

// TransactionFee is a free data retrieval call binding the contract method 0x8377406c.
//
// Solidity: function transactionFee(address _tokenIn, address _tokenOut, address _msgSender) view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) TransactionFee(_tokenIn common.Address, _tokenOut common.Address, _msgSender common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.TransactionFee(&_FeeFactory.CallOpts, _tokenIn, _tokenOut, _msgSender)
}
