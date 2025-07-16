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

// IIndexManagerIIndexAndStatus is an auto generated low-level Go binding around an user-defined struct.
type IIndexManagerIIndexAndStatus struct {
	Index    common.Address
	Verified bool
}

// ArberaIndexManagerMetaData contains all meta data concerning the ArberaIndexManager contract.
var ArberaIndexManagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"Change\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Duplicate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Missing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_index\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"verified\",\"type\":\"bool\"}],\"name\":\"AddIndex\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_index\",\"type\":\"address\"}],\"name\":\"RemoveIndex\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_index\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"verified\",\"type\":\"bool\"}],\"name\":\"SetVerified\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_index\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_verified\",\"type\":\"bool\"}],\"name\":\"addIndex\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allIndexes\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"index\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"verified\",\"type\":\"bool\"}],\"internalType\":\"structIIndexManager.IIndexAndStatus[]\",\"name\":\"indexAndStatuses_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"authorized\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_index\",\"type\":\"address\"}],\"name\":\"getIndex\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"exists_\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"verified_\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"indexLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_index\",\"type\":\"address\"}],\"name\":\"removeIndex\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_auth\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_isAuthed\",\"type\":\"bool\"}],\"name\":\"setAuthorized\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_index\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_verified\",\"type\":\"bool\"}],\"name\":\"verifyIndex\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ArberaIndexManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use ArberaIndexManagerMetaData.ABI instead.
var ArberaIndexManagerABI = ArberaIndexManagerMetaData.ABI

// ArberaIndexManager is an auto generated Go binding around an Ethereum contract.
type ArberaIndexManager struct {
	ArberaIndexManagerCaller     // Read-only binding to the contract
	ArberaIndexManagerTransactor // Write-only binding to the contract
	ArberaIndexManagerFilterer   // Log filterer for contract events
}

// ArberaIndexManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type ArberaIndexManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArberaIndexManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ArberaIndexManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArberaIndexManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ArberaIndexManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArberaIndexManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ArberaIndexManagerSession struct {
	Contract     *ArberaIndexManager // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// ArberaIndexManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ArberaIndexManagerCallerSession struct {
	Contract *ArberaIndexManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// ArberaIndexManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ArberaIndexManagerTransactorSession struct {
	Contract     *ArberaIndexManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// ArberaIndexManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type ArberaIndexManagerRaw struct {
	Contract *ArberaIndexManager // Generic contract binding to access the raw methods on
}

// ArberaIndexManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ArberaIndexManagerCallerRaw struct {
	Contract *ArberaIndexManagerCaller // Generic read-only contract binding to access the raw methods on
}

// ArberaIndexManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ArberaIndexManagerTransactorRaw struct {
	Contract *ArberaIndexManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewArberaIndexManager creates a new instance of ArberaIndexManager, bound to a specific deployed contract.
func NewArberaIndexManager(address common.Address, backend bind.ContractBackend) (*ArberaIndexManager, error) {
	contract, err := bindArberaIndexManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ArberaIndexManager{ArberaIndexManagerCaller: ArberaIndexManagerCaller{contract: contract}, ArberaIndexManagerTransactor: ArberaIndexManagerTransactor{contract: contract}, ArberaIndexManagerFilterer: ArberaIndexManagerFilterer{contract: contract}}, nil
}

// NewArberaIndexManagerCaller creates a new read-only instance of ArberaIndexManager, bound to a specific deployed contract.
func NewArberaIndexManagerCaller(address common.Address, caller bind.ContractCaller) (*ArberaIndexManagerCaller, error) {
	contract, err := bindArberaIndexManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ArberaIndexManagerCaller{contract: contract}, nil
}

// NewArberaIndexManagerTransactor creates a new write-only instance of ArberaIndexManager, bound to a specific deployed contract.
func NewArberaIndexManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*ArberaIndexManagerTransactor, error) {
	contract, err := bindArberaIndexManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ArberaIndexManagerTransactor{contract: contract}, nil
}

// NewArberaIndexManagerFilterer creates a new log filterer instance of ArberaIndexManager, bound to a specific deployed contract.
func NewArberaIndexManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*ArberaIndexManagerFilterer, error) {
	contract, err := bindArberaIndexManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ArberaIndexManagerFilterer{contract: contract}, nil
}

// bindArberaIndexManager binds a generic wrapper to an already deployed contract.
func bindArberaIndexManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ArberaIndexManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ArberaIndexManager *ArberaIndexManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ArberaIndexManager.Contract.ArberaIndexManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ArberaIndexManager *ArberaIndexManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.ArberaIndexManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ArberaIndexManager *ArberaIndexManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.ArberaIndexManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ArberaIndexManager *ArberaIndexManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ArberaIndexManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ArberaIndexManager *ArberaIndexManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ArberaIndexManager *ArberaIndexManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.contract.Transact(opts, method, params...)
}

// AllIndexes is a free data retrieval call binding the contract method 0x6171e40d.
//
// Solidity: function allIndexes() view returns((address,bool)[] indexAndStatuses_)
func (_ArberaIndexManager *ArberaIndexManagerCaller) AllIndexes(opts *bind.CallOpts) ([]IIndexManagerIIndexAndStatus, error) {
	var out []interface{}
	err := _ArberaIndexManager.contract.Call(opts, &out, "allIndexes")

	if err != nil {
		return *new([]IIndexManagerIIndexAndStatus), err
	}

	out0 := *abi.ConvertType(out[0], new([]IIndexManagerIIndexAndStatus)).(*[]IIndexManagerIIndexAndStatus)

	return out0, err

}

// AllIndexes is a free data retrieval call binding the contract method 0x6171e40d.
//
// Solidity: function allIndexes() view returns((address,bool)[] indexAndStatuses_)
func (_ArberaIndexManager *ArberaIndexManagerSession) AllIndexes() ([]IIndexManagerIIndexAndStatus, error) {
	return _ArberaIndexManager.Contract.AllIndexes(&_ArberaIndexManager.CallOpts)
}

// AllIndexes is a free data retrieval call binding the contract method 0x6171e40d.
//
// Solidity: function allIndexes() view returns((address,bool)[] indexAndStatuses_)
func (_ArberaIndexManager *ArberaIndexManagerCallerSession) AllIndexes() ([]IIndexManagerIIndexAndStatus, error) {
	return _ArberaIndexManager.Contract.AllIndexes(&_ArberaIndexManager.CallOpts)
}

// Authorized is a free data retrieval call binding the contract method 0xb9181611.
//
// Solidity: function authorized(address ) view returns(bool)
func (_ArberaIndexManager *ArberaIndexManagerCaller) Authorized(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _ArberaIndexManager.contract.Call(opts, &out, "authorized", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Authorized is a free data retrieval call binding the contract method 0xb9181611.
//
// Solidity: function authorized(address ) view returns(bool)
func (_ArberaIndexManager *ArberaIndexManagerSession) Authorized(arg0 common.Address) (bool, error) {
	return _ArberaIndexManager.Contract.Authorized(&_ArberaIndexManager.CallOpts, arg0)
}

// Authorized is a free data retrieval call binding the contract method 0xb9181611.
//
// Solidity: function authorized(address ) view returns(bool)
func (_ArberaIndexManager *ArberaIndexManagerCallerSession) Authorized(arg0 common.Address) (bool, error) {
	return _ArberaIndexManager.Contract.Authorized(&_ArberaIndexManager.CallOpts, arg0)
}

// GetIndex is a free data retrieval call binding the contract method 0xb31610db.
//
// Solidity: function getIndex(address _index) view returns(bool exists_, bool verified_)
func (_ArberaIndexManager *ArberaIndexManagerCaller) GetIndex(opts *bind.CallOpts, _index common.Address) (struct {
	Exists   bool
	Verified bool
}, error) {
	var out []interface{}
	err := _ArberaIndexManager.contract.Call(opts, &out, "getIndex", _index)

	outstruct := new(struct {
		Exists   bool
		Verified bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Exists = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Verified = *abi.ConvertType(out[1], new(bool)).(*bool)

	return *outstruct, err

}

// GetIndex is a free data retrieval call binding the contract method 0xb31610db.
//
// Solidity: function getIndex(address _index) view returns(bool exists_, bool verified_)
func (_ArberaIndexManager *ArberaIndexManagerSession) GetIndex(_index common.Address) (struct {
	Exists   bool
	Verified bool
}, error) {
	return _ArberaIndexManager.Contract.GetIndex(&_ArberaIndexManager.CallOpts, _index)
}

// GetIndex is a free data retrieval call binding the contract method 0xb31610db.
//
// Solidity: function getIndex(address _index) view returns(bool exists_, bool verified_)
func (_ArberaIndexManager *ArberaIndexManagerCallerSession) GetIndex(_index common.Address) (struct {
	Exists   bool
	Verified bool
}, error) {
	return _ArberaIndexManager.Contract.GetIndex(&_ArberaIndexManager.CallOpts, _index)
}

// IndexLength is a free data retrieval call binding the contract method 0xc8bb46ab.
//
// Solidity: function indexLength() view returns(uint256)
func (_ArberaIndexManager *ArberaIndexManagerCaller) IndexLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ArberaIndexManager.contract.Call(opts, &out, "indexLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// IndexLength is a free data retrieval call binding the contract method 0xc8bb46ab.
//
// Solidity: function indexLength() view returns(uint256)
func (_ArberaIndexManager *ArberaIndexManagerSession) IndexLength() (*big.Int, error) {
	return _ArberaIndexManager.Contract.IndexLength(&_ArberaIndexManager.CallOpts)
}

// IndexLength is a free data retrieval call binding the contract method 0xc8bb46ab.
//
// Solidity: function indexLength() view returns(uint256)
func (_ArberaIndexManager *ArberaIndexManagerCallerSession) IndexLength() (*big.Int, error) {
	return _ArberaIndexManager.Contract.IndexLength(&_ArberaIndexManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ArberaIndexManager *ArberaIndexManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ArberaIndexManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ArberaIndexManager *ArberaIndexManagerSession) Owner() (common.Address, error) {
	return _ArberaIndexManager.Contract.Owner(&_ArberaIndexManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_ArberaIndexManager *ArberaIndexManagerCallerSession) Owner() (common.Address, error) {
	return _ArberaIndexManager.Contract.Owner(&_ArberaIndexManager.CallOpts)
}

// AddIndex is a paid mutator transaction binding the contract method 0x257c4629.
//
// Solidity: function addIndex(address _index, bool _verified) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactor) AddIndex(opts *bind.TransactOpts, _index common.Address, _verified bool) (*types.Transaction, error) {
	return _ArberaIndexManager.contract.Transact(opts, "addIndex", _index, _verified)
}

// AddIndex is a paid mutator transaction binding the contract method 0x257c4629.
//
// Solidity: function addIndex(address _index, bool _verified) returns()
func (_ArberaIndexManager *ArberaIndexManagerSession) AddIndex(_index common.Address, _verified bool) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.AddIndex(&_ArberaIndexManager.TransactOpts, _index, _verified)
}

// AddIndex is a paid mutator transaction binding the contract method 0x257c4629.
//
// Solidity: function addIndex(address _index, bool _verified) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactorSession) AddIndex(_index common.Address, _verified bool) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.AddIndex(&_ArberaIndexManager.TransactOpts, _index, _verified)
}

// RemoveIndex is a paid mutator transaction binding the contract method 0xbfc26a03.
//
// Solidity: function removeIndex(address _index) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactor) RemoveIndex(opts *bind.TransactOpts, _index common.Address) (*types.Transaction, error) {
	return _ArberaIndexManager.contract.Transact(opts, "removeIndex", _index)
}

// RemoveIndex is a paid mutator transaction binding the contract method 0xbfc26a03.
//
// Solidity: function removeIndex(address _index) returns()
func (_ArberaIndexManager *ArberaIndexManagerSession) RemoveIndex(_index common.Address) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.RemoveIndex(&_ArberaIndexManager.TransactOpts, _index)
}

// RemoveIndex is a paid mutator transaction binding the contract method 0xbfc26a03.
//
// Solidity: function removeIndex(address _index) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactorSession) RemoveIndex(_index common.Address) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.RemoveIndex(&_ArberaIndexManager.TransactOpts, _index)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArberaIndexManager.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ArberaIndexManager *ArberaIndexManagerSession) RenounceOwnership() (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.RenounceOwnership(&_ArberaIndexManager.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.RenounceOwnership(&_ArberaIndexManager.TransactOpts)
}

// SetAuthorized is a paid mutator transaction binding the contract method 0x711bf9b2.
//
// Solidity: function setAuthorized(address _auth, bool _isAuthed) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactor) SetAuthorized(opts *bind.TransactOpts, _auth common.Address, _isAuthed bool) (*types.Transaction, error) {
	return _ArberaIndexManager.contract.Transact(opts, "setAuthorized", _auth, _isAuthed)
}

// SetAuthorized is a paid mutator transaction binding the contract method 0x711bf9b2.
//
// Solidity: function setAuthorized(address _auth, bool _isAuthed) returns()
func (_ArberaIndexManager *ArberaIndexManagerSession) SetAuthorized(_auth common.Address, _isAuthed bool) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.SetAuthorized(&_ArberaIndexManager.TransactOpts, _auth, _isAuthed)
}

// SetAuthorized is a paid mutator transaction binding the contract method 0x711bf9b2.
//
// Solidity: function setAuthorized(address _auth, bool _isAuthed) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactorSession) SetAuthorized(_auth common.Address, _isAuthed bool) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.SetAuthorized(&_ArberaIndexManager.TransactOpts, _auth, _isAuthed)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _ArberaIndexManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ArberaIndexManager *ArberaIndexManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.TransferOwnership(&_ArberaIndexManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.TransferOwnership(&_ArberaIndexManager.TransactOpts, newOwner)
}

// VerifyIndex is a paid mutator transaction binding the contract method 0xefc6b5d8.
//
// Solidity: function verifyIndex(address _index, bool _verified) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactor) VerifyIndex(opts *bind.TransactOpts, _index common.Address, _verified bool) (*types.Transaction, error) {
	return _ArberaIndexManager.contract.Transact(opts, "verifyIndex", _index, _verified)
}

// VerifyIndex is a paid mutator transaction binding the contract method 0xefc6b5d8.
//
// Solidity: function verifyIndex(address _index, bool _verified) returns()
func (_ArberaIndexManager *ArberaIndexManagerSession) VerifyIndex(_index common.Address, _verified bool) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.VerifyIndex(&_ArberaIndexManager.TransactOpts, _index, _verified)
}

// VerifyIndex is a paid mutator transaction binding the contract method 0xefc6b5d8.
//
// Solidity: function verifyIndex(address _index, bool _verified) returns()
func (_ArberaIndexManager *ArberaIndexManagerTransactorSession) VerifyIndex(_index common.Address, _verified bool) (*types.Transaction, error) {
	return _ArberaIndexManager.Contract.VerifyIndex(&_ArberaIndexManager.TransactOpts, _index, _verified)
}

// ArberaIndexManagerAddIndexIterator is returned from FilterAddIndex and is used to iterate over the raw logs and unpacked data for AddIndex events raised by the ArberaIndexManager contract.
type ArberaIndexManagerAddIndexIterator struct {
	Event *ArberaIndexManagerAddIndex // Event containing the contract specifics and raw log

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
func (it *ArberaIndexManagerAddIndexIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ArberaIndexManagerAddIndex)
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
		it.Event = new(ArberaIndexManagerAddIndex)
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
func (it *ArberaIndexManagerAddIndexIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ArberaIndexManagerAddIndexIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ArberaIndexManagerAddIndex represents a AddIndex event raised by the ArberaIndexManager contract.
type ArberaIndexManagerAddIndex struct {
	Index    common.Address
	Verified bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterAddIndex is a free log retrieval operation binding the contract event 0xd6c7c45c9b719d31439f7621e4f3d0864f3ec71d544b159e02df8e54f7f86440.
//
// Solidity: event AddIndex(address indexed _index, bool verified)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) FilterAddIndex(opts *bind.FilterOpts, _index []common.Address) (*ArberaIndexManagerAddIndexIterator, error) {

	var _indexRule []interface{}
	for _, _indexItem := range _index {
		_indexRule = append(_indexRule, _indexItem)
	}

	logs, sub, err := _ArberaIndexManager.contract.FilterLogs(opts, "AddIndex", _indexRule)
	if err != nil {
		return nil, err
	}
	return &ArberaIndexManagerAddIndexIterator{contract: _ArberaIndexManager.contract, event: "AddIndex", logs: logs, sub: sub}, nil
}

// WatchAddIndex is a free log subscription operation binding the contract event 0xd6c7c45c9b719d31439f7621e4f3d0864f3ec71d544b159e02df8e54f7f86440.
//
// Solidity: event AddIndex(address indexed _index, bool verified)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) WatchAddIndex(opts *bind.WatchOpts, sink chan<- *ArberaIndexManagerAddIndex, _index []common.Address) (event.Subscription, error) {

	var _indexRule []interface{}
	for _, _indexItem := range _index {
		_indexRule = append(_indexRule, _indexItem)
	}

	logs, sub, err := _ArberaIndexManager.contract.WatchLogs(opts, "AddIndex", _indexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ArberaIndexManagerAddIndex)
				if err := _ArberaIndexManager.contract.UnpackLog(event, "AddIndex", log); err != nil {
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

// ParseAddIndex is a log parse operation binding the contract event 0xd6c7c45c9b719d31439f7621e4f3d0864f3ec71d544b159e02df8e54f7f86440.
//
// Solidity: event AddIndex(address indexed _index, bool verified)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) ParseAddIndex(log types.Log) (*ArberaIndexManagerAddIndex, error) {
	event := new(ArberaIndexManagerAddIndex)
	if err := _ArberaIndexManager.contract.UnpackLog(event, "AddIndex", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ArberaIndexManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the ArberaIndexManager contract.
type ArberaIndexManagerOwnershipTransferredIterator struct {
	Event *ArberaIndexManagerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *ArberaIndexManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ArberaIndexManagerOwnershipTransferred)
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
		it.Event = new(ArberaIndexManagerOwnershipTransferred)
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
func (it *ArberaIndexManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ArberaIndexManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ArberaIndexManagerOwnershipTransferred represents a OwnershipTransferred event raised by the ArberaIndexManager contract.
type ArberaIndexManagerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*ArberaIndexManagerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ArberaIndexManager.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &ArberaIndexManagerOwnershipTransferredIterator{contract: _ArberaIndexManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *ArberaIndexManagerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _ArberaIndexManager.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ArberaIndexManagerOwnershipTransferred)
				if err := _ArberaIndexManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_ArberaIndexManager *ArberaIndexManagerFilterer) ParseOwnershipTransferred(log types.Log) (*ArberaIndexManagerOwnershipTransferred, error) {
	event := new(ArberaIndexManagerOwnershipTransferred)
	if err := _ArberaIndexManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ArberaIndexManagerRemoveIndexIterator is returned from FilterRemoveIndex and is used to iterate over the raw logs and unpacked data for RemoveIndex events raised by the ArberaIndexManager contract.
type ArberaIndexManagerRemoveIndexIterator struct {
	Event *ArberaIndexManagerRemoveIndex // Event containing the contract specifics and raw log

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
func (it *ArberaIndexManagerRemoveIndexIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ArberaIndexManagerRemoveIndex)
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
		it.Event = new(ArberaIndexManagerRemoveIndex)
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
func (it *ArberaIndexManagerRemoveIndexIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ArberaIndexManagerRemoveIndexIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ArberaIndexManagerRemoveIndex represents a RemoveIndex event raised by the ArberaIndexManager contract.
type ArberaIndexManagerRemoveIndex struct {
	Index common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterRemoveIndex is a free log retrieval operation binding the contract event 0x2766b6cc2c2aa2812d03b4416da1f58ea9d70289993b2c8205d6a6927b4cfe5b.
//
// Solidity: event RemoveIndex(address indexed _index)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) FilterRemoveIndex(opts *bind.FilterOpts, _index []common.Address) (*ArberaIndexManagerRemoveIndexIterator, error) {

	var _indexRule []interface{}
	for _, _indexItem := range _index {
		_indexRule = append(_indexRule, _indexItem)
	}

	logs, sub, err := _ArberaIndexManager.contract.FilterLogs(opts, "RemoveIndex", _indexRule)
	if err != nil {
		return nil, err
	}
	return &ArberaIndexManagerRemoveIndexIterator{contract: _ArberaIndexManager.contract, event: "RemoveIndex", logs: logs, sub: sub}, nil
}

// WatchRemoveIndex is a free log subscription operation binding the contract event 0x2766b6cc2c2aa2812d03b4416da1f58ea9d70289993b2c8205d6a6927b4cfe5b.
//
// Solidity: event RemoveIndex(address indexed _index)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) WatchRemoveIndex(opts *bind.WatchOpts, sink chan<- *ArberaIndexManagerRemoveIndex, _index []common.Address) (event.Subscription, error) {

	var _indexRule []interface{}
	for _, _indexItem := range _index {
		_indexRule = append(_indexRule, _indexItem)
	}

	logs, sub, err := _ArberaIndexManager.contract.WatchLogs(opts, "RemoveIndex", _indexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ArberaIndexManagerRemoveIndex)
				if err := _ArberaIndexManager.contract.UnpackLog(event, "RemoveIndex", log); err != nil {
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

// ParseRemoveIndex is a log parse operation binding the contract event 0x2766b6cc2c2aa2812d03b4416da1f58ea9d70289993b2c8205d6a6927b4cfe5b.
//
// Solidity: event RemoveIndex(address indexed _index)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) ParseRemoveIndex(log types.Log) (*ArberaIndexManagerRemoveIndex, error) {
	event := new(ArberaIndexManagerRemoveIndex)
	if err := _ArberaIndexManager.contract.UnpackLog(event, "RemoveIndex", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ArberaIndexManagerSetVerifiedIterator is returned from FilterSetVerified and is used to iterate over the raw logs and unpacked data for SetVerified events raised by the ArberaIndexManager contract.
type ArberaIndexManagerSetVerifiedIterator struct {
	Event *ArberaIndexManagerSetVerified // Event containing the contract specifics and raw log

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
func (it *ArberaIndexManagerSetVerifiedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ArberaIndexManagerSetVerified)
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
		it.Event = new(ArberaIndexManagerSetVerified)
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
func (it *ArberaIndexManagerSetVerifiedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ArberaIndexManagerSetVerifiedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ArberaIndexManagerSetVerified represents a SetVerified event raised by the ArberaIndexManager contract.
type ArberaIndexManagerSetVerified struct {
	Index    common.Address
	Verified bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSetVerified is a free log retrieval operation binding the contract event 0x10588b087899f367a886cecce4b60fe07afd4e46f9820985ce9e593b86f746bc.
//
// Solidity: event SetVerified(address indexed _index, bool verified)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) FilterSetVerified(opts *bind.FilterOpts, _index []common.Address) (*ArberaIndexManagerSetVerifiedIterator, error) {

	var _indexRule []interface{}
	for _, _indexItem := range _index {
		_indexRule = append(_indexRule, _indexItem)
	}

	logs, sub, err := _ArberaIndexManager.contract.FilterLogs(opts, "SetVerified", _indexRule)
	if err != nil {
		return nil, err
	}
	return &ArberaIndexManagerSetVerifiedIterator{contract: _ArberaIndexManager.contract, event: "SetVerified", logs: logs, sub: sub}, nil
}

// WatchSetVerified is a free log subscription operation binding the contract event 0x10588b087899f367a886cecce4b60fe07afd4e46f9820985ce9e593b86f746bc.
//
// Solidity: event SetVerified(address indexed _index, bool verified)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) WatchSetVerified(opts *bind.WatchOpts, sink chan<- *ArberaIndexManagerSetVerified, _index []common.Address) (event.Subscription, error) {

	var _indexRule []interface{}
	for _, _indexItem := range _index {
		_indexRule = append(_indexRule, _indexItem)
	}

	logs, sub, err := _ArberaIndexManager.contract.WatchLogs(opts, "SetVerified", _indexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ArberaIndexManagerSetVerified)
				if err := _ArberaIndexManager.contract.UnpackLog(event, "SetVerified", log); err != nil {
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

// ParseSetVerified is a log parse operation binding the contract event 0x10588b087899f367a886cecce4b60fe07afd4e46f9820985ce9e593b86f746bc.
//
// Solidity: event SetVerified(address indexed _index, bool verified)
func (_ArberaIndexManager *ArberaIndexManagerFilterer) ParseSetVerified(log types.Log) (*ArberaIndexManagerSetVerified, error) {
	event := new(ArberaIndexManagerSetVerified)
	if err := _ArberaIndexManager.contract.UnpackLog(event, "SetVerified", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
