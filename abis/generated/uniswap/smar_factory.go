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

// SmarFactoryMetaData contains all meta data concerning the SmarFactory contract.
var SmarFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"EmptyPair\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WhitelistNotClosed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WhitelistNotOpen\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousFeeTo\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeTo\",\"type\":\"address\"}],\"name\":\"FeeToUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"feesLP\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"feesPool\",\"type\":\"uint256\"}],\"name\":\"FeesChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalPair\",\"type\":\"uint256\"}],\"name\":\"PairAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalPair\",\"type\":\"uint256\"}],\"name\":\"PairCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pair\",\"type\":\"address\"}],\"name\":\"addPair\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allPairs\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allPairsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"closeWhitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenB\",\"type\":\"address\"}],\"name\":\"createPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pair_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeTo\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDefaultFees\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"feesLP_\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"feesPool_\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"getPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeTo\",\"type\":\"address\"}],\"name\":\"setFeeTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint128\",\"name\":\"_feesLP\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"_feesPool\",\"type\":\"uint128\"}],\"name\":\"setFees\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"whitelistOpen\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// SmarFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use SmarFactoryMetaData.ABI instead.
var SmarFactoryABI = SmarFactoryMetaData.ABI

// SmarFactory is an auto generated Go binding around an Ethereum contract.
type SmarFactory struct {
	SmarFactoryCaller     // Read-only binding to the contract
	SmarFactoryTransactor // Write-only binding to the contract
	SmarFactoryFilterer   // Log filterer for contract events
}

// SmarFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type SmarFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmarFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SmarFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmarFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SmarFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SmarFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SmarFactorySession struct {
	Contract     *SmarFactory      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SmarFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SmarFactoryCallerSession struct {
	Contract *SmarFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// SmarFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SmarFactoryTransactorSession struct {
	Contract     *SmarFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// SmarFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type SmarFactoryRaw struct {
	Contract *SmarFactory // Generic contract binding to access the raw methods on
}

// SmarFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SmarFactoryCallerRaw struct {
	Contract *SmarFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// SmarFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SmarFactoryTransactorRaw struct {
	Contract *SmarFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSmarFactory creates a new instance of SmarFactory, bound to a specific deployed contract.
func NewSmarFactory(address common.Address, backend bind.ContractBackend) (*SmarFactory, error) {
	contract, err := bindSmarFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SmarFactory{SmarFactoryCaller: SmarFactoryCaller{contract: contract}, SmarFactoryTransactor: SmarFactoryTransactor{contract: contract}, SmarFactoryFilterer: SmarFactoryFilterer{contract: contract}}, nil
}

// NewSmarFactoryCaller creates a new read-only instance of SmarFactory, bound to a specific deployed contract.
func NewSmarFactoryCaller(address common.Address, caller bind.ContractCaller) (*SmarFactoryCaller, error) {
	contract, err := bindSmarFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SmarFactoryCaller{contract: contract}, nil
}

// NewSmarFactoryTransactor creates a new write-only instance of SmarFactory, bound to a specific deployed contract.
func NewSmarFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*SmarFactoryTransactor, error) {
	contract, err := bindSmarFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SmarFactoryTransactor{contract: contract}, nil
}

// NewSmarFactoryFilterer creates a new log filterer instance of SmarFactory, bound to a specific deployed contract.
func NewSmarFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*SmarFactoryFilterer, error) {
	contract, err := bindSmarFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SmarFactoryFilterer{contract: contract}, nil
}

// bindSmarFactory binds a generic wrapper to an already deployed contract.
func bindSmarFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SmarFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SmarFactory *SmarFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SmarFactory.Contract.SmarFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SmarFactory *SmarFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmarFactory.Contract.SmarFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SmarFactory *SmarFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SmarFactory.Contract.SmarFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SmarFactory *SmarFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SmarFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SmarFactory *SmarFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmarFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SmarFactory *SmarFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SmarFactory.Contract.contract.Transact(opts, method, params...)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_SmarFactory *SmarFactoryCaller) AllPairs(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _SmarFactory.contract.Call(opts, &out, "allPairs", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_SmarFactory *SmarFactorySession) AllPairs(arg0 *big.Int) (common.Address, error) {
	return _SmarFactory.Contract.AllPairs(&_SmarFactory.CallOpts, arg0)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_SmarFactory *SmarFactoryCallerSession) AllPairs(arg0 *big.Int) (common.Address, error) {
	return _SmarFactory.Contract.AllPairs(&_SmarFactory.CallOpts, arg0)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_SmarFactory *SmarFactoryCaller) AllPairsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SmarFactory.contract.Call(opts, &out, "allPairsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_SmarFactory *SmarFactorySession) AllPairsLength() (*big.Int, error) {
	return _SmarFactory.Contract.AllPairsLength(&_SmarFactory.CallOpts)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_SmarFactory *SmarFactoryCallerSession) AllPairsLength() (*big.Int, error) {
	return _SmarFactory.Contract.AllPairsLength(&_SmarFactory.CallOpts)
}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_SmarFactory *SmarFactoryCaller) FeeTo(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmarFactory.contract.Call(opts, &out, "feeTo")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_SmarFactory *SmarFactorySession) FeeTo() (common.Address, error) {
	return _SmarFactory.Contract.FeeTo(&_SmarFactory.CallOpts)
}

// FeeTo is a free data retrieval call binding the contract method 0x017e7e58.
//
// Solidity: function feeTo() view returns(address)
func (_SmarFactory *SmarFactoryCallerSession) FeeTo() (common.Address, error) {
	return _SmarFactory.Contract.FeeTo(&_SmarFactory.CallOpts)
}

// GetDefaultFees is a free data retrieval call binding the contract method 0x9f2b0376.
//
// Solidity: function getDefaultFees() view returns(uint128 feesLP_, uint128 feesPool_)
func (_SmarFactory *SmarFactoryCaller) GetDefaultFees(opts *bind.CallOpts) (struct {
	FeesLP   *big.Int
	FeesPool *big.Int
}, error) {
	var out []interface{}
	err := _SmarFactory.contract.Call(opts, &out, "getDefaultFees")

	outstruct := new(struct {
		FeesLP   *big.Int
		FeesPool *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeesLP = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeesPool = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetDefaultFees is a free data retrieval call binding the contract method 0x9f2b0376.
//
// Solidity: function getDefaultFees() view returns(uint128 feesLP_, uint128 feesPool_)
func (_SmarFactory *SmarFactorySession) GetDefaultFees() (struct {
	FeesLP   *big.Int
	FeesPool *big.Int
}, error) {
	return _SmarFactory.Contract.GetDefaultFees(&_SmarFactory.CallOpts)
}

// GetDefaultFees is a free data retrieval call binding the contract method 0x9f2b0376.
//
// Solidity: function getDefaultFees() view returns(uint128 feesLP_, uint128 feesPool_)
func (_SmarFactory *SmarFactoryCallerSession) GetDefaultFees() (struct {
	FeesLP   *big.Int
	FeesPool *big.Int
}, error) {
	return _SmarFactory.Contract.GetDefaultFees(&_SmarFactory.CallOpts)
}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address , address ) view returns(address)
func (_SmarFactory *SmarFactoryCaller) GetPair(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (common.Address, error) {
	var out []interface{}
	err := _SmarFactory.contract.Call(opts, &out, "getPair", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address , address ) view returns(address)
func (_SmarFactory *SmarFactorySession) GetPair(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _SmarFactory.Contract.GetPair(&_SmarFactory.CallOpts, arg0, arg1)
}

// GetPair is a free data retrieval call binding the contract method 0xe6a43905.
//
// Solidity: function getPair(address , address ) view returns(address)
func (_SmarFactory *SmarFactoryCallerSession) GetPair(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _SmarFactory.Contract.GetPair(&_SmarFactory.CallOpts, arg0, arg1)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SmarFactory *SmarFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SmarFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SmarFactory *SmarFactorySession) Owner() (common.Address, error) {
	return _SmarFactory.Contract.Owner(&_SmarFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SmarFactory *SmarFactoryCallerSession) Owner() (common.Address, error) {
	return _SmarFactory.Contract.Owner(&_SmarFactory.CallOpts)
}

// WhitelistOpen is a free data retrieval call binding the contract method 0x7db3aecc.
//
// Solidity: function whitelistOpen() view returns(bool)
func (_SmarFactory *SmarFactoryCaller) WhitelistOpen(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SmarFactory.contract.Call(opts, &out, "whitelistOpen")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// WhitelistOpen is a free data retrieval call binding the contract method 0x7db3aecc.
//
// Solidity: function whitelistOpen() view returns(bool)
func (_SmarFactory *SmarFactorySession) WhitelistOpen() (bool, error) {
	return _SmarFactory.Contract.WhitelistOpen(&_SmarFactory.CallOpts)
}

// WhitelistOpen is a free data retrieval call binding the contract method 0x7db3aecc.
//
// Solidity: function whitelistOpen() view returns(bool)
func (_SmarFactory *SmarFactoryCallerSession) WhitelistOpen() (bool, error) {
	return _SmarFactory.Contract.WhitelistOpen(&_SmarFactory.CallOpts)
}

// AddPair is a paid mutator transaction binding the contract method 0xc2b7bbb6.
//
// Solidity: function addPair(address _pair) returns()
func (_SmarFactory *SmarFactoryTransactor) AddPair(opts *bind.TransactOpts, _pair common.Address) (*types.Transaction, error) {
	return _SmarFactory.contract.Transact(opts, "addPair", _pair)
}

// AddPair is a paid mutator transaction binding the contract method 0xc2b7bbb6.
//
// Solidity: function addPair(address _pair) returns()
func (_SmarFactory *SmarFactorySession) AddPair(_pair common.Address) (*types.Transaction, error) {
	return _SmarFactory.Contract.AddPair(&_SmarFactory.TransactOpts, _pair)
}

// AddPair is a paid mutator transaction binding the contract method 0xc2b7bbb6.
//
// Solidity: function addPair(address _pair) returns()
func (_SmarFactory *SmarFactoryTransactorSession) AddPair(_pair common.Address) (*types.Transaction, error) {
	return _SmarFactory.Contract.AddPair(&_SmarFactory.TransactOpts, _pair)
}

// CloseWhitelist is a paid mutator transaction binding the contract method 0x586b9a7c.
//
// Solidity: function closeWhitelist() returns()
func (_SmarFactory *SmarFactoryTransactor) CloseWhitelist(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmarFactory.contract.Transact(opts, "closeWhitelist")
}

// CloseWhitelist is a paid mutator transaction binding the contract method 0x586b9a7c.
//
// Solidity: function closeWhitelist() returns()
func (_SmarFactory *SmarFactorySession) CloseWhitelist() (*types.Transaction, error) {
	return _SmarFactory.Contract.CloseWhitelist(&_SmarFactory.TransactOpts)
}

// CloseWhitelist is a paid mutator transaction binding the contract method 0x586b9a7c.
//
// Solidity: function closeWhitelist() returns()
func (_SmarFactory *SmarFactoryTransactorSession) CloseWhitelist() (*types.Transaction, error) {
	return _SmarFactory.Contract.CloseWhitelist(&_SmarFactory.TransactOpts)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address _tokenA, address _tokenB) returns(address pair_)
func (_SmarFactory *SmarFactoryTransactor) CreatePair(opts *bind.TransactOpts, _tokenA common.Address, _tokenB common.Address) (*types.Transaction, error) {
	return _SmarFactory.contract.Transact(opts, "createPair", _tokenA, _tokenB)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address _tokenA, address _tokenB) returns(address pair_)
func (_SmarFactory *SmarFactorySession) CreatePair(_tokenA common.Address, _tokenB common.Address) (*types.Transaction, error) {
	return _SmarFactory.Contract.CreatePair(&_SmarFactory.TransactOpts, _tokenA, _tokenB)
}

// CreatePair is a paid mutator transaction binding the contract method 0xc9c65396.
//
// Solidity: function createPair(address _tokenA, address _tokenB) returns(address pair_)
func (_SmarFactory *SmarFactoryTransactorSession) CreatePair(_tokenA common.Address, _tokenB common.Address) (*types.Transaction, error) {
	return _SmarFactory.Contract.CreatePair(&_SmarFactory.TransactOpts, _tokenA, _tokenB)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SmarFactory *SmarFactoryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SmarFactory.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SmarFactory *SmarFactorySession) RenounceOwnership() (*types.Transaction, error) {
	return _SmarFactory.Contract.RenounceOwnership(&_SmarFactory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SmarFactory *SmarFactoryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _SmarFactory.Contract.RenounceOwnership(&_SmarFactory.TransactOpts)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _feeTo) returns()
func (_SmarFactory *SmarFactoryTransactor) SetFeeTo(opts *bind.TransactOpts, _feeTo common.Address) (*types.Transaction, error) {
	return _SmarFactory.contract.Transact(opts, "setFeeTo", _feeTo)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _feeTo) returns()
func (_SmarFactory *SmarFactorySession) SetFeeTo(_feeTo common.Address) (*types.Transaction, error) {
	return _SmarFactory.Contract.SetFeeTo(&_SmarFactory.TransactOpts, _feeTo)
}

// SetFeeTo is a paid mutator transaction binding the contract method 0xf46901ed.
//
// Solidity: function setFeeTo(address _feeTo) returns()
func (_SmarFactory *SmarFactoryTransactorSession) SetFeeTo(_feeTo common.Address) (*types.Transaction, error) {
	return _SmarFactory.Contract.SetFeeTo(&_SmarFactory.TransactOpts, _feeTo)
}

// SetFees is a paid mutator transaction binding the contract method 0x32760c7a.
//
// Solidity: function setFees(uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarFactory *SmarFactoryTransactor) SetFees(opts *bind.TransactOpts, _feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarFactory.contract.Transact(opts, "setFees", _feesLP, _feesPool)
}

// SetFees is a paid mutator transaction binding the contract method 0x32760c7a.
//
// Solidity: function setFees(uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarFactory *SmarFactorySession) SetFees(_feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarFactory.Contract.SetFees(&_SmarFactory.TransactOpts, _feesLP, _feesPool)
}

// SetFees is a paid mutator transaction binding the contract method 0x32760c7a.
//
// Solidity: function setFees(uint128 _feesLP, uint128 _feesPool) returns()
func (_SmarFactory *SmarFactoryTransactorSession) SetFees(_feesLP *big.Int, _feesPool *big.Int) (*types.Transaction, error) {
	return _SmarFactory.Contract.SetFees(&_SmarFactory.TransactOpts, _feesLP, _feesPool)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SmarFactory *SmarFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _SmarFactory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SmarFactory *SmarFactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SmarFactory.Contract.TransferOwnership(&_SmarFactory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SmarFactory *SmarFactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SmarFactory.Contract.TransferOwnership(&_SmarFactory.TransactOpts, newOwner)
}

// SmarFactoryFeeToUpdatedIterator is returned from FilterFeeToUpdated and is used to iterate over the raw logs and unpacked data for FeeToUpdated events raised by the SmarFactory contract.
type SmarFactoryFeeToUpdatedIterator struct {
	Event *SmarFactoryFeeToUpdated // Event containing the contract specifics and raw log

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
func (it *SmarFactoryFeeToUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarFactoryFeeToUpdated)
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
		it.Event = new(SmarFactoryFeeToUpdated)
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
func (it *SmarFactoryFeeToUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarFactoryFeeToUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarFactoryFeeToUpdated represents a FeeToUpdated event raised by the SmarFactory contract.
type SmarFactoryFeeToUpdated struct {
	PreviousFeeTo common.Address
	NewFeeTo      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterFeeToUpdated is a free log retrieval operation binding the contract event 0x8f93286d6f131e956d1aa672d3ecdc817f24efc20b223b0de5d591f454edc347.
//
// Solidity: event FeeToUpdated(address indexed previousFeeTo, address indexed newFeeTo)
func (_SmarFactory *SmarFactoryFilterer) FilterFeeToUpdated(opts *bind.FilterOpts, previousFeeTo []common.Address, newFeeTo []common.Address) (*SmarFactoryFeeToUpdatedIterator, error) {

	var previousFeeToRule []interface{}
	for _, previousFeeToItem := range previousFeeTo {
		previousFeeToRule = append(previousFeeToRule, previousFeeToItem)
	}
	var newFeeToRule []interface{}
	for _, newFeeToItem := range newFeeTo {
		newFeeToRule = append(newFeeToRule, newFeeToItem)
	}

	logs, sub, err := _SmarFactory.contract.FilterLogs(opts, "FeeToUpdated", previousFeeToRule, newFeeToRule)
	if err != nil {
		return nil, err
	}
	return &SmarFactoryFeeToUpdatedIterator{contract: _SmarFactory.contract, event: "FeeToUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeToUpdated is a free log subscription operation binding the contract event 0x8f93286d6f131e956d1aa672d3ecdc817f24efc20b223b0de5d591f454edc347.
//
// Solidity: event FeeToUpdated(address indexed previousFeeTo, address indexed newFeeTo)
func (_SmarFactory *SmarFactoryFilterer) WatchFeeToUpdated(opts *bind.WatchOpts, sink chan<- *SmarFactoryFeeToUpdated, previousFeeTo []common.Address, newFeeTo []common.Address) (event.Subscription, error) {

	var previousFeeToRule []interface{}
	for _, previousFeeToItem := range previousFeeTo {
		previousFeeToRule = append(previousFeeToRule, previousFeeToItem)
	}
	var newFeeToRule []interface{}
	for _, newFeeToItem := range newFeeTo {
		newFeeToRule = append(newFeeToRule, newFeeToItem)
	}

	logs, sub, err := _SmarFactory.contract.WatchLogs(opts, "FeeToUpdated", previousFeeToRule, newFeeToRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarFactoryFeeToUpdated)
				if err := _SmarFactory.contract.UnpackLog(event, "FeeToUpdated", log); err != nil {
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

// ParseFeeToUpdated is a log parse operation binding the contract event 0x8f93286d6f131e956d1aa672d3ecdc817f24efc20b223b0de5d591f454edc347.
//
// Solidity: event FeeToUpdated(address indexed previousFeeTo, address indexed newFeeTo)
func (_SmarFactory *SmarFactoryFilterer) ParseFeeToUpdated(log types.Log) (*SmarFactoryFeeToUpdated, error) {
	event := new(SmarFactoryFeeToUpdated)
	if err := _SmarFactory.contract.UnpackLog(event, "FeeToUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarFactoryFeesChangedIterator is returned from FilterFeesChanged and is used to iterate over the raw logs and unpacked data for FeesChanged events raised by the SmarFactory contract.
type SmarFactoryFeesChangedIterator struct {
	Event *SmarFactoryFeesChanged // Event containing the contract specifics and raw log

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
func (it *SmarFactoryFeesChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarFactoryFeesChanged)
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
		it.Event = new(SmarFactoryFeesChanged)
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
func (it *SmarFactoryFeesChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarFactoryFeesChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarFactoryFeesChanged represents a FeesChanged event raised by the SmarFactory contract.
type SmarFactoryFeesChanged struct {
	FeesLP   *big.Int
	FeesPool *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFeesChanged is a free log retrieval operation binding the contract event 0x64f84976d9c917a44796104a59950fdbd9b3c16a5dd348b546d738301f6bd068.
//
// Solidity: event FeesChanged(uint256 indexed feesLP, uint256 indexed feesPool)
func (_SmarFactory *SmarFactoryFilterer) FilterFeesChanged(opts *bind.FilterOpts, feesLP []*big.Int, feesPool []*big.Int) (*SmarFactoryFeesChangedIterator, error) {

	var feesLPRule []interface{}
	for _, feesLPItem := range feesLP {
		feesLPRule = append(feesLPRule, feesLPItem)
	}
	var feesPoolRule []interface{}
	for _, feesPoolItem := range feesPool {
		feesPoolRule = append(feesPoolRule, feesPoolItem)
	}

	logs, sub, err := _SmarFactory.contract.FilterLogs(opts, "FeesChanged", feesLPRule, feesPoolRule)
	if err != nil {
		return nil, err
	}
	return &SmarFactoryFeesChangedIterator{contract: _SmarFactory.contract, event: "FeesChanged", logs: logs, sub: sub}, nil
}

// WatchFeesChanged is a free log subscription operation binding the contract event 0x64f84976d9c917a44796104a59950fdbd9b3c16a5dd348b546d738301f6bd068.
//
// Solidity: event FeesChanged(uint256 indexed feesLP, uint256 indexed feesPool)
func (_SmarFactory *SmarFactoryFilterer) WatchFeesChanged(opts *bind.WatchOpts, sink chan<- *SmarFactoryFeesChanged, feesLP []*big.Int, feesPool []*big.Int) (event.Subscription, error) {

	var feesLPRule []interface{}
	for _, feesLPItem := range feesLP {
		feesLPRule = append(feesLPRule, feesLPItem)
	}
	var feesPoolRule []interface{}
	for _, feesPoolItem := range feesPool {
		feesPoolRule = append(feesPoolRule, feesPoolItem)
	}

	logs, sub, err := _SmarFactory.contract.WatchLogs(opts, "FeesChanged", feesLPRule, feesPoolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarFactoryFeesChanged)
				if err := _SmarFactory.contract.UnpackLog(event, "FeesChanged", log); err != nil {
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

// ParseFeesChanged is a log parse operation binding the contract event 0x64f84976d9c917a44796104a59950fdbd9b3c16a5dd348b546d738301f6bd068.
//
// Solidity: event FeesChanged(uint256 indexed feesLP, uint256 indexed feesPool)
func (_SmarFactory *SmarFactoryFilterer) ParseFeesChanged(log types.Log) (*SmarFactoryFeesChanged, error) {
	event := new(SmarFactoryFeesChanged)
	if err := _SmarFactory.contract.UnpackLog(event, "FeesChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the SmarFactory contract.
type SmarFactoryOwnershipTransferredIterator struct {
	Event *SmarFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *SmarFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarFactoryOwnershipTransferred)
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
		it.Event = new(SmarFactoryOwnershipTransferred)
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
func (it *SmarFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the SmarFactory contract.
type SmarFactoryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SmarFactory *SmarFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*SmarFactoryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SmarFactory.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SmarFactoryOwnershipTransferredIterator{contract: _SmarFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SmarFactory *SmarFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *SmarFactoryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SmarFactory.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarFactoryOwnershipTransferred)
				if err := _SmarFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_SmarFactory *SmarFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*SmarFactoryOwnershipTransferred, error) {
	event := new(SmarFactoryOwnershipTransferred)
	if err := _SmarFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarFactoryPairAddedIterator is returned from FilterPairAdded and is used to iterate over the raw logs and unpacked data for PairAdded events raised by the SmarFactory contract.
type SmarFactoryPairAddedIterator struct {
	Event *SmarFactoryPairAdded // Event containing the contract specifics and raw log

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
func (it *SmarFactoryPairAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarFactoryPairAdded)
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
		it.Event = new(SmarFactoryPairAdded)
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
func (it *SmarFactoryPairAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarFactoryPairAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarFactoryPairAdded represents a PairAdded event raised by the SmarFactory contract.
type SmarFactoryPairAdded struct {
	Token0    common.Address
	Token1    common.Address
	Pair      common.Address
	TotalPair *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPairAdded is a free log retrieval operation binding the contract event 0xeda679f3434de965730a28b8b694f2a348c09a2c1bb3e226633b6af24841adc1.
//
// Solidity: event PairAdded(address indexed token0, address indexed token1, address pair, uint256 totalPair)
func (_SmarFactory *SmarFactoryFilterer) FilterPairAdded(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*SmarFactoryPairAddedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SmarFactory.contract.FilterLogs(opts, "PairAdded", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &SmarFactoryPairAddedIterator{contract: _SmarFactory.contract, event: "PairAdded", logs: logs, sub: sub}, nil
}

// WatchPairAdded is a free log subscription operation binding the contract event 0xeda679f3434de965730a28b8b694f2a348c09a2c1bb3e226633b6af24841adc1.
//
// Solidity: event PairAdded(address indexed token0, address indexed token1, address pair, uint256 totalPair)
func (_SmarFactory *SmarFactoryFilterer) WatchPairAdded(opts *bind.WatchOpts, sink chan<- *SmarFactoryPairAdded, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SmarFactory.contract.WatchLogs(opts, "PairAdded", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarFactoryPairAdded)
				if err := _SmarFactory.contract.UnpackLog(event, "PairAdded", log); err != nil {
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

// ParsePairAdded is a log parse operation binding the contract event 0xeda679f3434de965730a28b8b694f2a348c09a2c1bb3e226633b6af24841adc1.
//
// Solidity: event PairAdded(address indexed token0, address indexed token1, address pair, uint256 totalPair)
func (_SmarFactory *SmarFactoryFilterer) ParsePairAdded(log types.Log) (*SmarFactoryPairAdded, error) {
	event := new(SmarFactoryPairAdded)
	if err := _SmarFactory.contract.UnpackLog(event, "PairAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SmarFactoryPairCreatedIterator is returned from FilterPairCreated and is used to iterate over the raw logs and unpacked data for PairCreated events raised by the SmarFactory contract.
type SmarFactoryPairCreatedIterator struct {
	Event *SmarFactoryPairCreated // Event containing the contract specifics and raw log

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
func (it *SmarFactoryPairCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SmarFactoryPairCreated)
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
		it.Event = new(SmarFactoryPairCreated)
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
func (it *SmarFactoryPairCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SmarFactoryPairCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SmarFactoryPairCreated represents a PairCreated event raised by the SmarFactory contract.
type SmarFactoryPairCreated struct {
	Token0    common.Address
	Token1    common.Address
	Pair      common.Address
	TotalPair *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPairCreated is a free log retrieval operation binding the contract event 0x0d3648bd0f6ba80134a33ba9275ac585d9d315f0ad8355cddefde31afa28d0e9.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, address pair, uint256 totalPair)
func (_SmarFactory *SmarFactoryFilterer) FilterPairCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*SmarFactoryPairCreatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SmarFactory.contract.FilterLogs(opts, "PairCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &SmarFactoryPairCreatedIterator{contract: _SmarFactory.contract, event: "PairCreated", logs: logs, sub: sub}, nil
}

// WatchPairCreated is a free log subscription operation binding the contract event 0x0d3648bd0f6ba80134a33ba9275ac585d9d315f0ad8355cddefde31afa28d0e9.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, address pair, uint256 totalPair)
func (_SmarFactory *SmarFactoryFilterer) WatchPairCreated(opts *bind.WatchOpts, sink chan<- *SmarFactoryPairCreated, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SmarFactory.contract.WatchLogs(opts, "PairCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SmarFactoryPairCreated)
				if err := _SmarFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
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

// ParsePairCreated is a log parse operation binding the contract event 0x0d3648bd0f6ba80134a33ba9275ac585d9d315f0ad8355cddefde31afa28d0e9.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, address pair, uint256 totalPair)
func (_SmarFactory *SmarFactoryFilterer) ParsePairCreated(log types.Log) (*SmarFactoryPairCreated, error) {
	event := new(SmarFactoryPairCreated)
	if err := _SmarFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
