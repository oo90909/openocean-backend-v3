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

// MkrSkyConverterMetaData contains all meta data concerning the MkrSkyConverter contract.
var MkrSkyConverterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"mkr_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sky_\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"rate_\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"mkrAmt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"skyAmt\",\"type\":\"uint256\"}],\"name\":\"MkrToSky\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"skyAmt\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"mkrAmt\",\"type\":\"uint256\"}],\"name\":\"SkyToMkr\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"mkr\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"mkrAmt\",\"type\":\"uint256\"}],\"name\":\"mkrToSky\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sky\",\"outputs\":[{\"internalType\":\"contractGemLike\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"usr\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"skyAmt\",\"type\":\"uint256\"}],\"name\":\"skyToMkr\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// MkrSkyConverterABI is the input ABI used to generate the binding from.
// Deprecated: Use MkrSkyConverterMetaData.ABI instead.
var MkrSkyConverterABI = MkrSkyConverterMetaData.ABI

// MkrSkyConverter is an auto generated Go binding around an Ethereum contract.
type MkrSkyConverter struct {
	MkrSkyConverterCaller     // Read-only binding to the contract
	MkrSkyConverterTransactor // Write-only binding to the contract
	MkrSkyConverterFilterer   // Log filterer for contract events
}

// MkrSkyConverterCaller is an auto generated read-only Go binding around an Ethereum contract.
type MkrSkyConverterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MkrSkyConverterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MkrSkyConverterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MkrSkyConverterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MkrSkyConverterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MkrSkyConverterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MkrSkyConverterSession struct {
	Contract     *MkrSkyConverter  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MkrSkyConverterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MkrSkyConverterCallerSession struct {
	Contract *MkrSkyConverterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// MkrSkyConverterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MkrSkyConverterTransactorSession struct {
	Contract     *MkrSkyConverterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// MkrSkyConverterRaw is an auto generated low-level Go binding around an Ethereum contract.
type MkrSkyConverterRaw struct {
	Contract *MkrSkyConverter // Generic contract binding to access the raw methods on
}

// MkrSkyConverterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MkrSkyConverterCallerRaw struct {
	Contract *MkrSkyConverterCaller // Generic read-only contract binding to access the raw methods on
}

// MkrSkyConverterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MkrSkyConverterTransactorRaw struct {
	Contract *MkrSkyConverterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMkrSkyConverter creates a new instance of MkrSkyConverter, bound to a specific deployed contract.
func NewMkrSkyConverter(address common.Address, backend bind.ContractBackend) (*MkrSkyConverter, error) {
	contract, err := bindMkrSkyConverter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverter{MkrSkyConverterCaller: MkrSkyConverterCaller{contract: contract}, MkrSkyConverterTransactor: MkrSkyConverterTransactor{contract: contract}, MkrSkyConverterFilterer: MkrSkyConverterFilterer{contract: contract}}, nil
}

// NewMkrSkyConverterCaller creates a new read-only instance of MkrSkyConverter, bound to a specific deployed contract.
func NewMkrSkyConverterCaller(address common.Address, caller bind.ContractCaller) (*MkrSkyConverterCaller, error) {
	contract, err := bindMkrSkyConverter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterCaller{contract: contract}, nil
}

// NewMkrSkyConverterTransactor creates a new write-only instance of MkrSkyConverter, bound to a specific deployed contract.
func NewMkrSkyConverterTransactor(address common.Address, transactor bind.ContractTransactor) (*MkrSkyConverterTransactor, error) {
	contract, err := bindMkrSkyConverter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterTransactor{contract: contract}, nil
}

// NewMkrSkyConverterFilterer creates a new log filterer instance of MkrSkyConverter, bound to a specific deployed contract.
func NewMkrSkyConverterFilterer(address common.Address, filterer bind.ContractFilterer) (*MkrSkyConverterFilterer, error) {
	contract, err := bindMkrSkyConverter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterFilterer{contract: contract}, nil
}

// bindMkrSkyConverter binds a generic wrapper to an already deployed contract.
func bindMkrSkyConverter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MkrSkyConverterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MkrSkyConverter *MkrSkyConverterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MkrSkyConverter.Contract.MkrSkyConverterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MkrSkyConverter *MkrSkyConverterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.MkrSkyConverterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MkrSkyConverter *MkrSkyConverterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.MkrSkyConverterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MkrSkyConverter *MkrSkyConverterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MkrSkyConverter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MkrSkyConverter *MkrSkyConverterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MkrSkyConverter *MkrSkyConverterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.contract.Transact(opts, method, params...)
}

// Mkr is a free data retrieval call binding the contract method 0x7e992cb8.
//
// Solidity: function mkr() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterCaller) Mkr(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "mkr")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Mkr is a free data retrieval call binding the contract method 0x7e992cb8.
//
// Solidity: function mkr() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterSession) Mkr() (common.Address, error) {
	return _MkrSkyConverter.Contract.Mkr(&_MkrSkyConverter.CallOpts)
}

// Mkr is a free data retrieval call binding the contract method 0x7e992cb8.
//
// Solidity: function mkr() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Mkr() (common.Address, error) {
	return _MkrSkyConverter.Contract.Mkr(&_MkrSkyConverter.CallOpts)
}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCaller) Rate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "rate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterSession) Rate() (*big.Int, error) {
	return _MkrSkyConverter.Contract.Rate(&_MkrSkyConverter.CallOpts)
}

// Rate is a free data retrieval call binding the contract method 0x2c4e722e.
//
// Solidity: function rate() view returns(uint256)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Rate() (*big.Int, error) {
	return _MkrSkyConverter.Contract.Rate(&_MkrSkyConverter.CallOpts)
}

// Sky is a free data retrieval call binding the contract method 0x69231804.
//
// Solidity: function sky() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterCaller) Sky(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MkrSkyConverter.contract.Call(opts, &out, "sky")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Sky is a free data retrieval call binding the contract method 0x69231804.
//
// Solidity: function sky() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterSession) Sky() (common.Address, error) {
	return _MkrSkyConverter.Contract.Sky(&_MkrSkyConverter.CallOpts)
}

// Sky is a free data retrieval call binding the contract method 0x69231804.
//
// Solidity: function sky() view returns(address)
func (_MkrSkyConverter *MkrSkyConverterCallerSession) Sky() (common.Address, error) {
	return _MkrSkyConverter.Contract.Sky(&_MkrSkyConverter.CallOpts)
}

// MkrToSky is a paid mutator transaction binding the contract method 0xab89605a.
//
// Solidity: function mkrToSky(address usr, uint256 mkrAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactor) MkrToSky(opts *bind.TransactOpts, usr common.Address, mkrAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.contract.Transact(opts, "mkrToSky", usr, mkrAmt)
}

// MkrToSky is a paid mutator transaction binding the contract method 0xab89605a.
//
// Solidity: function mkrToSky(address usr, uint256 mkrAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterSession) MkrToSky(usr common.Address, mkrAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.MkrToSky(&_MkrSkyConverter.TransactOpts, usr, mkrAmt)
}

// MkrToSky is a paid mutator transaction binding the contract method 0xab89605a.
//
// Solidity: function mkrToSky(address usr, uint256 mkrAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactorSession) MkrToSky(usr common.Address, mkrAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.MkrToSky(&_MkrSkyConverter.TransactOpts, usr, mkrAmt)
}

// SkyToMkr is a paid mutator transaction binding the contract method 0xc24c1914.
//
// Solidity: function skyToMkr(address usr, uint256 skyAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactor) SkyToMkr(opts *bind.TransactOpts, usr common.Address, skyAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.contract.Transact(opts, "skyToMkr", usr, skyAmt)
}

// SkyToMkr is a paid mutator transaction binding the contract method 0xc24c1914.
//
// Solidity: function skyToMkr(address usr, uint256 skyAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterSession) SkyToMkr(usr common.Address, skyAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.SkyToMkr(&_MkrSkyConverter.TransactOpts, usr, skyAmt)
}

// SkyToMkr is a paid mutator transaction binding the contract method 0xc24c1914.
//
// Solidity: function skyToMkr(address usr, uint256 skyAmt) returns()
func (_MkrSkyConverter *MkrSkyConverterTransactorSession) SkyToMkr(usr common.Address, skyAmt *big.Int) (*types.Transaction, error) {
	return _MkrSkyConverter.Contract.SkyToMkr(&_MkrSkyConverter.TransactOpts, usr, skyAmt)
}

// MkrSkyConverterMkrToSkyIterator is returned from FilterMkrToSky and is used to iterate over the raw logs and unpacked data for MkrToSky events raised by the MkrSkyConverter contract.
type MkrSkyConverterMkrToSkyIterator struct {
	Event *MkrSkyConverterMkrToSky // Event containing the contract specifics and raw log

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
func (it *MkrSkyConverterMkrToSkyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MkrSkyConverterMkrToSky)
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
		it.Event = new(MkrSkyConverterMkrToSky)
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
func (it *MkrSkyConverterMkrToSkyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MkrSkyConverterMkrToSkyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MkrSkyConverterMkrToSky represents a MkrToSky event raised by the MkrSkyConverter contract.
type MkrSkyConverterMkrToSky struct {
	Caller common.Address
	Usr    common.Address
	MkrAmt *big.Int
	SkyAmt *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterMkrToSky is a free log retrieval operation binding the contract event 0x751bfeaa2bccc50ef150efeaf65ef79018f1dd61e4078d49943229e31eb8ce1a.
//
// Solidity: event MkrToSky(address indexed caller, address indexed usr, uint256 mkrAmt, uint256 skyAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) FilterMkrToSky(opts *bind.FilterOpts, caller []common.Address, usr []common.Address) (*MkrSkyConverterMkrToSkyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.FilterLogs(opts, "MkrToSky", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterMkrToSkyIterator{contract: _MkrSkyConverter.contract, event: "MkrToSky", logs: logs, sub: sub}, nil
}

// WatchMkrToSky is a free log subscription operation binding the contract event 0x751bfeaa2bccc50ef150efeaf65ef79018f1dd61e4078d49943229e31eb8ce1a.
//
// Solidity: event MkrToSky(address indexed caller, address indexed usr, uint256 mkrAmt, uint256 skyAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) WatchMkrToSky(opts *bind.WatchOpts, sink chan<- *MkrSkyConverterMkrToSky, caller []common.Address, usr []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.WatchLogs(opts, "MkrToSky", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MkrSkyConverterMkrToSky)
				if err := _MkrSkyConverter.contract.UnpackLog(event, "MkrToSky", log); err != nil {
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

// ParseMkrToSky is a log parse operation binding the contract event 0x751bfeaa2bccc50ef150efeaf65ef79018f1dd61e4078d49943229e31eb8ce1a.
//
// Solidity: event MkrToSky(address indexed caller, address indexed usr, uint256 mkrAmt, uint256 skyAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) ParseMkrToSky(log types.Log) (*MkrSkyConverterMkrToSky, error) {
	event := new(MkrSkyConverterMkrToSky)
	if err := _MkrSkyConverter.contract.UnpackLog(event, "MkrToSky", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MkrSkyConverterSkyToMkrIterator is returned from FilterSkyToMkr and is used to iterate over the raw logs and unpacked data for SkyToMkr events raised by the MkrSkyConverter contract.
type MkrSkyConverterSkyToMkrIterator struct {
	Event *MkrSkyConverterSkyToMkr // Event containing the contract specifics and raw log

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
func (it *MkrSkyConverterSkyToMkrIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MkrSkyConverterSkyToMkr)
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
		it.Event = new(MkrSkyConverterSkyToMkr)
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
func (it *MkrSkyConverterSkyToMkrIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MkrSkyConverterSkyToMkrIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MkrSkyConverterSkyToMkr represents a SkyToMkr event raised by the MkrSkyConverter contract.
type MkrSkyConverterSkyToMkr struct {
	Caller common.Address
	Usr    common.Address
	SkyAmt *big.Int
	MkrAmt *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSkyToMkr is a free log retrieval operation binding the contract event 0x0b1fb0d52b80bbeb62e78812263b366050decf127155b6dc1c7d4879e39c8566.
//
// Solidity: event SkyToMkr(address indexed caller, address indexed usr, uint256 skyAmt, uint256 mkrAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) FilterSkyToMkr(opts *bind.FilterOpts, caller []common.Address, usr []common.Address) (*MkrSkyConverterSkyToMkrIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.FilterLogs(opts, "SkyToMkr", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return &MkrSkyConverterSkyToMkrIterator{contract: _MkrSkyConverter.contract, event: "SkyToMkr", logs: logs, sub: sub}, nil
}

// WatchSkyToMkr is a free log subscription operation binding the contract event 0x0b1fb0d52b80bbeb62e78812263b366050decf127155b6dc1c7d4879e39c8566.
//
// Solidity: event SkyToMkr(address indexed caller, address indexed usr, uint256 skyAmt, uint256 mkrAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) WatchSkyToMkr(opts *bind.WatchOpts, sink chan<- *MkrSkyConverterSkyToMkr, caller []common.Address, usr []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var usrRule []interface{}
	for _, usrItem := range usr {
		usrRule = append(usrRule, usrItem)
	}

	logs, sub, err := _MkrSkyConverter.contract.WatchLogs(opts, "SkyToMkr", callerRule, usrRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MkrSkyConverterSkyToMkr)
				if err := _MkrSkyConverter.contract.UnpackLog(event, "SkyToMkr", log); err != nil {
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

// ParseSkyToMkr is a log parse operation binding the contract event 0x0b1fb0d52b80bbeb62e78812263b366050decf127155b6dc1c7d4879e39c8566.
//
// Solidity: event SkyToMkr(address indexed caller, address indexed usr, uint256 skyAmt, uint256 mkrAmt)
func (_MkrSkyConverter *MkrSkyConverterFilterer) ParseSkyToMkr(log types.Log) (*MkrSkyConverterSkyToMkr, error) {
	event := new(MkrSkyConverterSkyToMkr)
	if err := _MkrSkyConverter.contract.UnpackLog(event, "SkyToMkr", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
