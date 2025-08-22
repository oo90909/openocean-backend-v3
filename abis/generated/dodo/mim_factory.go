// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package dodo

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

// AbracadabraMIMSwapFactoryMetaData contains all meta data concerning the AbracadabraMIMSwapFactory contract.
var AbracadabraMIMSwapFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"implementation_\",\"type\":\"address\"},{\"internalType\":\"contractIFeeRateModel\",\"name\":\"maintainerFeeRateModel_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"ErrInvalidUserPoolIndex\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"clone_\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"baseToken_\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"quoteToken_\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"creator_\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lpFeeRate_\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"contractIFeeRateModel\",\"name\":\"maintainerFeeRateModel\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"i_\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"k_\",\"type\":\"uint256\"}],\"name\":\"LogCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"LogPoolAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"LogPoolRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"LogSetImplementation\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newMaintainer\",\"type\":\"address\"}],\"name\":\"LogSetMaintainer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"contractIFeeRateModel\",\"name\":\"newMaintainerFeeRateModel\",\"type\":\"address\"}],\"name\":\"LogSetMaintainerFeeRateModel\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"addPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"baseToken_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpFeeRate_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"i_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"k_\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"protocolOwnedPool_\",\"type\":\"bool\"}],\"name\":\"create\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"clone\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"getPoolCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"}],\"name\":\"getUserPoolCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"implementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maintainerFeeRateModel\",\"outputs\":[{\"internalType\":\"contractIFeeRateModel\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"poolExists\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"exists\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"base\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quote\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"pools\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pools\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"baseToken_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpFeeRate_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"i_\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"k_\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"protocolOwnedPool_\",\"type\":\"bool\"}],\"name\":\"predictDeterministicAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"poolIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"userPoolIndex\",\"type\":\"uint256\"}],\"name\":\"removePool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"implementation_\",\"type\":\"address\"}],\"name\":\"setLpImplementation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIFeeRateModel\",\"name\":\"maintainerFeeRateModel_\",\"type\":\"address\"}],\"name\":\"setMaintainerFeeRateModel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"userPools\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pools\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// AbracadabraMIMSwapFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use AbracadabraMIMSwapFactoryMetaData.ABI instead.
var AbracadabraMIMSwapFactoryABI = AbracadabraMIMSwapFactoryMetaData.ABI

// AbracadabraMIMSwapFactory is an auto generated Go binding around an Ethereum contract.
type AbracadabraMIMSwapFactory struct {
	AbracadabraMIMSwapFactoryCaller     // Read-only binding to the contract
	AbracadabraMIMSwapFactoryTransactor // Write-only binding to the contract
	AbracadabraMIMSwapFactoryFilterer   // Log filterer for contract events
}

// AbracadabraMIMSwapFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type AbracadabraMIMSwapFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbracadabraMIMSwapFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AbracadabraMIMSwapFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbracadabraMIMSwapFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AbracadabraMIMSwapFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbracadabraMIMSwapFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AbracadabraMIMSwapFactorySession struct {
	Contract     *AbracadabraMIMSwapFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts              // Call options to use throughout this session
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// AbracadabraMIMSwapFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AbracadabraMIMSwapFactoryCallerSession struct {
	Contract *AbracadabraMIMSwapFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                    // Call options to use throughout this session
}

// AbracadabraMIMSwapFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AbracadabraMIMSwapFactoryTransactorSession struct {
	Contract     *AbracadabraMIMSwapFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                    // Transaction auth options to use throughout this session
}

// AbracadabraMIMSwapFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type AbracadabraMIMSwapFactoryRaw struct {
	Contract *AbracadabraMIMSwapFactory // Generic contract binding to access the raw methods on
}

// AbracadabraMIMSwapFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AbracadabraMIMSwapFactoryCallerRaw struct {
	Contract *AbracadabraMIMSwapFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// AbracadabraMIMSwapFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AbracadabraMIMSwapFactoryTransactorRaw struct {
	Contract *AbracadabraMIMSwapFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAbracadabraMIMSwapFactory creates a new instance of AbracadabraMIMSwapFactory, bound to a specific deployed contract.
func NewAbracadabraMIMSwapFactory(address common.Address, backend bind.ContractBackend) (*AbracadabraMIMSwapFactory, error) {
	contract, err := bindAbracadabraMIMSwapFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactory{AbracadabraMIMSwapFactoryCaller: AbracadabraMIMSwapFactoryCaller{contract: contract}, AbracadabraMIMSwapFactoryTransactor: AbracadabraMIMSwapFactoryTransactor{contract: contract}, AbracadabraMIMSwapFactoryFilterer: AbracadabraMIMSwapFactoryFilterer{contract: contract}}, nil
}

// NewAbracadabraMIMSwapFactoryCaller creates a new read-only instance of AbracadabraMIMSwapFactory, bound to a specific deployed contract.
func NewAbracadabraMIMSwapFactoryCaller(address common.Address, caller bind.ContractCaller) (*AbracadabraMIMSwapFactoryCaller, error) {
	contract, err := bindAbracadabraMIMSwapFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryCaller{contract: contract}, nil
}

// NewAbracadabraMIMSwapFactoryTransactor creates a new write-only instance of AbracadabraMIMSwapFactory, bound to a specific deployed contract.
func NewAbracadabraMIMSwapFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*AbracadabraMIMSwapFactoryTransactor, error) {
	contract, err := bindAbracadabraMIMSwapFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryTransactor{contract: contract}, nil
}

// NewAbracadabraMIMSwapFactoryFilterer creates a new log filterer instance of AbracadabraMIMSwapFactory, bound to a specific deployed contract.
func NewAbracadabraMIMSwapFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*AbracadabraMIMSwapFactoryFilterer, error) {
	contract, err := bindAbracadabraMIMSwapFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryFilterer{contract: contract}, nil
}

// bindAbracadabraMIMSwapFactory binds a generic wrapper to an already deployed contract.
func bindAbracadabraMIMSwapFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AbracadabraMIMSwapFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AbracadabraMIMSwapFactory.Contract.AbracadabraMIMSwapFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.AbracadabraMIMSwapFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.AbracadabraMIMSwapFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AbracadabraMIMSwapFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.contract.Transact(opts, method, params...)
}

// GetPoolCount is a free data retrieval call binding the contract method 0xb75770bc.
//
// Solidity: function getPoolCount(address token0, address token1) view returns(uint256)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) GetPoolCount(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "getPoolCount", token0, token1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolCount is a free data retrieval call binding the contract method 0xb75770bc.
//
// Solidity: function getPoolCount(address token0, address token1) view returns(uint256)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) GetPoolCount(token0 common.Address, token1 common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapFactory.Contract.GetPoolCount(&_AbracadabraMIMSwapFactory.CallOpts, token0, token1)
}

// GetPoolCount is a free data retrieval call binding the contract method 0xb75770bc.
//
// Solidity: function getPoolCount(address token0, address token1) view returns(uint256)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) GetPoolCount(token0 common.Address, token1 common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapFactory.Contract.GetPoolCount(&_AbracadabraMIMSwapFactory.CallOpts, token0, token1)
}

// GetUserPoolCount is a free data retrieval call binding the contract method 0x5c566b2f.
//
// Solidity: function getUserPoolCount(address creator) view returns(uint256)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) GetUserPoolCount(opts *bind.CallOpts, creator common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "getUserPoolCount", creator)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUserPoolCount is a free data retrieval call binding the contract method 0x5c566b2f.
//
// Solidity: function getUserPoolCount(address creator) view returns(uint256)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) GetUserPoolCount(creator common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapFactory.Contract.GetUserPoolCount(&_AbracadabraMIMSwapFactory.CallOpts, creator)
}

// GetUserPoolCount is a free data retrieval call binding the contract method 0x5c566b2f.
//
// Solidity: function getUserPoolCount(address creator) view returns(uint256)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) GetUserPoolCount(creator common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapFactory.Contract.GetUserPoolCount(&_AbracadabraMIMSwapFactory.CallOpts, creator)
}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) Implementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "implementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) Implementation() (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.Implementation(&_AbracadabraMIMSwapFactory.CallOpts)
}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) Implementation() (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.Implementation(&_AbracadabraMIMSwapFactory.CallOpts)
}

// MaintainerFeeRateModel is a free data retrieval call binding the contract method 0x05ebbd7f.
//
// Solidity: function maintainerFeeRateModel() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) MaintainerFeeRateModel(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "maintainerFeeRateModel")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MaintainerFeeRateModel is a free data retrieval call binding the contract method 0x05ebbd7f.
//
// Solidity: function maintainerFeeRateModel() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) MaintainerFeeRateModel() (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.MaintainerFeeRateModel(&_AbracadabraMIMSwapFactory.CallOpts)
}

// MaintainerFeeRateModel is a free data retrieval call binding the contract method 0x05ebbd7f.
//
// Solidity: function maintainerFeeRateModel() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) MaintainerFeeRateModel() (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.MaintainerFeeRateModel(&_AbracadabraMIMSwapFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) Owner() (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.Owner(&_AbracadabraMIMSwapFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) Owner() (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.Owner(&_AbracadabraMIMSwapFactory.CallOpts)
}

// PoolExists is a free data retrieval call binding the contract method 0x1e1c6a07.
//
// Solidity: function poolExists(address pool) view returns(bool exists)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) PoolExists(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "poolExists", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PoolExists is a free data retrieval call binding the contract method 0x1e1c6a07.
//
// Solidity: function poolExists(address pool) view returns(bool exists)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) PoolExists(pool common.Address) (bool, error) {
	return _AbracadabraMIMSwapFactory.Contract.PoolExists(&_AbracadabraMIMSwapFactory.CallOpts, pool)
}

// PoolExists is a free data retrieval call binding the contract method 0x1e1c6a07.
//
// Solidity: function poolExists(address pool) view returns(bool exists)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) PoolExists(pool common.Address) (bool, error) {
	return _AbracadabraMIMSwapFactory.Contract.PoolExists(&_AbracadabraMIMSwapFactory.CallOpts, pool)
}

// Pools is a free data retrieval call binding the contract method 0x169c4cef.
//
// Solidity: function pools(address base, address quote, uint256 ) view returns(address pools)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) Pools(opts *bind.CallOpts, base common.Address, quote common.Address, arg2 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "pools", base, quote, arg2)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pools is a free data retrieval call binding the contract method 0x169c4cef.
//
// Solidity: function pools(address base, address quote, uint256 ) view returns(address pools)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) Pools(base common.Address, quote common.Address, arg2 *big.Int) (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.Pools(&_AbracadabraMIMSwapFactory.CallOpts, base, quote, arg2)
}

// Pools is a free data retrieval call binding the contract method 0x169c4cef.
//
// Solidity: function pools(address base, address quote, uint256 ) view returns(address pools)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) Pools(base common.Address, quote common.Address, arg2 *big.Int) (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.Pools(&_AbracadabraMIMSwapFactory.CallOpts, base, quote, arg2)
}

// PredictDeterministicAddress is a free data retrieval call binding the contract method 0xacd9e512.
//
// Solidity: function predictDeterministicAddress(address creator, address baseToken_, address quoteToken_, uint256 lpFeeRate_, uint256 i_, uint256 k_, bool protocolOwnedPool_) view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) PredictDeterministicAddress(opts *bind.CallOpts, creator common.Address, baseToken_ common.Address, quoteToken_ common.Address, lpFeeRate_ *big.Int, i_ *big.Int, k_ *big.Int, protocolOwnedPool_ bool) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "predictDeterministicAddress", creator, baseToken_, quoteToken_, lpFeeRate_, i_, k_, protocolOwnedPool_)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PredictDeterministicAddress is a free data retrieval call binding the contract method 0xacd9e512.
//
// Solidity: function predictDeterministicAddress(address creator, address baseToken_, address quoteToken_, uint256 lpFeeRate_, uint256 i_, uint256 k_, bool protocolOwnedPool_) view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) PredictDeterministicAddress(creator common.Address, baseToken_ common.Address, quoteToken_ common.Address, lpFeeRate_ *big.Int, i_ *big.Int, k_ *big.Int, protocolOwnedPool_ bool) (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.PredictDeterministicAddress(&_AbracadabraMIMSwapFactory.CallOpts, creator, baseToken_, quoteToken_, lpFeeRate_, i_, k_, protocolOwnedPool_)
}

// PredictDeterministicAddress is a free data retrieval call binding the contract method 0xacd9e512.
//
// Solidity: function predictDeterministicAddress(address creator, address baseToken_, address quoteToken_, uint256 lpFeeRate_, uint256 i_, uint256 k_, bool protocolOwnedPool_) view returns(address)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) PredictDeterministicAddress(creator common.Address, baseToken_ common.Address, quoteToken_ common.Address, lpFeeRate_ *big.Int, i_ *big.Int, k_ *big.Int, protocolOwnedPool_ bool) (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.PredictDeterministicAddress(&_AbracadabraMIMSwapFactory.CallOpts, creator, baseToken_, quoteToken_, lpFeeRate_, i_, k_, protocolOwnedPool_)
}

// UserPools is a free data retrieval call binding the contract method 0x1064aa55.
//
// Solidity: function userPools(address creator, uint256 ) view returns(address pools)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCaller) UserPools(opts *bind.CallOpts, creator common.Address, arg1 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapFactory.contract.Call(opts, &out, "userPools", creator, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UserPools is a free data retrieval call binding the contract method 0x1064aa55.
//
// Solidity: function userPools(address creator, uint256 ) view returns(address pools)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) UserPools(creator common.Address, arg1 *big.Int) (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.UserPools(&_AbracadabraMIMSwapFactory.CallOpts, creator, arg1)
}

// UserPools is a free data retrieval call binding the contract method 0x1064aa55.
//
// Solidity: function userPools(address creator, uint256 ) view returns(address pools)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryCallerSession) UserPools(creator common.Address, arg1 *big.Int) (common.Address, error) {
	return _AbracadabraMIMSwapFactory.Contract.UserPools(&_AbracadabraMIMSwapFactory.CallOpts, creator, arg1)
}

// AddPool is a paid mutator transaction binding the contract method 0x39321815.
//
// Solidity: function addPool(address creator, address baseToken, address quoteToken, address pool) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactor) AddPool(opts *bind.TransactOpts, creator common.Address, baseToken common.Address, quoteToken common.Address, pool common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.contract.Transact(opts, "addPool", creator, baseToken, quoteToken, pool)
}

// AddPool is a paid mutator transaction binding the contract method 0x39321815.
//
// Solidity: function addPool(address creator, address baseToken, address quoteToken, address pool) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) AddPool(creator common.Address, baseToken common.Address, quoteToken common.Address, pool common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.AddPool(&_AbracadabraMIMSwapFactory.TransactOpts, creator, baseToken, quoteToken, pool)
}

// AddPool is a paid mutator transaction binding the contract method 0x39321815.
//
// Solidity: function addPool(address creator, address baseToken, address quoteToken, address pool) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactorSession) AddPool(creator common.Address, baseToken common.Address, quoteToken common.Address, pool common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.AddPool(&_AbracadabraMIMSwapFactory.TransactOpts, creator, baseToken, quoteToken, pool)
}

// Create is a paid mutator transaction binding the contract method 0x6a132ea6.
//
// Solidity: function create(address baseToken_, address quoteToken_, uint256 lpFeeRate_, uint256 i_, uint256 k_, bool protocolOwnedPool_) returns(address clone)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactor) Create(opts *bind.TransactOpts, baseToken_ common.Address, quoteToken_ common.Address, lpFeeRate_ *big.Int, i_ *big.Int, k_ *big.Int, protocolOwnedPool_ bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.contract.Transact(opts, "create", baseToken_, quoteToken_, lpFeeRate_, i_, k_, protocolOwnedPool_)
}

// Create is a paid mutator transaction binding the contract method 0x6a132ea6.
//
// Solidity: function create(address baseToken_, address quoteToken_, uint256 lpFeeRate_, uint256 i_, uint256 k_, bool protocolOwnedPool_) returns(address clone)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) Create(baseToken_ common.Address, quoteToken_ common.Address, lpFeeRate_ *big.Int, i_ *big.Int, k_ *big.Int, protocolOwnedPool_ bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.Create(&_AbracadabraMIMSwapFactory.TransactOpts, baseToken_, quoteToken_, lpFeeRate_, i_, k_, protocolOwnedPool_)
}

// Create is a paid mutator transaction binding the contract method 0x6a132ea6.
//
// Solidity: function create(address baseToken_, address quoteToken_, uint256 lpFeeRate_, uint256 i_, uint256 k_, bool protocolOwnedPool_) returns(address clone)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactorSession) Create(baseToken_ common.Address, quoteToken_ common.Address, lpFeeRate_ *big.Int, i_ *big.Int, k_ *big.Int, protocolOwnedPool_ bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.Create(&_AbracadabraMIMSwapFactory.TransactOpts, baseToken_, quoteToken_, lpFeeRate_, i_, k_, protocolOwnedPool_)
}

// RemovePool is a paid mutator transaction binding the contract method 0x6b410b1c.
//
// Solidity: function removePool(address creator, address baseToken, address quoteToken, uint256 poolIndex, uint256 userPoolIndex) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactor) RemovePool(opts *bind.TransactOpts, creator common.Address, baseToken common.Address, quoteToken common.Address, poolIndex *big.Int, userPoolIndex *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.contract.Transact(opts, "removePool", creator, baseToken, quoteToken, poolIndex, userPoolIndex)
}

// RemovePool is a paid mutator transaction binding the contract method 0x6b410b1c.
//
// Solidity: function removePool(address creator, address baseToken, address quoteToken, uint256 poolIndex, uint256 userPoolIndex) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) RemovePool(creator common.Address, baseToken common.Address, quoteToken common.Address, poolIndex *big.Int, userPoolIndex *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.RemovePool(&_AbracadabraMIMSwapFactory.TransactOpts, creator, baseToken, quoteToken, poolIndex, userPoolIndex)
}

// RemovePool is a paid mutator transaction binding the contract method 0x6b410b1c.
//
// Solidity: function removePool(address creator, address baseToken, address quoteToken, uint256 poolIndex, uint256 userPoolIndex) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactorSession) RemovePool(creator common.Address, baseToken common.Address, quoteToken common.Address, poolIndex *big.Int, userPoolIndex *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.RemovePool(&_AbracadabraMIMSwapFactory.TransactOpts, creator, baseToken, quoteToken, poolIndex, userPoolIndex)
}

// SetLpImplementation is a paid mutator transaction binding the contract method 0x418e5553.
//
// Solidity: function setLpImplementation(address implementation_) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactor) SetLpImplementation(opts *bind.TransactOpts, implementation_ common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.contract.Transact(opts, "setLpImplementation", implementation_)
}

// SetLpImplementation is a paid mutator transaction binding the contract method 0x418e5553.
//
// Solidity: function setLpImplementation(address implementation_) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) SetLpImplementation(implementation_ common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.SetLpImplementation(&_AbracadabraMIMSwapFactory.TransactOpts, implementation_)
}

// SetLpImplementation is a paid mutator transaction binding the contract method 0x418e5553.
//
// Solidity: function setLpImplementation(address implementation_) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactorSession) SetLpImplementation(implementation_ common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.SetLpImplementation(&_AbracadabraMIMSwapFactory.TransactOpts, implementation_)
}

// SetMaintainerFeeRateModel is a paid mutator transaction binding the contract method 0x0b2a1289.
//
// Solidity: function setMaintainerFeeRateModel(address maintainerFeeRateModel_) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactor) SetMaintainerFeeRateModel(opts *bind.TransactOpts, maintainerFeeRateModel_ common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.contract.Transact(opts, "setMaintainerFeeRateModel", maintainerFeeRateModel_)
}

// SetMaintainerFeeRateModel is a paid mutator transaction binding the contract method 0x0b2a1289.
//
// Solidity: function setMaintainerFeeRateModel(address maintainerFeeRateModel_) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) SetMaintainerFeeRateModel(maintainerFeeRateModel_ common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.SetMaintainerFeeRateModel(&_AbracadabraMIMSwapFactory.TransactOpts, maintainerFeeRateModel_)
}

// SetMaintainerFeeRateModel is a paid mutator transaction binding the contract method 0x0b2a1289.
//
// Solidity: function setMaintainerFeeRateModel(address maintainerFeeRateModel_) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactorSession) SetMaintainerFeeRateModel(maintainerFeeRateModel_ common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.SetMaintainerFeeRateModel(&_AbracadabraMIMSwapFactory.TransactOpts, maintainerFeeRateModel_)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.TransferOwnership(&_AbracadabraMIMSwapFactory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapFactory.Contract.TransferOwnership(&_AbracadabraMIMSwapFactory.TransactOpts, newOwner)
}

// AbracadabraMIMSwapFactoryLogCreatedIterator is returned from FilterLogCreated and is used to iterate over the raw logs and unpacked data for LogCreated events raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogCreatedIterator struct {
	Event *AbracadabraMIMSwapFactoryLogCreated // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapFactoryLogCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapFactoryLogCreated)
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
		it.Event = new(AbracadabraMIMSwapFactoryLogCreated)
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
func (it *AbracadabraMIMSwapFactoryLogCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapFactoryLogCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapFactoryLogCreated represents a LogCreated event raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogCreated struct {
	Clone                  common.Address
	BaseToken              common.Address
	QuoteToken             common.Address
	Creator                common.Address
	LpFeeRate              *big.Int
	MaintainerFeeRateModel common.Address
	I                      *big.Int
	K                      *big.Int
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterLogCreated is a free log retrieval operation binding the contract event 0xc0371924917ad48983df9313c3f6b5578e37984a16958921134adb07ce6df450.
//
// Solidity: event LogCreated(address clone_, address indexed baseToken_, address indexed quoteToken_, address indexed creator_, uint256 lpFeeRate_, address maintainerFeeRateModel, uint256 i_, uint256 k_)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) FilterLogCreated(opts *bind.FilterOpts, baseToken_ []common.Address, quoteToken_ []common.Address, creator_ []common.Address) (*AbracadabraMIMSwapFactoryLogCreatedIterator, error) {

	var baseToken_Rule []interface{}
	for _, baseToken_Item := range baseToken_ {
		baseToken_Rule = append(baseToken_Rule, baseToken_Item)
	}
	var quoteToken_Rule []interface{}
	for _, quoteToken_Item := range quoteToken_ {
		quoteToken_Rule = append(quoteToken_Rule, quoteToken_Item)
	}
	var creator_Rule []interface{}
	for _, creator_Item := range creator_ {
		creator_Rule = append(creator_Rule, creator_Item)
	}

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.FilterLogs(opts, "LogCreated", baseToken_Rule, quoteToken_Rule, creator_Rule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryLogCreatedIterator{contract: _AbracadabraMIMSwapFactory.contract, event: "LogCreated", logs: logs, sub: sub}, nil
}

// WatchLogCreated is a free log subscription operation binding the contract event 0xc0371924917ad48983df9313c3f6b5578e37984a16958921134adb07ce6df450.
//
// Solidity: event LogCreated(address clone_, address indexed baseToken_, address indexed quoteToken_, address indexed creator_, uint256 lpFeeRate_, address maintainerFeeRateModel, uint256 i_, uint256 k_)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) WatchLogCreated(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapFactoryLogCreated, baseToken_ []common.Address, quoteToken_ []common.Address, creator_ []common.Address) (event.Subscription, error) {

	var baseToken_Rule []interface{}
	for _, baseToken_Item := range baseToken_ {
		baseToken_Rule = append(baseToken_Rule, baseToken_Item)
	}
	var quoteToken_Rule []interface{}
	for _, quoteToken_Item := range quoteToken_ {
		quoteToken_Rule = append(quoteToken_Rule, quoteToken_Item)
	}
	var creator_Rule []interface{}
	for _, creator_Item := range creator_ {
		creator_Rule = append(creator_Rule, creator_Item)
	}

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.WatchLogs(opts, "LogCreated", baseToken_Rule, quoteToken_Rule, creator_Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapFactoryLogCreated)
				if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogCreated", log); err != nil {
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

// ParseLogCreated is a log parse operation binding the contract event 0xc0371924917ad48983df9313c3f6b5578e37984a16958921134adb07ce6df450.
//
// Solidity: event LogCreated(address clone_, address indexed baseToken_, address indexed quoteToken_, address indexed creator_, uint256 lpFeeRate_, address maintainerFeeRateModel, uint256 i_, uint256 k_)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) ParseLogCreated(log types.Log) (*AbracadabraMIMSwapFactoryLogCreated, error) {
	event := new(AbracadabraMIMSwapFactoryLogCreated)
	if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapFactoryLogPoolAddedIterator is returned from FilterLogPoolAdded and is used to iterate over the raw logs and unpacked data for LogPoolAdded events raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogPoolAddedIterator struct {
	Event *AbracadabraMIMSwapFactoryLogPoolAdded // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapFactoryLogPoolAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapFactoryLogPoolAdded)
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
		it.Event = new(AbracadabraMIMSwapFactoryLogPoolAdded)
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
func (it *AbracadabraMIMSwapFactoryLogPoolAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapFactoryLogPoolAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapFactoryLogPoolAdded represents a LogPoolAdded event raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogPoolAdded struct {
	BaseToken  common.Address
	QuoteToken common.Address
	Creator    common.Address
	Pool       common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterLogPoolAdded is a free log retrieval operation binding the contract event 0x3a0142a55cb5c03d6ec6995962473065c9417825d3c8af7f27235b588ce81bb9.
//
// Solidity: event LogPoolAdded(address baseToken, address quoteToken, address creator, address pool)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) FilterLogPoolAdded(opts *bind.FilterOpts) (*AbracadabraMIMSwapFactoryLogPoolAddedIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.FilterLogs(opts, "LogPoolAdded")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryLogPoolAddedIterator{contract: _AbracadabraMIMSwapFactory.contract, event: "LogPoolAdded", logs: logs, sub: sub}, nil
}

// WatchLogPoolAdded is a free log subscription operation binding the contract event 0x3a0142a55cb5c03d6ec6995962473065c9417825d3c8af7f27235b588ce81bb9.
//
// Solidity: event LogPoolAdded(address baseToken, address quoteToken, address creator, address pool)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) WatchLogPoolAdded(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapFactoryLogPoolAdded) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.WatchLogs(opts, "LogPoolAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapFactoryLogPoolAdded)
				if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogPoolAdded", log); err != nil {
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

// ParseLogPoolAdded is a log parse operation binding the contract event 0x3a0142a55cb5c03d6ec6995962473065c9417825d3c8af7f27235b588ce81bb9.
//
// Solidity: event LogPoolAdded(address baseToken, address quoteToken, address creator, address pool)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) ParseLogPoolAdded(log types.Log) (*AbracadabraMIMSwapFactoryLogPoolAdded, error) {
	event := new(AbracadabraMIMSwapFactoryLogPoolAdded)
	if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogPoolAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapFactoryLogPoolRemovedIterator is returned from FilterLogPoolRemoved and is used to iterate over the raw logs and unpacked data for LogPoolRemoved events raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogPoolRemovedIterator struct {
	Event *AbracadabraMIMSwapFactoryLogPoolRemoved // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapFactoryLogPoolRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapFactoryLogPoolRemoved)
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
		it.Event = new(AbracadabraMIMSwapFactoryLogPoolRemoved)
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
func (it *AbracadabraMIMSwapFactoryLogPoolRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapFactoryLogPoolRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapFactoryLogPoolRemoved represents a LogPoolRemoved event raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogPoolRemoved struct {
	Pool common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterLogPoolRemoved is a free log retrieval operation binding the contract event 0x5d7712c36bdfc3bca1438e4cea4c7e97eef709faa85312e2ecadfc7625662da7.
//
// Solidity: event LogPoolRemoved(address pool)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) FilterLogPoolRemoved(opts *bind.FilterOpts) (*AbracadabraMIMSwapFactoryLogPoolRemovedIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.FilterLogs(opts, "LogPoolRemoved")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryLogPoolRemovedIterator{contract: _AbracadabraMIMSwapFactory.contract, event: "LogPoolRemoved", logs: logs, sub: sub}, nil
}

// WatchLogPoolRemoved is a free log subscription operation binding the contract event 0x5d7712c36bdfc3bca1438e4cea4c7e97eef709faa85312e2ecadfc7625662da7.
//
// Solidity: event LogPoolRemoved(address pool)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) WatchLogPoolRemoved(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapFactoryLogPoolRemoved) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.WatchLogs(opts, "LogPoolRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapFactoryLogPoolRemoved)
				if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogPoolRemoved", log); err != nil {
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

// ParseLogPoolRemoved is a log parse operation binding the contract event 0x5d7712c36bdfc3bca1438e4cea4c7e97eef709faa85312e2ecadfc7625662da7.
//
// Solidity: event LogPoolRemoved(address pool)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) ParseLogPoolRemoved(log types.Log) (*AbracadabraMIMSwapFactoryLogPoolRemoved, error) {
	event := new(AbracadabraMIMSwapFactoryLogPoolRemoved)
	if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogPoolRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapFactoryLogSetImplementationIterator is returned from FilterLogSetImplementation and is used to iterate over the raw logs and unpacked data for LogSetImplementation events raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogSetImplementationIterator struct {
	Event *AbracadabraMIMSwapFactoryLogSetImplementation // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapFactoryLogSetImplementationIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapFactoryLogSetImplementation)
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
		it.Event = new(AbracadabraMIMSwapFactoryLogSetImplementation)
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
func (it *AbracadabraMIMSwapFactoryLogSetImplementationIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapFactoryLogSetImplementationIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapFactoryLogSetImplementation represents a LogSetImplementation event raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogSetImplementation struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterLogSetImplementation is a free log retrieval operation binding the contract event 0xe190d5230be174641dff75247b2c204ca1083d2b41042d81c5ab5d7c08713648.
//
// Solidity: event LogSetImplementation(address indexed implementation)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) FilterLogSetImplementation(opts *bind.FilterOpts, implementation []common.Address) (*AbracadabraMIMSwapFactoryLogSetImplementationIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.FilterLogs(opts, "LogSetImplementation", implementationRule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryLogSetImplementationIterator{contract: _AbracadabraMIMSwapFactory.contract, event: "LogSetImplementation", logs: logs, sub: sub}, nil
}

// WatchLogSetImplementation is a free log subscription operation binding the contract event 0xe190d5230be174641dff75247b2c204ca1083d2b41042d81c5ab5d7c08713648.
//
// Solidity: event LogSetImplementation(address indexed implementation)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) WatchLogSetImplementation(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapFactoryLogSetImplementation, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.WatchLogs(opts, "LogSetImplementation", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapFactoryLogSetImplementation)
				if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogSetImplementation", log); err != nil {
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

// ParseLogSetImplementation is a log parse operation binding the contract event 0xe190d5230be174641dff75247b2c204ca1083d2b41042d81c5ab5d7c08713648.
//
// Solidity: event LogSetImplementation(address indexed implementation)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) ParseLogSetImplementation(log types.Log) (*AbracadabraMIMSwapFactoryLogSetImplementation, error) {
	event := new(AbracadabraMIMSwapFactoryLogSetImplementation)
	if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogSetImplementation", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapFactoryLogSetMaintainerIterator is returned from FilterLogSetMaintainer and is used to iterate over the raw logs and unpacked data for LogSetMaintainer events raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogSetMaintainerIterator struct {
	Event *AbracadabraMIMSwapFactoryLogSetMaintainer // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapFactoryLogSetMaintainerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapFactoryLogSetMaintainer)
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
		it.Event = new(AbracadabraMIMSwapFactoryLogSetMaintainer)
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
func (it *AbracadabraMIMSwapFactoryLogSetMaintainerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapFactoryLogSetMaintainerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapFactoryLogSetMaintainer represents a LogSetMaintainer event raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogSetMaintainer struct {
	NewMaintainer common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterLogSetMaintainer is a free log retrieval operation binding the contract event 0x2e3247301ffb363be1fe0356d6141da1ca7d6ce49d4e5885ab8bfa39c5f5d597.
//
// Solidity: event LogSetMaintainer(address indexed newMaintainer)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) FilterLogSetMaintainer(opts *bind.FilterOpts, newMaintainer []common.Address) (*AbracadabraMIMSwapFactoryLogSetMaintainerIterator, error) {

	var newMaintainerRule []interface{}
	for _, newMaintainerItem := range newMaintainer {
		newMaintainerRule = append(newMaintainerRule, newMaintainerItem)
	}

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.FilterLogs(opts, "LogSetMaintainer", newMaintainerRule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryLogSetMaintainerIterator{contract: _AbracadabraMIMSwapFactory.contract, event: "LogSetMaintainer", logs: logs, sub: sub}, nil
}

// WatchLogSetMaintainer is a free log subscription operation binding the contract event 0x2e3247301ffb363be1fe0356d6141da1ca7d6ce49d4e5885ab8bfa39c5f5d597.
//
// Solidity: event LogSetMaintainer(address indexed newMaintainer)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) WatchLogSetMaintainer(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapFactoryLogSetMaintainer, newMaintainer []common.Address) (event.Subscription, error) {

	var newMaintainerRule []interface{}
	for _, newMaintainerItem := range newMaintainer {
		newMaintainerRule = append(newMaintainerRule, newMaintainerItem)
	}

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.WatchLogs(opts, "LogSetMaintainer", newMaintainerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapFactoryLogSetMaintainer)
				if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogSetMaintainer", log); err != nil {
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

// ParseLogSetMaintainer is a log parse operation binding the contract event 0x2e3247301ffb363be1fe0356d6141da1ca7d6ce49d4e5885ab8bfa39c5f5d597.
//
// Solidity: event LogSetMaintainer(address indexed newMaintainer)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) ParseLogSetMaintainer(log types.Log) (*AbracadabraMIMSwapFactoryLogSetMaintainer, error) {
	event := new(AbracadabraMIMSwapFactoryLogSetMaintainer)
	if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogSetMaintainer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModelIterator is returned from FilterLogSetMaintainerFeeRateModel and is used to iterate over the raw logs and unpacked data for LogSetMaintainerFeeRateModel events raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModelIterator struct {
	Event *AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModelIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel)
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
		it.Event = new(AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel)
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
func (it *AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModelIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModelIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel represents a LogSetMaintainerFeeRateModel event raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel struct {
	NewMaintainerFeeRateModel common.Address
	Raw                       types.Log // Blockchain specific contextual infos
}

// FilterLogSetMaintainerFeeRateModel is a free log retrieval operation binding the contract event 0x90a4580e7588b2af6f1febc272f3cf73d1c81ced5fd1e09d88da7901a375e948.
//
// Solidity: event LogSetMaintainerFeeRateModel(address newMaintainerFeeRateModel)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) FilterLogSetMaintainerFeeRateModel(opts *bind.FilterOpts) (*AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModelIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.FilterLogs(opts, "LogSetMaintainerFeeRateModel")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModelIterator{contract: _AbracadabraMIMSwapFactory.contract, event: "LogSetMaintainerFeeRateModel", logs: logs, sub: sub}, nil
}

// WatchLogSetMaintainerFeeRateModel is a free log subscription operation binding the contract event 0x90a4580e7588b2af6f1febc272f3cf73d1c81ced5fd1e09d88da7901a375e948.
//
// Solidity: event LogSetMaintainerFeeRateModel(address newMaintainerFeeRateModel)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) WatchLogSetMaintainerFeeRateModel(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.WatchLogs(opts, "LogSetMaintainerFeeRateModel")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel)
				if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogSetMaintainerFeeRateModel", log); err != nil {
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

// ParseLogSetMaintainerFeeRateModel is a log parse operation binding the contract event 0x90a4580e7588b2af6f1febc272f3cf73d1c81ced5fd1e09d88da7901a375e948.
//
// Solidity: event LogSetMaintainerFeeRateModel(address newMaintainerFeeRateModel)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) ParseLogSetMaintainerFeeRateModel(log types.Log) (*AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel, error) {
	event := new(AbracadabraMIMSwapFactoryLogSetMaintainerFeeRateModel)
	if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "LogSetMaintainerFeeRateModel", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryOwnershipTransferredIterator struct {
	Event *AbracadabraMIMSwapFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapFactoryOwnershipTransferred)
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
		it.Event = new(AbracadabraMIMSwapFactoryOwnershipTransferred)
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
func (it *AbracadabraMIMSwapFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the AbracadabraMIMSwapFactory contract.
type AbracadabraMIMSwapFactoryOwnershipTransferred struct {
	User     common.Address
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, user []common.Address, newOwner []common.Address) (*AbracadabraMIMSwapFactoryOwnershipTransferredIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.FilterLogs(opts, "OwnershipTransferred", userRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapFactoryOwnershipTransferredIterator{contract: _AbracadabraMIMSwapFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapFactoryOwnershipTransferred, user []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AbracadabraMIMSwapFactory.contract.WatchLogs(opts, "OwnershipTransferred", userRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapFactoryOwnershipTransferred)
				if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_AbracadabraMIMSwapFactory *AbracadabraMIMSwapFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*AbracadabraMIMSwapFactoryOwnershipTransferred, error) {
	event := new(AbracadabraMIMSwapFactoryOwnershipTransferred)
	if err := _AbracadabraMIMSwapFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
