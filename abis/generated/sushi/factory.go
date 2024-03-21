// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package sushi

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

// TridentFactoryMetaData contains all meta data concerning the TridentFactory contract.
var TridentFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_masterDeployer\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"InvalidTokenOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnauthorisedDeployer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"configAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"_deployData\",\"type\":\"bytes\"}],\"name\":\"deployPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"name\":\"getPools\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"pairPools\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"masterDeployer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"pools\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"poolsCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// TridentFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use TridentFactoryMetaData.ABI instead.
var TridentFactoryABI = TridentFactoryMetaData.ABI

// TridentFactory is an auto generated Go binding around an Ethereum contract.
type TridentFactory struct {
	TridentFactoryCaller     // Read-only binding to the contract
	TridentFactoryTransactor // Write-only binding to the contract
	TridentFactoryFilterer   // Log filterer for contract events
}

// TridentFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type TridentFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TridentFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TridentFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TridentFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TridentFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TridentFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TridentFactorySession struct {
	Contract     *TridentFactory   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TridentFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TridentFactoryCallerSession struct {
	Contract *TridentFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// TridentFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TridentFactoryTransactorSession struct {
	Contract     *TridentFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// TridentFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type TridentFactoryRaw struct {
	Contract *TridentFactory // Generic contract binding to access the raw methods on
}

// TridentFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TridentFactoryCallerRaw struct {
	Contract *TridentFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// TridentFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TridentFactoryTransactorRaw struct {
	Contract *TridentFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTridentFactory creates a new instance of TridentFactory, bound to a specific deployed contract.
func NewTridentFactory(address common.Address, backend bind.ContractBackend) (*TridentFactory, error) {
	contract, err := bindTridentFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TridentFactory{TridentFactoryCaller: TridentFactoryCaller{contract: contract}, TridentFactoryTransactor: TridentFactoryTransactor{contract: contract}, TridentFactoryFilterer: TridentFactoryFilterer{contract: contract}}, nil
}

// NewTridentFactoryCaller creates a new read-only instance of TridentFactory, bound to a specific deployed contract.
func NewTridentFactoryCaller(address common.Address, caller bind.ContractCaller) (*TridentFactoryCaller, error) {
	contract, err := bindTridentFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TridentFactoryCaller{contract: contract}, nil
}

// NewTridentFactoryTransactor creates a new write-only instance of TridentFactory, bound to a specific deployed contract.
func NewTridentFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*TridentFactoryTransactor, error) {
	contract, err := bindTridentFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TridentFactoryTransactor{contract: contract}, nil
}

// NewTridentFactoryFilterer creates a new log filterer instance of TridentFactory, bound to a specific deployed contract.
func NewTridentFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*TridentFactoryFilterer, error) {
	contract, err := bindTridentFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TridentFactoryFilterer{contract: contract}, nil
}

// bindTridentFactory binds a generic wrapper to an already deployed contract.
func bindTridentFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TridentFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TridentFactory *TridentFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TridentFactory.Contract.TridentFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TridentFactory *TridentFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TridentFactory.Contract.TridentFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TridentFactory *TridentFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TridentFactory.Contract.TridentFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TridentFactory *TridentFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TridentFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TridentFactory *TridentFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TridentFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TridentFactory *TridentFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TridentFactory.Contract.contract.Transact(opts, method, params...)
}

// ConfigAddress is a free data retrieval call binding the contract method 0xf6ab6d99.
//
// Solidity: function configAddress(bytes32 ) view returns(address)
func (_TridentFactory *TridentFactoryCaller) ConfigAddress(opts *bind.CallOpts, arg0 [32]byte) (common.Address, error) {
	var out []interface{}
	err := _TridentFactory.contract.Call(opts, &out, "configAddress", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ConfigAddress is a free data retrieval call binding the contract method 0xf6ab6d99.
//
// Solidity: function configAddress(bytes32 ) view returns(address)
func (_TridentFactory *TridentFactorySession) ConfigAddress(arg0 [32]byte) (common.Address, error) {
	return _TridentFactory.Contract.ConfigAddress(&_TridentFactory.CallOpts, arg0)
}

// ConfigAddress is a free data retrieval call binding the contract method 0xf6ab6d99.
//
// Solidity: function configAddress(bytes32 ) view returns(address)
func (_TridentFactory *TridentFactoryCallerSession) ConfigAddress(arg0 [32]byte) (common.Address, error) {
	return _TridentFactory.Contract.ConfigAddress(&_TridentFactory.CallOpts, arg0)
}

// GetPools is a free data retrieval call binding the contract method 0x71a25812.
//
// Solidity: function getPools(address token0, address token1, uint256 startIndex, uint256 count) view returns(address[] pairPools)
func (_TridentFactory *TridentFactoryCaller) GetPools(opts *bind.CallOpts, token0 common.Address, token1 common.Address, startIndex *big.Int, count *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _TridentFactory.contract.Call(opts, &out, "getPools", token0, token1, startIndex, count)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetPools is a free data retrieval call binding the contract method 0x71a25812.
//
// Solidity: function getPools(address token0, address token1, uint256 startIndex, uint256 count) view returns(address[] pairPools)
func (_TridentFactory *TridentFactorySession) GetPools(token0 common.Address, token1 common.Address, startIndex *big.Int, count *big.Int) ([]common.Address, error) {
	return _TridentFactory.Contract.GetPools(&_TridentFactory.CallOpts, token0, token1, startIndex, count)
}

// GetPools is a free data retrieval call binding the contract method 0x71a25812.
//
// Solidity: function getPools(address token0, address token1, uint256 startIndex, uint256 count) view returns(address[] pairPools)
func (_TridentFactory *TridentFactoryCallerSession) GetPools(token0 common.Address, token1 common.Address, startIndex *big.Int, count *big.Int) ([]common.Address, error) {
	return _TridentFactory.Contract.GetPools(&_TridentFactory.CallOpts, token0, token1, startIndex, count)
}

// MasterDeployer is a free data retrieval call binding the contract method 0xcf58879a.
//
// Solidity: function masterDeployer() view returns(address)
func (_TridentFactory *TridentFactoryCaller) MasterDeployer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _TridentFactory.contract.Call(opts, &out, "masterDeployer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MasterDeployer is a free data retrieval call binding the contract method 0xcf58879a.
//
// Solidity: function masterDeployer() view returns(address)
func (_TridentFactory *TridentFactorySession) MasterDeployer() (common.Address, error) {
	return _TridentFactory.Contract.MasterDeployer(&_TridentFactory.CallOpts)
}

// MasterDeployer is a free data retrieval call binding the contract method 0xcf58879a.
//
// Solidity: function masterDeployer() view returns(address)
func (_TridentFactory *TridentFactoryCallerSession) MasterDeployer() (common.Address, error) {
	return _TridentFactory.Contract.MasterDeployer(&_TridentFactory.CallOpts)
}

// Pools is a free data retrieval call binding the contract method 0x169c4cef.
//
// Solidity: function pools(address , address , uint256 ) view returns(address)
func (_TridentFactory *TridentFactoryCaller) Pools(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _TridentFactory.contract.Call(opts, &out, "pools", arg0, arg1, arg2)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pools is a free data retrieval call binding the contract method 0x169c4cef.
//
// Solidity: function pools(address , address , uint256 ) view returns(address)
func (_TridentFactory *TridentFactorySession) Pools(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _TridentFactory.Contract.Pools(&_TridentFactory.CallOpts, arg0, arg1, arg2)
}

// Pools is a free data retrieval call binding the contract method 0x169c4cef.
//
// Solidity: function pools(address , address , uint256 ) view returns(address)
func (_TridentFactory *TridentFactoryCallerSession) Pools(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _TridentFactory.Contract.Pools(&_TridentFactory.CallOpts, arg0, arg1, arg2)
}

// PoolsCount is a free data retrieval call binding the contract method 0x5bc93d6c.
//
// Solidity: function poolsCount(address token0, address token1) view returns(uint256 count)
func (_TridentFactory *TridentFactoryCaller) PoolsCount(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _TridentFactory.contract.Call(opts, &out, "poolsCount", token0, token1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolsCount is a free data retrieval call binding the contract method 0x5bc93d6c.
//
// Solidity: function poolsCount(address token0, address token1) view returns(uint256 count)
func (_TridentFactory *TridentFactorySession) PoolsCount(token0 common.Address, token1 common.Address) (*big.Int, error) {
	return _TridentFactory.Contract.PoolsCount(&_TridentFactory.CallOpts, token0, token1)
}

// PoolsCount is a free data retrieval call binding the contract method 0x5bc93d6c.
//
// Solidity: function poolsCount(address token0, address token1) view returns(uint256 count)
func (_TridentFactory *TridentFactoryCallerSession) PoolsCount(token0 common.Address, token1 common.Address) (*big.Int, error) {
	return _TridentFactory.Contract.PoolsCount(&_TridentFactory.CallOpts, token0, token1)
}

// DeployPool is a paid mutator transaction binding the contract method 0x27c3cae1.
//
// Solidity: function deployPool(bytes _deployData) returns(address pool)
func (_TridentFactory *TridentFactoryTransactor) DeployPool(opts *bind.TransactOpts, _deployData []byte) (*types.Transaction, error) {
	return _TridentFactory.contract.Transact(opts, "deployPool", _deployData)
}

// DeployPool is a paid mutator transaction binding the contract method 0x27c3cae1.
//
// Solidity: function deployPool(bytes _deployData) returns(address pool)
func (_TridentFactory *TridentFactorySession) DeployPool(_deployData []byte) (*types.Transaction, error) {
	return _TridentFactory.Contract.DeployPool(&_TridentFactory.TransactOpts, _deployData)
}

// DeployPool is a paid mutator transaction binding the contract method 0x27c3cae1.
//
// Solidity: function deployPool(bytes _deployData) returns(address pool)
func (_TridentFactory *TridentFactoryTransactorSession) DeployPool(_deployData []byte) (*types.Transaction, error) {
	return _TridentFactory.Contract.DeployPool(&_TridentFactory.TransactOpts, _deployData)
}
