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

// IL2ExchangeRateProviderRateParameters is an auto generated low-level Go binding around an user-defined struct.
type IL2ExchangeRateProviderRateParameters struct {
	RateOracle  common.Address
	DepositFee  uint64
	FreshPeriod uint32
}

// EtherfiL2ExchangeRateProviderMetaData contains all meta data concerning the EtherfiL2ExchangeRateProvider contract.
var EtherfiL2ExchangeRateProviderMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"EtherfiL2ExchangeRateProvider__InvalidRate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2ExchangeRateProvider__DepositFeeExceedsMax\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2ExchangeRateProvider__NoRateOracle\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L2ExchangeRateProvider__OutdatedRate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"rateOracle\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"depositFee\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"freshPeriod\",\"type\":\"uint32\"}],\"name\":\"RateParametersSet\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"getConversionAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"name\":\"getConversionAmountUnsafe\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getRateParameters\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"rateOracle\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"depositFee\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"freshPeriod\",\"type\":\"uint32\"}],\"internalType\":\"structIL2ExchangeRateProvider.RateParameters\",\"name\":\"parameters\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"rateOracle\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"depositFee\",\"type\":\"uint64\"},{\"internalType\":\"uint32\",\"name\":\"freshPeriod\",\"type\":\"uint32\"}],\"name\":\"setRateParameters\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// EtherfiL2ExchangeRateProviderABI is the input ABI used to generate the binding from.
// Deprecated: Use EtherfiL2ExchangeRateProviderMetaData.ABI instead.
var EtherfiL2ExchangeRateProviderABI = EtherfiL2ExchangeRateProviderMetaData.ABI

// EtherfiL2ExchangeRateProvider is an auto generated Go binding around an Ethereum contract.
type EtherfiL2ExchangeRateProvider struct {
	EtherfiL2ExchangeRateProviderCaller     // Read-only binding to the contract
	EtherfiL2ExchangeRateProviderTransactor // Write-only binding to the contract
	EtherfiL2ExchangeRateProviderFilterer   // Log filterer for contract events
}

// EtherfiL2ExchangeRateProviderCaller is an auto generated read-only Go binding around an Ethereum contract.
type EtherfiL2ExchangeRateProviderCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EtherfiL2ExchangeRateProviderTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EtherfiL2ExchangeRateProviderTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EtherfiL2ExchangeRateProviderFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EtherfiL2ExchangeRateProviderFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EtherfiL2ExchangeRateProviderSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EtherfiL2ExchangeRateProviderSession struct {
	Contract     *EtherfiL2ExchangeRateProvider // Generic contract binding to set the session for
	CallOpts     bind.CallOpts                  // Call options to use throughout this session
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// EtherfiL2ExchangeRateProviderCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EtherfiL2ExchangeRateProviderCallerSession struct {
	Contract *EtherfiL2ExchangeRateProviderCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                        // Call options to use throughout this session
}

// EtherfiL2ExchangeRateProviderTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EtherfiL2ExchangeRateProviderTransactorSession struct {
	Contract     *EtherfiL2ExchangeRateProviderTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                        // Transaction auth options to use throughout this session
}

// EtherfiL2ExchangeRateProviderRaw is an auto generated low-level Go binding around an Ethereum contract.
type EtherfiL2ExchangeRateProviderRaw struct {
	Contract *EtherfiL2ExchangeRateProvider // Generic contract binding to access the raw methods on
}

// EtherfiL2ExchangeRateProviderCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EtherfiL2ExchangeRateProviderCallerRaw struct {
	Contract *EtherfiL2ExchangeRateProviderCaller // Generic read-only contract binding to access the raw methods on
}

// EtherfiL2ExchangeRateProviderTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EtherfiL2ExchangeRateProviderTransactorRaw struct {
	Contract *EtherfiL2ExchangeRateProviderTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEtherfiL2ExchangeRateProvider creates a new instance of EtherfiL2ExchangeRateProvider, bound to a specific deployed contract.
func NewEtherfiL2ExchangeRateProvider(address common.Address, backend bind.ContractBackend) (*EtherfiL2ExchangeRateProvider, error) {
	contract, err := bindEtherfiL2ExchangeRateProvider(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangeRateProvider{EtherfiL2ExchangeRateProviderCaller: EtherfiL2ExchangeRateProviderCaller{contract: contract}, EtherfiL2ExchangeRateProviderTransactor: EtherfiL2ExchangeRateProviderTransactor{contract: contract}, EtherfiL2ExchangeRateProviderFilterer: EtherfiL2ExchangeRateProviderFilterer{contract: contract}}, nil
}

// NewEtherfiL2ExchangeRateProviderCaller creates a new read-only instance of EtherfiL2ExchangeRateProvider, bound to a specific deployed contract.
func NewEtherfiL2ExchangeRateProviderCaller(address common.Address, caller bind.ContractCaller) (*EtherfiL2ExchangeRateProviderCaller, error) {
	contract, err := bindEtherfiL2ExchangeRateProvider(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangeRateProviderCaller{contract: contract}, nil
}

// NewEtherfiL2ExchangeRateProviderTransactor creates a new write-only instance of EtherfiL2ExchangeRateProvider, bound to a specific deployed contract.
func NewEtherfiL2ExchangeRateProviderTransactor(address common.Address, transactor bind.ContractTransactor) (*EtherfiL2ExchangeRateProviderTransactor, error) {
	contract, err := bindEtherfiL2ExchangeRateProvider(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangeRateProviderTransactor{contract: contract}, nil
}

// NewEtherfiL2ExchangeRateProviderFilterer creates a new log filterer instance of EtherfiL2ExchangeRateProvider, bound to a specific deployed contract.
func NewEtherfiL2ExchangeRateProviderFilterer(address common.Address, filterer bind.ContractFilterer) (*EtherfiL2ExchangeRateProviderFilterer, error) {
	contract, err := bindEtherfiL2ExchangeRateProvider(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangeRateProviderFilterer{contract: contract}, nil
}

// bindEtherfiL2ExchangeRateProvider binds a generic wrapper to an already deployed contract.
func bindEtherfiL2ExchangeRateProvider(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EtherfiL2ExchangeRateProviderMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EtherfiL2ExchangeRateProvider.Contract.EtherfiL2ExchangeRateProviderCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.EtherfiL2ExchangeRateProviderTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.EtherfiL2ExchangeRateProviderTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EtherfiL2ExchangeRateProvider.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.contract.Transact(opts, method, params...)
}

// GetConversionAmount is a free data retrieval call binding the contract method 0x08c35649.
//
// Solidity: function getConversionAmount(address token, uint256 amountIn) view returns(uint256 amountOut)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCaller) GetConversionAmount(opts *bind.CallOpts, token common.Address, amountIn *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _EtherfiL2ExchangeRateProvider.contract.Call(opts, &out, "getConversionAmount", token, amountIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetConversionAmount is a free data retrieval call binding the contract method 0x08c35649.
//
// Solidity: function getConversionAmount(address token, uint256 amountIn) view returns(uint256 amountOut)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderSession) GetConversionAmount(token common.Address, amountIn *big.Int) (*big.Int, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.GetConversionAmount(&_EtherfiL2ExchangeRateProvider.CallOpts, token, amountIn)
}

// GetConversionAmount is a free data retrieval call binding the contract method 0x08c35649.
//
// Solidity: function getConversionAmount(address token, uint256 amountIn) view returns(uint256 amountOut)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCallerSession) GetConversionAmount(token common.Address, amountIn *big.Int) (*big.Int, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.GetConversionAmount(&_EtherfiL2ExchangeRateProvider.CallOpts, token, amountIn)
}

// GetConversionAmountUnsafe is a free data retrieval call binding the contract method 0x16089ef9.
//
// Solidity: function getConversionAmountUnsafe(address token, uint256 amountIn) view returns(uint256 amountOut)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCaller) GetConversionAmountUnsafe(opts *bind.CallOpts, token common.Address, amountIn *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _EtherfiL2ExchangeRateProvider.contract.Call(opts, &out, "getConversionAmountUnsafe", token, amountIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetConversionAmountUnsafe is a free data retrieval call binding the contract method 0x16089ef9.
//
// Solidity: function getConversionAmountUnsafe(address token, uint256 amountIn) view returns(uint256 amountOut)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderSession) GetConversionAmountUnsafe(token common.Address, amountIn *big.Int) (*big.Int, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.GetConversionAmountUnsafe(&_EtherfiL2ExchangeRateProvider.CallOpts, token, amountIn)
}

// GetConversionAmountUnsafe is a free data retrieval call binding the contract method 0x16089ef9.
//
// Solidity: function getConversionAmountUnsafe(address token, uint256 amountIn) view returns(uint256 amountOut)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCallerSession) GetConversionAmountUnsafe(token common.Address, amountIn *big.Int) (*big.Int, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.GetConversionAmountUnsafe(&_EtherfiL2ExchangeRateProvider.CallOpts, token, amountIn)
}

// GetRateParameters is a free data retrieval call binding the contract method 0x23643524.
//
// Solidity: function getRateParameters(address token) view returns((address,uint64,uint32) parameters)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCaller) GetRateParameters(opts *bind.CallOpts, token common.Address) (IL2ExchangeRateProviderRateParameters, error) {
	var out []interface{}
	err := _EtherfiL2ExchangeRateProvider.contract.Call(opts, &out, "getRateParameters", token)

	if err != nil {
		return *new(IL2ExchangeRateProviderRateParameters), err
	}

	out0 := *abi.ConvertType(out[0], new(IL2ExchangeRateProviderRateParameters)).(*IL2ExchangeRateProviderRateParameters)

	return out0, err

}

// GetRateParameters is a free data retrieval call binding the contract method 0x23643524.
//
// Solidity: function getRateParameters(address token) view returns((address,uint64,uint32) parameters)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderSession) GetRateParameters(token common.Address) (IL2ExchangeRateProviderRateParameters, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.GetRateParameters(&_EtherfiL2ExchangeRateProvider.CallOpts, token)
}

// GetRateParameters is a free data retrieval call binding the contract method 0x23643524.
//
// Solidity: function getRateParameters(address token) view returns((address,uint64,uint32) parameters)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCallerSession) GetRateParameters(token common.Address) (IL2ExchangeRateProviderRateParameters, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.GetRateParameters(&_EtherfiL2ExchangeRateProvider.CallOpts, token)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EtherfiL2ExchangeRateProvider.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderSession) Owner() (common.Address, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.Owner(&_EtherfiL2ExchangeRateProvider.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderCallerSession) Owner() (common.Address, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.Owner(&_EtherfiL2ExchangeRateProvider.CallOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address owner) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactor) Initialize(opts *bind.TransactOpts, owner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.contract.Transact(opts, "initialize", owner)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address owner) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderSession) Initialize(owner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.Initialize(&_EtherfiL2ExchangeRateProvider.TransactOpts, owner)
}

// Initialize is a paid mutator transaction binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address owner) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactorSession) Initialize(owner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.Initialize(&_EtherfiL2ExchangeRateProvider.TransactOpts, owner)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderSession) RenounceOwnership() (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.RenounceOwnership(&_EtherfiL2ExchangeRateProvider.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.RenounceOwnership(&_EtherfiL2ExchangeRateProvider.TransactOpts)
}

// SetRateParameters is a paid mutator transaction binding the contract method 0x0f9566e6.
//
// Solidity: function setRateParameters(address token, address rateOracle, uint64 depositFee, uint32 freshPeriod) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactor) SetRateParameters(opts *bind.TransactOpts, token common.Address, rateOracle common.Address, depositFee uint64, freshPeriod uint32) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.contract.Transact(opts, "setRateParameters", token, rateOracle, depositFee, freshPeriod)
}

// SetRateParameters is a paid mutator transaction binding the contract method 0x0f9566e6.
//
// Solidity: function setRateParameters(address token, address rateOracle, uint64 depositFee, uint32 freshPeriod) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderSession) SetRateParameters(token common.Address, rateOracle common.Address, depositFee uint64, freshPeriod uint32) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.SetRateParameters(&_EtherfiL2ExchangeRateProvider.TransactOpts, token, rateOracle, depositFee, freshPeriod)
}

// SetRateParameters is a paid mutator transaction binding the contract method 0x0f9566e6.
//
// Solidity: function setRateParameters(address token, address rateOracle, uint64 depositFee, uint32 freshPeriod) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactorSession) SetRateParameters(token common.Address, rateOracle common.Address, depositFee uint64, freshPeriod uint32) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.SetRateParameters(&_EtherfiL2ExchangeRateProvider.TransactOpts, token, rateOracle, depositFee, freshPeriod)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.TransferOwnership(&_EtherfiL2ExchangeRateProvider.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _EtherfiL2ExchangeRateProvider.Contract.TransferOwnership(&_EtherfiL2ExchangeRateProvider.TransactOpts, newOwner)
}

// EtherfiL2ExchangeRateProviderInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the EtherfiL2ExchangeRateProvider contract.
type EtherfiL2ExchangeRateProviderInitializedIterator struct {
	Event *EtherfiL2ExchangeRateProviderInitialized // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangeRateProviderInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangeRateProviderInitialized)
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
		it.Event = new(EtherfiL2ExchangeRateProviderInitialized)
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
func (it *EtherfiL2ExchangeRateProviderInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangeRateProviderInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangeRateProviderInitialized represents a Initialized event raised by the EtherfiL2ExchangeRateProvider contract.
type EtherfiL2ExchangeRateProviderInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) FilterInitialized(opts *bind.FilterOpts) (*EtherfiL2ExchangeRateProviderInitializedIterator, error) {

	logs, sub, err := _EtherfiL2ExchangeRateProvider.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangeRateProviderInitializedIterator{contract: _EtherfiL2ExchangeRateProvider.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangeRateProviderInitialized) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangeRateProvider.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangeRateProviderInitialized)
				if err := _EtherfiL2ExchangeRateProvider.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) ParseInitialized(log types.Log) (*EtherfiL2ExchangeRateProviderInitialized, error) {
	event := new(EtherfiL2ExchangeRateProviderInitialized)
	if err := _EtherfiL2ExchangeRateProvider.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangeRateProviderOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the EtherfiL2ExchangeRateProvider contract.
type EtherfiL2ExchangeRateProviderOwnershipTransferredIterator struct {
	Event *EtherfiL2ExchangeRateProviderOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangeRateProviderOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangeRateProviderOwnershipTransferred)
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
		it.Event = new(EtherfiL2ExchangeRateProviderOwnershipTransferred)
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
func (it *EtherfiL2ExchangeRateProviderOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangeRateProviderOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangeRateProviderOwnershipTransferred represents a OwnershipTransferred event raised by the EtherfiL2ExchangeRateProvider contract.
type EtherfiL2ExchangeRateProviderOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*EtherfiL2ExchangeRateProviderOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EtherfiL2ExchangeRateProvider.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangeRateProviderOwnershipTransferredIterator{contract: _EtherfiL2ExchangeRateProvider.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangeRateProviderOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _EtherfiL2ExchangeRateProvider.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangeRateProviderOwnershipTransferred)
				if err := _EtherfiL2ExchangeRateProvider.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) ParseOwnershipTransferred(log types.Log) (*EtherfiL2ExchangeRateProviderOwnershipTransferred, error) {
	event := new(EtherfiL2ExchangeRateProviderOwnershipTransferred)
	if err := _EtherfiL2ExchangeRateProvider.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EtherfiL2ExchangeRateProviderRateParametersSetIterator is returned from FilterRateParametersSet and is used to iterate over the raw logs and unpacked data for RateParametersSet events raised by the EtherfiL2ExchangeRateProvider contract.
type EtherfiL2ExchangeRateProviderRateParametersSetIterator struct {
	Event *EtherfiL2ExchangeRateProviderRateParametersSet // Event containing the contract specifics and raw log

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
func (it *EtherfiL2ExchangeRateProviderRateParametersSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EtherfiL2ExchangeRateProviderRateParametersSet)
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
		it.Event = new(EtherfiL2ExchangeRateProviderRateParametersSet)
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
func (it *EtherfiL2ExchangeRateProviderRateParametersSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EtherfiL2ExchangeRateProviderRateParametersSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EtherfiL2ExchangeRateProviderRateParametersSet represents a RateParametersSet event raised by the EtherfiL2ExchangeRateProvider contract.
type EtherfiL2ExchangeRateProviderRateParametersSet struct {
	Token       common.Address
	RateOracle  common.Address
	DepositFee  uint64
	FreshPeriod uint32
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRateParametersSet is a free log retrieval operation binding the contract event 0xe32dd0e1ba6b23ac15f09a0c455561d7dbc2ad9b22f20259edfd397ae8ca8516.
//
// Solidity: event RateParametersSet(address token, address rateOracle, uint64 depositFee, uint32 freshPeriod)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) FilterRateParametersSet(opts *bind.FilterOpts) (*EtherfiL2ExchangeRateProviderRateParametersSetIterator, error) {

	logs, sub, err := _EtherfiL2ExchangeRateProvider.contract.FilterLogs(opts, "RateParametersSet")
	if err != nil {
		return nil, err
	}
	return &EtherfiL2ExchangeRateProviderRateParametersSetIterator{contract: _EtherfiL2ExchangeRateProvider.contract, event: "RateParametersSet", logs: logs, sub: sub}, nil
}

// WatchRateParametersSet is a free log subscription operation binding the contract event 0xe32dd0e1ba6b23ac15f09a0c455561d7dbc2ad9b22f20259edfd397ae8ca8516.
//
// Solidity: event RateParametersSet(address token, address rateOracle, uint64 depositFee, uint32 freshPeriod)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) WatchRateParametersSet(opts *bind.WatchOpts, sink chan<- *EtherfiL2ExchangeRateProviderRateParametersSet) (event.Subscription, error) {

	logs, sub, err := _EtherfiL2ExchangeRateProvider.contract.WatchLogs(opts, "RateParametersSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EtherfiL2ExchangeRateProviderRateParametersSet)
				if err := _EtherfiL2ExchangeRateProvider.contract.UnpackLog(event, "RateParametersSet", log); err != nil {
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

// ParseRateParametersSet is a log parse operation binding the contract event 0xe32dd0e1ba6b23ac15f09a0c455561d7dbc2ad9b22f20259edfd397ae8ca8516.
//
// Solidity: event RateParametersSet(address token, address rateOracle, uint64 depositFee, uint32 freshPeriod)
func (_EtherfiL2ExchangeRateProvider *EtherfiL2ExchangeRateProviderFilterer) ParseRateParametersSet(log types.Log) (*EtherfiL2ExchangeRateProviderRateParametersSet, error) {
	event := new(EtherfiL2ExchangeRateProviderRateParametersSet)
	if err := _EtherfiL2ExchangeRateProvider.contract.UnpackLog(event, "RateParametersSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
