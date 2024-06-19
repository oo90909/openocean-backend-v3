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

// XFaiCoreMetaData contains all meta data concerning the XFaiCore contract.
var XFaiCoreMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_infinityNFT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_wETH\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_lpFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_infinityNFTFee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ChangedOwner\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"wethAmount\",\"type\":\"uint256\"}],\"name\":\"FlashLoan\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFee\",\"type\":\"uint256\"}],\"name\":\"InfinityNFTFeeChange\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFee\",\"type\":\"uint256\"}],\"name\":\"LpFeeChange\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"p\",\"type\":\"bool\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"input\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"output\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token1\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newLnftFee\",\"type\":\"uint256\"}],\"name\":\"changeInfinityNFTFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newLpFee\",\"type\":\"uint256\"}],\"name\":\"changeLpFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_tokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_wethAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"infinityNFTFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lpFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_p\",\"type\":\"bool\"}],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"skim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token1\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0In\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"sync\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// XFaiCoreABI is the input ABI used to generate the binding from.
// Deprecated: Use XFaiCoreMetaData.ABI instead.
var XFaiCoreABI = XFaiCoreMetaData.ABI

// XFaiCore is an auto generated Go binding around an Ethereum contract.
type XFaiCore struct {
	XFaiCoreCaller     // Read-only binding to the contract
	XFaiCoreTransactor // Write-only binding to the contract
	XFaiCoreFilterer   // Log filterer for contract events
}

// XFaiCoreCaller is an auto generated read-only Go binding around an Ethereum contract.
type XFaiCoreCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiCoreTransactor is an auto generated write-only Go binding around an Ethereum contract.
type XFaiCoreTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiCoreFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type XFaiCoreFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XFaiCoreSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type XFaiCoreSession struct {
	Contract     *XFaiCore         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// XFaiCoreCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type XFaiCoreCallerSession struct {
	Contract *XFaiCoreCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// XFaiCoreTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type XFaiCoreTransactorSession struct {
	Contract     *XFaiCoreTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// XFaiCoreRaw is an auto generated low-level Go binding around an Ethereum contract.
type XFaiCoreRaw struct {
	Contract *XFaiCore // Generic contract binding to access the raw methods on
}

// XFaiCoreCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type XFaiCoreCallerRaw struct {
	Contract *XFaiCoreCaller // Generic read-only contract binding to access the raw methods on
}

// XFaiCoreTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type XFaiCoreTransactorRaw struct {
	Contract *XFaiCoreTransactor // Generic write-only contract binding to access the raw methods on
}

// NewXFaiCore creates a new instance of XFaiCore, bound to a specific deployed contract.
func NewXFaiCore(address common.Address, backend bind.ContractBackend) (*XFaiCore, error) {
	contract, err := bindXFaiCore(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &XFaiCore{XFaiCoreCaller: XFaiCoreCaller{contract: contract}, XFaiCoreTransactor: XFaiCoreTransactor{contract: contract}, XFaiCoreFilterer: XFaiCoreFilterer{contract: contract}}, nil
}

// NewXFaiCoreCaller creates a new read-only instance of XFaiCore, bound to a specific deployed contract.
func NewXFaiCoreCaller(address common.Address, caller bind.ContractCaller) (*XFaiCoreCaller, error) {
	contract, err := bindXFaiCore(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &XFaiCoreCaller{contract: contract}, nil
}

// NewXFaiCoreTransactor creates a new write-only instance of XFaiCore, bound to a specific deployed contract.
func NewXFaiCoreTransactor(address common.Address, transactor bind.ContractTransactor) (*XFaiCoreTransactor, error) {
	contract, err := bindXFaiCore(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &XFaiCoreTransactor{contract: contract}, nil
}

// NewXFaiCoreFilterer creates a new log filterer instance of XFaiCore, bound to a specific deployed contract.
func NewXFaiCoreFilterer(address common.Address, filterer bind.ContractFilterer) (*XFaiCoreFilterer, error) {
	contract, err := bindXFaiCore(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &XFaiCoreFilterer{contract: contract}, nil
}

// bindXFaiCore binds a generic wrapper to an already deployed contract.
func bindXFaiCore(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := XFaiCoreMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_XFaiCore *XFaiCoreRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _XFaiCore.Contract.XFaiCoreCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_XFaiCore *XFaiCoreRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XFaiCore.Contract.XFaiCoreTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_XFaiCore *XFaiCoreRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _XFaiCore.Contract.XFaiCoreTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_XFaiCore *XFaiCoreCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _XFaiCore.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_XFaiCore *XFaiCoreTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XFaiCore.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_XFaiCore *XFaiCoreTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _XFaiCore.Contract.contract.Transact(opts, method, params...)
}

// GetTotalFee is a free data retrieval call binding the contract method 0x7ae316d0.
//
// Solidity: function getTotalFee() view returns(uint256)
func (_XFaiCore *XFaiCoreCaller) GetTotalFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XFaiCore.contract.Call(opts, &out, "getTotalFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalFee is a free data retrieval call binding the contract method 0x7ae316d0.
//
// Solidity: function getTotalFee() view returns(uint256)
func (_XFaiCore *XFaiCoreSession) GetTotalFee() (*big.Int, error) {
	return _XFaiCore.Contract.GetTotalFee(&_XFaiCore.CallOpts)
}

// GetTotalFee is a free data retrieval call binding the contract method 0x7ae316d0.
//
// Solidity: function getTotalFee() view returns(uint256)
func (_XFaiCore *XFaiCoreCallerSession) GetTotalFee() (*big.Int, error) {
	return _XFaiCore.Contract.GetTotalFee(&_XFaiCore.CallOpts)
}

// InfinityNFTFee is a free data retrieval call binding the contract method 0x917c060e.
//
// Solidity: function infinityNFTFee() view returns(uint256)
func (_XFaiCore *XFaiCoreCaller) InfinityNFTFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XFaiCore.contract.Call(opts, &out, "infinityNFTFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// InfinityNFTFee is a free data retrieval call binding the contract method 0x917c060e.
//
// Solidity: function infinityNFTFee() view returns(uint256)
func (_XFaiCore *XFaiCoreSession) InfinityNFTFee() (*big.Int, error) {
	return _XFaiCore.Contract.InfinityNFTFee(&_XFaiCore.CallOpts)
}

// InfinityNFTFee is a free data retrieval call binding the contract method 0x917c060e.
//
// Solidity: function infinityNFTFee() view returns(uint256)
func (_XFaiCore *XFaiCoreCallerSession) InfinityNFTFee() (*big.Int, error) {
	return _XFaiCore.Contract.InfinityNFTFee(&_XFaiCore.CallOpts)
}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_XFaiCore *XFaiCoreCaller) LpFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XFaiCore.contract.Call(opts, &out, "lpFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_XFaiCore *XFaiCoreSession) LpFee() (*big.Int, error) {
	return _XFaiCore.Contract.LpFee(&_XFaiCore.CallOpts)
}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_XFaiCore *XFaiCoreCallerSession) LpFee() (*big.Int, error) {
	return _XFaiCore.Contract.LpFee(&_XFaiCore.CallOpts)
}

// Burn is a paid mutator transaction binding the contract method 0x45a11cec.
//
// Solidity: function burn(address _token0, address _token1, address _to) returns(uint256 amount0Out, uint256 amount1Out)
func (_XFaiCore *XFaiCoreTransactor) Burn(opts *bind.TransactOpts, _token0 common.Address, _token1 common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "burn", _token0, _token1, _to)
}

// Burn is a paid mutator transaction binding the contract method 0x45a11cec.
//
// Solidity: function burn(address _token0, address _token1, address _to) returns(uint256 amount0Out, uint256 amount1Out)
func (_XFaiCore *XFaiCoreSession) Burn(_token0 common.Address, _token1 common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Burn(&_XFaiCore.TransactOpts, _token0, _token1, _to)
}

// Burn is a paid mutator transaction binding the contract method 0x45a11cec.
//
// Solidity: function burn(address _token0, address _token1, address _to) returns(uint256 amount0Out, uint256 amount1Out)
func (_XFaiCore *XFaiCoreTransactorSession) Burn(_token0 common.Address, _token1 common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Burn(&_XFaiCore.TransactOpts, _token0, _token1, _to)
}

// ChangeInfinityNFTFee is a paid mutator transaction binding the contract method 0x9246f76a.
//
// Solidity: function changeInfinityNFTFee(uint256 _newLnftFee) returns()
func (_XFaiCore *XFaiCoreTransactor) ChangeInfinityNFTFee(opts *bind.TransactOpts, _newLnftFee *big.Int) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "changeInfinityNFTFee", _newLnftFee)
}

// ChangeInfinityNFTFee is a paid mutator transaction binding the contract method 0x9246f76a.
//
// Solidity: function changeInfinityNFTFee(uint256 _newLnftFee) returns()
func (_XFaiCore *XFaiCoreSession) ChangeInfinityNFTFee(_newLnftFee *big.Int) (*types.Transaction, error) {
	return _XFaiCore.Contract.ChangeInfinityNFTFee(&_XFaiCore.TransactOpts, _newLnftFee)
}

// ChangeInfinityNFTFee is a paid mutator transaction binding the contract method 0x9246f76a.
//
// Solidity: function changeInfinityNFTFee(uint256 _newLnftFee) returns()
func (_XFaiCore *XFaiCoreTransactorSession) ChangeInfinityNFTFee(_newLnftFee *big.Int) (*types.Transaction, error) {
	return _XFaiCore.Contract.ChangeInfinityNFTFee(&_XFaiCore.TransactOpts, _newLnftFee)
}

// ChangeLpFee is a paid mutator transaction binding the contract method 0x890305d3.
//
// Solidity: function changeLpFee(uint256 _newLpFee) returns()
func (_XFaiCore *XFaiCoreTransactor) ChangeLpFee(opts *bind.TransactOpts, _newLpFee *big.Int) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "changeLpFee", _newLpFee)
}

// ChangeLpFee is a paid mutator transaction binding the contract method 0x890305d3.
//
// Solidity: function changeLpFee(uint256 _newLpFee) returns()
func (_XFaiCore *XFaiCoreSession) ChangeLpFee(_newLpFee *big.Int) (*types.Transaction, error) {
	return _XFaiCore.Contract.ChangeLpFee(&_XFaiCore.TransactOpts, _newLpFee)
}

// ChangeLpFee is a paid mutator transaction binding the contract method 0x890305d3.
//
// Solidity: function changeLpFee(uint256 _newLpFee) returns()
func (_XFaiCore *XFaiCoreTransactorSession) ChangeLpFee(_newLpFee *big.Int) (*types.Transaction, error) {
	return _XFaiCore.Contract.ChangeLpFee(&_XFaiCore.TransactOpts, _newLpFee)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xf859ddd7.
//
// Solidity: function flashLoan(address _token, uint256 _tokenAmount, uint256 _wethAmount, address _to, bytes _data) returns()
func (_XFaiCore *XFaiCoreTransactor) FlashLoan(opts *bind.TransactOpts, _token common.Address, _tokenAmount *big.Int, _wethAmount *big.Int, _to common.Address, _data []byte) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "flashLoan", _token, _tokenAmount, _wethAmount, _to, _data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xf859ddd7.
//
// Solidity: function flashLoan(address _token, uint256 _tokenAmount, uint256 _wethAmount, address _to, bytes _data) returns()
func (_XFaiCore *XFaiCoreSession) FlashLoan(_token common.Address, _tokenAmount *big.Int, _wethAmount *big.Int, _to common.Address, _data []byte) (*types.Transaction, error) {
	return _XFaiCore.Contract.FlashLoan(&_XFaiCore.TransactOpts, _token, _tokenAmount, _wethAmount, _to, _data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xf859ddd7.
//
// Solidity: function flashLoan(address _token, uint256 _tokenAmount, uint256 _wethAmount, address _to, bytes _data) returns()
func (_XFaiCore *XFaiCoreTransactorSession) FlashLoan(_token common.Address, _tokenAmount *big.Int, _wethAmount *big.Int, _to common.Address, _data []byte) (*types.Transaction, error) {
	return _XFaiCore.Contract.FlashLoan(&_XFaiCore.TransactOpts, _token, _tokenAmount, _wethAmount, _to, _data)
}

// Mint is a paid mutator transaction binding the contract method 0xee1fe2ad.
//
// Solidity: function mint(address _token, address _to) returns(uint256 liquidity)
func (_XFaiCore *XFaiCoreTransactor) Mint(opts *bind.TransactOpts, _token common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "mint", _token, _to)
}

// Mint is a paid mutator transaction binding the contract method 0xee1fe2ad.
//
// Solidity: function mint(address _token, address _to) returns(uint256 liquidity)
func (_XFaiCore *XFaiCoreSession) Mint(_token common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Mint(&_XFaiCore.TransactOpts, _token, _to)
}

// Mint is a paid mutator transaction binding the contract method 0xee1fe2ad.
//
// Solidity: function mint(address _token, address _to) returns(uint256 liquidity)
func (_XFaiCore *XFaiCoreTransactorSession) Mint(_token common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Mint(&_XFaiCore.TransactOpts, _token, _to)
}

// Pause is a paid mutator transaction binding the contract method 0x02329a29.
//
// Solidity: function pause(bool _p) returns()
func (_XFaiCore *XFaiCoreTransactor) Pause(opts *bind.TransactOpts, _p bool) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "pause", _p)
}

// Pause is a paid mutator transaction binding the contract method 0x02329a29.
//
// Solidity: function pause(bool _p) returns()
func (_XFaiCore *XFaiCoreSession) Pause(_p bool) (*types.Transaction, error) {
	return _XFaiCore.Contract.Pause(&_XFaiCore.TransactOpts, _p)
}

// Pause is a paid mutator transaction binding the contract method 0x02329a29.
//
// Solidity: function pause(bool _p) returns()
func (_XFaiCore *XFaiCoreTransactorSession) Pause(_p bool) (*types.Transaction, error) {
	return _XFaiCore.Contract.Pause(&_XFaiCore.TransactOpts, _p)
}

// Skim is a paid mutator transaction binding the contract method 0x712b772f.
//
// Solidity: function skim(address _token, address _to) returns()
func (_XFaiCore *XFaiCoreTransactor) Skim(opts *bind.TransactOpts, _token common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "skim", _token, _to)
}

// Skim is a paid mutator transaction binding the contract method 0x712b772f.
//
// Solidity: function skim(address _token, address _to) returns()
func (_XFaiCore *XFaiCoreSession) Skim(_token common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Skim(&_XFaiCore.TransactOpts, _token, _to)
}

// Skim is a paid mutator transaction binding the contract method 0x712b772f.
//
// Solidity: function skim(address _token, address _to) returns()
func (_XFaiCore *XFaiCoreTransactorSession) Skim(_token common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Skim(&_XFaiCore.TransactOpts, _token, _to)
}

// Swap is a paid mutator transaction binding the contract method 0x93316212.
//
// Solidity: function swap(address _token0, address _token1, address _to) returns(uint256 amount0In, uint256 amount1Out)
func (_XFaiCore *XFaiCoreTransactor) Swap(opts *bind.TransactOpts, _token0 common.Address, _token1 common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "swap", _token0, _token1, _to)
}

// Swap is a paid mutator transaction binding the contract method 0x93316212.
//
// Solidity: function swap(address _token0, address _token1, address _to) returns(uint256 amount0In, uint256 amount1Out)
func (_XFaiCore *XFaiCoreSession) Swap(_token0 common.Address, _token1 common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Swap(&_XFaiCore.TransactOpts, _token0, _token1, _to)
}

// Swap is a paid mutator transaction binding the contract method 0x93316212.
//
// Solidity: function swap(address _token0, address _token1, address _to) returns(uint256 amount0In, uint256 amount1Out)
func (_XFaiCore *XFaiCoreTransactorSession) Swap(_token0 common.Address, _token1 common.Address, _to common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Swap(&_XFaiCore.TransactOpts, _token0, _token1, _to)
}

// Sync is a paid mutator transaction binding the contract method 0xa5841194.
//
// Solidity: function sync(address _token) returns()
func (_XFaiCore *XFaiCoreTransactor) Sync(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _XFaiCore.contract.Transact(opts, "sync", _token)
}

// Sync is a paid mutator transaction binding the contract method 0xa5841194.
//
// Solidity: function sync(address _token) returns()
func (_XFaiCore *XFaiCoreSession) Sync(_token common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Sync(&_XFaiCore.TransactOpts, _token)
}

// Sync is a paid mutator transaction binding the contract method 0xa5841194.
//
// Solidity: function sync(address _token) returns()
func (_XFaiCore *XFaiCoreTransactorSession) Sync(_token common.Address) (*types.Transaction, error) {
	return _XFaiCore.Contract.Sync(&_XFaiCore.TransactOpts, _token)
}

// XFaiCoreBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the XFaiCore contract.
type XFaiCoreBurnIterator struct {
	Event *XFaiCoreBurn // Event containing the contract specifics and raw log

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
func (it *XFaiCoreBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiCoreBurn)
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
		it.Event = new(XFaiCoreBurn)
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
func (it *XFaiCoreBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiCoreBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiCoreBurn represents a Burn event raised by the XFaiCore contract.
type XFaiCoreBurn struct {
	Sender  common.Address
	Amount0 *big.Int
	Amount1 *big.Int
	To      common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xdccd412f0b1252819cb1fd330b93224ca42612892bb3f4f789976e6d81936496.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to)
func (_XFaiCore *XFaiCoreFilterer) FilterBurn(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*XFaiCoreBurnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _XFaiCore.contract.FilterLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &XFaiCoreBurnIterator{contract: _XFaiCore.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xdccd412f0b1252819cb1fd330b93224ca42612892bb3f4f789976e6d81936496.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to)
func (_XFaiCore *XFaiCoreFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *XFaiCoreBurn, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _XFaiCore.contract.WatchLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiCoreBurn)
				if err := _XFaiCore.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0xdccd412f0b1252819cb1fd330b93224ca42612892bb3f4f789976e6d81936496.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, address indexed to)
func (_XFaiCore *XFaiCoreFilterer) ParseBurn(log types.Log) (*XFaiCoreBurn, error) {
	event := new(XFaiCoreBurn)
	if err := _XFaiCore.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiCoreChangedOwnerIterator is returned from FilterChangedOwner and is used to iterate over the raw logs and unpacked data for ChangedOwner events raised by the XFaiCore contract.
type XFaiCoreChangedOwnerIterator struct {
	Event *XFaiCoreChangedOwner // Event containing the contract specifics and raw log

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
func (it *XFaiCoreChangedOwnerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiCoreChangedOwner)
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
		it.Event = new(XFaiCoreChangedOwner)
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
func (it *XFaiCoreChangedOwnerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiCoreChangedOwnerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiCoreChangedOwner represents a ChangedOwner event raised by the XFaiCore contract.
type XFaiCoreChangedOwner struct {
	Owner common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterChangedOwner is a free log retrieval operation binding the contract event 0xa701229f4b9ddf00aa1c7228d248e6320ee7c581d856ddfba036e73947cd0d13.
//
// Solidity: event ChangedOwner(address indexed owner)
func (_XFaiCore *XFaiCoreFilterer) FilterChangedOwner(opts *bind.FilterOpts, owner []common.Address) (*XFaiCoreChangedOwnerIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _XFaiCore.contract.FilterLogs(opts, "ChangedOwner", ownerRule)
	if err != nil {
		return nil, err
	}
	return &XFaiCoreChangedOwnerIterator{contract: _XFaiCore.contract, event: "ChangedOwner", logs: logs, sub: sub}, nil
}

// WatchChangedOwner is a free log subscription operation binding the contract event 0xa701229f4b9ddf00aa1c7228d248e6320ee7c581d856ddfba036e73947cd0d13.
//
// Solidity: event ChangedOwner(address indexed owner)
func (_XFaiCore *XFaiCoreFilterer) WatchChangedOwner(opts *bind.WatchOpts, sink chan<- *XFaiCoreChangedOwner, owner []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _XFaiCore.contract.WatchLogs(opts, "ChangedOwner", ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiCoreChangedOwner)
				if err := _XFaiCore.contract.UnpackLog(event, "ChangedOwner", log); err != nil {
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
func (_XFaiCore *XFaiCoreFilterer) ParseChangedOwner(log types.Log) (*XFaiCoreChangedOwner, error) {
	event := new(XFaiCoreChangedOwner)
	if err := _XFaiCore.contract.UnpackLog(event, "ChangedOwner", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiCoreFlashLoanIterator is returned from FilterFlashLoan and is used to iterate over the raw logs and unpacked data for FlashLoan events raised by the XFaiCore contract.
type XFaiCoreFlashLoanIterator struct {
	Event *XFaiCoreFlashLoan // Event containing the contract specifics and raw log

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
func (it *XFaiCoreFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiCoreFlashLoan)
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
		it.Event = new(XFaiCoreFlashLoan)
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
func (it *XFaiCoreFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiCoreFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiCoreFlashLoan represents a FlashLoan event raised by the XFaiCore contract.
type XFaiCoreFlashLoan struct {
	Sender      common.Address
	TokenAmount *big.Int
	WethAmount  *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFlashLoan is a free log retrieval operation binding the contract event 0x31aaad38f00845a242d16ae90d7bd72fc68f0e22581470f9dc0de241210c2886.
//
// Solidity: event FlashLoan(address indexed sender, uint256 tokenAmount, uint256 wethAmount)
func (_XFaiCore *XFaiCoreFilterer) FilterFlashLoan(opts *bind.FilterOpts, sender []common.Address) (*XFaiCoreFlashLoanIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _XFaiCore.contract.FilterLogs(opts, "FlashLoan", senderRule)
	if err != nil {
		return nil, err
	}
	return &XFaiCoreFlashLoanIterator{contract: _XFaiCore.contract, event: "FlashLoan", logs: logs, sub: sub}, nil
}

// WatchFlashLoan is a free log subscription operation binding the contract event 0x31aaad38f00845a242d16ae90d7bd72fc68f0e22581470f9dc0de241210c2886.
//
// Solidity: event FlashLoan(address indexed sender, uint256 tokenAmount, uint256 wethAmount)
func (_XFaiCore *XFaiCoreFilterer) WatchFlashLoan(opts *bind.WatchOpts, sink chan<- *XFaiCoreFlashLoan, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _XFaiCore.contract.WatchLogs(opts, "FlashLoan", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiCoreFlashLoan)
				if err := _XFaiCore.contract.UnpackLog(event, "FlashLoan", log); err != nil {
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

// ParseFlashLoan is a log parse operation binding the contract event 0x31aaad38f00845a242d16ae90d7bd72fc68f0e22581470f9dc0de241210c2886.
//
// Solidity: event FlashLoan(address indexed sender, uint256 tokenAmount, uint256 wethAmount)
func (_XFaiCore *XFaiCoreFilterer) ParseFlashLoan(log types.Log) (*XFaiCoreFlashLoan, error) {
	event := new(XFaiCoreFlashLoan)
	if err := _XFaiCore.contract.UnpackLog(event, "FlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiCoreInfinityNFTFeeChangeIterator is returned from FilterInfinityNFTFeeChange and is used to iterate over the raw logs and unpacked data for InfinityNFTFeeChange events raised by the XFaiCore contract.
type XFaiCoreInfinityNFTFeeChangeIterator struct {
	Event *XFaiCoreInfinityNFTFeeChange // Event containing the contract specifics and raw log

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
func (it *XFaiCoreInfinityNFTFeeChangeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiCoreInfinityNFTFeeChange)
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
		it.Event = new(XFaiCoreInfinityNFTFeeChange)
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
func (it *XFaiCoreInfinityNFTFeeChangeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiCoreInfinityNFTFeeChangeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiCoreInfinityNFTFeeChange represents a InfinityNFTFeeChange event raised by the XFaiCore contract.
type XFaiCoreInfinityNFTFeeChange struct {
	NewFee *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterInfinityNFTFeeChange is a free log retrieval operation binding the contract event 0x16614206cdcb6d0d0b4c49641090b66d8bb3a213d268188947929d52c1899048.
//
// Solidity: event InfinityNFTFeeChange(uint256 newFee)
func (_XFaiCore *XFaiCoreFilterer) FilterInfinityNFTFeeChange(opts *bind.FilterOpts) (*XFaiCoreInfinityNFTFeeChangeIterator, error) {

	logs, sub, err := _XFaiCore.contract.FilterLogs(opts, "InfinityNFTFeeChange")
	if err != nil {
		return nil, err
	}
	return &XFaiCoreInfinityNFTFeeChangeIterator{contract: _XFaiCore.contract, event: "InfinityNFTFeeChange", logs: logs, sub: sub}, nil
}

// WatchInfinityNFTFeeChange is a free log subscription operation binding the contract event 0x16614206cdcb6d0d0b4c49641090b66d8bb3a213d268188947929d52c1899048.
//
// Solidity: event InfinityNFTFeeChange(uint256 newFee)
func (_XFaiCore *XFaiCoreFilterer) WatchInfinityNFTFeeChange(opts *bind.WatchOpts, sink chan<- *XFaiCoreInfinityNFTFeeChange) (event.Subscription, error) {

	logs, sub, err := _XFaiCore.contract.WatchLogs(opts, "InfinityNFTFeeChange")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiCoreInfinityNFTFeeChange)
				if err := _XFaiCore.contract.UnpackLog(event, "InfinityNFTFeeChange", log); err != nil {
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

// ParseInfinityNFTFeeChange is a log parse operation binding the contract event 0x16614206cdcb6d0d0b4c49641090b66d8bb3a213d268188947929d52c1899048.
//
// Solidity: event InfinityNFTFeeChange(uint256 newFee)
func (_XFaiCore *XFaiCoreFilterer) ParseInfinityNFTFeeChange(log types.Log) (*XFaiCoreInfinityNFTFeeChange, error) {
	event := new(XFaiCoreInfinityNFTFeeChange)
	if err := _XFaiCore.contract.UnpackLog(event, "InfinityNFTFeeChange", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiCoreLpFeeChangeIterator is returned from FilterLpFeeChange and is used to iterate over the raw logs and unpacked data for LpFeeChange events raised by the XFaiCore contract.
type XFaiCoreLpFeeChangeIterator struct {
	Event *XFaiCoreLpFeeChange // Event containing the contract specifics and raw log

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
func (it *XFaiCoreLpFeeChangeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiCoreLpFeeChange)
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
		it.Event = new(XFaiCoreLpFeeChange)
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
func (it *XFaiCoreLpFeeChangeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiCoreLpFeeChangeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiCoreLpFeeChange represents a LpFeeChange event raised by the XFaiCore contract.
type XFaiCoreLpFeeChange struct {
	NewFee *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLpFeeChange is a free log retrieval operation binding the contract event 0x6dd92a0ab9d55ea4d1c74eccd145752cd4a8b993732f2b1ba98a9c2a674cc17a.
//
// Solidity: event LpFeeChange(uint256 newFee)
func (_XFaiCore *XFaiCoreFilterer) FilterLpFeeChange(opts *bind.FilterOpts) (*XFaiCoreLpFeeChangeIterator, error) {

	logs, sub, err := _XFaiCore.contract.FilterLogs(opts, "LpFeeChange")
	if err != nil {
		return nil, err
	}
	return &XFaiCoreLpFeeChangeIterator{contract: _XFaiCore.contract, event: "LpFeeChange", logs: logs, sub: sub}, nil
}

// WatchLpFeeChange is a free log subscription operation binding the contract event 0x6dd92a0ab9d55ea4d1c74eccd145752cd4a8b993732f2b1ba98a9c2a674cc17a.
//
// Solidity: event LpFeeChange(uint256 newFee)
func (_XFaiCore *XFaiCoreFilterer) WatchLpFeeChange(opts *bind.WatchOpts, sink chan<- *XFaiCoreLpFeeChange) (event.Subscription, error) {

	logs, sub, err := _XFaiCore.contract.WatchLogs(opts, "LpFeeChange")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiCoreLpFeeChange)
				if err := _XFaiCore.contract.UnpackLog(event, "LpFeeChange", log); err != nil {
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

// ParseLpFeeChange is a log parse operation binding the contract event 0x6dd92a0ab9d55ea4d1c74eccd145752cd4a8b993732f2b1ba98a9c2a674cc17a.
//
// Solidity: event LpFeeChange(uint256 newFee)
func (_XFaiCore *XFaiCoreFilterer) ParseLpFeeChange(log types.Log) (*XFaiCoreLpFeeChange, error) {
	event := new(XFaiCoreLpFeeChange)
	if err := _XFaiCore.contract.UnpackLog(event, "LpFeeChange", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiCoreMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the XFaiCore contract.
type XFaiCoreMintIterator struct {
	Event *XFaiCoreMint // Event containing the contract specifics and raw log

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
func (it *XFaiCoreMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiCoreMint)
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
		it.Event = new(XFaiCoreMint)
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
func (it *XFaiCoreMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiCoreMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiCoreMint represents a Mint event raised by the XFaiCore contract.
type XFaiCoreMint struct {
	Sender    common.Address
	Liquidity *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed sender, uint256 liquidity)
func (_XFaiCore *XFaiCoreFilterer) FilterMint(opts *bind.FilterOpts, sender []common.Address) (*XFaiCoreMintIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _XFaiCore.contract.FilterLogs(opts, "Mint", senderRule)
	if err != nil {
		return nil, err
	}
	return &XFaiCoreMintIterator{contract: _XFaiCore.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed sender, uint256 liquidity)
func (_XFaiCore *XFaiCoreFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *XFaiCoreMint, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _XFaiCore.contract.WatchLogs(opts, "Mint", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiCoreMint)
				if err := _XFaiCore.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0x0f6798a560793a54c3bcfe86a93cde1e73087d944c0ea20544137d4121396885.
//
// Solidity: event Mint(address indexed sender, uint256 liquidity)
func (_XFaiCore *XFaiCoreFilterer) ParseMint(log types.Log) (*XFaiCoreMint, error) {
	event := new(XFaiCoreMint)
	if err := _XFaiCore.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiCorePausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the XFaiCore contract.
type XFaiCorePausedIterator struct {
	Event *XFaiCorePaused // Event containing the contract specifics and raw log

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
func (it *XFaiCorePausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiCorePaused)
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
		it.Event = new(XFaiCorePaused)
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
func (it *XFaiCorePausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiCorePausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiCorePaused represents a Paused event raised by the XFaiCore contract.
type XFaiCorePaused struct {
	P   bool
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x0e2fb031ee032dc02d8011dc50b816eb450cf856abd8261680dac74f72165bd2.
//
// Solidity: event Paused(bool p)
func (_XFaiCore *XFaiCoreFilterer) FilterPaused(opts *bind.FilterOpts) (*XFaiCorePausedIterator, error) {

	logs, sub, err := _XFaiCore.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &XFaiCorePausedIterator{contract: _XFaiCore.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x0e2fb031ee032dc02d8011dc50b816eb450cf856abd8261680dac74f72165bd2.
//
// Solidity: event Paused(bool p)
func (_XFaiCore *XFaiCoreFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *XFaiCorePaused) (event.Subscription, error) {

	logs, sub, err := _XFaiCore.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiCorePaused)
				if err := _XFaiCore.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x0e2fb031ee032dc02d8011dc50b816eb450cf856abd8261680dac74f72165bd2.
//
// Solidity: event Paused(bool p)
func (_XFaiCore *XFaiCoreFilterer) ParsePaused(log types.Log) (*XFaiCorePaused, error) {
	event := new(XFaiCorePaused)
	if err := _XFaiCore.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XFaiCoreSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the XFaiCore contract.
type XFaiCoreSwapIterator struct {
	Event *XFaiCoreSwap // Event containing the contract specifics and raw log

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
func (it *XFaiCoreSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XFaiCoreSwap)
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
		it.Event = new(XFaiCoreSwap)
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
func (it *XFaiCoreSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XFaiCoreSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XFaiCoreSwap represents a Swap event raised by the XFaiCore contract.
type XFaiCoreSwap struct {
	Sender common.Address
	Input  *big.Int
	Output *big.Int
	To     common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x2a9237ff5aa599ef4c5ee4b1142b53429d5755e2685fe6288b2e3320202115f5.
//
// Solidity: event Swap(address indexed sender, uint256 input, uint256 output, address indexed to)
func (_XFaiCore *XFaiCoreFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*XFaiCoreSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _XFaiCore.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &XFaiCoreSwapIterator{contract: _XFaiCore.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x2a9237ff5aa599ef4c5ee4b1142b53429d5755e2685fe6288b2e3320202115f5.
//
// Solidity: event Swap(address indexed sender, uint256 input, uint256 output, address indexed to)
func (_XFaiCore *XFaiCoreFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *XFaiCoreSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _XFaiCore.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XFaiCoreSwap)
				if err := _XFaiCore.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x2a9237ff5aa599ef4c5ee4b1142b53429d5755e2685fe6288b2e3320202115f5.
//
// Solidity: event Swap(address indexed sender, uint256 input, uint256 output, address indexed to)
func (_XFaiCore *XFaiCoreFilterer) ParseSwap(log types.Log) (*XFaiCoreSwap, error) {
	event := new(XFaiCoreSwap)
	if err := _XFaiCore.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
