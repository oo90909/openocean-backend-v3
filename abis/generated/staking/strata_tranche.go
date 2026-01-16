// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package staking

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

// StrataTrancheMetaData contains all meta data concerning the StrataTranche contract.
var StrataTrancheMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"exitFeeJrt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"exitFeeSrt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// StrataTrancheABI is the input ABI used to generate the binding from.
// Deprecated: Use StrataTrancheMetaData.ABI instead.
var StrataTrancheABI = StrataTrancheMetaData.ABI

// StrataTranche is an auto generated Go binding around an Ethereum contract.
type StrataTranche struct {
	StrataTrancheCaller     // Read-only binding to the contract
	StrataTrancheTransactor // Write-only binding to the contract
	StrataTrancheFilterer   // Log filterer for contract events
}

// StrataTrancheCaller is an auto generated read-only Go binding around an Ethereum contract.
type StrataTrancheCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StrataTrancheTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StrataTrancheTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StrataTrancheFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StrataTrancheFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StrataTrancheSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StrataTrancheSession struct {
	Contract     *StrataTranche    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// StrataTrancheCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StrataTrancheCallerSession struct {
	Contract *StrataTrancheCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// StrataTrancheTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StrataTrancheTransactorSession struct {
	Contract     *StrataTrancheTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// StrataTrancheRaw is an auto generated low-level Go binding around an Ethereum contract.
type StrataTrancheRaw struct {
	Contract *StrataTranche // Generic contract binding to access the raw methods on
}

// StrataTrancheCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StrataTrancheCallerRaw struct {
	Contract *StrataTrancheCaller // Generic read-only contract binding to access the raw methods on
}

// StrataTrancheTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StrataTrancheTransactorRaw struct {
	Contract *StrataTrancheTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStrataTranche creates a new instance of StrataTranche, bound to a specific deployed contract.
func NewStrataTranche(address common.Address, backend bind.ContractBackend) (*StrataTranche, error) {
	contract, err := bindStrataTranche(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &StrataTranche{StrataTrancheCaller: StrataTrancheCaller{contract: contract}, StrataTrancheTransactor: StrataTrancheTransactor{contract: contract}, StrataTrancheFilterer: StrataTrancheFilterer{contract: contract}}, nil
}

// NewStrataTrancheCaller creates a new read-only instance of StrataTranche, bound to a specific deployed contract.
func NewStrataTrancheCaller(address common.Address, caller bind.ContractCaller) (*StrataTrancheCaller, error) {
	contract, err := bindStrataTranche(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StrataTrancheCaller{contract: contract}, nil
}

// NewStrataTrancheTransactor creates a new write-only instance of StrataTranche, bound to a specific deployed contract.
func NewStrataTrancheTransactor(address common.Address, transactor bind.ContractTransactor) (*StrataTrancheTransactor, error) {
	contract, err := bindStrataTranche(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StrataTrancheTransactor{contract: contract}, nil
}

// NewStrataTrancheFilterer creates a new log filterer instance of StrataTranche, bound to a specific deployed contract.
func NewStrataTrancheFilterer(address common.Address, filterer bind.ContractFilterer) (*StrataTrancheFilterer, error) {
	contract, err := bindStrataTranche(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StrataTrancheFilterer{contract: contract}, nil
}

// bindStrataTranche binds a generic wrapper to an already deployed contract.
func bindStrataTranche(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StrataTrancheMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StrataTranche *StrataTrancheRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StrataTranche.Contract.StrataTrancheCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StrataTranche *StrataTrancheRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StrataTranche.Contract.StrataTrancheTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StrataTranche *StrataTrancheRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StrataTranche.Contract.StrataTrancheTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StrataTranche *StrataTrancheCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StrataTranche.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StrataTranche *StrataTrancheTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StrataTranche.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StrataTranche *StrataTrancheTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StrataTranche.Contract.contract.Transact(opts, method, params...)
}

// ExitFeeJrt is a free data retrieval call binding the contract method 0xc603df0f.
//
// Solidity: function exitFeeJrt() view returns(uint256)
func (_StrataTranche *StrataTrancheCaller) ExitFeeJrt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StrataTranche.contract.Call(opts, &out, "exitFeeJrt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ExitFeeJrt is a free data retrieval call binding the contract method 0xc603df0f.
//
// Solidity: function exitFeeJrt() view returns(uint256)
func (_StrataTranche *StrataTrancheSession) ExitFeeJrt() (*big.Int, error) {
	return _StrataTranche.Contract.ExitFeeJrt(&_StrataTranche.CallOpts)
}

// ExitFeeJrt is a free data retrieval call binding the contract method 0xc603df0f.
//
// Solidity: function exitFeeJrt() view returns(uint256)
func (_StrataTranche *StrataTrancheCallerSession) ExitFeeJrt() (*big.Int, error) {
	return _StrataTranche.Contract.ExitFeeJrt(&_StrataTranche.CallOpts)
}

// ExitFeeSrt is a free data retrieval call binding the contract method 0x1cf21f35.
//
// Solidity: function exitFeeSrt() view returns(uint256)
func (_StrataTranche *StrataTrancheCaller) ExitFeeSrt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StrataTranche.contract.Call(opts, &out, "exitFeeSrt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ExitFeeSrt is a free data retrieval call binding the contract method 0x1cf21f35.
//
// Solidity: function exitFeeSrt() view returns(uint256)
func (_StrataTranche *StrataTrancheSession) ExitFeeSrt() (*big.Int, error) {
	return _StrataTranche.Contract.ExitFeeSrt(&_StrataTranche.CallOpts)
}

// ExitFeeSrt is a free data retrieval call binding the contract method 0x1cf21f35.
//
// Solidity: function exitFeeSrt() view returns(uint256)
func (_StrataTranche *StrataTrancheCallerSession) ExitFeeSrt() (*big.Int, error) {
	return _StrataTranche.Contract.ExitFeeSrt(&_StrataTranche.CallOpts)
}

// Deposit is a paid mutator transaction binding the contract method 0xf45346dc.
//
// Solidity: function deposit(address token, uint256 tokenAmount, address receiver) returns(uint256)
func (_StrataTranche *StrataTrancheTransactor) Deposit(opts *bind.TransactOpts, token common.Address, tokenAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _StrataTranche.contract.Transact(opts, "deposit", token, tokenAmount, receiver)
}

// Deposit is a paid mutator transaction binding the contract method 0xf45346dc.
//
// Solidity: function deposit(address token, uint256 tokenAmount, address receiver) returns(uint256)
func (_StrataTranche *StrataTrancheSession) Deposit(token common.Address, tokenAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _StrataTranche.Contract.Deposit(&_StrataTranche.TransactOpts, token, tokenAmount, receiver)
}

// Deposit is a paid mutator transaction binding the contract method 0xf45346dc.
//
// Solidity: function deposit(address token, uint256 tokenAmount, address receiver) returns(uint256)
func (_StrataTranche *StrataTrancheTransactorSession) Deposit(token common.Address, tokenAmount *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _StrataTranche.Contract.Deposit(&_StrataTranche.TransactOpts, token, tokenAmount, receiver)
}

// Redeem is a paid mutator transaction binding the contract method 0xfea53be1.
//
// Solidity: function redeem(address token, uint256 shares, address receiver, address owner) returns(uint256)
func (_StrataTranche *StrataTrancheTransactor) Redeem(opts *bind.TransactOpts, token common.Address, shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _StrataTranche.contract.Transact(opts, "redeem", token, shares, receiver, owner)
}

// Redeem is a paid mutator transaction binding the contract method 0xfea53be1.
//
// Solidity: function redeem(address token, uint256 shares, address receiver, address owner) returns(uint256)
func (_StrataTranche *StrataTrancheSession) Redeem(token common.Address, shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _StrataTranche.Contract.Redeem(&_StrataTranche.TransactOpts, token, shares, receiver, owner)
}

// Redeem is a paid mutator transaction binding the contract method 0xfea53be1.
//
// Solidity: function redeem(address token, uint256 shares, address receiver, address owner) returns(uint256)
func (_StrataTranche *StrataTrancheTransactorSession) Redeem(token common.Address, shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _StrataTranche.Contract.Redeem(&_StrataTranche.TransactOpts, token, shares, receiver, owner)
}
