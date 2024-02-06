// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package hashflow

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

// IQuoteRFQTQuote is an auto generated low-level Go binding around an user-defined struct.
type IQuoteRFQTQuote struct {
	Pool                     common.Address
	ExternalAccount          common.Address
	Trader                   common.Address
	EffectiveTrader          common.Address
	BaseToken                common.Address
	QuoteToken               common.Address
	EffectiveBaseTokenAmount *big.Int
	BaseTokenAmount          *big.Int
	QuoteTokenAmount         *big.Int
	QuoteExpiry              *big.Int
	Nonce                    *big.Int
	Txid                     [32]byte
	Signature                []byte
}

// HashflowV3RouterMetaData contains all meta data concerning the HashflowV3Router contract.
var HashflowV3RouterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"externalAccount\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"effectiveTrader\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"baseToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"effectiveBaseTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"baseTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteExpiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"txid\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"}],\"internalType\":\"structIQuote.RFQTQuote\",\"name\":\"quote\",\"type\":\"tuple\"}],\"name\":\"tradeRFQT\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"}]",
}

// HashflowV3RouterABI is the input ABI used to generate the binding from.
// Deprecated: Use HashflowV3RouterMetaData.ABI instead.
var HashflowV3RouterABI = HashflowV3RouterMetaData.ABI

// HashflowV3Router is an auto generated Go binding around an Ethereum contract.
type HashflowV3Router struct {
	HashflowV3RouterCaller     // Read-only binding to the contract
	HashflowV3RouterTransactor // Write-only binding to the contract
	HashflowV3RouterFilterer   // Log filterer for contract events
}

// HashflowV3RouterCaller is an auto generated read-only Go binding around an Ethereum contract.
type HashflowV3RouterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// HashflowV3RouterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type HashflowV3RouterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// HashflowV3RouterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type HashflowV3RouterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// HashflowV3RouterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type HashflowV3RouterSession struct {
	Contract     *HashflowV3Router // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// HashflowV3RouterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type HashflowV3RouterCallerSession struct {
	Contract *HashflowV3RouterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// HashflowV3RouterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type HashflowV3RouterTransactorSession struct {
	Contract     *HashflowV3RouterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// HashflowV3RouterRaw is an auto generated low-level Go binding around an Ethereum contract.
type HashflowV3RouterRaw struct {
	Contract *HashflowV3Router // Generic contract binding to access the raw methods on
}

// HashflowV3RouterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type HashflowV3RouterCallerRaw struct {
	Contract *HashflowV3RouterCaller // Generic read-only contract binding to access the raw methods on
}

// HashflowV3RouterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type HashflowV3RouterTransactorRaw struct {
	Contract *HashflowV3RouterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewHashflowV3Router creates a new instance of HashflowV3Router, bound to a specific deployed contract.
func NewHashflowV3Router(address common.Address, backend bind.ContractBackend) (*HashflowV3Router, error) {
	contract, err := bindHashflowV3Router(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &HashflowV3Router{HashflowV3RouterCaller: HashflowV3RouterCaller{contract: contract}, HashflowV3RouterTransactor: HashflowV3RouterTransactor{contract: contract}, HashflowV3RouterFilterer: HashflowV3RouterFilterer{contract: contract}}, nil
}

// NewHashflowV3RouterCaller creates a new read-only instance of HashflowV3Router, bound to a specific deployed contract.
func NewHashflowV3RouterCaller(address common.Address, caller bind.ContractCaller) (*HashflowV3RouterCaller, error) {
	contract, err := bindHashflowV3Router(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &HashflowV3RouterCaller{contract: contract}, nil
}

// NewHashflowV3RouterTransactor creates a new write-only instance of HashflowV3Router, bound to a specific deployed contract.
func NewHashflowV3RouterTransactor(address common.Address, transactor bind.ContractTransactor) (*HashflowV3RouterTransactor, error) {
	contract, err := bindHashflowV3Router(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &HashflowV3RouterTransactor{contract: contract}, nil
}

// NewHashflowV3RouterFilterer creates a new log filterer instance of HashflowV3Router, bound to a specific deployed contract.
func NewHashflowV3RouterFilterer(address common.Address, filterer bind.ContractFilterer) (*HashflowV3RouterFilterer, error) {
	contract, err := bindHashflowV3Router(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &HashflowV3RouterFilterer{contract: contract}, nil
}

// bindHashflowV3Router binds a generic wrapper to an already deployed contract.
func bindHashflowV3Router(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := HashflowV3RouterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_HashflowV3Router *HashflowV3RouterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _HashflowV3Router.Contract.HashflowV3RouterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_HashflowV3Router *HashflowV3RouterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _HashflowV3Router.Contract.HashflowV3RouterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_HashflowV3Router *HashflowV3RouterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _HashflowV3Router.Contract.HashflowV3RouterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_HashflowV3Router *HashflowV3RouterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _HashflowV3Router.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_HashflowV3Router *HashflowV3RouterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _HashflowV3Router.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_HashflowV3Router *HashflowV3RouterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _HashflowV3Router.Contract.contract.Transact(opts, method, params...)
}

// TradeRFQT is a paid mutator transaction binding the contract method 0xc52ac720.
//
// Solidity: function tradeRFQT((address,address,address,address,address,address,uint256,uint256,uint256,uint256,uint256,bytes32,bytes) quote) payable returns()
func (_HashflowV3Router *HashflowV3RouterTransactor) TradeRFQT(opts *bind.TransactOpts, quote IQuoteRFQTQuote) (*types.Transaction, error) {
	return _HashflowV3Router.contract.Transact(opts, "tradeRFQT", quote)
}

// TradeRFQT is a paid mutator transaction binding the contract method 0xc52ac720.
//
// Solidity: function tradeRFQT((address,address,address,address,address,address,uint256,uint256,uint256,uint256,uint256,bytes32,bytes) quote) payable returns()
func (_HashflowV3Router *HashflowV3RouterSession) TradeRFQT(quote IQuoteRFQTQuote) (*types.Transaction, error) {
	return _HashflowV3Router.Contract.TradeRFQT(&_HashflowV3Router.TransactOpts, quote)
}

// TradeRFQT is a paid mutator transaction binding the contract method 0xc52ac720.
//
// Solidity: function tradeRFQT((address,address,address,address,address,address,uint256,uint256,uint256,uint256,uint256,bytes32,bytes) quote) payable returns()
func (_HashflowV3Router *HashflowV3RouterTransactorSession) TradeRFQT(quote IQuoteRFQTQuote) (*types.Transaction, error) {
	return _HashflowV3Router.Contract.TradeRFQT(&_HashflowV3Router.TransactOpts, quote)
}
