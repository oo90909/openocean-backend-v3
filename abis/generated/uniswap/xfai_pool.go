// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package uniswap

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

// XFaiPoolMetaData contains all meta data concerning the XFaiPool contract.
var XFaiPoolMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"weight\",\"type\":\"uint256\"}],\"name\":\"Sync\",\"type\":\"event\"},{\"constant\":true,\"inputs\":[],\"name\":\"getStates\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"reserve\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"weight\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// XFaiPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use XFaiPoolMetaData.ABI instead.
var XFaiPoolABI = XFaiPoolMetaData.ABI

// XFaiPool is an auto generated Go binding around an Ethereum contract.
type XFaiPool struct {
	XFaiPoolCaller     // Read-only binding to the contract
	XFaiPoolTransactor // Write-only binding to the contract
	XFaiPoolFilterer   // Log filterer for contract events
}

// XFaiPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type XFaiPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type XFaiPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type XFaiPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type XFaiPoolSession struct {
	Contract     *XFaiPool         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// XFaiPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type XFaiPoolCallerSession struct {
	Contract *XFaiPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// XFaiPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type XFaiPoolTransactorSession struct {
	Contract     *XFaiPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// XFaiPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type XFaiPoolRaw struct {
	Contract *XFaiPool // Generic contract binding to access the raw methods on
}

// XFaiPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type XFaiPoolCallerRaw struct {
	Contract *XFaiPoolCaller // Generic read-only contract binding to access the raw methods on
}

// XFaiPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type XFaiPoolTransactorRaw struct {
	Contract *XFaiPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewXFaiPool creates a new instance of XFaiPool, bound to a specific deployed contract.
func NewXFaiPool(address common.Address, backend bind.ContractBackend) (*XFaiPool, error) {
	contract, err := bindXFaiPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &XFaiPool{XFaiPoolCaller: XFaiPoolCaller{contract: contract}, XFaiPoolTransactor: XFaiPoolTransactor{contract: contract}, XFaiPoolFilterer: XFaiPoolFilterer{contract: contract}}, nil
}

// NewXFaiPoolCaller creates a new read-only instance of XFaiPool, bound to a specific deployed contract.
func NewXFaiPoolCaller(address common.Address, caller bind.ContractCaller) (*XFaiPoolCaller, error) {
	contract, err := bindXFaiPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &XFaiPoolCaller{contract: contract}, nil
}

// NewXFaiPoolTransactor creates a new write-only instance of XFaiPool, bound to a specific deployed contract.
func NewXFaiPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*XFaiPoolTransactor, error) {
	contract, err := bindXFaiPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &XFaiPoolTransactor{contract: contract}, nil
}

// NewXFaiPoolFilterer creates a new log filterer instance of XFaiPool, bound to a specific deployed contract.
func NewXFaiPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*XFaiPoolFilterer, error) {
	contract, err := bindXFaiPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &XFaiPoolFilterer{contract: contract}, nil
}

// bindXFaiPool binds a generic wrapper to an already deployed contract.
func bindXFaiPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := XFaiPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_XFaiPool *XFaiPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _XFaiPool.Contract.XFaiPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_XFaiPool *XFaiPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XFaiPool.Contract.XFaiPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_XFaiPool *XFaiPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _XFaiPool.Contract.XFaiPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_XFaiPool *XFaiPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _XFaiPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_XFaiPool *XFaiPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XFaiPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_XFaiPool *XFaiPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _XFaiPool.Contract.contract.Transact(opts, method, params...)
}

// GetStates is a free data retrieval call binding the contract method 0xd8ab8274.
//
// Solidity: function getStates() view returns(uint256 reserve, uint256 weight)
func (_XFaiPool *XFaiPoolCaller) GetStates(opts *bind.CallOpts) (struct {
	Reserve *big.Int
	Weight  *big.Int
}, error) {
	var out []interface{}
	err := _XFaiPool.contract.Call(opts, &out, "getStates")

	outstruct := new(struct {
		Reserve *big.Int
		Weight  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Reserve = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Weight = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetStates is a free data retrieval call binding the contract method 0xd8ab8274.
//
// Solidity: function getStates() view returns(uint256 reserve, uint256 weight)
func (_XFaiPool *XFaiPoolSession) GetStates() (struct {
	Reserve *big.Int
	Weight  *big.Int
}, error) {
	return _XFaiPool.Contract.GetStates(&_XFaiPool.CallOpts)
}

// GetStates is a free data retrieval call binding the contract method 0xd8ab8274.
//
// Solidity: function getStates() view returns(uint256 reserve, uint256 weight)
func (_XFaiPool *XFaiPoolCallerSession) GetStates() (struct {
	Reserve *big.Int
	Weight  *big.Int
}, error) {
	return _XFaiPool.Contract.GetStates(&_XFaiPool.CallOpts)
}

// XFaiPoolSyncIterator is returned from FilterSync and is used to iterate over the raw logs and unpacked data for Sync events raised by the XFaiPool contract.
type XFaiPoolSyncIterator struct {
	Event *XFaiPoolSync // Event containing the contract specifics and raw log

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
func (it *XFaiPoolSyncIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiPoolSync)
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
		it.Event = new(XFaiPoolSync)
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
func (it *XFaiPoolSyncIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiPoolSyncIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiPoolSync represents a Sync event raised by the XFaiPool contract.
type XFaiPoolSync struct {
	Reserve *big.Int
	Weight  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterSync is a free log retrieval operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve, uint256 weight)
func (_XFaiPool *XFaiPoolFilterer) FilterSync(opts *bind.FilterOpts) (*XFaiPoolSyncIterator, error) {

	logs, sub, err := _XFaiPool.contract.FilterLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return &XFaiPoolSyncIterator{contract: _XFaiPool.contract, event: "Sync", logs: logs, sub: sub}, nil
}

// WatchSync is a free log subscription operation binding the contract event 0xcf2aa50876cdfbb541206f89af0ee78d44a2abf8d328e37fa4917f982149848a.
//
// Solidity: event Sync(uint256 reserve, uint256 weight)
func (_XFaiPool *XFaiPoolFilterer) WatchSync(opts *bind.WatchOpts, sink chan<- *XFaiPoolSync) (event.Subscription, error) {

	logs, sub, err := _XFaiPool.contract.WatchLogs(opts, "Sync")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiPoolSync)
				if err := _XFaiPool.contract.UnpackLog(event, "Sync", log); err != nil {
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
// Solidity: event Sync(uint256 reserve, uint256 weight)
func (_XFaiPool *XFaiPoolFilterer) ParseSync(log types.Log) (*XFaiPoolSync, error) {
	event := new(XFaiPoolSync)
	if err := _XFaiPool.contract.UnpackLog(event, "Sync", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
