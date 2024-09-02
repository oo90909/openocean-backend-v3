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

// PolMetaData contains all meta data concerning the Pol contract.
var PolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"matic_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"InvalidAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAddressOrAlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnmigrationLocked\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Migrated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Unmigrated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"lock\",\"type\":\"bool\"}],\"name\":\"UnmigrationLockUpdated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"matic\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"migrate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"polygon\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"polygon_\",\"type\":\"address\"}],\"name\":\"setPolygonToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unmigrate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unmigrateTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"unmigrateWithPermit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unmigrationLocked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"unmigrationLocked_\",\"type\":\"bool\"}],\"name\":\"updateUnmigrationLock\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
}

// PolABI is the input ABI used to generate the binding from.
// Deprecated: Use PolMetaData.ABI instead.
var PolABI = PolMetaData.ABI

// Pol is an auto generated Go binding around an Ethereum contract.
type Pol struct {
	PolCaller     // Read-only binding to the contract
	PolTransactor // Write-only binding to the contract
	PolFilterer   // Log filterer for contract events
}

// PolCaller is an auto generated read-only Go binding around an Ethereum contract.
type PolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PolSession struct {
	Contract     *Pol              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PolCallerSession struct {
	Contract *PolCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// PolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PolTransactorSession struct {
	Contract     *PolTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PolRaw is an auto generated low-level Go binding around an Ethereum contract.
type PolRaw struct {
	Contract *Pol // Generic contract binding to access the raw methods on
}

// PolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PolCallerRaw struct {
	Contract *PolCaller // Generic read-only contract binding to access the raw methods on
}

// PolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PolTransactorRaw struct {
	Contract *PolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPol creates a new instance of Pol, bound to a specific deployed contract.
func NewPol(address common.Address, backend bind.ContractBackend) (*Pol, error) {
	contract, err := bindPol(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Pol{PolCaller: PolCaller{contract: contract}, PolTransactor: PolTransactor{contract: contract}, PolFilterer: PolFilterer{contract: contract}}, nil
}

// NewPolCaller creates a new read-only instance of Pol, bound to a specific deployed contract.
func NewPolCaller(address common.Address, caller bind.ContractCaller) (*PolCaller, error) {
	contract, err := bindPol(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PolCaller{contract: contract}, nil
}

// NewPolTransactor creates a new write-only instance of Pol, bound to a specific deployed contract.
func NewPolTransactor(address common.Address, transactor bind.ContractTransactor) (*PolTransactor, error) {
	contract, err := bindPol(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PolTransactor{contract: contract}, nil
}

// NewPolFilterer creates a new log filterer instance of Pol, bound to a specific deployed contract.
func NewPolFilterer(address common.Address, filterer bind.ContractFilterer) (*PolFilterer, error) {
	contract, err := bindPol(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PolFilterer{contract: contract}, nil
}

// bindPol binds a generic wrapper to an already deployed contract.
func bindPol(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Pol *PolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Pol.Contract.PolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Pol *PolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pol.Contract.PolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Pol *PolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Pol.Contract.PolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Pol *PolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Pol.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Pol *PolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pol.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Pol *PolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Pol.Contract.contract.Transact(opts, method, params...)
}

// Matic is a free data retrieval call binding the contract method 0xb6b0b097.
//
// Solidity: function matic() view returns(address)
func (_Pol *PolCaller) Matic(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Pol.contract.Call(opts, &out, "matic")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Matic is a free data retrieval call binding the contract method 0xb6b0b097.
//
// Solidity: function matic() view returns(address)
func (_Pol *PolSession) Matic() (common.Address, error) {
	return _Pol.Contract.Matic(&_Pol.CallOpts)
}

// Matic is a free data retrieval call binding the contract method 0xb6b0b097.
//
// Solidity: function matic() view returns(address)
func (_Pol *PolCallerSession) Matic() (common.Address, error) {
	return _Pol.Contract.Matic(&_Pol.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Pol *PolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Pol.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Pol *PolSession) Owner() (common.Address, error) {
	return _Pol.Contract.Owner(&_Pol.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Pol *PolCallerSession) Owner() (common.Address, error) {
	return _Pol.Contract.Owner(&_Pol.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_Pol *PolCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Pol.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_Pol *PolSession) PendingOwner() (common.Address, error) {
	return _Pol.Contract.PendingOwner(&_Pol.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_Pol *PolCallerSession) PendingOwner() (common.Address, error) {
	return _Pol.Contract.PendingOwner(&_Pol.CallOpts)
}

// Polygon is a free data retrieval call binding the contract method 0xb8c97ded.
//
// Solidity: function polygon() view returns(address)
func (_Pol *PolCaller) Polygon(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Pol.contract.Call(opts, &out, "polygon")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Polygon is a free data retrieval call binding the contract method 0xb8c97ded.
//
// Solidity: function polygon() view returns(address)
func (_Pol *PolSession) Polygon() (common.Address, error) {
	return _Pol.Contract.Polygon(&_Pol.CallOpts)
}

// Polygon is a free data retrieval call binding the contract method 0xb8c97ded.
//
// Solidity: function polygon() view returns(address)
func (_Pol *PolCallerSession) Polygon() (common.Address, error) {
	return _Pol.Contract.Polygon(&_Pol.CallOpts)
}

// UnmigrationLocked is a free data retrieval call binding the contract method 0x4b052e7b.
//
// Solidity: function unmigrationLocked() view returns(bool)
func (_Pol *PolCaller) UnmigrationLocked(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _Pol.contract.Call(opts, &out, "unmigrationLocked")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// UnmigrationLocked is a free data retrieval call binding the contract method 0x4b052e7b.
//
// Solidity: function unmigrationLocked() view returns(bool)
func (_Pol *PolSession) UnmigrationLocked() (bool, error) {
	return _Pol.Contract.UnmigrationLocked(&_Pol.CallOpts)
}

// UnmigrationLocked is a free data retrieval call binding the contract method 0x4b052e7b.
//
// Solidity: function unmigrationLocked() view returns(bool)
func (_Pol *PolCallerSession) UnmigrationLocked() (bool, error) {
	return _Pol.Contract.UnmigrationLocked(&_Pol.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_Pol *PolCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _Pol.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_Pol *PolSession) Version() (string, error) {
	return _Pol.Contract.Version(&_Pol.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_Pol *PolCallerSession) Version() (string, error) {
	return _Pol.Contract.Version(&_Pol.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_Pol *PolTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_Pol *PolSession) AcceptOwnership() (*types.Transaction, error) {
	return _Pol.Contract.AcceptOwnership(&_Pol.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_Pol *PolTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _Pol.Contract.AcceptOwnership(&_Pol.TransactOpts)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_Pol *PolTransactor) Burn(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "burn", amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_Pol *PolSession) Burn(amount *big.Int) (*types.Transaction, error) {
	return _Pol.Contract.Burn(&_Pol.TransactOpts, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_Pol *PolTransactorSession) Burn(amount *big.Int) (*types.Transaction, error) {
	return _Pol.Contract.Burn(&_Pol.TransactOpts, amount)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_Pol *PolTransactor) Initialize(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "initialize")
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_Pol *PolSession) Initialize() (*types.Transaction, error) {
	return _Pol.Contract.Initialize(&_Pol.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_Pol *PolTransactorSession) Initialize() (*types.Transaction, error) {
	return _Pol.Contract.Initialize(&_Pol.TransactOpts)
}

// Migrate is a paid mutator transaction binding the contract method 0x454b0608.
//
// Solidity: function migrate(uint256 amount) returns()
func (_Pol *PolTransactor) Migrate(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "migrate", amount)
}

// Migrate is a paid mutator transaction binding the contract method 0x454b0608.
//
// Solidity: function migrate(uint256 amount) returns()
func (_Pol *PolSession) Migrate(amount *big.Int) (*types.Transaction, error) {
	return _Pol.Contract.Migrate(&_Pol.TransactOpts, amount)
}

// Migrate is a paid mutator transaction binding the contract method 0x454b0608.
//
// Solidity: function migrate(uint256 amount) returns()
func (_Pol *PolTransactorSession) Migrate(amount *big.Int) (*types.Transaction, error) {
	return _Pol.Contract.Migrate(&_Pol.TransactOpts, amount)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Pol *PolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Pol *PolSession) RenounceOwnership() (*types.Transaction, error) {
	return _Pol.Contract.RenounceOwnership(&_Pol.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_Pol *PolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _Pol.Contract.RenounceOwnership(&_Pol.TransactOpts)
}

// SetPolygonToken is a paid mutator transaction binding the contract method 0x2398344c.
//
// Solidity: function setPolygonToken(address polygon_) returns()
func (_Pol *PolTransactor) SetPolygonToken(opts *bind.TransactOpts, polygon_ common.Address) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "setPolygonToken", polygon_)
}

// SetPolygonToken is a paid mutator transaction binding the contract method 0x2398344c.
//
// Solidity: function setPolygonToken(address polygon_) returns()
func (_Pol *PolSession) SetPolygonToken(polygon_ common.Address) (*types.Transaction, error) {
	return _Pol.Contract.SetPolygonToken(&_Pol.TransactOpts, polygon_)
}

// SetPolygonToken is a paid mutator transaction binding the contract method 0x2398344c.
//
// Solidity: function setPolygonToken(address polygon_) returns()
func (_Pol *PolTransactorSession) SetPolygonToken(polygon_ common.Address) (*types.Transaction, error) {
	return _Pol.Contract.SetPolygonToken(&_Pol.TransactOpts, polygon_)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Pol *PolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Pol *PolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Pol.Contract.TransferOwnership(&_Pol.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_Pol *PolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _Pol.Contract.TransferOwnership(&_Pol.TransactOpts, newOwner)
}

// Unmigrate is a paid mutator transaction binding the contract method 0xefeff0c1.
//
// Solidity: function unmigrate(uint256 amount) returns()
func (_Pol *PolTransactor) Unmigrate(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "unmigrate", amount)
}

// Unmigrate is a paid mutator transaction binding the contract method 0xefeff0c1.
//
// Solidity: function unmigrate(uint256 amount) returns()
func (_Pol *PolSession) Unmigrate(amount *big.Int) (*types.Transaction, error) {
	return _Pol.Contract.Unmigrate(&_Pol.TransactOpts, amount)
}

// Unmigrate is a paid mutator transaction binding the contract method 0xefeff0c1.
//
// Solidity: function unmigrate(uint256 amount) returns()
func (_Pol *PolTransactorSession) Unmigrate(amount *big.Int) (*types.Transaction, error) {
	return _Pol.Contract.Unmigrate(&_Pol.TransactOpts, amount)
}

// UnmigrateTo is a paid mutator transaction binding the contract method 0x899d2590.
//
// Solidity: function unmigrateTo(address recipient, uint256 amount) returns()
func (_Pol *PolTransactor) UnmigrateTo(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "unmigrateTo", recipient, amount)
}

// UnmigrateTo is a paid mutator transaction binding the contract method 0x899d2590.
//
// Solidity: function unmigrateTo(address recipient, uint256 amount) returns()
func (_Pol *PolSession) UnmigrateTo(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Pol.Contract.UnmigrateTo(&_Pol.TransactOpts, recipient, amount)
}

// UnmigrateTo is a paid mutator transaction binding the contract method 0x899d2590.
//
// Solidity: function unmigrateTo(address recipient, uint256 amount) returns()
func (_Pol *PolTransactorSession) UnmigrateTo(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Pol.Contract.UnmigrateTo(&_Pol.TransactOpts, recipient, amount)
}

// UnmigrateWithPermit is a paid mutator transaction binding the contract method 0xa0ae9ff0.
//
// Solidity: function unmigrateWithPermit(uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Pol *PolTransactor) UnmigrateWithPermit(opts *bind.TransactOpts, amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "unmigrateWithPermit", amount, deadline, v, r, s)
}

// UnmigrateWithPermit is a paid mutator transaction binding the contract method 0xa0ae9ff0.
//
// Solidity: function unmigrateWithPermit(uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Pol *PolSession) UnmigrateWithPermit(amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Pol.Contract.UnmigrateWithPermit(&_Pol.TransactOpts, amount, deadline, v, r, s)
}

// UnmigrateWithPermit is a paid mutator transaction binding the contract method 0xa0ae9ff0.
//
// Solidity: function unmigrateWithPermit(uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_Pol *PolTransactorSession) UnmigrateWithPermit(amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _Pol.Contract.UnmigrateWithPermit(&_Pol.TransactOpts, amount, deadline, v, r, s)
}

// UpdateUnmigrationLock is a paid mutator transaction binding the contract method 0x4c0f54ea.
//
// Solidity: function updateUnmigrationLock(bool unmigrationLocked_) returns()
func (_Pol *PolTransactor) UpdateUnmigrationLock(opts *bind.TransactOpts, unmigrationLocked_ bool) (*types.Transaction, error) {
	return _Pol.contract.Transact(opts, "updateUnmigrationLock", unmigrationLocked_)
}

// UpdateUnmigrationLock is a paid mutator transaction binding the contract method 0x4c0f54ea.
//
// Solidity: function updateUnmigrationLock(bool unmigrationLocked_) returns()
func (_Pol *PolSession) UpdateUnmigrationLock(unmigrationLocked_ bool) (*types.Transaction, error) {
	return _Pol.Contract.UpdateUnmigrationLock(&_Pol.TransactOpts, unmigrationLocked_)
}

// UpdateUnmigrationLock is a paid mutator transaction binding the contract method 0x4c0f54ea.
//
// Solidity: function updateUnmigrationLock(bool unmigrationLocked_) returns()
func (_Pol *PolTransactorSession) UpdateUnmigrationLock(unmigrationLocked_ bool) (*types.Transaction, error) {
	return _Pol.Contract.UpdateUnmigrationLock(&_Pol.TransactOpts, unmigrationLocked_)
}

// PolInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the Pol contract.
type PolInitializedIterator struct {
	Event *PolInitialized // Event containing the contract specifics and raw log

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
func (it *PolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolInitialized)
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
		it.Event = new(PolInitialized)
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
func (it *PolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolInitialized represents a Initialized event raised by the Pol contract.
type PolInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_Pol *PolFilterer) FilterInitialized(opts *bind.FilterOpts) (*PolInitializedIterator, error) {

	logs, sub, err := _Pol.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &PolInitializedIterator{contract: _Pol.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_Pol *PolFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *PolInitialized) (event.Subscription, error) {

	logs, sub, err := _Pol.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolInitialized)
				if err := _Pol.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_Pol *PolFilterer) ParseInitialized(log types.Log) (*PolInitialized, error) {
	event := new(PolInitialized)
	if err := _Pol.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolMigratedIterator is returned from FilterMigrated and is used to iterate over the raw logs and unpacked data for Migrated events raised by the Pol contract.
type PolMigratedIterator struct {
	Event *PolMigrated // Event containing the contract specifics and raw log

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
func (it *PolMigratedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolMigrated)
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
		it.Event = new(PolMigrated)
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
func (it *PolMigratedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolMigratedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolMigrated represents a Migrated event raised by the Pol contract.
type PolMigrated struct {
	Account common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterMigrated is a free log retrieval operation binding the contract event 0x8b80bd19aea7b735bc6d75db8d6adbe18b28c30d62b3555245eb67b2340caedc.
//
// Solidity: event Migrated(address indexed account, uint256 amount)
func (_Pol *PolFilterer) FilterMigrated(opts *bind.FilterOpts, account []common.Address) (*PolMigratedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Pol.contract.FilterLogs(opts, "Migrated", accountRule)
	if err != nil {
		return nil, err
	}
	return &PolMigratedIterator{contract: _Pol.contract, event: "Migrated", logs: logs, sub: sub}, nil
}

// WatchMigrated is a free log subscription operation binding the contract event 0x8b80bd19aea7b735bc6d75db8d6adbe18b28c30d62b3555245eb67b2340caedc.
//
// Solidity: event Migrated(address indexed account, uint256 amount)
func (_Pol *PolFilterer) WatchMigrated(opts *bind.WatchOpts, sink chan<- *PolMigrated, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _Pol.contract.WatchLogs(opts, "Migrated", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolMigrated)
				if err := _Pol.contract.UnpackLog(event, "Migrated", log); err != nil {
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

// ParseMigrated is a log parse operation binding the contract event 0x8b80bd19aea7b735bc6d75db8d6adbe18b28c30d62b3555245eb67b2340caedc.
//
// Solidity: event Migrated(address indexed account, uint256 amount)
func (_Pol *PolFilterer) ParseMigrated(log types.Log) (*PolMigrated, error) {
	event := new(PolMigrated)
	if err := _Pol.contract.UnpackLog(event, "Migrated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the Pol contract.
type PolOwnershipTransferStartedIterator struct {
	Event *PolOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *PolOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolOwnershipTransferStarted)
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
		it.Event = new(PolOwnershipTransferStarted)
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
func (it *PolOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the Pol contract.
type PolOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_Pol *PolFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PolOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Pol.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PolOwnershipTransferStartedIterator{contract: _Pol.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_Pol *PolFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *PolOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Pol.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolOwnershipTransferStarted)
				if err := _Pol.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_Pol *PolFilterer) ParseOwnershipTransferStarted(log types.Log) (*PolOwnershipTransferStarted, error) {
	event := new(PolOwnershipTransferStarted)
	if err := _Pol.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the Pol contract.
type PolOwnershipTransferredIterator struct {
	Event *PolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *PolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolOwnershipTransferred)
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
		it.Event = new(PolOwnershipTransferred)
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
func (it *PolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolOwnershipTransferred represents a OwnershipTransferred event raised by the Pol contract.
type PolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Pol *PolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Pol.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PolOwnershipTransferredIterator{contract: _Pol.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Pol *PolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *PolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Pol.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolOwnershipTransferred)
				if err := _Pol.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_Pol *PolFilterer) ParseOwnershipTransferred(log types.Log) (*PolOwnershipTransferred, error) {
	event := new(PolOwnershipTransferred)
	if err := _Pol.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolUnmigratedIterator is returned from FilterUnmigrated and is used to iterate over the raw logs and unpacked data for Unmigrated events raised by the Pol contract.
type PolUnmigratedIterator struct {
	Event *PolUnmigrated // Event containing the contract specifics and raw log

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
func (it *PolUnmigratedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolUnmigrated)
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
		it.Event = new(PolUnmigrated)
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
func (it *PolUnmigratedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolUnmigratedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolUnmigrated represents a Unmigrated event raised by the Pol contract.
type PolUnmigrated struct {
	Account   common.Address
	Recipient common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterUnmigrated is a free log retrieval operation binding the contract event 0x629178b8fee085046b0ced2d5b2fff5e4d54196b555e978250009b74af28739b.
//
// Solidity: event Unmigrated(address indexed account, address indexed recipient, uint256 amount)
func (_Pol *PolFilterer) FilterUnmigrated(opts *bind.FilterOpts, account []common.Address, recipient []common.Address) (*PolUnmigratedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _Pol.contract.FilterLogs(opts, "Unmigrated", accountRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &PolUnmigratedIterator{contract: _Pol.contract, event: "Unmigrated", logs: logs, sub: sub}, nil
}

// WatchUnmigrated is a free log subscription operation binding the contract event 0x629178b8fee085046b0ced2d5b2fff5e4d54196b555e978250009b74af28739b.
//
// Solidity: event Unmigrated(address indexed account, address indexed recipient, uint256 amount)
func (_Pol *PolFilterer) WatchUnmigrated(opts *bind.WatchOpts, sink chan<- *PolUnmigrated, account []common.Address, recipient []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _Pol.contract.WatchLogs(opts, "Unmigrated", accountRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolUnmigrated)
				if err := _Pol.contract.UnpackLog(event, "Unmigrated", log); err != nil {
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

// ParseUnmigrated is a log parse operation binding the contract event 0x629178b8fee085046b0ced2d5b2fff5e4d54196b555e978250009b74af28739b.
//
// Solidity: event Unmigrated(address indexed account, address indexed recipient, uint256 amount)
func (_Pol *PolFilterer) ParseUnmigrated(log types.Log) (*PolUnmigrated, error) {
	event := new(PolUnmigrated)
	if err := _Pol.contract.UnpackLog(event, "Unmigrated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolUnmigrationLockUpdatedIterator is returned from FilterUnmigrationLockUpdated and is used to iterate over the raw logs and unpacked data for UnmigrationLockUpdated events raised by the Pol contract.
type PolUnmigrationLockUpdatedIterator struct {
	Event *PolUnmigrationLockUpdated // Event containing the contract specifics and raw log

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
func (it *PolUnmigrationLockUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolUnmigrationLockUpdated)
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
		it.Event = new(PolUnmigrationLockUpdated)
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
func (it *PolUnmigrationLockUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolUnmigrationLockUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolUnmigrationLockUpdated represents a UnmigrationLockUpdated event raised by the Pol contract.
type PolUnmigrationLockUpdated struct {
	Lock bool
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterUnmigrationLockUpdated is a free log retrieval operation binding the contract event 0x1ed408ff40af8e4c6a92f1a45718084bb1c8448f7e4617c83784a42c1be30d95.
//
// Solidity: event UnmigrationLockUpdated(bool lock)
func (_Pol *PolFilterer) FilterUnmigrationLockUpdated(opts *bind.FilterOpts) (*PolUnmigrationLockUpdatedIterator, error) {

	logs, sub, err := _Pol.contract.FilterLogs(opts, "UnmigrationLockUpdated")
	if err != nil {
		return nil, err
	}
	return &PolUnmigrationLockUpdatedIterator{contract: _Pol.contract, event: "UnmigrationLockUpdated", logs: logs, sub: sub}, nil
}

// WatchUnmigrationLockUpdated is a free log subscription operation binding the contract event 0x1ed408ff40af8e4c6a92f1a45718084bb1c8448f7e4617c83784a42c1be30d95.
//
// Solidity: event UnmigrationLockUpdated(bool lock)
func (_Pol *PolFilterer) WatchUnmigrationLockUpdated(opts *bind.WatchOpts, sink chan<- *PolUnmigrationLockUpdated) (event.Subscription, error) {

	logs, sub, err := _Pol.contract.WatchLogs(opts, "UnmigrationLockUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolUnmigrationLockUpdated)
				if err := _Pol.contract.UnpackLog(event, "UnmigrationLockUpdated", log); err != nil {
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

// ParseUnmigrationLockUpdated is a log parse operation binding the contract event 0x1ed408ff40af8e4c6a92f1a45718084bb1c8448f7e4617c83784a42c1be30d95.
//
// Solidity: event UnmigrationLockUpdated(bool lock)
func (_Pol *PolFilterer) ParseUnmigrationLockUpdated(log types.Log) (*PolUnmigrationLockUpdated, error) {
	event := new(PolUnmigrationLockUpdated)
	if err := _Pol.contract.UnpackLog(event, "UnmigrationLockUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
