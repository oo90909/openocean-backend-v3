// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package ring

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

// FewFactoryMetaData contains all meta data concerning the FewFactory contract.
var FewFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"coreAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_core\",\"type\":\"address\"}],\"name\":\"CoreUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"originalToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"WrappedTokenCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allWrappedTokens\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allWrappedTokensLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"core\",\"outputs\":[{\"internalType\":\"contractICore\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"originalToken\",\"type\":\"address\"}],\"name\":\"createToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"wrappedToken\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"getWrappedToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"parameter\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"coreAddress\",\"type\":\"address\"}],\"name\":\"setCore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// FewFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use FewFactoryMetaData.ABI instead.
var FewFactoryABI = FewFactoryMetaData.ABI

// FewFactory is an auto generated Go binding around an Ethereum contract.
type FewFactory struct {
	FewFactoryCaller     // Read-only binding to the contract
	FewFactoryTransactor // Write-only binding to the contract
	FewFactoryFilterer   // Log filterer for contract events
}

// FewFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type FewFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FewFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FewFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FewFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FewFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FewFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FewFactorySession struct {
	Contract     *FewFactory       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FewFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FewFactoryCallerSession struct {
	Contract *FewFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// FewFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FewFactoryTransactorSession struct {
	Contract     *FewFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// FewFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type FewFactoryRaw struct {
	Contract *FewFactory // Generic contract binding to access the raw methods on
}

// FewFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FewFactoryCallerRaw struct {
	Contract *FewFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// FewFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FewFactoryTransactorRaw struct {
	Contract *FewFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFewFactory creates a new instance of FewFactory, bound to a specific deployed contract.
func NewFewFactory(address common.Address, backend bind.ContractBackend) (*FewFactory, error) {
	contract, err := bindFewFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FewFactory{FewFactoryCaller: FewFactoryCaller{contract: contract}, FewFactoryTransactor: FewFactoryTransactor{contract: contract}, FewFactoryFilterer: FewFactoryFilterer{contract: contract}}, nil
}

// NewFewFactoryCaller creates a new read-only instance of FewFactory, bound to a specific deployed contract.
func NewFewFactoryCaller(address common.Address, caller bind.ContractCaller) (*FewFactoryCaller, error) {
	contract, err := bindFewFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FewFactoryCaller{contract: contract}, nil
}

// NewFewFactoryTransactor creates a new write-only instance of FewFactory, bound to a specific deployed contract.
func NewFewFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*FewFactoryTransactor, error) {
	contract, err := bindFewFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FewFactoryTransactor{contract: contract}, nil
}

// NewFewFactoryFilterer creates a new log filterer instance of FewFactory, bound to a specific deployed contract.
func NewFewFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*FewFactoryFilterer, error) {
	contract, err := bindFewFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FewFactoryFilterer{contract: contract}, nil
}

// bindFewFactory binds a generic wrapper to an already deployed contract.
func bindFewFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FewFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FewFactory *FewFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FewFactory.Contract.FewFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FewFactory *FewFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FewFactory.Contract.FewFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FewFactory *FewFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FewFactory.Contract.FewFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FewFactory *FewFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FewFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FewFactory *FewFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FewFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FewFactory *FewFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FewFactory.Contract.contract.Transact(opts, method, params...)
}

// AllWrappedTokens is a free data retrieval call binding the contract method 0x67bab128.
//
// Solidity: function allWrappedTokens(uint256 ) view returns(address)
func (_FewFactory *FewFactoryCaller) AllWrappedTokens(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _FewFactory.contract.Call(opts, &out, "allWrappedTokens", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllWrappedTokens is a free data retrieval call binding the contract method 0x67bab128.
//
// Solidity: function allWrappedTokens(uint256 ) view returns(address)
func (_FewFactory *FewFactorySession) AllWrappedTokens(arg0 *big.Int) (common.Address, error) {
	return _FewFactory.Contract.AllWrappedTokens(&_FewFactory.CallOpts, arg0)
}

// AllWrappedTokens is a free data retrieval call binding the contract method 0x67bab128.
//
// Solidity: function allWrappedTokens(uint256 ) view returns(address)
func (_FewFactory *FewFactoryCallerSession) AllWrappedTokens(arg0 *big.Int) (common.Address, error) {
	return _FewFactory.Contract.AllWrappedTokens(&_FewFactory.CallOpts, arg0)
}

// AllWrappedTokensLength is a free data retrieval call binding the contract method 0xddbfe243.
//
// Solidity: function allWrappedTokensLength() view returns(uint256)
func (_FewFactory *FewFactoryCaller) AllWrappedTokensLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FewFactory.contract.Call(opts, &out, "allWrappedTokensLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllWrappedTokensLength is a free data retrieval call binding the contract method 0xddbfe243.
//
// Solidity: function allWrappedTokensLength() view returns(uint256)
func (_FewFactory *FewFactorySession) AllWrappedTokensLength() (*big.Int, error) {
	return _FewFactory.Contract.AllWrappedTokensLength(&_FewFactory.CallOpts)
}

// AllWrappedTokensLength is a free data retrieval call binding the contract method 0xddbfe243.
//
// Solidity: function allWrappedTokensLength() view returns(uint256)
func (_FewFactory *FewFactoryCallerSession) AllWrappedTokensLength() (*big.Int, error) {
	return _FewFactory.Contract.AllWrappedTokensLength(&_FewFactory.CallOpts)
}

// Core is a free data retrieval call binding the contract method 0xf2f4eb26.
//
// Solidity: function core() view returns(address)
func (_FewFactory *FewFactoryCaller) Core(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FewFactory.contract.Call(opts, &out, "core")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Core is a free data retrieval call binding the contract method 0xf2f4eb26.
//
// Solidity: function core() view returns(address)
func (_FewFactory *FewFactorySession) Core() (common.Address, error) {
	return _FewFactory.Contract.Core(&_FewFactory.CallOpts)
}

// Core is a free data retrieval call binding the contract method 0xf2f4eb26.
//
// Solidity: function core() view returns(address)
func (_FewFactory *FewFactoryCallerSession) Core() (common.Address, error) {
	return _FewFactory.Contract.Core(&_FewFactory.CallOpts)
}

// GetWrappedToken is a free data retrieval call binding the contract method 0xa7dc2d78.
//
// Solidity: function getWrappedToken(address ) view returns(address)
func (_FewFactory *FewFactoryCaller) GetWrappedToken(opts *bind.CallOpts, arg0 common.Address) (common.Address, error) {
	var out []interface{}
	err := _FewFactory.contract.Call(opts, &out, "getWrappedToken", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetWrappedToken is a free data retrieval call binding the contract method 0xa7dc2d78.
//
// Solidity: function getWrappedToken(address ) view returns(address)
func (_FewFactory *FewFactorySession) GetWrappedToken(arg0 common.Address) (common.Address, error) {
	return _FewFactory.Contract.GetWrappedToken(&_FewFactory.CallOpts, arg0)
}

// GetWrappedToken is a free data retrieval call binding the contract method 0xa7dc2d78.
//
// Solidity: function getWrappedToken(address ) view returns(address)
func (_FewFactory *FewFactoryCallerSession) GetWrappedToken(arg0 common.Address) (common.Address, error) {
	return _FewFactory.Contract.GetWrappedToken(&_FewFactory.CallOpts, arg0)
}

// Parameter is a free data retrieval call binding the contract method 0xad4d4e29.
//
// Solidity: function parameter() view returns(address)
func (_FewFactory *FewFactoryCaller) Parameter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FewFactory.contract.Call(opts, &out, "parameter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Parameter is a free data retrieval call binding the contract method 0xad4d4e29.
//
// Solidity: function parameter() view returns(address)
func (_FewFactory *FewFactorySession) Parameter() (common.Address, error) {
	return _FewFactory.Contract.Parameter(&_FewFactory.CallOpts)
}

// Parameter is a free data retrieval call binding the contract method 0xad4d4e29.
//
// Solidity: function parameter() view returns(address)
func (_FewFactory *FewFactoryCallerSession) Parameter() (common.Address, error) {
	return _FewFactory.Contract.Parameter(&_FewFactory.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_FewFactory *FewFactoryCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _FewFactory.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_FewFactory *FewFactorySession) Paused() (bool, error) {
	return _FewFactory.Contract.Paused(&_FewFactory.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_FewFactory *FewFactoryCallerSession) Paused() (bool, error) {
	return _FewFactory.Contract.Paused(&_FewFactory.CallOpts)
}

// CreateToken is a paid mutator transaction binding the contract method 0xc21ab7f9.
//
// Solidity: function createToken(address originalToken) returns(address wrappedToken)
func (_FewFactory *FewFactoryTransactor) CreateToken(opts *bind.TransactOpts, originalToken common.Address) (*types.Transaction, error) {
	return _FewFactory.contract.Transact(opts, "createToken", originalToken)
}

// CreateToken is a paid mutator transaction binding the contract method 0xc21ab7f9.
//
// Solidity: function createToken(address originalToken) returns(address wrappedToken)
func (_FewFactory *FewFactorySession) CreateToken(originalToken common.Address) (*types.Transaction, error) {
	return _FewFactory.Contract.CreateToken(&_FewFactory.TransactOpts, originalToken)
}

// CreateToken is a paid mutator transaction binding the contract method 0xc21ab7f9.
//
// Solidity: function createToken(address originalToken) returns(address wrappedToken)
func (_FewFactory *FewFactoryTransactorSession) CreateToken(originalToken common.Address) (*types.Transaction, error) {
	return _FewFactory.Contract.CreateToken(&_FewFactory.TransactOpts, originalToken)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_FewFactory *FewFactoryTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FewFactory.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_FewFactory *FewFactorySession) Pause() (*types.Transaction, error) {
	return _FewFactory.Contract.Pause(&_FewFactory.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_FewFactory *FewFactoryTransactorSession) Pause() (*types.Transaction, error) {
	return _FewFactory.Contract.Pause(&_FewFactory.TransactOpts)
}

// SetCore is a paid mutator transaction binding the contract method 0x80009630.
//
// Solidity: function setCore(address coreAddress) returns()
func (_FewFactory *FewFactoryTransactor) SetCore(opts *bind.TransactOpts, coreAddress common.Address) (*types.Transaction, error) {
	return _FewFactory.contract.Transact(opts, "setCore", coreAddress)
}

// SetCore is a paid mutator transaction binding the contract method 0x80009630.
//
// Solidity: function setCore(address coreAddress) returns()
func (_FewFactory *FewFactorySession) SetCore(coreAddress common.Address) (*types.Transaction, error) {
	return _FewFactory.Contract.SetCore(&_FewFactory.TransactOpts, coreAddress)
}

// SetCore is a paid mutator transaction binding the contract method 0x80009630.
//
// Solidity: function setCore(address coreAddress) returns()
func (_FewFactory *FewFactoryTransactorSession) SetCore(coreAddress common.Address) (*types.Transaction, error) {
	return _FewFactory.Contract.SetCore(&_FewFactory.TransactOpts, coreAddress)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_FewFactory *FewFactoryTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FewFactory.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_FewFactory *FewFactorySession) Unpause() (*types.Transaction, error) {
	return _FewFactory.Contract.Unpause(&_FewFactory.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_FewFactory *FewFactoryTransactorSession) Unpause() (*types.Transaction, error) {
	return _FewFactory.Contract.Unpause(&_FewFactory.TransactOpts)
}

// FewFactoryCoreUpdateIterator is returned from FilterCoreUpdate and is used to iterate over the raw logs and unpacked data for CoreUpdate events raised by the FewFactory contract.
type FewFactoryCoreUpdateIterator struct {
	Event *FewFactoryCoreUpdate // Event containing the contract specifics and raw log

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
func (it *FewFactoryCoreUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FewFactoryCoreUpdate)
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
		it.Event = new(FewFactoryCoreUpdate)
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
func (it *FewFactoryCoreUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FewFactoryCoreUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FewFactoryCoreUpdate represents a CoreUpdate event raised by the FewFactory contract.
type FewFactoryCoreUpdate struct {
	Core common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterCoreUpdate is a free log retrieval operation binding the contract event 0xad9400e618eb1344fde53db22397a1b82c765527ecbba3a5c86bcac15090828b.
//
// Solidity: event CoreUpdate(address indexed _core)
func (_FewFactory *FewFactoryFilterer) FilterCoreUpdate(opts *bind.FilterOpts, _core []common.Address) (*FewFactoryCoreUpdateIterator, error) {

	var _coreRule []interface{}
	for _, _coreItem := range _core {
		_coreRule = append(_coreRule, _coreItem)
	}

	logs, sub, err := _FewFactory.contract.FilterLogs(opts, "CoreUpdate", _coreRule)
	if err != nil {
		return nil, err
	}
	return &FewFactoryCoreUpdateIterator{contract: _FewFactory.contract, event: "CoreUpdate", logs: logs, sub: sub}, nil
}

// WatchCoreUpdate is a free log subscription operation binding the contract event 0xad9400e618eb1344fde53db22397a1b82c765527ecbba3a5c86bcac15090828b.
//
// Solidity: event CoreUpdate(address indexed _core)
func (_FewFactory *FewFactoryFilterer) WatchCoreUpdate(opts *bind.WatchOpts, sink chan<- *FewFactoryCoreUpdate, _core []common.Address) (event.Subscription, error) {

	var _coreRule []interface{}
	for _, _coreItem := range _core {
		_coreRule = append(_coreRule, _coreItem)
	}

	logs, sub, err := _FewFactory.contract.WatchLogs(opts, "CoreUpdate", _coreRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FewFactoryCoreUpdate)
				if err := _FewFactory.contract.UnpackLog(event, "CoreUpdate", log); err != nil {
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

// ParseCoreUpdate is a log parse operation binding the contract event 0xad9400e618eb1344fde53db22397a1b82c765527ecbba3a5c86bcac15090828b.
//
// Solidity: event CoreUpdate(address indexed _core)
func (_FewFactory *FewFactoryFilterer) ParseCoreUpdate(log types.Log) (*FewFactoryCoreUpdate, error) {
	event := new(FewFactoryCoreUpdate)
	if err := _FewFactory.contract.UnpackLog(event, "CoreUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FewFactoryPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the FewFactory contract.
type FewFactoryPausedIterator struct {
	Event *FewFactoryPaused // Event containing the contract specifics and raw log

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
func (it *FewFactoryPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FewFactoryPaused)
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
		it.Event = new(FewFactoryPaused)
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
func (it *FewFactoryPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FewFactoryPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FewFactoryPaused represents a Paused event raised by the FewFactory contract.
type FewFactoryPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_FewFactory *FewFactoryFilterer) FilterPaused(opts *bind.FilterOpts) (*FewFactoryPausedIterator, error) {

	logs, sub, err := _FewFactory.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &FewFactoryPausedIterator{contract: _FewFactory.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_FewFactory *FewFactoryFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *FewFactoryPaused) (event.Subscription, error) {

	logs, sub, err := _FewFactory.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FewFactoryPaused)
				if err := _FewFactory.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_FewFactory *FewFactoryFilterer) ParsePaused(log types.Log) (*FewFactoryPaused, error) {
	event := new(FewFactoryPaused)
	if err := _FewFactory.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FewFactoryUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the FewFactory contract.
type FewFactoryUnpausedIterator struct {
	Event *FewFactoryUnpaused // Event containing the contract specifics and raw log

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
func (it *FewFactoryUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FewFactoryUnpaused)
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
		it.Event = new(FewFactoryUnpaused)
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
func (it *FewFactoryUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FewFactoryUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FewFactoryUnpaused represents a Unpaused event raised by the FewFactory contract.
type FewFactoryUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_FewFactory *FewFactoryFilterer) FilterUnpaused(opts *bind.FilterOpts) (*FewFactoryUnpausedIterator, error) {

	logs, sub, err := _FewFactory.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &FewFactoryUnpausedIterator{contract: _FewFactory.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_FewFactory *FewFactoryFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *FewFactoryUnpaused) (event.Subscription, error) {

	logs, sub, err := _FewFactory.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FewFactoryUnpaused)
				if err := _FewFactory.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_FewFactory *FewFactoryFilterer) ParseUnpaused(log types.Log) (*FewFactoryUnpaused, error) {
	event := new(FewFactoryUnpaused)
	if err := _FewFactory.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FewFactoryWrappedTokenCreatedIterator is returned from FilterWrappedTokenCreated and is used to iterate over the raw logs and unpacked data for WrappedTokenCreated events raised by the FewFactory contract.
type FewFactoryWrappedTokenCreatedIterator struct {
	Event *FewFactoryWrappedTokenCreated // Event containing the contract specifics and raw log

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
func (it *FewFactoryWrappedTokenCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FewFactoryWrappedTokenCreated)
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
		it.Event = new(FewFactoryWrappedTokenCreated)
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
func (it *FewFactoryWrappedTokenCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FewFactoryWrappedTokenCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FewFactoryWrappedTokenCreated represents a WrappedTokenCreated event raised by the FewFactory contract.
type FewFactoryWrappedTokenCreated struct {
	OriginalToken common.Address
	WrappedToken  common.Address
	Arg2          *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterWrappedTokenCreated is a free log retrieval operation binding the contract event 0x940398321949af993516f7d144a2b9f43100b1de59365ba376e2b458d840c091.
//
// Solidity: event WrappedTokenCreated(address indexed originalToken, address wrappedToken, uint256 arg2)
func (_FewFactory *FewFactoryFilterer) FilterWrappedTokenCreated(opts *bind.FilterOpts, originalToken []common.Address) (*FewFactoryWrappedTokenCreatedIterator, error) {

	var originalTokenRule []interface{}
	for _, originalTokenItem := range originalToken {
		originalTokenRule = append(originalTokenRule, originalTokenItem)
	}

	logs, sub, err := _FewFactory.contract.FilterLogs(opts, "WrappedTokenCreated", originalTokenRule)
	if err != nil {
		return nil, err
	}
	return &FewFactoryWrappedTokenCreatedIterator{contract: _FewFactory.contract, event: "WrappedTokenCreated", logs: logs, sub: sub}, nil
}

// WatchWrappedTokenCreated is a free log subscription operation binding the contract event 0x940398321949af993516f7d144a2b9f43100b1de59365ba376e2b458d840c091.
//
// Solidity: event WrappedTokenCreated(address indexed originalToken, address wrappedToken, uint256 arg2)
func (_FewFactory *FewFactoryFilterer) WatchWrappedTokenCreated(opts *bind.WatchOpts, sink chan<- *FewFactoryWrappedTokenCreated, originalToken []common.Address) (event.Subscription, error) {

	var originalTokenRule []interface{}
	for _, originalTokenItem := range originalToken {
		originalTokenRule = append(originalTokenRule, originalTokenItem)
	}

	logs, sub, err := _FewFactory.contract.WatchLogs(opts, "WrappedTokenCreated", originalTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FewFactoryWrappedTokenCreated)
				if err := _FewFactory.contract.UnpackLog(event, "WrappedTokenCreated", log); err != nil {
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

// ParseWrappedTokenCreated is a log parse operation binding the contract event 0x940398321949af993516f7d144a2b9f43100b1de59365ba376e2b458d840c091.
//
// Solidity: event WrappedTokenCreated(address indexed originalToken, address wrappedToken, uint256 arg2)
func (_FewFactory *FewFactoryFilterer) ParseWrappedTokenCreated(log types.Log) (*FewFactoryWrappedTokenCreated, error) {
	event := new(FewFactoryWrappedTokenCreated)
	if err := _FewFactory.contract.UnpackLog(event, "WrappedTokenCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
