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

// SolidlyFactoryMetaData contains all meta data concerning the SolidlyFactory contract.
var SolidlyFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"stable\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"PairCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"stable\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"PairCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token1\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"stable\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"PoolCreated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"acceptPauser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"allPairs\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allPairsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"stable\",\"type\":\"bool\"}],\"name\":\"createPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInitializable\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"name\":\"getPair\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"isPair\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isPaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pairCodeHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauser\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingPauser\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_state\",\"type\":\"bool\"}],\"name\":\"setPause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pauser\",\"type\":\"address\"}],\"name\":\"setPauser\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"stable\",\"type\":\"bool\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// SolidlyFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use SolidlyFactoryMetaData.ABI instead.
var SolidlyFactoryABI = SolidlyFactoryMetaData.ABI

// SolidlyFactory is an auto generated Go binding around an Ethereum contract.
type SolidlyFactory struct {
	SolidlyFactoryCaller     // Read-only binding to the contract
	SolidlyFactoryTransactor // Write-only binding to the contract
	SolidlyFactoryFilterer   // Log filterer for contract events
}

// SolidlyFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type SolidlyFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SolidlyFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SolidlyFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SolidlyFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SolidlyFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SolidlyFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SolidlyFactorySession struct {
	Contract     *SolidlyFactory   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SolidlyFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SolidlyFactoryCallerSession struct {
	Contract *SolidlyFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// SolidlyFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SolidlyFactoryTransactorSession struct {
	Contract     *SolidlyFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// SolidlyFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type SolidlyFactoryRaw struct {
	Contract *SolidlyFactory // Generic contract binding to access the raw methods on
}

// SolidlyFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SolidlyFactoryCallerRaw struct {
	Contract *SolidlyFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// SolidlyFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SolidlyFactoryTransactorRaw struct {
	Contract *SolidlyFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSolidlyFactory creates a new instance of SolidlyFactory, bound to a specific deployed contract.
func NewSolidlyFactory(address common.Address, backend bind.ContractBackend) (*SolidlyFactory, error) {
	contract, err := bindSolidlyFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SolidlyFactory{SolidlyFactoryCaller: SolidlyFactoryCaller{contract: contract}, SolidlyFactoryTransactor: SolidlyFactoryTransactor{contract: contract}, SolidlyFactoryFilterer: SolidlyFactoryFilterer{contract: contract}}, nil
}

// NewSolidlyFactoryCaller creates a new read-only instance of SolidlyFactory, bound to a specific deployed contract.
func NewSolidlyFactoryCaller(address common.Address, caller bind.ContractCaller) (*SolidlyFactoryCaller, error) {
	contract, err := bindSolidlyFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SolidlyFactoryCaller{contract: contract}, nil
}

// NewSolidlyFactoryTransactor creates a new write-only instance of SolidlyFactory, bound to a specific deployed contract.
func NewSolidlyFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*SolidlyFactoryTransactor, error) {
	contract, err := bindSolidlyFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SolidlyFactoryTransactor{contract: contract}, nil
}

// NewSolidlyFactoryFilterer creates a new log filterer instance of SolidlyFactory, bound to a specific deployed contract.
func NewSolidlyFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*SolidlyFactoryFilterer, error) {
	contract, err := bindSolidlyFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SolidlyFactoryFilterer{contract: contract}, nil
}

// bindSolidlyFactory binds a generic wrapper to an already deployed contract.
func bindSolidlyFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SolidlyFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SolidlyFactory *SolidlyFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SolidlyFactory.Contract.SolidlyFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SolidlyFactory *SolidlyFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.SolidlyFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SolidlyFactory *SolidlyFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.SolidlyFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SolidlyFactory *SolidlyFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SolidlyFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SolidlyFactory *SolidlyFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SolidlyFactory *SolidlyFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.contract.Transact(opts, method, params...)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_SolidlyFactory *SolidlyFactoryCaller) AllPairs(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "allPairs", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_SolidlyFactory *SolidlyFactorySession) AllPairs(arg0 *big.Int) (common.Address, error) {
	return _SolidlyFactory.Contract.AllPairs(&_SolidlyFactory.CallOpts, arg0)
}

// AllPairs is a free data retrieval call binding the contract method 0x1e3dd18b.
//
// Solidity: function allPairs(uint256 ) view returns(address)
func (_SolidlyFactory *SolidlyFactoryCallerSession) AllPairs(arg0 *big.Int) (common.Address, error) {
	return _SolidlyFactory.Contract.AllPairs(&_SolidlyFactory.CallOpts, arg0)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_SolidlyFactory *SolidlyFactoryCaller) AllPairsLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "allPairsLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_SolidlyFactory *SolidlyFactorySession) AllPairsLength() (*big.Int, error) {
	return _SolidlyFactory.Contract.AllPairsLength(&_SolidlyFactory.CallOpts)
}

// AllPairsLength is a free data retrieval call binding the contract method 0x574f2ba3.
//
// Solidity: function allPairsLength() view returns(uint256)
func (_SolidlyFactory *SolidlyFactoryCallerSession) AllPairsLength() (*big.Int, error) {
	return _SolidlyFactory.Contract.AllPairsLength(&_SolidlyFactory.CallOpts)
}

// GetInitializable is a free data retrieval call binding the contract method 0xeb13c4cf.
//
// Solidity: function getInitializable() view returns(address, address, bool)
func (_SolidlyFactory *SolidlyFactoryCaller) GetInitializable(opts *bind.CallOpts) (common.Address, common.Address, bool, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "getInitializable")

	if err != nil {
		return *new(common.Address), *new(common.Address), *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	out1 := *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	out2 := *abi.ConvertType(out[2], new(bool)).(*bool)

	return out0, out1, out2, err

}

// GetInitializable is a free data retrieval call binding the contract method 0xeb13c4cf.
//
// Solidity: function getInitializable() view returns(address, address, bool)
func (_SolidlyFactory *SolidlyFactorySession) GetInitializable() (common.Address, common.Address, bool, error) {
	return _SolidlyFactory.Contract.GetInitializable(&_SolidlyFactory.CallOpts)
}

// GetInitializable is a free data retrieval call binding the contract method 0xeb13c4cf.
//
// Solidity: function getInitializable() view returns(address, address, bool)
func (_SolidlyFactory *SolidlyFactoryCallerSession) GetInitializable() (common.Address, common.Address, bool, error) {
	return _SolidlyFactory.Contract.GetInitializable(&_SolidlyFactory.CallOpts)
}

// GetPair is a free data retrieval call binding the contract method 0x6801cc30.
//
// Solidity: function getPair(address , address , bool ) view returns(address)
func (_SolidlyFactory *SolidlyFactoryCaller) GetPair(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, arg2 bool) (common.Address, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "getPair", arg0, arg1, arg2)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPair is a free data retrieval call binding the contract method 0x6801cc30.
//
// Solidity: function getPair(address , address , bool ) view returns(address)
func (_SolidlyFactory *SolidlyFactorySession) GetPair(arg0 common.Address, arg1 common.Address, arg2 bool) (common.Address, error) {
	return _SolidlyFactory.Contract.GetPair(&_SolidlyFactory.CallOpts, arg0, arg1, arg2)
}

// GetPair is a free data retrieval call binding the contract method 0x6801cc30.
//
// Solidity: function getPair(address , address , bool ) view returns(address)
func (_SolidlyFactory *SolidlyFactoryCallerSession) GetPair(arg0 common.Address, arg1 common.Address, arg2 bool) (common.Address, error) {
	return _SolidlyFactory.Contract.GetPair(&_SolidlyFactory.CallOpts, arg0, arg1, arg2)
}

// GetPool is a free data retrieval call binding the contract method 0x79bc57d5.
//
// Solidity: function getPool(address tokenA, address tokenB, bool stable) view returns(address)
func (_SolidlyFactory *SolidlyFactoryCaller) GetPool(opts *bind.CallOpts, tokenA common.Address, tokenB common.Address, stable bool) (common.Address, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "getPool", tokenA, tokenB, stable)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0x79bc57d5.
//
// Solidity: function getPool(address tokenA, address tokenB, bool stable) view returns(address)
func (_SolidlyFactory *SolidlyFactorySession) GetPool(tokenA common.Address, tokenB common.Address, stable bool) (common.Address, error) {
	return _SolidlyFactory.Contract.GetPool(&_SolidlyFactory.CallOpts, tokenA, tokenB, stable)
}

// GetPool is a free data retrieval call binding the contract method 0x79bc57d5.
//
// Solidity: function getPool(address tokenA, address tokenB, bool stable) view returns(address)
func (_SolidlyFactory *SolidlyFactoryCallerSession) GetPool(tokenA common.Address, tokenB common.Address, stable bool) (common.Address, error) {
	return _SolidlyFactory.Contract.GetPool(&_SolidlyFactory.CallOpts, tokenA, tokenB, stable)
}

// IsPair is a free data retrieval call binding the contract method 0xe5e31b13.
//
// Solidity: function isPair(address ) view returns(bool)
func (_SolidlyFactory *SolidlyFactoryCaller) IsPair(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "isPair", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPair is a free data retrieval call binding the contract method 0xe5e31b13.
//
// Solidity: function isPair(address ) view returns(bool)
func (_SolidlyFactory *SolidlyFactorySession) IsPair(arg0 common.Address) (bool, error) {
	return _SolidlyFactory.Contract.IsPair(&_SolidlyFactory.CallOpts, arg0)
}

// IsPair is a free data retrieval call binding the contract method 0xe5e31b13.
//
// Solidity: function isPair(address ) view returns(bool)
func (_SolidlyFactory *SolidlyFactoryCallerSession) IsPair(arg0 common.Address) (bool, error) {
	return _SolidlyFactory.Contract.IsPair(&_SolidlyFactory.CallOpts, arg0)
}

// IsPaused is a free data retrieval call binding the contract method 0xb187bd26.
//
// Solidity: function isPaused() view returns(bool)
func (_SolidlyFactory *SolidlyFactoryCaller) IsPaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "isPaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPaused is a free data retrieval call binding the contract method 0xb187bd26.
//
// Solidity: function isPaused() view returns(bool)
func (_SolidlyFactory *SolidlyFactorySession) IsPaused() (bool, error) {
	return _SolidlyFactory.Contract.IsPaused(&_SolidlyFactory.CallOpts)
}

// IsPaused is a free data retrieval call binding the contract method 0xb187bd26.
//
// Solidity: function isPaused() view returns(bool)
func (_SolidlyFactory *SolidlyFactoryCallerSession) IsPaused() (bool, error) {
	return _SolidlyFactory.Contract.IsPaused(&_SolidlyFactory.CallOpts)
}

// PairCodeHash is a free data retrieval call binding the contract method 0x9aab9248.
//
// Solidity: function pairCodeHash() pure returns(bytes32)
func (_SolidlyFactory *SolidlyFactoryCaller) PairCodeHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "pairCodeHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PairCodeHash is a free data retrieval call binding the contract method 0x9aab9248.
//
// Solidity: function pairCodeHash() pure returns(bytes32)
func (_SolidlyFactory *SolidlyFactorySession) PairCodeHash() ([32]byte, error) {
	return _SolidlyFactory.Contract.PairCodeHash(&_SolidlyFactory.CallOpts)
}

// PairCodeHash is a free data retrieval call binding the contract method 0x9aab9248.
//
// Solidity: function pairCodeHash() pure returns(bytes32)
func (_SolidlyFactory *SolidlyFactoryCallerSession) PairCodeHash() ([32]byte, error) {
	return _SolidlyFactory.Contract.PairCodeHash(&_SolidlyFactory.CallOpts)
}

// Pauser is a free data retrieval call binding the contract method 0x9fd0506d.
//
// Solidity: function pauser() view returns(address)
func (_SolidlyFactory *SolidlyFactoryCaller) Pauser(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "pauser")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pauser is a free data retrieval call binding the contract method 0x9fd0506d.
//
// Solidity: function pauser() view returns(address)
func (_SolidlyFactory *SolidlyFactorySession) Pauser() (common.Address, error) {
	return _SolidlyFactory.Contract.Pauser(&_SolidlyFactory.CallOpts)
}

// Pauser is a free data retrieval call binding the contract method 0x9fd0506d.
//
// Solidity: function pauser() view returns(address)
func (_SolidlyFactory *SolidlyFactoryCallerSession) Pauser() (common.Address, error) {
	return _SolidlyFactory.Contract.Pauser(&_SolidlyFactory.CallOpts)
}

// PendingPauser is a free data retrieval call binding the contract method 0x9a7165e4.
//
// Solidity: function pendingPauser() view returns(address)
func (_SolidlyFactory *SolidlyFactoryCaller) PendingPauser(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SolidlyFactory.contract.Call(opts, &out, "pendingPauser")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingPauser is a free data retrieval call binding the contract method 0x9a7165e4.
//
// Solidity: function pendingPauser() view returns(address)
func (_SolidlyFactory *SolidlyFactorySession) PendingPauser() (common.Address, error) {
	return _SolidlyFactory.Contract.PendingPauser(&_SolidlyFactory.CallOpts)
}

// PendingPauser is a free data retrieval call binding the contract method 0x9a7165e4.
//
// Solidity: function pendingPauser() view returns(address)
func (_SolidlyFactory *SolidlyFactoryCallerSession) PendingPauser() (common.Address, error) {
	return _SolidlyFactory.Contract.PendingPauser(&_SolidlyFactory.CallOpts)
}

// AcceptPauser is a paid mutator transaction binding the contract method 0x167a6f90.
//
// Solidity: function acceptPauser() returns()
func (_SolidlyFactory *SolidlyFactoryTransactor) AcceptPauser(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SolidlyFactory.contract.Transact(opts, "acceptPauser")
}

// AcceptPauser is a paid mutator transaction binding the contract method 0x167a6f90.
//
// Solidity: function acceptPauser() returns()
func (_SolidlyFactory *SolidlyFactorySession) AcceptPauser() (*types.Transaction, error) {
	return _SolidlyFactory.Contract.AcceptPauser(&_SolidlyFactory.TransactOpts)
}

// AcceptPauser is a paid mutator transaction binding the contract method 0x167a6f90.
//
// Solidity: function acceptPauser() returns()
func (_SolidlyFactory *SolidlyFactoryTransactorSession) AcceptPauser() (*types.Transaction, error) {
	return _SolidlyFactory.Contract.AcceptPauser(&_SolidlyFactory.TransactOpts)
}

// CreatePair is a paid mutator transaction binding the contract method 0x82dfdce4.
//
// Solidity: function createPair(address tokenA, address tokenB, bool stable) returns(address pair)
func (_SolidlyFactory *SolidlyFactoryTransactor) CreatePair(opts *bind.TransactOpts, tokenA common.Address, tokenB common.Address, stable bool) (*types.Transaction, error) {
	return _SolidlyFactory.contract.Transact(opts, "createPair", tokenA, tokenB, stable)
}

// CreatePair is a paid mutator transaction binding the contract method 0x82dfdce4.
//
// Solidity: function createPair(address tokenA, address tokenB, bool stable) returns(address pair)
func (_SolidlyFactory *SolidlyFactorySession) CreatePair(tokenA common.Address, tokenB common.Address, stable bool) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.CreatePair(&_SolidlyFactory.TransactOpts, tokenA, tokenB, stable)
}

// CreatePair is a paid mutator transaction binding the contract method 0x82dfdce4.
//
// Solidity: function createPair(address tokenA, address tokenB, bool stable) returns(address pair)
func (_SolidlyFactory *SolidlyFactoryTransactorSession) CreatePair(tokenA common.Address, tokenB common.Address, stable bool) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.CreatePair(&_SolidlyFactory.TransactOpts, tokenA, tokenB, stable)
}

// SetPause is a paid mutator transaction binding the contract method 0xbedb86fb.
//
// Solidity: function setPause(bool _state) returns()
func (_SolidlyFactory *SolidlyFactoryTransactor) SetPause(opts *bind.TransactOpts, _state bool) (*types.Transaction, error) {
	return _SolidlyFactory.contract.Transact(opts, "setPause", _state)
}

// SetPause is a paid mutator transaction binding the contract method 0xbedb86fb.
//
// Solidity: function setPause(bool _state) returns()
func (_SolidlyFactory *SolidlyFactorySession) SetPause(_state bool) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.SetPause(&_SolidlyFactory.TransactOpts, _state)
}

// SetPause is a paid mutator transaction binding the contract method 0xbedb86fb.
//
// Solidity: function setPause(bool _state) returns()
func (_SolidlyFactory *SolidlyFactoryTransactorSession) SetPause(_state bool) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.SetPause(&_SolidlyFactory.TransactOpts, _state)
}

// SetPauser is a paid mutator transaction binding the contract method 0x2d88af4a.
//
// Solidity: function setPauser(address _pauser) returns()
func (_SolidlyFactory *SolidlyFactoryTransactor) SetPauser(opts *bind.TransactOpts, _pauser common.Address) (*types.Transaction, error) {
	return _SolidlyFactory.contract.Transact(opts, "setPauser", _pauser)
}

// SetPauser is a paid mutator transaction binding the contract method 0x2d88af4a.
//
// Solidity: function setPauser(address _pauser) returns()
func (_SolidlyFactory *SolidlyFactorySession) SetPauser(_pauser common.Address) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.SetPauser(&_SolidlyFactory.TransactOpts, _pauser)
}

// SetPauser is a paid mutator transaction binding the contract method 0x2d88af4a.
//
// Solidity: function setPauser(address _pauser) returns()
func (_SolidlyFactory *SolidlyFactoryTransactorSession) SetPauser(_pauser common.Address) (*types.Transaction, error) {
	return _SolidlyFactory.Contract.SetPauser(&_SolidlyFactory.TransactOpts, _pauser)
}

// SolidlyFactoryPairCreatedIterator is returned from FilterPairCreated and is used to iterate over the raw logs and unpacked data for PairCreated events raised by the SolidlyFactory contract.
type SolidlyFactoryPairCreatedIterator struct {
	Event *SolidlyFactoryPairCreated // Event containing the contract specifics and raw log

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
func (it *SolidlyFactoryPairCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SolidlyFactoryPairCreated)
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
		it.Event = new(SolidlyFactoryPairCreated)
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
func (it *SolidlyFactoryPairCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SolidlyFactoryPairCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SolidlyFactoryPairCreated represents a PairCreated event raised by the SolidlyFactory contract.
type SolidlyFactoryPairCreated struct {
	Token0 common.Address
	Token1 common.Address
	Stable bool
	Pair   common.Address
	Arg4   *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPairCreated is a free log retrieval operation binding the contract event 0xc4805696c66d7cf352fc1d6bb633ad5ee82f6cb577c453024b6e0eb8306c6fc9.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, bool stable, address pair, uint256 arg4)
func (_SolidlyFactory *SolidlyFactoryFilterer) FilterPairCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*SolidlyFactoryPairCreatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SolidlyFactory.contract.FilterLogs(opts, "PairCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &SolidlyFactoryPairCreatedIterator{contract: _SolidlyFactory.contract, event: "PairCreated", logs: logs, sub: sub}, nil
}

// WatchPairCreated is a free log subscription operation binding the contract event 0xc4805696c66d7cf352fc1d6bb633ad5ee82f6cb577c453024b6e0eb8306c6fc9.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, bool stable, address pair, uint256 arg4)
func (_SolidlyFactory *SolidlyFactoryFilterer) WatchPairCreated(opts *bind.WatchOpts, sink chan<- *SolidlyFactoryPairCreated, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SolidlyFactory.contract.WatchLogs(opts, "PairCreated", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SolidlyFactoryPairCreated)
				if err := _SolidlyFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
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

// ParsePairCreated is a log parse operation binding the contract event 0xc4805696c66d7cf352fc1d6bb633ad5ee82f6cb577c453024b6e0eb8306c6fc9.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, bool stable, address pair, uint256 arg4)
func (_SolidlyFactory *SolidlyFactoryFilterer) ParsePairCreated(log types.Log) (*SolidlyFactoryPairCreated, error) {
	event := new(SolidlyFactoryPairCreated)
	if err := _SolidlyFactory.contract.UnpackLog(event, "PairCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SolidlyFactoryPairCreated0Iterator is returned from FilterPairCreated0 and is used to iterate over the raw logs and unpacked data for PairCreated0 events raised by the SolidlyFactory contract.
type SolidlyFactoryPairCreated0Iterator struct {
	Event *SolidlyFactoryPairCreated0 // Event containing the contract specifics and raw log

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
func (it *SolidlyFactoryPairCreated0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SolidlyFactoryPairCreated0)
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
		it.Event = new(SolidlyFactoryPairCreated0)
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
func (it *SolidlyFactoryPairCreated0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SolidlyFactoryPairCreated0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SolidlyFactoryPairCreated0 represents a PairCreated0 event raised by the SolidlyFactory contract.
type SolidlyFactoryPairCreated0 struct {
	Token0 common.Address
	Token1 common.Address
	Stable bool
	Pair   common.Address
	Arg4   *big.Int
	Fee    *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPairCreated0 is a free log retrieval operation binding the contract event 0x25bc54a32c894b07fd47ed3cc4296ec7d97a974e5ebd17c9f5163afddaf107fa.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, bool stable, address pair, uint256 arg4, uint256 fee)
func (_SolidlyFactory *SolidlyFactoryFilterer) FilterPairCreated0(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address) (*SolidlyFactoryPairCreated0Iterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SolidlyFactory.contract.FilterLogs(opts, "PairCreated0", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return &SolidlyFactoryPairCreated0Iterator{contract: _SolidlyFactory.contract, event: "PairCreated0", logs: logs, sub: sub}, nil
}

// WatchPairCreated0 is a free log subscription operation binding the contract event 0x25bc54a32c894b07fd47ed3cc4296ec7d97a974e5ebd17c9f5163afddaf107fa.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, bool stable, address pair, uint256 arg4, uint256 fee)
func (_SolidlyFactory *SolidlyFactoryFilterer) WatchPairCreated0(opts *bind.WatchOpts, sink chan<- *SolidlyFactoryPairCreated0, token0 []common.Address, token1 []common.Address) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}

	logs, sub, err := _SolidlyFactory.contract.WatchLogs(opts, "PairCreated0", token0Rule, token1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SolidlyFactoryPairCreated0)
				if err := _SolidlyFactory.contract.UnpackLog(event, "PairCreated0", log); err != nil {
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

// ParsePairCreated0 is a log parse operation binding the contract event 0x25bc54a32c894b07fd47ed3cc4296ec7d97a974e5ebd17c9f5163afddaf107fa.
//
// Solidity: event PairCreated(address indexed token0, address indexed token1, bool stable, address pair, uint256 arg4, uint256 fee)
func (_SolidlyFactory *SolidlyFactoryFilterer) ParsePairCreated0(log types.Log) (*SolidlyFactoryPairCreated0, error) {
	event := new(SolidlyFactoryPairCreated0)
	if err := _SolidlyFactory.contract.UnpackLog(event, "PairCreated0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SolidlyFactoryPoolCreatedIterator is returned from FilterPoolCreated and is used to iterate over the raw logs and unpacked data for PoolCreated events raised by the SolidlyFactory contract.
type SolidlyFactoryPoolCreatedIterator struct {
	Event *SolidlyFactoryPoolCreated // Event containing the contract specifics and raw log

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
func (it *SolidlyFactoryPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SolidlyFactoryPoolCreated)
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
		it.Event = new(SolidlyFactoryPoolCreated)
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
func (it *SolidlyFactoryPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SolidlyFactoryPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SolidlyFactoryPoolCreated represents a PoolCreated event raised by the SolidlyFactory contract.
type SolidlyFactoryPoolCreated struct {
	Token0 common.Address
	Token1 common.Address
	Stable bool
	Pool   common.Address
	Arg4   *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolCreated is a free log retrieval operation binding the contract event 0x2128d88d14c80cb081c1252a5acff7a264671bf199ce226b53788fb26065005e.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, bool indexed stable, address pool, uint256 arg4)
func (_SolidlyFactory *SolidlyFactoryFilterer) FilterPoolCreated(opts *bind.FilterOpts, token0 []common.Address, token1 []common.Address, stable []bool) (*SolidlyFactoryPoolCreatedIterator, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}
	var stableRule []interface{}
	for _, stableItem := range stable {
		stableRule = append(stableRule, stableItem)
	}

	logs, sub, err := _SolidlyFactory.contract.FilterLogs(opts, "PoolCreated", token0Rule, token1Rule, stableRule)
	if err != nil {
		return nil, err
	}
	return &SolidlyFactoryPoolCreatedIterator{contract: _SolidlyFactory.contract, event: "PoolCreated", logs: logs, sub: sub}, nil
}

// WatchPoolCreated is a free log subscription operation binding the contract event 0x2128d88d14c80cb081c1252a5acff7a264671bf199ce226b53788fb26065005e.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, bool indexed stable, address pool, uint256 arg4)
func (_SolidlyFactory *SolidlyFactoryFilterer) WatchPoolCreated(opts *bind.WatchOpts, sink chan<- *SolidlyFactoryPoolCreated, token0 []common.Address, token1 []common.Address, stable []bool) (event.Subscription, error) {

	var token0Rule []interface{}
	for _, token0Item := range token0 {
		token0Rule = append(token0Rule, token0Item)
	}
	var token1Rule []interface{}
	for _, token1Item := range token1 {
		token1Rule = append(token1Rule, token1Item)
	}
	var stableRule []interface{}
	for _, stableItem := range stable {
		stableRule = append(stableRule, stableItem)
	}

	logs, sub, err := _SolidlyFactory.contract.WatchLogs(opts, "PoolCreated", token0Rule, token1Rule, stableRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SolidlyFactoryPoolCreated)
				if err := _SolidlyFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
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

// ParsePoolCreated is a log parse operation binding the contract event 0x2128d88d14c80cb081c1252a5acff7a264671bf199ce226b53788fb26065005e.
//
// Solidity: event PoolCreated(address indexed token0, address indexed token1, bool indexed stable, address pool, uint256 arg4)
func (_SolidlyFactory *SolidlyFactoryFilterer) ParsePoolCreated(log types.Log) (*SolidlyFactoryPoolCreated, error) {
	event := new(SolidlyFactoryPoolCreated)
	if err := _SolidlyFactory.contract.UnpackLog(event, "PoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
