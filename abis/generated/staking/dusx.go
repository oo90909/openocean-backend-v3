// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package staking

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

// DusxMetaData contains all meta data concerning the Dusx contract.
var DusxMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"dusxMinted\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dusxMintCap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stablePrecision\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"getPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// DusxABI is the input ABI used to generate the binding from.
// Deprecated: Use DusxMetaData.ABI instead.
var DusxABI = DusxMetaData.ABI

// Dusx is an auto generated Go binding around an Ethereum contract.
type Dusx struct {
	DusxCaller     // Read-only binding to the contract
	DusxTransactor // Write-only binding to the contract
	DusxFilterer   // Log filterer for contract events
}

// DusxCaller is an auto generated read-only Go binding around an Ethereum contract.
type DusxCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DusxTransactor is an auto generated write-only Go binding around an Ethereum contract.
type DusxTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DusxFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type DusxFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// DusxSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type DusxSession struct {
	Contract     *Dusx             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DusxCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type DusxCallerSession struct {
	Contract *DusxCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// DusxTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type DusxTransactorSession struct {
	Contract     *DusxTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// DusxRaw is an auto generated low-level Go binding around an Ethereum contract.
type DusxRaw struct {
	Contract *Dusx // Generic contract binding to access the raw methods on
}

// DusxCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type DusxCallerRaw struct {
	Contract *DusxCaller // Generic read-only contract binding to access the raw methods on
}

// DusxTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type DusxTransactorRaw struct {
	Contract *DusxTransactor // Generic write-only contract binding to access the raw methods on
}

// NewDusx creates a new instance of Dusx, bound to a specific deployed contract.
func NewDusx(address common.Address, backend bind.ContractBackend) (*Dusx, error) {
	contract, err := bindDusx(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Dusx{DusxCaller: DusxCaller{contract: contract}, DusxTransactor: DusxTransactor{contract: contract}, DusxFilterer: DusxFilterer{contract: contract}}, nil
}

// NewDusxCaller creates a new read-only instance of Dusx, bound to a specific deployed contract.
func NewDusxCaller(address common.Address, caller bind.ContractCaller) (*DusxCaller, error) {
	contract, err := bindDusx(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &DusxCaller{contract: contract}, nil
}

// NewDusxTransactor creates a new write-only instance of Dusx, bound to a specific deployed contract.
func NewDusxTransactor(address common.Address, transactor bind.ContractTransactor) (*DusxTransactor, error) {
	contract, err := bindDusx(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &DusxTransactor{contract: contract}, nil
}

// NewDusxFilterer creates a new log filterer instance of Dusx, bound to a specific deployed contract.
func NewDusxFilterer(address common.Address, filterer bind.ContractFilterer) (*DusxFilterer, error) {
	contract, err := bindDusx(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &DusxFilterer{contract: contract}, nil
}

// bindDusx binds a generic wrapper to an already deployed contract.
func bindDusx(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := DusxMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Dusx *DusxRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Dusx.Contract.DusxCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Dusx *DusxRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Dusx.Contract.DusxTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Dusx *DusxRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Dusx.Contract.DusxTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Dusx *DusxCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Dusx.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Dusx *DusxTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Dusx.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Dusx *DusxTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Dusx.Contract.contract.Transact(opts, method, params...)
}

// DusxMintCap is a free data retrieval call binding the contract method 0xffd0ac1e.
//
// Solidity: function dusxMintCap() view returns(uint256)
func (_Dusx *DusxCaller) DusxMintCap(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Dusx.contract.Call(opts, &out, "dusxMintCap")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DusxMintCap is a free data retrieval call binding the contract method 0xffd0ac1e.
//
// Solidity: function dusxMintCap() view returns(uint256)
func (_Dusx *DusxSession) DusxMintCap() (*big.Int, error) {
	return _Dusx.Contract.DusxMintCap(&_Dusx.CallOpts)
}

// DusxMintCap is a free data retrieval call binding the contract method 0xffd0ac1e.
//
// Solidity: function dusxMintCap() view returns(uint256)
func (_Dusx *DusxCallerSession) DusxMintCap() (*big.Int, error) {
	return _Dusx.Contract.DusxMintCap(&_Dusx.CallOpts)
}

// DusxMinted is a free data retrieval call binding the contract method 0x4a8622ea.
//
// Solidity: function dusxMinted() view returns(uint256)
func (_Dusx *DusxCaller) DusxMinted(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Dusx.contract.Call(opts, &out, "dusxMinted")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DusxMinted is a free data retrieval call binding the contract method 0x4a8622ea.
//
// Solidity: function dusxMinted() view returns(uint256)
func (_Dusx *DusxSession) DusxMinted() (*big.Int, error) {
	return _Dusx.Contract.DusxMinted(&_Dusx.CallOpts)
}

// DusxMinted is a free data retrieval call binding the contract method 0x4a8622ea.
//
// Solidity: function dusxMinted() view returns(uint256)
func (_Dusx *DusxCallerSession) DusxMinted() (*big.Int, error) {
	return _Dusx.Contract.DusxMinted(&_Dusx.CallOpts)
}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address asset) view returns(uint256)
func (_Dusx *DusxCaller) GetPrice(opts *bind.CallOpts, asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Dusx.contract.Call(opts, &out, "getPrice", asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address asset) view returns(uint256)
func (_Dusx *DusxSession) GetPrice(asset common.Address) (*big.Int, error) {
	return _Dusx.Contract.GetPrice(&_Dusx.CallOpts, asset)
}

// GetPrice is a free data retrieval call binding the contract method 0x41976e09.
//
// Solidity: function getPrice(address asset) view returns(uint256)
func (_Dusx *DusxCallerSession) GetPrice(asset common.Address) (*big.Int, error) {
	return _Dusx.Contract.GetPrice(&_Dusx.CallOpts, asset)
}

// StablePrecision is a free data retrieval call binding the contract method 0x1ea8fe78.
//
// Solidity: function stablePrecision() view returns(uint256)
func (_Dusx *DusxCaller) StablePrecision(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _Dusx.contract.Call(opts, &out, "stablePrecision")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// StablePrecision is a free data retrieval call binding the contract method 0x1ea8fe78.
//
// Solidity: function stablePrecision() view returns(uint256)
func (_Dusx *DusxSession) StablePrecision() (*big.Int, error) {
	return _Dusx.Contract.StablePrecision(&_Dusx.CallOpts)
}

// StablePrecision is a free data retrieval call binding the contract method 0x1ea8fe78.
//
// Solidity: function stablePrecision() view returns(uint256)
func (_Dusx *DusxCallerSession) StablePrecision() (*big.Int, error) {
	return _Dusx.Contract.StablePrecision(&_Dusx.CallOpts)
}
