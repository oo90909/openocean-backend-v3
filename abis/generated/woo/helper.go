// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package woo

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

// IntegrationHelperMetaData contains all meta data concerning the IntegrationHelper contract.
var IntegrationHelperMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_quoteToken\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"_baseTokens\",\"type\":\"address[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"addBaseToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allBaseTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allBaseTokensLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSupportTokens\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"quoteToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"removeBaseToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_quoteToken\",\"type\":\"address\"}],\"name\":\"setQutoeToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IntegrationHelperABI is the input ABI used to generate the binding from.
// Deprecated: Use IntegrationHelperMetaData.ABI instead.
var IntegrationHelperABI = IntegrationHelperMetaData.ABI

// IntegrationHelper is an auto generated Go binding around an Ethereum contract.
type IntegrationHelper struct {
	IntegrationHelperCaller     // Read-only binding to the contract
	IntegrationHelperTransactor // Write-only binding to the contract
	IntegrationHelperFilterer   // Log filterer for contract events
}

// IntegrationHelperCaller is an auto generated read-only Go binding around an Ethereum contract.
type IntegrationHelperCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IntegrationHelperTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IntegrationHelperTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IntegrationHelperFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IntegrationHelperFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IntegrationHelperSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IntegrationHelperSession struct {
	Contract     *IntegrationHelper // Generic contract binding to set the session for
	CallOpts     bind.CallOpts      // Call options to use throughout this session
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// IntegrationHelperCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IntegrationHelperCallerSession struct {
	Contract *IntegrationHelperCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts            // Call options to use throughout this session
}

// IntegrationHelperTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IntegrationHelperTransactorSession struct {
	Contract     *IntegrationHelperTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// IntegrationHelperRaw is an auto generated low-level Go binding around an Ethereum contract.
type IntegrationHelperRaw struct {
	Contract *IntegrationHelper // Generic contract binding to access the raw methods on
}

// IntegrationHelperCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IntegrationHelperCallerRaw struct {
	Contract *IntegrationHelperCaller // Generic read-only contract binding to access the raw methods on
}

// IntegrationHelperTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IntegrationHelperTransactorRaw struct {
	Contract *IntegrationHelperTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIntegrationHelper creates a new instance of IntegrationHelper, bound to a specific deployed contract.
func NewIntegrationHelper(address common.Address, backend bind.ContractBackend) (*IntegrationHelper, error) {
	contract, err := bindIntegrationHelper(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IntegrationHelper{IntegrationHelperCaller: IntegrationHelperCaller{contract: contract}, IntegrationHelperTransactor: IntegrationHelperTransactor{contract: contract}, IntegrationHelperFilterer: IntegrationHelperFilterer{contract: contract}}, nil
}

// NewIntegrationHelperCaller creates a new read-only instance of IntegrationHelper, bound to a specific deployed contract.
func NewIntegrationHelperCaller(address common.Address, caller bind.ContractCaller) (*IntegrationHelperCaller, error) {
	contract, err := bindIntegrationHelper(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IntegrationHelperCaller{contract: contract}, nil
}

// NewIntegrationHelperTransactor creates a new write-only instance of IntegrationHelper, bound to a specific deployed contract.
func NewIntegrationHelperTransactor(address common.Address, transactor bind.ContractTransactor) (*IntegrationHelperTransactor, error) {
	contract, err := bindIntegrationHelper(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IntegrationHelperTransactor{contract: contract}, nil
}

// NewIntegrationHelperFilterer creates a new log filterer instance of IntegrationHelper, bound to a specific deployed contract.
func NewIntegrationHelperFilterer(address common.Address, filterer bind.ContractFilterer) (*IntegrationHelperFilterer, error) {
	contract, err := bindIntegrationHelper(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IntegrationHelperFilterer{contract: contract}, nil
}

// bindIntegrationHelper binds a generic wrapper to an already deployed contract.
func bindIntegrationHelper(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IntegrationHelperMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IntegrationHelper *IntegrationHelperRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IntegrationHelper.Contract.IntegrationHelperCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IntegrationHelper *IntegrationHelperRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.IntegrationHelperTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IntegrationHelper *IntegrationHelperRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.IntegrationHelperTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IntegrationHelper *IntegrationHelperCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IntegrationHelper.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IntegrationHelper *IntegrationHelperTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IntegrationHelper *IntegrationHelperTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.contract.Transact(opts, method, params...)
}

// AllBaseTokens is a free data retrieval call binding the contract method 0xc9475cd7.
//
// Solidity: function allBaseTokens() view returns(address[])
func (_IntegrationHelper *IntegrationHelperCaller) AllBaseTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _IntegrationHelper.contract.Call(opts, &out, "allBaseTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// AllBaseTokens is a free data retrieval call binding the contract method 0xc9475cd7.
//
// Solidity: function allBaseTokens() view returns(address[])
func (_IntegrationHelper *IntegrationHelperSession) AllBaseTokens() ([]common.Address, error) {
	return _IntegrationHelper.Contract.AllBaseTokens(&_IntegrationHelper.CallOpts)
}

// AllBaseTokens is a free data retrieval call binding the contract method 0xc9475cd7.
//
// Solidity: function allBaseTokens() view returns(address[])
func (_IntegrationHelper *IntegrationHelperCallerSession) AllBaseTokens() ([]common.Address, error) {
	return _IntegrationHelper.Contract.AllBaseTokens(&_IntegrationHelper.CallOpts)
}

// AllBaseTokensLength is a free data retrieval call binding the contract method 0x4cd29390.
//
// Solidity: function allBaseTokensLength() view returns(uint256)
func (_IntegrationHelper *IntegrationHelperCaller) AllBaseTokensLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IntegrationHelper.contract.Call(opts, &out, "allBaseTokensLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllBaseTokensLength is a free data retrieval call binding the contract method 0x4cd29390.
//
// Solidity: function allBaseTokensLength() view returns(uint256)
func (_IntegrationHelper *IntegrationHelperSession) AllBaseTokensLength() (*big.Int, error) {
	return _IntegrationHelper.Contract.AllBaseTokensLength(&_IntegrationHelper.CallOpts)
}

// AllBaseTokensLength is a free data retrieval call binding the contract method 0x4cd29390.
//
// Solidity: function allBaseTokensLength() view returns(uint256)
func (_IntegrationHelper *IntegrationHelperCallerSession) AllBaseTokensLength() (*big.Int, error) {
	return _IntegrationHelper.Contract.AllBaseTokensLength(&_IntegrationHelper.CallOpts)
}

// GetSupportTokens is a free data retrieval call binding the contract method 0x39cdfb2b.
//
// Solidity: function getSupportTokens() view returns(address, address[])
func (_IntegrationHelper *IntegrationHelperCaller) GetSupportTokens(opts *bind.CallOpts) (common.Address, []common.Address, error) {
	var out []interface{}
	err := _IntegrationHelper.contract.Call(opts, &out, "getSupportTokens")

	if err != nil {
		return *new(common.Address), *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	out1 := *abi.ConvertType(out[1], new([]common.Address)).(*[]common.Address)

	return out0, out1, err

}

// GetSupportTokens is a free data retrieval call binding the contract method 0x39cdfb2b.
//
// Solidity: function getSupportTokens() view returns(address, address[])
func (_IntegrationHelper *IntegrationHelperSession) GetSupportTokens() (common.Address, []common.Address, error) {
	return _IntegrationHelper.Contract.GetSupportTokens(&_IntegrationHelper.CallOpts)
}

// GetSupportTokens is a free data retrieval call binding the contract method 0x39cdfb2b.
//
// Solidity: function getSupportTokens() view returns(address, address[])
func (_IntegrationHelper *IntegrationHelperCallerSession) GetSupportTokens() (common.Address, []common.Address, error) {
	return _IntegrationHelper.Contract.GetSupportTokens(&_IntegrationHelper.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_IntegrationHelper *IntegrationHelperCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IntegrationHelper.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_IntegrationHelper *IntegrationHelperSession) Owner() (common.Address, error) {
	return _IntegrationHelper.Contract.Owner(&_IntegrationHelper.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_IntegrationHelper *IntegrationHelperCallerSession) Owner() (common.Address, error) {
	return _IntegrationHelper.Contract.Owner(&_IntegrationHelper.CallOpts)
}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_IntegrationHelper *IntegrationHelperCaller) QuoteToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IntegrationHelper.contract.Call(opts, &out, "quoteToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_IntegrationHelper *IntegrationHelperSession) QuoteToken() (common.Address, error) {
	return _IntegrationHelper.Contract.QuoteToken(&_IntegrationHelper.CallOpts)
}

// QuoteToken is a free data retrieval call binding the contract method 0x217a4b70.
//
// Solidity: function quoteToken() view returns(address)
func (_IntegrationHelper *IntegrationHelperCallerSession) QuoteToken() (common.Address, error) {
	return _IntegrationHelper.Contract.QuoteToken(&_IntegrationHelper.CallOpts)
}

// AddBaseToken is a paid mutator transaction binding the contract method 0x83e280d9.
//
// Solidity: function addBaseToken(address token) returns()
func (_IntegrationHelper *IntegrationHelperTransactor) AddBaseToken(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.contract.Transact(opts, "addBaseToken", token)
}

// AddBaseToken is a paid mutator transaction binding the contract method 0x83e280d9.
//
// Solidity: function addBaseToken(address token) returns()
func (_IntegrationHelper *IntegrationHelperSession) AddBaseToken(token common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.AddBaseToken(&_IntegrationHelper.TransactOpts, token)
}

// AddBaseToken is a paid mutator transaction binding the contract method 0x83e280d9.
//
// Solidity: function addBaseToken(address token) returns()
func (_IntegrationHelper *IntegrationHelperTransactorSession) AddBaseToken(token common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.AddBaseToken(&_IntegrationHelper.TransactOpts, token)
}

// RemoveBaseToken is a paid mutator transaction binding the contract method 0xbbd1e122.
//
// Solidity: function removeBaseToken(address token) returns()
func (_IntegrationHelper *IntegrationHelperTransactor) RemoveBaseToken(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.contract.Transact(opts, "removeBaseToken", token)
}

// RemoveBaseToken is a paid mutator transaction binding the contract method 0xbbd1e122.
//
// Solidity: function removeBaseToken(address token) returns()
func (_IntegrationHelper *IntegrationHelperSession) RemoveBaseToken(token common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.RemoveBaseToken(&_IntegrationHelper.TransactOpts, token)
}

// RemoveBaseToken is a paid mutator transaction binding the contract method 0xbbd1e122.
//
// Solidity: function removeBaseToken(address token) returns()
func (_IntegrationHelper *IntegrationHelperTransactorSession) RemoveBaseToken(token common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.RemoveBaseToken(&_IntegrationHelper.TransactOpts, token)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_IntegrationHelper *IntegrationHelperTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IntegrationHelper.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_IntegrationHelper *IntegrationHelperSession) RenounceOwnership() (*types.Transaction, error) {
	return _IntegrationHelper.Contract.RenounceOwnership(&_IntegrationHelper.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_IntegrationHelper *IntegrationHelperTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _IntegrationHelper.Contract.RenounceOwnership(&_IntegrationHelper.TransactOpts)
}

// SetQutoeToken is a paid mutator transaction binding the contract method 0xbd6137fe.
//
// Solidity: function setQutoeToken(address _quoteToken) returns()
func (_IntegrationHelper *IntegrationHelperTransactor) SetQutoeToken(opts *bind.TransactOpts, _quoteToken common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.contract.Transact(opts, "setQutoeToken", _quoteToken)
}

// SetQutoeToken is a paid mutator transaction binding the contract method 0xbd6137fe.
//
// Solidity: function setQutoeToken(address _quoteToken) returns()
func (_IntegrationHelper *IntegrationHelperSession) SetQutoeToken(_quoteToken common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.SetQutoeToken(&_IntegrationHelper.TransactOpts, _quoteToken)
}

// SetQutoeToken is a paid mutator transaction binding the contract method 0xbd6137fe.
//
// Solidity: function setQutoeToken(address _quoteToken) returns()
func (_IntegrationHelper *IntegrationHelperTransactorSession) SetQutoeToken(_quoteToken common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.SetQutoeToken(&_IntegrationHelper.TransactOpts, _quoteToken)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_IntegrationHelper *IntegrationHelperTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_IntegrationHelper *IntegrationHelperSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.TransferOwnership(&_IntegrationHelper.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_IntegrationHelper *IntegrationHelperTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _IntegrationHelper.Contract.TransferOwnership(&_IntegrationHelper.TransactOpts, newOwner)
}

// IntegrationHelperOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the IntegrationHelper contract.
type IntegrationHelperOwnershipTransferredIterator struct {
	Event *IntegrationHelperOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *IntegrationHelperOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IntegrationHelperOwnershipTransferred)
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
		it.Event = new(IntegrationHelperOwnershipTransferred)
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
func (it *IntegrationHelperOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IntegrationHelperOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IntegrationHelperOwnershipTransferred represents a OwnershipTransferred event raised by the IntegrationHelper contract.
type IntegrationHelperOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_IntegrationHelper *IntegrationHelperFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*IntegrationHelperOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _IntegrationHelper.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &IntegrationHelperOwnershipTransferredIterator{contract: _IntegrationHelper.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_IntegrationHelper *IntegrationHelperFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *IntegrationHelperOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _IntegrationHelper.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IntegrationHelperOwnershipTransferred)
				if err := _IntegrationHelper.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_IntegrationHelper *IntegrationHelperFilterer) ParseOwnershipTransferred(log types.Log) (*IntegrationHelperOwnershipTransferred, error) {
	event := new(IntegrationHelperOwnershipTransferred)
	if err := _IntegrationHelper.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
