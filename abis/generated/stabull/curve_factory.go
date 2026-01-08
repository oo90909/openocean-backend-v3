// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package stabull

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

// CurveInfo is an auto generated low-level Go binding around an user-defined struct.
type CurveInfo struct {
	Name          string
	Symbol        string
	BaseCurrency  common.Address
	QuoteCurrency common.Address
	BaseWeight    *big.Int
	QuoteWeight   *big.Int
	BaseOracle    common.Address
	QuoteOracle   common.Address
	Alpha         *big.Int
	Beta          *big.Int
	FeeAtHalt     *big.Int
	Epsilon       *big.Int
	Lambda        *big.Int
}

// StabullCurveFactoryMetaData contains all meta data concerning the StabullCurveFactory contract.
var StabullCurveFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_assimFactory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_config\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"curve\",\"type\":\"address\"}],\"name\":\"NewCurve\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"assimilatorFactory\",\"outputs\":[{\"internalType\":\"contractIAssimilatorFactory\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"config\",\"outputs\":[{\"internalType\":\"contractIConfig\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"curves\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_baseCurrency\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_quoteCurrency\",\"type\":\"address\"}],\"name\":\"getCurve\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFlashableState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getGlobalFrozenState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolCap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolGuardAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolFee\",\"outputs\":[{\"internalType\":\"int128\",\"name\":\"\",\"type\":\"int128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolTreasury\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"isPoolGuarded\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_symbol\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_baseCurrency\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_quoteCurrency\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_baseWeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_quoteWeight\",\"type\":\"uint256\"},{\"internalType\":\"contractIOracle\",\"name\":\"_baseOracle\",\"type\":\"address\"},{\"internalType\":\"contractIOracle\",\"name\":\"_quoteOracle\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_alpha\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_beta\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_feeAtHalt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_epsilon\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_lambda\",\"type\":\"uint256\"}],\"internalType\":\"structCurveInfo\",\"name\":\"_info\",\"type\":\"tuple\"}],\"name\":\"newCurve\",\"outputs\":[{\"internalType\":\"contractCurve\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// StabullCurveFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use StabullCurveFactoryMetaData.ABI instead.
var StabullCurveFactoryABI = StabullCurveFactoryMetaData.ABI

// StabullCurveFactory is an auto generated Go binding around an Ethereum contract.
type StabullCurveFactory struct {
	StabullCurveFactoryCaller     // Read-only binding to the contract
	StabullCurveFactoryTransactor // Write-only binding to the contract
	StabullCurveFactoryFilterer   // Log filterer for contract events
}

// StabullCurveFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type StabullCurveFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullCurveFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type StabullCurveFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullCurveFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type StabullCurveFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// StabullCurveFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type StabullCurveFactorySession struct {
	Contract     *StabullCurveFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// StabullCurveFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type StabullCurveFactoryCallerSession struct {
	Contract *StabullCurveFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// StabullCurveFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type StabullCurveFactoryTransactorSession struct {
	Contract     *StabullCurveFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// StabullCurveFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type StabullCurveFactoryRaw struct {
	Contract *StabullCurveFactory // Generic contract binding to access the raw methods on
}

// StabullCurveFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type StabullCurveFactoryCallerRaw struct {
	Contract *StabullCurveFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// StabullCurveFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type StabullCurveFactoryTransactorRaw struct {
	Contract *StabullCurveFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewStabullCurveFactory creates a new instance of StabullCurveFactory, bound to a specific deployed contract.
func NewStabullCurveFactory(address common.Address, backend bind.ContractBackend) (*StabullCurveFactory, error) {
	contract, err := bindStabullCurveFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &StabullCurveFactory{StabullCurveFactoryCaller: StabullCurveFactoryCaller{contract: contract}, StabullCurveFactoryTransactor: StabullCurveFactoryTransactor{contract: contract}, StabullCurveFactoryFilterer: StabullCurveFactoryFilterer{contract: contract}}, nil
}

// NewStabullCurveFactoryCaller creates a new read-only instance of StabullCurveFactory, bound to a specific deployed contract.
func NewStabullCurveFactoryCaller(address common.Address, caller bind.ContractCaller) (*StabullCurveFactoryCaller, error) {
	contract, err := bindStabullCurveFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &StabullCurveFactoryCaller{contract: contract}, nil
}

// NewStabullCurveFactoryTransactor creates a new write-only instance of StabullCurveFactory, bound to a specific deployed contract.
func NewStabullCurveFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*StabullCurveFactoryTransactor, error) {
	contract, err := bindStabullCurveFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &StabullCurveFactoryTransactor{contract: contract}, nil
}

// NewStabullCurveFactoryFilterer creates a new log filterer instance of StabullCurveFactory, bound to a specific deployed contract.
func NewStabullCurveFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*StabullCurveFactoryFilterer, error) {
	contract, err := bindStabullCurveFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &StabullCurveFactoryFilterer{contract: contract}, nil
}

// bindStabullCurveFactory binds a generic wrapper to an already deployed contract.
func bindStabullCurveFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := StabullCurveFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StabullCurveFactory *StabullCurveFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StabullCurveFactory.Contract.StabullCurveFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StabullCurveFactory *StabullCurveFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.StabullCurveFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StabullCurveFactory *StabullCurveFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.StabullCurveFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_StabullCurveFactory *StabullCurveFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _StabullCurveFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_StabullCurveFactory *StabullCurveFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_StabullCurveFactory *StabullCurveFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.contract.Transact(opts, method, params...)
}

// AssimilatorFactory is a free data retrieval call binding the contract method 0x0d82a78d.
//
// Solidity: function assimilatorFactory() view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCaller) AssimilatorFactory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "assimilatorFactory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AssimilatorFactory is a free data retrieval call binding the contract method 0x0d82a78d.
//
// Solidity: function assimilatorFactory() view returns(address)
func (_StabullCurveFactory *StabullCurveFactorySession) AssimilatorFactory() (common.Address, error) {
	return _StabullCurveFactory.Contract.AssimilatorFactory(&_StabullCurveFactory.CallOpts)
}

// AssimilatorFactory is a free data retrieval call binding the contract method 0x0d82a78d.
//
// Solidity: function assimilatorFactory() view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) AssimilatorFactory() (common.Address, error) {
	return _StabullCurveFactory.Contract.AssimilatorFactory(&_StabullCurveFactory.CallOpts)
}

// Config is a free data retrieval call binding the contract method 0x79502c55.
//
// Solidity: function config() view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCaller) Config(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "config")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Config is a free data retrieval call binding the contract method 0x79502c55.
//
// Solidity: function config() view returns(address)
func (_StabullCurveFactory *StabullCurveFactorySession) Config() (common.Address, error) {
	return _StabullCurveFactory.Contract.Config(&_StabullCurveFactory.CallOpts)
}

// Config is a free data retrieval call binding the contract method 0x79502c55.
//
// Solidity: function config() view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) Config() (common.Address, error) {
	return _StabullCurveFactory.Contract.Config(&_StabullCurveFactory.CallOpts)
}

// Curves is a free data retrieval call binding the contract method 0x66903e80.
//
// Solidity: function curves(bytes32 ) view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCaller) Curves(opts *bind.CallOpts, arg0 [32]byte) (common.Address, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "curves", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Curves is a free data retrieval call binding the contract method 0x66903e80.
//
// Solidity: function curves(bytes32 ) view returns(address)
func (_StabullCurveFactory *StabullCurveFactorySession) Curves(arg0 [32]byte) (common.Address, error) {
	return _StabullCurveFactory.Contract.Curves(&_StabullCurveFactory.CallOpts, arg0)
}

// Curves is a free data retrieval call binding the contract method 0x66903e80.
//
// Solidity: function curves(bytes32 ) view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) Curves(arg0 [32]byte) (common.Address, error) {
	return _StabullCurveFactory.Contract.Curves(&_StabullCurveFactory.CallOpts, arg0)
}

// GetCurve is a free data retrieval call binding the contract method 0x4ca98f68.
//
// Solidity: function getCurve(address _baseCurrency, address _quoteCurrency) view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCaller) GetCurve(opts *bind.CallOpts, _baseCurrency common.Address, _quoteCurrency common.Address) (common.Address, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "getCurve", _baseCurrency, _quoteCurrency)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetCurve is a free data retrieval call binding the contract method 0x4ca98f68.
//
// Solidity: function getCurve(address _baseCurrency, address _quoteCurrency) view returns(address)
func (_StabullCurveFactory *StabullCurveFactorySession) GetCurve(_baseCurrency common.Address, _quoteCurrency common.Address) (common.Address, error) {
	return _StabullCurveFactory.Contract.GetCurve(&_StabullCurveFactory.CallOpts, _baseCurrency, _quoteCurrency)
}

// GetCurve is a free data retrieval call binding the contract method 0x4ca98f68.
//
// Solidity: function getCurve(address _baseCurrency, address _quoteCurrency) view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) GetCurve(_baseCurrency common.Address, _quoteCurrency common.Address) (common.Address, error) {
	return _StabullCurveFactory.Contract.GetCurve(&_StabullCurveFactory.CallOpts, _baseCurrency, _quoteCurrency)
}

// GetFlashableState is a free data retrieval call binding the contract method 0xd94abcee.
//
// Solidity: function getFlashableState() view returns(bool)
func (_StabullCurveFactory *StabullCurveFactoryCaller) GetFlashableState(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "getFlashableState")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetFlashableState is a free data retrieval call binding the contract method 0xd94abcee.
//
// Solidity: function getFlashableState() view returns(bool)
func (_StabullCurveFactory *StabullCurveFactorySession) GetFlashableState() (bool, error) {
	return _StabullCurveFactory.Contract.GetFlashableState(&_StabullCurveFactory.CallOpts)
}

// GetFlashableState is a free data retrieval call binding the contract method 0xd94abcee.
//
// Solidity: function getFlashableState() view returns(bool)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) GetFlashableState() (bool, error) {
	return _StabullCurveFactory.Contract.GetFlashableState(&_StabullCurveFactory.CallOpts)
}

// GetGlobalFrozenState is a free data retrieval call binding the contract method 0x6a8e1cd0.
//
// Solidity: function getGlobalFrozenState() view returns(bool)
func (_StabullCurveFactory *StabullCurveFactoryCaller) GetGlobalFrozenState(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "getGlobalFrozenState")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetGlobalFrozenState is a free data retrieval call binding the contract method 0x6a8e1cd0.
//
// Solidity: function getGlobalFrozenState() view returns(bool)
func (_StabullCurveFactory *StabullCurveFactorySession) GetGlobalFrozenState() (bool, error) {
	return _StabullCurveFactory.Contract.GetGlobalFrozenState(&_StabullCurveFactory.CallOpts)
}

// GetGlobalFrozenState is a free data retrieval call binding the contract method 0x6a8e1cd0.
//
// Solidity: function getGlobalFrozenState() view returns(bool)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) GetGlobalFrozenState() (bool, error) {
	return _StabullCurveFactory.Contract.GetGlobalFrozenState(&_StabullCurveFactory.CallOpts)
}

// GetPoolCap is a free data retrieval call binding the contract method 0x945f1838.
//
// Solidity: function getPoolCap(address pool) view returns(uint256)
func (_StabullCurveFactory *StabullCurveFactoryCaller) GetPoolCap(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "getPoolCap", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolCap is a free data retrieval call binding the contract method 0x945f1838.
//
// Solidity: function getPoolCap(address pool) view returns(uint256)
func (_StabullCurveFactory *StabullCurveFactorySession) GetPoolCap(pool common.Address) (*big.Int, error) {
	return _StabullCurveFactory.Contract.GetPoolCap(&_StabullCurveFactory.CallOpts, pool)
}

// GetPoolCap is a free data retrieval call binding the contract method 0x945f1838.
//
// Solidity: function getPoolCap(address pool) view returns(uint256)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) GetPoolCap(pool common.Address) (*big.Int, error) {
	return _StabullCurveFactory.Contract.GetPoolCap(&_StabullCurveFactory.CallOpts, pool)
}

// GetPoolGuardAmount is a free data retrieval call binding the contract method 0x914dbfc1.
//
// Solidity: function getPoolGuardAmount(address pool) view returns(uint256)
func (_StabullCurveFactory *StabullCurveFactoryCaller) GetPoolGuardAmount(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "getPoolGuardAmount", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolGuardAmount is a free data retrieval call binding the contract method 0x914dbfc1.
//
// Solidity: function getPoolGuardAmount(address pool) view returns(uint256)
func (_StabullCurveFactory *StabullCurveFactorySession) GetPoolGuardAmount(pool common.Address) (*big.Int, error) {
	return _StabullCurveFactory.Contract.GetPoolGuardAmount(&_StabullCurveFactory.CallOpts, pool)
}

// GetPoolGuardAmount is a free data retrieval call binding the contract method 0x914dbfc1.
//
// Solidity: function getPoolGuardAmount(address pool) view returns(uint256)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) GetPoolGuardAmount(pool common.Address) (*big.Int, error) {
	return _StabullCurveFactory.Contract.GetPoolGuardAmount(&_StabullCurveFactory.CallOpts, pool)
}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(int128)
func (_StabullCurveFactory *StabullCurveFactoryCaller) GetProtocolFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "getProtocolFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(int128)
func (_StabullCurveFactory *StabullCurveFactorySession) GetProtocolFee() (*big.Int, error) {
	return _StabullCurveFactory.Contract.GetProtocolFee(&_StabullCurveFactory.CallOpts)
}

// GetProtocolFee is a free data retrieval call binding the contract method 0xa5a41031.
//
// Solidity: function getProtocolFee() view returns(int128)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) GetProtocolFee() (*big.Int, error) {
	return _StabullCurveFactory.Contract.GetProtocolFee(&_StabullCurveFactory.CallOpts)
}

// GetProtocolTreasury is a free data retrieval call binding the contract method 0x9611f3d9.
//
// Solidity: function getProtocolTreasury() view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCaller) GetProtocolTreasury(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "getProtocolTreasury")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetProtocolTreasury is a free data retrieval call binding the contract method 0x9611f3d9.
//
// Solidity: function getProtocolTreasury() view returns(address)
func (_StabullCurveFactory *StabullCurveFactorySession) GetProtocolTreasury() (common.Address, error) {
	return _StabullCurveFactory.Contract.GetProtocolTreasury(&_StabullCurveFactory.CallOpts)
}

// GetProtocolTreasury is a free data retrieval call binding the contract method 0x9611f3d9.
//
// Solidity: function getProtocolTreasury() view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) GetProtocolTreasury() (common.Address, error) {
	return _StabullCurveFactory.Contract.GetProtocolTreasury(&_StabullCurveFactory.CallOpts)
}

// IsPoolGuarded is a free data retrieval call binding the contract method 0x772a6501.
//
// Solidity: function isPoolGuarded(address pool) view returns(bool)
func (_StabullCurveFactory *StabullCurveFactoryCaller) IsPoolGuarded(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "isPoolGuarded", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPoolGuarded is a free data retrieval call binding the contract method 0x772a6501.
//
// Solidity: function isPoolGuarded(address pool) view returns(bool)
func (_StabullCurveFactory *StabullCurveFactorySession) IsPoolGuarded(pool common.Address) (bool, error) {
	return _StabullCurveFactory.Contract.IsPoolGuarded(&_StabullCurveFactory.CallOpts, pool)
}

// IsPoolGuarded is a free data retrieval call binding the contract method 0x772a6501.
//
// Solidity: function isPoolGuarded(address pool) view returns(bool)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) IsPoolGuarded(pool common.Address) (bool, error) {
	return _StabullCurveFactory.Contract.IsPoolGuarded(&_StabullCurveFactory.CallOpts, pool)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _StabullCurveFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullCurveFactory *StabullCurveFactorySession) Owner() (common.Address, error) {
	return _StabullCurveFactory.Contract.Owner(&_StabullCurveFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_StabullCurveFactory *StabullCurveFactoryCallerSession) Owner() (common.Address, error) {
	return _StabullCurveFactory.Contract.Owner(&_StabullCurveFactory.CallOpts)
}

// NewCurve is a paid mutator transaction binding the contract method 0xb483079b.
//
// Solidity: function newCurve((string,string,address,address,uint256,uint256,address,address,uint256,uint256,uint256,uint256,uint256) _info) returns(address)
func (_StabullCurveFactory *StabullCurveFactoryTransactor) NewCurve(opts *bind.TransactOpts, _info CurveInfo) (*types.Transaction, error) {
	return _StabullCurveFactory.contract.Transact(opts, "newCurve", _info)
}

// NewCurve is a paid mutator transaction binding the contract method 0xb483079b.
//
// Solidity: function newCurve((string,string,address,address,uint256,uint256,address,address,uint256,uint256,uint256,uint256,uint256) _info) returns(address)
func (_StabullCurveFactory *StabullCurveFactorySession) NewCurve(_info CurveInfo) (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.NewCurve(&_StabullCurveFactory.TransactOpts, _info)
}

// NewCurve is a paid mutator transaction binding the contract method 0xb483079b.
//
// Solidity: function newCurve((string,string,address,address,uint256,uint256,address,address,uint256,uint256,uint256,uint256,uint256) _info) returns(address)
func (_StabullCurveFactory *StabullCurveFactoryTransactorSession) NewCurve(_info CurveInfo) (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.NewCurve(&_StabullCurveFactory.TransactOpts, _info)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_StabullCurveFactory *StabullCurveFactoryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _StabullCurveFactory.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_StabullCurveFactory *StabullCurveFactorySession) RenounceOwnership() (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.RenounceOwnership(&_StabullCurveFactory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_StabullCurveFactory *StabullCurveFactoryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.RenounceOwnership(&_StabullCurveFactory.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_StabullCurveFactory *StabullCurveFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _StabullCurveFactory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_StabullCurveFactory *StabullCurveFactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.TransferOwnership(&_StabullCurveFactory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_StabullCurveFactory *StabullCurveFactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _StabullCurveFactory.Contract.TransferOwnership(&_StabullCurveFactory.TransactOpts, newOwner)
}

// StabullCurveFactoryNewCurveIterator is returned from FilterNewCurve and is used to iterate over the raw logs and unpacked data for NewCurve events raised by the StabullCurveFactory contract.
type StabullCurveFactoryNewCurveIterator struct {
	Event *StabullCurveFactoryNewCurve // Event containing the contract specifics and raw log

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
func (it *StabullCurveFactoryNewCurveIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveFactoryNewCurve)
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
		it.Event = new(StabullCurveFactoryNewCurve)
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
func (it *StabullCurveFactoryNewCurveIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveFactoryNewCurveIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveFactoryNewCurve represents a NewCurve event raised by the StabullCurveFactory contract.
type StabullCurveFactoryNewCurve struct {
	Caller common.Address
	Id     [32]byte
	Curve  common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterNewCurve is a free log retrieval operation binding the contract event 0xe7a19de9e8788cc07c144818f2945144acd6234f790b541aa1010371c8b2a73b.
//
// Solidity: event NewCurve(address indexed caller, bytes32 indexed id, address indexed curve)
func (_StabullCurveFactory *StabullCurveFactoryFilterer) FilterNewCurve(opts *bind.FilterOpts, caller []common.Address, id [][32]byte, curve []common.Address) (*StabullCurveFactoryNewCurveIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var curveRule []interface{}
	for _, curveItem := range curve {
		curveRule = append(curveRule, curveItem)
	}

	logs, sub, err := _StabullCurveFactory.contract.FilterLogs(opts, "NewCurve", callerRule, idRule, curveRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveFactoryNewCurveIterator{contract: _StabullCurveFactory.contract, event: "NewCurve", logs: logs, sub: sub}, nil
}

// WatchNewCurve is a free log subscription operation binding the contract event 0xe7a19de9e8788cc07c144818f2945144acd6234f790b541aa1010371c8b2a73b.
//
// Solidity: event NewCurve(address indexed caller, bytes32 indexed id, address indexed curve)
func (_StabullCurveFactory *StabullCurveFactoryFilterer) WatchNewCurve(opts *bind.WatchOpts, sink chan<- *StabullCurveFactoryNewCurve, caller []common.Address, id [][32]byte, curve []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var curveRule []interface{}
	for _, curveItem := range curve {
		curveRule = append(curveRule, curveItem)
	}

	logs, sub, err := _StabullCurveFactory.contract.WatchLogs(opts, "NewCurve", callerRule, idRule, curveRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveFactoryNewCurve)
				if err := _StabullCurveFactory.contract.UnpackLog(event, "NewCurve", log); err != nil {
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

// ParseNewCurve is a log parse operation binding the contract event 0xe7a19de9e8788cc07c144818f2945144acd6234f790b541aa1010371c8b2a73b.
//
// Solidity: event NewCurve(address indexed caller, bytes32 indexed id, address indexed curve)
func (_StabullCurveFactory *StabullCurveFactoryFilterer) ParseNewCurve(log types.Log) (*StabullCurveFactoryNewCurve, error) {
	event := new(StabullCurveFactoryNewCurve)
	if err := _StabullCurveFactory.contract.UnpackLog(event, "NewCurve", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// StabullCurveFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the StabullCurveFactory contract.
type StabullCurveFactoryOwnershipTransferredIterator struct {
	Event *StabullCurveFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *StabullCurveFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(StabullCurveFactoryOwnershipTransferred)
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
		it.Event = new(StabullCurveFactoryOwnershipTransferred)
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
func (it *StabullCurveFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *StabullCurveFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// StabullCurveFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the StabullCurveFactory contract.
type StabullCurveFactoryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_StabullCurveFactory *StabullCurveFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*StabullCurveFactoryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _StabullCurveFactory.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &StabullCurveFactoryOwnershipTransferredIterator{contract: _StabullCurveFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_StabullCurveFactory *StabullCurveFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *StabullCurveFactoryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _StabullCurveFactory.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(StabullCurveFactoryOwnershipTransferred)
				if err := _StabullCurveFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_StabullCurveFactory *StabullCurveFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*StabullCurveFactoryOwnershipTransferred, error) {
	event := new(StabullCurveFactoryOwnershipTransferred)
	if err := _StabullCurveFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
