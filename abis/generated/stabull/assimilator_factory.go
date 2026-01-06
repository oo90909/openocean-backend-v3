// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package stabull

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

// StabullAssimilatorFactoryMetaData contains all meta data concerning the StabullAssimilatorFactory contract.
var StabullAssimilatorFactoryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"assimilator\",\"type\":\"address\"}],\"name\":\"AssimilatorRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"curveFactory\",\"type\":\"address\"}],\"name\":\"CurveFactoryUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"assimilator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oracle\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"NewAssimilator\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"assimilators\",\"outputs\":[{\"internalType\":\"contractAssimilatorV2\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"curveFactory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"getAssimilator\",\"outputs\":[{\"internalType\":\"contractAssimilatorV2\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIOracle\",\"name\":\"_oracle\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_tokenDecimals\",\"type\":\"uint256\"}],\"name\":\"newAssimilator\",\"outputs\":[{\"internalType\":\"contractAssimilatorV2\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"revokeAssimilator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_curveFactory\",\"type\":\"address\"}],\"name\":\"setCurveFactory\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// StabullAssimilatorFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use StabullAssimilatorFactoryMetaData.ABI instead.
var StabullAssimilatorFactoryABI = StabullAssimilatorFactoryMetaData.ABI

// StabullAssimilatorFactory is an auto generated Go binding around an Ethereum contract.
type StabullAssimilatorFactory struct {
	StabullAssimilatorFactoryCaller     // Read-only binding to the contract
	StabullAssimilatorFactoryTransactor // Write-only binding to the contract
	StabullAssimilatorFactoryFilterer   // Log filterer for contract events
}

// StabullAssimilatorFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type StabullAssimilatorFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullAssimilatorFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StabullAssimilatorFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullAssimilatorFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StabullAssimilatorFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullAssimilatorFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StabullAssimilatorFactorySession struct {
	Contract     *StabullAssimilatorFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts              // Call options to use throughout this session
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// StabullAssimilatorFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StabullAssimilatorFactoryCallerSession struct {
	Contract *StabullAssimilatorFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                    // Call options to use throughout this session
}

// StabullAssimilatorFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StabullAssimilatorFactoryTransactorSession struct {
	Contract     *StabullAssimilatorFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                    // Transaction auth options to use throughout this session
}

// StabullAssimilatorFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type StabullAssimilatorFactoryRaw struct {
	Contract *StabullAssimilatorFactory // Generic contract binding to access the raw methods on
}

// StabullAssimilatorFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StabullAssimilatorFactoryCallerRaw struct {
	Contract *StabullAssimilatorFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// StabullAssimilatorFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StabullAssimilatorFactoryTransactorRaw struct {
	Contract *StabullAssimilatorFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStabullAssimilatorFactory creates a new instance of StabullAssimilatorFactory, bound to a specific deployed contract.
func NewStabullAssimilatorFactory(address common.Address, backend bind.ContractBackend) (*StabullAssimilatorFactory, error) {
	contract, err := bindStabullAssimilatorFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFactory{StabullAssimilatorFactoryCaller: StabullAssimilatorFactoryCaller{contract: contract}, StabullAssimilatorFactoryTransactor: StabullAssimilatorFactoryTransactor{contract: contract}, StabullAssimilatorFactoryFilterer: StabullAssimilatorFactoryFilterer{contract: contract}}, nil
}

// NewStabullAssimilatorFactoryCaller creates a new read-only instance of StabullAssimilatorFactory, bound to a specific deployed contract.
func NewStabullAssimilatorFactoryCaller(address common.Address, caller bind.ContractCaller) (*StabullAssimilatorFactoryCaller, error) {
	contract, err := bindStabullAssimilatorFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFactoryCaller{contract: contract}, nil
}

// NewStabullAssimilatorFactoryTransactor creates a new write-only instance of StabullAssimilatorFactory, bound to a specific deployed contract.
func NewStabullAssimilatorFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*StabullAssimilatorFactoryTransactor, error) {
	contract, err := bindStabullAssimilatorFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFactoryTransactor{contract: contract}, nil
}

// NewStabullAssimilatorFactoryFilterer creates a new log filterer instance of StabullAssimilatorFactory, bound to a specific deployed contract.
func NewStabullAssimilatorFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*StabullAssimilatorFactoryFilterer, error) {
	contract, err := bindStabullAssimilatorFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFactoryFilterer{contract: contract}, nil
}

// bindStabullAssimilatorFactory binds a generic wrapper to an already deployed contract.
func bindStabullAssimilatorFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StabullAssimilatorFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StabullAssimilatorFactory.Contract.StabullAssimilatorFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.StabullAssimilatorFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.StabullAssimilatorFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StabullAssimilatorFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.contract.Transact(opts, method, params...)
}

// Assimilators is a free data retrieval call binding the contract method 0xd4deb6ef.
//
// Solidity: function assimilators(bytes32 ) view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCaller) Assimilators(opts *bind.CallOpts, arg0 [32]byte) (common.Address, error) {
	var out []interface{}
	err := _StabullAssimilatorFactory.contract.Call(opts, &out, "assimilators", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Assimilators is a free data retrieval call binding the contract method 0xd4deb6ef.
//
// Solidity: function assimilators(bytes32 ) view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) Assimilators(arg0 [32]byte) (common.Address, error) {
	return _StabullAssimilatorFactory.Contract.Assimilators(&_StabullAssimilatorFactory.CallOpts, arg0)
}

// Assimilators is a free data retrieval call binding the contract method 0xd4deb6ef.
//
// Solidity: function assimilators(bytes32 ) view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCallerSession) Assimilators(arg0 [32]byte) (common.Address, error) {
	return _StabullAssimilatorFactory.Contract.Assimilators(&_StabullAssimilatorFactory.CallOpts, arg0)
}

// CurveFactory is a free data retrieval call binding the contract method 0xae6836d6.
//
// Solidity: function curveFactory() view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCaller) CurveFactory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullAssimilatorFactory.contract.Call(opts, &out, "curveFactory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CurveFactory is a free data retrieval call binding the contract method 0xae6836d6.
//
// Solidity: function curveFactory() view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) CurveFactory() (common.Address, error) {
	return _StabullAssimilatorFactory.Contract.CurveFactory(&_StabullAssimilatorFactory.CallOpts)
}

// CurveFactory is a free data retrieval call binding the contract method 0xae6836d6.
//
// Solidity: function curveFactory() view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCallerSession) CurveFactory() (common.Address, error) {
	return _StabullAssimilatorFactory.Contract.CurveFactory(&_StabullAssimilatorFactory.CallOpts)
}

// GetAssimilator is a free data retrieval call binding the contract method 0xbb6d485a.
//
// Solidity: function getAssimilator(address _token) view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCaller) GetAssimilator(opts *bind.CallOpts, _token common.Address) (common.Address, error) {
	var out []interface{}
	err := _StabullAssimilatorFactory.contract.Call(opts, &out, "getAssimilator", _token)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAssimilator is a free data retrieval call binding the contract method 0xbb6d485a.
//
// Solidity: function getAssimilator(address _token) view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) GetAssimilator(_token common.Address) (common.Address, error) {
	return _StabullAssimilatorFactory.Contract.GetAssimilator(&_StabullAssimilatorFactory.CallOpts, _token)
}

// GetAssimilator is a free data retrieval call binding the contract method 0xbb6d485a.
//
// Solidity: function getAssimilator(address _token) view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCallerSession) GetAssimilator(_token common.Address) (common.Address, error) {
	return _StabullAssimilatorFactory.Contract.GetAssimilator(&_StabullAssimilatorFactory.CallOpts, _token)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullAssimilatorFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) Owner() (common.Address, error) {
	return _StabullAssimilatorFactory.Contract.Owner(&_StabullAssimilatorFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryCallerSession) Owner() (common.Address, error) {
	return _StabullAssimilatorFactory.Contract.Owner(&_StabullAssimilatorFactory.CallOpts)
}

// NewAssimilator is a paid mutator transaction binding the contract method 0xd80640bd.
//
// Solidity: function newAssimilator(address _oracle, address _token, uint256 _tokenDecimals) returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactor) NewAssimilator(opts *bind.TransactOpts, _oracle common.Address, _token common.Address, _tokenDecimals *big.Int) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.contract.Transact(opts, "newAssimilator", _oracle, _token, _tokenDecimals)
}

// NewAssimilator is a paid mutator transaction binding the contract method 0xd80640bd.
//
// Solidity: function newAssimilator(address _oracle, address _token, uint256 _tokenDecimals) returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) NewAssimilator(_oracle common.Address, _token common.Address, _tokenDecimals *big.Int) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.NewAssimilator(&_StabullAssimilatorFactory.TransactOpts, _oracle, _token, _tokenDecimals)
}

// NewAssimilator is a paid mutator transaction binding the contract method 0xd80640bd.
//
// Solidity: function newAssimilator(address _oracle, address _token, uint256 _tokenDecimals) returns(address)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactorSession) NewAssimilator(_oracle common.Address, _token common.Address, _tokenDecimals *big.Int) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.NewAssimilator(&_StabullAssimilatorFactory.TransactOpts, _oracle, _token, _tokenDecimals)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) RenounceOwnership() (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.RenounceOwnership(&_StabullAssimilatorFactory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.RenounceOwnership(&_StabullAssimilatorFactory.TransactOpts)
}

// RevokeAssimilator is a paid mutator transaction binding the contract method 0xe4ac130a.
//
// Solidity: function revokeAssimilator(address _token) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactor) RevokeAssimilator(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.contract.Transact(opts, "revokeAssimilator", _token)
}

// RevokeAssimilator is a paid mutator transaction binding the contract method 0xe4ac130a.
//
// Solidity: function revokeAssimilator(address _token) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) RevokeAssimilator(_token common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.RevokeAssimilator(&_StabullAssimilatorFactory.TransactOpts, _token)
}

// RevokeAssimilator is a paid mutator transaction binding the contract method 0xe4ac130a.
//
// Solidity: function revokeAssimilator(address _token) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactorSession) RevokeAssimilator(_token common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.RevokeAssimilator(&_StabullAssimilatorFactory.TransactOpts, _token)
}

// SetCurveFactory is a paid mutator transaction binding the contract method 0x5cf14bc8.
//
// Solidity: function setCurveFactory(address _curveFactory) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactor) SetCurveFactory(opts *bind.TransactOpts, _curveFactory common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.contract.Transact(opts, "setCurveFactory", _curveFactory)
}

// SetCurveFactory is a paid mutator transaction binding the contract method 0x5cf14bc8.
//
// Solidity: function setCurveFactory(address _curveFactory) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) SetCurveFactory(_curveFactory common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.SetCurveFactory(&_StabullAssimilatorFactory.TransactOpts, _curveFactory)
}

// SetCurveFactory is a paid mutator transaction binding the contract method 0x5cf14bc8.
//
// Solidity: function setCurveFactory(address _curveFactory) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactorSession) SetCurveFactory(_curveFactory common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.SetCurveFactory(&_StabullAssimilatorFactory.TransactOpts, _curveFactory)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.TransferOwnership(&_StabullAssimilatorFactory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _StabullAssimilatorFactory.Contract.TransferOwnership(&_StabullAssimilatorFactory.TransactOpts, newOwner)
}

// StabullAssimilatorFactoryAssimilatorRevokedIterator is returned from FilterAssimilatorRevoked and is used to iterate over the raw logs and unpacked data for AssimilatorRevoked events raised by the StabullAssimilatorFactory contract.
type StabullAssimilatorFactoryAssimilatorRevokedIterator struct {
	Event *StabullAssimilatorFactoryAssimilatorRevoked // Event containing the contract specifics and raw log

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
func (it *StabullAssimilatorFactoryAssimilatorRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullAssimilatorFactoryAssimilatorRevoked)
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
		it.Event = new(StabullAssimilatorFactoryAssimilatorRevoked)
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
func (it *StabullAssimilatorFactoryAssimilatorRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullAssimilatorFactoryAssimilatorRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullAssimilatorFactoryAssimilatorRevoked represents a AssimilatorRevoked event raised by the StabullAssimilatorFactory contract.
type StabullAssimilatorFactoryAssimilatorRevoked struct {
	Caller      common.Address
	Id          [32]byte
	Assimilator common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAssimilatorRevoked is a free log retrieval operation binding the contract event 0xf18bed8b9f807bcb996b97a9b915977d9dc0896924ff760a85450ca9bb9247d4.
//
// Solidity: event AssimilatorRevoked(address indexed caller, bytes32 indexed id, address indexed assimilator)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) FilterAssimilatorRevoked(opts *bind.FilterOpts, caller []common.Address, id [][32]byte, assimilator []common.Address) (*StabullAssimilatorFactoryAssimilatorRevokedIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var assimilatorRule []interface{}
	for _, assimilatorItem := range assimilator {
		assimilatorRule = append(assimilatorRule, assimilatorItem)
	}

	logs, sub, err := _StabullAssimilatorFactory.contract.FilterLogs(opts, "AssimilatorRevoked", callerRule, idRule, assimilatorRule)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFactoryAssimilatorRevokedIterator{contract: _StabullAssimilatorFactory.contract, event: "AssimilatorRevoked", logs: logs, sub: sub}, nil
}

// WatchAssimilatorRevoked is a free log subscription operation binding the contract event 0xf18bed8b9f807bcb996b97a9b915977d9dc0896924ff760a85450ca9bb9247d4.
//
// Solidity: event AssimilatorRevoked(address indexed caller, bytes32 indexed id, address indexed assimilator)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) WatchAssimilatorRevoked(opts *bind.WatchOpts, sink chan<- *StabullAssimilatorFactoryAssimilatorRevoked, caller []common.Address, id [][32]byte, assimilator []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var assimilatorRule []interface{}
	for _, assimilatorItem := range assimilator {
		assimilatorRule = append(assimilatorRule, assimilatorItem)
	}

	logs, sub, err := _StabullAssimilatorFactory.contract.WatchLogs(opts, "AssimilatorRevoked", callerRule, idRule, assimilatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullAssimilatorFactoryAssimilatorRevoked)
				if err := _StabullAssimilatorFactory.contract.UnpackLog(event, "AssimilatorRevoked", log); err != nil {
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

// ParseAssimilatorRevoked is a log parse operation binding the contract event 0xf18bed8b9f807bcb996b97a9b915977d9dc0896924ff760a85450ca9bb9247d4.
//
// Solidity: event AssimilatorRevoked(address indexed caller, bytes32 indexed id, address indexed assimilator)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) ParseAssimilatorRevoked(log types.Log) (*StabullAssimilatorFactoryAssimilatorRevoked, error) {
	event := new(StabullAssimilatorFactoryAssimilatorRevoked)
	if err := _StabullAssimilatorFactory.contract.UnpackLog(event, "AssimilatorRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullAssimilatorFactoryCurveFactoryUpdatedIterator is returned from FilterCurveFactoryUpdated and is used to iterate over the raw logs and unpacked data for CurveFactoryUpdated events raised by the StabullAssimilatorFactory contract.
type StabullAssimilatorFactoryCurveFactoryUpdatedIterator struct {
	Event *StabullAssimilatorFactoryCurveFactoryUpdated // Event containing the contract specifics and raw log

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
func (it *StabullAssimilatorFactoryCurveFactoryUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullAssimilatorFactoryCurveFactoryUpdated)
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
		it.Event = new(StabullAssimilatorFactoryCurveFactoryUpdated)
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
func (it *StabullAssimilatorFactoryCurveFactoryUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullAssimilatorFactoryCurveFactoryUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullAssimilatorFactoryCurveFactoryUpdated represents a CurveFactoryUpdated event raised by the StabullAssimilatorFactory contract.
type StabullAssimilatorFactoryCurveFactoryUpdated struct {
	Caller       common.Address
	CurveFactory common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCurveFactoryUpdated is a free log retrieval operation binding the contract event 0x745592bfae8828fcb7e3c299eb4c60ba631f2909f77e578d4274d691c98291cb.
//
// Solidity: event CurveFactoryUpdated(address indexed caller, address indexed curveFactory)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) FilterCurveFactoryUpdated(opts *bind.FilterOpts, caller []common.Address, curveFactory []common.Address) (*StabullAssimilatorFactoryCurveFactoryUpdatedIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var curveFactoryRule []interface{}
	for _, curveFactoryItem := range curveFactory {
		curveFactoryRule = append(curveFactoryRule, curveFactoryItem)
	}

	logs, sub, err := _StabullAssimilatorFactory.contract.FilterLogs(opts, "CurveFactoryUpdated", callerRule, curveFactoryRule)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFactoryCurveFactoryUpdatedIterator{contract: _StabullAssimilatorFactory.contract, event: "CurveFactoryUpdated", logs: logs, sub: sub}, nil
}

// WatchCurveFactoryUpdated is a free log subscription operation binding the contract event 0x745592bfae8828fcb7e3c299eb4c60ba631f2909f77e578d4274d691c98291cb.
//
// Solidity: event CurveFactoryUpdated(address indexed caller, address indexed curveFactory)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) WatchCurveFactoryUpdated(opts *bind.WatchOpts, sink chan<- *StabullAssimilatorFactoryCurveFactoryUpdated, caller []common.Address, curveFactory []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var curveFactoryRule []interface{}
	for _, curveFactoryItem := range curveFactory {
		curveFactoryRule = append(curveFactoryRule, curveFactoryItem)
	}

	logs, sub, err := _StabullAssimilatorFactory.contract.WatchLogs(opts, "CurveFactoryUpdated", callerRule, curveFactoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullAssimilatorFactoryCurveFactoryUpdated)
				if err := _StabullAssimilatorFactory.contract.UnpackLog(event, "CurveFactoryUpdated", log); err != nil {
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

// ParseCurveFactoryUpdated is a log parse operation binding the contract event 0x745592bfae8828fcb7e3c299eb4c60ba631f2909f77e578d4274d691c98291cb.
//
// Solidity: event CurveFactoryUpdated(address indexed caller, address indexed curveFactory)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) ParseCurveFactoryUpdated(log types.Log) (*StabullAssimilatorFactoryCurveFactoryUpdated, error) {
	event := new(StabullAssimilatorFactoryCurveFactoryUpdated)
	if err := _StabullAssimilatorFactory.contract.UnpackLog(event, "CurveFactoryUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullAssimilatorFactoryNewAssimilatorIterator is returned from FilterNewAssimilator and is used to iterate over the raw logs and unpacked data for NewAssimilator events raised by the StabullAssimilatorFactory contract.
type StabullAssimilatorFactoryNewAssimilatorIterator struct {
	Event *StabullAssimilatorFactoryNewAssimilator // Event containing the contract specifics and raw log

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
func (it *StabullAssimilatorFactoryNewAssimilatorIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullAssimilatorFactoryNewAssimilator)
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
		it.Event = new(StabullAssimilatorFactoryNewAssimilator)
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
func (it *StabullAssimilatorFactoryNewAssimilatorIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullAssimilatorFactoryNewAssimilatorIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullAssimilatorFactoryNewAssimilator represents a NewAssimilator event raised by the StabullAssimilatorFactory contract.
type StabullAssimilatorFactoryNewAssimilator struct {
	Caller      common.Address
	Id          [32]byte
	Assimilator common.Address
	Oracle      common.Address
	Token       common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterNewAssimilator is a free log retrieval operation binding the contract event 0x4dccc1f2444fae5a8f38f00cb404024583179b2bf5e1e30daefa71c32122373a.
//
// Solidity: event NewAssimilator(address indexed caller, bytes32 indexed id, address indexed assimilator, address oracle, address token)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) FilterNewAssimilator(opts *bind.FilterOpts, caller []common.Address, id [][32]byte, assimilator []common.Address) (*StabullAssimilatorFactoryNewAssimilatorIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var assimilatorRule []interface{}
	for _, assimilatorItem := range assimilator {
		assimilatorRule = append(assimilatorRule, assimilatorItem)
	}

	logs, sub, err := _StabullAssimilatorFactory.contract.FilterLogs(opts, "NewAssimilator", callerRule, idRule, assimilatorRule)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFactoryNewAssimilatorIterator{contract: _StabullAssimilatorFactory.contract, event: "NewAssimilator", logs: logs, sub: sub}, nil
}

// WatchNewAssimilator is a free log subscription operation binding the contract event 0x4dccc1f2444fae5a8f38f00cb404024583179b2bf5e1e30daefa71c32122373a.
//
// Solidity: event NewAssimilator(address indexed caller, bytes32 indexed id, address indexed assimilator, address oracle, address token)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) WatchNewAssimilator(opts *bind.WatchOpts, sink chan<- *StabullAssimilatorFactoryNewAssimilator, caller []common.Address, id [][32]byte, assimilator []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var assimilatorRule []interface{}
	for _, assimilatorItem := range assimilator {
		assimilatorRule = append(assimilatorRule, assimilatorItem)
	}

	logs, sub, err := _StabullAssimilatorFactory.contract.WatchLogs(opts, "NewAssimilator", callerRule, idRule, assimilatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullAssimilatorFactoryNewAssimilator)
				if err := _StabullAssimilatorFactory.contract.UnpackLog(event, "NewAssimilator", log); err != nil {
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

// ParseNewAssimilator is a log parse operation binding the contract event 0x4dccc1f2444fae5a8f38f00cb404024583179b2bf5e1e30daefa71c32122373a.
//
// Solidity: event NewAssimilator(address indexed caller, bytes32 indexed id, address indexed assimilator, address oracle, address token)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) ParseNewAssimilator(log types.Log) (*StabullAssimilatorFactoryNewAssimilator, error) {
	event := new(StabullAssimilatorFactoryNewAssimilator)
	if err := _StabullAssimilatorFactory.contract.UnpackLog(event, "NewAssimilator", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullAssimilatorFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the StabullAssimilatorFactory contract.
type StabullAssimilatorFactoryOwnershipTransferredIterator struct {
	Event *StabullAssimilatorFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *StabullAssimilatorFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullAssimilatorFactoryOwnershipTransferred)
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
		it.Event = new(StabullAssimilatorFactoryOwnershipTransferred)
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
func (it *StabullAssimilatorFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullAssimilatorFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullAssimilatorFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the StabullAssimilatorFactory contract.
type StabullAssimilatorFactoryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*StabullAssimilatorFactoryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _StabullAssimilatorFactory.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &StabullAssimilatorFactoryOwnershipTransferredIterator{contract: _StabullAssimilatorFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *StabullAssimilatorFactoryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _StabullAssimilatorFactory.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullAssimilatorFactoryOwnershipTransferred)
				if err := _StabullAssimilatorFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_StabullAssimilatorFactory *StabullAssimilatorFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*StabullAssimilatorFactoryOwnershipTransferred, error) {
	event := new(StabullAssimilatorFactoryOwnershipTransferred)
	if err := _StabullAssimilatorFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
