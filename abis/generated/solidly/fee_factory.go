// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package solidly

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

// FeeFactoryMetaData contains all meta data concerning the FeeFactory contract.
var FeeFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"stableFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"volatileFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"pairFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_stable\",\"type\":\"bool\"}],\"name\":\"getFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pair\",\"type\":\"address\"}],\"name\":\"getFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pair\",\"type\":\"address\"}],\"name\":\"getRealFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_stable\",\"type\":\"bool\"}],\"name\":\"getPairFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// FeeFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use FeeFactoryMetaData.ABI instead.
var FeeFactoryABI = FeeFactoryMetaData.ABI

// FeeFactory is an auto generated Go binding around an Ethereum contract.
type FeeFactory struct {
	FeeFactoryCaller     // Read-only binding to the contract
	FeeFactoryTransactor // Write-only binding to the contract
	FeeFactoryFilterer   // Log filterer for contract events
}

// FeeFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type FeeFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FeeFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FeeFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FeeFactorySession struct {
	Contract     *FeeFactory       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FeeFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FeeFactoryCallerSession struct {
	Contract *FeeFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// FeeFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FeeFactoryTransactorSession struct {
	Contract     *FeeFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// FeeFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type FeeFactoryRaw struct {
	Contract *FeeFactory // Generic contract binding to access the raw methods on
}

// FeeFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FeeFactoryCallerRaw struct {
	Contract *FeeFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// FeeFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FeeFactoryTransactorRaw struct {
	Contract *FeeFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFeeFactory creates a new instance of FeeFactory, bound to a specific deployed contract.
func NewFeeFactory(address common.Address, backend bind.ContractBackend) (*FeeFactory, error) {
	contract, err := bindFeeFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FeeFactory{FeeFactoryCaller: FeeFactoryCaller{contract: contract}, FeeFactoryTransactor: FeeFactoryTransactor{contract: contract}, FeeFactoryFilterer: FeeFactoryFilterer{contract: contract}}, nil
}

// NewFeeFactoryCaller creates a new read-only instance of FeeFactory, bound to a specific deployed contract.
func NewFeeFactoryCaller(address common.Address, caller bind.ContractCaller) (*FeeFactoryCaller, error) {
	contract, err := bindFeeFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FeeFactoryCaller{contract: contract}, nil
}

// NewFeeFactoryTransactor creates a new write-only instance of FeeFactory, bound to a specific deployed contract.
func NewFeeFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*FeeFactoryTransactor, error) {
	contract, err := bindFeeFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FeeFactoryTransactor{contract: contract}, nil
}

// NewFeeFactoryFilterer creates a new log filterer instance of FeeFactory, bound to a specific deployed contract.
func NewFeeFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*FeeFactoryFilterer, error) {
	contract, err := bindFeeFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FeeFactoryFilterer{contract: contract}, nil
}

// bindFeeFactory binds a generic wrapper to an already deployed contract.
func bindFeeFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FeeFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeeFactory *FeeFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeeFactory.Contract.FeeFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeeFactory *FeeFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeeFactory.Contract.FeeFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeeFactory *FeeFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeeFactory.Contract.FeeFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeeFactory *FeeFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeeFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeeFactory *FeeFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeeFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeeFactory *FeeFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeeFactory.Contract.contract.Transact(opts, method, params...)
}

// GetFee is a free data retrieval call binding the contract method 0xcc56b2c5.
//
// Solidity: function getFee(address pool, bool _stable) view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) GetFee(opts *bind.CallOpts, pool common.Address, _stable bool) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "getFee", pool, _stable)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFee is a free data retrieval call binding the contract method 0xcc56b2c5.
//
// Solidity: function getFee(address pool, bool _stable) view returns(uint256)
func (_FeeFactory *FeeFactorySession) GetFee(pool common.Address, _stable bool) (*big.Int, error) {
	return _FeeFactory.Contract.GetFee(&_FeeFactory.CallOpts, pool, _stable)
}

// GetFee is a free data retrieval call binding the contract method 0xcc56b2c5.
//
// Solidity: function getFee(address pool, bool _stable) view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) GetFee(pool common.Address, _stable bool) (*big.Int, error) {
	return _FeeFactory.Contract.GetFee(&_FeeFactory.CallOpts, pool, _stable)
}

// GetFee0 is a free data retrieval call binding the contract method 0xb88c9148.
//
// Solidity: function getFee(address _pair) view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) GetFee0(opts *bind.CallOpts, _pair common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "getFee0", _pair)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFee0 is a free data retrieval call binding the contract method 0xb88c9148.
//
// Solidity: function getFee(address _pair) view returns(uint256)
func (_FeeFactory *FeeFactorySession) GetFee0(_pair common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.GetFee0(&_FeeFactory.CallOpts, _pair)
}

// GetFee0 is a free data retrieval call binding the contract method 0xb88c9148.
//
// Solidity: function getFee(address _pair) view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) GetFee0(_pair common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.GetFee0(&_FeeFactory.CallOpts, _pair)
}

// GetPairFee is a free data retrieval call binding the contract method 0xae07f627.
//
// Solidity: function getPairFee(address pair, bool _stable) view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) GetPairFee(opts *bind.CallOpts, pair common.Address, _stable bool) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "getPairFee", pair, _stable)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPairFee is a free data retrieval call binding the contract method 0xae07f627.
//
// Solidity: function getPairFee(address pair, bool _stable) view returns(uint256)
func (_FeeFactory *FeeFactorySession) GetPairFee(pair common.Address, _stable bool) (*big.Int, error) {
	return _FeeFactory.Contract.GetPairFee(&_FeeFactory.CallOpts, pair, _stable)
}

// GetPairFee is a free data retrieval call binding the contract method 0xae07f627.
//
// Solidity: function getPairFee(address pair, bool _stable) view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) GetPairFee(pair common.Address, _stable bool) (*big.Int, error) {
	return _FeeFactory.Contract.GetPairFee(&_FeeFactory.CallOpts, pair, _stable)
}

// GetRealFee is a free data retrieval call binding the contract method 0x6652f0bf.
//
// Solidity: function getRealFee(address _pair) view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) GetRealFee(opts *bind.CallOpts, _pair common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "getRealFee", _pair)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRealFee is a free data retrieval call binding the contract method 0x6652f0bf.
//
// Solidity: function getRealFee(address _pair) view returns(uint256)
func (_FeeFactory *FeeFactorySession) GetRealFee(_pair common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.GetRealFee(&_FeeFactory.CallOpts, _pair)
}

// GetRealFee is a free data retrieval call binding the contract method 0x6652f0bf.
//
// Solidity: function getRealFee(address _pair) view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) GetRealFee(_pair common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.GetRealFee(&_FeeFactory.CallOpts, _pair)
}

// PairFee is a free data retrieval call binding the contract method 0x841fa66b.
//
// Solidity: function pairFee(address ) view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) PairFee(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "pairFee", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PairFee is a free data retrieval call binding the contract method 0x841fa66b.
//
// Solidity: function pairFee(address ) view returns(uint256)
func (_FeeFactory *FeeFactorySession) PairFee(arg0 common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.PairFee(&_FeeFactory.CallOpts, arg0)
}

// PairFee is a free data retrieval call binding the contract method 0x841fa66b.
//
// Solidity: function pairFee(address ) view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) PairFee(arg0 common.Address) (*big.Int, error) {
	return _FeeFactory.Contract.PairFee(&_FeeFactory.CallOpts, arg0)
}

// StableFee is a free data retrieval call binding the contract method 0x40bbd775.
//
// Solidity: function stableFee() view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) StableFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "stableFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// StableFee is a free data retrieval call binding the contract method 0x40bbd775.
//
// Solidity: function stableFee() view returns(uint256)
func (_FeeFactory *FeeFactorySession) StableFee() (*big.Int, error) {
	return _FeeFactory.Contract.StableFee(&_FeeFactory.CallOpts)
}

// StableFee is a free data retrieval call binding the contract method 0x40bbd775.
//
// Solidity: function stableFee() view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) StableFee() (*big.Int, error) {
	return _FeeFactory.Contract.StableFee(&_FeeFactory.CallOpts)
}

// VolatileFee is a free data retrieval call binding the contract method 0x5084ed03.
//
// Solidity: function volatileFee() view returns(uint256)
func (_FeeFactory *FeeFactoryCaller) VolatileFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _FeeFactory.contract.Call(opts, &out, "volatileFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// VolatileFee is a free data retrieval call binding the contract method 0x5084ed03.
//
// Solidity: function volatileFee() view returns(uint256)
func (_FeeFactory *FeeFactorySession) VolatileFee() (*big.Int, error) {
	return _FeeFactory.Contract.VolatileFee(&_FeeFactory.CallOpts)
}

// VolatileFee is a free data retrieval call binding the contract method 0x5084ed03.
//
// Solidity: function volatileFee() view returns(uint256)
func (_FeeFactory *FeeFactoryCallerSession) VolatileFee() (*big.Int, error) {
	return _FeeFactory.Contract.VolatileFee(&_FeeFactory.CallOpts)
}
