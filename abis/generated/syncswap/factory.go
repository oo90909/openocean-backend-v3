// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package syncswap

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

// SyncSwapFactoryMetaData contains all meta data concerning the SyncSwapFactory contract.
var SyncSwapFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_master\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"InvalidTokens\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"createPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDeployData\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"deployData\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"getSwapFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"swapFee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"master\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// SyncSwapFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use SyncSwapFactoryMetaData.ABI instead.
var SyncSwapFactoryABI = SyncSwapFactoryMetaData.ABI

// SyncSwapFactory is an auto generated Go binding around an Ethereum contract.
type SyncSwapFactory struct {
	SyncSwapFactoryCaller     // Read-only binding to the contract
	SyncSwapFactoryTransactor // Write-only binding to the contract
	SyncSwapFactoryFilterer   // Log filterer for contract events
}

// SyncSwapFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type SyncSwapFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SyncSwapFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SyncSwapFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SyncSwapFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SyncSwapFactorySession struct {
	Contract     *SyncSwapFactory  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SyncSwapFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SyncSwapFactoryCallerSession struct {
	Contract *SyncSwapFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// SyncSwapFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SyncSwapFactoryTransactorSession struct {
	Contract     *SyncSwapFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// SyncSwapFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type SyncSwapFactoryRaw struct {
	Contract *SyncSwapFactory // Generic contract binding to access the raw methods on
}

// SyncSwapFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SyncSwapFactoryCallerRaw struct {
	Contract *SyncSwapFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// SyncSwapFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SyncSwapFactoryTransactorRaw struct {
	Contract *SyncSwapFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSyncSwapFactory creates a new instance of SyncSwapFactory, bound to a specific deployed contract.
func NewSyncSwapFactory(address common.Address, backend bind.ContractBackend) (*SyncSwapFactory, error) {
	contract, err := bindSyncSwapFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SyncSwapFactory{SyncSwapFactoryCaller: SyncSwapFactoryCaller{contract: contract}, SyncSwapFactoryTransactor: SyncSwapFactoryTransactor{contract: contract}, SyncSwapFactoryFilterer: SyncSwapFactoryFilterer{contract: contract}}, nil
}

// NewSyncSwapFactoryCaller creates a new read-only instance of SyncSwapFactory, bound to a specific deployed contract.
func NewSyncSwapFactoryCaller(address common.Address, caller bind.ContractCaller) (*SyncSwapFactoryCaller, error) {
	contract, err := bindSyncSwapFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SyncSwapFactoryCaller{contract: contract}, nil
}

// NewSyncSwapFactoryTransactor creates a new write-only instance of SyncSwapFactory, bound to a specific deployed contract.
func NewSyncSwapFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*SyncSwapFactoryTransactor, error) {
	contract, err := bindSyncSwapFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SyncSwapFactoryTransactor{contract: contract}, nil
}

// NewSyncSwapFactoryFilterer creates a new log filterer instance of SyncSwapFactory, bound to a specific deployed contract.
func NewSyncSwapFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*SyncSwapFactoryFilterer, error) {
	contract, err := bindSyncSwapFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SyncSwapFactoryFilterer{contract: contract}, nil
}

// bindSyncSwapFactory binds a generic wrapper to an already deployed contract.
func bindSyncSwapFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SyncSwapFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SyncSwapFactory *SyncSwapFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SyncSwapFactory.Contract.SyncSwapFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SyncSwapFactory *SyncSwapFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapFactory.Contract.SyncSwapFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SyncSwapFactory *SyncSwapFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SyncSwapFactory.Contract.SyncSwapFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SyncSwapFactory *SyncSwapFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SyncSwapFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SyncSwapFactory *SyncSwapFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SyncSwapFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SyncSwapFactory *SyncSwapFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SyncSwapFactory.Contract.contract.Transact(opts, method, params...)
}

// GetDeployData is a free data retrieval call binding the contract method 0xd039f622.
//
// Solidity: function getDeployData() view returns(bytes deployData)
func (_SyncSwapFactory *SyncSwapFactoryCaller) GetDeployData(opts *bind.CallOpts) ([]byte, error) {
	var out []interface{}
	err := _SyncSwapFactory.contract.Call(opts, &out, "getDeployData")

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// GetDeployData is a free data retrieval call binding the contract method 0xd039f622.
//
// Solidity: function getDeployData() view returns(bytes deployData)
func (_SyncSwapFactory *SyncSwapFactorySession) GetDeployData() ([]byte, error) {
	return _SyncSwapFactory.Contract.GetDeployData(&_SyncSwapFactory.CallOpts)
}

// GetDeployData is a free data retrieval call binding the contract method 0xd039f622.
//
// Solidity: function getDeployData() view returns(bytes deployData)
func (_SyncSwapFactory *SyncSwapFactoryCallerSession) GetDeployData() ([]byte, error) {
	return _SyncSwapFactory.Contract.GetDeployData(&_SyncSwapFactory.CallOpts)
}

// GetPool is a free data retrieval call binding the contract method 0x531aa03e.
//
// Solidity: function getPool(address , address ) view returns(address)
func (_SyncSwapFactory *SyncSwapFactoryCaller) GetPool(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapFactory.contract.Call(opts, &out, "getPool", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0x531aa03e.
//
// Solidity: function getPool(address , address ) view returns(address)
func (_SyncSwapFactory *SyncSwapFactorySession) GetPool(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _SyncSwapFactory.Contract.GetPool(&_SyncSwapFactory.CallOpts, arg0, arg1)
}

// GetPool is a free data retrieval call binding the contract method 0x531aa03e.
//
// Solidity: function getPool(address , address ) view returns(address)
func (_SyncSwapFactory *SyncSwapFactoryCallerSession) GetPool(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _SyncSwapFactory.Contract.GetPool(&_SyncSwapFactory.CallOpts, arg0, arg1)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x4625a94d.
//
// Solidity: function getSwapFee(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns(uint24 swapFee)
func (_SyncSwapFactory *SyncSwapFactoryCaller) GetSwapFee(opts *bind.CallOpts, pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (*big.Int, error) {
	var out []interface{}
	err := _SyncSwapFactory.contract.Call(opts, &out, "getSwapFee", pool, sender, tokenIn, tokenOut, data)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFee is a free data retrieval call binding the contract method 0x4625a94d.
//
// Solidity: function getSwapFee(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns(uint24 swapFee)
func (_SyncSwapFactory *SyncSwapFactorySession) GetSwapFee(pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (*big.Int, error) {
	return _SyncSwapFactory.Contract.GetSwapFee(&_SyncSwapFactory.CallOpts, pool, sender, tokenIn, tokenOut, data)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x4625a94d.
//
// Solidity: function getSwapFee(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns(uint24 swapFee)
func (_SyncSwapFactory *SyncSwapFactoryCallerSession) GetSwapFee(pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (*big.Int, error) {
	return _SyncSwapFactory.Contract.GetSwapFee(&_SyncSwapFactory.CallOpts, pool, sender, tokenIn, tokenOut, data)
}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapFactory *SyncSwapFactoryCaller) Master(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SyncSwapFactory.contract.Call(opts, &out, "master")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapFactory *SyncSwapFactorySession) Master() (common.Address, error) {
	return _SyncSwapFactory.Contract.Master(&_SyncSwapFactory.CallOpts)
}

// Master is a free data retrieval call binding the contract method 0xee97f7f3.
//
// Solidity: function master() view returns(address)
func (_SyncSwapFactory *SyncSwapFactoryCallerSession) Master() (common.Address, error) {
	return _SyncSwapFactory.Contract.Master(&_SyncSwapFactory.CallOpts)
}

// CreatePool is a paid mutator transaction binding the contract method 0x13b8683f.
//
// Solidity: function createPool(bytes data) returns(address pool)
func (_SyncSwapFactory *SyncSwapFactoryTransactor) CreatePool(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _SyncSwapFactory.contract.Transact(opts, "createPool", data)
}

// CreatePool is a paid mutator transaction binding the contract method 0x13b8683f.
//
// Solidity: function createPool(bytes data) returns(address pool)
func (_SyncSwapFactory *SyncSwapFactorySession) CreatePool(data []byte) (*types.Transaction, error) {
	return _SyncSwapFactory.Contract.CreatePool(&_SyncSwapFactory.TransactOpts, data)
}

// CreatePool is a paid mutator transaction binding the contract method 0x13b8683f.
//
// Solidity: function createPool(bytes data) returns(address pool)
func (_SyncSwapFactory *SyncSwapFactoryTransactorSession) CreatePool(data []byte) (*types.Transaction, error) {
	return _SyncSwapFactory.Contract.CreatePool(&_SyncSwapFactory.TransactOpts, data)
}

// SyncSwapFactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the SyncSwapFactory contract.
type SyncSwapFactoryPoolCreatedIterator struct {
	Event *SyncSwapFactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *SyncSwapFactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SyncSwapFactoryPoolCreated)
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
		it.Event = new(SyncSwapFactoryPoolCreated)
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
func (it *SyncSwapFactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SyncSwapFactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SyncSwapFactoryPoolCreated represents a PoolCreated event raised by the SyncSwapFactory contract.
type SyncSwapFactoryPoolCreated struct {
	Token0 common.Address
	Token1 common.Address
	Pool   common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x9c5d829b9b23efc461f9aeef91979ec04bb903feb3bee4f26d22114abfc7335b.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, address pool)
func (_SyncSwapFactory *SyncSwapFactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*SyncSwapFactoryPoolCreatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SyncSwapFactory.contract.FilterLogs(opts, "PoolCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &SyncSwapFactoryPoolCreatedIterator{contract: _SyncSwapFactory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x9c5d829b9b23efc461f9aeef91979ec04bb903feb3bee4f26d22114abfc7335b.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, address pool)
func (_SyncSwapFactory *SyncSwapFactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *SyncSwapFactoryPoolCreated, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SyncSwapFactory.contract.WatchLogs(opts, "PoolCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SyncSwapFactoryPoolCreated)
				if err := _SyncSwapFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x9c5d829b9b23efc461f9aeef91979ec04bb903feb3bee4f26d22114abfc7335b.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, address pool)
func (_SyncSwapFactory *SyncSwapFactoryFilterer) ParsePoolCreated(log types.Log) (*SyncSwapFactoryPoolCreated, error) {
	event := new(SyncSwapFactoryPoolCreated)
	if err := _SyncSwapFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
