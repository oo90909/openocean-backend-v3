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

// SolidlyV3FactoryMetaData contains all meta data concerning the SolidlyV3Factory contract.
var SolidlyV3FactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"}],\"name\":\"FeeAmountEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldFeeCollector\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeCollector\",\"type\":\"address\"}],\"name\":\"FeeCollectorChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"newStatus\",\"type\":\"uint256\"}],\"name\":\"FeeSetterStatusToggled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"createPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"}],\"name\":\"enableFeeAmount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"name\":\"feeAmountTickSpacing\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeCollector\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFeeSetters\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isFeeSetter\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"parameters\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeCollector\",\"type\":\"address\"}],\"name\":\"setFeeCollector\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"setOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"addr\",\"type\":\"address\"}],\"name\":\"toggleFeeSetterStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// SolidlyV3FactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use SolidlyV3FactoryMetaData.ABI instead.
var SolidlyV3FactoryABI = SolidlyV3FactoryMetaData.ABI

// SolidlyV3Factory is an auto generated Go binding around an Ethereum contract.
type SolidlyV3Factory struct {
	SolidlyV3FactoryCaller     // Read-only binding to the contract
	SolidlyV3FactoryTransactor // Write-only binding to the contract
	SolidlyV3FactoryFilterer   // Log filterer for contract events
}

// SolidlyV3FactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type SolidlyV3FactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SolidlyV3FactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SolidlyV3FactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SolidlyV3FactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SolidlyV3FactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SolidlyV3FactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SolidlyV3FactorySession struct {
	Contract     *SolidlyV3Factory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SolidlyV3FactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SolidlyV3FactoryCallerSession struct {
	Contract *SolidlyV3FactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// SolidlyV3FactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SolidlyV3FactoryTransactorSession struct {
	Contract     *SolidlyV3FactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// SolidlyV3FactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type SolidlyV3FactoryRaw struct {
	Contract *SolidlyV3Factory // Generic contract binding to access the raw methods on
}

// SolidlyV3FactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SolidlyV3FactoryCallerRaw struct {
	Contract *SolidlyV3FactoryCaller // Generic read-only contract binding to access the raw methods on
}

// SolidlyV3FactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SolidlyV3FactoryTransactorRaw struct {
	Contract *SolidlyV3FactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSolidlyV3Factory creates a new instance of SolidlyV3Factory, bound to a specific deployed contract.
func NewSolidlyV3Factory(address common.Address, backend bind.ContractBackend) (*SolidlyV3Factory, error) {
	contract, err := bindSolidlyV3Factory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3Factory{SolidlyV3FactoryCaller: SolidlyV3FactoryCaller{contract: contract}, SolidlyV3FactoryTransactor: SolidlyV3FactoryTransactor{contract: contract}, SolidlyV3FactoryFilterer: SolidlyV3FactoryFilterer{contract: contract}}, nil
}

// NewSolidlyV3FactoryCaller creates a new read-only instance of SolidlyV3Factory, bound to a specific deployed contract.
func NewSolidlyV3FactoryCaller(address common.Address, caller bind.ContractCaller) (*SolidlyV3FactoryCaller, error) {
	contract, err := bindSolidlyV3Factory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3FactoryCaller{contract: contract}, nil
}

// NewSolidlyV3FactoryTransactor creates a new write-only instance of SolidlyV3Factory, bound to a specific deployed contract.
func NewSolidlyV3FactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*SolidlyV3FactoryTransactor, error) {
	contract, err := bindSolidlyV3Factory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3FactoryTransactor{contract: contract}, nil
}

// NewSolidlyV3FactoryFilterer creates a new log filterer instance of SolidlyV3Factory, bound to a specific deployed contract.
func NewSolidlyV3FactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*SolidlyV3FactoryFilterer, error) {
	contract, err := bindSolidlyV3Factory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3FactoryFilterer{contract: contract}, nil
}

// bindSolidlyV3Factory binds a generic wrapper to an already deployed contract.
func bindSolidlyV3Factory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SolidlyV3FactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SolidlyV3Factory *SolidlyV3FactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SolidlyV3Factory.Contract.SolidlyV3FactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SolidlyV3Factory *SolidlyV3FactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.SolidlyV3FactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SolidlyV3Factory *SolidlyV3FactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.SolidlyV3FactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SolidlyV3Factory *SolidlyV3FactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SolidlyV3Factory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SolidlyV3Factory *SolidlyV3FactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SolidlyV3Factory *SolidlyV3FactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.contract.Transact(opts, method, params...)
}

// FeeAmountTickSpacing is a free data retrieval call binding the contract method 0x22afcccb.
//
// Solidity: function feeAmountTickSpacing(uint24 ) view returns(int24)
func (_SolidlyV3Factory *SolidlyV3FactoryCaller) FeeAmountTickSpacing(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _SolidlyV3Factory.contract.Call(opts, &out, "feeAmountTickSpacing", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeAmountTickSpacing is a free data retrieval call binding the contract method 0x22afcccb.
//
// Solidity: function feeAmountTickSpacing(uint24 ) view returns(int24)
func (_SolidlyV3Factory *SolidlyV3FactorySession) FeeAmountTickSpacing(arg0 *big.Int) (*big.Int, error) {
	return _SolidlyV3Factory.Contract.FeeAmountTickSpacing(&_SolidlyV3Factory.CallOpts, arg0)
}

// FeeAmountTickSpacing is a free data retrieval call binding the contract method 0x22afcccb.
//
// Solidity: function feeAmountTickSpacing(uint24 ) view returns(int24)
func (_SolidlyV3Factory *SolidlyV3FactoryCallerSession) FeeAmountTickSpacing(arg0 *big.Int) (*big.Int, error) {
	return _SolidlyV3Factory.Contract.FeeAmountTickSpacing(&_SolidlyV3Factory.CallOpts, arg0)
}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactoryCaller) FeeCollector(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SolidlyV3Factory.contract.Call(opts, &out, "feeCollector")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactorySession) FeeCollector() (common.Address, error) {
	return _SolidlyV3Factory.Contract.FeeCollector(&_SolidlyV3Factory.CallOpts)
}

// FeeCollector is a free data retrieval call binding the contract method 0xc415b95c.
//
// Solidity: function feeCollector() view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactoryCallerSession) FeeCollector() (common.Address, error) {
	return _SolidlyV3Factory.Contract.FeeCollector(&_SolidlyV3Factory.CallOpts)
}

// GetFeeSetters is a free data retrieval call binding the contract method 0xab9fbb0a.
//
// Solidity: function getFeeSetters() view returns(address[])
func (_SolidlyV3Factory *SolidlyV3FactoryCaller) GetFeeSetters(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _SolidlyV3Factory.contract.Call(opts, &out, "getFeeSetters")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetFeeSetters is a free data retrieval call binding the contract method 0xab9fbb0a.
//
// Solidity: function getFeeSetters() view returns(address[])
func (_SolidlyV3Factory *SolidlyV3FactorySession) GetFeeSetters() ([]common.Address, error) {
	return _SolidlyV3Factory.Contract.GetFeeSetters(&_SolidlyV3Factory.CallOpts)
}

// GetFeeSetters is a free data retrieval call binding the contract method 0xab9fbb0a.
//
// Solidity: function getFeeSetters() view returns(address[])
func (_SolidlyV3Factory *SolidlyV3FactoryCallerSession) GetFeeSetters() ([]common.Address, error) {
	return _SolidlyV3Factory.Contract.GetFeeSetters(&_SolidlyV3Factory.CallOpts)
}

// GetPool is a free data retrieval call binding the contract method 0x28af8d0b.
//
// Solidity: function getPool(address , address , int24 ) view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactoryCaller) GetPool(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _SolidlyV3Factory.contract.Call(opts, &out, "getPool", arg0, arg1, arg2)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0x28af8d0b.
//
// Solidity: function getPool(address , address , int24 ) view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactorySession) GetPool(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _SolidlyV3Factory.Contract.GetPool(&_SolidlyV3Factory.CallOpts, arg0, arg1, arg2)
}

// GetPool is a free data retrieval call binding the contract method 0x28af8d0b.
//
// Solidity: function getPool(address , address , int24 ) view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactoryCallerSession) GetPool(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _SolidlyV3Factory.Contract.GetPool(&_SolidlyV3Factory.CallOpts, arg0, arg1, arg2)
}

// IsFeeSetter is a free data retrieval call binding the contract method 0xbc8520d3.
//
// Solidity: function isFeeSetter(address ) view returns(uint256)
func (_SolidlyV3Factory *SolidlyV3FactoryCaller) IsFeeSetter(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SolidlyV3Factory.contract.Call(opts, &out, "isFeeSetter", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// IsFeeSetter is a free data retrieval call binding the contract method 0xbc8520d3.
//
// Solidity: function isFeeSetter(address ) view returns(uint256)
func (_SolidlyV3Factory *SolidlyV3FactorySession) IsFeeSetter(arg0 common.Address) (*big.Int, error) {
	return _SolidlyV3Factory.Contract.IsFeeSetter(&_SolidlyV3Factory.CallOpts, arg0)
}

// IsFeeSetter is a free data retrieval call binding the contract method 0xbc8520d3.
//
// Solidity: function isFeeSetter(address ) view returns(uint256)
func (_SolidlyV3Factory *SolidlyV3FactoryCallerSession) IsFeeSetter(arg0 common.Address) (*big.Int, error) {
	return _SolidlyV3Factory.Contract.IsFeeSetter(&_SolidlyV3Factory.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SolidlyV3Factory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactorySession) Owner() (common.Address, error) {
	return _SolidlyV3Factory.Contract.Owner(&_SolidlyV3Factory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SolidlyV3Factory *SolidlyV3FactoryCallerSession) Owner() (common.Address, error) {
	return _SolidlyV3Factory.Contract.Owner(&_SolidlyV3Factory.CallOpts)
}

// Parameters is a free data retrieval call binding the contract method 0x89035730.
//
// Solidity: function parameters() view returns(address factory, address token0, address token1, uint24 fee, int24 tickSpacing)
func (_SolidlyV3Factory *SolidlyV3FactoryCaller) Parameters(opts *bind.CallOpts) (struct {
	Factory     common.Address
	Token0      common.Address
	Token1      common.Address
	Fee         *big.Int
	TickSpacing *big.Int
}, error) {
	var out []interface{}
	err := _SolidlyV3Factory.contract.Call(opts, &out, "parameters")

	outstruct := new(struct {
		Factory     common.Address
		Token0      common.Address
		Token1      common.Address
		Fee         *big.Int
		TickSpacing *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Factory = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Token0 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Token1 = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Fee = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.TickSpacing = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Parameters is a free data retrieval call binding the contract method 0x89035730.
//
// Solidity: function parameters() view returns(address factory, address token0, address token1, uint24 fee, int24 tickSpacing)
func (_SolidlyV3Factory *SolidlyV3FactorySession) Parameters() (struct {
	Factory     common.Address
	Token0      common.Address
	Token1      common.Address
	Fee         *big.Int
	TickSpacing *big.Int
}, error) {
	return _SolidlyV3Factory.Contract.Parameters(&_SolidlyV3Factory.CallOpts)
}

// Parameters is a free data retrieval call binding the contract method 0x89035730.
//
// Solidity: function parameters() view returns(address factory, address token0, address token1, uint24 fee, int24 tickSpacing)
func (_SolidlyV3Factory *SolidlyV3FactoryCallerSession) Parameters() (struct {
	Factory     common.Address
	Token0      common.Address
	Token1      common.Address
	Fee         *big.Int
	TickSpacing *big.Int
}, error) {
	return _SolidlyV3Factory.Contract.Parameters(&_SolidlyV3Factory.CallOpts)
}

// CreatePool is a paid mutator transaction binding the contract method 0xa1671295.
//
// Solidity: function createPool(address tokenA, address tokenB, uint24 fee) returns(address pool)
func (_SolidlyV3Factory *SolidlyV3FactoryTransactor) CreatePool(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address, fee *big.Int) (*types.Transaction, error) {
	return _SolidlyV3Factory.contract.Transact(opts, "createPool", tokenA, tokenB, fee)
}

// CreatePool is a paid mutator transaction binding the contract method 0xa1671295.
//
// Solidity: function createPool(address tokenA, address tokenB, uint24 fee) returns(address pool)
func (_SolidlyV3Factory *SolidlyV3FactorySession) CreatePool(tokenA common.Address, tokenB common.Address, fee *big.Int) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.CreatePool(&_SolidlyV3Factory.TransactOpts, tokenA, tokenB, fee)
}

// CreatePool is a paid mutator transaction binding the contract method 0xa1671295.
//
// Solidity: function createPool(address tokenA, address tokenB, uint24 fee) returns(address pool)
func (_SolidlyV3Factory *SolidlyV3FactoryTransactorSession) CreatePool(tokenA common.Address, tokenB common.Address, fee *big.Int) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.CreatePool(&_SolidlyV3Factory.TransactOpts, tokenA, tokenB, fee)
}

// EnableFeeAmount is a paid mutator transaction binding the contract method 0x8a7c195f.
//
// Solidity: function enableFeeAmount(uint24 fee, int24 tickSpacing) returns()
func (_SolidlyV3Factory *SolidlyV3FactoryTransactor) EnableFeeAmount(opts *bind.TransactOpts, fee *big.Int, tickSpacing *big.Int) (*types.Transaction, error) {
	return _SolidlyV3Factory.contract.Transact(opts, "enableFeeAmount", fee, tickSpacing)
}

// EnableFeeAmount is a paid mutator transaction binding the contract method 0x8a7c195f.
//
// Solidity: function enableFeeAmount(uint24 fee, int24 tickSpacing) returns()
func (_SolidlyV3Factory *SolidlyV3FactorySession) EnableFeeAmount(fee *big.Int, tickSpacing *big.Int) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.EnableFeeAmount(&_SolidlyV3Factory.TransactOpts, fee, tickSpacing)
}

// EnableFeeAmount is a paid mutator transaction binding the contract method 0x8a7c195f.
//
// Solidity: function enableFeeAmount(uint24 fee, int24 tickSpacing) returns()
func (_SolidlyV3Factory *SolidlyV3FactoryTransactorSession) EnableFeeAmount(fee *big.Int, tickSpacing *big.Int) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.EnableFeeAmount(&_SolidlyV3Factory.TransactOpts, fee, tickSpacing)
}

// SetFeeCollector is a paid mutator transaction binding the contract method 0xa42dce80.
//
// Solidity: function setFeeCollector(address _feeCollector) returns()
func (_SolidlyV3Factory *SolidlyV3FactoryTransactor) SetFeeCollector(opts *bind.TransactOpts, _feeCollector common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.contract.Transact(opts, "setFeeCollector", _feeCollector)
}

// SetFeeCollector is a paid mutator transaction binding the contract method 0xa42dce80.
//
// Solidity: function setFeeCollector(address _feeCollector) returns()
func (_SolidlyV3Factory *SolidlyV3FactorySession) SetFeeCollector(_feeCollector common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.SetFeeCollector(&_SolidlyV3Factory.TransactOpts, _feeCollector)
}

// SetFeeCollector is a paid mutator transaction binding the contract method 0xa42dce80.
//
// Solidity: function setFeeCollector(address _feeCollector) returns()
func (_SolidlyV3Factory *SolidlyV3FactoryTransactorSession) SetFeeCollector(_feeCollector common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.SetFeeCollector(&_SolidlyV3Factory.TransactOpts, _feeCollector)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_SolidlyV3Factory *SolidlyV3FactoryTransactor) SetOwner(opts *bind.TransactOpts, _owner common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.contract.Transact(opts, "setOwner", _owner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_SolidlyV3Factory *SolidlyV3FactorySession) SetOwner(_owner common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.SetOwner(&_SolidlyV3Factory.TransactOpts, _owner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_SolidlyV3Factory *SolidlyV3FactoryTransactorSession) SetOwner(_owner common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.SetOwner(&_SolidlyV3Factory.TransactOpts, _owner)
}

// ToggleFeeSetterStatus is a paid mutator transaction binding the contract method 0x8e6df8f5.
//
// Solidity: function toggleFeeSetterStatus(address addr) returns()
func (_SolidlyV3Factory *SolidlyV3FactoryTransactor) ToggleFeeSetterStatus(opts *bind.TransactOpts, addr common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.contract.Transact(opts, "toggleFeeSetterStatus", addr)
}

// ToggleFeeSetterStatus is a paid mutator transaction binding the contract method 0x8e6df8f5.
//
// Solidity: function toggleFeeSetterStatus(address addr) returns()
func (_SolidlyV3Factory *SolidlyV3FactorySession) ToggleFeeSetterStatus(addr common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.ToggleFeeSetterStatus(&_SolidlyV3Factory.TransactOpts, addr)
}

// ToggleFeeSetterStatus is a paid mutator transaction binding the contract method 0x8e6df8f5.
//
// Solidity: function toggleFeeSetterStatus(address addr) returns()
func (_SolidlyV3Factory *SolidlyV3FactoryTransactorSession) ToggleFeeSetterStatus(addr common.Address) (*types.Transaction, error) {
	return _SolidlyV3Factory.Contract.ToggleFeeSetterStatus(&_SolidlyV3Factory.TransactOpts, addr)
}

// SolidlyV3FactoryFeeAmountEnabledIterator is returned from FilterFeeAmountEnabled and is used to iterate over the raw logs and unpacked data for FeeAmountEnabled events raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryFeeAmountEnabledIterator struct {
	Event *SolidlyV3FactoryFeeAmountEnabled // Event containing the contract specifics and raw log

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
func (it *SolidlyV3FactoryFeeAmountEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SolidlyV3FactoryFeeAmountEnabled)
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
		it.Event = new(SolidlyV3FactoryFeeAmountEnabled)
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
func (it *SolidlyV3FactoryFeeAmountEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SolidlyV3FactoryFeeAmountEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SolidlyV3FactoryFeeAmountEnabled represents a FeeAmountEnabled event raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryFeeAmountEnabled struct {
	Fee         *big.Int
	TickSpacing *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFeeAmountEnabled is a free log retrieval operation binding the contract event 0xc66a3fdf07232cdd185febcc6579d408c241b47ae2f9907d84be655141eeaecc.
//
// Solidity: event FeeAmountEnabled(uint24 indexed fee, int24 indexed tickSpacing)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) FilterFeeAmountEnabled(opts *bind.FilterOpts, fee []*big.Int, tickSpacing []*big.Int) (*SolidlyV3FactoryFeeAmountEnabledIterator, error) {

	var feeRule []interface{}
	for _, feeItem := range fee {
		feeRule = append(feeRule, feeItem)
	}
	var tickSpacingRule []interface{}
	for _, tickSpacingItem := range tickSpacing {
		tickSpacingRule = append(tickSpacingRule, tickSpacingItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.FilterLogs(opts, "FeeAmountEnabled", feeRule, tickSpacingRule)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3FactoryFeeAmountEnabledIterator{contract: _SolidlyV3Factory.contract, event: "FeeAmountEnabled", logs: logs, sub: sub}, nil
}

// WatchFeeAmountEnabled is a free log subscription operation binding the contract event 0xc66a3fdf07232cdd185febcc6579d408c241b47ae2f9907d84be655141eeaecc.
//
// Solidity: event FeeAmountEnabled(uint24 indexed fee, int24 indexed tickSpacing)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) WatchFeeAmountEnabled(opts *bind.WatchOpts, sink chan<- *SolidlyV3FactoryFeeAmountEnabled, fee []*big.Int, tickSpacing []*big.Int) (event.Subscription, error) {

	var feeRule []interface{}
	for _, feeItem := range fee {
		feeRule = append(feeRule, feeItem)
	}
	var tickSpacingRule []interface{}
	for _, tickSpacingItem := range tickSpacing {
		tickSpacingRule = append(tickSpacingRule, tickSpacingItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.WatchLogs(opts, "FeeAmountEnabled", feeRule, tickSpacingRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SolidlyV3FactoryFeeAmountEnabled)
				if err := _SolidlyV3Factory.contract.UnpackLog(event, "FeeAmountEnabled", log); err != nil {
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

// ParseFeeAmountEnabled is a log parse operation binding the contract event 0xc66a3fdf07232cdd185febcc6579d408c241b47ae2f9907d84be655141eeaecc.
//
// Solidity: event FeeAmountEnabled(uint24 indexed fee, int24 indexed tickSpacing)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) ParseFeeAmountEnabled(log types.Log) (*SolidlyV3FactoryFeeAmountEnabled, error) {
	event := new(SolidlyV3FactoryFeeAmountEnabled)
	if err := _SolidlyV3Factory.contract.UnpackLog(event, "FeeAmountEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SolidlyV3FactoryFeeCollectorChangedIterator is returned from FilterFeeCollectorChanged and is used to iterate over the raw logs and unpacked data for FeeCollectorChanged events raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryFeeCollectorChangedIterator struct {
	Event *SolidlyV3FactoryFeeCollectorChanged // Event containing the contract specifics and raw log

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
func (it *SolidlyV3FactoryFeeCollectorChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SolidlyV3FactoryFeeCollectorChanged)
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
		it.Event = new(SolidlyV3FactoryFeeCollectorChanged)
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
func (it *SolidlyV3FactoryFeeCollectorChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SolidlyV3FactoryFeeCollectorChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SolidlyV3FactoryFeeCollectorChanged represents a FeeCollectorChanged event raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryFeeCollectorChanged struct {
	OldFeeCollector common.Address
	NewFeeCollector common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterFeeCollectorChanged is a free log retrieval operation binding the contract event 0x649c5e3d0ed183894196148e193af316452b0037e77d2ff0fef23b7dc722bed0.
//
// Solidity: event FeeCollectorChanged(address indexed oldFeeCollector, address indexed newFeeCollector)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) FilterFeeCollectorChanged(opts *bind.FilterOpts, oldFeeCollector []common.Address, newFeeCollector []common.Address) (*SolidlyV3FactoryFeeCollectorChangedIterator, error) {

	var oldFeeCollectorRule []interface{}
	for _, oldFeeCollectorItem := range oldFeeCollector {
		oldFeeCollectorRule = append(oldFeeCollectorRule, oldFeeCollectorItem)
	}
	var newFeeCollectorRule []interface{}
	for _, newFeeCollectorItem := range newFeeCollector {
		newFeeCollectorRule = append(newFeeCollectorRule, newFeeCollectorItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.FilterLogs(opts, "FeeCollectorChanged", oldFeeCollectorRule, newFeeCollectorRule)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3FactoryFeeCollectorChangedIterator{contract: _SolidlyV3Factory.contract, event: "FeeCollectorChanged", logs: logs, sub: sub}, nil
}

// WatchFeeCollectorChanged is a free log subscription operation binding the contract event 0x649c5e3d0ed183894196148e193af316452b0037e77d2ff0fef23b7dc722bed0.
//
// Solidity: event FeeCollectorChanged(address indexed oldFeeCollector, address indexed newFeeCollector)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) WatchFeeCollectorChanged(opts *bind.WatchOpts, sink chan<- *SolidlyV3FactoryFeeCollectorChanged, oldFeeCollector []common.Address, newFeeCollector []common.Address) (event.Subscription, error) {

	var oldFeeCollectorRule []interface{}
	for _, oldFeeCollectorItem := range oldFeeCollector {
		oldFeeCollectorRule = append(oldFeeCollectorRule, oldFeeCollectorItem)
	}
	var newFeeCollectorRule []interface{}
	for _, newFeeCollectorItem := range newFeeCollector {
		newFeeCollectorRule = append(newFeeCollectorRule, newFeeCollectorItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.WatchLogs(opts, "FeeCollectorChanged", oldFeeCollectorRule, newFeeCollectorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SolidlyV3FactoryFeeCollectorChanged)
				if err := _SolidlyV3Factory.contract.UnpackLog(event, "FeeCollectorChanged", log); err != nil {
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

// ParseFeeCollectorChanged is a log parse operation binding the contract event 0x649c5e3d0ed183894196148e193af316452b0037e77d2ff0fef23b7dc722bed0.
//
// Solidity: event FeeCollectorChanged(address indexed oldFeeCollector, address indexed newFeeCollector)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) ParseFeeCollectorChanged(log types.Log) (*SolidlyV3FactoryFeeCollectorChanged, error) {
	event := new(SolidlyV3FactoryFeeCollectorChanged)
	if err := _SolidlyV3Factory.contract.UnpackLog(event, "FeeCollectorChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SolidlyV3FactoryFeeSetterStatusToggledIterator is returned from FilterFeeSetterStatusToggled and is used to iterate over the raw logs and unpacked data for FeeSetterStatusToggled events raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryFeeSetterStatusToggledIterator struct {
	Event *SolidlyV3FactoryFeeSetterStatusToggled // Event containing the contract specifics and raw log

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
func (it *SolidlyV3FactoryFeeSetterStatusToggledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SolidlyV3FactoryFeeSetterStatusToggled)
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
		it.Event = new(SolidlyV3FactoryFeeSetterStatusToggled)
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
func (it *SolidlyV3FactoryFeeSetterStatusToggledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SolidlyV3FactoryFeeSetterStatusToggledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SolidlyV3FactoryFeeSetterStatusToggled represents a FeeSetterStatusToggled event raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryFeeSetterStatusToggled struct {
	Addr      common.Address
	NewStatus *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFeeSetterStatusToggled is a free log retrieval operation binding the contract event 0x9ef6cce4f35c67bd1d3db5ed9e622515f11e817975d7cdf23f0f17e1f5eb6227.
//
// Solidity: event FeeSetterStatusToggled(address indexed addr, uint256 indexed newStatus)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) FilterFeeSetterStatusToggled(opts *bind.FilterOpts, addr []common.Address, newStatus []*big.Int) (*SolidlyV3FactoryFeeSetterStatusToggledIterator, error) {

	var addrRule []interface{}
	for _, addrItem := range addr {
		addrRule = append(addrRule, addrItem)
	}
	var newStatusRule []interface{}
	for _, newStatusItem := range newStatus {
		newStatusRule = append(newStatusRule, newStatusItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.FilterLogs(opts, "FeeSetterStatusToggled", addrRule, newStatusRule)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3FactoryFeeSetterStatusToggledIterator{contract: _SolidlyV3Factory.contract, event: "FeeSetterStatusToggled", logs: logs, sub: sub}, nil
}

// WatchFeeSetterStatusToggled is a free log subscription operation binding the contract event 0x9ef6cce4f35c67bd1d3db5ed9e622515f11e817975d7cdf23f0f17e1f5eb6227.
//
// Solidity: event FeeSetterStatusToggled(address indexed addr, uint256 indexed newStatus)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) WatchFeeSetterStatusToggled(opts *bind.WatchOpts, sink chan<- *SolidlyV3FactoryFeeSetterStatusToggled, addr []common.Address, newStatus []*big.Int) (event.Subscription, error) {

	var addrRule []interface{}
	for _, addrItem := range addr {
		addrRule = append(addrRule, addrItem)
	}
	var newStatusRule []interface{}
	for _, newStatusItem := range newStatus {
		newStatusRule = append(newStatusRule, newStatusItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.WatchLogs(opts, "FeeSetterStatusToggled", addrRule, newStatusRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SolidlyV3FactoryFeeSetterStatusToggled)
				if err := _SolidlyV3Factory.contract.UnpackLog(event, "FeeSetterStatusToggled", log); err != nil {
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

// ParseFeeSetterStatusToggled is a log parse operation binding the contract event 0x9ef6cce4f35c67bd1d3db5ed9e622515f11e817975d7cdf23f0f17e1f5eb6227.
//
// Solidity: event FeeSetterStatusToggled(address indexed addr, uint256 indexed newStatus)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) ParseFeeSetterStatusToggled(log types.Log) (*SolidlyV3FactoryFeeSetterStatusToggled, error) {
	event := new(SolidlyV3FactoryFeeSetterStatusToggled)
	if err := _SolidlyV3Factory.contract.UnpackLog(event, "FeeSetterStatusToggled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SolidlyV3FactoryOwnerChangedIterator is returned from FilterOwnerChanged and is used to iterate over the raw logs and unpacked data for OwnerChanged events raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryOwnerChangedIterator struct {
	Event *SolidlyV3FactoryOwnerChanged // Event containing the contract specifics and raw log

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
func (it *SolidlyV3FactoryOwnerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SolidlyV3FactoryOwnerChanged)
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
		it.Event = new(SolidlyV3FactoryOwnerChanged)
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
func (it *SolidlyV3FactoryOwnerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SolidlyV3FactoryOwnerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SolidlyV3FactoryOwnerChanged represents a OwnerChanged event raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryOwnerChanged struct {
	OldOwner common.Address
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnerChanged is a free log retrieval operation binding the contract event 0xb532073b38c83145e3e5135377a08bf9aab55bc0fd7c1179cd4fb995d2a5159c.
//
// Solidity: event OwnerChanged(address indexed oldOwner, address indexed newOwner)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) FilterOwnerChanged(opts *bind.FilterOpts, oldOwner []common.Address, newOwner []common.Address) (*SolidlyV3FactoryOwnerChangedIterator, error) {

	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.FilterLogs(opts, "OwnerChanged", oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3FactoryOwnerChangedIterator{contract: _SolidlyV3Factory.contract, event: "OwnerChanged", logs: logs, sub: sub}, nil
}

// WatchOwnerChanged is a free log subscription operation binding the contract event 0xb532073b38c83145e3e5135377a08bf9aab55bc0fd7c1179cd4fb995d2a5159c.
//
// Solidity: event OwnerChanged(address indexed oldOwner, address indexed newOwner)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) WatchOwnerChanged(opts *bind.WatchOpts, sink chan<- *SolidlyV3FactoryOwnerChanged, oldOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.WatchLogs(opts, "OwnerChanged", oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SolidlyV3FactoryOwnerChanged)
				if err := _SolidlyV3Factory.contract.UnpackLog(event, "OwnerChanged", log); err != nil {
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

// ParseOwnerChanged is a log parse operation binding the contract event 0xb532073b38c83145e3e5135377a08bf9aab55bc0fd7c1179cd4fb995d2a5159c.
//
// Solidity: event OwnerChanged(address indexed oldOwner, address indexed newOwner)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) ParseOwnerChanged(log types.Log) (*SolidlyV3FactoryOwnerChanged, error) {
	event := new(SolidlyV3FactoryOwnerChanged)
	if err := _SolidlyV3Factory.contract.UnpackLog(event, "OwnerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SolidlyV3FactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryPoolCreatedIterator struct {
	Event *SolidlyV3FactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *SolidlyV3FactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SolidlyV3FactoryPoolCreated)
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
		it.Event = new(SolidlyV3FactoryPoolCreated)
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
func (it *SolidlyV3FactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SolidlyV3FactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SolidlyV3FactoryPoolCreated represents a PoolCreated event raised by the SolidlyV3Factory contract.
type SolidlyV3FactoryPoolCreated struct {
	Token0      common.Address
	Token1      common.Address
	Fee         *big.Int
	TickSpacing *big.Int
	Pool        common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x783cca1c0412dd0d695e784568c96da2e9c22ff989357a2e8b1d9b2b4e6b7118.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, uint24 fee, int24 indexed tickSpacing, address pool)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address, tickSpacing []*big.Int) (*SolidlyV3FactoryPoolCreatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	var tickSpacingRule []interface{}
	for _, tickSpacingItem := range tickSpacing {
		tickSpacingRule = append(tickSpacingRule, tickSpacingItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.FilterLogs(opts, "PoolCreated", token0Rule, token1Rule, tickSpacingRule)
	if err != nil {
		return nil, err
	}
	return &SolidlyV3FactoryPoolCreatedIterator{contract: _SolidlyV3Factory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x783cca1c0412dd0d695e784568c96da2e9c22ff989357a2e8b1d9b2b4e6b7118.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, uint24 fee, int24 indexed tickSpacing, address pool)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *SolidlyV3FactoryPoolCreated, token0 []common.Address, token1 []common.Address, tickSpacing []*big.Int) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	var tickSpacingRule []interface{}
	for _, tickSpacingItem := range tickSpacing {
		tickSpacingRule = append(tickSpacingRule, tickSpacingItem)
	}

	logs, sub, err := _SolidlyV3Factory.contract.WatchLogs(opts, "PoolCreated", token0Rule, token1Rule, tickSpacingRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SolidlyV3FactoryPoolCreated)
				if err := _SolidlyV3Factory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x783cca1c0412dd0d695e784568c96da2e9c22ff989357a2e8b1d9b2b4e6b7118.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, uint24 fee, int24 indexed tickSpacing, address pool)
func (_SolidlyV3Factory *SolidlyV3FactoryFilterer) ParsePoolCreated(log types.Log) (*SolidlyV3FactoryPoolCreated, error) {
	event := new(SolidlyV3FactoryPoolCreated)
	if err := _SolidlyV3Factory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
