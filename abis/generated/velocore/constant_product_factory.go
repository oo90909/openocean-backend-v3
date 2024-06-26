// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package velocore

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

// ConstantProductFactoryMetaData contains all meta data concerning the ConstantProductFactory contract.
var ConstantProductFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVault\",\"name\":\"vault_\",\"type\":\"address\"},{\"internalType\":\"contractConstantProductLibrary\",\"name\":\"lib_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractConstantProductPool\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"Token\",\"name\":\"t1\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"Token\",\"name\":\"t2\",\"type\":\"bytes32\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"quoteToken\",\"type\":\"bytes32\"},{\"internalType\":\"Token\",\"name\":\"baseToken\",\"type\":\"bytes32\"}],\"name\":\"deploy\",\"outputs\":[{\"internalType\":\"contractConstantProductPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"begin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxLength\",\"type\":\"uint256\"}],\"name\":\"getPools\",\"outputs\":[{\"internalType\":\"contractConstantProductPool[]\",\"name\":\"pools\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractConstantProductPool\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isPool\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"poolList\",\"outputs\":[{\"internalType\":\"contractConstantProductPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Token\",\"name\":\"\",\"type\":\"bytes32\"},{\"internalType\":\"Token\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"pools\",\"outputs\":[{\"internalType\":\"contractConstantProductPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"decay_\",\"type\":\"uint32\"}],\"name\":\"setDecay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"fee1e9_\",\"type\":\"uint32\"}],\"name\":\"setFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// ConstantProductFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use ConstantProductFactoryMetaData.ABI instead.
var ConstantProductFactoryABI = ConstantProductFactoryMetaData.ABI

// ConstantProductFactory is an auto generated Go binding around an Ethereum contract.
type ConstantProductFactory struct {
	ConstantProductFactoryCaller     // Read-only binding to the contract
	ConstantProductFactoryTransactor // Write-only binding to the contract
	ConstantProductFactoryFilterer   // Log filterer for contract events
}

// ConstantProductFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type ConstantProductFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConstantProductFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ConstantProductFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConstantProductFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ConstantProductFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ConstantProductFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ConstantProductFactorySession struct {
	Contract     *ConstantProductFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts           // Call options to use throughout this session
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// ConstantProductFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ConstantProductFactoryCallerSession struct {
	Contract *ConstantProductFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                 // Call options to use throughout this session
}

// ConstantProductFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ConstantProductFactoryTransactorSession struct {
	Contract     *ConstantProductFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                 // Transaction auth options to use throughout this session
}

// ConstantProductFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type ConstantProductFactoryRaw struct {
	Contract *ConstantProductFactory // Generic contract binding to access the raw methods on
}

// ConstantProductFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ConstantProductFactoryCallerRaw struct {
	Contract *ConstantProductFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// ConstantProductFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ConstantProductFactoryTransactorRaw struct {
	Contract *ConstantProductFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewConstantProductFactory creates a new instance of ConstantProductFactory, bound to a specific deployed contract.
func NewConstantProductFactory(address common.Address, backend bind.ContractBackend) (*ConstantProductFactory, error) {
	contract, err := bindConstantProductFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ConstantProductFactory{ConstantProductFactoryCaller: ConstantProductFactoryCaller{contract: contract}, ConstantProductFactoryTransactor: ConstantProductFactoryTransactor{contract: contract}, ConstantProductFactoryFilterer: ConstantProductFactoryFilterer{contract: contract}}, nil
}

// NewConstantProductFactoryCaller creates a new read-only instance of ConstantProductFactory, bound to a specific deployed contract.
func NewConstantProductFactoryCaller(address common.Address, caller bind.ContractCaller) (*ConstantProductFactoryCaller, error) {
	contract, err := bindConstantProductFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ConstantProductFactoryCaller{contract: contract}, nil
}

// NewConstantProductFactoryTransactor creates a new write-only instance of ConstantProductFactory, bound to a specific deployed contract.
func NewConstantProductFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*ConstantProductFactoryTransactor, error) {
	contract, err := bindConstantProductFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ConstantProductFactoryTransactor{contract: contract}, nil
}

// NewConstantProductFactoryFilterer creates a new log filterer instance of ConstantProductFactory, bound to a specific deployed contract.
func NewConstantProductFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*ConstantProductFactoryFilterer, error) {
	contract, err := bindConstantProductFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ConstantProductFactoryFilterer{contract: contract}, nil
}

// bindConstantProductFactory binds a generic wrapper to an already deployed contract.
func bindConstantProductFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ConstantProductFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ConstantProductFactory *ConstantProductFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ConstantProductFactory.Contract.ConstantProductFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ConstantProductFactory *ConstantProductFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.ConstantProductFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ConstantProductFactory *ConstantProductFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.ConstantProductFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ConstantProductFactory *ConstantProductFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ConstantProductFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ConstantProductFactory *ConstantProductFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ConstantProductFactory *ConstantProductFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.contract.Transact(opts, method, params...)
}

// GetPools is a free data retrieval call binding the contract method 0xbbe95837.
//
// Solidity: function getPools(uint256 begin, uint256 maxLength) view returns(address[] pools)
func (_ConstantProductFactory *ConstantProductFactoryCaller) GetPools(opts *bind.CallOpts, begin *big.Int, maxLength *big.Int) ([]common.Address, error) {
	var out []interface{}
	err := _ConstantProductFactory.contract.Call(opts, &out, "getPools", begin, maxLength)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetPools is a free data retrieval call binding the contract method 0xbbe95837.
//
// Solidity: function getPools(uint256 begin, uint256 maxLength) view returns(address[] pools)
func (_ConstantProductFactory *ConstantProductFactorySession) GetPools(begin *big.Int, maxLength *big.Int) ([]common.Address, error) {
	return _ConstantProductFactory.Contract.GetPools(&_ConstantProductFactory.CallOpts, begin, maxLength)
}

// GetPools is a free data retrieval call binding the contract method 0xbbe95837.
//
// Solidity: function getPools(uint256 begin, uint256 maxLength) view returns(address[] pools)
func (_ConstantProductFactory *ConstantProductFactoryCallerSession) GetPools(begin *big.Int, maxLength *big.Int) ([]common.Address, error) {
	return _ConstantProductFactory.Contract.GetPools(&_ConstantProductFactory.CallOpts, begin, maxLength)
}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address ) view returns(bool)
func (_ConstantProductFactory *ConstantProductFactoryCaller) IsPool(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _ConstantProductFactory.contract.Call(opts, &out, "isPool", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address ) view returns(bool)
func (_ConstantProductFactory *ConstantProductFactorySession) IsPool(arg0 common.Address) (bool, error) {
	return _ConstantProductFactory.Contract.IsPool(&_ConstantProductFactory.CallOpts, arg0)
}

// IsPool is a free data retrieval call binding the contract method 0x5b16ebb7.
//
// Solidity: function isPool(address ) view returns(bool)
func (_ConstantProductFactory *ConstantProductFactoryCallerSession) IsPool(arg0 common.Address) (bool, error) {
	return _ConstantProductFactory.Contract.IsPool(&_ConstantProductFactory.CallOpts, arg0)
}

// PoolList is a free data retrieval call binding the contract method 0x2a48235b.
//
// Solidity: function poolList(uint256 ) view returns(address)
func (_ConstantProductFactory *ConstantProductFactoryCaller) PoolList(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _ConstantProductFactory.contract.Call(opts, &out, "poolList", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolList is a free data retrieval call binding the contract method 0x2a48235b.
//
// Solidity: function poolList(uint256 ) view returns(address)
func (_ConstantProductFactory *ConstantProductFactorySession) PoolList(arg0 *big.Int) (common.Address, error) {
	return _ConstantProductFactory.Contract.PoolList(&_ConstantProductFactory.CallOpts, arg0)
}

// PoolList is a free data retrieval call binding the contract method 0x2a48235b.
//
// Solidity: function poolList(uint256 ) view returns(address)
func (_ConstantProductFactory *ConstantProductFactoryCallerSession) PoolList(arg0 *big.Int) (common.Address, error) {
	return _ConstantProductFactory.Contract.PoolList(&_ConstantProductFactory.CallOpts, arg0)
}

// Pools is a free data retrieval call binding the contract method 0x20c47e3c.
//
// Solidity: function pools(bytes32 , bytes32 ) view returns(address)
func (_ConstantProductFactory *ConstantProductFactoryCaller) Pools(opts *bind.CallOpts, arg0 [32]byte, arg1 [32]byte) (common.Address, error) {
	var out []interface{}
	err := _ConstantProductFactory.contract.Call(opts, &out, "pools", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pools is a free data retrieval call binding the contract method 0x20c47e3c.
//
// Solidity: function pools(bytes32 , bytes32 ) view returns(address)
func (_ConstantProductFactory *ConstantProductFactorySession) Pools(arg0 [32]byte, arg1 [32]byte) (common.Address, error) {
	return _ConstantProductFactory.Contract.Pools(&_ConstantProductFactory.CallOpts, arg0, arg1)
}

// Pools is a free data retrieval call binding the contract method 0x20c47e3c.
//
// Solidity: function pools(bytes32 , bytes32 ) view returns(address)
func (_ConstantProductFactory *ConstantProductFactoryCallerSession) Pools(arg0 [32]byte, arg1 [32]byte) (common.Address, error) {
	return _ConstantProductFactory.Contract.Pools(&_ConstantProductFactory.CallOpts, arg0, arg1)
}

// PoolsLength is a free data retrieval call binding the contract method 0x2716ae66.
//
// Solidity: function poolsLength() view returns(uint256)
func (_ConstantProductFactory *ConstantProductFactoryCaller) PoolsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ConstantProductFactory.contract.Call(opts, &out, "poolsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolsLength is a free data retrieval call binding the contract method 0x2716ae66.
//
// Solidity: function poolsLength() view returns(uint256)
func (_ConstantProductFactory *ConstantProductFactorySession) PoolsLength() (*big.Int, error) {
	return _ConstantProductFactory.Contract.PoolsLength(&_ConstantProductFactory.CallOpts)
}

// PoolsLength is a free data retrieval call binding the contract method 0x2716ae66.
//
// Solidity: function poolsLength() view returns(uint256)
func (_ConstantProductFactory *ConstantProductFactoryCallerSession) PoolsLength() (*big.Int, error) {
	return _ConstantProductFactory.Contract.PoolsLength(&_ConstantProductFactory.CallOpts)
}

// Deploy is a paid mutator transaction binding the contract method 0x171223dd.
//
// Solidity: function deploy(bytes32 quoteToken, bytes32 baseToken) returns(address)
func (_ConstantProductFactory *ConstantProductFactoryTransactor) Deploy(opts *bind.TransactOpts, quoteToken [32]byte, baseToken [32]byte) (*types.Transaction, error) {
	return _ConstantProductFactory.contract.Transact(opts, "deploy", quoteToken, baseToken)
}

// Deploy is a paid mutator transaction binding the contract method 0x171223dd.
//
// Solidity: function deploy(bytes32 quoteToken, bytes32 baseToken) returns(address)
func (_ConstantProductFactory *ConstantProductFactorySession) Deploy(quoteToken [32]byte, baseToken [32]byte) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.Deploy(&_ConstantProductFactory.TransactOpts, quoteToken, baseToken)
}

// Deploy is a paid mutator transaction binding the contract method 0x171223dd.
//
// Solidity: function deploy(bytes32 quoteToken, bytes32 baseToken) returns(address)
func (_ConstantProductFactory *ConstantProductFactoryTransactorSession) Deploy(quoteToken [32]byte, baseToken [32]byte) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.Deploy(&_ConstantProductFactory.TransactOpts, quoteToken, baseToken)
}

// SetDecay is a paid mutator transaction binding the contract method 0x62e28932.
//
// Solidity: function setDecay(uint32 decay_) returns()
func (_ConstantProductFactory *ConstantProductFactoryTransactor) SetDecay(opts *bind.TransactOpts, decay_ uint32) (*types.Transaction, error) {
	return _ConstantProductFactory.contract.Transact(opts, "setDecay", decay_)
}

// SetDecay is a paid mutator transaction binding the contract method 0x62e28932.
//
// Solidity: function setDecay(uint32 decay_) returns()
func (_ConstantProductFactory *ConstantProductFactorySession) SetDecay(decay_ uint32) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.SetDecay(&_ConstantProductFactory.TransactOpts, decay_)
}

// SetDecay is a paid mutator transaction binding the contract method 0x62e28932.
//
// Solidity: function setDecay(uint32 decay_) returns()
func (_ConstantProductFactory *ConstantProductFactoryTransactorSession) SetDecay(decay_ uint32) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.SetDecay(&_ConstantProductFactory.TransactOpts, decay_)
}

// SetFee is a paid mutator transaction binding the contract method 0x1ab971ab.
//
// Solidity: function setFee(uint32 fee1e9_) returns()
func (_ConstantProductFactory *ConstantProductFactoryTransactor) SetFee(opts *bind.TransactOpts, fee1e9_ uint32) (*types.Transaction, error) {
	return _ConstantProductFactory.contract.Transact(opts, "setFee", fee1e9_)
}

// SetFee is a paid mutator transaction binding the contract method 0x1ab971ab.
//
// Solidity: function setFee(uint32 fee1e9_) returns()
func (_ConstantProductFactory *ConstantProductFactorySession) SetFee(fee1e9_ uint32) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.SetFee(&_ConstantProductFactory.TransactOpts, fee1e9_)
}

// SetFee is a paid mutator transaction binding the contract method 0x1ab971ab.
//
// Solidity: function setFee(uint32 fee1e9_) returns()
func (_ConstantProductFactory *ConstantProductFactoryTransactorSession) SetFee(fee1e9_ uint32) (*types.Transaction, error) {
	return _ConstantProductFactory.Contract.SetFee(&_ConstantProductFactory.TransactOpts, fee1e9_)
}

// ConstantProductFactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the ConstantProductFactory contract.
type ConstantProductFactoryPoolCreatedIterator struct {
	Event *ConstantProductFactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *ConstantProductFactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ConstantProductFactoryPoolCreated)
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
		it.Event = new(ConstantProductFactoryPoolCreated)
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
func (it *ConstantProductFactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ConstantProductFactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ConstantProductFactoryPoolCreated represents a PoolCreated event raised by the ConstantProductFactory contract.
type ConstantProductFactoryPoolCreated struct {
	Pool common.Address
	T1   [32]byte
	T2   [32]byte
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x5f28326c23d3e7607ba7f55dcee451cc4dbb16e3f016b27f013c99fb1d7d4168.
//
// Solidity: event PoolCreated(address indexed pool, bytes32 t1, bytes32 t2)
func (_ConstantProductFactory *ConstantProductFactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, pool []common.Address) (*ConstantProductFactoryPoolCreatedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _ConstantProductFactory.contract.FilterLogs(opts, "PoolCreated", poolRule)
	if err != nil {
		return nil, err
	}
	return &ConstantProductFactoryPoolCreatedIterator{contract: _ConstantProductFactory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x5f28326c23d3e7607ba7f55dcee451cc4dbb16e3f016b27f013c99fb1d7d4168.
//
// Solidity: event PoolCreated(address indexed pool, bytes32 t1, bytes32 t2)
func (_ConstantProductFactory *ConstantProductFactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *ConstantProductFactoryPoolCreated, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _ConstantProductFactory.contract.WatchLogs(opts, "PoolCreated", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ConstantProductFactoryPoolCreated)
				if err := _ConstantProductFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x5f28326c23d3e7607ba7f55dcee451cc4dbb16e3f016b27f013c99fb1d7d4168.
//
// Solidity: event PoolCreated(address indexed pool, bytes32 t1, bytes32 t2)
func (_ConstantProductFactory *ConstantProductFactoryFilterer) ParsePoolCreated(log types.Log) (*ConstantProductFactoryPoolCreated, error) {
	event := new(ConstantProductFactoryPoolCreated)
	if err := _ConstantProductFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
