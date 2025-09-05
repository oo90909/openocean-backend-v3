// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package ekubo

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

// PoolState is an auto generated low-level Go binding around an user-defined struct.
type PoolState struct {
	SqrtRatio                     *big.Int
	Tick                          int32
	Liquidity                     *big.Int
	LastVirtualOrderExecutionTime *big.Int
	SaleRateToken0                *big.Int
	SaleRateToken1                *big.Int
	SaleRateDeltas                []TimeSaleRateInfo
}

// TimeSaleRateInfo is an auto generated low-level Go binding around an user-defined struct.
type TimeSaleRateInfo struct {
	Time           *big.Int
	SaleRateDelta0 *big.Int
	SaleRateDelta1 *big.Int
}

// EkuboTwammDataFetcherMetaData contains all meta data concerning the EkuboTwammDataFetcher contract.
var EkuboTwammDataFetcherMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"core\",\"type\":\"address\",\"internalType\":\"contractICore\"},{\"name\":\"_twamm\",\"type\":\"address\",\"internalType\":\"contractTWAMM\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"executeVirtualOrdersAndGetPoolState\",\"inputs\":[{\"name\":\"poolKey\",\"type\":\"tuple\",\"internalType\":\"structPoolKey\",\"components\":[{\"name\":\"token0\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"token1\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"config\",\"type\":\"bytes32\",\"internalType\":\"Config\"}]}],\"outputs\":[{\"name\":\"state\",\"type\":\"tuple\",\"internalType\":\"structPoolState\",\"components\":[{\"name\":\"sqrtRatio\",\"type\":\"uint96\",\"internalType\":\"SqrtRatio\"},{\"name\":\"tick\",\"type\":\"int32\",\"internalType\":\"int32\"},{\"name\":\"liquidity\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"lastVirtualOrderExecutionTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"saleRateToken0\",\"type\":\"uint112\",\"internalType\":\"uint112\"},{\"name\":\"saleRateToken1\",\"type\":\"uint112\",\"internalType\":\"uint112\"},{\"name\":\"saleRateDeltas\",\"type\":\"tuple[]\",\"internalType\":\"structTimeSaleRateInfo[]\",\"components\":[{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"saleRateDelta0\",\"type\":\"int112\",\"internalType\":\"int112\"},{\"name\":\"saleRateDelta1\",\"type\":\"int112\",\"internalType\":\"int112\"}]}]}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getPoolState\",\"inputs\":[{\"name\":\"poolKey\",\"type\":\"tuple\",\"internalType\":\"structPoolKey\",\"components\":[{\"name\":\"token0\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"token1\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"config\",\"type\":\"bytes32\",\"internalType\":\"Config\"}]}],\"outputs\":[{\"name\":\"state\",\"type\":\"tuple\",\"internalType\":\"structPoolState\",\"components\":[{\"name\":\"sqrtRatio\",\"type\":\"uint96\",\"internalType\":\"SqrtRatio\"},{\"name\":\"tick\",\"type\":\"int32\",\"internalType\":\"int32\"},{\"name\":\"liquidity\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"lastVirtualOrderExecutionTime\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"saleRateToken0\",\"type\":\"uint112\",\"internalType\":\"uint112\"},{\"name\":\"saleRateToken1\",\"type\":\"uint112\",\"internalType\":\"uint112\"},{\"name\":\"saleRateDeltas\",\"type\":\"tuple[]\",\"internalType\":\"structTimeSaleRateInfo[]\",\"components\":[{\"name\":\"time\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"saleRateDelta0\",\"type\":\"int112\",\"internalType\":\"int112\"},{\"name\":\"saleRateDelta1\",\"type\":\"int112\",\"internalType\":\"int112\"}]}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"twamm\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractTWAMM\"}],\"stateMutability\":\"view\"},{\"type\":\"error\",\"name\":\"CoreOnly\",\"inputs\":[]}]",
}

// EkuboTwammDataFetcherABI is the input ABI used to generate the binding from.
// Deprecated: Use EkuboTwammDataFetcherMetaData.ABI instead.
var EkuboTwammDataFetcherABI = EkuboTwammDataFetcherMetaData.ABI

// EkuboTwammDataFetcher is an auto generated Go binding around an Ethereum contract.
type EkuboTwammDataFetcher struct {
	EkuboTwammDataFetcherCaller     // Read-only binding to the contract
	EkuboTwammDataFetcherTransactor // Write-only binding to the contract
	EkuboTwammDataFetcherFilterer   // Log filterer for contract events
}

// EkuboTwammDataFetcherCaller is an auto generated read-only Go binding around an Ethereum contract.
type EkuboTwammDataFetcherCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EkuboTwammDataFetcherTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EkuboTwammDataFetcherTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EkuboTwammDataFetcherFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EkuboTwammDataFetcherFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EkuboTwammDataFetcherSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EkuboTwammDataFetcherSession struct {
	Contract     *EkuboTwammDataFetcher // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// EkuboTwammDataFetcherCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EkuboTwammDataFetcherCallerSession struct {
	Contract *EkuboTwammDataFetcherCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// EkuboTwammDataFetcherTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EkuboTwammDataFetcherTransactorSession struct {
	Contract     *EkuboTwammDataFetcherTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// EkuboTwammDataFetcherRaw is an auto generated low-level Go binding around an Ethereum contract.
type EkuboTwammDataFetcherRaw struct {
	Contract *EkuboTwammDataFetcher // Generic contract binding to access the raw methods on
}

// EkuboTwammDataFetcherCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EkuboTwammDataFetcherCallerRaw struct {
	Contract *EkuboTwammDataFetcherCaller // Generic read-only contract binding to access the raw methods on
}

// EkuboTwammDataFetcherTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EkuboTwammDataFetcherTransactorRaw struct {
	Contract *EkuboTwammDataFetcherTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEkuboTwammDataFetcher creates a new instance of EkuboTwammDataFetcher, bound to a specific deployed contract.
func NewEkuboTwammDataFetcher(address common.Address, backend bind.ContractBackend) (*EkuboTwammDataFetcher, error) {
	contract, err := bindEkuboTwammDataFetcher(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EkuboTwammDataFetcher{EkuboTwammDataFetcherCaller: EkuboTwammDataFetcherCaller{contract: contract}, EkuboTwammDataFetcherTransactor: EkuboTwammDataFetcherTransactor{contract: contract}, EkuboTwammDataFetcherFilterer: EkuboTwammDataFetcherFilterer{contract: contract}}, nil
}

// NewEkuboTwammDataFetcherCaller creates a new read-only instance of EkuboTwammDataFetcher, bound to a specific deployed contract.
func NewEkuboTwammDataFetcherCaller(address common.Address, caller bind.ContractCaller) (*EkuboTwammDataFetcherCaller, error) {
	contract, err := bindEkuboTwammDataFetcher(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EkuboTwammDataFetcherCaller{contract: contract}, nil
}

// NewEkuboTwammDataFetcherTransactor creates a new write-only instance of EkuboTwammDataFetcher, bound to a specific deployed contract.
func NewEkuboTwammDataFetcherTransactor(address common.Address, transactor bind.ContractTransactor) (*EkuboTwammDataFetcherTransactor, error) {
	contract, err := bindEkuboTwammDataFetcher(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EkuboTwammDataFetcherTransactor{contract: contract}, nil
}

// NewEkuboTwammDataFetcherFilterer creates a new log filterer instance of EkuboTwammDataFetcher, bound to a specific deployed contract.
func NewEkuboTwammDataFetcherFilterer(address common.Address, filterer bind.ContractFilterer) (*EkuboTwammDataFetcherFilterer, error) {
	contract, err := bindEkuboTwammDataFetcher(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EkuboTwammDataFetcherFilterer{contract: contract}, nil
}

// bindEkuboTwammDataFetcher binds a generic wrapper to an already deployed contract.
func bindEkuboTwammDataFetcher(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EkuboTwammDataFetcherMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EkuboTwammDataFetcher.Contract.EkuboTwammDataFetcherCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EkuboTwammDataFetcher.Contract.EkuboTwammDataFetcherTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EkuboTwammDataFetcher.Contract.EkuboTwammDataFetcherTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EkuboTwammDataFetcher.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EkuboTwammDataFetcher.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EkuboTwammDataFetcher.Contract.contract.Transact(opts, method, params...)
}

// GetPoolState is a free data retrieval call binding the contract method 0xf48d4d1f.
//
// Solidity: function getPoolState((address,address,bytes32) poolKey) view returns((uint96,int32,uint128,uint256,uint112,uint112,(uint256,int112,int112)[]) state)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherCaller) GetPoolState(opts *bind.CallOpts, poolKey PoolKey) (PoolState, error) {
	var out []interface{}
	err := _EkuboTwammDataFetcher.contract.Call(opts, &out, "getPoolState", poolKey)

	if err != nil {
		return *new(PoolState), err
	}

	out0 := *abi.ConvertType(out[0], new(PoolState)).(*PoolState)

	return out0, err

}

// GetPoolState is a free data retrieval call binding the contract method 0xf48d4d1f.
//
// Solidity: function getPoolState((address,address,bytes32) poolKey) view returns((uint96,int32,uint128,uint256,uint112,uint112,(uint256,int112,int112)[]) state)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherSession) GetPoolState(poolKey PoolKey) (PoolState, error) {
	return _EkuboTwammDataFetcher.Contract.GetPoolState(&_EkuboTwammDataFetcher.CallOpts, poolKey)
}

// GetPoolState is a free data retrieval call binding the contract method 0xf48d4d1f.
//
// Solidity: function getPoolState((address,address,bytes32) poolKey) view returns((uint96,int32,uint128,uint256,uint112,uint112,(uint256,int112,int112)[]) state)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherCallerSession) GetPoolState(poolKey PoolKey) (PoolState, error) {
	return _EkuboTwammDataFetcher.Contract.GetPoolState(&_EkuboTwammDataFetcher.CallOpts, poolKey)
}

// Twamm is a free data retrieval call binding the contract method 0x1406c88d.
//
// Solidity: function twamm() view returns(address)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherCaller) Twamm(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EkuboTwammDataFetcher.contract.Call(opts, &out, "twamm")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Twamm is a free data retrieval call binding the contract method 0x1406c88d.
//
// Solidity: function twamm() view returns(address)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherSession) Twamm() (common.Address, error) {
	return _EkuboTwammDataFetcher.Contract.Twamm(&_EkuboTwammDataFetcher.CallOpts)
}

// Twamm is a free data retrieval call binding the contract method 0x1406c88d.
//
// Solidity: function twamm() view returns(address)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherCallerSession) Twamm() (common.Address, error) {
	return _EkuboTwammDataFetcher.Contract.Twamm(&_EkuboTwammDataFetcher.CallOpts)
}

// ExecuteVirtualOrdersAndGetPoolState is a paid mutator transaction binding the contract method 0xb385e9e2.
//
// Solidity: function executeVirtualOrdersAndGetPoolState((address,address,bytes32) poolKey) returns((uint96,int32,uint128,uint256,uint112,uint112,(uint256,int112,int112)[]) state)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherTransactor) ExecuteVirtualOrdersAndGetPoolState(opts *bind.TransactOpts, poolKey PoolKey) (*types.Transaction, error) {
	return _EkuboTwammDataFetcher.contract.Transact(opts, "executeVirtualOrdersAndGetPoolState", poolKey)
}

// ExecuteVirtualOrdersAndGetPoolState is a paid mutator transaction binding the contract method 0xb385e9e2.
//
// Solidity: function executeVirtualOrdersAndGetPoolState((address,address,bytes32) poolKey) returns((uint96,int32,uint128,uint256,uint112,uint112,(uint256,int112,int112)[]) state)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherSession) ExecuteVirtualOrdersAndGetPoolState(poolKey PoolKey) (*types.Transaction, error) {
	return _EkuboTwammDataFetcher.Contract.ExecuteVirtualOrdersAndGetPoolState(&_EkuboTwammDataFetcher.TransactOpts, poolKey)
}

// ExecuteVirtualOrdersAndGetPoolState is a paid mutator transaction binding the contract method 0xb385e9e2.
//
// Solidity: function executeVirtualOrdersAndGetPoolState((address,address,bytes32) poolKey) returns((uint96,int32,uint128,uint256,uint112,uint112,(uint256,int112,int112)[]) state)
func (_EkuboTwammDataFetcher *EkuboTwammDataFetcherTransactorSession) ExecuteVirtualOrdersAndGetPoolState(poolKey PoolKey) (*types.Transaction, error) {
	return _EkuboTwammDataFetcher.Contract.ExecuteVirtualOrdersAndGetPoolState(&_EkuboTwammDataFetcher.TransactOpts, poolKey)
}
