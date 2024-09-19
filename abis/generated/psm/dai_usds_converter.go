// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package psm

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

// DaiUsdsConverterMetaData contains all meta data concerning the DaiUsdsConverter contract.
var DaiUsdsConverterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"daiJoin_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"usdsJoin_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"DaiToUsds\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"UsdsToDai\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"dai\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"daiJoin\",\"outputs\":[{\"internalType\":\"contractDaiJoinLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"daiToUsds\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"usds\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"usdsJoin\",\"outputs\":[{\"internalType\":\"contractUsdsJoinLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"wad\",\"type\":\"uint256\"}],\"name\":\"usdsToDai\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// DaiUsdsConverterABI is the input ABI used to generate the binding from.
// Deprecated: Use DaiUsdsConverterMetaData.ABI instead.
var DaiUsdsConverterABI = DaiUsdsConverterMetaData.ABI

// DaiUsdsConverter is an auto generated Go binding around an Ethereum contract.
type DaiUsdsConverter struct {
	DaiUsdsConverterCaller     // Read-only binding to the contract
	DaiUsdsConverterTransactor // Write-only binding to the contract
	DaiUsdsConverterFilterer   // Log filterer for contract events
}

// DaiUsdsConverterCaller is an auto generated read-only Go binding around an Ethereum contract.
type DaiUsdsConverterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DaiUsdsConverterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DaiUsdsConverterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DaiUsdsConverterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DaiUsdsConverterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DaiUsdsConverterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DaiUsdsConverterSession struct {
	Contract     *DaiUsdsConverter              // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DaiUsdsConverterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DaiUsdsConverterCallerSession struct {
	Contract *DaiUsdsConverterCaller    // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// DaiUsdsConverterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DaiUsdsConverterTransactorSession struct {
	Contract     *DaiUsdsConverterTransactor    // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DaiUsdsConverterRaw is an auto generated low-level Go binding around an Ethereum contract.
type DaiUsdsConverterRaw struct {
	Contract *DaiUsdsConverter // Generic contract binding to access the raw methods on
}

// DaiUsdsConverterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DaiUsdsConverterCallerRaw struct {
	Contract *DaiUsdsConverterCaller // Generic read-only contract binding to access the raw methods on
}

// DaiUsdsConverterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DaiUsdsConverterTransactorRaw struct {
	Contract *DaiUsdsConverterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDaiUsdsConverter creates a new instance of DaiUsdsConverter, bound to a specific deployed contract.
func NewDaiUsdsConverter(address common.Address, backend bind.ContractBackend) (*DaiUsdsConverter, error) {
	contract, err := bindDaiUsdsConverter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &DaiUsdsConverter{DaiUsdsConverterCaller: DaiUsdsConverterCaller{contract: contract}, DaiUsdsConverterTransactor: DaiUsdsConverterTransactor{contract: contract}, DaiUsdsConverterFilterer: DaiUsdsConverterFilterer{contract: contract}}, nil
}

// NewDaiUsdsConverterCaller creates a new read-only instance of DaiUsdsConverter, bound to a specific deployed contract.
func NewDaiUsdsConverterCaller(address common.Address, caller bind.ContractCaller) (*DaiUsdsConverterCaller, error) {
	contract, err := bindDaiUsdsConverter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DaiUsdsConverterCaller{contract: contract}, nil
}

// NewDaiUsdsConverterTransactor creates a new write-only instance of DaiUsdsConverter, bound to a specific deployed contract.
func NewDaiUsdsConverterTransactor(address common.Address, transactor bind.ContractTransactor) (*DaiUsdsConverterTransactor, error) {
	contract, err := bindDaiUsdsConverter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DaiUsdsConverterTransactor{contract: contract}, nil
}

// NewDaiUsdsConverterFilterer creates a new log filterer instance of DaiUsdsConverter, bound to a specific deployed contract.
func NewDaiUsdsConverterFilterer(address common.Address, filterer bind.ContractFilterer) (*DaiUsdsConverterFilterer, error) {
	contract, err := bindDaiUsdsConverter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DaiUsdsConverterFilterer{contract: contract}, nil
}

// bindDaiUsdsConverter binds a generic wrapper to an already deployed contract.
func bindDaiUsdsConverter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DaiUsdsConverterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DaiUsdsConverter *DaiUsdsConverterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DaiUsdsConverter.Contract.DaiUsdsConverterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DaiUsdsConverter *DaiUsdsConverterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DaiUsdsConverter.Contract.DaiUsdsConverterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DaiUsdsConverter *DaiUsdsConverterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DaiUsdsConverter.Contract.DaiUsdsConverterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_DaiUsdsConverter *DaiUsdsConverterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _DaiUsdsConverter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_DaiUsdsConverter *DaiUsdsConverterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _DaiUsdsConverter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_DaiUsdsConverter *DaiUsdsConverterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _DaiUsdsConverter.Contract.contract.Transact(opts, method, params...)
}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterCaller) Dai(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DaiUsdsConverter.contract.Call(opts, &out, "dai")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterSession) Dai() (common.Address, error) {
	return _DaiUsdsConverter.Contract.Dai(&_DaiUsdsConverter.CallOpts)
}

// Dai is a free data retrieval call binding the contract method 0xf4b9fa75.
//
// Solidity: function dai() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterCallerSession) Dai() (common.Address, error) {
	return _DaiUsdsConverter.Contract.Dai(&_DaiUsdsConverter.CallOpts)
}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterCaller) DaiJoin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DaiUsdsConverter.contract.Call(opts, &out, "daiJoin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterSession) DaiJoin() (common.Address, error) {
	return _DaiUsdsConverter.Contract.DaiJoin(&_DaiUsdsConverter.CallOpts)
}

// DaiJoin is a free data retrieval call binding the contract method 0xc11645bc.
//
// Solidity: function daiJoin() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterCallerSession) DaiJoin() (common.Address, error) {
	return _DaiUsdsConverter.Contract.DaiJoin(&_DaiUsdsConverter.CallOpts)
}

// Usds is a free data retrieval call binding the contract method 0x4cf282fb.
//
// Solidity: function usds() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterCaller) Usds(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DaiUsdsConverter.contract.Call(opts, &out, "usds")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Usds is a free data retrieval call binding the contract method 0x4cf282fb.
//
// Solidity: function usds() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterSession) Usds() (common.Address, error) {
	return _DaiUsdsConverter.Contract.Usds(&_DaiUsdsConverter.CallOpts)
}

// Usds is a free data retrieval call binding the contract method 0x4cf282fb.
//
// Solidity: function usds() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterCallerSession) Usds() (common.Address, error) {
	return _DaiUsdsConverter.Contract.Usds(&_DaiUsdsConverter.CallOpts)
}

// UsdsJoin is a free data retrieval call binding the contract method 0xfa1e2e86.
//
// Solidity: function usdsJoin() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterCaller) UsdsJoin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _DaiUsdsConverter.contract.Call(opts, &out, "usdsJoin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UsdsJoin is a free data retrieval call binding the contract method 0xfa1e2e86.
//
// Solidity: function usdsJoin() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterSession) UsdsJoin() (common.Address, error) {
	return _DaiUsdsConverter.Contract.UsdsJoin(&_DaiUsdsConverter.CallOpts)
}

// UsdsJoin is a free data retrieval call binding the contract method 0xfa1e2e86.
//
// Solidity: function usdsJoin() view returns(address)
func (_DaiUsdsConverter *DaiUsdsConverterCallerSession) UsdsJoin() (common.Address, error) {
	return _DaiUsdsConverter.Contract.UsdsJoin(&_DaiUsdsConverter.CallOpts)
}

// DaiToUsds is a paid mutator transaction binding the contract method 0xf2c07aae.
//
// Solidity: function daiToUsds(address usr, uint256 wad) returns()
func (_DaiUsdsConverter *DaiUsdsConverterTransactor) DaiToUsds(opts *bind.TransactOpts, usr common.Address, wad *big.Int) (*types.Transaction, error) {
	return _DaiUsdsConverter.contract.Transact(opts, "daiToUsds", usr, wad)
}

// DaiToUsds is a paid mutator transaction binding the contract method 0xf2c07aae.
//
// Solidity: function daiToUsds(address usr, uint256 wad) returns()
func (_DaiUsdsConverter *DaiUsdsConverterSession) DaiToUsds(usr common.Address, wad *big.Int) (*types.Transaction, error) {
	return _DaiUsdsConverter.Contract.DaiToUsds(&_DaiUsdsConverter.TransactOpts, usr, wad)
}

// DaiToUsds is a paid mutator transaction binding the contract method 0xf2c07aae.
//
// Solidity: function daiToUsds(address usr, uint256 wad) returns()
func (_DaiUsdsConverter *DaiUsdsConverterTransactorSession) DaiToUsds(usr common.Address, wad *big.Int) (*types.Transaction, error) {
	return _DaiUsdsConverter.Contract.DaiToUsds(&_DaiUsdsConverter.TransactOpts, usr, wad)
}

// UsdsToDai is a paid mutator transaction binding the contract method 0x68f30150.
//
// Solidity: function usdsToDai(address usr, uint256 wad) returns()
func (_DaiUsdsConverter *DaiUsdsConverterTransactor) UsdsToDai(opts *bind.TransactOpts, usr common.Address, wad *big.Int) (*types.Transaction, error) {
	return _DaiUsdsConverter.contract.Transact(opts, "usdsToDai", usr, wad)
}

// UsdsToDai is a paid mutator transaction binding the contract method 0x68f30150.
//
// Solidity: function usdsToDai(address usr, uint256 wad) returns()
func (_DaiUsdsConverter *DaiUsdsConverterSession) UsdsToDai(usr common.Address, wad *big.Int) (*types.Transaction, error) {
	return _DaiUsdsConverter.Contract.UsdsToDai(&_DaiUsdsConverter.TransactOpts, usr, wad)
}

// UsdsToDai is a paid mutator transaction binding the contract method 0x68f30150.
//
// Solidity: function usdsToDai(address usr, uint256 wad) returns()
func (_DaiUsdsConverter *DaiUsdsConverterTransactorSession) UsdsToDai(usr common.Address, wad *big.Int) (*types.Transaction, error) {
	return _DaiUsdsConverter.Contract.UsdsToDai(&_DaiUsdsConverter.TransactOpts, usr, wad)
}

// DaiUsdsConverterDaiToUsdsIterator is returned from FilterDaiToUsds and is used to iterate over the raw logs and unpacked data for DaiToUsds events raised by the DaiUsdsConverter contract.
type DaiUsdsConverterDaiToUsdsIterator struct {
	Event *DaiUsdsConverterDaiToUsds // Event containing the contract specifics and raw log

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
func (it *DaiUsdsConverterDaiToUsdsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DaiUsdsConverterDaiToUsds)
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
		it.Event = new(DaiUsdsConverterDaiToUsds)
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
func (it *DaiUsdsConverterDaiToUsdsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DaiUsdsConverterDaiToUsdsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DaiUsdsConverterDaiToUsds represents a DaiToUsds event raised by the DaiUsdsConverter contract.
type DaiUsdsConverterDaiToUsds struct {
	Caller common.Address
	Usr    common.Address
	Wad    *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDaiToUsds is a free log retrieval operation binding the contract event 0x23889db6b244d239344deac88ec7781d810b3873fe323939d1ce0e8ac9564235.
//
// Solidity: event DaiToUsds(address indexed caller, address indexed usr, uint256 wad)
func (_DaiUsdsConverter *DaiUsdsConverterFilterer) FilterDaiToUsds(opts *bind.FilterOpts, caller []common.Address, usr []common.Address) (*DaiUsdsConverterDaiToUsdsIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DaiUsdsConverter.contract.FilterLogs(opts, "DaiToUsds", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return &DaiUsdsConverterDaiToUsdsIterator{contract: _DaiUsdsConverter.contract, event: "DaiToUsds", logs: logs, sub: sub}, nil
}

// WatchDaiToUsds is a free log subscription operation binding the contract event 0x23889db6b244d239344deac88ec7781d810b3873fe323939d1ce0e8ac9564235.
//
// Solidity: event DaiToUsds(address indexed caller, address indexed usr, uint256 wad)
func (_DaiUsdsConverter *DaiUsdsConverterFilterer) WatchDaiToUsds(opts *bind.WatchOpts, sink chan<- *DaiUsdsConverterDaiToUsds, caller []common.Address, usr []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DaiUsdsConverter.contract.WatchLogs(opts, "DaiToUsds", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DaiUsdsConverterDaiToUsds)
				if err := _DaiUsdsConverter.contract.UnpackLog(event, "DaiToUsds", log); err != nil {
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

// ParseDaiToUsds is a log parse operation binding the contract event 0x23889db6b244d239344deac88ec7781d810b3873fe323939d1ce0e8ac9564235.
//
// Solidity: event DaiToUsds(address indexed caller, address indexed usr, uint256 wad)
func (_DaiUsdsConverter *DaiUsdsConverterFilterer) ParseDaiToUsds(log types.Log) (*DaiUsdsConverterDaiToUsds, error) {
	event := new(DaiUsdsConverterDaiToUsds)
	if err := _DaiUsdsConverter.contract.UnpackLog(event, "DaiToUsds", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// DaiUsdsConverterUsdsToDaiIterator is returned from FilterUsdsToDai and is used to iterate over the raw logs and unpacked data for UsdsToDai events raised by the DaiUsdsConverter contract.
type DaiUsdsConverterUsdsToDaiIterator struct {
	Event *DaiUsdsConverterUsdsToDai // Event containing the contract specifics and raw log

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
func (it *DaiUsdsConverterUsdsToDaiIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(DaiUsdsConverterUsdsToDai)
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
		it.Event = new(DaiUsdsConverterUsdsToDai)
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
func (it *DaiUsdsConverterUsdsToDaiIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *DaiUsdsConverterUsdsToDaiIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// DaiUsdsConverterUsdsToDai represents a UsdsToDai event raised by the DaiUsdsConverter contract.
type DaiUsdsConverterUsdsToDai struct {
	Caller common.Address
	Usr    common.Address
	Wad    *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterUsdsToDai is a free log retrieval operation binding the contract event 0x9c7bd3b60b7e46fc1d7a38d88b7dd4be0e028b80b706848fc3c065eabc8e6a9b.
//
// Solidity: event UsdsToDai(address indexed caller, address indexed usr, uint256 wad)
func (_DaiUsdsConverter *DaiUsdsConverterFilterer) FilterUsdsToDai(opts *bind.FilterOpts, caller []common.Address, usr []common.Address) (*DaiUsdsConverterUsdsToDaiIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DaiUsdsConverter.contract.FilterLogs(opts, "UsdsToDai", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return &DaiUsdsConverterUsdsToDaiIterator{contract: _DaiUsdsConverter.contract, event: "UsdsToDai", logs: logs, sub: sub}, nil
}

// WatchUsdsToDai is a free log subscription operation binding the contract event 0x9c7bd3b60b7e46fc1d7a38d88b7dd4be0e028b80b706848fc3c065eabc8e6a9b.
//
// Solidity: event UsdsToDai(address indexed caller, address indexed usr, uint256 wad)
func (_DaiUsdsConverter *DaiUsdsConverterFilterer) WatchUsdsToDai(opts *bind.WatchOpts, sink chan<- *DaiUsdsConverterUsdsToDai, caller []common.Address, usr []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _DaiUsdsConverter.contract.WatchLogs(opts, "UsdsToDai", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(DaiUsdsConverterUsdsToDai)
				if err := _DaiUsdsConverter.contract.UnpackLog(event, "UsdsToDai", log); err != nil {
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

// ParseUsdsToDai is a log parse operation binding the contract event 0x9c7bd3b60b7e46fc1d7a38d88b7dd4be0e028b80b706848fc3c065eabc8e6a9b.
//
// Solidity: event UsdsToDai(address indexed caller, address indexed usr, uint256 wad)
func (_DaiUsdsConverter *DaiUsdsConverterFilterer) ParseUsdsToDai(log types.Log) (*DaiUsdsConverterUsdsToDai, error) {
	event := new(DaiUsdsConverterUsdsToDai)
	if err := _DaiUsdsConverter.contract.UnpackLog(event, "UsdsToDai", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
