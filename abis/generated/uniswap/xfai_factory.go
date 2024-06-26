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

// XFaiFactoryMetaData contains all meta data concerning the XFaiFactory contract.
var XFaiFactoryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"core\",\"type\":\"address\"}],\"name\":\"ChangedCore\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ChangedOwner\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"allPoolsSize\",\"type\":\"uint256\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"state\",\"type\":\"bool\"}],\"name\":\"Whitelisting\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allPools\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allPoolsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"createPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getXfaiCore\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolCodeHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"setOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_core\",\"type\":\"address\"}],\"name\":\"setXfaiCore\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// XFaiFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use XFaiFactoryMetaData.ABI instead.
var XFaiFactoryABI = XFaiFactoryMetaData.ABI

// XFaiFactory is an auto generated Go binding around an Ethereum contract.
type XFaiFactory struct {
	XFaiFactoryCaller     // Read-only binding to the contract
	XFaiFactoryTransactor // Write-only binding to the contract
	XFaiFactoryFilterer   // Log filterer for contract events
}

// XFaiFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type XFaiFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type XFaiFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type XFaiFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type XFaiFactorySession struct {
	Contract     *XFaiFactory      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// XFaiFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type XFaiFactoryCallerSession struct {
	Contract *XFaiFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// XFaiFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type XFaiFactoryTransactorSession struct {
	Contract     *XFaiFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// XFaiFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type XFaiFactoryRaw struct {
	Contract *XFaiFactory // Generic contract binding to access the raw methods on
}

// XFaiFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type XFaiFactoryCallerRaw struct {
	Contract *XFaiFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// XFaiFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type XFaiFactoryTransactorRaw struct {
	Contract *XFaiFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewXFaiFactory creates a new instance of XFaiFactory, bound to a specific deployed contract.
func NewXFaiFactory(address common.Address, backend bind.ContractBackend) (*XFaiFactory, error) {
	contract, err := bindXFaiFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &XFaiFactory{XFaiFactoryCaller: XFaiFactoryCaller{contract: contract}, XFaiFactoryTransactor: XFaiFactoryTransactor{contract: contract}, XFaiFactoryFilterer: XFaiFactoryFilterer{contract: contract}}, nil
}

// NewXFaiFactoryCaller creates a new read-only instance of XFaiFactory, bound to a specific deployed contract.
func NewXFaiFactoryCaller(address common.Address, caller bind.ContractCaller) (*XFaiFactoryCaller, error) {
	contract, err := bindXFaiFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &XFaiFactoryCaller{contract: contract}, nil
}

// NewXFaiFactoryTransactor creates a new write-only instance of XFaiFactory, bound to a specific deployed contract.
func NewXFaiFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*XFaiFactoryTransactor, error) {
	contract, err := bindXFaiFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &XFaiFactoryTransactor{contract: contract}, nil
}

// NewXFaiFactoryFilterer creates a new log filterer instance of XFaiFactory, bound to a specific deployed contract.
func NewXFaiFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*XFaiFactoryFilterer, error) {
	contract, err := bindXFaiFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &XFaiFactoryFilterer{contract: contract}, nil
}

// bindXFaiFactory binds a generic wrapper to an already deployed contract.
func bindXFaiFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := XFaiFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_XFaiFactory *XFaiFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _XFaiFactory.Contract.XFaiFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_XFaiFactory *XFaiFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XFaiFactory.Contract.XFaiFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_XFaiFactory *XFaiFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _XFaiFactory.Contract.XFaiFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_XFaiFactory *XFaiFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _XFaiFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_XFaiFactory *XFaiFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XFaiFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_XFaiFactory *XFaiFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _XFaiFactory.Contract.contract.Transact(opts, method, params...)
}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address pool)
func (_XFaiFactory *XFaiFactoryCaller) AllPools(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _XFaiFactory.contract.Call(opts, &out, "allPools", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address pool)
func (_XFaiFactory *XFaiFactorySession) AllPools(arg0 *big.Int) (common.Address, error) {
	return _XFaiFactory.Contract.AllPools(&_XFaiFactory.CallOpts, arg0)
}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address pool)
func (_XFaiFactory *XFaiFactoryCallerSession) AllPools(arg0 *big.Int) (common.Address, error) {
	return _XFaiFactory.Contract.AllPools(&_XFaiFactory.CallOpts, arg0)
}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_XFaiFactory *XFaiFactoryCaller) AllPoolsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XFaiFactory.contract.Call(opts, &out, "allPoolsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_XFaiFactory *XFaiFactorySession) AllPoolsLength() (*big.Int, error) {
	return _XFaiFactory.Contract.AllPoolsLength(&_XFaiFactory.CallOpts)
}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_XFaiFactory *XFaiFactoryCallerSession) AllPoolsLength() (*big.Int, error) {
	return _XFaiFactory.Contract.AllPoolsLength(&_XFaiFactory.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_XFaiFactory *XFaiFactoryCaller) GetOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _XFaiFactory.contract.Call(opts, &out, "getOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_XFaiFactory *XFaiFactorySession) GetOwner() (common.Address, error) {
	return _XFaiFactory.Contract.GetOwner(&_XFaiFactory.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_XFaiFactory *XFaiFactoryCallerSession) GetOwner() (common.Address, error) {
	return _XFaiFactory.Contract.GetOwner(&_XFaiFactory.CallOpts)
}

// GetPool is a free data retrieval call binding the contract method 0xbbe4f6db.
//
// Solidity: function getPool(address _token) view returns(address pool)
func (_XFaiFactory *XFaiFactoryCaller) GetPool(opts *bind.CallOpts, _token common.Address) (common.Address, error) {
	var out []interface{}
	err := _XFaiFactory.contract.Call(opts, &out, "getPool", _token)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0xbbe4f6db.
//
// Solidity: function getPool(address _token) view returns(address pool)
func (_XFaiFactory *XFaiFactorySession) GetPool(_token common.Address) (common.Address, error) {
	return _XFaiFactory.Contract.GetPool(&_XFaiFactory.CallOpts, _token)
}

// GetPool is a free data retrieval call binding the contract method 0xbbe4f6db.
//
// Solidity: function getPool(address _token) view returns(address pool)
func (_XFaiFactory *XFaiFactoryCallerSession) GetPool(_token common.Address) (common.Address, error) {
	return _XFaiFactory.Contract.GetPool(&_XFaiFactory.CallOpts, _token)
}

// GetXfaiCore is a free data retrieval call binding the contract method 0x7f86e3b9.
//
// Solidity: function getXfaiCore() view returns(address)
func (_XFaiFactory *XFaiFactoryCaller) GetXfaiCore(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _XFaiFactory.contract.Call(opts, &out, "getXfaiCore")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetXfaiCore is a free data retrieval call binding the contract method 0x7f86e3b9.
//
// Solidity: function getXfaiCore() view returns(address)
func (_XFaiFactory *XFaiFactorySession) GetXfaiCore() (common.Address, error) {
	return _XFaiFactory.Contract.GetXfaiCore(&_XFaiFactory.CallOpts)
}

// GetXfaiCore is a free data retrieval call binding the contract method 0x7f86e3b9.
//
// Solidity: function getXfaiCore() view returns(address)
func (_XFaiFactory *XFaiFactoryCallerSession) GetXfaiCore() (common.Address, error) {
	return _XFaiFactory.Contract.GetXfaiCore(&_XFaiFactory.CallOpts)
}

// PoolCodeHash is a free data retrieval call binding the contract method 0x554dcae7.
//
// Solidity: function poolCodeHash() pure returns(bytes32)
func (_XFaiFactory *XFaiFactoryCaller) PoolCodeHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _XFaiFactory.contract.Call(opts, &out, "poolCodeHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PoolCodeHash is a free data retrieval call binding the contract method 0x554dcae7.
//
// Solidity: function poolCodeHash() pure returns(bytes32)
func (_XFaiFactory *XFaiFactorySession) PoolCodeHash() ([32]byte, error) {
	return _XFaiFactory.Contract.PoolCodeHash(&_XFaiFactory.CallOpts)
}

// PoolCodeHash is a free data retrieval call binding the contract method 0x554dcae7.
//
// Solidity: function poolCodeHash() pure returns(bytes32)
func (_XFaiFactory *XFaiFactoryCallerSession) PoolCodeHash() ([32]byte, error) {
	return _XFaiFactory.Contract.PoolCodeHash(&_XFaiFactory.CallOpts)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9049f9d2.
//
// Solidity: function createPool(address _token) returns(address pool)
func (_XFaiFactory *XFaiFactoryTransactor) CreatePool(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _XFaiFactory.contract.Transact(opts, "createPool", _token)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9049f9d2.
//
// Solidity: function createPool(address _token) returns(address pool)
func (_XFaiFactory *XFaiFactorySession) CreatePool(_token common.Address) (*types.Transaction, error) {
	return _XFaiFactory.Contract.CreatePool(&_XFaiFactory.TransactOpts, _token)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9049f9d2.
//
// Solidity: function createPool(address _token) returns(address pool)
func (_XFaiFactory *XFaiFactoryTransactorSession) CreatePool(_token common.Address) (*types.Transaction, error) {
	return _XFaiFactory.Contract.CreatePool(&_XFaiFactory.TransactOpts, _token)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_XFaiFactory *XFaiFactoryTransactor) SetOwner(opts *bind.TransactOpts, _owner common.Address) (*types.Transaction, error) {
	return _XFaiFactory.contract.Transact(opts, "setOwner", _owner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_XFaiFactory *XFaiFactorySession) SetOwner(_owner common.Address) (*types.Transaction, error) {
	return _XFaiFactory.Contract.SetOwner(&_XFaiFactory.TransactOpts, _owner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_XFaiFactory *XFaiFactoryTransactorSession) SetOwner(_owner common.Address) (*types.Transaction, error) {
	return _XFaiFactory.Contract.SetOwner(&_XFaiFactory.TransactOpts, _owner)
}

// SetXfaiCore is a paid mutator transaction binding the contract method 0x31435946.
//
// Solidity: function setXfaiCore(address _core) returns()
func (_XFaiFactory *XFaiFactoryTransactor) SetXfaiCore(opts *bind.TransactOpts, _core common.Address) (*types.Transaction, error) {
	return _XFaiFactory.contract.Transact(opts, "setXfaiCore", _core)
}

// SetXfaiCore is a paid mutator transaction binding the contract method 0x31435946.
//
// Solidity: function setXfaiCore(address _core) returns()
func (_XFaiFactory *XFaiFactorySession) SetXfaiCore(_core common.Address) (*types.Transaction, error) {
	return _XFaiFactory.Contract.SetXfaiCore(&_XFaiFactory.TransactOpts, _core)
}

// SetXfaiCore is a paid mutator transaction binding the contract method 0x31435946.
//
// Solidity: function setXfaiCore(address _core) returns()
func (_XFaiFactory *XFaiFactoryTransactorSession) SetXfaiCore(_core common.Address) (*types.Transaction, error) {
	return _XFaiFactory.Contract.SetXfaiCore(&_XFaiFactory.TransactOpts, _core)
}

// XFaiFactoryChangedCoreIterator is returned from FilterChangedCore and is used to iterate over the raw logs and unpacked data for ChangedCore events raised by the XFaiFactory contract.
type XFaiFactoryChangedCoreIterator struct {
	Event *XFaiFactoryChangedCore // Event containing the contract specifics and raw log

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
func (it *XFaiFactoryChangedCoreIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiFactoryChangedCore)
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
		it.Event = new(XFaiFactoryChangedCore)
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
func (it *XFaiFactoryChangedCoreIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiFactoryChangedCoreIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiFactoryChangedCore represents a ChangedCore event raised by the XFaiFactory contract.
type XFaiFactoryChangedCore struct {
	Core common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterChangedCore is a free log retrieval operation binding the contract event 0xd33140a52be12b85e4832d5b4f28735cf91a2d7fbe2908c988089ee0eece9cc3.
//
// Solidity: event ChangedCore(address indexed core)
func (_XFaiFactory *XFaiFactoryFilterer) FilterChangedCore(opts *bind.FilterOpts, core []common.Address) (*XFaiFactoryChangedCoreIterator, error) {

	var coreRule []interface{}
	for _, coreItem := range core {
		coreRule = append(coreRule, coreItem)
	}

	logs, sub, err := _XFaiFactory.contract.FilterLogs(opts, "ChangedCore", coreRule)
	if err != nil {
		return nil, err
	}
	return &XFaiFactoryChangedCoreIterator{contract: _XFaiFactory.contract, event: "ChangedCore", logs: logs, sub: sub}, nil
}

// WatchChangedCore is a free log subscription operation binding the contract event 0xd33140a52be12b85e4832d5b4f28735cf91a2d7fbe2908c988089ee0eece9cc3.
//
// Solidity: event ChangedCore(address indexed core)
func (_XFaiFactory *XFaiFactoryFilterer) WatchChangedCore(opts *bind.WatchOpts, sink chan<- *XFaiFactoryChangedCore, core []common.Address) (event.Subscription, error) {

	var coreRule []interface{}
	for _, coreItem := range core {
		coreRule = append(coreRule, coreItem)
	}

	logs, sub, err := _XFaiFactory.contract.WatchLogs(opts, "ChangedCore", coreRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiFactoryChangedCore)
				if err := _XFaiFactory.contract.UnpackLog(event, "ChangedCore", log); err != nil {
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

// ParseChangedCore is a log parse operation binding the contract event 0xd33140a52be12b85e4832d5b4f28735cf91a2d7fbe2908c988089ee0eece9cc3.
//
// Solidity: event ChangedCore(address indexed core)
func (_XFaiFactory *XFaiFactoryFilterer) ParseChangedCore(log types.Log) (*XFaiFactoryChangedCore, error) {
	event := new(XFaiFactoryChangedCore)
	if err := _XFaiFactory.contract.UnpackLog(event, "ChangedCore", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiFactoryChangedOwnerIterator is returned from FilterChangedOwner and is used to iterate over the raw logs and unpacked data for ChangedOwner events raised by the XFaiFactory contract.
type XFaiFactoryChangedOwnerIterator struct {
	Event *XFaiFactoryChangedOwner // Event containing the contract specifics and raw log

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
func (it *XFaiFactoryChangedOwnerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiFactoryChangedOwner)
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
		it.Event = new(XFaiFactoryChangedOwner)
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
func (it *XFaiFactoryChangedOwnerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiFactoryChangedOwnerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiFactoryChangedOwner represents a ChangedOwner event raised by the XFaiFactory contract.
type XFaiFactoryChangedOwner struct {
	Owner common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterChangedOwner is a free log retrieval operation binding the contract event 0xa701229f4b9ddf00aa1c7228d248e6320ee7c581d856ddfba036e73947cd0d13.
//
// Solidity: event ChangedOwner(address indexed owner)
func (_XFaiFactory *XFaiFactoryFilterer) FilterChangedOwner(opts *bind.FilterOpts, owner []common.Address) (*XFaiFactoryChangedOwnerIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _XFaiFactory.contract.FilterLogs(opts, "ChangedOwner", ownerRule)
	if err != nil {
		return nil, err
	}
	return &XFaiFactoryChangedOwnerIterator{contract: _XFaiFactory.contract, event: "ChangedOwner", logs: logs, sub: sub}, nil
}

// WatchChangedOwner is a free log subscription operation binding the contract event 0xa701229f4b9ddf00aa1c7228d248e6320ee7c581d856ddfba036e73947cd0d13.
//
// Solidity: event ChangedOwner(address indexed owner)
func (_XFaiFactory *XFaiFactoryFilterer) WatchChangedOwner(opts *bind.WatchOpts, sink chan<- *XFaiFactoryChangedOwner, owner []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _XFaiFactory.contract.WatchLogs(opts, "ChangedOwner", ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiFactoryChangedOwner)
				if err := _XFaiFactory.contract.UnpackLog(event, "ChangedOwner", log); err != nil {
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

// ParseChangedOwner is a log parse operation binding the contract event 0xa701229f4b9ddf00aa1c7228d248e6320ee7c581d856ddfba036e73947cd0d13.
//
// Solidity: event ChangedOwner(address indexed owner)
func (_XFaiFactory *XFaiFactoryFilterer) ParseChangedOwner(log types.Log) (*XFaiFactoryChangedOwner, error) {
	event := new(XFaiFactoryChangedOwner)
	if err := _XFaiFactory.contract.UnpackLog(event, "ChangedOwner", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiFactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the XFaiFactory contract.
type XFaiFactoryPoolCreatedIterator struct {
	Event *XFaiFactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *XFaiFactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiFactoryPoolCreated)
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
		it.Event = new(XFaiFactoryPoolCreated)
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
func (it *XFaiFactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiFactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiFactoryPoolCreated represents a PoolCreated event raised by the XFaiFactory contract.
type XFaiFactoryPoolCreated struct {
	Token        common.Address
	Pool         common.Address
	AllPoolsSize *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0xf8a0462f666b427ea753848be7e91f9ce413975906f6f39950be296ca9a4d524.
//
// Solidity: event PoolCreated(address indexed token, address indexed pool, uint256 allPoolsSize)
func (_XFaiFactory *XFaiFactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, token []common.Address, pool []common.Address) (*XFaiFactoryPoolCreatedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _XFaiFactory.contract.FilterLogs(opts, "PoolCreated", tokenRule, poolRule)
	if err != nil {
		return nil, err
	}
	return &XFaiFactoryPoolCreatedIterator{contract: _XFaiFactory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0xf8a0462f666b427ea753848be7e91f9ce413975906f6f39950be296ca9a4d524.
//
// Solidity: event PoolCreated(address indexed token, address indexed pool, uint256 allPoolsSize)
func (_XFaiFactory *XFaiFactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *XFaiFactoryPoolCreated, token []common.Address, pool []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _XFaiFactory.contract.WatchLogs(opts, "PoolCreated", tokenRule, poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiFactoryPoolCreated)
				if err := _XFaiFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0xf8a0462f666b427ea753848be7e91f9ce413975906f6f39950be296ca9a4d524.
//
// Solidity: event PoolCreated(address indexed token, address indexed pool, uint256 allPoolsSize)
func (_XFaiFactory *XFaiFactoryFilterer) ParsePoolCreated(log types.Log) (*XFaiFactoryPoolCreated, error) {
	event := new(XFaiFactoryPoolCreated)
	if err := _XFaiFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiFactoryWhitelistingIterator is returned from FilterWhitelisting and is used to iterate over the raw logs and unpacked data for Whitelisting events raised by the XFaiFactory contract.
type XFaiFactoryWhitelistingIterator struct {
	Event *XFaiFactoryWhitelisting // Event containing the contract specifics and raw log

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
func (it *XFaiFactoryWhitelistingIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiFactoryWhitelisting)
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
		it.Event = new(XFaiFactoryWhitelisting)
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
func (it *XFaiFactoryWhitelistingIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiFactoryWhitelistingIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiFactoryWhitelisting represents a Whitelisting event raised by the XFaiFactory contract.
type XFaiFactoryWhitelisting struct {
	State bool
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterWhitelisting is a free log retrieval operation binding the contract event 0xf1220db1e9657c81feb42b3d81a5f51e809b1ca9ee49f47f604a58d99604204f.
//
// Solidity: event Whitelisting(bool state)
func (_XFaiFactory *XFaiFactoryFilterer) FilterWhitelisting(opts *bind.FilterOpts) (*XFaiFactoryWhitelistingIterator, error) {

	logs, sub, err := _XFaiFactory.contract.FilterLogs(opts, "Whitelisting")
	if err != nil {
		return nil, err
	}
	return &XFaiFactoryWhitelistingIterator{contract: _XFaiFactory.contract, event: "Whitelisting", logs: logs, sub: sub}, nil
}

// WatchWhitelisting is a free log subscription operation binding the contract event 0xf1220db1e9657c81feb42b3d81a5f51e809b1ca9ee49f47f604a58d99604204f.
//
// Solidity: event Whitelisting(bool state)
func (_XFaiFactory *XFaiFactoryFilterer) WatchWhitelisting(opts *bind.WatchOpts, sink chan<- *XFaiFactoryWhitelisting) (event.Subscription, error) {

	logs, sub, err := _XFaiFactory.contract.WatchLogs(opts, "Whitelisting")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiFactoryWhitelisting)
				if err := _XFaiFactory.contract.UnpackLog(event, "Whitelisting", log); err != nil {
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

// ParseWhitelisting is a log parse operation binding the contract event 0xf1220db1e9657c81feb42b3d81a5f51e809b1ca9ee49f47f604a58d99604204f.
//
// Solidity: event Whitelisting(bool state)
func (_XFaiFactory *XFaiFactoryFilterer) ParseWhitelisting(log types.Log) (*XFaiFactoryWhitelisting, error) {
	event := new(XFaiFactoryWhitelisting)
	if err := _XFaiFactory.contract.UnpackLog(event, "Whitelisting", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
