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

// FewWrapperMetaData contains all meta data concerning the FewWrapper contract.
var FewWrapperMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Unwrap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Wrap\",\"type\":\"event\"}]",
}

// FewWrapperABI is the input ABI used to generate the binding from.
// Deprecated: Use FewWrapperMetaData.ABI instead.
var FewWrapperABI = FewWrapperMetaData.ABI

// FewWrapper is an auto generated Go binding around an Ethereum contract.
type FewWrapper struct {
	FewWrapperCaller     // Read-only binding to the contract
	FewWrapperTransactor // Write-only binding to the contract
	FewWrapperFilterer   // Log filterer for contract events
}

// FewWrapperCaller is an auto generated read-only Go binding around an Ethereum contract.
type FewWrapperCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FewWrapperTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FewWrapperTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FewWrapperFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FewWrapperFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FewWrapperSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FewWrapperSession struct {
	Contract     *FewWrapper       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FewWrapperCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FewWrapperCallerSession struct {
	Contract *FewWrapperCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// FewWrapperTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FewWrapperTransactorSession struct {
	Contract     *FewWrapperTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// FewWrapperRaw is an auto generated low-level Go binding around an Ethereum contract.
type FewWrapperRaw struct {
	Contract *FewWrapper // Generic contract binding to access the raw methods on
}

// FewWrapperCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FewWrapperCallerRaw struct {
	Contract *FewWrapperCaller // Generic read-only contract binding to access the raw methods on
}

// FewWrapperTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FewWrapperTransactorRaw struct {
	Contract *FewWrapperTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFewWrapper creates a new instance of FewWrapper, bound to a specific deployed contract.
func NewFewWrapper(address common.Address, backend bind.ContractBackend) (*FewWrapper, error) {
	contract, err := bindFewWrapper(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FewWrapper{FewWrapperCaller: FewWrapperCaller{contract: contract}, FewWrapperTransactor: FewWrapperTransactor{contract: contract}, FewWrapperFilterer: FewWrapperFilterer{contract: contract}}, nil
}

// NewFewWrapperCaller creates a new read-only instance of FewWrapper, bound to a specific deployed contract.
func NewFewWrapperCaller(address common.Address, caller bind.ContractCaller) (*FewWrapperCaller, error) {
	contract, err := bindFewWrapper(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FewWrapperCaller{contract: contract}, nil
}

// NewFewWrapperTransactor creates a new write-only instance of FewWrapper, bound to a specific deployed contract.
func NewFewWrapperTransactor(address common.Address, transactor bind.ContractTransactor) (*FewWrapperTransactor, error) {
	contract, err := bindFewWrapper(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FewWrapperTransactor{contract: contract}, nil
}

// NewFewWrapperFilterer creates a new log filterer instance of FewWrapper, bound to a specific deployed contract.
func NewFewWrapperFilterer(address common.Address, filterer bind.ContractFilterer) (*FewWrapperFilterer, error) {
	contract, err := bindFewWrapper(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FewWrapperFilterer{contract: contract}, nil
}

// bindFewWrapper binds a generic wrapper to an already deployed contract.
func bindFewWrapper(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FewWrapperMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FewWrapper *FewWrapperRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FewWrapper.Contract.FewWrapperCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FewWrapper *FewWrapperRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FewWrapper.Contract.FewWrapperTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FewWrapper *FewWrapperRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FewWrapper.Contract.FewWrapperTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FewWrapper *FewWrapperCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FewWrapper.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FewWrapper *FewWrapperTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FewWrapper.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FewWrapper *FewWrapperTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FewWrapper.Contract.contract.Transact(opts, method, params...)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_FewWrapper *FewWrapperCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FewWrapper.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_FewWrapper *FewWrapperSession) Token() (common.Address, error) {
	return _FewWrapper.Contract.Token(&_FewWrapper.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_FewWrapper *FewWrapperCallerSession) Token() (common.Address, error) {
	return _FewWrapper.Contract.Token(&_FewWrapper.CallOpts)
}

// FewWrapperUnwrapIterator is returned from FilterUnwrap and is used to iterate over the raw logs and unpacked data for Unwrap events raised by the FewWrapper contract.
type FewWrapperUnwrapIterator struct {
	Event *FewWrapperUnwrap // Event containing the contract specifics and raw log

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
func (it *FewWrapperUnwrapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FewWrapperUnwrap)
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
		it.Event = new(FewWrapperUnwrap)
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
func (it *FewWrapperUnwrapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FewWrapperUnwrapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FewWrapperUnwrap represents a Unwrap event raised by the FewWrapper contract.
type FewWrapperUnwrap struct {
	Sender common.Address
	Amount *big.Int
	To     common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterUnwrap is a free log retrieval operation binding the contract event 0x12d6424519838e57637c6db9df31af32d7926ff0a53dd37007c191d0fe302818.
//
// Solidity: event Unwrap(address indexed sender, uint256 amount, address indexed to)
func (_FewWrapper *FewWrapperFilterer) FilterUnwrap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*FewWrapperUnwrapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _FewWrapper.contract.FilterLogs(opts, "Unwrap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &FewWrapperUnwrapIterator{contract: _FewWrapper.contract, event: "Unwrap", logs: logs, sub: sub}, nil
}

// WatchUnwrap is a free log subscription operation binding the contract event 0x12d6424519838e57637c6db9df31af32d7926ff0a53dd37007c191d0fe302818.
//
// Solidity: event Unwrap(address indexed sender, uint256 amount, address indexed to)
func (_FewWrapper *FewWrapperFilterer) WatchUnwrap(opts *bind.WatchOpts, sink chan<- *FewWrapperUnwrap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _FewWrapper.contract.WatchLogs(opts, "Unwrap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FewWrapperUnwrap)
				if err := _FewWrapper.contract.UnpackLog(event, "Unwrap", log); err != nil {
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

// ParseUnwrap is a log parse operation binding the contract event 0x12d6424519838e57637c6db9df31af32d7926ff0a53dd37007c191d0fe302818.
//
// Solidity: event Unwrap(address indexed sender, uint256 amount, address indexed to)
func (_FewWrapper *FewWrapperFilterer) ParseUnwrap(log types.Log) (*FewWrapperUnwrap, error) {
	event := new(FewWrapperUnwrap)
	if err := _FewWrapper.contract.UnpackLog(event, "Unwrap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FewWrapperWrapIterator is returned from FilterWrap and is used to iterate over the raw logs and unpacked data for Wrap events raised by the FewWrapper contract.
type FewWrapperWrapIterator struct {
	Event *FewWrapperWrap // Event containing the contract specifics and raw log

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
func (it *FewWrapperWrapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FewWrapperWrap)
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
		it.Event = new(FewWrapperWrap)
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
func (it *FewWrapperWrapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FewWrapperWrapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FewWrapperWrap represents a Wrap event raised by the FewWrapper contract.
type FewWrapperWrap struct {
	Sender common.Address
	Amount *big.Int
	To     common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWrap is a free log retrieval operation binding the contract event 0xeb5580a0908e96b78bdcb1a3c5638793b491a6073c3ff56061a069cb20581773.
//
// Solidity: event Wrap(address indexed sender, uint256 amount, address indexed to)
func (_FewWrapper *FewWrapperFilterer) FilterWrap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*FewWrapperWrapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _FewWrapper.contract.FilterLogs(opts, "Wrap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &FewWrapperWrapIterator{contract: _FewWrapper.contract, event: "Wrap", logs: logs, sub: sub}, nil
}

// WatchWrap is a free log subscription operation binding the contract event 0xeb5580a0908e96b78bdcb1a3c5638793b491a6073c3ff56061a069cb20581773.
//
// Solidity: event Wrap(address indexed sender, uint256 amount, address indexed to)
func (_FewWrapper *FewWrapperFilterer) WatchWrap(opts *bind.WatchOpts, sink chan<- *FewWrapperWrap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _FewWrapper.contract.WatchLogs(opts, "Wrap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FewWrapperWrap)
				if err := _FewWrapper.contract.UnpackLog(event, "Wrap", log); err != nil {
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

// ParseWrap is a log parse operation binding the contract event 0xeb5580a0908e96b78bdcb1a3c5638793b491a6073c3ff56061a069cb20581773.
//
// Solidity: event Wrap(address indexed sender, uint256 amount, address indexed to)
func (_FewWrapper *FewWrapperFilterer) ParseWrap(log types.Log) (*FewWrapperWrap, error) {
	event := new(FewWrapperWrap)
	if err := _FewWrapper.contract.UnpackLog(event, "Wrap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
