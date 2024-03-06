// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package solidly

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

// FeePoolMetaData contains all meta data concerning the FeePool contract.
var FeePoolMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"}],\"name\":\"Sync\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFee\",\"type\":\"uint256\"}],\"name\":\"SetFee\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// FeePoolABI is the input ABI used to generate the binding from.
// Deprecated: Use FeePoolMetaData.ABI instead.
var FeePoolABI = FeePoolMetaData.ABI

// FeePool is an auto generated Go binding around an Ethereum contract.
type FeePool struct {
	FeePoolCaller     // Read-only binding to the contract
	FeePoolTransactor // Write-only binding to the contract
	FeePoolFilterer   // Log filterer for contract events
}

// FeePoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type FeePoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeePoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FeePoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeePoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FeePoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeePoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FeePoolSession struct {
	Contract     *FeePool          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FeePoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FeePoolCallerSession struct {
	Contract *FeePoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// FeePoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FeePoolTransactorSession struct {
	Contract     *FeePoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// FeePoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type FeePoolRaw struct {
	Contract *FeePool // Generic contract binding to access the raw methods on
}

// FeePoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FeePoolCallerRaw struct {
	Contract *FeePoolCaller // Generic read-only contract binding to access the raw methods on
}

// FeePoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FeePoolTransactorRaw struct {
	Contract *FeePoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFeePool creates a new instance of FeePool, bound to a specific deployed contract.
func NewFeePool(address common.Address, backend bind.ContractBackend) (*FeePool, error) {
	contract, err := bindFeePool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FeePool{FeePoolCaller: FeePoolCaller{contract: contract}, FeePoolTransactor: FeePoolTransactor{contract: contract}, FeePoolFilterer: FeePoolFilterer{contract: contract}}, nil
}

// NewFeePoolCaller creates a new read-only instance of FeePool, bound to a specific deployed contract.
func NewFeePoolCaller(address common.Address, caller bind.ContractCaller) (*FeePoolCaller, error) {
	contract, err := bindFeePool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FeePoolCaller{contract: contract}, nil
}

// NewFeePoolTransactor creates a new write-only instance of FeePool, bound to a specific deployed contract.
func NewFeePoolTransactor(address common.Address, transactor bind.ContractTransactor) (*FeePoolTransactor, error) {
	contract, err := bindFeePool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FeePoolTransactor{contract: contract}, nil
}

// NewFeePoolFilterer creates a new log filterer instance of FeePool, bound to a specific deployed contract.
func NewFeePoolFilterer(address common.Address, filterer bind.ContractFilterer) (*FeePoolFilterer, error) {
	contract, err := bindFeePool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FeePoolFilterer{contract: contract}, nil
}

// bindFeePool binds a generic wrapper to an already deployed contract.
func bindFeePool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FeePoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeePool *FeePoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeePool.Contract.FeePoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeePool *FeePoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeePool.Contract.FeePoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeePool *FeePoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeePool.Contract.FeePoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeePool *FeePoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeePool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeePool *FeePoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeePool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeePool *FeePoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeePool.Contract.contract.Transact(opts, method, params...)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_FeePool *FeePoolCaller) Fee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "fee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_FeePool *FeePoolSession) Fee() (*big.Int, error) {
	return _FeePool.Contract.Fee(&_FeePool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint256)
func (_FeePool *FeePoolCallerSession) Fee() (*big.Int, error) {
	return _FeePool.Contract.Fee(&_FeePool.CallOpts)
}

// FeeRatio is a free data retrieval call binding the contract method 0x41744dd4.
//
// Solidity: function feeRatio() view returns(uint256)
func (_FeePool *FeePoolCaller) FeeRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeePool.contract.Call(opts, &out, "feeRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeRatio is a free data retrieval call binding the contract method 0x41744dd4.
//
// Solidity: function feeRatio() view returns(uint256)
func (_FeePool *FeePoolSession) FeeRatio() (*big.Int, error) {
	return _FeePool.Contract.FeeRatio(&_FeePool.CallOpts)
}

// FeeRatio is a free data retrieval call binding the contract method 0x41744dd4.
//
// Solidity: function feeRatio() view returns(uint256)
func (_FeePool *FeePoolCallerSession) FeeRatio() (*big.Int, error) {
	return _FeePool.Contract.FeeRatio(&_FeePool.CallOpts)
}

// FeePoolSetFeeIterator is returned from FilterSetFee and is used to iterate over the raw logs and unpacked data for SetFee events raised by the FeePool contract.
type FeePoolSetFeeIterator struct {
	Event *FeePoolSetFee // Event containing the contract specifics and raw log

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
func (it *FeePoolSetFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeePoolSetFee)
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
		it.Event = new(FeePoolSetFee)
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
func (it *FeePoolSetFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeePoolSetFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeePoolSetFee represents a SetFee event raised by the FeePool contract.
type FeePoolSetFee struct {
	NewFee *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSetFee is a free log retrieval operation binding the contract event 0x00172ddfc5ae88d08b3de01a5a187667c37a5a53989e8c175055cb6c993792a7.
//
// Solidity: event SetFee(uint256 newFee)
func (_FeePool *FeePoolFilterer) FilterSetFee(opts *bind.FilterOpts) (*FeePoolSetFeeIterator, error) {

	logs, sub, err := _FeePool.contract.FilterLogs(opts, "SetFee")
	if err != nil {
		return nil, err
	}
	return &FeePoolSetFeeIterator{contract: _FeePool.contract, event: "SetFee", logs: logs, sub: sub}, nil
}

// WatchSetFee is a free log subscription operation binding the contract event 0x00172ddfc5ae88d08b3de01a5a187667c37a5a53989e8c175055cb6c993792a7.
//
// Solidity: event SetFee(uint256 newFee)
func (_FeePool *FeePoolFilterer) WatchSetFee(opts *bind.WatchOpts, sink chan<- *FeePoolSetFee) (event.Subscription, error) {

	logs, sub, err := _FeePool.contract.WatchLogs(opts, "SetFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeePoolSetFee)
				if err := _FeePool.contract.UnpackLog(event, "SetFee", log); err != nil {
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

// ParseSetFee is a log parse operation binding the contract event 0x00172ddfc5ae88d08b3de01a5a187667c37a5a53989e8c175055cb6c993792a7.
//
// Solidity: event SetFee(uint256 newFee)
func (_FeePool *FeePoolFilterer) ParseSetFee(log types.Log) (*FeePoolSetFee, error) {
	event := new(FeePoolSetFee)
	if err := _FeePool.contract.UnpackLog(event, "SetFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FeePoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the FeePool contract.
type FeePoolSyncIterator struct {
	Event *FeePoolSync // Event containing the contract specifics and raw log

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
func (it *FeePoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeePoolSync)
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
		it.Event = new(FeePoolSync)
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
func (it *FeePoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeePoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeePoolSync represents a Sync event raised by the FeePool contract.
type FeePoolSync struct {
	Reserve0 *big.Int
	Reserve1 *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_FeePool *FeePoolFilterer) FilterSync(opts *bind.FilterOpts) (*FeePoolSyncIterator, error) {

	logs, sub, err := _FeePool.contract.FilterLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return &FeePoolSyncIterator{contract: _FeePool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_FeePool *FeePoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *FeePoolSync) (event.Subscription, error) {

	logs, sub, err := _FeePool.contract.WatchLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeePoolSync)
				if err := _FeePool.contract.UnpackLog(event, "Sync", log); err != nil {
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

// ParseSync is a log parse operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve0, uint256 reserve1)
func (_FeePool *FeePoolFilterer) ParseSync(log types.Log) (*FeePoolSync, error) {
	event := new(FeePoolSync)
	if err := _FeePool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
