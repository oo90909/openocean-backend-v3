// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package dodo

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

// DodoV2FactoryMetaData contains all meta data concerning the DodoV2Factory contract.
var DodoV2FactoryMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"dvm\",\"type\":\"address\"}],\"name\":\"NewDVM\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"dvm\",\"type\":\"address\"}],\"name\":\"RemoveDVM\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"DSP\",\"type\":\"address\"}],\"name\":\"NewDSP\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"DSP\",\"type\":\"address\"}],\"name\":\"RemoveDSP\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"dpp\",\"type\":\"address\"}],\"name\":\"NewDPP\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"dpp\",\"type\":\"address\"}],\"name\":\"RemoveDPP\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"}],\"name\":\"getDODOPoolBidirection\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"baseToken0Machines\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"baseToken1Machines\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// DodoV2FactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use DodoV2FactoryMetaData.ABI instead.
var DodoV2FactoryABI = DodoV2FactoryMetaData.ABI

// DodoV2Factory is an auto generated Go binding around an Ethereum contract.
type DodoV2Factory struct {
	DodoV2FactoryCaller     // Read-only binding to the contract
	DodoV2FactoryTransactor // Write-only binding to the contract
	DodoV2FactoryFilterer   // Log filterer for contract events
}

// DodoV2FactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type DodoV2FactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV2FactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DodoV2FactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV2FactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DodoV2FactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DodoV2FactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DodoV2FactorySession struct {
	Contract     *DodoV2Factory    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DodoV2FactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DodoV2FactoryCallerSession struct {
	Contract *DodoV2FactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// DodoV2FactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DodoV2FactoryTransactorSession struct {
	Contract     *DodoV2FactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// DodoV2FactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type DodoV2FactoryRaw struct {
	Contract *DodoV2Factory // Generic contract binding to access the raw methods on
}

// DodoV2FactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DodoV2FactoryCallerRaw struct {
	Contract *DodoV2FactoryCaller // Generic read-only contract binding to access the raw methods on
}

// DodoV2FactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DodoV2FactoryTransactorRaw struct {
	Contract *DodoV2FactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDodoV2Factory creates a new instance of DodoV2Factory, bound to a specific deployed contract.
func NewDodoV2Factory(address common.Address, backend bind.ContractBackend) (*DodoV2Factory, error) {
	contract, err := bindDodoV2Factory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DodoV2Factory{DodoV2FactoryCaller: DodoV2FactoryCaller{contract: contract}, DodoV2FactoryTransactor: DodoV2FactoryTransactor{contract: contract}, DodoV2FactoryFilterer: DodoV2FactoryFilterer{contract: contract}}, nil
}

// NewDodoV2FactoryCaller creates a new read-only instance of DodoV2Factory, bound to a specific deployed contract.
func NewDodoV2FactoryCaller(address common.Address, caller bind.ContractCaller) (*DodoV2FactoryCaller, error) {
	contract, err := bindDodoV2Factory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryCaller{contract: contract}, nil
}

// NewDodoV2FactoryTransactor creates a new write-only instance of DodoV2Factory, bound to a specific deployed contract.
func NewDodoV2FactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*DodoV2FactoryTransactor, error) {
	contract, err := bindDodoV2Factory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryTransactor{contract: contract}, nil
}

// NewDodoV2FactoryFilterer creates a new log filterer instance of DodoV2Factory, bound to a specific deployed contract.
func NewDodoV2FactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*DodoV2FactoryFilterer, error) {
	contract, err := bindDodoV2Factory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryFilterer{contract: contract}, nil
}

// bindDodoV2Factory binds a generic wrapper to an already deployed contract.
func bindDodoV2Factory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DodoV2FactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DodoV2Factory *DodoV2FactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DodoV2Factory.Contract.DodoV2FactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DodoV2Factory *DodoV2FactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV2Factory.Contract.DodoV2FactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DodoV2Factory *DodoV2FactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DodoV2Factory.Contract.DodoV2FactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DodoV2Factory *DodoV2FactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DodoV2Factory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DodoV2Factory *DodoV2FactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DodoV2Factory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DodoV2Factory *DodoV2FactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DodoV2Factory.Contract.contract.Transact(opts, method, params...)
}

// GetDODOPoolBidirection is a free data retrieval call binding the contract method 0x794e5538.
//
// Solidity: function getDODOPoolBidirection(address token0, address token1) view returns(address[] baseToken0Machines, address[] baseToken1Machines)
func (_DodoV2Factory *DodoV2FactoryCaller) GetDODOPoolBidirection(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (struct {
	BaseToken0Machines []common.Address
	BaseToken1Machines []common.Address
}, error) {
	var out []interface{}
	err := _DodoV2Factory.contract.Call(opts, &out, "getDODOPoolBidirection", token0, token1)

	outstruct := new(struct {
		BaseToken0Machines []common.Address
		BaseToken1Machines []common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BaseToken0Machines = *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	outstruct.BaseToken1Machines = *abi.ConvertType(out[1], new([]common.Address)).(*[]common.Address)

	return *outstruct, err

}

// GetDODOPoolBidirection is a free data retrieval call binding the contract method 0x794e5538.
//
// Solidity: function getDODOPoolBidirection(address token0, address token1) view returns(address[] baseToken0Machines, address[] baseToken1Machines)
func (_DodoV2Factory *DodoV2FactorySession) GetDODOPoolBidirection(token0 common.Address, token1 common.Address) (struct {
	BaseToken0Machines []common.Address
	BaseToken1Machines []common.Address
}, error) {
	return _DodoV2Factory.Contract.GetDODOPoolBidirection(&_DodoV2Factory.CallOpts, token0, token1)
}

// GetDODOPoolBidirection is a free data retrieval call binding the contract method 0x794e5538.
//
// Solidity: function getDODOPoolBidirection(address token0, address token1) view returns(address[] baseToken0Machines, address[] baseToken1Machines)
func (_DodoV2Factory *DodoV2FactoryCallerSession) GetDODOPoolBidirection(token0 common.Address, token1 common.Address) (struct {
	BaseToken0Machines []common.Address
	BaseToken1Machines []common.Address
}, error) {
	return _DodoV2Factory.Contract.GetDODOPoolBidirection(&_DodoV2Factory.CallOpts, token0, token1)
}

// DodoV2FactoryNewDPPIterator is returned from FilterNewDPP and is used to iterate over the raw logs and unpacked data for NewDPP events raised by the DodoV2Factory contract.
type DodoV2FactoryNewDPPIterator struct {
	Event *DodoV2FactoryNewDPP // Event containing the contract specifics and raw log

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
func (it *DodoV2FactoryNewDPPIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2FactoryNewDPP)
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
		it.Event = new(DodoV2FactoryNewDPP)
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
func (it *DodoV2FactoryNewDPPIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2FactoryNewDPPIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2FactoryNewDPP represents a NewDPP event raised by the DodoV2Factory contract.
type DodoV2FactoryNewDPP struct {
	BaseToken  common.Address
	QuoteToken common.Address
	Creator    common.Address
	Dpp        common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNewDPP is a free log retrieval operation binding the contract event 0x8494fe594cd5087021d4b11758a2bbc7be28a430e94f2b268d668e5991ed3b8a.
//
// Solidity: event NewDPP(address baseToken, address quoteToken, address creator, address dpp)
func (_DodoV2Factory *DodoV2FactoryFilterer) FilterNewDPP(opts *bind.FilterOpts) (*DodoV2FactoryNewDPPIterator, error) {

	logs, sub, err := _DodoV2Factory.contract.FilterLogs(opts, "NewDPP")
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryNewDPPIterator{contract: _DodoV2Factory.contract, event: "NewDPP", logs: logs, sub: sub}, nil
}

// WatchNewDPP is a free log subscription operation binding the contract event 0x8494fe594cd5087021d4b11758a2bbc7be28a430e94f2b268d668e5991ed3b8a.
//
// Solidity: event NewDPP(address baseToken, address quoteToken, address creator, address dpp)
func (_DodoV2Factory *DodoV2FactoryFilterer) WatchNewDPP(opts *bind.WatchOpts, sink chan<- *DodoV2FactoryNewDPP) (event.Subscription, error) {

	logs, sub, err := _DodoV2Factory.contract.WatchLogs(opts, "NewDPP")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2FactoryNewDPP)
				if err := _DodoV2Factory.contract.UnpackLog(event, "NewDPP", log); err != nil {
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

// ParseNewDPP is a log parse operation binding the contract event 0x8494fe594cd5087021d4b11758a2bbc7be28a430e94f2b268d668e5991ed3b8a.
//
// Solidity: event NewDPP(address baseToken, address quoteToken, address creator, address dpp)
func (_DodoV2Factory *DodoV2FactoryFilterer) ParseNewDPP(log types.Log) (*DodoV2FactoryNewDPP, error) {
	event := new(DodoV2FactoryNewDPP)
	if err := _DodoV2Factory.contract.UnpackLog(event, "NewDPP", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2FactoryNewDSPIterator is returned from FilterNewDSP and is used to iterate over the raw logs and unpacked data for NewDSP events raised by the DodoV2Factory contract.
type DodoV2FactoryNewDSPIterator struct {
	Event *DodoV2FactoryNewDSP // Event containing the contract specifics and raw log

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
func (it *DodoV2FactoryNewDSPIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2FactoryNewDSP)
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
		it.Event = new(DodoV2FactoryNewDSP)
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
func (it *DodoV2FactoryNewDSPIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2FactoryNewDSPIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2FactoryNewDSP represents a NewDSP event raised by the DodoV2Factory contract.
type DodoV2FactoryNewDSP struct {
	BaseToken  common.Address
	QuoteToken common.Address
	Creator    common.Address
	DSP        common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNewDSP is a free log retrieval operation binding the contract event 0xbc1083a2c1c5ef31e13fb436953d22b47880cf7db279c2c5666b16083afd6b9d.
//
// Solidity: event NewDSP(address baseToken, address quoteToken, address creator, address DSP)
func (_DodoV2Factory *DodoV2FactoryFilterer) FilterNewDSP(opts *bind.FilterOpts) (*DodoV2FactoryNewDSPIterator, error) {

	logs, sub, err := _DodoV2Factory.contract.FilterLogs(opts, "NewDSP")
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryNewDSPIterator{contract: _DodoV2Factory.contract, event: "NewDSP", logs: logs, sub: sub}, nil
}

// WatchNewDSP is a free log subscription operation binding the contract event 0xbc1083a2c1c5ef31e13fb436953d22b47880cf7db279c2c5666b16083afd6b9d.
//
// Solidity: event NewDSP(address baseToken, address quoteToken, address creator, address DSP)
func (_DodoV2Factory *DodoV2FactoryFilterer) WatchNewDSP(opts *bind.WatchOpts, sink chan<- *DodoV2FactoryNewDSP) (event.Subscription, error) {

	logs, sub, err := _DodoV2Factory.contract.WatchLogs(opts, "NewDSP")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2FactoryNewDSP)
				if err := _DodoV2Factory.contract.UnpackLog(event, "NewDSP", log); err != nil {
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

// ParseNewDSP is a log parse operation binding the contract event 0xbc1083a2c1c5ef31e13fb436953d22b47880cf7db279c2c5666b16083afd6b9d.
//
// Solidity: event NewDSP(address baseToken, address quoteToken, address creator, address DSP)
func (_DodoV2Factory *DodoV2FactoryFilterer) ParseNewDSP(log types.Log) (*DodoV2FactoryNewDSP, error) {
	event := new(DodoV2FactoryNewDSP)
	if err := _DodoV2Factory.contract.UnpackLog(event, "NewDSP", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2FactoryNewDVMIterator is returned from FilterNewDVM and is used to iterate over the raw logs and unpacked data for NewDVM events raised by the DodoV2Factory contract.
type DodoV2FactoryNewDVMIterator struct {
	Event *DodoV2FactoryNewDVM // Event containing the contract specifics and raw log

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
func (it *DodoV2FactoryNewDVMIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2FactoryNewDVM)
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
		it.Event = new(DodoV2FactoryNewDVM)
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
func (it *DodoV2FactoryNewDVMIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2FactoryNewDVMIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2FactoryNewDVM represents a NewDVM event raised by the DodoV2Factory contract.
type DodoV2FactoryNewDVM struct {
	BaseToken  common.Address
	QuoteToken common.Address
	Creator    common.Address
	Dvm        common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNewDVM is a free log retrieval operation binding the contract event 0xaf5c5f12a80fc937520df6fcaed66262a4cc775e0f3fceaf7a7cfe476d9a751d.
//
// Solidity: event NewDVM(address baseToken, address quoteToken, address creator, address dvm)
func (_DodoV2Factory *DodoV2FactoryFilterer) FilterNewDVM(opts *bind.FilterOpts) (*DodoV2FactoryNewDVMIterator, error) {

	logs, sub, err := _DodoV2Factory.contract.FilterLogs(opts, "NewDVM")
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryNewDVMIterator{contract: _DodoV2Factory.contract, event: "NewDVM", logs: logs, sub: sub}, nil
}

// WatchNewDVM is a free log subscription operation binding the contract event 0xaf5c5f12a80fc937520df6fcaed66262a4cc775e0f3fceaf7a7cfe476d9a751d.
//
// Solidity: event NewDVM(address baseToken, address quoteToken, address creator, address dvm)
func (_DodoV2Factory *DodoV2FactoryFilterer) WatchNewDVM(opts *bind.WatchOpts, sink chan<- *DodoV2FactoryNewDVM) (event.Subscription, error) {

	logs, sub, err := _DodoV2Factory.contract.WatchLogs(opts, "NewDVM")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2FactoryNewDVM)
				if err := _DodoV2Factory.contract.UnpackLog(event, "NewDVM", log); err != nil {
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

// ParseNewDVM is a log parse operation binding the contract event 0xaf5c5f12a80fc937520df6fcaed66262a4cc775e0f3fceaf7a7cfe476d9a751d.
//
// Solidity: event NewDVM(address baseToken, address quoteToken, address creator, address dvm)
func (_DodoV2Factory *DodoV2FactoryFilterer) ParseNewDVM(log types.Log) (*DodoV2FactoryNewDVM, error) {
	event := new(DodoV2FactoryNewDVM)
	if err := _DodoV2Factory.contract.UnpackLog(event, "NewDVM", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2FactoryRemoveDPPIterator is returned from FilterRemoveDPP and is used to iterate over the raw logs and unpacked data for RemoveDPP events raised by the DodoV2Factory contract.
type DodoV2FactoryRemoveDPPIterator struct {
	Event *DodoV2FactoryRemoveDPP // Event containing the contract specifics and raw log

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
func (it *DodoV2FactoryRemoveDPPIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2FactoryRemoveDPP)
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
		it.Event = new(DodoV2FactoryRemoveDPP)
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
func (it *DodoV2FactoryRemoveDPPIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2FactoryRemoveDPPIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2FactoryRemoveDPP represents a RemoveDPP event raised by the DodoV2Factory contract.
type DodoV2FactoryRemoveDPP struct {
	Dpp common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterRemoveDPP is a free log retrieval operation binding the contract event 0xafed4f6701f0e943874e915e49e2e7b67ae31f18e083f540e890af2275aa116d.
//
// Solidity: event RemoveDPP(address dpp)
func (_DodoV2Factory *DodoV2FactoryFilterer) FilterRemoveDPP(opts *bind.FilterOpts) (*DodoV2FactoryRemoveDPPIterator, error) {

	logs, sub, err := _DodoV2Factory.contract.FilterLogs(opts, "RemoveDPP")
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryRemoveDPPIterator{contract: _DodoV2Factory.contract, event: "RemoveDPP", logs: logs, sub: sub}, nil
}

// WatchRemoveDPP is a free log subscription operation binding the contract event 0xafed4f6701f0e943874e915e49e2e7b67ae31f18e083f540e890af2275aa116d.
//
// Solidity: event RemoveDPP(address dpp)
func (_DodoV2Factory *DodoV2FactoryFilterer) WatchRemoveDPP(opts *bind.WatchOpts, sink chan<- *DodoV2FactoryRemoveDPP) (event.Subscription, error) {

	logs, sub, err := _DodoV2Factory.contract.WatchLogs(opts, "RemoveDPP")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2FactoryRemoveDPP)
				if err := _DodoV2Factory.contract.UnpackLog(event, "RemoveDPP", log); err != nil {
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

// ParseRemoveDPP is a log parse operation binding the contract event 0xafed4f6701f0e943874e915e49e2e7b67ae31f18e083f540e890af2275aa116d.
//
// Solidity: event RemoveDPP(address dpp)
func (_DodoV2Factory *DodoV2FactoryFilterer) ParseRemoveDPP(log types.Log) (*DodoV2FactoryRemoveDPP, error) {
	event := new(DodoV2FactoryRemoveDPP)
	if err := _DodoV2Factory.contract.UnpackLog(event, "RemoveDPP", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2FactoryRemoveDSPIterator is returned from FilterRemoveDSP and is used to iterate over the raw logs and unpacked data for RemoveDSP events raised by the DodoV2Factory contract.
type DodoV2FactoryRemoveDSPIterator struct {
	Event *DodoV2FactoryRemoveDSP // Event containing the contract specifics and raw log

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
func (it *DodoV2FactoryRemoveDSPIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2FactoryRemoveDSP)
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
		it.Event = new(DodoV2FactoryRemoveDSP)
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
func (it *DodoV2FactoryRemoveDSPIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2FactoryRemoveDSPIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2FactoryRemoveDSP represents a RemoveDSP event raised by the DodoV2Factory contract.
type DodoV2FactoryRemoveDSP struct {
	DSP common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterRemoveDSP is a free log retrieval operation binding the contract event 0x896d6f4e7068e6d194a5b84bf222d513973a0dc5ae9687123d5c61329d4489f2.
//
// Solidity: event RemoveDSP(address DSP)
func (_DodoV2Factory *DodoV2FactoryFilterer) FilterRemoveDSP(opts *bind.FilterOpts) (*DodoV2FactoryRemoveDSPIterator, error) {

	logs, sub, err := _DodoV2Factory.contract.FilterLogs(opts, "RemoveDSP")
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryRemoveDSPIterator{contract: _DodoV2Factory.contract, event: "RemoveDSP", logs: logs, sub: sub}, nil
}

// WatchRemoveDSP is a free log subscription operation binding the contract event 0x896d6f4e7068e6d194a5b84bf222d513973a0dc5ae9687123d5c61329d4489f2.
//
// Solidity: event RemoveDSP(address DSP)
func (_DodoV2Factory *DodoV2FactoryFilterer) WatchRemoveDSP(opts *bind.WatchOpts, sink chan<- *DodoV2FactoryRemoveDSP) (event.Subscription, error) {

	logs, sub, err := _DodoV2Factory.contract.WatchLogs(opts, "RemoveDSP")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2FactoryRemoveDSP)
				if err := _DodoV2Factory.contract.UnpackLog(event, "RemoveDSP", log); err != nil {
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

// ParseRemoveDSP is a log parse operation binding the contract event 0x896d6f4e7068e6d194a5b84bf222d513973a0dc5ae9687123d5c61329d4489f2.
//
// Solidity: event RemoveDSP(address DSP)
func (_DodoV2Factory *DodoV2FactoryFilterer) ParseRemoveDSP(log types.Log) (*DodoV2FactoryRemoveDSP, error) {
	event := new(DodoV2FactoryRemoveDSP)
	if err := _DodoV2Factory.contract.UnpackLog(event, "RemoveDSP", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DodoV2FactoryRemoveDVMIterator is returned from FilterRemoveDVM and is used to iterate over the raw logs and unpacked data for RemoveDVM events raised by the DodoV2Factory contract.
type DodoV2FactoryRemoveDVMIterator struct {
	Event *DodoV2FactoryRemoveDVM // Event containing the contract specifics and raw log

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
func (it *DodoV2FactoryRemoveDVMIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DodoV2FactoryRemoveDVM)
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
		it.Event = new(DodoV2FactoryRemoveDVM)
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
func (it *DodoV2FactoryRemoveDVMIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DodoV2FactoryRemoveDVMIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DodoV2FactoryRemoveDVM represents a RemoveDVM event raised by the DodoV2Factory contract.
type DodoV2FactoryRemoveDVM struct {
	Dvm common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterRemoveDVM is a free log retrieval operation binding the contract event 0x63971a172c674ce2e9da5e027e9e81a54fd3aa74a2c246a2eb473dc0aa7f5cdd.
//
// Solidity: event RemoveDVM(address dvm)
func (_DodoV2Factory *DodoV2FactoryFilterer) FilterRemoveDVM(opts *bind.FilterOpts) (*DodoV2FactoryRemoveDVMIterator, error) {

	logs, sub, err := _DodoV2Factory.contract.FilterLogs(opts, "RemoveDVM")
	if err != nil {
		return nil, err
	}
	return &DodoV2FactoryRemoveDVMIterator{contract: _DodoV2Factory.contract, event: "RemoveDVM", logs: logs, sub: sub}, nil
}

// WatchRemoveDVM is a free log subscription operation binding the contract event 0x63971a172c674ce2e9da5e027e9e81a54fd3aa74a2c246a2eb473dc0aa7f5cdd.
//
// Solidity: event RemoveDVM(address dvm)
func (_DodoV2Factory *DodoV2FactoryFilterer) WatchRemoveDVM(opts *bind.WatchOpts, sink chan<- *DodoV2FactoryRemoveDVM) (event.Subscription, error) {

	logs, sub, err := _DodoV2Factory.contract.WatchLogs(opts, "RemoveDVM")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DodoV2FactoryRemoveDVM)
				if err := _DodoV2Factory.contract.UnpackLog(event, "RemoveDVM", log); err != nil {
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

// ParseRemoveDVM is a log parse operation binding the contract event 0x63971a172c674ce2e9da5e027e9e81a54fd3aa74a2c246a2eb473dc0aa7f5cdd.
//
// Solidity: event RemoveDVM(address dvm)
func (_DodoV2Factory *DodoV2FactoryFilterer) ParseRemoveDVM(log types.Log) (*DodoV2FactoryRemoveDVM, error) {
	event := new(DodoV2FactoryRemoveDVM)
	if err := _DodoV2Factory.contract.UnpackLog(event, "RemoveDVM", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
