// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package psm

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

// SparkPSMMetaData contains all meta data concerning the SparkPSM contract.
var SparkPSMMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"assetIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"assetOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"referralCode\",\"type\":\"uint256\"}],\"name\":\"swapExactIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getConversionRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// SparkPSMABI is the input ABI used to generate the binding from.
// Deprecated: Use SparkPSMMetaData.ABI instead.
var SparkPSMABI = SparkPSMMetaData.ABI

// SparkPSM is an auto generated Go binding around an Ethereum contract.
type SparkPSM struct {
	SparkPSMCaller     // Read-only binding to the contract
	SparkPSMTransactor // Write-only binding to the contract
	SparkPSMFilterer   // Log filterer for contract events
}

// SparkPSMCaller is an auto generated read-only Go binding around an Ethereum contract.
type SparkPSMCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SparkPSMTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SparkPSMTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SparkPSMFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SparkPSMFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SparkPSMSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SparkPSMSession struct {
	Contract     *SparkPSM         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SparkPSMCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SparkPSMCallerSession struct {
	Contract *SparkPSMCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// SparkPSMTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SparkPSMTransactorSession struct {
	Contract     *SparkPSMTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// SparkPSMRaw is an auto generated low-level Go binding around an Ethereum contract.
type SparkPSMRaw struct {
	Contract *SparkPSM // Generic contract binding to access the raw methods on
}

// SparkPSMCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SparkPSMCallerRaw struct {
	Contract *SparkPSMCaller // Generic read-only contract binding to access the raw methods on
}

// SparkPSMTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SparkPSMTransactorRaw struct {
	Contract *SparkPSMTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSparkPSM creates a new instance of SparkPSM, bound to a specific deployed contract.
func NewSparkPSM(address common.Address, backend bind.ContractBackend) (*SparkPSM, error) {
	contract, err := bindSparkPSM(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SparkPSM{SparkPSMCaller: SparkPSMCaller{contract: contract}, SparkPSMTransactor: SparkPSMTransactor{contract: contract}, SparkPSMFilterer: SparkPSMFilterer{contract: contract}}, nil
}

// NewSparkPSMCaller creates a new read-only instance of SparkPSM, bound to a specific deployed contract.
func NewSparkPSMCaller(address common.Address, caller bind.ContractCaller) (*SparkPSMCaller, error) {
	contract, err := bindSparkPSM(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SparkPSMCaller{contract: contract}, nil
}

// NewSparkPSMTransactor creates a new write-only instance of SparkPSM, bound to a specific deployed contract.
func NewSparkPSMTransactor(address common.Address, transactor bind.ContractTransactor) (*SparkPSMTransactor, error) {
	contract, err := bindSparkPSM(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SparkPSMTransactor{contract: contract}, nil
}

// NewSparkPSMFilterer creates a new log filterer instance of SparkPSM, bound to a specific deployed contract.
func NewSparkPSMFilterer(address common.Address, filterer bind.ContractFilterer) (*SparkPSMFilterer, error) {
	contract, err := bindSparkPSM(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SparkPSMFilterer{contract: contract}, nil
}

// bindSparkPSM binds a generic wrapper to an already deployed contract.
func bindSparkPSM(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SparkPSMMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SparkPSM *SparkPSMRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SparkPSM.Contract.SparkPSMCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SparkPSM *SparkPSMRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SparkPSM.Contract.SparkPSMTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SparkPSM *SparkPSMRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SparkPSM.Contract.SparkPSMTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SparkPSM *SparkPSMCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SparkPSM.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SparkPSM *SparkPSMTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SparkPSM.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SparkPSM *SparkPSMTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SparkPSM.Contract.contract.Transact(opts, method, params...)
}

// GetConversionRate is a free data retrieval call binding the contract method 0xf36089ec.
//
// Solidity: function getConversionRate() view returns(uint256)
func (_SparkPSM *SparkPSMCaller) GetConversionRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SparkPSM.contract.Call(opts, &out, "getConversionRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetConversionRate is a free data retrieval call binding the contract method 0xf36089ec.
//
// Solidity: function getConversionRate() view returns(uint256)
func (_SparkPSM *SparkPSMSession) GetConversionRate() (*big.Int, error) {
	return _SparkPSM.Contract.GetConversionRate(&_SparkPSM.CallOpts)
}

// GetConversionRate is a free data retrieval call binding the contract method 0xf36089ec.
//
// Solidity: function getConversionRate() view returns(uint256)
func (_SparkPSM *SparkPSMCallerSession) GetConversionRate() (*big.Int, error) {
	return _SparkPSM.Contract.GetConversionRate(&_SparkPSM.CallOpts)
}

// SwapExactIn is a paid mutator transaction binding the contract method 0x1a019e37.
//
// Solidity: function swapExactIn(address assetIn, address assetOut, uint256 amountIn, uint256 minAmountOut, address receiver, uint256 referralCode) returns(uint256 amountOut)
func (_SparkPSM *SparkPSMTransactor) SwapExactIn(opts *bind.TransactOpts, assetIn common.Address, assetOut common.Address, amountIn *big.Int, minAmountOut *big.Int, receiver common.Address, referralCode *big.Int) (*types.Transaction, error) {
	return _SparkPSM.contract.Transact(opts, "swapExactIn", assetIn, assetOut, amountIn, minAmountOut, receiver, referralCode)
}

// SwapExactIn is a paid mutator transaction binding the contract method 0x1a019e37.
//
// Solidity: function swapExactIn(address assetIn, address assetOut, uint256 amountIn, uint256 minAmountOut, address receiver, uint256 referralCode) returns(uint256 amountOut)
func (_SparkPSM *SparkPSMSession) SwapExactIn(assetIn common.Address, assetOut common.Address, amountIn *big.Int, minAmountOut *big.Int, receiver common.Address, referralCode *big.Int) (*types.Transaction, error) {
	return _SparkPSM.Contract.SwapExactIn(&_SparkPSM.TransactOpts, assetIn, assetOut, amountIn, minAmountOut, receiver, referralCode)
}

// SwapExactIn is a paid mutator transaction binding the contract method 0x1a019e37.
//
// Solidity: function swapExactIn(address assetIn, address assetOut, uint256 amountIn, uint256 minAmountOut, address receiver, uint256 referralCode) returns(uint256 amountOut)
func (_SparkPSM *SparkPSMTransactorSession) SwapExactIn(assetIn common.Address, assetOut common.Address, amountIn *big.Int, minAmountOut *big.Int, receiver common.Address, referralCode *big.Int) (*types.Transaction, error) {
	return _SparkPSM.Contract.SwapExactIn(&_SparkPSM.TransactOpts, assetIn, assetOut, amountIn, minAmountOut, receiver, referralCode)
}
