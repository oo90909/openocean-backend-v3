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

// MeshFactoryMetaData contains all meta data concerning the MeshFactory contract.
var MeshFactoryMetaData = &bind.MetaData{
	ABI: "[{\"constant\":true,\"inputs\":[{\"name\":\"idx\",\"type\":\"uint256\"}],\"name\":\"getPoolAddress\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"idx\",\"type\":\"uint256\"}],\"name\":\"allPairs\",\"outputs\":[{\"name\":\"pair\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"token\",\"type\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\"},{\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"createETHPool\",\"outputs\":[],\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"name\":\"\",\"type\":\"string\"}],\"payable\":false,\"stateMutability\":\"pure\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"allPairsLength\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getExchangeImplementation\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"implementation\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_nextOwner\",\"type\":\"address\"}],\"name\":\"changeNextOwner\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"changeOwner\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"nextOwner\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_newExImp\",\"type\":\"address\"}],\"name\":\"_setExchangeImplementation\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"}],\"name\":\"poolExist\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getPoolCount\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"entered\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"pools\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"WETH\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"token0\",\"type\":\"address\"},{\"name\":\"amount0\",\"type\":\"uint256\"},{\"name\":\"token1\",\"type\":\"address\"},{\"name\":\"amount1\",\"type\":\"uint256\"},{\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"createTokenPool\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"createFee\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_newImp\",\"type\":\"address\"}],\"name\":\"_setImplementation\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_router\",\"type\":\"address\"}],\"name\":\"setRouter\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"exchangeImplementation\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"tokenA\",\"type\":\"address\"},{\"name\":\"tokenB\",\"type\":\"address\"}],\"name\":\"getPair\",\"outputs\":[{\"name\":\"pair\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_createFee\",\"type\":\"uint256\"}],\"name\":\"changeCreateFee\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"token0\",\"type\":\"address\"},{\"name\":\"token1\",\"type\":\"address\"},{\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"changePoolFee\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"mesh\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"router\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"\",\"type\":\"address\"},{\"name\":\"\",\"type\":\"address\"}],\"name\":\"tokenToPool\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"_createFee\",\"type\":\"uint256\"}],\"name\":\"ChangeCreateFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"nextOwner\",\"type\":\"address\"}],\"name\":\"ChangeNextOwner\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ChangeOwner\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"router\",\"type\":\"address\"}],\"name\":\"SetRouter\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"exchange\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"exid\",\"type\":\"uint256\"}],\"name\":\"CreatePool\",\"type\":\"event\"}]",
}

// MeshFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use MeshFactoryMetaData.ABI instead.
var MeshFactoryABI = MeshFactoryMetaData.ABI

// MeshFactory is an auto generated Go binding around an Ethereum contract.
type MeshFactory struct {
	MeshFactoryCaller     // Read-only binding to the contract
	MeshFactoryTransactor // Write-only binding to the contract
	MeshFactoryFilterer   // Log filterer for contract events
}

// MeshFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type MeshFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MeshFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MeshFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MeshFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MeshFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MeshFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MeshFactorySession struct {
	Contract     *MeshFactory      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MeshFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MeshFactoryCallerSession struct {
	Contract *MeshFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// MeshFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MeshFactoryTransactorSession struct {
	Contract     *MeshFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// MeshFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type MeshFactoryRaw struct {
	Contract *MeshFactory // Generic contract binding to access the raw methods on
}

// MeshFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MeshFactoryCallerRaw struct {
	Contract *MeshFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// MeshFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MeshFactoryTransactorRaw struct {
	Contract *MeshFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMeshFactory creates a new instance of MeshFactory, bound to a specific deployed contract.
func NewMeshFactory(address common.Address, backend bind.ContractBackend) (*MeshFactory, error) {
	contract, err := bindMeshFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MeshFactory{MeshFactoryCaller: MeshFactoryCaller{contract: contract}, MeshFactoryTransactor: MeshFactoryTransactor{contract: contract}, MeshFactoryFilterer: MeshFactoryFilterer{contract: contract}}, nil
}

// NewMeshFactoryCaller creates a new read-only instance of MeshFactory, bound to a specific deployed contract.
func NewMeshFactoryCaller(address common.Address, caller bind.ContractCaller) (*MeshFactoryCaller, error) {
	contract, err := bindMeshFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MeshFactoryCaller{contract: contract}, nil
}

// NewMeshFactoryTransactor creates a new write-only instance of MeshFactory, bound to a specific deployed contract.
func NewMeshFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*MeshFactoryTransactor, error) {
	contract, err := bindMeshFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MeshFactoryTransactor{contract: contract}, nil
}

// NewMeshFactoryFilterer creates a new log filterer instance of MeshFactory, bound to a specific deployed contract.
func NewMeshFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*MeshFactoryFilterer, error) {
	contract, err := bindMeshFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MeshFactoryFilterer{contract: contract}, nil
}

// bindMeshFactory binds a generic wrapper to an already deployed contract.
func bindMeshFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MeshFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MeshFactory *MeshFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MeshFactory.Contract.MeshFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MeshFactory *MeshFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshFactory.Contract.MeshFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MeshFactory *MeshFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MeshFactory.Contract.MeshFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MeshFactory *MeshFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MeshFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MeshFactory *MeshFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MeshFactory *MeshFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MeshFactory.Contract.contract.Transact(opts, method, params...)
}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_MeshFactory *MeshFactoryCaller) WETH(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "WETH")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_MeshFactory *MeshFactorySession) WETH() (common.Address, error) {
	return _MeshFactory.Contract.WETH(&_MeshFactory.CallOpts)
}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) WETH() (common.Address, error) {
	return _MeshFactory.Contract.WETH(&_MeshFactory.CallOpts)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 idx) view returns(address pair)
func (_MeshFactory *MeshFactoryCaller) AllPairs(opts *bind.CallOpts, idx *big.Int) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "allPairs", idx)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 idx) view returns(address pair)
func (_MeshFactory *MeshFactorySession) AllPairs(idx *big.Int) (common.Address, error) {
	return _MeshFactory.Contract.AllPairs(&_MeshFactory.CallOpts, idx)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 idx) view returns(address pair)
func (_MeshFactory *MeshFactoryCallerSession) AllPairs(idx *big.Int) (common.Address, error) {
	return _MeshFactory.Contract.AllPairs(&_MeshFactory.CallOpts, idx)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_MeshFactory *MeshFactoryCaller) AllPairsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "allPairsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_MeshFactory *MeshFactorySession) AllPairsLength() (*big.Int, error) {
	return _MeshFactory.Contract.AllPairsLength(&_MeshFactory.CallOpts)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_MeshFactory *MeshFactoryCallerSession) AllPairsLength() (*big.Int, error) {
	return _MeshFactory.Contract.AllPairsLength(&_MeshFactory.CallOpts)
}

// CreateFee is a free data retrieval call binding the contract method 0xb2db919b.
//
// Solidity: function createFee() view returns(uint256)
func (_MeshFactory *MeshFactoryCaller) CreateFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "createFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CreateFee is a free data retrieval call binding the contract method 0xb2db919b.
//
// Solidity: function createFee() view returns(uint256)
func (_MeshFactory *MeshFactorySession) CreateFee() (*big.Int, error) {
	return _MeshFactory.Contract.CreateFee(&_MeshFactory.CallOpts)
}

// CreateFee is a free data retrieval call binding the contract method 0xb2db919b.
//
// Solidity: function createFee() view returns(uint256)
func (_MeshFactory *MeshFactoryCallerSession) CreateFee() (*big.Int, error) {
	return _MeshFactory.Contract.CreateFee(&_MeshFactory.CallOpts)
}

// Entered is a free data retrieval call binding the contract method 0xa77f05e9.
//
// Solidity: function entered() view returns(bool)
func (_MeshFactory *MeshFactoryCaller) Entered(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "entered")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Entered is a free data retrieval call binding the contract method 0xa77f05e9.
//
// Solidity: function entered() view returns(bool)
func (_MeshFactory *MeshFactorySession) Entered() (bool, error) {
	return _MeshFactory.Contract.Entered(&_MeshFactory.CallOpts)
}

// Entered is a free data retrieval call binding the contract method 0xa77f05e9.
//
// Solidity: function entered() view returns(bool)
func (_MeshFactory *MeshFactoryCallerSession) Entered() (bool, error) {
	return _MeshFactory.Contract.Entered(&_MeshFactory.CallOpts)
}

// ExchangeImplementation is a free data retrieval call binding the contract method 0xd8ae207d.
//
// Solidity: function exchangeImplementation() view returns(address)
func (_MeshFactory *MeshFactoryCaller) ExchangeImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "exchangeImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ExchangeImplementation is a free data retrieval call binding the contract method 0xd8ae207d.
//
// Solidity: function exchangeImplementation() view returns(address)
func (_MeshFactory *MeshFactorySession) ExchangeImplementation() (common.Address, error) {
	return _MeshFactory.Contract.ExchangeImplementation(&_MeshFactory.CallOpts)
}

// ExchangeImplementation is a free data retrieval call binding the contract method 0xd8ae207d.
//
// Solidity: function exchangeImplementation() view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) ExchangeImplementation() (common.Address, error) {
	return _MeshFactory.Contract.ExchangeImplementation(&_MeshFactory.CallOpts)
}

// GetExchangeImplementation is a free data retrieval call binding the contract method 0x5ac4d000.
//
// Solidity: function getExchangeImplementation() view returns(address)
func (_MeshFactory *MeshFactoryCaller) GetExchangeImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "getExchangeImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetExchangeImplementation is a free data retrieval call binding the contract method 0x5ac4d000.
//
// Solidity: function getExchangeImplementation() view returns(address)
func (_MeshFactory *MeshFactorySession) GetExchangeImplementation() (common.Address, error) {
	return _MeshFactory.Contract.GetExchangeImplementation(&_MeshFactory.CallOpts)
}

// GetExchangeImplementation is a free data retrieval call binding the contract method 0x5ac4d000.
//
// Solidity: function getExchangeImplementation() view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) GetExchangeImplementation() (common.Address, error) {
	return _MeshFactory.Contract.GetExchangeImplementation(&_MeshFactory.CallOpts)
}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address tokenA, address tokenB) view returns(address pair)
func (_MeshFactory *MeshFactoryCaller) GetPair(opts *bind.CallOpts, tokenA common.Address, tokenB common.Address) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "getPair", tokenA, tokenB)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address tokenA, address tokenB) view returns(address pair)
func (_MeshFactory *MeshFactorySession) GetPair(tokenA common.Address, tokenB common.Address) (common.Address, error) {
	return _MeshFactory.Contract.GetPair(&_MeshFactory.CallOpts, tokenA, tokenB)
}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address tokenA, address tokenB) view returns(address pair)
func (_MeshFactory *MeshFactoryCallerSession) GetPair(tokenA common.Address, tokenB common.Address) (common.Address, error) {
	return _MeshFactory.Contract.GetPair(&_MeshFactory.CallOpts, tokenA, tokenB)
}

// GetPoolAddress is a free data retrieval call binding the contract method 0x00a5ae21.
//
// Solidity: function getPoolAddress(uint256 idx) view returns(address)
func (_MeshFactory *MeshFactoryCaller) GetPoolAddress(opts *bind.CallOpts, idx *big.Int) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "getPoolAddress", idx)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPoolAddress is a free data retrieval call binding the contract method 0x00a5ae21.
//
// Solidity: function getPoolAddress(uint256 idx) view returns(address)
func (_MeshFactory *MeshFactorySession) GetPoolAddress(idx *big.Int) (common.Address, error) {
	return _MeshFactory.Contract.GetPoolAddress(&_MeshFactory.CallOpts, idx)
}

// GetPoolAddress is a free data retrieval call binding the contract method 0x00a5ae21.
//
// Solidity: function getPoolAddress(uint256 idx) view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) GetPoolAddress(idx *big.Int) (common.Address, error) {
	return _MeshFactory.Contract.GetPoolAddress(&_MeshFactory.CallOpts, idx)
}

// GetPoolCount is a free data retrieval call binding the contract method 0x8eec5d70.
//
// Solidity: function getPoolCount() view returns(uint256)
func (_MeshFactory *MeshFactoryCaller) GetPoolCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "getPoolCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolCount is a free data retrieval call binding the contract method 0x8eec5d70.
//
// Solidity: function getPoolCount() view returns(uint256)
func (_MeshFactory *MeshFactorySession) GetPoolCount() (*big.Int, error) {
	return _MeshFactory.Contract.GetPoolCount(&_MeshFactory.CallOpts)
}

// GetPoolCount is a free data retrieval call binding the contract method 0x8eec5d70.
//
// Solidity: function getPoolCount() view returns(uint256)
func (_MeshFactory *MeshFactoryCallerSession) GetPoolCount() (*big.Int, error) {
	return _MeshFactory.Contract.GetPoolCount(&_MeshFactory.CallOpts)
}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_MeshFactory *MeshFactoryCaller) Implementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "implementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_MeshFactory *MeshFactorySession) Implementation() (common.Address, error) {
	return _MeshFactory.Contract.Implementation(&_MeshFactory.CallOpts)
}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) Implementation() (common.Address, error) {
	return _MeshFactory.Contract.Implementation(&_MeshFactory.CallOpts)
}

// Mesh is a free data retrieval call binding the contract method 0xf76baee0.
//
// Solidity: function mesh() view returns(address)
func (_MeshFactory *MeshFactoryCaller) Mesh(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "mesh")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Mesh is a free data retrieval call binding the contract method 0xf76baee0.
//
// Solidity: function mesh() view returns(address)
func (_MeshFactory *MeshFactorySession) Mesh() (common.Address, error) {
	return _MeshFactory.Contract.Mesh(&_MeshFactory.CallOpts)
}

// Mesh is a free data retrieval call binding the contract method 0xf76baee0.
//
// Solidity: function mesh() view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) Mesh() (common.Address, error) {
	return _MeshFactory.Contract.Mesh(&_MeshFactory.CallOpts)
}

// NextOwner is a free data retrieval call binding the contract method 0x69f3331d.
//
// Solidity: function nextOwner() view returns(address)
func (_MeshFactory *MeshFactoryCaller) NextOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "nextOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NextOwner is a free data retrieval call binding the contract method 0x69f3331d.
//
// Solidity: function nextOwner() view returns(address)
func (_MeshFactory *MeshFactorySession) NextOwner() (common.Address, error) {
	return _MeshFactory.Contract.NextOwner(&_MeshFactory.CallOpts)
}

// NextOwner is a free data retrieval call binding the contract method 0x69f3331d.
//
// Solidity: function nextOwner() view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) NextOwner() (common.Address, error) {
	return _MeshFactory.Contract.NextOwner(&_MeshFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MeshFactory *MeshFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MeshFactory *MeshFactorySession) Owner() (common.Address, error) {
	return _MeshFactory.Contract.Owner(&_MeshFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) Owner() (common.Address, error) {
	return _MeshFactory.Contract.Owner(&_MeshFactory.CallOpts)
}

// PoolExist is a free data retrieval call binding the contract method 0x89345efb.
//
// Solidity: function poolExist(address ) view returns(bool)
func (_MeshFactory *MeshFactoryCaller) PoolExist(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "poolExist", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PoolExist is a free data retrieval call binding the contract method 0x89345efb.
//
// Solidity: function poolExist(address ) view returns(bool)
func (_MeshFactory *MeshFactorySession) PoolExist(arg0 common.Address) (bool, error) {
	return _MeshFactory.Contract.PoolExist(&_MeshFactory.CallOpts, arg0)
}

// PoolExist is a free data retrieval call binding the contract method 0x89345efb.
//
// Solidity: function poolExist(address ) view returns(bool)
func (_MeshFactory *MeshFactoryCallerSession) PoolExist(arg0 common.Address) (bool, error) {
	return _MeshFactory.Contract.PoolExist(&_MeshFactory.CallOpts, arg0)
}

// Pools is a free data retrieval call binding the contract method 0xac4afa38.
//
// Solidity: function pools(uint256 ) view returns(address)
func (_MeshFactory *MeshFactoryCaller) Pools(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "pools", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pools is a free data retrieval call binding the contract method 0xac4afa38.
//
// Solidity: function pools(uint256 ) view returns(address)
func (_MeshFactory *MeshFactorySession) Pools(arg0 *big.Int) (common.Address, error) {
	return _MeshFactory.Contract.Pools(&_MeshFactory.CallOpts, arg0)
}

// Pools is a free data retrieval call binding the contract method 0xac4afa38.
//
// Solidity: function pools(uint256 ) view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) Pools(arg0 *big.Int) (common.Address, error) {
	return _MeshFactory.Contract.Pools(&_MeshFactory.CallOpts, arg0)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_MeshFactory *MeshFactoryCaller) Router(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "router")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_MeshFactory *MeshFactorySession) Router() (common.Address, error) {
	return _MeshFactory.Contract.Router(&_MeshFactory.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) Router() (common.Address, error) {
	return _MeshFactory.Contract.Router(&_MeshFactory.CallOpts)
}

// TokenToPool is a free data retrieval call binding the contract method 0xfd435cb9.
//
// Solidity: function tokenToPool(address , address ) view returns(address)
func (_MeshFactory *MeshFactoryCaller) TokenToPool(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (common.Address, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "tokenToPool", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenToPool is a free data retrieval call binding the contract method 0xfd435cb9.
//
// Solidity: function tokenToPool(address , address ) view returns(address)
func (_MeshFactory *MeshFactorySession) TokenToPool(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _MeshFactory.Contract.TokenToPool(&_MeshFactory.CallOpts, arg0, arg1)
}

// TokenToPool is a free data retrieval call binding the contract method 0xfd435cb9.
//
// Solidity: function tokenToPool(address , address ) view returns(address)
func (_MeshFactory *MeshFactoryCallerSession) TokenToPool(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _MeshFactory.Contract.TokenToPool(&_MeshFactory.CallOpts, arg0, arg1)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_MeshFactory *MeshFactoryCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MeshFactory.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_MeshFactory *MeshFactorySession) Version() (string, error) {
	return _MeshFactory.Contract.Version(&_MeshFactory.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_MeshFactory *MeshFactoryCallerSession) Version() (string, error) {
	return _MeshFactory.Contract.Version(&_MeshFactory.CallOpts)
}

// SetExchangeImplementation is a paid mutator transaction binding the contract method 0x741b2715.
//
// Solidity: function _setExchangeImplementation(address _newExImp) returns()
func (_MeshFactory *MeshFactoryTransactor) SetExchangeImplementation(opts *bind.TransactOpts, _newExImp common.Address) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "_setExchangeImplementation", _newExImp)
}

// SetExchangeImplementation is a paid mutator transaction binding the contract method 0x741b2715.
//
// Solidity: function _setExchangeImplementation(address _newExImp) returns()
func (_MeshFactory *MeshFactorySession) SetExchangeImplementation(_newExImp common.Address) (*types.Transaction, error) {
	return _MeshFactory.Contract.SetExchangeImplementation(&_MeshFactory.TransactOpts, _newExImp)
}

// SetExchangeImplementation is a paid mutator transaction binding the contract method 0x741b2715.
//
// Solidity: function _setExchangeImplementation(address _newExImp) returns()
func (_MeshFactory *MeshFactoryTransactorSession) SetExchangeImplementation(_newExImp common.Address) (*types.Transaction, error) {
	return _MeshFactory.Contract.SetExchangeImplementation(&_MeshFactory.TransactOpts, _newExImp)
}

// SetImplementation is a paid mutator transaction binding the contract method 0xbb913f41.
//
// Solidity: function _setImplementation(address _newImp) returns()
func (_MeshFactory *MeshFactoryTransactor) SetImplementation(opts *bind.TransactOpts, _newImp common.Address) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "_setImplementation", _newImp)
}

// SetImplementation is a paid mutator transaction binding the contract method 0xbb913f41.
//
// Solidity: function _setImplementation(address _newImp) returns()
func (_MeshFactory *MeshFactorySession) SetImplementation(_newImp common.Address) (*types.Transaction, error) {
	return _MeshFactory.Contract.SetImplementation(&_MeshFactory.TransactOpts, _newImp)
}

// SetImplementation is a paid mutator transaction binding the contract method 0xbb913f41.
//
// Solidity: function _setImplementation(address _newImp) returns()
func (_MeshFactory *MeshFactoryTransactorSession) SetImplementation(_newImp common.Address) (*types.Transaction, error) {
	return _MeshFactory.Contract.SetImplementation(&_MeshFactory.TransactOpts, _newImp)
}

// ChangeCreateFee is a paid mutator transaction binding the contract method 0xe6acc72d.
//
// Solidity: function changeCreateFee(uint256 _createFee) returns()
func (_MeshFactory *MeshFactoryTransactor) ChangeCreateFee(opts *bind.TransactOpts, _createFee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "changeCreateFee", _createFee)
}

// ChangeCreateFee is a paid mutator transaction binding the contract method 0xe6acc72d.
//
// Solidity: function changeCreateFee(uint256 _createFee) returns()
func (_MeshFactory *MeshFactorySession) ChangeCreateFee(_createFee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.Contract.ChangeCreateFee(&_MeshFactory.TransactOpts, _createFee)
}

// ChangeCreateFee is a paid mutator transaction binding the contract method 0xe6acc72d.
//
// Solidity: function changeCreateFee(uint256 _createFee) returns()
func (_MeshFactory *MeshFactoryTransactorSession) ChangeCreateFee(_createFee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.Contract.ChangeCreateFee(&_MeshFactory.TransactOpts, _createFee)
}

// ChangeNextOwner is a paid mutator transaction binding the contract method 0x5d7fb0d4.
//
// Solidity: function changeNextOwner(address _nextOwner) returns()
func (_MeshFactory *MeshFactoryTransactor) ChangeNextOwner(opts *bind.TransactOpts, _nextOwner common.Address) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "changeNextOwner", _nextOwner)
}

// ChangeNextOwner is a paid mutator transaction binding the contract method 0x5d7fb0d4.
//
// Solidity: function changeNextOwner(address _nextOwner) returns()
func (_MeshFactory *MeshFactorySession) ChangeNextOwner(_nextOwner common.Address) (*types.Transaction, error) {
	return _MeshFactory.Contract.ChangeNextOwner(&_MeshFactory.TransactOpts, _nextOwner)
}

// ChangeNextOwner is a paid mutator transaction binding the contract method 0x5d7fb0d4.
//
// Solidity: function changeNextOwner(address _nextOwner) returns()
func (_MeshFactory *MeshFactoryTransactorSession) ChangeNextOwner(_nextOwner common.Address) (*types.Transaction, error) {
	return _MeshFactory.Contract.ChangeNextOwner(&_MeshFactory.TransactOpts, _nextOwner)
}

// ChangeOwner is a paid mutator transaction binding the contract method 0x62a09477.
//
// Solidity: function changeOwner() returns()
func (_MeshFactory *MeshFactoryTransactor) ChangeOwner(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "changeOwner")
}

// ChangeOwner is a paid mutator transaction binding the contract method 0x62a09477.
//
// Solidity: function changeOwner() returns()
func (_MeshFactory *MeshFactorySession) ChangeOwner() (*types.Transaction, error) {
	return _MeshFactory.Contract.ChangeOwner(&_MeshFactory.TransactOpts)
}

// ChangeOwner is a paid mutator transaction binding the contract method 0x62a09477.
//
// Solidity: function changeOwner() returns()
func (_MeshFactory *MeshFactoryTransactorSession) ChangeOwner() (*types.Transaction, error) {
	return _MeshFactory.Contract.ChangeOwner(&_MeshFactory.TransactOpts)
}

// ChangePoolFee is a paid mutator transaction binding the contract method 0xebf47374.
//
// Solidity: function changePoolFee(address token0, address token1, uint256 fee) returns()
func (_MeshFactory *MeshFactoryTransactor) ChangePoolFee(opts *bind.TransactOpts, token0 common.Address, token1 common.Address, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "changePoolFee", token0, token1, fee)
}

// ChangePoolFee is a paid mutator transaction binding the contract method 0xebf47374.
//
// Solidity: function changePoolFee(address token0, address token1, uint256 fee) returns()
func (_MeshFactory *MeshFactorySession) ChangePoolFee(token0 common.Address, token1 common.Address, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.Contract.ChangePoolFee(&_MeshFactory.TransactOpts, token0, token1, fee)
}

// ChangePoolFee is a paid mutator transaction binding the contract method 0xebf47374.
//
// Solidity: function changePoolFee(address token0, address token1, uint256 fee) returns()
func (_MeshFactory *MeshFactoryTransactorSession) ChangePoolFee(token0 common.Address, token1 common.Address, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.Contract.ChangePoolFee(&_MeshFactory.TransactOpts, token0, token1, fee)
}

// CreateETHPool is a paid mutator transaction binding the contract method 0x26b8d4e2.
//
// Solidity: function createETHPool(address token, uint256 amount, uint256 fee) payable returns()
func (_MeshFactory *MeshFactoryTransactor) CreateETHPool(opts *bind.TransactOpts, token common.Address, amount *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "createETHPool", token, amount, fee)
}

// CreateETHPool is a paid mutator transaction binding the contract method 0x26b8d4e2.
//
// Solidity: function createETHPool(address token, uint256 amount, uint256 fee) payable returns()
func (_MeshFactory *MeshFactorySession) CreateETHPool(token common.Address, amount *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.Contract.CreateETHPool(&_MeshFactory.TransactOpts, token, amount, fee)
}

// CreateETHPool is a paid mutator transaction binding the contract method 0x26b8d4e2.
//
// Solidity: function createETHPool(address token, uint256 amount, uint256 fee) payable returns()
func (_MeshFactory *MeshFactoryTransactorSession) CreateETHPool(token common.Address, amount *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.Contract.CreateETHPool(&_MeshFactory.TransactOpts, token, amount, fee)
}

// CreateTokenPool is a paid mutator transaction binding the contract method 0xb1de8acf.
//
// Solidity: function createTokenPool(address token0, uint256 amount0, address token1, uint256 amount1, uint256 fee) returns()
func (_MeshFactory *MeshFactoryTransactor) CreateTokenPool(opts *bind.TransactOpts, token0 common.Address, amount0 *big.Int, token1 common.Address, amount1 *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "createTokenPool", token0, amount0, token1, amount1, fee)
}

// CreateTokenPool is a paid mutator transaction binding the contract method 0xb1de8acf.
//
// Solidity: function createTokenPool(address token0, uint256 amount0, address token1, uint256 amount1, uint256 fee) returns()
func (_MeshFactory *MeshFactorySession) CreateTokenPool(token0 common.Address, amount0 *big.Int, token1 common.Address, amount1 *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.Contract.CreateTokenPool(&_MeshFactory.TransactOpts, token0, amount0, token1, amount1, fee)
}

// CreateTokenPool is a paid mutator transaction binding the contract method 0xb1de8acf.
//
// Solidity: function createTokenPool(address token0, uint256 amount0, address token1, uint256 amount1, uint256 fee) returns()
func (_MeshFactory *MeshFactoryTransactorSession) CreateTokenPool(token0 common.Address, amount0 *big.Int, token1 common.Address, amount1 *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _MeshFactory.Contract.CreateTokenPool(&_MeshFactory.TransactOpts, token0, amount0, token1, amount1, fee)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address _router) returns()
func (_MeshFactory *MeshFactoryTransactor) SetRouter(opts *bind.TransactOpts, _router common.Address) (*types.Transaction, error) {
	return _MeshFactory.contract.Transact(opts, "setRouter", _router)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address _router) returns()
func (_MeshFactory *MeshFactorySession) SetRouter(_router common.Address) (*types.Transaction, error) {
	return _MeshFactory.Contract.SetRouter(&_MeshFactory.TransactOpts, _router)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address _router) returns()
func (_MeshFactory *MeshFactoryTransactorSession) SetRouter(_router common.Address) (*types.Transaction, error) {
	return _MeshFactory.Contract.SetRouter(&_MeshFactory.TransactOpts, _router)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_MeshFactory *MeshFactoryTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _MeshFactory.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_MeshFactory *MeshFactorySession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _MeshFactory.Contract.Fallback(&_MeshFactory.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_MeshFactory *MeshFactoryTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _MeshFactory.Contract.Fallback(&_MeshFactory.TransactOpts, calldata)
}

// MeshFactoryChangeCreateFeeIterator is returned from FilterChangeCreateFee and is used to iterate over the raw logs and unpacked data for ChangeCreateFee events raised by the MeshFactory contract.
type MeshFactoryChangeCreateFeeIterator struct {
	Event *MeshFactoryChangeCreateFee // Event containing the contract specifics and raw log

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
func (it *MeshFactoryChangeCreateFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshFactoryChangeCreateFee)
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
		it.Event = new(MeshFactoryChangeCreateFee)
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
func (it *MeshFactoryChangeCreateFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshFactoryChangeCreateFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshFactoryChangeCreateFee represents a ChangeCreateFee event raised by the MeshFactory contract.
type MeshFactoryChangeCreateFee struct {
	CreateFee *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterChangeCreateFee is a free log retrieval operation binding the contract event 0xe2a626dd21b2ca43b97ef589791d30517db1c9676631e68d57b444e2e1826909.
//
// Solidity: event ChangeCreateFee(uint256 _createFee)
func (_MeshFactory *MeshFactoryFilterer) FilterChangeCreateFee(opts *bind.FilterOpts) (*MeshFactoryChangeCreateFeeIterator, error) {

	logs, sub, err := _MeshFactory.contract.FilterLogs(opts, "ChangeCreateFee")
	if err != nil {
		return nil, err
	}
	return &MeshFactoryChangeCreateFeeIterator{contract: _MeshFactory.contract, event: "ChangeCreateFee", logs: logs, sub: sub}, nil
}

// WatchChangeCreateFee is a free log subscription operation binding the contract event 0xe2a626dd21b2ca43b97ef589791d30517db1c9676631e68d57b444e2e1826909.
//
// Solidity: event ChangeCreateFee(uint256 _createFee)
func (_MeshFactory *MeshFactoryFilterer) WatchChangeCreateFee(opts *bind.WatchOpts, sink chan<- *MeshFactoryChangeCreateFee) (event.Subscription, error) {

	logs, sub, err := _MeshFactory.contract.WatchLogs(opts, "ChangeCreateFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshFactoryChangeCreateFee)
				if err := _MeshFactory.contract.UnpackLog(event, "ChangeCreateFee", log); err != nil {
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

// ParseChangeCreateFee is a log parse operation binding the contract event 0xe2a626dd21b2ca43b97ef589791d30517db1c9676631e68d57b444e2e1826909.
//
// Solidity: event ChangeCreateFee(uint256 _createFee)
func (_MeshFactory *MeshFactoryFilterer) ParseChangeCreateFee(log types.Log) (*MeshFactoryChangeCreateFee, error) {
	event := new(MeshFactoryChangeCreateFee)
	if err := _MeshFactory.contract.UnpackLog(event, "ChangeCreateFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshFactoryChangeNextOwnerIterator is returned from FilterChangeNextOwner and is used to iterate over the raw logs and unpacked data for ChangeNextOwner events raised by the MeshFactory contract.
type MeshFactoryChangeNextOwnerIterator struct {
	Event *MeshFactoryChangeNextOwner // Event containing the contract specifics and raw log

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
func (it *MeshFactoryChangeNextOwnerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshFactoryChangeNextOwner)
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
		it.Event = new(MeshFactoryChangeNextOwner)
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
func (it *MeshFactoryChangeNextOwnerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshFactoryChangeNextOwnerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshFactoryChangeNextOwner represents a ChangeNextOwner event raised by the MeshFactory contract.
type MeshFactoryChangeNextOwner struct {
	NextOwner common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterChangeNextOwner is a free log retrieval operation binding the contract event 0xf3f5108eb99b3c458b34b44df5a2f19986b3e5d13996a408a11dafb0498dd9ba.
//
// Solidity: event ChangeNextOwner(address nextOwner)
func (_MeshFactory *MeshFactoryFilterer) FilterChangeNextOwner(opts *bind.FilterOpts) (*MeshFactoryChangeNextOwnerIterator, error) {

	logs, sub, err := _MeshFactory.contract.FilterLogs(opts, "ChangeNextOwner")
	if err != nil {
		return nil, err
	}
	return &MeshFactoryChangeNextOwnerIterator{contract: _MeshFactory.contract, event: "ChangeNextOwner", logs: logs, sub: sub}, nil
}

// WatchChangeNextOwner is a free log subscription operation binding the contract event 0xf3f5108eb99b3c458b34b44df5a2f19986b3e5d13996a408a11dafb0498dd9ba.
//
// Solidity: event ChangeNextOwner(address nextOwner)
func (_MeshFactory *MeshFactoryFilterer) WatchChangeNextOwner(opts *bind.WatchOpts, sink chan<- *MeshFactoryChangeNextOwner) (event.Subscription, error) {

	logs, sub, err := _MeshFactory.contract.WatchLogs(opts, "ChangeNextOwner")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshFactoryChangeNextOwner)
				if err := _MeshFactory.contract.UnpackLog(event, "ChangeNextOwner", log); err != nil {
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

// ParseChangeNextOwner is a log parse operation binding the contract event 0xf3f5108eb99b3c458b34b44df5a2f19986b3e5d13996a408a11dafb0498dd9ba.
//
// Solidity: event ChangeNextOwner(address nextOwner)
func (_MeshFactory *MeshFactoryFilterer) ParseChangeNextOwner(log types.Log) (*MeshFactoryChangeNextOwner, error) {
	event := new(MeshFactoryChangeNextOwner)
	if err := _MeshFactory.contract.UnpackLog(event, "ChangeNextOwner", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshFactoryChangeOwnerIterator is returned from FilterChangeOwner and is used to iterate over the raw logs and unpacked data for ChangeOwner events raised by the MeshFactory contract.
type MeshFactoryChangeOwnerIterator struct {
	Event *MeshFactoryChangeOwner // Event containing the contract specifics and raw log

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
func (it *MeshFactoryChangeOwnerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshFactoryChangeOwner)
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
		it.Event = new(MeshFactoryChangeOwner)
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
func (it *MeshFactoryChangeOwnerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshFactoryChangeOwnerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshFactoryChangeOwner represents a ChangeOwner event raised by the MeshFactory contract.
type MeshFactoryChangeOwner struct {
	Owner common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterChangeOwner is a free log retrieval operation binding the contract event 0xf285329298fd841af46eb83bbe90d1ebe2951c975a65b19a02f965f842ee69c5.
//
// Solidity: event ChangeOwner(address owner)
func (_MeshFactory *MeshFactoryFilterer) FilterChangeOwner(opts *bind.FilterOpts) (*MeshFactoryChangeOwnerIterator, error) {

	logs, sub, err := _MeshFactory.contract.FilterLogs(opts, "ChangeOwner")
	if err != nil {
		return nil, err
	}
	return &MeshFactoryChangeOwnerIterator{contract: _MeshFactory.contract, event: "ChangeOwner", logs: logs, sub: sub}, nil
}

// WatchChangeOwner is a free log subscription operation binding the contract event 0xf285329298fd841af46eb83bbe90d1ebe2951c975a65b19a02f965f842ee69c5.
//
// Solidity: event ChangeOwner(address owner)
func (_MeshFactory *MeshFactoryFilterer) WatchChangeOwner(opts *bind.WatchOpts, sink chan<- *MeshFactoryChangeOwner) (event.Subscription, error) {

	logs, sub, err := _MeshFactory.contract.WatchLogs(opts, "ChangeOwner")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshFactoryChangeOwner)
				if err := _MeshFactory.contract.UnpackLog(event, "ChangeOwner", log); err != nil {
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

// ParseChangeOwner is a log parse operation binding the contract event 0xf285329298fd841af46eb83bbe90d1ebe2951c975a65b19a02f965f842ee69c5.
//
// Solidity: event ChangeOwner(address owner)
func (_MeshFactory *MeshFactoryFilterer) ParseChangeOwner(log types.Log) (*MeshFactoryChangeOwner, error) {
	event := new(MeshFactoryChangeOwner)
	if err := _MeshFactory.contract.UnpackLog(event, "ChangeOwner", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshFactoryCreatePoolIterator is returned from FilterCreatePool and is used to iterate over the raw logs and unpacked data for CreatePool events raised by the MeshFactory contract.
type MeshFactoryCreatePoolIterator struct {
	Event *MeshFactoryCreatePool // Event containing the contract specifics and raw log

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
func (it *MeshFactoryCreatePoolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshFactoryCreatePool)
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
		it.Event = new(MeshFactoryCreatePool)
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
func (it *MeshFactoryCreatePoolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshFactoryCreatePoolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshFactoryCreatePool represents a CreatePool event raised by the MeshFactory contract.
type MeshFactoryCreatePool struct {
	Token0   common.Address
	Amount0  *big.Int
	Token1   common.Address
	Amount1  *big.Int
	Fee      *big.Int
	Exchange common.Address
	Exid     *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCreatePool is a free log retrieval operation binding the contract event 0x0c10849134778806812b272cf9a9b3e2d56760a464b1d6169a99b2e0ed58c05d.
//
// Solidity: event CreatePool(address token0, uint256 amount0, address token1, uint256 amount1, uint256 fee, address exchange, uint256 exid)
func (_MeshFactory *MeshFactoryFilterer) FilterCreatePool(opts *bind.FilterOpts) (*MeshFactoryCreatePoolIterator, error) {

	logs, sub, err := _MeshFactory.contract.FilterLogs(opts, "CreatePool")
	if err != nil {
		return nil, err
	}
	return &MeshFactoryCreatePoolIterator{contract: _MeshFactory.contract, event: "CreatePool", logs: logs, sub: sub}, nil
}

// WatchCreatePool is a free log subscription operation binding the contract event 0x0c10849134778806812b272cf9a9b3e2d56760a464b1d6169a99b2e0ed58c05d.
//
// Solidity: event CreatePool(address token0, uint256 amount0, address token1, uint256 amount1, uint256 fee, address exchange, uint256 exid)
func (_MeshFactory *MeshFactoryFilterer) WatchCreatePool(opts *bind.WatchOpts, sink chan<- *MeshFactoryCreatePool) (event.Subscription, error) {

	logs, sub, err := _MeshFactory.contract.WatchLogs(opts, "CreatePool")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshFactoryCreatePool)
				if err := _MeshFactory.contract.UnpackLog(event, "CreatePool", log); err != nil {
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

// ParseCreatePool is a log parse operation binding the contract event 0x0c10849134778806812b272cf9a9b3e2d56760a464b1d6169a99b2e0ed58c05d.
//
// Solidity: event CreatePool(address token0, uint256 amount0, address token1, uint256 amount1, uint256 fee, address exchange, uint256 exid)
func (_MeshFactory *MeshFactoryFilterer) ParseCreatePool(log types.Log) (*MeshFactoryCreatePool, error) {
	event := new(MeshFactoryCreatePool)
	if err := _MeshFactory.contract.UnpackLog(event, "CreatePool", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MeshFactorySetRouterIterator is returned from FilterSetRouter and is used to iterate over the raw logs and unpacked data for SetRouter events raised by the MeshFactory contract.
type MeshFactorySetRouterIterator struct {
	Event *MeshFactorySetRouter // Event containing the contract specifics and raw log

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
func (it *MeshFactorySetRouterIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MeshFactorySetRouter)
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
		it.Event = new(MeshFactorySetRouter)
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
func (it *MeshFactorySetRouterIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MeshFactorySetRouterIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MeshFactorySetRouter represents a SetRouter event raised by the MeshFactory contract.
type MeshFactorySetRouter struct {
	Router common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSetRouter is a free log retrieval operation binding the contract event 0x6de4326a8b9054d72d9dbab97d27bc4edffadee7d966f5af9cc4eafdaf8e5455.
//
// Solidity: event SetRouter(address router)
func (_MeshFactory *MeshFactoryFilterer) FilterSetRouter(opts *bind.FilterOpts) (*MeshFactorySetRouterIterator, error) {

	logs, sub, err := _MeshFactory.contract.FilterLogs(opts, "SetRouter")
	if err != nil {
		return nil, err
	}
	return &MeshFactorySetRouterIterator{contract: _MeshFactory.contract, event: "SetRouter", logs: logs, sub: sub}, nil
}

// WatchSetRouter is a free log subscription operation binding the contract event 0x6de4326a8b9054d72d9dbab97d27bc4edffadee7d966f5af9cc4eafdaf8e5455.
//
// Solidity: event SetRouter(address router)
func (_MeshFactory *MeshFactoryFilterer) WatchSetRouter(opts *bind.WatchOpts, sink chan<- *MeshFactorySetRouter) (event.Subscription, error) {

	logs, sub, err := _MeshFactory.contract.WatchLogs(opts, "SetRouter")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MeshFactorySetRouter)
				if err := _MeshFactory.contract.UnpackLog(event, "SetRouter", log); err != nil {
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

// ParseSetRouter is a log parse operation binding the contract event 0x6de4326a8b9054d72d9dbab97d27bc4edffadee7d966f5af9cc4eafdaf8e5455.
//
// Solidity: event SetRouter(address router)
func (_MeshFactory *MeshFactoryFilterer) ParseSetRouter(log types.Log) (*MeshFactorySetRouter, error) {
	event := new(MeshFactorySetRouter)
	if err := _MeshFactory.contract.UnpackLog(event, "SetRouter", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
