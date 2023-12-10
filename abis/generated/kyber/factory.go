// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package kyber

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

// KyberSwapFactoryMetaData contains all meta data concerning the KyberSwapFactory contract.
var KyberSwapFactoryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"stateMutability\":\"nonpayable\",\"inputs\":[{\"type\":\"address\",\"name\":\"_feeToSetter\",\"internalType\":\"address\"}]},{\"type\":\"event\",\"name\":\"PoolCreated\",\"inputs\":[{\"type\":\"address\",\"name\":\"token0\",\"internalType\":\"contractIERC20\",\"indexed\":true},{\"type\":\"address\",\"name\":\"token1\",\"internalType\":\"contractIERC20\",\"indexed\":true},{\"type\":\"address\",\"name\":\"pool\",\"internalType\":\"address\",\"indexed\":false},{\"type\":\"uint32\",\"name\":\"ampBps\",\"internalType\":\"uint32\",\"indexed\":false},{\"type\":\"uint256\",\"name\":\"totalPool\",\"internalType\":\"uint256\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetFeeConfiguration\",\"inputs\":[{\"type\":\"address\",\"name\":\"feeTo\",\"internalType\":\"address\",\"indexed\":false},{\"type\":\"uint16\",\"name\":\"governmentFeeBps\",\"internalType\":\"uint16\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetFeeToSetter\",\"inputs\":[{\"type\":\"address\",\"name\":\"feeToSetter\",\"internalType\":\"address\",\"indexed\":false}],\"anonymous\":false},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"address\"}],\"name\":\"allPools\",\"inputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"allPoolsLength\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[{\"type\":\"address\",\"name\":\"pool\",\"internalType\":\"address\"}],\"name\":\"createPool\",\"inputs\":[{\"type\":\"address\",\"name\":\"tokenA\",\"internalType\":\"contractIERC20\"},{\"type\":\"address\",\"name\":\"tokenB\",\"internalType\":\"contractIERC20\"},{\"type\":\"uint32\",\"name\":\"ampBps\",\"internalType\":\"uint32\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"address\"}],\"name\":\"feeToSetter\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"_feeTo\",\"internalType\":\"address\"},{\"type\":\"uint16\",\"name\":\"_governmentFeeBps\",\"internalType\":\"uint16\"}],\"name\":\"getFeeConfiguration\",\"inputs\":[]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"pool\",\"internalType\":\"address\"}],\"name\":\"getPoolAtIndex\",\"inputs\":[{\"type\":\"address\",\"name\":\"token0\",\"internalType\":\"contractIERC20\"},{\"type\":\"address\",\"name\":\"token1\",\"internalType\":\"contractIERC20\"},{\"type\":\"uint256\",\"name\":\"index\",\"internalType\":\"uint256\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address[]\",\"name\":\"_tokenPools\",\"internalType\":\"address[]\"}],\"name\":\"getPools\",\"inputs\":[{\"type\":\"address\",\"name\":\"token0\",\"internalType\":\"contractIERC20\"},{\"type\":\"address\",\"name\":\"token1\",\"internalType\":\"contractIERC20\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"uint256\",\"name\":\"\",\"internalType\":\"uint256\"}],\"name\":\"getPoolsLength\",\"inputs\":[{\"type\":\"address\",\"name\":\"token0\",\"internalType\":\"contractIERC20\"},{\"type\":\"address\",\"name\":\"token1\",\"internalType\":\"contractIERC20\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"address\"}],\"name\":\"getUnamplifiedPool\",\"inputs\":[{\"type\":\"address\",\"name\":\"\",\"internalType\":\"contractIERC20\"},{\"type\":\"address\",\"name\":\"\",\"internalType\":\"contractIERC20\"}]},{\"type\":\"function\",\"stateMutability\":\"view\",\"outputs\":[{\"type\":\"bool\",\"name\":\"\",\"internalType\":\"bool\"}],\"name\":\"isPool\",\"inputs\":[{\"type\":\"address\",\"name\":\"token0\",\"internalType\":\"contractIERC20\"},{\"type\":\"address\",\"name\":\"token1\",\"internalType\":\"contractIERC20\"},{\"type\":\"address\",\"name\":\"pool\",\"internalType\":\"address\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[],\"name\":\"setFeeConfiguration\",\"inputs\":[{\"type\":\"address\",\"name\":\"_feeTo\",\"internalType\":\"address\"},{\"type\":\"uint16\",\"name\":\"_governmentFeeBps\",\"internalType\":\"uint16\"}]},{\"type\":\"function\",\"stateMutability\":\"nonpayable\",\"outputs\":[],\"name\":\"setFeeToSetter\",\"inputs\":[{\"type\":\"address\",\"name\":\"_feeToSetter\",\"internalType\":\"address\"}]}]",
}

// KyberSwapFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use KyberSwapFactoryMetaData.ABI instead.
var KyberSwapFactoryABI = KyberSwapFactoryMetaData.ABI

// KyberSwapFactory is an auto generated Go binding around an Ethereum contract.
type KyberSwapFactory struct {
	KyberSwapFactoryCaller     // Read-only binding to the contract
	KyberSwapFactoryTransactor // Write-only binding to the contract
	KyberSwapFactoryFilterer   // Log filterer for contract events
}

// KyberSwapFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type KyberSwapFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberSwapFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type KyberSwapFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberSwapFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type KyberSwapFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KyberSwapFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type KyberSwapFactorySession struct {
	Contract     *KyberSwapFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// KyberSwapFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type KyberSwapFactoryCallerSession struct {
	Contract *KyberSwapFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// KyberSwapFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type KyberSwapFactoryTransactorSession struct {
	Contract     *KyberSwapFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// KyberSwapFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type KyberSwapFactoryRaw struct {
	Contract *KyberSwapFactory // Generic contract binding to access the raw methods on
}

// KyberSwapFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type KyberSwapFactoryCallerRaw struct {
	Contract *KyberSwapFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// KyberSwapFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type KyberSwapFactoryTransactorRaw struct {
	Contract *KyberSwapFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewKyberSwapFactory creates a new instance of KyberSwapFactory, bound to a specific deployed contract.
func NewKyberSwapFactory(address common.Address, backend bind.ContractBackend) (*KyberSwapFactory, error) {
	contract, err := bindKyberSwapFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &KyberSwapFactory{KyberSwapFactoryCaller: KyberSwapFactoryCaller{contract: contract}, KyberSwapFactoryTransactor: KyberSwapFactoryTransactor{contract: contract}, KyberSwapFactoryFilterer: KyberSwapFactoryFilterer{contract: contract}}, nil
}

// NewKyberSwapFactoryCaller creates a new read-only instance of KyberSwapFactory, bound to a specific deployed contract.
func NewKyberSwapFactoryCaller(address common.Address, caller bind.ContractCaller) (*KyberSwapFactoryCaller, error) {
	contract, err := bindKyberSwapFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &KyberSwapFactoryCaller{contract: contract}, nil
}

// NewKyberSwapFactoryTransactor creates a new write-only instance of KyberSwapFactory, bound to a specific deployed contract.
func NewKyberSwapFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*KyberSwapFactoryTransactor, error) {
	contract, err := bindKyberSwapFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &KyberSwapFactoryTransactor{contract: contract}, nil
}

// NewKyberSwapFactoryFilterer creates a new log filterer instance of KyberSwapFactory, bound to a specific deployed contract.
func NewKyberSwapFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*KyberSwapFactoryFilterer, error) {
	contract, err := bindKyberSwapFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &KyberSwapFactoryFilterer{contract: contract}, nil
}

// bindKyberSwapFactory binds a generic wrapper to an already deployed contract.
func bindKyberSwapFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := KyberSwapFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KyberSwapFactory *KyberSwapFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KyberSwapFactory.Contract.KyberSwapFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KyberSwapFactory *KyberSwapFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.KyberSwapFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KyberSwapFactory *KyberSwapFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.KyberSwapFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KyberSwapFactory *KyberSwapFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KyberSwapFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KyberSwapFactory *KyberSwapFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KyberSwapFactory *KyberSwapFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.contract.Transact(opts, method, params...)
}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_KyberSwapFactory *KyberSwapFactoryCaller) AllPools(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "allPools", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_KyberSwapFactory *KyberSwapFactorySession) AllPools(arg0 *big.Int) (common.Address, error) {
	return _KyberSwapFactory.Contract.AllPools(&_KyberSwapFactory.CallOpts, arg0)
}

// AllPools is a free data retrieval call binding the contract method 0x41d1de97.
//
// Solidity: function allPools(uint256 ) view returns(address)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) AllPools(arg0 *big.Int) (common.Address, error) {
	return _KyberSwapFactory.Contract.AllPools(&_KyberSwapFactory.CallOpts, arg0)
}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_KyberSwapFactory *KyberSwapFactoryCaller) AllPoolsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "allPoolsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_KyberSwapFactory *KyberSwapFactorySession) AllPoolsLength() (*big.Int, error) {
	return _KyberSwapFactory.Contract.AllPoolsLength(&_KyberSwapFactory.CallOpts)
}

// AllPoolsLength is a free data retrieval call binding the contract method 0xefde4e64.
//
// Solidity: function allPoolsLength() view returns(uint256)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) AllPoolsLength() (*big.Int, error) {
	return _KyberSwapFactory.Contract.AllPoolsLength(&_KyberSwapFactory.CallOpts)
}

// FeeToSetter is a free data retrieval call binding the contract method 0x094b7415.
//
// Solidity: function feeToSetter() view returns(address)
func (_KyberSwapFactory *KyberSwapFactoryCaller) FeeToSetter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "feeToSetter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeToSetter is a free data retrieval call binding the contract method 0x094b7415.
//
// Solidity: function feeToSetter() view returns(address)
func (_KyberSwapFactory *KyberSwapFactorySession) FeeToSetter() (common.Address, error) {
	return _KyberSwapFactory.Contract.FeeToSetter(&_KyberSwapFactory.CallOpts)
}

// FeeToSetter is a free data retrieval call binding the contract method 0x094b7415.
//
// Solidity: function feeToSetter() view returns(address)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) FeeToSetter() (common.Address, error) {
	return _KyberSwapFactory.Contract.FeeToSetter(&_KyberSwapFactory.CallOpts)
}

// GetFeeConfiguration is a free data retrieval call binding the contract method 0xad5cb2e1.
//
// Solidity: function getFeeConfiguration() view returns(address _feeTo, uint16 _governmentFeeBps)
func (_KyberSwapFactory *KyberSwapFactoryCaller) GetFeeConfiguration(opts *bind.CallOpts) (struct {
	FeeTo            common.Address
	GovernmentFeeBps uint16
}, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "getFeeConfiguration")

	outstruct := new(struct {
		FeeTo            common.Address
		GovernmentFeeBps uint16
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeeTo = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.GovernmentFeeBps = *abi.ConvertType(out[1], new(uint16)).(*uint16)

	return *outstruct, err

}

// GetFeeConfiguration is a free data retrieval call binding the contract method 0xad5cb2e1.
//
// Solidity: function getFeeConfiguration() view returns(address _feeTo, uint16 _governmentFeeBps)
func (_KyberSwapFactory *KyberSwapFactorySession) GetFeeConfiguration() (struct {
	FeeTo            common.Address
	GovernmentFeeBps uint16
}, error) {
	return _KyberSwapFactory.Contract.GetFeeConfiguration(&_KyberSwapFactory.CallOpts)
}

// GetFeeConfiguration is a free data retrieval call binding the contract method 0xad5cb2e1.
//
// Solidity: function getFeeConfiguration() view returns(address _feeTo, uint16 _governmentFeeBps)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) GetFeeConfiguration() (struct {
	FeeTo            common.Address
	GovernmentFeeBps uint16
}, error) {
	return _KyberSwapFactory.Contract.GetFeeConfiguration(&_KyberSwapFactory.CallOpts)
}

// GetPoolAtIndex is a free data retrieval call binding the contract method 0x65da9289.
//
// Solidity: function getPoolAtIndex(address token0, address token1, uint256 index) view returns(address pool)
func (_KyberSwapFactory *KyberSwapFactoryCaller) GetPoolAtIndex(opts *bind.CallOpts, token0 common.Address, token1 common.Address, index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "getPoolAtIndex", token0, token1, index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPoolAtIndex is a free data retrieval call binding the contract method 0x65da9289.
//
// Solidity: function getPoolAtIndex(address token0, address token1, uint256 index) view returns(address pool)
func (_KyberSwapFactory *KyberSwapFactorySession) GetPoolAtIndex(token0 common.Address, token1 common.Address, index *big.Int) (common.Address, error) {
	return _KyberSwapFactory.Contract.GetPoolAtIndex(&_KyberSwapFactory.CallOpts, token0, token1, index)
}

// GetPoolAtIndex is a free data retrieval call binding the contract method 0x65da9289.
//
// Solidity: function getPoolAtIndex(address token0, address token1, uint256 index) view returns(address pool)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) GetPoolAtIndex(token0 common.Address, token1 common.Address, index *big.Int) (common.Address, error) {
	return _KyberSwapFactory.Contract.GetPoolAtIndex(&_KyberSwapFactory.CallOpts, token0, token1, index)
}

// GetPools is a free data retrieval call binding the contract method 0x5b1dc86f.
//
// Solidity: function getPools(address token0, address token1) view returns(address[] _tokenPools)
func (_KyberSwapFactory *KyberSwapFactoryCaller) GetPools(opts *bind.CallOpts, token0 common.Address, token1 common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "getPools", token0, token1)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetPools is a free data retrieval call binding the contract method 0x5b1dc86f.
//
// Solidity: function getPools(address token0, address token1) view returns(address[] _tokenPools)
func (_KyberSwapFactory *KyberSwapFactorySession) GetPools(token0 common.Address, token1 common.Address) ([]common.Address, error) {
	return _KyberSwapFactory.Contract.GetPools(&_KyberSwapFactory.CallOpts, token0, token1)
}

// GetPools is a free data retrieval call binding the contract method 0x5b1dc86f.
//
// Solidity: function getPools(address token0, address token1) view returns(address[] _tokenPools)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) GetPools(token0 common.Address, token1 common.Address) ([]common.Address, error) {
	return _KyberSwapFactory.Contract.GetPools(&_KyberSwapFactory.CallOpts, token0, token1)
}

// GetPoolsLength is a free data retrieval call binding the contract method 0x538633df.
//
// Solidity: function getPoolsLength(address token0, address token1) view returns(uint256)
func (_KyberSwapFactory *KyberSwapFactoryCaller) GetPoolsLength(opts *bind.CallOpts, token0 common.Address, token1 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "getPoolsLength", token0, token1)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolsLength is a free data retrieval call binding the contract method 0x538633df.
//
// Solidity: function getPoolsLength(address token0, address token1) view returns(uint256)
func (_KyberSwapFactory *KyberSwapFactorySession) GetPoolsLength(token0 common.Address, token1 common.Address) (*big.Int, error) {
	return _KyberSwapFactory.Contract.GetPoolsLength(&_KyberSwapFactory.CallOpts, token0, token1)
}

// GetPoolsLength is a free data retrieval call binding the contract method 0x538633df.
//
// Solidity: function getPoolsLength(address token0, address token1) view returns(uint256)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) GetPoolsLength(token0 common.Address, token1 common.Address) (*big.Int, error) {
	return _KyberSwapFactory.Contract.GetPoolsLength(&_KyberSwapFactory.CallOpts, token0, token1)
}

// GetUnamplifiedPool is a free data retrieval call binding the contract method 0x3d82497e.
//
// Solidity: function getUnamplifiedPool(address , address ) view returns(address)
func (_KyberSwapFactory *KyberSwapFactoryCaller) GetUnamplifiedPool(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (common.Address, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "getUnamplifiedPool", arg0, arg1)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetUnamplifiedPool is a free data retrieval call binding the contract method 0x3d82497e.
//
// Solidity: function getUnamplifiedPool(address , address ) view returns(address)
func (_KyberSwapFactory *KyberSwapFactorySession) GetUnamplifiedPool(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _KyberSwapFactory.Contract.GetUnamplifiedPool(&_KyberSwapFactory.CallOpts, arg0, arg1)
}

// GetUnamplifiedPool is a free data retrieval call binding the contract method 0x3d82497e.
//
// Solidity: function getUnamplifiedPool(address , address ) view returns(address)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) GetUnamplifiedPool(arg0 common.Address, arg1 common.Address) (common.Address, error) {
	return _KyberSwapFactory.Contract.GetUnamplifiedPool(&_KyberSwapFactory.CallOpts, arg0, arg1)
}

// IsPool is a free data retrieval call binding the contract method 0xeb787f61.
//
// Solidity: function isPool(address token0, address token1, address pool) view returns(bool)
func (_KyberSwapFactory *KyberSwapFactoryCaller) IsPool(opts *bind.CallOpts, token0 common.Address, token1 common.Address, pool common.Address) (bool, error) {
	var out []interface{}
	err := _KyberSwapFactory.contract.Call(opts, &out, "isPool", token0, token1, pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPool is a free data retrieval call binding the contract method 0xeb787f61.
//
// Solidity: function isPool(address token0, address token1, address pool) view returns(bool)
func (_KyberSwapFactory *KyberSwapFactorySession) IsPool(token0 common.Address, token1 common.Address, pool common.Address) (bool, error) {
	return _KyberSwapFactory.Contract.IsPool(&_KyberSwapFactory.CallOpts, token0, token1, pool)
}

// IsPool is a free data retrieval call binding the contract method 0xeb787f61.
//
// Solidity: function isPool(address token0, address token1, address pool) view returns(bool)
func (_KyberSwapFactory *KyberSwapFactoryCallerSession) IsPool(token0 common.Address, token1 common.Address, pool common.Address) (bool, error) {
	return _KyberSwapFactory.Contract.IsPool(&_KyberSwapFactory.CallOpts, token0, token1, pool)
}

// CreatePool is a paid mutator transaction binding the contract method 0x8fd64840.
//
// Solidity: function createPool(address tokenA, address tokenB, uint32 ampBps) returns(address pool)
func (_KyberSwapFactory *KyberSwapFactoryTransactor) CreatePool(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address, ampBps uint32) (*types.Transaction, error) {
	return _KyberSwapFactory.contract.Transact(opts, "createPool", tokenA, tokenB, ampBps)
}

// CreatePool is a paid mutator transaction binding the contract method 0x8fd64840.
//
// Solidity: function createPool(address tokenA, address tokenB, uint32 ampBps) returns(address pool)
func (_KyberSwapFactory *KyberSwapFactorySession) CreatePool(tokenA common.Address, tokenB common.Address, ampBps uint32) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.CreatePool(&_KyberSwapFactory.TransactOpts, tokenA, tokenB, ampBps)
}

// CreatePool is a paid mutator transaction binding the contract method 0x8fd64840.
//
// Solidity: function createPool(address tokenA, address tokenB, uint32 ampBps) returns(address pool)
func (_KyberSwapFactory *KyberSwapFactoryTransactorSession) CreatePool(tokenA common.Address, tokenB common.Address, ampBps uint32) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.CreatePool(&_KyberSwapFactory.TransactOpts, tokenA, tokenB, ampBps)
}

// SetFeeConfiguration is a paid mutator transaction binding the contract method 0x2900909d.
//
// Solidity: function setFeeConfiguration(address _feeTo, uint16 _governmentFeeBps) returns()
func (_KyberSwapFactory *KyberSwapFactoryTransactor) SetFeeConfiguration(opts *bind.TransactOpts, _feeTo common.Address, _governmentFeeBps uint16) (*types.Transaction, error) {
	return _KyberSwapFactory.contract.Transact(opts, "setFeeConfiguration", _feeTo, _governmentFeeBps)
}

// SetFeeConfiguration is a paid mutator transaction binding the contract method 0x2900909d.
//
// Solidity: function setFeeConfiguration(address _feeTo, uint16 _governmentFeeBps) returns()
func (_KyberSwapFactory *KyberSwapFactorySession) SetFeeConfiguration(_feeTo common.Address, _governmentFeeBps uint16) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.SetFeeConfiguration(&_KyberSwapFactory.TransactOpts, _feeTo, _governmentFeeBps)
}

// SetFeeConfiguration is a paid mutator transaction binding the contract method 0x2900909d.
//
// Solidity: function setFeeConfiguration(address _feeTo, uint16 _governmentFeeBps) returns()
func (_KyberSwapFactory *KyberSwapFactoryTransactorSession) SetFeeConfiguration(_feeTo common.Address, _governmentFeeBps uint16) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.SetFeeConfiguration(&_KyberSwapFactory.TransactOpts, _feeTo, _governmentFeeBps)
}

// SetFeeToSetter is a paid mutator transaction binding the contract method 0xa2e74af6.
//
// Solidity: function setFeeToSetter(address _feeToSetter) returns()
func (_KyberSwapFactory *KyberSwapFactoryTransactor) SetFeeToSetter(opts *bind.TransactOpts, _feeToSetter common.Address) (*types.Transaction, error) {
	return _KyberSwapFactory.contract.Transact(opts, "setFeeToSetter", _feeToSetter)
}

// SetFeeToSetter is a paid mutator transaction binding the contract method 0xa2e74af6.
//
// Solidity: function setFeeToSetter(address _feeToSetter) returns()
func (_KyberSwapFactory *KyberSwapFactorySession) SetFeeToSetter(_feeToSetter common.Address) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.SetFeeToSetter(&_KyberSwapFactory.TransactOpts, _feeToSetter)
}

// SetFeeToSetter is a paid mutator transaction binding the contract method 0xa2e74af6.
//
// Solidity: function setFeeToSetter(address _feeToSetter) returns()
func (_KyberSwapFactory *KyberSwapFactoryTransactorSession) SetFeeToSetter(_feeToSetter common.Address) (*types.Transaction, error) {
	return _KyberSwapFactory.Contract.SetFeeToSetter(&_KyberSwapFactory.TransactOpts, _feeToSetter)
}

// KyberSwapFactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the KyberSwapFactory contract.
type KyberSwapFactoryPoolCreatedIterator struct {
	Event *KyberSwapFactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *KyberSwapFactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapFactoryPoolCreated)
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
		it.Event = new(KyberSwapFactoryPoolCreated)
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
func (it *KyberSwapFactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapFactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapFactoryPoolCreated represents a PoolCreated event raised by the KyberSwapFactory contract.
type KyberSwapFactoryPoolCreated struct {
	Token0    common.Address
	Token1    common.Address
	Pool      common.Address
	AmpBps    uint32
	TotalPool *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0xfc574402c445e75f2b79b67884ff9c662244dce454c5ae68935fcd0bebb7c8ff.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, address pool, uint32 ampBps, uint256 totalPool)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*KyberSwapFactoryPoolCreatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _KyberSwapFactory.contract.FilterLogs(opts, "PoolCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &KyberSwapFactoryPoolCreatedIterator{contract: _KyberSwapFactory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0xfc574402c445e75f2b79b67884ff9c662244dce454c5ae68935fcd0bebb7c8ff.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, address pool, uint32 ampBps, uint256 totalPool)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *KyberSwapFactoryPoolCreated, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _KyberSwapFactory.contract.WatchLogs(opts, "PoolCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapFactoryPoolCreated)
				if err := _KyberSwapFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0xfc574402c445e75f2b79b67884ff9c662244dce454c5ae68935fcd0bebb7c8ff.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, address pool, uint32 ampBps, uint256 totalPool)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) ParsePoolCreated(log types.Log) (*KyberSwapFactoryPoolCreated, error) {
	event := new(KyberSwapFactoryPoolCreated)
	if err := _KyberSwapFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberSwapFactorySetFeeConfigurationIterator is returned from FilterSetFeeConfiguration and is used to iterate over the raw logs and unpacked data for SetFeeConfiguration events raised by the KyberSwapFactory contract.
type KyberSwapFactorySetFeeConfigurationIterator struct {
	Event *KyberSwapFactorySetFeeConfiguration // Event containing the contract specifics and raw log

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
func (it *KyberSwapFactorySetFeeConfigurationIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapFactorySetFeeConfiguration)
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
		it.Event = new(KyberSwapFactorySetFeeConfiguration)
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
func (it *KyberSwapFactorySetFeeConfigurationIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapFactorySetFeeConfigurationIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapFactorySetFeeConfiguration represents a SetFeeConfiguration event raised by the KyberSwapFactory contract.
type KyberSwapFactorySetFeeConfiguration struct {
	FeeTo            common.Address
	GovernmentFeeBps uint16
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterSetFeeConfiguration is a free log retrieval operation binding the contract event 0xce65ee4e1b50c25affcecb736ecf577b5c46ff900efade2a6214267a8707628e.
//
// Solidity: event SetFeeConfiguration(address feeTo, uint16 governmentFeeBps)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) FilterSetFeeConfiguration(opts *bind.FilterOpts) (*KyberSwapFactorySetFeeConfigurationIterator, error) {

	logs, sub, err := _KyberSwapFactory.contract.FilterLogs(opts, "SetFeeConfiguration")
	if err != nil {
		return nil, err
	}
	return &KyberSwapFactorySetFeeConfigurationIterator{contract: _KyberSwapFactory.contract, event: "SetFeeConfiguration", logs: logs, sub: sub}, nil
}

// WatchSetFeeConfiguration is a free log subscription operation binding the contract event 0xce65ee4e1b50c25affcecb736ecf577b5c46ff900efade2a6214267a8707628e.
//
// Solidity: event SetFeeConfiguration(address feeTo, uint16 governmentFeeBps)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) WatchSetFeeConfiguration(opts *bind.WatchOpts, sink chan<- *KyberSwapFactorySetFeeConfiguration) (event.Subscription, error) {

	logs, sub, err := _KyberSwapFactory.contract.WatchLogs(opts, "SetFeeConfiguration")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapFactorySetFeeConfiguration)
				if err := _KyberSwapFactory.contract.UnpackLog(event, "SetFeeConfiguration", log); err != nil {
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

// ParseSetFeeConfiguration is a log parse operation binding the contract event 0xce65ee4e1b50c25affcecb736ecf577b5c46ff900efade2a6214267a8707628e.
//
// Solidity: event SetFeeConfiguration(address feeTo, uint16 governmentFeeBps)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) ParseSetFeeConfiguration(log types.Log) (*KyberSwapFactorySetFeeConfiguration, error) {
	event := new(KyberSwapFactorySetFeeConfiguration)
	if err := _KyberSwapFactory.contract.UnpackLog(event, "SetFeeConfiguration", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KyberSwapFactorySetFeeToSetterIterator is returned from FilterSetFeeToSetter and is used to iterate over the raw logs and unpacked data for SetFeeToSetter events raised by the KyberSwapFactory contract.
type KyberSwapFactorySetFeeToSetterIterator struct {
	Event *KyberSwapFactorySetFeeToSetter // Event containing the contract specifics and raw log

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
func (it *KyberSwapFactorySetFeeToSetterIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KyberSwapFactorySetFeeToSetter)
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
		it.Event = new(KyberSwapFactorySetFeeToSetter)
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
func (it *KyberSwapFactorySetFeeToSetterIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KyberSwapFactorySetFeeToSetterIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KyberSwapFactorySetFeeToSetter represents a SetFeeToSetter event raised by the KyberSwapFactory contract.
type KyberSwapFactorySetFeeToSetter struct {
	FeeToSetter common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSetFeeToSetter is a free log retrieval operation binding the contract event 0x66330d9620e4f36ed52d5f7b79fa819b71c33037004c3889a3601b06c68da7cc.
//
// Solidity: event SetFeeToSetter(address feeToSetter)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) FilterSetFeeToSetter(opts *bind.FilterOpts) (*KyberSwapFactorySetFeeToSetterIterator, error) {

	logs, sub, err := _KyberSwapFactory.contract.FilterLogs(opts, "SetFeeToSetter")
	if err != nil {
		return nil, err
	}
	return &KyberSwapFactorySetFeeToSetterIterator{contract: _KyberSwapFactory.contract, event: "SetFeeToSetter", logs: logs, sub: sub}, nil
}

// WatchSetFeeToSetter is a free log subscription operation binding the contract event 0x66330d9620e4f36ed52d5f7b79fa819b71c33037004c3889a3601b06c68da7cc.
//
// Solidity: event SetFeeToSetter(address feeToSetter)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) WatchSetFeeToSetter(opts *bind.WatchOpts, sink chan<- *KyberSwapFactorySetFeeToSetter) (event.Subscription, error) {

	logs, sub, err := _KyberSwapFactory.contract.WatchLogs(opts, "SetFeeToSetter")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KyberSwapFactorySetFeeToSetter)
				if err := _KyberSwapFactory.contract.UnpackLog(event, "SetFeeToSetter", log); err != nil {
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

// ParseSetFeeToSetter is a log parse operation binding the contract event 0x66330d9620e4f36ed52d5f7b79fa819b71c33037004c3889a3601b06c68da7cc.
//
// Solidity: event SetFeeToSetter(address feeToSetter)
func (_KyberSwapFactory *KyberSwapFactoryFilterer) ParseSetFeeToSetter(log types.Log) (*KyberSwapFactorySetFeeToSetter, error) {
	event := new(KyberSwapFactorySetFeeToSetter)
	if err := _KyberSwapFactory.contract.UnpackLog(event, "SetFeeToSetter", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
