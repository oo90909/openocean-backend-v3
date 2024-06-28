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

// CanonicalFactoryMetaData contains all meta data concerning the CanonicalFactory contract.
var CanonicalFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_voter\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_poolImplementation\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"oldUnstakedFee\",\"type\":\"uint24\"},{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"newUnstakedFee\",\"type\":\"uint24\"}],\"name\":\"DefaultUnstakedFeeChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldFeeManager\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeManager\",\"type\":\"address\"}],\"name\":\"SwapFeeManagerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldFeeModule\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeModule\",\"type\":\"address\"}],\"name\":\"SwapFeeModuleChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"TickSpacingEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldFeeManager\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeManager\",\"type\":\"address\"}],\"name\":\"UnstakedFeeManagerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldFeeModule\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeModule\",\"type\":\"address\"}],\"name\":\"UnstakedFeeModuleChanged\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allPools\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allPoolsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"}],\"name\":\"createPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"defaultUnstakedFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"enableTickSpacing\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factoryRegistry\",\"outputs\":[{\"internalType\":\"contractIFactoryRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getSwapFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getUnstakedFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"isPair\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolImplementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"_defaultUnstakedFee\",\"type\":\"uint24\"}],\"name\":\"setDefaultUnstakedFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"setOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_swapFeeManager\",\"type\":\"address\"}],\"name\":\"setSwapFeeManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_swapFeeModule\",\"type\":\"address\"}],\"name\":\"setSwapFeeModule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_unstakedFeeManager\",\"type\":\"address\"}],\"name\":\"setUnstakedFeeManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_unstakedFeeModule\",\"type\":\"address\"}],\"name\":\"setUnstakedFeeModule\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapFeeManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapFeeModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"tickSpacingToFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tickSpacings\",\"outputs\":[{\"internalType\":\"int24[]\",\"name\":\"\",\"type\":\"int24[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unstakedFeeManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unstakedFeeModule\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"voter\",\"outputs\":[{\"internalType\":\"contractIVoter\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// CanonicalFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use CanonicalFactoryMetaData.ABI instead.
var CanonicalFactoryABI = CanonicalFactoryMetaData.ABI

// CanonicalFactory is an auto generated Go binding around an Ethereum contract.
type CanonicalFactory struct {
	CanonicalFactoryCaller     // Read-only binding to the contract
	CanonicalFactoryTransactor // Write-only binding to the contract
	CanonicalFactoryFilterer   // Log filterer for contract events
}

// CanonicalFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type CanonicalFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CanonicalFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CanonicalFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CanonicalFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CanonicalFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CanonicalFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CanonicalFactorySession struct {
	Contract     *CanonicalFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CanonicalFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CanonicalFactoryCallerSession struct {
	Contract *CanonicalFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// CanonicalFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CanonicalFactoryTransactorSession struct {
	Contract     *CanonicalFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// CanonicalFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type CanonicalFactoryRaw struct {
	Contract *CanonicalFactory // Generic contract binding to access the raw methods on
}

// CanonicalFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CanonicalFactoryCallerRaw struct {
	Contract *CanonicalFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// CanonicalFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CanonicalFactoryTransactorRaw struct {
	Contract *CanonicalFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCanonicalFactory creates a new instance of CanonicalFactory, bound to a specific deployed contract.
func NewCanonicalFactory(address common.Address, backend bind.ContractBackend) (*CanonicalFactory, error) {
	contract, err := bindCanonicalFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactory{CanonicalFactoryCaller: CanonicalFactoryCaller{contract: contract}, CanonicalFactoryTransactor: CanonicalFactoryTransactor{contract: contract}, CanonicalFactoryFilterer: CanonicalFactoryFilterer{contract: contract}}, nil
}

// NewCanonicalFactoryCaller creates a new read-only instance of CanonicalFactory, bound to a specific deployed contract.
func NewCanonicalFactoryCaller(address common.Address, caller bind.ContractCaller) (*CanonicalFactoryCaller, error) {
	contract, err := bindCanonicalFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryCaller{contract: contract}, nil
}

// NewCanonicalFactoryTransactor creates a new write-only instance of CanonicalFactory, bound to a specific deployed contract.
func NewCanonicalFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*CanonicalFactoryTransactor, error) {
	contract, err := bindCanonicalFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryTransactor{contract: contract}, nil
}

// NewCanonicalFactoryFilterer creates a new log filterer instance of CanonicalFactory, bound to a specific deployed contract.
func NewCanonicalFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*CanonicalFactoryFilterer, error) {
	contract, err := bindCanonicalFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryFilterer{contract: contract}, nil
}

// bindCanonicalFactory binds a generic wrapper to an already deployed contract.
func bindCanonicalFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CanonicalFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CanonicalFactory *CanonicalFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CanonicalFactory.Contract.CanonicalFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CanonicalFactory *CanonicalFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.CanonicalFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CanonicalFactory *CanonicalFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.CanonicalFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CanonicalFactory *CanonicalFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CanonicalFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CanonicalFactory *CanonicalFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CanonicalFactory *CanonicalFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.contract.Transact(opts, method, params...)
}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) AllPools(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "allPools", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) AllPools(arg0 *big.Int) (common.Address, error) {
	return _CanonicalFactory.Contract.AllPools(&_CanonicalFactory.CallOpts, arg0)
}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) AllPools(arg0 *big.Int) (common.Address, error) {
	return _CanonicalFactory.Contract.AllPools(&_CanonicalFactory.CallOpts, arg0)
}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_CanonicalFactory *CanonicalFactoryCaller) AllPoolsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "allPoolsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_CanonicalFactory *CanonicalFactorySession) AllPoolsLength() (*big.Int, error) {
	return _CanonicalFactory.Contract.AllPoolsLength(&_CanonicalFactory.CallOpts)
}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_CanonicalFactory *CanonicalFactoryCallerSession) AllPoolsLength() (*big.Int, error) {
	return _CanonicalFactory.Contract.AllPoolsLength(&_CanonicalFactory.CallOpts)
}

// DefaultUnstakedFee is a free data retrieval call binding the contract method 0xe2824832.
//
// Solidity: function defaultUnstakedFee() view returns(uint24)
func (_CanonicalFactory *CanonicalFactoryCaller) DefaultUnstakedFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "defaultUnstakedFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultUnstakedFee is a free data retrieval call binding the contract method 0xe2824832.
//
// Solidity: function defaultUnstakedFee() view returns(uint24)
func (_CanonicalFactory *CanonicalFactorySession) DefaultUnstakedFee() (*big.Int, error) {
	return _CanonicalFactory.Contract.DefaultUnstakedFee(&_CanonicalFactory.CallOpts)
}

// DefaultUnstakedFee is a free data retrieval call binding the contract method 0xe2824832.
//
// Solidity: function defaultUnstakedFee() view returns(uint24)
func (_CanonicalFactory *CanonicalFactoryCallerSession) DefaultUnstakedFee() (*big.Int, error) {
	return _CanonicalFactory.Contract.DefaultUnstakedFee(&_CanonicalFactory.CallOpts)
}

// FactoryRegistry is a free data retrieval call binding the contract method 0x3bf0c9fb.
//
// Solidity: function factoryRegistry() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) FactoryRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "factoryRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FactoryRegistry is a free data retrieval call binding the contract method 0x3bf0c9fb.
//
// Solidity: function factoryRegistry() view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) FactoryRegistry() (common.Address, error) {
	return _CanonicalFactory.Contract.FactoryRegistry(&_CanonicalFactory.CallOpts)
}

// FactoryRegistry is a free data retrieval call binding the contract method 0x3bf0c9fb.
//
// Solidity: function factoryRegistry() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) FactoryRegistry() (common.Address, error) {
	return _CanonicalFactory.Contract.FactoryRegistry(&_CanonicalFactory.CallOpts)
}

// GetPool is a free data retrieval call binding the contract method 0x28af8d0b.
//
// Solidity: function getPool(address , address , int24 ) view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) GetPool(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "getPool", arg0, arg1, arg2)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0x28af8d0b.
//
// Solidity: function getPool(address , address , int24 ) view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) GetPool(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _CanonicalFactory.Contract.GetPool(&_CanonicalFactory.CallOpts, arg0, arg1, arg2)
}

// GetPool is a free data retrieval call binding the contract method 0x28af8d0b.
//
// Solidity: function getPool(address , address , int24 ) view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) GetPool(arg0 common.Address, arg1 common.Address, arg2 *big.Int) (common.Address, error) {
	return _CanonicalFactory.Contract.GetPool(&_CanonicalFactory.CallOpts, arg0, arg1, arg2)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x35458dcc.
//
// Solidity: function getSwapFee(address pool) view returns(uint24)
func (_CanonicalFactory *CanonicalFactoryCaller) GetSwapFee(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "getSwapFee", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFee is a free data retrieval call binding the contract method 0x35458dcc.
//
// Solidity: function getSwapFee(address pool) view returns(uint24)
func (_CanonicalFactory *CanonicalFactorySession) GetSwapFee(pool common.Address) (*big.Int, error) {
	return _CanonicalFactory.Contract.GetSwapFee(&_CanonicalFactory.CallOpts, pool)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x35458dcc.
//
// Solidity: function getSwapFee(address pool) view returns(uint24)
func (_CanonicalFactory *CanonicalFactoryCallerSession) GetSwapFee(pool common.Address) (*big.Int, error) {
	return _CanonicalFactory.Contract.GetSwapFee(&_CanonicalFactory.CallOpts, pool)
}

// GetUnstakedFee is a free data retrieval call binding the contract method 0x48cf7a43.
//
// Solidity: function getUnstakedFee(address pool) view returns(uint24)
func (_CanonicalFactory *CanonicalFactoryCaller) GetUnstakedFee(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "getUnstakedFee", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUnstakedFee is a free data retrieval call binding the contract method 0x48cf7a43.
//
// Solidity: function getUnstakedFee(address pool) view returns(uint24)
func (_CanonicalFactory *CanonicalFactorySession) GetUnstakedFee(pool common.Address) (*big.Int, error) {
	return _CanonicalFactory.Contract.GetUnstakedFee(&_CanonicalFactory.CallOpts, pool)
}

// GetUnstakedFee is a free data retrieval call binding the contract method 0x48cf7a43.
//
// Solidity: function getUnstakedFee(address pool) view returns(uint24)
func (_CanonicalFactory *CanonicalFactoryCallerSession) GetUnstakedFee(pool common.Address) (*big.Int, error) {
	return _CanonicalFactory.Contract.GetUnstakedFee(&_CanonicalFactory.CallOpts, pool)
}

// IsPair is a free data retrieval call binding the contract method 0xe5e31b13.
//
// Solidity: function isPair(address pool) view returns(bool)
func (_CanonicalFactory *CanonicalFactoryCaller) IsPair(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "isPair", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPair is a free data retrieval call binding the contract method 0xe5e31b13.
//
// Solidity: function isPair(address pool) view returns(bool)
func (_CanonicalFactory *CanonicalFactorySession) IsPair(pool common.Address) (bool, error) {
	return _CanonicalFactory.Contract.IsPair(&_CanonicalFactory.CallOpts, pool)
}

// IsPair is a free data retrieval call binding the contract method 0xe5e31b13.
//
// Solidity: function isPair(address pool) view returns(bool)
func (_CanonicalFactory *CanonicalFactoryCallerSession) IsPair(pool common.Address) (bool, error) {
	return _CanonicalFactory.Contract.IsPair(&_CanonicalFactory.CallOpts, pool)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) Owner() (common.Address, error) {
	return _CanonicalFactory.Contract.Owner(&_CanonicalFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) Owner() (common.Address, error) {
	return _CanonicalFactory.Contract.Owner(&_CanonicalFactory.CallOpts)
}

// PoolImplementation is a free data retrieval call binding the contract method 0xcefa7799.
//
// Solidity: function poolImplementation() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) PoolImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "poolImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolImplementation is a free data retrieval call binding the contract method 0xcefa7799.
//
// Solidity: function poolImplementation() view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) PoolImplementation() (common.Address, error) {
	return _CanonicalFactory.Contract.PoolImplementation(&_CanonicalFactory.CallOpts)
}

// PoolImplementation is a free data retrieval call binding the contract method 0xcefa7799.
//
// Solidity: function poolImplementation() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) PoolImplementation() (common.Address, error) {
	return _CanonicalFactory.Contract.PoolImplementation(&_CanonicalFactory.CallOpts)
}

// SwapFeeManager is a free data retrieval call binding the contract method 0xd574afa9.
//
// Solidity: function swapFeeManager() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) SwapFeeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "swapFeeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SwapFeeManager is a free data retrieval call binding the contract method 0xd574afa9.
//
// Solidity: function swapFeeManager() view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) SwapFeeManager() (common.Address, error) {
	return _CanonicalFactory.Contract.SwapFeeManager(&_CanonicalFactory.CallOpts)
}

// SwapFeeManager is a free data retrieval call binding the contract method 0xd574afa9.
//
// Solidity: function swapFeeManager() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) SwapFeeManager() (common.Address, error) {
	return _CanonicalFactory.Contract.SwapFeeManager(&_CanonicalFactory.CallOpts)
}

// SwapFeeModule is a free data retrieval call binding the contract method 0x23c43a51.
//
// Solidity: function swapFeeModule() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) SwapFeeModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "swapFeeModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SwapFeeModule is a free data retrieval call binding the contract method 0x23c43a51.
//
// Solidity: function swapFeeModule() view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) SwapFeeModule() (common.Address, error) {
	return _CanonicalFactory.Contract.SwapFeeModule(&_CanonicalFactory.CallOpts)
}

// SwapFeeModule is a free data retrieval call binding the contract method 0x23c43a51.
//
// Solidity: function swapFeeModule() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) SwapFeeModule() (common.Address, error) {
	return _CanonicalFactory.Contract.SwapFeeModule(&_CanonicalFactory.CallOpts)
}

// TickSpacingToFee is a free data retrieval call binding the contract method 0x380dc1c2.
//
// Solidity: function tickSpacingToFee(int24 ) view returns(uint24)
func (_CanonicalFactory *CanonicalFactoryCaller) TickSpacingToFee(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "tickSpacingToFee", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TickSpacingToFee is a free data retrieval call binding the contract method 0x380dc1c2.
//
// Solidity: function tickSpacingToFee(int24 ) view returns(uint24)
func (_CanonicalFactory *CanonicalFactorySession) TickSpacingToFee(arg0 *big.Int) (*big.Int, error) {
	return _CanonicalFactory.Contract.TickSpacingToFee(&_CanonicalFactory.CallOpts, arg0)
}

// TickSpacingToFee is a free data retrieval call binding the contract method 0x380dc1c2.
//
// Solidity: function tickSpacingToFee(int24 ) view returns(uint24)
func (_CanonicalFactory *CanonicalFactoryCallerSession) TickSpacingToFee(arg0 *big.Int) (*big.Int, error) {
	return _CanonicalFactory.Contract.TickSpacingToFee(&_CanonicalFactory.CallOpts, arg0)
}

// TickSpacings is a free data retrieval call binding the contract method 0x9cbbbe86.
//
// Solidity: function tickSpacings() view returns(int24[])
func (_CanonicalFactory *CanonicalFactoryCaller) TickSpacings(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "tickSpacings")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// TickSpacings is a free data retrieval call binding the contract method 0x9cbbbe86.
//
// Solidity: function tickSpacings() view returns(int24[])
func (_CanonicalFactory *CanonicalFactorySession) TickSpacings() ([]*big.Int, error) {
	return _CanonicalFactory.Contract.TickSpacings(&_CanonicalFactory.CallOpts)
}

// TickSpacings is a free data retrieval call binding the contract method 0x9cbbbe86.
//
// Solidity: function tickSpacings() view returns(int24[])
func (_CanonicalFactory *CanonicalFactoryCallerSession) TickSpacings() ([]*big.Int, error) {
	return _CanonicalFactory.Contract.TickSpacings(&_CanonicalFactory.CallOpts)
}

// UnstakedFeeManager is a free data retrieval call binding the contract method 0x82e189e0.
//
// Solidity: function unstakedFeeManager() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) UnstakedFeeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "unstakedFeeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UnstakedFeeManager is a free data retrieval call binding the contract method 0x82e189e0.
//
// Solidity: function unstakedFeeManager() view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) UnstakedFeeManager() (common.Address, error) {
	return _CanonicalFactory.Contract.UnstakedFeeManager(&_CanonicalFactory.CallOpts)
}

// UnstakedFeeManager is a free data retrieval call binding the contract method 0x82e189e0.
//
// Solidity: function unstakedFeeManager() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) UnstakedFeeManager() (common.Address, error) {
	return _CanonicalFactory.Contract.UnstakedFeeManager(&_CanonicalFactory.CallOpts)
}

// UnstakedFeeModule is a free data retrieval call binding the contract method 0x7693bc11.
//
// Solidity: function unstakedFeeModule() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) UnstakedFeeModule(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "unstakedFeeModule")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// UnstakedFeeModule is a free data retrieval call binding the contract method 0x7693bc11.
//
// Solidity: function unstakedFeeModule() view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) UnstakedFeeModule() (common.Address, error) {
	return _CanonicalFactory.Contract.UnstakedFeeModule(&_CanonicalFactory.CallOpts)
}

// UnstakedFeeModule is a free data retrieval call binding the contract method 0x7693bc11.
//
// Solidity: function unstakedFeeModule() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) UnstakedFeeModule() (common.Address, error) {
	return _CanonicalFactory.Contract.UnstakedFeeModule(&_CanonicalFactory.CallOpts)
}

// Voter is a free data retrieval call binding the contract method 0x46c96aac.
//
// Solidity: function voter() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCaller) Voter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CanonicalFactory.contract.Call(opts, &out, "voter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Voter is a free data retrieval call binding the contract method 0x46c96aac.
//
// Solidity: function voter() view returns(address)
func (_CanonicalFactory *CanonicalFactorySession) Voter() (common.Address, error) {
	return _CanonicalFactory.Contract.Voter(&_CanonicalFactory.CallOpts)
}

// Voter is a free data retrieval call binding the contract method 0x46c96aac.
//
// Solidity: function voter() view returns(address)
func (_CanonicalFactory *CanonicalFactoryCallerSession) Voter() (common.Address, error) {
	return _CanonicalFactory.Contract.Voter(&_CanonicalFactory.CallOpts)
}

// CreatePool is a paid mutator transaction binding the contract method 0x232aa5ac.
//
// Solidity: function createPool(address tokenA, address tokenB, int24 tickSpacing, uint160 sqrtPriceX96) returns(address pool)
func (_CanonicalFactory *CanonicalFactoryTransactor) CreatePool(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address, tickSpacing *big.Int, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.contract.Transact(opts, "createPool", tokenA, tokenB, tickSpacing, sqrtPriceX96)
}

// CreatePool is a paid mutator transaction binding the contract method 0x232aa5ac.
//
// Solidity: function createPool(address tokenA, address tokenB, int24 tickSpacing, uint160 sqrtPriceX96) returns(address pool)
func (_CanonicalFactory *CanonicalFactorySession) CreatePool(tokenA common.Address, tokenB common.Address, tickSpacing *big.Int, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.CreatePool(&_CanonicalFactory.TransactOpts, tokenA, tokenB, tickSpacing, sqrtPriceX96)
}

// CreatePool is a paid mutator transaction binding the contract method 0x232aa5ac.
//
// Solidity: function createPool(address tokenA, address tokenB, int24 tickSpacing, uint160 sqrtPriceX96) returns(address pool)
func (_CanonicalFactory *CanonicalFactoryTransactorSession) CreatePool(tokenA common.Address, tokenB common.Address, tickSpacing *big.Int, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.CreatePool(&_CanonicalFactory.TransactOpts, tokenA, tokenB, tickSpacing, sqrtPriceX96)
}

// EnableTickSpacing is a paid mutator transaction binding the contract method 0xeee0fdb4.
//
// Solidity: function enableTickSpacing(int24 tickSpacing, uint24 fee) returns()
func (_CanonicalFactory *CanonicalFactoryTransactor) EnableTickSpacing(opts *bind.TransactOpts, tickSpacing *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.contract.Transact(opts, "enableTickSpacing", tickSpacing, fee)
}

// EnableTickSpacing is a paid mutator transaction binding the contract method 0xeee0fdb4.
//
// Solidity: function enableTickSpacing(int24 tickSpacing, uint24 fee) returns()
func (_CanonicalFactory *CanonicalFactorySession) EnableTickSpacing(tickSpacing *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.EnableTickSpacing(&_CanonicalFactory.TransactOpts, tickSpacing, fee)
}

// EnableTickSpacing is a paid mutator transaction binding the contract method 0xeee0fdb4.
//
// Solidity: function enableTickSpacing(int24 tickSpacing, uint24 fee) returns()
func (_CanonicalFactory *CanonicalFactoryTransactorSession) EnableTickSpacing(tickSpacing *big.Int, fee *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.EnableTickSpacing(&_CanonicalFactory.TransactOpts, tickSpacing, fee)
}

// SetDefaultUnstakedFee is a paid mutator transaction binding the contract method 0xa2f97f42.
//
// Solidity: function setDefaultUnstakedFee(uint24 _defaultUnstakedFee) returns()
func (_CanonicalFactory *CanonicalFactoryTransactor) SetDefaultUnstakedFee(opts *bind.TransactOpts, _defaultUnstakedFee *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.contract.Transact(opts, "setDefaultUnstakedFee", _defaultUnstakedFee)
}

// SetDefaultUnstakedFee is a paid mutator transaction binding the contract method 0xa2f97f42.
//
// Solidity: function setDefaultUnstakedFee(uint24 _defaultUnstakedFee) returns()
func (_CanonicalFactory *CanonicalFactorySession) SetDefaultUnstakedFee(_defaultUnstakedFee *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetDefaultUnstakedFee(&_CanonicalFactory.TransactOpts, _defaultUnstakedFee)
}

// SetDefaultUnstakedFee is a paid mutator transaction binding the contract method 0xa2f97f42.
//
// Solidity: function setDefaultUnstakedFee(uint24 _defaultUnstakedFee) returns()
func (_CanonicalFactory *CanonicalFactoryTransactorSession) SetDefaultUnstakedFee(_defaultUnstakedFee *big.Int) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetDefaultUnstakedFee(&_CanonicalFactory.TransactOpts, _defaultUnstakedFee)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_CanonicalFactory *CanonicalFactoryTransactor) SetOwner(opts *bind.TransactOpts, _owner common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.contract.Transact(opts, "setOwner", _owner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_CanonicalFactory *CanonicalFactorySession) SetOwner(_owner common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetOwner(&_CanonicalFactory.TransactOpts, _owner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address _owner) returns()
func (_CanonicalFactory *CanonicalFactoryTransactorSession) SetOwner(_owner common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetOwner(&_CanonicalFactory.TransactOpts, _owner)
}

// SetSwapFeeManager is a paid mutator transaction binding the contract method 0xffb4d9d1.
//
// Solidity: function setSwapFeeManager(address _swapFeeManager) returns()
func (_CanonicalFactory *CanonicalFactoryTransactor) SetSwapFeeManager(opts *bind.TransactOpts, _swapFeeManager common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.contract.Transact(opts, "setSwapFeeManager", _swapFeeManager)
}

// SetSwapFeeManager is a paid mutator transaction binding the contract method 0xffb4d9d1.
//
// Solidity: function setSwapFeeManager(address _swapFeeManager) returns()
func (_CanonicalFactory *CanonicalFactorySession) SetSwapFeeManager(_swapFeeManager common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetSwapFeeManager(&_CanonicalFactory.TransactOpts, _swapFeeManager)
}

// SetSwapFeeManager is a paid mutator transaction binding the contract method 0xffb4d9d1.
//
// Solidity: function setSwapFeeManager(address _swapFeeManager) returns()
func (_CanonicalFactory *CanonicalFactoryTransactorSession) SetSwapFeeManager(_swapFeeManager common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetSwapFeeManager(&_CanonicalFactory.TransactOpts, _swapFeeManager)
}

// SetSwapFeeModule is a paid mutator transaction binding the contract method 0x61b9c3ec.
//
// Solidity: function setSwapFeeModule(address _swapFeeModule) returns()
func (_CanonicalFactory *CanonicalFactoryTransactor) SetSwapFeeModule(opts *bind.TransactOpts, _swapFeeModule common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.contract.Transact(opts, "setSwapFeeModule", _swapFeeModule)
}

// SetSwapFeeModule is a paid mutator transaction binding the contract method 0x61b9c3ec.
//
// Solidity: function setSwapFeeModule(address _swapFeeModule) returns()
func (_CanonicalFactory *CanonicalFactorySession) SetSwapFeeModule(_swapFeeModule common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetSwapFeeModule(&_CanonicalFactory.TransactOpts, _swapFeeModule)
}

// SetSwapFeeModule is a paid mutator transaction binding the contract method 0x61b9c3ec.
//
// Solidity: function setSwapFeeModule(address _swapFeeModule) returns()
func (_CanonicalFactory *CanonicalFactoryTransactorSession) SetSwapFeeModule(_swapFeeModule common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetSwapFeeModule(&_CanonicalFactory.TransactOpts, _swapFeeModule)
}

// SetUnstakedFeeManager is a paid mutator transaction binding the contract method 0x93ce8627.
//
// Solidity: function setUnstakedFeeManager(address _unstakedFeeManager) returns()
func (_CanonicalFactory *CanonicalFactoryTransactor) SetUnstakedFeeManager(opts *bind.TransactOpts, _unstakedFeeManager common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.contract.Transact(opts, "setUnstakedFeeManager", _unstakedFeeManager)
}

// SetUnstakedFeeManager is a paid mutator transaction binding the contract method 0x93ce8627.
//
// Solidity: function setUnstakedFeeManager(address _unstakedFeeManager) returns()
func (_CanonicalFactory *CanonicalFactorySession) SetUnstakedFeeManager(_unstakedFeeManager common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetUnstakedFeeManager(&_CanonicalFactory.TransactOpts, _unstakedFeeManager)
}

// SetUnstakedFeeManager is a paid mutator transaction binding the contract method 0x93ce8627.
//
// Solidity: function setUnstakedFeeManager(address _unstakedFeeManager) returns()
func (_CanonicalFactory *CanonicalFactoryTransactorSession) SetUnstakedFeeManager(_unstakedFeeManager common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetUnstakedFeeManager(&_CanonicalFactory.TransactOpts, _unstakedFeeManager)
}

// SetUnstakedFeeModule is a paid mutator transaction binding the contract method 0x1b31d878.
//
// Solidity: function setUnstakedFeeModule(address _unstakedFeeModule) returns()
func (_CanonicalFactory *CanonicalFactoryTransactor) SetUnstakedFeeModule(opts *bind.TransactOpts, _unstakedFeeModule common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.contract.Transact(opts, "setUnstakedFeeModule", _unstakedFeeModule)
}

// SetUnstakedFeeModule is a paid mutator transaction binding the contract method 0x1b31d878.
//
// Solidity: function setUnstakedFeeModule(address _unstakedFeeModule) returns()
func (_CanonicalFactory *CanonicalFactorySession) SetUnstakedFeeModule(_unstakedFeeModule common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetUnstakedFeeModule(&_CanonicalFactory.TransactOpts, _unstakedFeeModule)
}

// SetUnstakedFeeModule is a paid mutator transaction binding the contract method 0x1b31d878.
//
// Solidity: function setUnstakedFeeModule(address _unstakedFeeModule) returns()
func (_CanonicalFactory *CanonicalFactoryTransactorSession) SetUnstakedFeeModule(_unstakedFeeModule common.Address) (*types.Transaction, error) {
	return _CanonicalFactory.Contract.SetUnstakedFeeModule(&_CanonicalFactory.TransactOpts, _unstakedFeeModule)
}

// CanonicalFactoryDefaultUnstakedFeeChangedIterator is returned from FilterDefaultUnstakedFeeChanged and is used to iterate over the raw logs and unpacked data for DefaultUnstakedFeeChanged events raised by the CanonicalFactory contract.
type CanonicalFactoryDefaultUnstakedFeeChangedIterator struct {
	Event *CanonicalFactoryDefaultUnstakedFeeChanged // Event containing the contract specifics and raw log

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
func (it *CanonicalFactoryDefaultUnstakedFeeChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CanonicalFactoryDefaultUnstakedFeeChanged)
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
		it.Event = new(CanonicalFactoryDefaultUnstakedFeeChanged)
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
func (it *CanonicalFactoryDefaultUnstakedFeeChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CanonicalFactoryDefaultUnstakedFeeChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CanonicalFactoryDefaultUnstakedFeeChanged represents a DefaultUnstakedFeeChanged event raised by the CanonicalFactory contract.
type CanonicalFactoryDefaultUnstakedFeeChanged struct {
	OldUnstakedFee *big.Int
	NewUnstakedFee *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterDefaultUnstakedFeeChanged is a free log retrieval operation binding the contract event 0xcbca61144322b913ada4febfb591864cad7617559d7ee0d3e29b48eb93fcc78e.
//
// Solidity: event DefaultUnstakedFeeChanged(uint24 indexed oldUnstakedFee, uint24 indexed newUnstakedFee)
func (_CanonicalFactory *CanonicalFactoryFilterer) FilterDefaultUnstakedFeeChanged(opts *bind.FilterOpts, oldUnstakedFee []*big.Int, newUnstakedFee []*big.Int) (*CanonicalFactoryDefaultUnstakedFeeChangedIterator, error) {

	var oldUnstakedFeeRule []interface{}
	for _, oldUnstakedFeeItem := range oldUnstakedFee {
		oldUnstakedFeeRule = append(oldUnstakedFeeRule, oldUnstakedFeeItem)
	}
	var newUnstakedFeeRule []interface{}
	for _, newUnstakedFeeItem := range newUnstakedFee {
		newUnstakedFeeRule = append(newUnstakedFeeRule, newUnstakedFeeItem)
	}

	logs, sub, err := _CanonicalFactory.contract.FilterLogs(opts, "DefaultUnstakedFeeChanged", oldUnstakedFeeRule, newUnstakedFeeRule)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryDefaultUnstakedFeeChangedIterator{contract: _CanonicalFactory.contract, event: "DefaultUnstakedFeeChanged", logs: logs, sub: sub}, nil
}

// WatchDefaultUnstakedFeeChanged is a free log subscription operation binding the contract event 0xcbca61144322b913ada4febfb591864cad7617559d7ee0d3e29b48eb93fcc78e.
//
// Solidity: event DefaultUnstakedFeeChanged(uint24 indexed oldUnstakedFee, uint24 indexed newUnstakedFee)
func (_CanonicalFactory *CanonicalFactoryFilterer) WatchDefaultUnstakedFeeChanged(opts *bind.WatchOpts, sink chan<- *CanonicalFactoryDefaultUnstakedFeeChanged, oldUnstakedFee []*big.Int, newUnstakedFee []*big.Int) (event.Subscription, error) {

	var oldUnstakedFeeRule []interface{}
	for _, oldUnstakedFeeItem := range oldUnstakedFee {
		oldUnstakedFeeRule = append(oldUnstakedFeeRule, oldUnstakedFeeItem)
	}
	var newUnstakedFeeRule []interface{}
	for _, newUnstakedFeeItem := range newUnstakedFee {
		newUnstakedFeeRule = append(newUnstakedFeeRule, newUnstakedFeeItem)
	}

	logs, sub, err := _CanonicalFactory.contract.WatchLogs(opts, "DefaultUnstakedFeeChanged", oldUnstakedFeeRule, newUnstakedFeeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CanonicalFactoryDefaultUnstakedFeeChanged)
				if err := _CanonicalFactory.contract.UnpackLog(event, "DefaultUnstakedFeeChanged", log); err != nil {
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

// ParseDefaultUnstakedFeeChanged is a log parse operation binding the contract event 0xcbca61144322b913ada4febfb591864cad7617559d7ee0d3e29b48eb93fcc78e.
//
// Solidity: event DefaultUnstakedFeeChanged(uint24 indexed oldUnstakedFee, uint24 indexed newUnstakedFee)
func (_CanonicalFactory *CanonicalFactoryFilterer) ParseDefaultUnstakedFeeChanged(log types.Log) (*CanonicalFactoryDefaultUnstakedFeeChanged, error) {
	event := new(CanonicalFactoryDefaultUnstakedFeeChanged)
	if err := _CanonicalFactory.contract.UnpackLog(event, "DefaultUnstakedFeeChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CanonicalFactoryOwnerChangedIterator is returned from FilterOwnerChanged and is used to iterate over the raw logs and unpacked data for OwnerChanged events raised by the CanonicalFactory contract.
type CanonicalFactoryOwnerChangedIterator struct {
	Event *CanonicalFactoryOwnerChanged // Event containing the contract specifics and raw log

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
func (it *CanonicalFactoryOwnerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CanonicalFactoryOwnerChanged)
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
		it.Event = new(CanonicalFactoryOwnerChanged)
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
func (it *CanonicalFactoryOwnerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CanonicalFactoryOwnerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CanonicalFactoryOwnerChanged represents a OwnerChanged event raised by the CanonicalFactory contract.
type CanonicalFactoryOwnerChanged struct {
	OldOwner common.Address
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnerChanged is a free log retrieval operation binding the contract event 0xb532073b38c83145e3e5135377a08bf9aab55bc0fd7c1179cd4fb995d2a5159c.
//
// Solidity: event OwnerChanged(address indexed oldOwner, address indexed newOwner)
func (_CanonicalFactory *CanonicalFactoryFilterer) FilterOwnerChanged(opts *bind.FilterOpts, oldOwner []common.Address, newOwner []common.Address) (*CanonicalFactoryOwnerChangedIterator, error) {

	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CanonicalFactory.contract.FilterLogs(opts, "OwnerChanged", oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryOwnerChangedIterator{contract: _CanonicalFactory.contract, event: "OwnerChanged", logs: logs, sub: sub}, nil
}

// WatchOwnerChanged is a free log subscription operation binding the contract event 0xb532073b38c83145e3e5135377a08bf9aab55bc0fd7c1179cd4fb995d2a5159c.
//
// Solidity: event OwnerChanged(address indexed oldOwner, address indexed newOwner)
func (_CanonicalFactory *CanonicalFactoryFilterer) WatchOwnerChanged(opts *bind.WatchOpts, sink chan<- *CanonicalFactoryOwnerChanged, oldOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CanonicalFactory.contract.WatchLogs(opts, "OwnerChanged", oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CanonicalFactoryOwnerChanged)
				if err := _CanonicalFactory.contract.UnpackLog(event, "OwnerChanged", log); err != nil {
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
func (_CanonicalFactory *CanonicalFactoryFilterer) ParseOwnerChanged(log types.Log) (*CanonicalFactoryOwnerChanged, error) {
	event := new(CanonicalFactoryOwnerChanged)
	if err := _CanonicalFactory.contract.UnpackLog(event, "OwnerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CanonicalFactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the CanonicalFactory contract.
type CanonicalFactoryPoolCreatedIterator struct {
	Event *CanonicalFactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *CanonicalFactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CanonicalFactoryPoolCreated)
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
		it.Event = new(CanonicalFactoryPoolCreated)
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
func (it *CanonicalFactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CanonicalFactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CanonicalFactoryPoolCreated represents a PoolCreated event raised by the CanonicalFactory contract.
type CanonicalFactoryPoolCreated struct {
	Token0      common.Address
	Token1      common.Address
	TickSpacing *big.Int
	Pool        common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0xab0d57f0df537bb25e80245ef7748fa62353808c54d6e528a9dd20887aed9ac2.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, int24 indexed tickSpacing, address pool)
func (_CanonicalFactory *CanonicalFactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address, tickSpacing []*big.Int) (*CanonicalFactoryPoolCreatedIterator, error) {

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

	logs, sub, err := _CanonicalFactory.contract.FilterLogs(opts, "PoolCreated", token0Rule, token1Rule, tickSpacingRule)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryPoolCreatedIterator{contract: _CanonicalFactory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0xab0d57f0df537bb25e80245ef7748fa62353808c54d6e528a9dd20887aed9ac2.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, int24 indexed tickSpacing, address pool)
func (_CanonicalFactory *CanonicalFactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *CanonicalFactoryPoolCreated, token0 []common.Address, token1 []common.Address, tickSpacing []*big.Int) (event.Subscription, error) {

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

	logs, sub, err := _CanonicalFactory.contract.WatchLogs(opts, "PoolCreated", token0Rule, token1Rule, tickSpacingRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CanonicalFactoryPoolCreated)
				if err := _CanonicalFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0xab0d57f0df537bb25e80245ef7748fa62353808c54d6e528a9dd20887aed9ac2.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, int24 indexed tickSpacing, address pool)
func (_CanonicalFactory *CanonicalFactoryFilterer) ParsePoolCreated(log types.Log) (*CanonicalFactoryPoolCreated, error) {
	event := new(CanonicalFactoryPoolCreated)
	if err := _CanonicalFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CanonicalFactorySwapFeeManagerChangedIterator is returned from FilterSwapFeeManagerChanged and is used to iterate over the raw logs and unpacked data for SwapFeeManagerChanged events raised by the CanonicalFactory contract.
type CanonicalFactorySwapFeeManagerChangedIterator struct {
	Event *CanonicalFactorySwapFeeManagerChanged // Event containing the contract specifics and raw log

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
func (it *CanonicalFactorySwapFeeManagerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CanonicalFactorySwapFeeManagerChanged)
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
		it.Event = new(CanonicalFactorySwapFeeManagerChanged)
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
func (it *CanonicalFactorySwapFeeManagerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CanonicalFactorySwapFeeManagerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CanonicalFactorySwapFeeManagerChanged represents a SwapFeeManagerChanged event raised by the CanonicalFactory contract.
type CanonicalFactorySwapFeeManagerChanged struct {
	OldFeeManager common.Address
	NewFeeManager common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSwapFeeManagerChanged is a free log retrieval operation binding the contract event 0x7ae0007229b3333719d97e8ef5829c888f560776012974f87409c158e5b7eb91.
//
// Solidity: event SwapFeeManagerChanged(address indexed oldFeeManager, address indexed newFeeManager)
func (_CanonicalFactory *CanonicalFactoryFilterer) FilterSwapFeeManagerChanged(opts *bind.FilterOpts, oldFeeManager []common.Address, newFeeManager []common.Address) (*CanonicalFactorySwapFeeManagerChangedIterator, error) {

	var oldFeeManagerRule []interface{}
	for _, oldFeeManagerItem := range oldFeeManager {
		oldFeeManagerRule = append(oldFeeManagerRule, oldFeeManagerItem)
	}
	var newFeeManagerRule []interface{}
	for _, newFeeManagerItem := range newFeeManager {
		newFeeManagerRule = append(newFeeManagerRule, newFeeManagerItem)
	}

	logs, sub, err := _CanonicalFactory.contract.FilterLogs(opts, "SwapFeeManagerChanged", oldFeeManagerRule, newFeeManagerRule)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactorySwapFeeManagerChangedIterator{contract: _CanonicalFactory.contract, event: "SwapFeeManagerChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeeManagerChanged is a free log subscription operation binding the contract event 0x7ae0007229b3333719d97e8ef5829c888f560776012974f87409c158e5b7eb91.
//
// Solidity: event SwapFeeManagerChanged(address indexed oldFeeManager, address indexed newFeeManager)
func (_CanonicalFactory *CanonicalFactoryFilterer) WatchSwapFeeManagerChanged(opts *bind.WatchOpts, sink chan<- *CanonicalFactorySwapFeeManagerChanged, oldFeeManager []common.Address, newFeeManager []common.Address) (event.Subscription, error) {

	var oldFeeManagerRule []interface{}
	for _, oldFeeManagerItem := range oldFeeManager {
		oldFeeManagerRule = append(oldFeeManagerRule, oldFeeManagerItem)
	}
	var newFeeManagerRule []interface{}
	for _, newFeeManagerItem := range newFeeManager {
		newFeeManagerRule = append(newFeeManagerRule, newFeeManagerItem)
	}

	logs, sub, err := _CanonicalFactory.contract.WatchLogs(opts, "SwapFeeManagerChanged", oldFeeManagerRule, newFeeManagerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CanonicalFactorySwapFeeManagerChanged)
				if err := _CanonicalFactory.contract.UnpackLog(event, "SwapFeeManagerChanged", log); err != nil {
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

// ParseSwapFeeManagerChanged is a log parse operation binding the contract event 0x7ae0007229b3333719d97e8ef5829c888f560776012974f87409c158e5b7eb91.
//
// Solidity: event SwapFeeManagerChanged(address indexed oldFeeManager, address indexed newFeeManager)
func (_CanonicalFactory *CanonicalFactoryFilterer) ParseSwapFeeManagerChanged(log types.Log) (*CanonicalFactorySwapFeeManagerChanged, error) {
	event := new(CanonicalFactorySwapFeeManagerChanged)
	if err := _CanonicalFactory.contract.UnpackLog(event, "SwapFeeManagerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CanonicalFactorySwapFeeModuleChangedIterator is returned from FilterSwapFeeModuleChanged and is used to iterate over the raw logs and unpacked data for SwapFeeModuleChanged events raised by the CanonicalFactory contract.
type CanonicalFactorySwapFeeModuleChangedIterator struct {
	Event *CanonicalFactorySwapFeeModuleChanged // Event containing the contract specifics and raw log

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
func (it *CanonicalFactorySwapFeeModuleChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CanonicalFactorySwapFeeModuleChanged)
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
		it.Event = new(CanonicalFactorySwapFeeModuleChanged)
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
func (it *CanonicalFactorySwapFeeModuleChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CanonicalFactorySwapFeeModuleChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CanonicalFactorySwapFeeModuleChanged represents a SwapFeeModuleChanged event raised by the CanonicalFactory contract.
type CanonicalFactorySwapFeeModuleChanged struct {
	OldFeeModule common.Address
	NewFeeModule common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSwapFeeModuleChanged is a free log retrieval operation binding the contract event 0xdf24ed64a7bcd761cf1132e79f94ea269a1d570e7a6ca0ab99a8f5ccd6f5022f.
//
// Solidity: event SwapFeeModuleChanged(address indexed oldFeeModule, address indexed newFeeModule)
func (_CanonicalFactory *CanonicalFactoryFilterer) FilterSwapFeeModuleChanged(opts *bind.FilterOpts, oldFeeModule []common.Address, newFeeModule []common.Address) (*CanonicalFactorySwapFeeModuleChangedIterator, error) {

	var oldFeeModuleRule []interface{}
	for _, oldFeeModuleItem := range oldFeeModule {
		oldFeeModuleRule = append(oldFeeModuleRule, oldFeeModuleItem)
	}
	var newFeeModuleRule []interface{}
	for _, newFeeModuleItem := range newFeeModule {
		newFeeModuleRule = append(newFeeModuleRule, newFeeModuleItem)
	}

	logs, sub, err := _CanonicalFactory.contract.FilterLogs(opts, "SwapFeeModuleChanged", oldFeeModuleRule, newFeeModuleRule)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactorySwapFeeModuleChangedIterator{contract: _CanonicalFactory.contract, event: "SwapFeeModuleChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeeModuleChanged is a free log subscription operation binding the contract event 0xdf24ed64a7bcd761cf1132e79f94ea269a1d570e7a6ca0ab99a8f5ccd6f5022f.
//
// Solidity: event SwapFeeModuleChanged(address indexed oldFeeModule, address indexed newFeeModule)
func (_CanonicalFactory *CanonicalFactoryFilterer) WatchSwapFeeModuleChanged(opts *bind.WatchOpts, sink chan<- *CanonicalFactorySwapFeeModuleChanged, oldFeeModule []common.Address, newFeeModule []common.Address) (event.Subscription, error) {

	var oldFeeModuleRule []interface{}
	for _, oldFeeModuleItem := range oldFeeModule {
		oldFeeModuleRule = append(oldFeeModuleRule, oldFeeModuleItem)
	}
	var newFeeModuleRule []interface{}
	for _, newFeeModuleItem := range newFeeModule {
		newFeeModuleRule = append(newFeeModuleRule, newFeeModuleItem)
	}

	logs, sub, err := _CanonicalFactory.contract.WatchLogs(opts, "SwapFeeModuleChanged", oldFeeModuleRule, newFeeModuleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CanonicalFactorySwapFeeModuleChanged)
				if err := _CanonicalFactory.contract.UnpackLog(event, "SwapFeeModuleChanged", log); err != nil {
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

// ParseSwapFeeModuleChanged is a log parse operation binding the contract event 0xdf24ed64a7bcd761cf1132e79f94ea269a1d570e7a6ca0ab99a8f5ccd6f5022f.
//
// Solidity: event SwapFeeModuleChanged(address indexed oldFeeModule, address indexed newFeeModule)
func (_CanonicalFactory *CanonicalFactoryFilterer) ParseSwapFeeModuleChanged(log types.Log) (*CanonicalFactorySwapFeeModuleChanged, error) {
	event := new(CanonicalFactorySwapFeeModuleChanged)
	if err := _CanonicalFactory.contract.UnpackLog(event, "SwapFeeModuleChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CanonicalFactoryTickSpacingEnabledIterator is returned from FilterTickSpacingEnabled and is used to iterate over the raw logs and unpacked data for TickSpacingEnabled events raised by the CanonicalFactory contract.
type CanonicalFactoryTickSpacingEnabledIterator struct {
	Event *CanonicalFactoryTickSpacingEnabled // Event containing the contract specifics and raw log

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
func (it *CanonicalFactoryTickSpacingEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CanonicalFactoryTickSpacingEnabled)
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
		it.Event = new(CanonicalFactoryTickSpacingEnabled)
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
func (it *CanonicalFactoryTickSpacingEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CanonicalFactoryTickSpacingEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CanonicalFactoryTickSpacingEnabled represents a TickSpacingEnabled event raised by the CanonicalFactory contract.
type CanonicalFactoryTickSpacingEnabled struct {
	TickSpacing *big.Int
	Fee         *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTickSpacingEnabled is a free log retrieval operation binding the contract event 0xebafae466a4a780a1d87f5fab2f52fad33be9151a7f69d099e8934c8de85b747.
//
// Solidity: event TickSpacingEnabled(int24 indexed tickSpacing, uint24 indexed fee)
func (_CanonicalFactory *CanonicalFactoryFilterer) FilterTickSpacingEnabled(opts *bind.FilterOpts, tickSpacing []*big.Int, fee []*big.Int) (*CanonicalFactoryTickSpacingEnabledIterator, error) {

	var tickSpacingRule []interface{}
	for _, tickSpacingItem := range tickSpacing {
		tickSpacingRule = append(tickSpacingRule, tickSpacingItem)
	}
	var feeRule []interface{}
	for _, feeItem := range fee {
		feeRule = append(feeRule, feeItem)
	}

	logs, sub, err := _CanonicalFactory.contract.FilterLogs(opts, "TickSpacingEnabled", tickSpacingRule, feeRule)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryTickSpacingEnabledIterator{contract: _CanonicalFactory.contract, event: "TickSpacingEnabled", logs: logs, sub: sub}, nil
}

// WatchTickSpacingEnabled is a free log subscription operation binding the contract event 0xebafae466a4a780a1d87f5fab2f52fad33be9151a7f69d099e8934c8de85b747.
//
// Solidity: event TickSpacingEnabled(int24 indexed tickSpacing, uint24 indexed fee)
func (_CanonicalFactory *CanonicalFactoryFilterer) WatchTickSpacingEnabled(opts *bind.WatchOpts, sink chan<- *CanonicalFactoryTickSpacingEnabled, tickSpacing []*big.Int, fee []*big.Int) (event.Subscription, error) {

	var tickSpacingRule []interface{}
	for _, tickSpacingItem := range tickSpacing {
		tickSpacingRule = append(tickSpacingRule, tickSpacingItem)
	}
	var feeRule []interface{}
	for _, feeItem := range fee {
		feeRule = append(feeRule, feeItem)
	}

	logs, sub, err := _CanonicalFactory.contract.WatchLogs(opts, "TickSpacingEnabled", tickSpacingRule, feeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CanonicalFactoryTickSpacingEnabled)
				if err := _CanonicalFactory.contract.UnpackLog(event, "TickSpacingEnabled", log); err != nil {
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

// ParseTickSpacingEnabled is a log parse operation binding the contract event 0xebafae466a4a780a1d87f5fab2f52fad33be9151a7f69d099e8934c8de85b747.
//
// Solidity: event TickSpacingEnabled(int24 indexed tickSpacing, uint24 indexed fee)
func (_CanonicalFactory *CanonicalFactoryFilterer) ParseTickSpacingEnabled(log types.Log) (*CanonicalFactoryTickSpacingEnabled, error) {
	event := new(CanonicalFactoryTickSpacingEnabled)
	if err := _CanonicalFactory.contract.UnpackLog(event, "TickSpacingEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CanonicalFactoryUnstakedFeeManagerChangedIterator is returned from FilterUnstakedFeeManagerChanged and is used to iterate over the raw logs and unpacked data for UnstakedFeeManagerChanged events raised by the CanonicalFactory contract.
type CanonicalFactoryUnstakedFeeManagerChangedIterator struct {
	Event *CanonicalFactoryUnstakedFeeManagerChanged // Event containing the contract specifics and raw log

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
func (it *CanonicalFactoryUnstakedFeeManagerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CanonicalFactoryUnstakedFeeManagerChanged)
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
		it.Event = new(CanonicalFactoryUnstakedFeeManagerChanged)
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
func (it *CanonicalFactoryUnstakedFeeManagerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CanonicalFactoryUnstakedFeeManagerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CanonicalFactoryUnstakedFeeManagerChanged represents a UnstakedFeeManagerChanged event raised by the CanonicalFactory contract.
type CanonicalFactoryUnstakedFeeManagerChanged struct {
	OldFeeManager common.Address
	NewFeeManager common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterUnstakedFeeManagerChanged is a free log retrieval operation binding the contract event 0x3d7ebe96182c99643ca0c997a416a2a3409baab225f85f50c29fcf0591c820c1.
//
// Solidity: event UnstakedFeeManagerChanged(address indexed oldFeeManager, address indexed newFeeManager)
func (_CanonicalFactory *CanonicalFactoryFilterer) FilterUnstakedFeeManagerChanged(opts *bind.FilterOpts, oldFeeManager []common.Address, newFeeManager []common.Address) (*CanonicalFactoryUnstakedFeeManagerChangedIterator, error) {

	var oldFeeManagerRule []interface{}
	for _, oldFeeManagerItem := range oldFeeManager {
		oldFeeManagerRule = append(oldFeeManagerRule, oldFeeManagerItem)
	}
	var newFeeManagerRule []interface{}
	for _, newFeeManagerItem := range newFeeManager {
		newFeeManagerRule = append(newFeeManagerRule, newFeeManagerItem)
	}

	logs, sub, err := _CanonicalFactory.contract.FilterLogs(opts, "UnstakedFeeManagerChanged", oldFeeManagerRule, newFeeManagerRule)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryUnstakedFeeManagerChangedIterator{contract: _CanonicalFactory.contract, event: "UnstakedFeeManagerChanged", logs: logs, sub: sub}, nil
}

// WatchUnstakedFeeManagerChanged is a free log subscription operation binding the contract event 0x3d7ebe96182c99643ca0c997a416a2a3409baab225f85f50c29fcf0591c820c1.
//
// Solidity: event UnstakedFeeManagerChanged(address indexed oldFeeManager, address indexed newFeeManager)
func (_CanonicalFactory *CanonicalFactoryFilterer) WatchUnstakedFeeManagerChanged(opts *bind.WatchOpts, sink chan<- *CanonicalFactoryUnstakedFeeManagerChanged, oldFeeManager []common.Address, newFeeManager []common.Address) (event.Subscription, error) {

	var oldFeeManagerRule []interface{}
	for _, oldFeeManagerItem := range oldFeeManager {
		oldFeeManagerRule = append(oldFeeManagerRule, oldFeeManagerItem)
	}
	var newFeeManagerRule []interface{}
	for _, newFeeManagerItem := range newFeeManager {
		newFeeManagerRule = append(newFeeManagerRule, newFeeManagerItem)
	}

	logs, sub, err := _CanonicalFactory.contract.WatchLogs(opts, "UnstakedFeeManagerChanged", oldFeeManagerRule, newFeeManagerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CanonicalFactoryUnstakedFeeManagerChanged)
				if err := _CanonicalFactory.contract.UnpackLog(event, "UnstakedFeeManagerChanged", log); err != nil {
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

// ParseUnstakedFeeManagerChanged is a log parse operation binding the contract event 0x3d7ebe96182c99643ca0c997a416a2a3409baab225f85f50c29fcf0591c820c1.
//
// Solidity: event UnstakedFeeManagerChanged(address indexed oldFeeManager, address indexed newFeeManager)
func (_CanonicalFactory *CanonicalFactoryFilterer) ParseUnstakedFeeManagerChanged(log types.Log) (*CanonicalFactoryUnstakedFeeManagerChanged, error) {
	event := new(CanonicalFactoryUnstakedFeeManagerChanged)
	if err := _CanonicalFactory.contract.UnpackLog(event, "UnstakedFeeManagerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CanonicalFactoryUnstakedFeeModuleChangedIterator is returned from FilterUnstakedFeeModuleChanged and is used to iterate over the raw logs and unpacked data for UnstakedFeeModuleChanged events raised by the CanonicalFactory contract.
type CanonicalFactoryUnstakedFeeModuleChangedIterator struct {
	Event *CanonicalFactoryUnstakedFeeModuleChanged // Event containing the contract specifics and raw log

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
func (it *CanonicalFactoryUnstakedFeeModuleChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CanonicalFactoryUnstakedFeeModuleChanged)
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
		it.Event = new(CanonicalFactoryUnstakedFeeModuleChanged)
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
func (it *CanonicalFactoryUnstakedFeeModuleChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CanonicalFactoryUnstakedFeeModuleChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CanonicalFactoryUnstakedFeeModuleChanged represents a UnstakedFeeModuleChanged event raised by the CanonicalFactory contract.
type CanonicalFactoryUnstakedFeeModuleChanged struct {
	OldFeeModule common.Address
	NewFeeModule common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterUnstakedFeeModuleChanged is a free log retrieval operation binding the contract event 0x6520f404f3831947cee8673060459cdfb181b7332aa7580bcce9bf90ef1f0e20.
//
// Solidity: event UnstakedFeeModuleChanged(address indexed oldFeeModule, address indexed newFeeModule)
func (_CanonicalFactory *CanonicalFactoryFilterer) FilterUnstakedFeeModuleChanged(opts *bind.FilterOpts, oldFeeModule []common.Address, newFeeModule []common.Address) (*CanonicalFactoryUnstakedFeeModuleChangedIterator, error) {

	var oldFeeModuleRule []interface{}
	for _, oldFeeModuleItem := range oldFeeModule {
		oldFeeModuleRule = append(oldFeeModuleRule, oldFeeModuleItem)
	}
	var newFeeModuleRule []interface{}
	for _, newFeeModuleItem := range newFeeModule {
		newFeeModuleRule = append(newFeeModuleRule, newFeeModuleItem)
	}

	logs, sub, err := _CanonicalFactory.contract.FilterLogs(opts, "UnstakedFeeModuleChanged", oldFeeModuleRule, newFeeModuleRule)
	if err != nil {
		return nil, err
	}
	return &CanonicalFactoryUnstakedFeeModuleChangedIterator{contract: _CanonicalFactory.contract, event: "UnstakedFeeModuleChanged", logs: logs, sub: sub}, nil
}

// WatchUnstakedFeeModuleChanged is a free log subscription operation binding the contract event 0x6520f404f3831947cee8673060459cdfb181b7332aa7580bcce9bf90ef1f0e20.
//
// Solidity: event UnstakedFeeModuleChanged(address indexed oldFeeModule, address indexed newFeeModule)
func (_CanonicalFactory *CanonicalFactoryFilterer) WatchUnstakedFeeModuleChanged(opts *bind.WatchOpts, sink chan<- *CanonicalFactoryUnstakedFeeModuleChanged, oldFeeModule []common.Address, newFeeModule []common.Address) (event.Subscription, error) {

	var oldFeeModuleRule []interface{}
	for _, oldFeeModuleItem := range oldFeeModule {
		oldFeeModuleRule = append(oldFeeModuleRule, oldFeeModuleItem)
	}
	var newFeeModuleRule []interface{}
	for _, newFeeModuleItem := range newFeeModule {
		newFeeModuleRule = append(newFeeModuleRule, newFeeModuleItem)
	}

	logs, sub, err := _CanonicalFactory.contract.WatchLogs(opts, "UnstakedFeeModuleChanged", oldFeeModuleRule, newFeeModuleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CanonicalFactoryUnstakedFeeModuleChanged)
				if err := _CanonicalFactory.contract.UnpackLog(event, "UnstakedFeeModuleChanged", log); err != nil {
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

// ParseUnstakedFeeModuleChanged is a log parse operation binding the contract event 0x6520f404f3831947cee8673060459cdfb181b7332aa7580bcce9bf90ef1f0e20.
//
// Solidity: event UnstakedFeeModuleChanged(address indexed oldFeeModule, address indexed newFeeModule)
func (_CanonicalFactory *CanonicalFactoryFilterer) ParseUnstakedFeeModuleChanged(log types.Log) (*CanonicalFactoryUnstakedFeeModuleChanged, error) {
	event := new(CanonicalFactoryUnstakedFeeModuleChanged)
	if err := _CanonicalFactory.contract.UnpackLog(event, "UnstakedFeeModuleChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
