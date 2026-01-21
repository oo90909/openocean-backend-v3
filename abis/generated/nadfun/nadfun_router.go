// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package nadfun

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

// IBondingCurveRouterBuyParams is an auto generated low-level Go binding around an user-defined struct.
type IBondingCurveRouterBuyParams struct {
	AmountOutMin *big.Int
	Token        common.Address
	To           common.Address
	Deadline     *big.Int
}

// IBondingCurveRouterSellParams is an auto generated low-level Go binding around an user-defined struct.
type IBondingCurveRouterSellParams struct {
	AmountIn     *big.Int
	AmountOutMin *big.Int
	Token        common.Address
	To           common.Address
	Deadline     *big.Int
}

// NadFunRouterMetaData contains all meta data concerning the NadFunRouter contract.
var NadFunRouterMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"buy\",\"inputs\":[{\"name\":\"params\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurveRouter.BuyParams\",\"components\":[{\"name\":\"amountOutMin\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"sell\",\"inputs\":[{\"name\":\"params\",\"type\":\"tuple\",\"internalType\":\"structIBondingCurveRouter.SellParams\",\"components\":[{\"name\":\"amountIn\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"amountOutMin\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"}]",
}

// NadFunRouterABI is the input ABI used to generate the binding from.
// Deprecated: Use NadFunRouterMetaData.ABI instead.
var NadFunRouterABI = NadFunRouterMetaData.ABI

// NadFunRouter is an auto generated Go binding around an Ethereum contract.
type NadFunRouter struct {
	NadFunRouterCaller     // Read-only binding to the contract
	NadFunRouterTransactor // Write-only binding to the contract
	NadFunRouterFilterer   // Log filterer for contract events
}

// NadFunRouterCaller is an auto generated read-only Go binding around an Ethereum contract.
type NadFunRouterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunRouterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type NadFunRouterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunRouterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type NadFunRouterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunRouterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type NadFunRouterSession struct {
	Contract     *NadFunRouter     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// NadFunRouterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type NadFunRouterCallerSession struct {
	Contract *NadFunRouterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// NadFunRouterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type NadFunRouterTransactorSession struct {
	Contract     *NadFunRouterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// NadFunRouterRaw is an auto generated low-level Go binding around an Ethereum contract.
type NadFunRouterRaw struct {
	Contract *NadFunRouter // Generic contract binding to access the raw methods on
}

// NadFunRouterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type NadFunRouterCallerRaw struct {
	Contract *NadFunRouterCaller // Generic read-only contract binding to access the raw methods on
}

// NadFunRouterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type NadFunRouterTransactorRaw struct {
	Contract *NadFunRouterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewNadFunRouter creates a new instance of NadFunRouter, bound to a specific deployed contract.
func NewNadFunRouter(address common.Address, backend bind.ContractBackend) (*NadFunRouter, error) {
	contract, err := bindNadFunRouter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &NadFunRouter{NadFunRouterCaller: NadFunRouterCaller{contract: contract}, NadFunRouterTransactor: NadFunRouterTransactor{contract: contract}, NadFunRouterFilterer: NadFunRouterFilterer{contract: contract}}, nil
}

// NewNadFunRouterCaller creates a new read-only instance of NadFunRouter, bound to a specific deployed contract.
func NewNadFunRouterCaller(address common.Address, caller bind.ContractCaller) (*NadFunRouterCaller, error) {
	contract, err := bindNadFunRouter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &NadFunRouterCaller{contract: contract}, nil
}

// NewNadFunRouterTransactor creates a new write-only instance of NadFunRouter, bound to a specific deployed contract.
func NewNadFunRouterTransactor(address common.Address, transactor bind.ContractTransactor) (*NadFunRouterTransactor, error) {
	contract, err := bindNadFunRouter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &NadFunRouterTransactor{contract: contract}, nil
}

// NewNadFunRouterFilterer creates a new log filterer instance of NadFunRouter, bound to a specific deployed contract.
func NewNadFunRouterFilterer(address common.Address, filterer bind.ContractFilterer) (*NadFunRouterFilterer, error) {
	contract, err := bindNadFunRouter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &NadFunRouterFilterer{contract: contract}, nil
}

// bindNadFunRouter binds a generic wrapper to an already deployed contract.
func bindNadFunRouter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := NadFunRouterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NadFunRouter *NadFunRouterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NadFunRouter.Contract.NadFunRouterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NadFunRouter *NadFunRouterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NadFunRouter.Contract.NadFunRouterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NadFunRouter *NadFunRouterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NadFunRouter.Contract.NadFunRouterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NadFunRouter *NadFunRouterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NadFunRouter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NadFunRouter *NadFunRouterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NadFunRouter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NadFunRouter *NadFunRouterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NadFunRouter.Contract.contract.Transact(opts, method, params...)
}

// Buy is a paid mutator transaction binding the contract method 0x6df9e92b.
//
// Solidity: function buy((uint256,address,address,uint256) params) payable returns()
func (_NadFunRouter *NadFunRouterTransactor) Buy(opts *bind.TransactOpts, params IBondingCurveRouterBuyParams) (*types.Transaction, error) {
	return _NadFunRouter.contract.Transact(opts, "buy", params)
}

// Buy is a paid mutator transaction binding the contract method 0x6df9e92b.
//
// Solidity: function buy((uint256,address,address,uint256) params) payable returns()
func (_NadFunRouter *NadFunRouterSession) Buy(params IBondingCurveRouterBuyParams) (*types.Transaction, error) {
	return _NadFunRouter.Contract.Buy(&_NadFunRouter.TransactOpts, params)
}

// Buy is a paid mutator transaction binding the contract method 0x6df9e92b.
//
// Solidity: function buy((uint256,address,address,uint256) params) payable returns()
func (_NadFunRouter *NadFunRouterTransactorSession) Buy(params IBondingCurveRouterBuyParams) (*types.Transaction, error) {
	return _NadFunRouter.Contract.Buy(&_NadFunRouter.TransactOpts, params)
}

// Sell is a paid mutator transaction binding the contract method 0x5de3085d.
//
// Solidity: function sell((uint256,uint256,address,address,uint256) params) returns()
func (_NadFunRouter *NadFunRouterTransactor) Sell(opts *bind.TransactOpts, params IBondingCurveRouterSellParams) (*types.Transaction, error) {
	return _NadFunRouter.contract.Transact(opts, "sell", params)
}

// Sell is a paid mutator transaction binding the contract method 0x5de3085d.
//
// Solidity: function sell((uint256,uint256,address,address,uint256) params) returns()
func (_NadFunRouter *NadFunRouterSession) Sell(params IBondingCurveRouterSellParams) (*types.Transaction, error) {
	return _NadFunRouter.Contract.Sell(&_NadFunRouter.TransactOpts, params)
}

// Sell is a paid mutator transaction binding the contract method 0x5de3085d.
//
// Solidity: function sell((uint256,uint256,address,address,uint256) params) returns()
func (_NadFunRouter *NadFunRouterTransactorSession) Sell(params IBondingCurveRouterSellParams) (*types.Transaction, error) {
	return _NadFunRouter.Contract.Sell(&_NadFunRouter.TransactOpts, params)
}
