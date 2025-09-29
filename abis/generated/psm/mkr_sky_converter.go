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

// MkrSkyConverterMetaData contains all meta data concerning the MkrSkyConverter contract.
var MkrSkyConverterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"mkr_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sky_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"rate_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"skyAmt\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"take\",\"type\":\"uint256\"}],\"name\":\"Collect\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Deny\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"name\":\"File\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"mkrAmt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"skyAmt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"skyFee\",\"type\":\"uint256\"}],\"name\":\"MkrToSky\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"Rely\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"skyAmt\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"collect\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"take_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"deny\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"what\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"data\",\"type\":\"uint256\"}],\"name\":\"file\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"mkr\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"mkrAmt\",\"type\":\"uint256\"}],\"name\":\"mkrToSky\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"}],\"name\":\"rely\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sky\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"take\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"wards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// MkrSkyConverterABI is the input ABI used to generate the binding from.
// Deprecated: Use MkrSkyConverterMetaData.ABI instead.
var MkrSkyConverterABI = MkrSkyConverterMetaData.ABI

// MkrSkyConverter is an auto generated Go binding around an Ethereum contract.
type MkrSkyConverter struct {
	MkrSkyConverterCaller     // Read-only binding to the contract
	MkrSkyConverterTransactor // Write-only binding to the contract
	MkrSkyConverterFilterer   // Log filterer for contract events
}

// MkrSkyConverterCaller is an auto generated read-only Go binding around an Ethereum contract.
type MkrSkyConverterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MkrSkyConverterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MkrSkyConverterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MkrSkyConverterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MkrSkyConverterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MkrSkyConverterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MkrSkyConverterSession struct {
	Contract     *MkrSkyConverter  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MkrSkyConverterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MkrSkyConverterCallerSession struct {
	Contract *MkrSkyConverterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// MkrSkyConverterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MkrSkyConverterTransactorSession struct {
	Contract     *MkrSkyConverterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// MkrSkyConverterRaw is an auto generated low-level Go binding around an Ethereum contract.
type MkrSkyConverterRaw struct {
	Contract *MkrSkyConverter // Generic contract binding to access the raw methods on
}

// MkrSkyConverterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MkrSkyConverterCallerRaw struct {
	Contract *MkrSkyConverterCaller // Generic read-only contract binding to access the raw methods on
}

// MkrSkyConverterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MkrSkyConverterTransactorRaw struct {
	Contract *MkrSkyConverterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMkrSkyConverter creates a new instance of MkrSkyConverter, bound to a specific deployed contract.
func NewMkrSkyConverter(address common.Address, backend bind.ContractBackend) (*MkrSkyConverter, error) {
	contract, err := bindMkrSkyConverter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverter{MkrSkyConverterCaller: MkrSkyConverterCaller{contract: contract}, MkrSkyConverterTransactor: MkrSkyConverterTransactor{contract: contract}, MkrSkyConverterFilterer: MkrSkyConverterFilterer{contract: contract}}, nil
}

// NewMkrSkyConverterCaller creates a new read-only instance of MkrSkyConverter, bound to a specific deployed contract.
func NewMkrSkyConverterCaller(address common.Address, caller bind.ContractCaller) (*MkrSkyConverterCaller, error) {
	contract, err := bindMkrSkyConverter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterCaller{contract: contract}, nil
}

// NewMkrSkyConverterTransactor creates a new write-only instance of MkrSkyConverter, bound to a specific deployed contract.
func NewMkrSkyConverterTransactor(address common.Address, transactor bind.ContractTransactor) (*MkrSkyConverterTransactor, error) {
	contract, err := bindMkrSkyConverter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterTransactor{contract: contract}, nil
}

// NewMkrSkyConverterFilterer creates a new log filterer instance of MkrSkyConverter, bound to a specific deployed contract.
func NewMkrSkyConverterFilterer(address common.Address, filterer bind.ContractFilterer) (*MkrSkyConverterFilterer, error) {
	contract, err := bindMkrSkyConverter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterFilterer{contract: contract}, nil
}

// bindMkrSkyConverter binds a generic wrapper to an already deployed contract.
func bindMkrSkyConverter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MkrSkyConverterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MkrSkyConverter *MkrSkyConverterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MkrSkyConverter.Contract.MkrSkyConverterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MkrSkyConverter *MkrSkyConverterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.MkrSkyConverterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MkrSkyConverter *MkrSkyConverterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.MkrSkyConverterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MkrSkyConverter *MkrSkyConverterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MkrSkyConverter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MkrSkyConverter *MkrSkyConverterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MkrSkyConverter *MkrSkyConverterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.contract.Transact(opts, method, params...)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCaller) Fee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "fee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterSession) Fee() (*big.Int, error) {
	return _MkrSkyConverter.Contract.Fee(&_MkrSkyConverter.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Fee() (*big.Int, error) {
	return _MkrSkyConverter.Contract.Fee(&_MkrSkyConverter.CallOpts)
}

// Mkr is a free data retrieval call binding the contract method 0x7e992cb8.
//
// Solidity: function mkr() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterCaller) Mkr(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "mkr")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Mkr is a free data retrieval call binding the contract method 0x7e992cb8.
//
// Solidity: function mkr() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterSession) Mkr() (common.Address, error) {
	return _MkrSkyConverter.Contract.Mkr(&_MkrSkyConverter.CallOpts)
}

// Mkr is a free data retrieval call binding the contract method 0x7e992cb8.
//
// Solidity: function mkr() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Mkr() (common.Address, error) {
	return _MkrSkyConverter.Contract.Mkr(&_MkrSkyConverter.CallOpts)
}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCaller) Rate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "rate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterSession) Rate() (*big.Int, error) {
	return _MkrSkyConverter.Contract.Rate(&_MkrSkyConverter.CallOpts)
}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Rate() (*big.Int, error) {
	return _MkrSkyConverter.Contract.Rate(&_MkrSkyConverter.CallOpts)
}

// Sky is a free data retrieval call binding the contract method 0x69231804.
//
// Solidity: function sky() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterCaller) Sky(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "sky")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Sky is a free data retrieval call binding the contract method 0x69231804.
//
// Solidity: function sky() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterSession) Sky() (common.Address, error) {
	return _MkrSkyConverter.Contract.Sky(&_MkrSkyConverter.CallOpts)
}

// Sky is a free data retrieval call binding the contract method 0x69231804.
//
// Solidity: function sky() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Sky() (common.Address, error) {
	return _MkrSkyConverter.Contract.Sky(&_MkrSkyConverter.CallOpts)
}

// Take is a free data retrieval call binding the contract method 0x159090bd.
//
// Solidity: function take() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCaller) Take(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "take")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Take is a free data retrieval call binding the contract method 0x159090bd.
//
// Solidity: function take() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterSession) Take() (*big.Int, error) {
	return _MkrSkyConverter.Contract.Take(&_MkrSkyConverter.CallOpts)
}

// Take is a free data retrieval call binding the contract method 0x159090bd.
//
// Solidity: function take() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Take() (*big.Int, error) {
	return _MkrSkyConverter.Contract.Take(&_MkrSkyConverter.CallOpts)
}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCaller) Wards(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "wards", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterSession) Wards(arg0 common.Address) (*big.Int, error) {
	return _MkrSkyConverter.Contract.Wards(&_MkrSkyConverter.CallOpts, arg0)
}

// Wards is a free data retrieval call binding the contract method 0xbf353dbb.
//
// Solidity: function wards(address ) view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Wards(arg0 common.Address) (*big.Int, error) {
	return _MkrSkyConverter.Contract.Wards(&_MkrSkyConverter.CallOpts, arg0)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 skyAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactor) Burn(opts *bind.TransactOpts, skyAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.contract.Transact(opts, "burn", skyAmt)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 skyAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterSession) Burn(skyAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.Burn(&_MkrSkyConverter.TransactOpts, skyAmt)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 skyAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactorSession) Burn(skyAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.Burn(&_MkrSkyConverter.TransactOpts, skyAmt)
}

// Collect is a paid mutator transaction binding the contract method 0x06ec16f8.
//
// Solidity: function collect(address to) returns(uint256 take_)
func (_MkrSkyConverter *MkrSkyConverterTransactor) Collect(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.contract.Transact(opts, "collect", to)
}

// Collect is a paid mutator transaction binding the contract method 0x06ec16f8.
//
// Solidity: function collect(address to) returns(uint256 take_)
func (_MkrSkyConverter *MkrSkyConverterSession) Collect(to common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.Collect(&_MkrSkyConverter.TransactOpts, to)
}

// Collect is a paid mutator transaction binding the contract method 0x06ec16f8.
//
// Solidity: function collect(address to) returns(uint256 take_)
func (_MkrSkyConverter *MkrSkyConverterTransactorSession) Collect(to common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.Collect(&_MkrSkyConverter.TransactOpts, to)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactor) Deny(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.contract.Transact(opts, "deny", usr)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_MkrSkyConverter *MkrSkyConverterSession) Deny(usr common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.Deny(&_MkrSkyConverter.TransactOpts, usr)
}

// Deny is a paid mutator transaction binding the contract method 0x9c52a7f1.
//
// Solidity: function deny(address usr) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactorSession) Deny(usr common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.Deny(&_MkrSkyConverter.TransactOpts, usr)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactor) File(opts *bind.TransactOpts, what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.contract.Transact(opts, "file", what, data)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_MkrSkyConverter *MkrSkyConverterSession) File(what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.File(&_MkrSkyConverter.TransactOpts, what, data)
}

// File is a paid mutator transaction binding the contract method 0x29ae8114.
//
// Solidity: function file(bytes32 what, uint256 data) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactorSession) File(what [32]byte, data *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.File(&_MkrSkyConverter.TransactOpts, what, data)
}

// MkrToSky is a paid mutator transaction binding the contract method 0xab89605a.
//
// Solidity: function mkrToSky(address usr, uint256 mkrAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactor) MkrToSky(opts *bind.TransactOpts, usr common.Address, mkrAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.contract.Transact(opts, "mkrToSky", usr, mkrAmt)
}

// MkrToSky is a paid mutator transaction binding the contract method 0xab89605a.
//
// Solidity: function mkrToSky(address usr, uint256 mkrAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterSession) MkrToSky(usr common.Address, mkrAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.MkrToSky(&_MkrSkyConverter.TransactOpts, usr, mkrAmt)
}

// MkrToSky is a paid mutator transaction binding the contract method 0xab89605a.
//
// Solidity: function mkrToSky(address usr, uint256 mkrAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactorSession) MkrToSky(usr common.Address, mkrAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.MkrToSky(&_MkrSkyConverter.TransactOpts, usr, mkrAmt)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactor) Rely(opts *bind.TransactOpts, usr common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.contract.Transact(opts, "rely", usr)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_MkrSkyConverter *MkrSkyConverterSession) Rely(usr common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.Rely(&_MkrSkyConverter.TransactOpts, usr)
}

// Rely is a paid mutator transaction binding the contract method 0x65fae35e.
//
// Solidity: function rely(address usr) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactorSession) Rely(usr common.Address) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.Rely(&_MkrSkyConverter.TransactOpts, usr)
}

// MkrSkyConverterBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the MkrSkyConverter contract.
type MkrSkyConverterBurnIterator struct {
	Event *MkrSkyConverterBurn // Event containing the contract specifics and raw log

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
func (it *MkrSkyConverterBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MkrSkyConverterBurn)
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
		it.Event = new(MkrSkyConverterBurn)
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
func (it *MkrSkyConverterBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MkrSkyConverterBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MkrSkyConverterBurn represents a Burn event raised by the MkrSkyConverter contract.
type MkrSkyConverterBurn struct {
	SkyAmt *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xb90306ad06b2a6ff86ddc9327db583062895ef6540e62dc50add009db5b356eb.
//
// Solidity: event Burn(uint256 skyAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) FilterBurn(opts *bind.FilterOpts) (*MkrSkyConverterBurnIterator, error) {

	logs, sub, err := _MkrSkyConverter.contract.FilterLogs(opts, "Burn")
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterBurnIterator{contract: _MkrSkyConverter.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xb90306ad06b2a6ff86ddc9327db583062895ef6540e62dc50add009db5b356eb.
//
// Solidity: event Burn(uint256 skyAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *MkrSkyConverterBurn) (event.Subscription, error) {

	logs, sub, err := _MkrSkyConverter.contract.WatchLogs(opts, "Burn")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MkrSkyConverterBurn)
				if err := _MkrSkyConverter.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0xb90306ad06b2a6ff86ddc9327db583062895ef6540e62dc50add009db5b356eb.
//
// Solidity: event Burn(uint256 skyAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) ParseBurn(log types.Log) (*MkrSkyConverterBurn, error) {
	event := new(MkrSkyConverterBurn)
	if err := _MkrSkyConverter.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MkrSkyConverterCollectIterator is returned from FilterCollect and is used to iterate over the raw logs and unpacked data for Collect events raised by the MkrSkyConverter contract.
type MkrSkyConverterCollectIterator struct {
	Event *MkrSkyConverterCollect // Event containing the contract specifics and raw log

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
func (it *MkrSkyConverterCollectIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MkrSkyConverterCollect)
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
		it.Event = new(MkrSkyConverterCollect)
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
func (it *MkrSkyConverterCollectIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MkrSkyConverterCollectIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MkrSkyConverterCollect represents a Collect event raised by the MkrSkyConverter contract.
type MkrSkyConverterCollect struct {
	To   common.Address
	Take *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterCollect is a free log retrieval operation binding the contract event 0x4256a058fa2b123d727576d3d31e3a272db98ee5fe264e229610ce43dc849999.
//
// Solidity: event Collect(address indexed to, uint256 take)
func (_MkrSkyConverter *MkrSkyConverterFilterer) FilterCollect(opts *bind.FilterOpts, to []common.Address) (*MkrSkyConverterCollectIterator, error) {

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.FilterLogs(opts, "Collect", toRule)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterCollectIterator{contract: _MkrSkyConverter.contract, event: "Collect", logs: logs, sub: sub}, nil
}

// WatchCollect is a free log subscription operation binding the contract event 0x4256a058fa2b123d727576d3d31e3a272db98ee5fe264e229610ce43dc849999.
//
// Solidity: event Collect(address indexed to, uint256 take)
func (_MkrSkyConverter *MkrSkyConverterFilterer) WatchCollect(opts *bind.WatchOpts, sink chan<- *MkrSkyConverterCollect, to []common.Address) (event.Subscription, error) {

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.WatchLogs(opts, "Collect", toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MkrSkyConverterCollect)
				if err := _MkrSkyConverter.contract.UnpackLog(event, "Collect", log); err != nil {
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

// ParseCollect is a log parse operation binding the contract event 0x4256a058fa2b123d727576d3d31e3a272db98ee5fe264e229610ce43dc849999.
//
// Solidity: event Collect(address indexed to, uint256 take)
func (_MkrSkyConverter *MkrSkyConverterFilterer) ParseCollect(log types.Log) (*MkrSkyConverterCollect, error) {
	event := new(MkrSkyConverterCollect)
	if err := _MkrSkyConverter.contract.UnpackLog(event, "Collect", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MkrSkyConverterDenyIterator is returned from FilterDeny and is used to iterate over the raw logs and unpacked data for Deny events raised by the MkrSkyConverter contract.
type MkrSkyConverterDenyIterator struct {
	Event *MkrSkyConverterDeny // Event containing the contract specifics and raw log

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
func (it *MkrSkyConverterDenyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MkrSkyConverterDeny)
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
		it.Event = new(MkrSkyConverterDeny)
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
func (it *MkrSkyConverterDenyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MkrSkyConverterDenyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MkrSkyConverterDeny represents a Deny event raised by the MkrSkyConverter contract.
type MkrSkyConverterDeny struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterDeny is a free log retrieval operation binding the contract event 0x184450df2e323acec0ed3b5c7531b81f9b4cdef7914dfd4c0a4317416bb5251b.
//
// Solidity: event Deny(address indexed usr)
func (_MkrSkyConverter *MkrSkyConverterFilterer) FilterDeny(opts *bind.FilterOpts, usr []common.Address) (*MkrSkyConverterDenyIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.FilterLogs(opts, "Deny", usrRule)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterDenyIterator{contract: _MkrSkyConverter.contract, event: "Deny", logs: logs, sub: sub}, nil
}

// WatchDeny is a free log subscription operation binding the contract event 0x184450df2e323acec0ed3b5c7531b81f9b4cdef7914dfd4c0a4317416bb5251b.
//
// Solidity: event Deny(address indexed usr)
func (_MkrSkyConverter *MkrSkyConverterFilterer) WatchDeny(opts *bind.WatchOpts, sink chan<- *MkrSkyConverterDeny, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.WatchLogs(opts, "Deny", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MkrSkyConverterDeny)
				if err := _MkrSkyConverter.contract.UnpackLog(event, "Deny", log); err != nil {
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

// ParseDeny is a log parse operation binding the contract event 0x184450df2e323acec0ed3b5c7531b81f9b4cdef7914dfd4c0a4317416bb5251b.
//
// Solidity: event Deny(address indexed usr)
func (_MkrSkyConverter *MkrSkyConverterFilterer) ParseDeny(log types.Log) (*MkrSkyConverterDeny, error) {
	event := new(MkrSkyConverterDeny)
	if err := _MkrSkyConverter.contract.UnpackLog(event, "Deny", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MkrSkyConverterFileIterator is returned from FilterFile and is used to iterate over the raw logs and unpacked data for File events raised by the MkrSkyConverter contract.
type MkrSkyConverterFileIterator struct {
	Event *MkrSkyConverterFile // Event containing the contract specifics and raw log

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
func (it *MkrSkyConverterFileIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MkrSkyConverterFile)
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
		it.Event = new(MkrSkyConverterFile)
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
func (it *MkrSkyConverterFileIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MkrSkyConverterFileIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MkrSkyConverterFile represents a File event raised by the MkrSkyConverter contract.
type MkrSkyConverterFile struct {
	What [32]byte
	Data *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterFile is a free log retrieval operation binding the contract event 0xe986e40cc8c151830d4f61050f4fb2e4add8567caad2d5f5496f9158e91fe4c7.
//
// Solidity: event File(bytes32 indexed what, uint256 data)
func (_MkrSkyConverter *MkrSkyConverterFilterer) FilterFile(opts *bind.FilterOpts, what [][32]byte) (*MkrSkyConverterFileIterator, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.FilterLogs(opts, "File", whatRule)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterFileIterator{contract: _MkrSkyConverter.contract, event: "File", logs: logs, sub: sub}, nil
}

// WatchFile is a free log subscription operation binding the contract event 0xe986e40cc8c151830d4f61050f4fb2e4add8567caad2d5f5496f9158e91fe4c7.
//
// Solidity: event File(bytes32 indexed what, uint256 data)
func (_MkrSkyConverter *MkrSkyConverterFilterer) WatchFile(opts *bind.WatchOpts, sink chan<- *MkrSkyConverterFile, what [][32]byte) (event.Subscription, error) {

	var whatRule []interface{}
	for _, whatItem := range what {
		whatRule = append(whatRule, whatItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.WatchLogs(opts, "File", whatRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MkrSkyConverterFile)
				if err := _MkrSkyConverter.contract.UnpackLog(event, "File", log); err != nil {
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

// ParseFile is a log parse operation binding the contract event 0xe986e40cc8c151830d4f61050f4fb2e4add8567caad2d5f5496f9158e91fe4c7.
//
// Solidity: event File(bytes32 indexed what, uint256 data)
func (_MkrSkyConverter *MkrSkyConverterFilterer) ParseFile(log types.Log) (*MkrSkyConverterFile, error) {
	event := new(MkrSkyConverterFile)
	if err := _MkrSkyConverter.contract.UnpackLog(event, "File", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MkrSkyConverterMkrToSkyIterator is returned from FilterMkrToSky and is used to iterate over the raw logs and unpacked data for MkrToSky events raised by the MkrSkyConverter contract.
type MkrSkyConverterMkrToSkyIterator struct {
	Event *MkrSkyConverterMkrToSky // Event containing the contract specifics and raw log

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
func (it *MkrSkyConverterMkrToSkyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MkrSkyConverterMkrToSky)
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
		it.Event = new(MkrSkyConverterMkrToSky)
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
func (it *MkrSkyConverterMkrToSkyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MkrSkyConverterMkrToSkyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MkrSkyConverterMkrToSky represents a MkrToSky event raised by the MkrSkyConverter contract.
type MkrSkyConverterMkrToSky struct {
	Caller common.Address
	Usr    common.Address
	MkrAmt *big.Int
	SkyAmt *big.Int
	SkyFee *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterMkrToSky is a free log retrieval operation binding the contract event 0x0a1dc0eb35e4f1de6bf0a2cbddfee6266b9326ddef41f1761763a0bf039660a8.
//
// Solidity: event MkrToSky(address indexed caller, address indexed usr, uint256 mkrAmt, uint256 skyAmt, uint256 skyFee)
func (_MkrSkyConverter *MkrSkyConverterFilterer) FilterMkrToSky(opts *bind.FilterOpts, caller []common.Address, usr []common.Address) (*MkrSkyConverterMkrToSkyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.FilterLogs(opts, "MkrToSky", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterMkrToSkyIterator{contract: _MkrSkyConverter.contract, event: "MkrToSky", logs: logs, sub: sub}, nil
}

// WatchMkrToSky is a free log subscription operation binding the contract event 0x0a1dc0eb35e4f1de6bf0a2cbddfee6266b9326ddef41f1761763a0bf039660a8.
//
// Solidity: event MkrToSky(address indexed caller, address indexed usr, uint256 mkrAmt, uint256 skyAmt, uint256 skyFee)
func (_MkrSkyConverter *MkrSkyConverterFilterer) WatchMkrToSky(opts *bind.WatchOpts, sink chan<- *MkrSkyConverterMkrToSky, caller []common.Address, usr []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.WatchLogs(opts, "MkrToSky", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MkrSkyConverterMkrToSky)
				if err := _MkrSkyConverter.contract.UnpackLog(event, "MkrToSky", log); err != nil {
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

// ParseMkrToSky is a log parse operation binding the contract event 0x0a1dc0eb35e4f1de6bf0a2cbddfee6266b9326ddef41f1761763a0bf039660a8.
//
// Solidity: event MkrToSky(address indexed caller, address indexed usr, uint256 mkrAmt, uint256 skyAmt, uint256 skyFee)
func (_MkrSkyConverter *MkrSkyConverterFilterer) ParseMkrToSky(log types.Log) (*MkrSkyConverterMkrToSky, error) {
	event := new(MkrSkyConverterMkrToSky)
	if err := _MkrSkyConverter.contract.UnpackLog(event, "MkrToSky", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MkrSkyConverterRelyIterator is returned from FilterRely and is used to iterate over the raw logs and unpacked data for Rely events raised by the MkrSkyConverter contract.
type MkrSkyConverterRelyIterator struct {
	Event *MkrSkyConverterRely // Event containing the contract specifics and raw log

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
func (it *MkrSkyConverterRelyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MkrSkyConverterRely)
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
		it.Event = new(MkrSkyConverterRely)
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
func (it *MkrSkyConverterRelyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MkrSkyConverterRelyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MkrSkyConverterRely represents a Rely event raised by the MkrSkyConverter contract.
type MkrSkyConverterRely struct {
	Usr common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterRely is a free log retrieval operation binding the contract event 0xdd0e34038ac38b2a1ce960229778ac48a8719bc900b6c4f8d0475c6e8b385a60.
//
// Solidity: event Rely(address indexed usr)
func (_MkrSkyConverter *MkrSkyConverterFilterer) FilterRely(opts *bind.FilterOpts, usr []common.Address) (*MkrSkyConverterRelyIterator, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.FilterLogs(opts, "Rely", usrRule)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterRelyIterator{contract: _MkrSkyConverter.contract, event: "Rely", logs: logs, sub: sub}, nil
}

// WatchRely is a free log subscription operation binding the contract event 0xdd0e34038ac38b2a1ce960229778ac48a8719bc900b6c4f8d0475c6e8b385a60.
//
// Solidity: event Rely(address indexed usr)
func (_MkrSkyConverter *MkrSkyConverterFilterer) WatchRely(opts *bind.WatchOpts, sink chan<- *MkrSkyConverterRely, usr []common.Address) (event.Subscription, error) {

	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.WatchLogs(opts, "Rely", usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MkrSkyConverterRely)
				if err := _MkrSkyConverter.contract.UnpackLog(event, "Rely", log); err != nil {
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

// ParseRely is a log parse operation binding the contract event 0xdd0e34038ac38b2a1ce960229778ac48a8719bc900b6c4f8d0475c6e8b385a60.
//
// Solidity: event Rely(address indexed usr)
func (_MkrSkyConverter *MkrSkyConverterFilterer) ParseRely(log types.Log) (*MkrSkyConverterRely, error) {
	event := new(MkrSkyConverterRely)
	if err := _MkrSkyConverter.contract.UnpackLog(event, "Rely", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
