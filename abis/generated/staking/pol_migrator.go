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

// PolMigratorMetaData contains all meta data concerning the PolMigrator contract.
var PolMigratorMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"matic_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"InvalidAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAddressOrAlreadySet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnmigrationLocked\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Migrated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Unmigrated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"lock\",\"type\":\"bool\"}],\"name\":\"UnmigrationLockUpdated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"matic\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"migrate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"polygon\",\"outputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"polygon_\",\"type\":\"address\"}],\"name\":\"setPolygonToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unmigrate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unmigrateTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"unmigrateWithPermit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unmigrationLocked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"unmigrationLocked_\",\"type\":\"bool\"}],\"name\":\"updateUnmigrationLock\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
}

// PolMigratorABI is the input ABI used to generate the binding from.
// Deprecated: Use PolMigratorMetaData.ABI instead.
var PolMigratorABI = PolMigratorMetaData.ABI

// PolMigrator is an auto generated Go binding around an Ethereum contract.
type PolMigrator struct {
	PolMigratorCaller     // Read-only binding to the contract
	PolMigratorTransactor // Write-only binding to the contract
	PolMigratorFilterer   // Log filterer for contract events
}

// PolMigratorCaller is an auto generated read-only Go binding around an Ethereum contract.
type PolMigratorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PolMigratorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PolMigratorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PolMigratorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PolMigratorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PolMigratorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PolMigratorSession struct {
	Contract     *PolMigrator      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PolMigratorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PolMigratorCallerSession struct {
	Contract *PolMigratorCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// PolMigratorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PolMigratorTransactorSession struct {
	Contract     *PolMigratorTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// PolMigratorRaw is an auto generated low-level Go binding around an Ethereum contract.
type PolMigratorRaw struct {
	Contract *PolMigrator // Generic contract binding to access the raw methods on
}

// PolMigratorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PolMigratorCallerRaw struct {
	Contract *PolMigratorCaller // Generic read-only contract binding to access the raw methods on
}

// PolMigratorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PolMigratorTransactorRaw struct {
	Contract *PolMigratorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPolMigrator creates a new instance of PolMigrator, bound to a specific deployed contract.
func NewPolMigrator(address common.Address, backend bind.ContractBackend) (*PolMigrator, error) {
	contract, err := bindPolMigrator(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PolMigrator{PolMigratorCaller: PolMigratorCaller{contract: contract}, PolMigratorTransactor: PolMigratorTransactor{contract: contract}, PolMigratorFilterer: PolMigratorFilterer{contract: contract}}, nil
}

// NewPolMigratorCaller creates a new read-only instance of PolMigrator, bound to a specific deployed contract.
func NewPolMigratorCaller(address common.Address, caller bind.ContractCaller) (*PolMigratorCaller, error) {
	contract, err := bindPolMigrator(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PolMigratorCaller{contract: contract}, nil
}

// NewPolMigratorTransactor creates a new write-only instance of PolMigrator, bound to a specific deployed contract.
func NewPolMigratorTransactor(address common.Address, transactor bind.ContractTransactor) (*PolMigratorTransactor, error) {
	contract, err := bindPolMigrator(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PolMigratorTransactor{contract: contract}, nil
}

// NewPolMigratorFilterer creates a new log filterer instance of PolMigrator, bound to a specific deployed contract.
func NewPolMigratorFilterer(address common.Address, filterer bind.ContractFilterer) (*PolMigratorFilterer, error) {
	contract, err := bindPolMigrator(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PolMigratorFilterer{contract: contract}, nil
}

// bindPolMigrator binds a generic wrapper to an already deployed contract.
func bindPolMigrator(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PolMigratorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PolMigrator *PolMigratorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PolMigrator.Contract.PolMigratorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PolMigrator *PolMigratorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PolMigrator.Contract.PolMigratorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PolMigrator *PolMigratorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PolMigrator.Contract.PolMigratorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PolMigrator *PolMigratorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PolMigrator.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PolMigrator *PolMigratorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PolMigrator.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PolMigrator *PolMigratorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PolMigrator.Contract.contract.Transact(opts, method, params...)
}

// Matic is a free data retrieval call binding the contract method 0xb6b0b097.
//
// Solidity: function matic() view returns(address)
func (_PolMigrator *PolMigratorCaller) Matic(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PolMigrator.contract.Call(opts, &out, "matic")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Matic is a free data retrieval call binding the contract method 0xb6b0b097.
//
// Solidity: function matic() view returns(address)
func (_PolMigrator *PolMigratorSession) Matic() (common.Address, error) {
	return _PolMigrator.Contract.Matic(&_PolMigrator.CallOpts)
}

// Matic is a free data retrieval call binding the contract method 0xb6b0b097.
//
// Solidity: function matic() view returns(address)
func (_PolMigrator *PolMigratorCallerSession) Matic() (common.Address, error) {
	return _PolMigrator.Contract.Matic(&_PolMigrator.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PolMigrator *PolMigratorCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PolMigrator.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PolMigrator *PolMigratorSession) Owner() (common.Address, error) {
	return _PolMigrator.Contract.Owner(&_PolMigrator.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PolMigrator *PolMigratorCallerSession) Owner() (common.Address, error) {
	return _PolMigrator.Contract.Owner(&_PolMigrator.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_PolMigrator *PolMigratorCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PolMigrator.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_PolMigrator *PolMigratorSession) PendingOwner() (common.Address, error) {
	return _PolMigrator.Contract.PendingOwner(&_PolMigrator.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_PolMigrator *PolMigratorCallerSession) PendingOwner() (common.Address, error) {
	return _PolMigrator.Contract.PendingOwner(&_PolMigrator.CallOpts)
}

// Polygon is a free data retrieval call binding the contract method 0xb8c97ded.
//
// Solidity: function polygon() view returns(address)
func (_PolMigrator *PolMigratorCaller) Polygon(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PolMigrator.contract.Call(opts, &out, "polygon")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Polygon is a free data retrieval call binding the contract method 0xb8c97ded.
//
// Solidity: function polygon() view returns(address)
func (_PolMigrator *PolMigratorSession) Polygon() (common.Address, error) {
	return _PolMigrator.Contract.Polygon(&_PolMigrator.CallOpts)
}

// Polygon is a free data retrieval call binding the contract method 0xb8c97ded.
//
// Solidity: function polygon() view returns(address)
func (_PolMigrator *PolMigratorCallerSession) Polygon() (common.Address, error) {
	return _PolMigrator.Contract.Polygon(&_PolMigrator.CallOpts)
}

// UnmigrationLocked is a free data retrieval call binding the contract method 0x4b052e7b.
//
// Solidity: function unmigrationLocked() view returns(bool)
func (_PolMigrator *PolMigratorCaller) UnmigrationLocked(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _PolMigrator.contract.Call(opts, &out, "unmigrationLocked")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// UnmigrationLocked is a free data retrieval call binding the contract method 0x4b052e7b.
//
// Solidity: function unmigrationLocked() view returns(bool)
func (_PolMigrator *PolMigratorSession) UnmigrationLocked() (bool, error) {
	return _PolMigrator.Contract.UnmigrationLocked(&_PolMigrator.CallOpts)
}

// UnmigrationLocked is a free data retrieval call binding the contract method 0x4b052e7b.
//
// Solidity: function unmigrationLocked() view returns(bool)
func (_PolMigrator *PolMigratorCallerSession) UnmigrationLocked() (bool, error) {
	return _PolMigrator.Contract.UnmigrationLocked(&_PolMigrator.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_PolMigrator *PolMigratorCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _PolMigrator.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_PolMigrator *PolMigratorSession) Version() (string, error) {
	return _PolMigrator.Contract.Version(&_PolMigrator.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_PolMigrator *PolMigratorCallerSession) Version() (string, error) {
	return _PolMigrator.Contract.Version(&_PolMigrator.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_PolMigrator *PolMigratorTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_PolMigrator *PolMigratorSession) AcceptOwnership() (*types.Transaction, error) {
	return _PolMigrator.Contract.AcceptOwnership(&_PolMigrator.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_PolMigrator *PolMigratorTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _PolMigrator.Contract.AcceptOwnership(&_PolMigrator.TransactOpts)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_PolMigrator *PolMigratorTransactor) Burn(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "burn", amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_PolMigrator *PolMigratorSession) Burn(amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.Contract.Burn(&_PolMigrator.TransactOpts, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x42966c68.
//
// Solidity: function burn(uint256 amount) returns()
func (_PolMigrator *PolMigratorTransactorSession) Burn(amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.Contract.Burn(&_PolMigrator.TransactOpts, amount)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_PolMigrator *PolMigratorTransactor) Initialize(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "initialize")
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_PolMigrator *PolMigratorSession) Initialize() (*types.Transaction, error) {
	return _PolMigrator.Contract.Initialize(&_PolMigrator.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_PolMigrator *PolMigratorTransactorSession) Initialize() (*types.Transaction, error) {
	return _PolMigrator.Contract.Initialize(&_PolMigrator.TransactOpts)
}

// Migrate is a paid mutator transaction binding the contract method 0x454b0608.
//
// Solidity: function migrate(uint256 amount) returns()
func (_PolMigrator *PolMigratorTransactor) Migrate(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "migrate", amount)
}

// Migrate is a paid mutator transaction binding the contract method 0x454b0608.
//
// Solidity: function migrate(uint256 amount) returns()
func (_PolMigrator *PolMigratorSession) Migrate(amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.Contract.Migrate(&_PolMigrator.TransactOpts, amount)
}

// Migrate is a paid mutator transaction binding the contract method 0x454b0608.
//
// Solidity: function migrate(uint256 amount) returns()
func (_PolMigrator *PolMigratorTransactorSession) Migrate(amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.Contract.Migrate(&_PolMigrator.TransactOpts, amount)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_PolMigrator *PolMigratorTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_PolMigrator *PolMigratorSession) RenounceOwnership() (*types.Transaction, error) {
	return _PolMigrator.Contract.RenounceOwnership(&_PolMigrator.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_PolMigrator *PolMigratorTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _PolMigrator.Contract.RenounceOwnership(&_PolMigrator.TransactOpts)
}

// SetPolygonToken is a paid mutator transaction binding the contract method 0x2398344c.
//
// Solidity: function setPolygonToken(address polygon_) returns()
func (_PolMigrator *PolMigratorTransactor) SetPolygonToken(opts *bind.TransactOpts, polygon_ common.Address) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "setPolygonToken", polygon_)
}

// SetPolygonToken is a paid mutator transaction binding the contract method 0x2398344c.
//
// Solidity: function setPolygonToken(address polygon_) returns()
func (_PolMigrator *PolMigratorSession) SetPolygonToken(polygon_ common.Address) (*types.Transaction, error) {
	return _PolMigrator.Contract.SetPolygonToken(&_PolMigrator.TransactOpts, polygon_)
}

// SetPolygonToken is a paid mutator transaction binding the contract method 0x2398344c.
//
// Solidity: function setPolygonToken(address polygon_) returns()
func (_PolMigrator *PolMigratorTransactorSession) SetPolygonToken(polygon_ common.Address) (*types.Transaction, error) {
	return _PolMigrator.Contract.SetPolygonToken(&_PolMigrator.TransactOpts, polygon_)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PolMigrator *PolMigratorTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PolMigrator *PolMigratorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PolMigrator.Contract.TransferOwnership(&_PolMigrator.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PolMigrator *PolMigratorTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PolMigrator.Contract.TransferOwnership(&_PolMigrator.TransactOpts, newOwner)
}

// Unmigrate is a paid mutator transaction binding the contract method 0xefeff0c1.
//
// Solidity: function unmigrate(uint256 amount) returns()
func (_PolMigrator *PolMigratorTransactor) Unmigrate(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "unmigrate", amount)
}

// Unmigrate is a paid mutator transaction binding the contract method 0xefeff0c1.
//
// Solidity: function unmigrate(uint256 amount) returns()
func (_PolMigrator *PolMigratorSession) Unmigrate(amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.Contract.Unmigrate(&_PolMigrator.TransactOpts, amount)
}

// Unmigrate is a paid mutator transaction binding the contract method 0xefeff0c1.
//
// Solidity: function unmigrate(uint256 amount) returns()
func (_PolMigrator *PolMigratorTransactorSession) Unmigrate(amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.Contract.Unmigrate(&_PolMigrator.TransactOpts, amount)
}

// UnmigrateTo is a paid mutator transaction binding the contract method 0x899d2590.
//
// Solidity: function unmigrateTo(address recipient, uint256 amount) returns()
func (_PolMigrator *PolMigratorTransactor) UnmigrateTo(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "unmigrateTo", recipient, amount)
}

// UnmigrateTo is a paid mutator transaction binding the contract method 0x899d2590.
//
// Solidity: function unmigrateTo(address recipient, uint256 amount) returns()
func (_PolMigrator *PolMigratorSession) UnmigrateTo(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.Contract.UnmigrateTo(&_PolMigrator.TransactOpts, recipient, amount)
}

// UnmigrateTo is a paid mutator transaction binding the contract method 0x899d2590.
//
// Solidity: function unmigrateTo(address recipient, uint256 amount) returns()
func (_PolMigrator *PolMigratorTransactorSession) UnmigrateTo(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PolMigrator.Contract.UnmigrateTo(&_PolMigrator.TransactOpts, recipient, amount)
}

// UnmigrateWithPermit is a paid mutator transaction binding the contract method 0xa0ae9ff0.
//
// Solidity: function unmigrateWithPermit(uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_PolMigrator *PolMigratorTransactor) UnmigrateWithPermit(opts *bind.TransactOpts, amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "unmigrateWithPermit", amount, deadline, v, r, s)
}

// UnmigrateWithPermit is a paid mutator transaction binding the contract method 0xa0ae9ff0.
//
// Solidity: function unmigrateWithPermit(uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_PolMigrator *PolMigratorSession) UnmigrateWithPermit(amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _PolMigrator.Contract.UnmigrateWithPermit(&_PolMigrator.TransactOpts, amount, deadline, v, r, s)
}

// UnmigrateWithPermit is a paid mutator transaction binding the contract method 0xa0ae9ff0.
//
// Solidity: function unmigrateWithPermit(uint256 amount, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_PolMigrator *PolMigratorTransactorSession) UnmigrateWithPermit(amount *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _PolMigrator.Contract.UnmigrateWithPermit(&_PolMigrator.TransactOpts, amount, deadline, v, r, s)
}

// UpdateUnmigrationLock is a paid mutator transaction binding the contract method 0x4c0f54ea.
//
// Solidity: function updateUnmigrationLock(bool unmigrationLocked_) returns()
func (_PolMigrator *PolMigratorTransactor) UpdateUnmigrationLock(opts *bind.TransactOpts, unmigrationLocked_ bool) (*types.Transaction, error) {
	return _PolMigrator.contract.Transact(opts, "updateUnmigrationLock", unmigrationLocked_)
}

// UpdateUnmigrationLock is a paid mutator transaction binding the contract method 0x4c0f54ea.
//
// Solidity: function updateUnmigrationLock(bool unmigrationLocked_) returns()
func (_PolMigrator *PolMigratorSession) UpdateUnmigrationLock(unmigrationLocked_ bool) (*types.Transaction, error) {
	return _PolMigrator.Contract.UpdateUnmigrationLock(&_PolMigrator.TransactOpts, unmigrationLocked_)
}

// UpdateUnmigrationLock is a paid mutator transaction binding the contract method 0x4c0f54ea.
//
// Solidity: function updateUnmigrationLock(bool unmigrationLocked_) returns()
func (_PolMigrator *PolMigratorTransactorSession) UpdateUnmigrationLock(unmigrationLocked_ bool) (*types.Transaction, error) {
	return _PolMigrator.Contract.UpdateUnmigrationLock(&_PolMigrator.TransactOpts, unmigrationLocked_)
}

// PolMigratorInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the PolMigrator contract.
type PolMigratorInitializedIterator struct {
	Event *PolMigratorInitialized // Event containing the contract specifics and raw log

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
func (it *PolMigratorInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolMigratorInitialized)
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
		it.Event = new(PolMigratorInitialized)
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
func (it *PolMigratorInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolMigratorInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolMigratorInitialized represents a Initialized event raised by the PolMigrator contract.
type PolMigratorInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_PolMigrator *PolMigratorFilterer) FilterInitialized(opts *bind.FilterOpts) (*PolMigratorInitializedIterator, error) {

	logs, sub, err := _PolMigrator.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &PolMigratorInitializedIterator{contract: _PolMigrator.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_PolMigrator *PolMigratorFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *PolMigratorInitialized) (event.Subscription, error) {

	logs, sub, err := _PolMigrator.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolMigratorInitialized)
				if err := _PolMigrator.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_PolMigrator *PolMigratorFilterer) ParseInitialized(log types.Log) (*PolMigratorInitialized, error) {
	event := new(PolMigratorInitialized)
	if err := _PolMigrator.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolMigratorMigratedIterator is returned from FilterMigrated and is used to iterate over the raw logs and unpacked data for Migrated events raised by the PolMigrator contract.
type PolMigratorMigratedIterator struct {
	Event *PolMigratorMigrated // Event containing the contract specifics and raw log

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
func (it *PolMigratorMigratedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolMigratorMigrated)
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
		it.Event = new(PolMigratorMigrated)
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
func (it *PolMigratorMigratedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolMigratorMigratedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolMigratorMigrated represents a Migrated event raised by the PolMigrator contract.
type PolMigratorMigrated struct {
	Account common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterMigrated is a free log retrieval operation binding the contract event 0x8b80bd19aea7b735bc6d75db8d6adbe18b28c30d62b3555245eb67b2340caedc.
//
// Solidity: event Migrated(address indexed account, uint256 amount)
func (_PolMigrator *PolMigratorFilterer) FilterMigrated(opts *bind.FilterOpts, account []common.Address) (*PolMigratorMigratedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _PolMigrator.contract.FilterLogs(opts, "Migrated", accountRule)
	if err != nil {
		return nil, err
	}
	return &PolMigratorMigratedIterator{contract: _PolMigrator.contract, event: "Migrated", logs: logs, sub: sub}, nil
}

// WatchMigrated is a free log subscription operation binding the contract event 0x8b80bd19aea7b735bc6d75db8d6adbe18b28c30d62b3555245eb67b2340caedc.
//
// Solidity: event Migrated(address indexed account, uint256 amount)
func (_PolMigrator *PolMigratorFilterer) WatchMigrated(opts *bind.WatchOpts, sink chan<- *PolMigratorMigrated, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _PolMigrator.contract.WatchLogs(opts, "Migrated", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolMigratorMigrated)
				if err := _PolMigrator.contract.UnpackLog(event, "Migrated", log); err != nil {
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
func (_PolMigrator *PolMigratorFilterer) ParseMigrated(log types.Log) (*PolMigratorMigrated, error) {
	event := new(PolMigratorMigrated)
	if err := _PolMigrator.contract.UnpackLog(event, "Migrated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolMigratorOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the PolMigrator contract.
type PolMigratorOwnershipTransferStartedIterator struct {
	Event *PolMigratorOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *PolMigratorOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolMigratorOwnershipTransferStarted)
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
		it.Event = new(PolMigratorOwnershipTransferStarted)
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
func (it *PolMigratorOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolMigratorOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolMigratorOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the PolMigrator contract.
type PolMigratorOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_PolMigrator *PolMigratorFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PolMigratorOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PolMigrator.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PolMigratorOwnershipTransferStartedIterator{contract: _PolMigrator.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_PolMigrator *PolMigratorFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *PolMigratorOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PolMigrator.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolMigratorOwnershipTransferStarted)
				if err := _PolMigrator.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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
func (_PolMigrator *PolMigratorFilterer) ParseOwnershipTransferStarted(log types.Log) (*PolMigratorOwnershipTransferStarted, error) {
	event := new(PolMigratorOwnershipTransferStarted)
	if err := _PolMigrator.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolMigratorOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the PolMigrator contract.
type PolMigratorOwnershipTransferredIterator struct {
	Event *PolMigratorOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *PolMigratorOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolMigratorOwnershipTransferred)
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
		it.Event = new(PolMigratorOwnershipTransferred)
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
func (it *PolMigratorOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolMigratorOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolMigratorOwnershipTransferred represents a OwnershipTransferred event raised by the PolMigrator contract.
type PolMigratorOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PolMigrator *PolMigratorFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PolMigratorOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PolMigrator.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PolMigratorOwnershipTransferredIterator{contract: _PolMigrator.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PolMigrator *PolMigratorFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *PolMigratorOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PolMigrator.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolMigratorOwnershipTransferred)
				if err := _PolMigrator.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_PolMigrator *PolMigratorFilterer) ParseOwnershipTransferred(log types.Log) (*PolMigratorOwnershipTransferred, error) {
	event := new(PolMigratorOwnershipTransferred)
	if err := _PolMigrator.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolMigratorUnmigratedIterator is returned from FilterUnmigrated and is used to iterate over the raw logs and unpacked data for Unmigrated events raised by the PolMigrator contract.
type PolMigratorUnmigratedIterator struct {
	Event *PolMigratorUnmigrated // Event containing the contract specifics and raw log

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
func (it *PolMigratorUnmigratedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolMigratorUnmigrated)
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
		it.Event = new(PolMigratorUnmigrated)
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
func (it *PolMigratorUnmigratedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolMigratorUnmigratedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolMigratorUnmigrated represents a Unmigrated event raised by the PolMigrator contract.
type PolMigratorUnmigrated struct {
	Account   common.Address
	Recipient common.Address
	Amount    *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterUnmigrated is a free log retrieval operation binding the contract event 0x629178b8fee085046b0ced2d5b2fff5e4d54196b555e978250009b74af28739b.
//
// Solidity: event Unmigrated(address indexed account, address indexed recipient, uint256 amount)
func (_PolMigrator *PolMigratorFilterer) FilterUnmigrated(opts *bind.FilterOpts, account []common.Address, recipient []common.Address) (*PolMigratorUnmigratedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _PolMigrator.contract.FilterLogs(opts, "Unmigrated", accountRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &PolMigratorUnmigratedIterator{contract: _PolMigrator.contract, event: "Unmigrated", logs: logs, sub: sub}, nil
}

// WatchUnmigrated is a free log subscription operation binding the contract event 0x629178b8fee085046b0ced2d5b2fff5e4d54196b555e978250009b74af28739b.
//
// Solidity: event Unmigrated(address indexed account, address indexed recipient, uint256 amount)
func (_PolMigrator *PolMigratorFilterer) WatchUnmigrated(opts *bind.WatchOpts, sink chan<- *PolMigratorUnmigrated, account []common.Address, recipient []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _PolMigrator.contract.WatchLogs(opts, "Unmigrated", accountRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolMigratorUnmigrated)
				if err := _PolMigrator.contract.UnpackLog(event, "Unmigrated", log); err != nil {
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
func (_PolMigrator *PolMigratorFilterer) ParseUnmigrated(log types.Log) (*PolMigratorUnmigrated, error) {
	event := new(PolMigratorUnmigrated)
	if err := _PolMigrator.contract.UnpackLog(event, "Unmigrated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PolMigratorUnmigrationLockUpdatedIterator is returned from FilterUnmigrationLockUpdated and is used to iterate over the raw logs and unpacked data for UnmigrationLockUpdated events raised by the PolMigrator contract.
type PolMigratorUnmigrationLockUpdatedIterator struct {
	Event *PolMigratorUnmigrationLockUpdated // Event containing the contract specifics and raw log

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
func (it *PolMigratorUnmigrationLockUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PolMigratorUnmigrationLockUpdated)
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
		it.Event = new(PolMigratorUnmigrationLockUpdated)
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
func (it *PolMigratorUnmigrationLockUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PolMigratorUnmigrationLockUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PolMigratorUnmigrationLockUpdated represents a UnmigrationLockUpdated event raised by the PolMigrator contract.
type PolMigratorUnmigrationLockUpdated struct {
	Lock bool
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterUnmigrationLockUpdated is a free log retrieval operation binding the contract event 0x1ed408ff40af8e4c6a92f1a45718084bb1c8448f7e4617c83784a42c1be30d95.
//
// Solidity: event UnmigrationLockUpdated(bool lock)
func (_PolMigrator *PolMigratorFilterer) FilterUnmigrationLockUpdated(opts *bind.FilterOpts) (*PolMigratorUnmigrationLockUpdatedIterator, error) {

	logs, sub, err := _PolMigrator.contract.FilterLogs(opts, "UnmigrationLockUpdated")
	if err != nil {
		return nil, err
	}
	return &PolMigratorUnmigrationLockUpdatedIterator{contract: _PolMigrator.contract, event: "UnmigrationLockUpdated", logs: logs, sub: sub}, nil
}

// WatchUnmigrationLockUpdated is a free log subscription operation binding the contract event 0x1ed408ff40af8e4c6a92f1a45718084bb1c8448f7e4617c83784a42c1be30d95.
//
// Solidity: event UnmigrationLockUpdated(bool lock)
func (_PolMigrator *PolMigratorFilterer) WatchUnmigrationLockUpdated(opts *bind.WatchOpts, sink chan<- *PolMigratorUnmigrationLockUpdated) (event.Subscription, error) {

	logs, sub, err := _PolMigrator.contract.WatchLogs(opts, "UnmigrationLockUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PolMigratorUnmigrationLockUpdated)
				if err := _PolMigrator.contract.UnpackLog(event, "UnmigrationLockUpdated", log); err != nil {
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
func (_PolMigrator *PolMigratorFilterer) ParseUnmigrationLockUpdated(log types.Log) (*PolMigratorUnmigrationLockUpdated, error) {
	event := new(PolMigratorUnmigrationLockUpdated)
	if err := _PolMigrator.contract.UnpackLog(event, "UnmigrationLockUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
