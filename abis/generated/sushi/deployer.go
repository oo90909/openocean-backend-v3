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

// MasterDeployerMetaData contains all meta data concerning the MasterDeployer contract.
var MasterDeployerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_barFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_barFeeTo\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_bento\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"InvalidBarFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotWhitelisted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"}],\"name\":\"AddToWhitelist\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"barFee\",\"type\":\"uint256\"}],\"name\":\"BarFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"deployData\",\"type\":\"bytes\"}],\"name\":\"DeployPool\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"}],\"name\":\"RemoveFromWhitelist\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"}],\"name\":\"addToWhitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"barFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"barFeeTo\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bento\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_deployData\",\"type\":\"bytes\"}],\"name\":\"deployPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"pools\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"}],\"name\":\"removeFromWhitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_barFee\",\"type\":\"uint256\"}],\"name\":\"setBarFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"whitelistedFactories\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// MasterDeployerABI is the input ABI used to generate the binding from.
// Deprecated: Use MasterDeployerMetaData.ABI instead.
var MasterDeployerABI = MasterDeployerMetaData.ABI

// MasterDeployer is an auto generated Go binding around an Ethereum contract.
type MasterDeployer struct {
	MasterDeployerCaller     // Read-only binding to the contract
	MasterDeployerTransactor // Write-only binding to the contract
	MasterDeployerFilterer   // Log filterer for contract events
}

// MasterDeployerCaller is an auto generated read-only Go binding around an Ethereum contract.
type MasterDeployerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MasterDeployerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MasterDeployerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MasterDeployerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MasterDeployerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MasterDeployerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MasterDeployerSession struct {
	Contract     *MasterDeployer   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MasterDeployerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MasterDeployerCallerSession struct {
	Contract *MasterDeployerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// MasterDeployerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MasterDeployerTransactorSession struct {
	Contract     *MasterDeployerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// MasterDeployerRaw is an auto generated low-level Go binding around an Ethereum contract.
type MasterDeployerRaw struct {
	Contract *MasterDeployer // Generic contract binding to access the raw methods on
}

// MasterDeployerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MasterDeployerCallerRaw struct {
	Contract *MasterDeployerCaller // Generic read-only contract binding to access the raw methods on
}

// MasterDeployerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MasterDeployerTransactorRaw struct {
	Contract *MasterDeployerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMasterDeployer creates a new instance of MasterDeployer, bound to a specific deployed contract.
func NewMasterDeployer(address common.Address, backend bind.ContractBackend) (*MasterDeployer, error) {
	contract, err := bindMasterDeployer(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MasterDeployer{MasterDeployerCaller: MasterDeployerCaller{contract: contract}, MasterDeployerTransactor: MasterDeployerTransactor{contract: contract}, MasterDeployerFilterer: MasterDeployerFilterer{contract: contract}}, nil
}

// NewMasterDeployerCaller creates a new read-only instance of MasterDeployer, bound to a specific deployed contract.
func NewMasterDeployerCaller(address common.Address, caller bind.ContractCaller) (*MasterDeployerCaller, error) {
	contract, err := bindMasterDeployer(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MasterDeployerCaller{contract: contract}, nil
}

// NewMasterDeployerTransactor creates a new write-only instance of MasterDeployer, bound to a specific deployed contract.
func NewMasterDeployerTransactor(address common.Address, transactor bind.ContractTransactor) (*MasterDeployerTransactor, error) {
	contract, err := bindMasterDeployer(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MasterDeployerTransactor{contract: contract}, nil
}

// NewMasterDeployerFilterer creates a new log filterer instance of MasterDeployer, bound to a specific deployed contract.
func NewMasterDeployerFilterer(address common.Address, filterer bind.ContractFilterer) (*MasterDeployerFilterer, error) {
	contract, err := bindMasterDeployer(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MasterDeployerFilterer{contract: contract}, nil
}

// bindMasterDeployer binds a generic wrapper to an already deployed contract.
func bindMasterDeployer(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MasterDeployerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MasterDeployer *MasterDeployerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MasterDeployer.Contract.MasterDeployerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MasterDeployer *MasterDeployerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MasterDeployer.Contract.MasterDeployerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MasterDeployer *MasterDeployerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MasterDeployer.Contract.MasterDeployerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MasterDeployer *MasterDeployerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MasterDeployer.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MasterDeployer *MasterDeployerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MasterDeployer.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MasterDeployer *MasterDeployerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MasterDeployer.Contract.contract.Transact(opts, method, params...)
}

// BarFee is a free data retrieval call binding the contract method 0xc14ad802.
//
// Solidity: function barFee() view returns(uint256)
func (_MasterDeployer *MasterDeployerCaller) BarFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MasterDeployer.contract.Call(opts, &out, "barFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BarFee is a free data retrieval call binding the contract method 0xc14ad802.
//
// Solidity: function barFee() view returns(uint256)
func (_MasterDeployer *MasterDeployerSession) BarFee() (*big.Int, error) {
	return _MasterDeployer.Contract.BarFee(&_MasterDeployer.CallOpts)
}

// BarFee is a free data retrieval call binding the contract method 0xc14ad802.
//
// Solidity: function barFee() view returns(uint256)
func (_MasterDeployer *MasterDeployerCallerSession) BarFee() (*big.Int, error) {
	return _MasterDeployer.Contract.BarFee(&_MasterDeployer.CallOpts)
}

// BarFeeTo is a free data retrieval call binding the contract method 0x0c0a0cd2.
//
// Solidity: function barFeeTo() view returns(address)
func (_MasterDeployer *MasterDeployerCaller) BarFeeTo(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MasterDeployer.contract.Call(opts, &out, "barFeeTo")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BarFeeTo is a free data retrieval call binding the contract method 0x0c0a0cd2.
//
// Solidity: function barFeeTo() view returns(address)
func (_MasterDeployer *MasterDeployerSession) BarFeeTo() (common.Address, error) {
	return _MasterDeployer.Contract.BarFeeTo(&_MasterDeployer.CallOpts)
}

// BarFeeTo is a free data retrieval call binding the contract method 0x0c0a0cd2.
//
// Solidity: function barFeeTo() view returns(address)
func (_MasterDeployer *MasterDeployerCallerSession) BarFeeTo() (common.Address, error) {
	return _MasterDeployer.Contract.BarFeeTo(&_MasterDeployer.CallOpts)
}

// Bento is a free data retrieval call binding the contract method 0x4da31827.
//
// Solidity: function bento() view returns(address)
func (_MasterDeployer *MasterDeployerCaller) Bento(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MasterDeployer.contract.Call(opts, &out, "bento")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Bento is a free data retrieval call binding the contract method 0x4da31827.
//
// Solidity: function bento() view returns(address)
func (_MasterDeployer *MasterDeployerSession) Bento() (common.Address, error) {
	return _MasterDeployer.Contract.Bento(&_MasterDeployer.CallOpts)
}

// Bento is a free data retrieval call binding the contract method 0x4da31827.
//
// Solidity: function bento() view returns(address)
func (_MasterDeployer *MasterDeployerCallerSession) Bento() (common.Address, error) {
	return _MasterDeployer.Contract.Bento(&_MasterDeployer.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MasterDeployer *MasterDeployerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MasterDeployer.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MasterDeployer *MasterDeployerSession) Owner() (common.Address, error) {
	return _MasterDeployer.Contract.Owner(&_MasterDeployer.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MasterDeployer *MasterDeployerCallerSession) Owner() (common.Address, error) {
	return _MasterDeployer.Contract.Owner(&_MasterDeployer.CallOpts)
}

// Pools is a free data retrieval call binding the contract method 0xa4063dbc.
//
// Solidity: function pools(address ) view returns(bool)
func (_MasterDeployer *MasterDeployerCaller) Pools(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _MasterDeployer.contract.Call(opts, &out, "pools", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Pools is a free data retrieval call binding the contract method 0xa4063dbc.
//
// Solidity: function pools(address ) view returns(bool)
func (_MasterDeployer *MasterDeployerSession) Pools(arg0 common.Address) (bool, error) {
	return _MasterDeployer.Contract.Pools(&_MasterDeployer.CallOpts, arg0)
}

// Pools is a free data retrieval call binding the contract method 0xa4063dbc.
//
// Solidity: function pools(address ) view returns(bool)
func (_MasterDeployer *MasterDeployerCallerSession) Pools(arg0 common.Address) (bool, error) {
	return _MasterDeployer.Contract.Pools(&_MasterDeployer.CallOpts, arg0)
}

// WhitelistedFactories is a free data retrieval call binding the contract method 0x6f50f2f4.
//
// Solidity: function whitelistedFactories(address ) view returns(bool)
func (_MasterDeployer *MasterDeployerCaller) WhitelistedFactories(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _MasterDeployer.contract.Call(opts, &out, "whitelistedFactories", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// WhitelistedFactories is a free data retrieval call binding the contract method 0x6f50f2f4.
//
// Solidity: function whitelistedFactories(address ) view returns(bool)
func (_MasterDeployer *MasterDeployerSession) WhitelistedFactories(arg0 common.Address) (bool, error) {
	return _MasterDeployer.Contract.WhitelistedFactories(&_MasterDeployer.CallOpts, arg0)
}

// WhitelistedFactories is a free data retrieval call binding the contract method 0x6f50f2f4.
//
// Solidity: function whitelistedFactories(address ) view returns(bool)
func (_MasterDeployer *MasterDeployerCallerSession) WhitelistedFactories(arg0 common.Address) (bool, error) {
	return _MasterDeployer.Contract.WhitelistedFactories(&_MasterDeployer.CallOpts, arg0)
}

// AddToWhitelist is a paid mutator transaction binding the contract method 0xe43252d7.
//
// Solidity: function addToWhitelist(address _factory) returns()
func (_MasterDeployer *MasterDeployerTransactor) AddToWhitelist(opts *bind.TransactOpts, _factory common.Address) (*types.Transaction, error) {
	return _MasterDeployer.contract.Transact(opts, "addToWhitelist", _factory)
}

// AddToWhitelist is a paid mutator transaction binding the contract method 0xe43252d7.
//
// Solidity: function addToWhitelist(address _factory) returns()
func (_MasterDeployer *MasterDeployerSession) AddToWhitelist(_factory common.Address) (*types.Transaction, error) {
	return _MasterDeployer.Contract.AddToWhitelist(&_MasterDeployer.TransactOpts, _factory)
}

// AddToWhitelist is a paid mutator transaction binding the contract method 0xe43252d7.
//
// Solidity: function addToWhitelist(address _factory) returns()
func (_MasterDeployer *MasterDeployerTransactorSession) AddToWhitelist(_factory common.Address) (*types.Transaction, error) {
	return _MasterDeployer.Contract.AddToWhitelist(&_MasterDeployer.TransactOpts, _factory)
}

// DeployPool is a paid mutator transaction binding the contract method 0x250558dc.
//
// Solidity: function deployPool(address _factory, bytes _deployData) returns(address pool)
func (_MasterDeployer *MasterDeployerTransactor) DeployPool(opts *bind.TransactOpts, _factory common.Address, _deployData []byte) (*types.Transaction, error) {
	return _MasterDeployer.contract.Transact(opts, "deployPool", _factory, _deployData)
}

// DeployPool is a paid mutator transaction binding the contract method 0x250558dc.
//
// Solidity: function deployPool(address _factory, bytes _deployData) returns(address pool)
func (_MasterDeployer *MasterDeployerSession) DeployPool(_factory common.Address, _deployData []byte) (*types.Transaction, error) {
	return _MasterDeployer.Contract.DeployPool(&_MasterDeployer.TransactOpts, _factory, _deployData)
}

// DeployPool is a paid mutator transaction binding the contract method 0x250558dc.
//
// Solidity: function deployPool(address _factory, bytes _deployData) returns(address pool)
func (_MasterDeployer *MasterDeployerTransactorSession) DeployPool(_factory common.Address, _deployData []byte) (*types.Transaction, error) {
	return _MasterDeployer.Contract.DeployPool(&_MasterDeployer.TransactOpts, _factory, _deployData)
}

// RemoveFromWhitelist is a paid mutator transaction binding the contract method 0x8ab1d681.
//
// Solidity: function removeFromWhitelist(address _factory) returns()
func (_MasterDeployer *MasterDeployerTransactor) RemoveFromWhitelist(opts *bind.TransactOpts, _factory common.Address) (*types.Transaction, error) {
	return _MasterDeployer.contract.Transact(opts, "removeFromWhitelist", _factory)
}

// RemoveFromWhitelist is a paid mutator transaction binding the contract method 0x8ab1d681.
//
// Solidity: function removeFromWhitelist(address _factory) returns()
func (_MasterDeployer *MasterDeployerSession) RemoveFromWhitelist(_factory common.Address) (*types.Transaction, error) {
	return _MasterDeployer.Contract.RemoveFromWhitelist(&_MasterDeployer.TransactOpts, _factory)
}

// RemoveFromWhitelist is a paid mutator transaction binding the contract method 0x8ab1d681.
//
// Solidity: function removeFromWhitelist(address _factory) returns()
func (_MasterDeployer *MasterDeployerTransactorSession) RemoveFromWhitelist(_factory common.Address) (*types.Transaction, error) {
	return _MasterDeployer.Contract.RemoveFromWhitelist(&_MasterDeployer.TransactOpts, _factory)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MasterDeployer *MasterDeployerTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MasterDeployer.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MasterDeployer *MasterDeployerSession) RenounceOwnership() (*types.Transaction, error) {
	return _MasterDeployer.Contract.RenounceOwnership(&_MasterDeployer.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MasterDeployer *MasterDeployerTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _MasterDeployer.Contract.RenounceOwnership(&_MasterDeployer.TransactOpts)
}

// SetBarFee is a paid mutator transaction binding the contract method 0x06e22d12.
//
// Solidity: function setBarFee(uint256 _barFee) returns()
func (_MasterDeployer *MasterDeployerTransactor) SetBarFee(opts *bind.TransactOpts, _barFee *big.Int) (*types.Transaction, error) {
	return _MasterDeployer.contract.Transact(opts, "setBarFee", _barFee)
}

// SetBarFee is a paid mutator transaction binding the contract method 0x06e22d12.
//
// Solidity: function setBarFee(uint256 _barFee) returns()
func (_MasterDeployer *MasterDeployerSession) SetBarFee(_barFee *big.Int) (*types.Transaction, error) {
	return _MasterDeployer.Contract.SetBarFee(&_MasterDeployer.TransactOpts, _barFee)
}

// SetBarFee is a paid mutator transaction binding the contract method 0x06e22d12.
//
// Solidity: function setBarFee(uint256 _barFee) returns()
func (_MasterDeployer *MasterDeployerTransactorSession) SetBarFee(_barFee *big.Int) (*types.Transaction, error) {
	return _MasterDeployer.Contract.SetBarFee(&_MasterDeployer.TransactOpts, _barFee)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MasterDeployer *MasterDeployerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _MasterDeployer.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MasterDeployer *MasterDeployerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MasterDeployer.Contract.TransferOwnership(&_MasterDeployer.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MasterDeployer *MasterDeployerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MasterDeployer.Contract.TransferOwnership(&_MasterDeployer.TransactOpts, newOwner)
}

// MasterDeployerAddToWhitelistIterator is returned from FilterAddToWhitelist and is used to iterate over the raw logs and unpacked data for AddToWhitelist events raised by the MasterDeployer contract.
type MasterDeployerAddToWhitelistIterator struct {
	Event *MasterDeployerAddToWhitelist // Event containing the contract specifics and raw log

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
func (it *MasterDeployerAddToWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MasterDeployerAddToWhitelist)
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
		it.Event = new(MasterDeployerAddToWhitelist)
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
func (it *MasterDeployerAddToWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MasterDeployerAddToWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MasterDeployerAddToWhitelist represents a AddToWhitelist event raised by the MasterDeployer contract.
type MasterDeployerAddToWhitelist struct {
	Factory common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterAddToWhitelist is a free log retrieval operation binding the contract event 0x75b2135d1c8c3519f3c09c43fe6527089ef09f40c7981ebf0ed46e79e79032c7.
//
// Solidity: event AddToWhitelist(address indexed factory)
func (_MasterDeployer *MasterDeployerFilterer) FilterAddToWhitelist(opts *bind.FilterOpts, factory []common.Address) (*MasterDeployerAddToWhitelistIterator, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _MasterDeployer.contract.FilterLogs(opts, "AddToWhitelist", factoryRule)
	if err != nil {
		return nil, err
	}
	return &MasterDeployerAddToWhitelistIterator{contract: _MasterDeployer.contract, event: "AddToWhitelist", logs: logs, sub: sub}, nil
}

// WatchAddToWhitelist is a free log subscription operation binding the contract event 0x75b2135d1c8c3519f3c09c43fe6527089ef09f40c7981ebf0ed46e79e79032c7.
//
// Solidity: event AddToWhitelist(address indexed factory)
func (_MasterDeployer *MasterDeployerFilterer) WatchAddToWhitelist(opts *bind.WatchOpts, sink chan<- *MasterDeployerAddToWhitelist, factory []common.Address) (event.Subscription, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _MasterDeployer.contract.WatchLogs(opts, "AddToWhitelist", factoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MasterDeployerAddToWhitelist)
				if err := _MasterDeployer.contract.UnpackLog(event, "AddToWhitelist", log); err != nil {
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

// ParseAddToWhitelist is a log parse operation binding the contract event 0x75b2135d1c8c3519f3c09c43fe6527089ef09f40c7981ebf0ed46e79e79032c7.
//
// Solidity: event AddToWhitelist(address indexed factory)
func (_MasterDeployer *MasterDeployerFilterer) ParseAddToWhitelist(log types.Log) (*MasterDeployerAddToWhitelist, error) {
	event := new(MasterDeployerAddToWhitelist)
	if err := _MasterDeployer.contract.UnpackLog(event, "AddToWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MasterDeployerBarFeeUpdatedIterator is returned from FilterBarFeeUpdated and is used to iterate over the raw logs and unpacked data for BarFeeUpdated events raised by the MasterDeployer contract.
type MasterDeployerBarFeeUpdatedIterator struct {
	Event *MasterDeployerBarFeeUpdated // Event containing the contract specifics and raw log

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
func (it *MasterDeployerBarFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MasterDeployerBarFeeUpdated)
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
		it.Event = new(MasterDeployerBarFeeUpdated)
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
func (it *MasterDeployerBarFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MasterDeployerBarFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MasterDeployerBarFeeUpdated represents a BarFeeUpdated event raised by the MasterDeployer contract.
type MasterDeployerBarFeeUpdated struct {
	BarFee *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBarFeeUpdated is a free log retrieval operation binding the contract event 0x880a5214911723edb25bb08410581af1de2e40c52eda03920990c4bc27011fb6.
//
// Solidity: event BarFeeUpdated(uint256 indexed barFee)
func (_MasterDeployer *MasterDeployerFilterer) FilterBarFeeUpdated(opts *bind.FilterOpts, barFee []*big.Int) (*MasterDeployerBarFeeUpdatedIterator, error) {

	var barFeeRule []interface{}
	for _, barFeeItem := range barFee {
		barFeeRule = append(barFeeRule, barFeeItem)
	}

	logs, sub, err := _MasterDeployer.contract.FilterLogs(opts, "BarFeeUpdated", barFeeRule)
	if err != nil {
		return nil, err
	}
	return &MasterDeployerBarFeeUpdatedIterator{contract: _MasterDeployer.contract, event: "BarFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchBarFeeUpdated is a free log subscription operation binding the contract event 0x880a5214911723edb25bb08410581af1de2e40c52eda03920990c4bc27011fb6.
//
// Solidity: event BarFeeUpdated(uint256 indexed barFee)
func (_MasterDeployer *MasterDeployerFilterer) WatchBarFeeUpdated(opts *bind.WatchOpts, sink chan<- *MasterDeployerBarFeeUpdated, barFee []*big.Int) (event.Subscription, error) {

	var barFeeRule []interface{}
	for _, barFeeItem := range barFee {
		barFeeRule = append(barFeeRule, barFeeItem)
	}

	logs, sub, err := _MasterDeployer.contract.WatchLogs(opts, "BarFeeUpdated", barFeeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MasterDeployerBarFeeUpdated)
				if err := _MasterDeployer.contract.UnpackLog(event, "BarFeeUpdated", log); err != nil {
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

// ParseBarFeeUpdated is a log parse operation binding the contract event 0x880a5214911723edb25bb08410581af1de2e40c52eda03920990c4bc27011fb6.
//
// Solidity: event BarFeeUpdated(uint256 indexed barFee)
func (_MasterDeployer *MasterDeployerFilterer) ParseBarFeeUpdated(log types.Log) (*MasterDeployerBarFeeUpdated, error) {
	event := new(MasterDeployerBarFeeUpdated)
	if err := _MasterDeployer.contract.UnpackLog(event, "BarFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MasterDeployerDeployPoolIterator is returned from FilterDeployPool and is used to iterate over the raw logs and unpacked data for DeployPool events raised by the MasterDeployer contract.
type MasterDeployerDeployPoolIterator struct {
	Event *MasterDeployerDeployPool // Event containing the contract specifics and raw log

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
func (it *MasterDeployerDeployPoolIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MasterDeployerDeployPool)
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
		it.Event = new(MasterDeployerDeployPool)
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
func (it *MasterDeployerDeployPoolIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MasterDeployerDeployPoolIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MasterDeployerDeployPool represents a DeployPool event raised by the MasterDeployer contract.
type MasterDeployerDeployPool struct {
	Factory    common.Address
	Pool       common.Address
	DeployData []byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDeployPool is a free log retrieval operation binding the contract event 0xe469f9471ac1d98222517eb2cdff1ef4df5f7880269173bb782bb78e499d9de3.
//
// Solidity: event DeployPool(address indexed factory, address indexed pool, bytes deployData)
func (_MasterDeployer *MasterDeployerFilterer) FilterDeployPool(opts *bind.FilterOpts, factory []common.Address, pool []common.Address) (*MasterDeployerDeployPoolIterator, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}
	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _MasterDeployer.contract.FilterLogs(opts, "DeployPool", factoryRule, poolRule)
	if err != nil {
		return nil, err
	}
	return &MasterDeployerDeployPoolIterator{contract: _MasterDeployer.contract, event: "DeployPool", logs: logs, sub: sub}, nil
}

// WatchDeployPool is a free log subscription operation binding the contract event 0xe469f9471ac1d98222517eb2cdff1ef4df5f7880269173bb782bb78e499d9de3.
//
// Solidity: event DeployPool(address indexed factory, address indexed pool, bytes deployData)
func (_MasterDeployer *MasterDeployerFilterer) WatchDeployPool(opts *bind.WatchOpts, sink chan<- *MasterDeployerDeployPool, factory []common.Address, pool []common.Address) (event.Subscription, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}
	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _MasterDeployer.contract.WatchLogs(opts, "DeployPool", factoryRule, poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MasterDeployerDeployPool)
				if err := _MasterDeployer.contract.UnpackLog(event, "DeployPool", log); err != nil {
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

// ParseDeployPool is a log parse operation binding the contract event 0xe469f9471ac1d98222517eb2cdff1ef4df5f7880269173bb782bb78e499d9de3.
//
// Solidity: event DeployPool(address indexed factory, address indexed pool, bytes deployData)
func (_MasterDeployer *MasterDeployerFilterer) ParseDeployPool(log types.Log) (*MasterDeployerDeployPool, error) {
	event := new(MasterDeployerDeployPool)
	if err := _MasterDeployer.contract.UnpackLog(event, "DeployPool", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MasterDeployerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the MasterDeployer contract.
type MasterDeployerOwnershipTransferredIterator struct {
	Event *MasterDeployerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *MasterDeployerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MasterDeployerOwnershipTransferred)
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
		it.Event = new(MasterDeployerOwnershipTransferred)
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
func (it *MasterDeployerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MasterDeployerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MasterDeployerOwnershipTransferred represents a OwnershipTransferred event raised by the MasterDeployer contract.
type MasterDeployerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MasterDeployer *MasterDeployerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*MasterDeployerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MasterDeployer.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MasterDeployerOwnershipTransferredIterator{contract: _MasterDeployer.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MasterDeployer *MasterDeployerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *MasterDeployerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MasterDeployer.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MasterDeployerOwnershipTransferred)
				if err := _MasterDeployer.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_MasterDeployer *MasterDeployerFilterer) ParseOwnershipTransferred(log types.Log) (*MasterDeployerOwnershipTransferred, error) {
	event := new(MasterDeployerOwnershipTransferred)
	if err := _MasterDeployer.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MasterDeployerRemoveFromWhitelistIterator is returned from FilterRemoveFromWhitelist and is used to iterate over the raw logs and unpacked data for RemoveFromWhitelist events raised by the MasterDeployer contract.
type MasterDeployerRemoveFromWhitelistIterator struct {
	Event *MasterDeployerRemoveFromWhitelist // Event containing the contract specifics and raw log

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
func (it *MasterDeployerRemoveFromWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MasterDeployerRemoveFromWhitelist)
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
		it.Event = new(MasterDeployerRemoveFromWhitelist)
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
func (it *MasterDeployerRemoveFromWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MasterDeployerRemoveFromWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MasterDeployerRemoveFromWhitelist represents a RemoveFromWhitelist event raised by the MasterDeployer contract.
type MasterDeployerRemoveFromWhitelist struct {
	Factory common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRemoveFromWhitelist is a free log retrieval operation binding the contract event 0x1f756c8b089af6b33ee121fee8badac2553a2fa89c0575ea91ff8792617746c2.
//
// Solidity: event RemoveFromWhitelist(address indexed factory)
func (_MasterDeployer *MasterDeployerFilterer) FilterRemoveFromWhitelist(opts *bind.FilterOpts, factory []common.Address) (*MasterDeployerRemoveFromWhitelistIterator, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _MasterDeployer.contract.FilterLogs(opts, "RemoveFromWhitelist", factoryRule)
	if err != nil {
		return nil, err
	}
	return &MasterDeployerRemoveFromWhitelistIterator{contract: _MasterDeployer.contract, event: "RemoveFromWhitelist", logs: logs, sub: sub}, nil
}

// WatchRemoveFromWhitelist is a free log subscription operation binding the contract event 0x1f756c8b089af6b33ee121fee8badac2553a2fa89c0575ea91ff8792617746c2.
//
// Solidity: event RemoveFromWhitelist(address indexed factory)
func (_MasterDeployer *MasterDeployerFilterer) WatchRemoveFromWhitelist(opts *bind.WatchOpts, sink chan<- *MasterDeployerRemoveFromWhitelist, factory []common.Address) (event.Subscription, error) {

	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _MasterDeployer.contract.WatchLogs(opts, "RemoveFromWhitelist", factoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MasterDeployerRemoveFromWhitelist)
				if err := _MasterDeployer.contract.UnpackLog(event, "RemoveFromWhitelist", log); err != nil {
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

// ParseRemoveFromWhitelist is a log parse operation binding the contract event 0x1f756c8b089af6b33ee121fee8badac2553a2fa89c0575ea91ff8792617746c2.
//
// Solidity: event RemoveFromWhitelist(address indexed factory)
func (_MasterDeployer *MasterDeployerFilterer) ParseRemoveFromWhitelist(log types.Log) (*MasterDeployerRemoveFromWhitelist, error) {
	event := new(MasterDeployerRemoveFromWhitelist)
	if err := _MasterDeployer.contract.UnpackLog(event, "RemoveFromWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
