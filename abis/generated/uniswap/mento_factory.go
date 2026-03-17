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

// MentoFactoryMetaData contains all meta data concerning the MentoFactory contract.
var MentoFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fpmmProxy\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fpmmImplementation\",\"type\":\"address\"}],\"name\":\"FPMMDeployed\",\"type\":\"event\"}]",
}

// MentoFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use MentoFactoryMetaData.ABI instead.
var MentoFactoryABI = MentoFactoryMetaData.ABI

// MentoFactory is an auto generated Go binding around an Ethereum contract.
type MentoFactory struct {
	MentoFactoryCaller     // Read-only binding to the contract
	MentoFactoryTransactor // Write-only binding to the contract
	MentoFactoryFilterer   // Log filterer for contract events
}

// MentoFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type MentoFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MentoFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MentoFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MentoFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MentoFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MentoFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MentoFactorySession struct {
	Contract     *MentoFactory     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MentoFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MentoFactoryCallerSession struct {
	Contract *MentoFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// MentoFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MentoFactoryTransactorSession struct {
	Contract     *MentoFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// MentoFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type MentoFactoryRaw struct {
	Contract *MentoFactory // Generic contract binding to access the raw methods on
}

// MentoFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MentoFactoryCallerRaw struct {
	Contract *MentoFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// MentoFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MentoFactoryTransactorRaw struct {
	Contract *MentoFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMentoFactory creates a new instance of MentoFactory, bound to a specific deployed contract.
func NewMentoFactory(address common.Address, backend bind.ContractBackend) (*MentoFactory, error) {
	contract, err := bindMentoFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MentoFactory{MentoFactoryCaller: MentoFactoryCaller{contract: contract}, MentoFactoryTransactor: MentoFactoryTransactor{contract: contract}, MentoFactoryFilterer: MentoFactoryFilterer{contract: contract}}, nil
}

// NewMentoFactoryCaller creates a new read-only instance of MentoFactory, bound to a specific deployed contract.
func NewMentoFactoryCaller(address common.Address, caller bind.ContractCaller) (*MentoFactoryCaller, error) {
	contract, err := bindMentoFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MentoFactoryCaller{contract: contract}, nil
}

// NewMentoFactoryTransactor creates a new write-only instance of MentoFactory, bound to a specific deployed contract.
func NewMentoFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*MentoFactoryTransactor, error) {
	contract, err := bindMentoFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MentoFactoryTransactor{contract: contract}, nil
}

// NewMentoFactoryFilterer creates a new log filterer instance of MentoFactory, bound to a specific deployed contract.
func NewMentoFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*MentoFactoryFilterer, error) {
	contract, err := bindMentoFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MentoFactoryFilterer{contract: contract}, nil
}

// bindMentoFactory binds a generic wrapper to an already deployed contract.
func bindMentoFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MentoFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MentoFactory *MentoFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MentoFactory.Contract.MentoFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MentoFactory *MentoFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MentoFactory.Contract.MentoFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MentoFactory *MentoFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MentoFactory.Contract.MentoFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MentoFactory *MentoFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MentoFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MentoFactory *MentoFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MentoFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MentoFactory *MentoFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MentoFactory.Contract.contract.Transact(opts, method, params...)
}

// GetPool is a free data retrieval call binding the contract method 0x531aa03e.
//
// Solidity: function getPool(address token0, address token1) view returns(address)
func (_MentoFactory *MentoFactoryCaller) GetPool(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (common.Address, error) {
	var out []interface{}
	err := _MentoFactory.contract.Call(opts, &out, "getPool", token0, token1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0x531aa03e.
//
// Solidity: function getPool(address token0, address token1) view returns(address)
func (_MentoFactory *MentoFactorySession) GetPool(token0 common.Address, token1 common.Address) (common.Address, error) {
	return _MentoFactory.Contract.GetPool(&_MentoFactory.CallOpts, token0, token1)
}

// GetPool is a free data retrieval call binding the contract method 0x531aa03e.
//
// Solidity: function getPool(address token0, address token1) view returns(address)
func (_MentoFactory *MentoFactoryCallerSession) GetPool(token0 common.Address, token1 common.Address) (common.Address, error) {
	return _MentoFactory.Contract.GetPool(&_MentoFactory.CallOpts, token0, token1)
}

// MentoFactoryFPMMDeployedIterator is returned from FilterFPMMDeployed and is used to iterate over the raw logs and unpacked data for FPMMDeployed events raised by the MentoFactory contract.
type MentoFactoryFPMMDeployedIterator struct {
	Event *MentoFactoryFPMMDeployed // Event containing the contract specifics and raw log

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
func (it *MentoFactoryFPMMDeployedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoFactoryFPMMDeployed)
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
		it.Event = new(MentoFactoryFPMMDeployed)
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
func (it *MentoFactoryFPMMDeployedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoFactoryFPMMDeployedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoFactoryFPMMDeployed represents a FPMMDeployed event raised by the MentoFactory contract.
type MentoFactoryFPMMDeployed struct {
	Token0             common.Address
	Token1             common.Address
	FpmmProxy          common.Address
	FpmmImplementation common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterFPMMDeployed is a free log retrieval operation binding the contract event 0xcf8e77154e470bf74e2e443ad6193730ed2a7c72279dc06aa8c12daf20c7768e.
//
// Solidity: event FPMMDeployed(address indexed token0, address indexed token1, address fpmmProxy, address fpmmImplementation)
func (_MentoFactory *MentoFactoryFilterer) FilterFPMMDeployed(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*MentoFactoryFPMMDeployedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _MentoFactory.contract.FilterLogs(opts, "FPMMDeployed", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &MentoFactoryFPMMDeployedIterator{contract: _MentoFactory.contract, event: "FPMMDeployed", logs: logs, sub: sub}, nil
}

// WatchFPMMDeployed is a free log subscription operation binding the contract event 0xcf8e77154e470bf74e2e443ad6193730ed2a7c72279dc06aa8c12daf20c7768e.
//
// Solidity: event FPMMDeployed(address indexed token0, address indexed token1, address fpmmProxy, address fpmmImplementation)
func (_MentoFactory *MentoFactoryFilterer) WatchFPMMDeployed(opts *bind.WatchOpts, sink chan<- *MentoFactoryFPMMDeployed, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _MentoFactory.contract.WatchLogs(opts, "FPMMDeployed", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoFactoryFPMMDeployed)
				if err := _MentoFactory.contract.UnpackLog(event, "FPMMDeployed", log); err != nil {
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

// ParseFPMMDeployed is a log parse operation binding the contract event 0xcf8e77154e470bf74e2e443ad6193730ed2a7c72279dc06aa8c12daf20c7768e.
//
// Solidity: event FPMMDeployed(address indexed token0, address indexed token1, address fpmmProxy, address fpmmImplementation)
func (_MentoFactory *MentoFactoryFilterer) ParseFPMMDeployed(log types.Log) (*MentoFactoryFPMMDeployed, error) {
	event := new(MentoFactoryFPMMDeployed)
	if err := _MentoFactory.contract.UnpackLog(event, "FPMMDeployed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
