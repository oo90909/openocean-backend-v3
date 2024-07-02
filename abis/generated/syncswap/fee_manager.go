// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package syncswap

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

// IFeeManagerV2FeeData is an auto generated low-level Go binding around an user-defined struct.
type IFeeManagerV2FeeData struct {
	Gamma  *big.Int
	MinFee *big.Int
	MaxFee *big.Int
}

// FeeManagerMetaData contains all meta data concerning the FeeManager contract.
var FeeManagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeRecipient\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint16\",\"name\":\"poolType\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"SetDefaultProtocolFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint16\",\"name\":\"poolType\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"SetDefaultSwapFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint16\",\"name\":\"poolType\",\"type\":\"uint16\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"gamma\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"minFee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"maxFee\",\"type\":\"uint24\"}],\"name\":\"SetDefaultSwapFeeData\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousFeeRecipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeRecipient\",\"type\":\"address\"}],\"name\":\"SetFeeRecipient\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"SetPoolProtocolFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"gamma\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"minFee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"maxFee\",\"type\":\"uint24\"}],\"name\":\"SetPoolSwapFeeData\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousSwapFeeHook\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newSwapFeeHook\",\"type\":\"address\"}],\"name\":\"SetSwapFeeHook\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"SetTokenSwapFee\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"name\":\"defaultProtocolFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"name\":\"defaultSwapFeeData\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"gamma\",\"type\":\"uint256\"},{\"internalType\":\"uint24\",\"name\":\"minFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"maxFee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeRecipient\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"poolProtocolFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"poolSwapFeeData\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"gamma\",\"type\":\"uint256\"},{\"internalType\":\"uint24\",\"name\":\"minFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"maxFee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"swapFeeHook\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"poolType\",\"type\":\"uint16\"}],\"name\":\"defaultSwapFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"getSwapFeeData\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"gamma\",\"type\":\"uint256\"},{\"internalType\":\"uint24\",\"name\":\"minFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"maxFee\",\"type\":\"uint24\"}],\"internalType\":\"structIFeeManagerV2.FeeData\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"getSwapFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getProtocolFee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFeeRecipient\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSwapFeeHook\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"poolType\",\"type\":\"uint16\"},{\"internalType\":\"uint64\",\"name\":\"gamma\",\"type\":\"uint64\"},{\"internalType\":\"uint24\",\"name\":\"minFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"maxFee\",\"type\":\"uint24\"}],\"name\":\"setDefaultSwapFeeData\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"gamma\",\"type\":\"uint64\"},{\"internalType\":\"uint24\",\"name\":\"minFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"maxFee\",\"type\":\"uint24\"}],\"name\":\"setPoolSwapFeeData\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"poolType\",\"type\":\"uint16\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"setDefaultProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"setPoolProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeRecipient\",\"type\":\"address\"}],\"name\":\"setFeeRecipient\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_swapFeeHook\",\"type\":\"address\"}],\"name\":\"setSwapFeeHook\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// FeeManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use FeeManagerMetaData.ABI instead.
var FeeManagerABI = FeeManagerMetaData.ABI

// FeeManager is an auto generated Go binding around an Ethereum contract.
type FeeManager struct {
	FeeManagerCaller     // Read-only binding to the contract
	FeeManagerTransactor // Write-only binding to the contract
	FeeManagerFilterer   // Log filterer for contract events
}

// FeeManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type FeeManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type FeeManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type FeeManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// FeeManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type FeeManagerSession struct {
	Contract     *FeeManager       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// FeeManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type FeeManagerCallerSession struct {
	Contract *FeeManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// FeeManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type FeeManagerTransactorSession struct {
	Contract     *FeeManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// FeeManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type FeeManagerRaw struct {
	Contract *FeeManager // Generic contract binding to access the raw methods on
}

// FeeManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type FeeManagerCallerRaw struct {
	Contract *FeeManagerCaller // Generic read-only contract binding to access the raw methods on
}

// FeeManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type FeeManagerTransactorRaw struct {
	Contract *FeeManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewFeeManager creates a new instance of FeeManager, bound to a specific deployed contract.
func NewFeeManager(address common.Address, backend bind.ContractBackend) (*FeeManager, error) {
	contract, err := bindFeeManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &FeeManager{FeeManagerCaller: FeeManagerCaller{contract: contract}, FeeManagerTransactor: FeeManagerTransactor{contract: contract}, FeeManagerFilterer: FeeManagerFilterer{contract: contract}}, nil
}

// NewFeeManagerCaller creates a new read-only instance of FeeManager, bound to a specific deployed contract.
func NewFeeManagerCaller(address common.Address, caller bind.ContractCaller) (*FeeManagerCaller, error) {
	contract, err := bindFeeManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &FeeManagerCaller{contract: contract}, nil
}

// NewFeeManagerTransactor creates a new write-only instance of FeeManager, bound to a specific deployed contract.
func NewFeeManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*FeeManagerTransactor, error) {
	contract, err := bindFeeManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &FeeManagerTransactor{contract: contract}, nil
}

// NewFeeManagerFilterer creates a new log filterer instance of FeeManager, bound to a specific deployed contract.
func NewFeeManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*FeeManagerFilterer, error) {
	contract, err := bindFeeManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &FeeManagerFilterer{contract: contract}, nil
}

// bindFeeManager binds a generic wrapper to an already deployed contract.
func bindFeeManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := FeeManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeeManager *FeeManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeeManager.Contract.FeeManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeeManager *FeeManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeeManager.Contract.FeeManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeeManager *FeeManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeeManager.Contract.FeeManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_FeeManager *FeeManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _FeeManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_FeeManager *FeeManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _FeeManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_FeeManager *FeeManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _FeeManager.Contract.contract.Transact(opts, method, params...)
}

// DefaultProtocolFee is a free data retrieval call binding the contract method 0xd4de871c.
//
// Solidity: function defaultProtocolFee(uint16 ) view returns(uint24)
func (_FeeManager *FeeManagerCaller) DefaultProtocolFee(opts *bind.CallOpts, arg0 uint16) (*big.Int, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "defaultProtocolFee", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultProtocolFee is a free data retrieval call binding the contract method 0xd4de871c.
//
// Solidity: function defaultProtocolFee(uint16 ) view returns(uint24)
func (_FeeManager *FeeManagerSession) DefaultProtocolFee(arg0 uint16) (*big.Int, error) {
	return _FeeManager.Contract.DefaultProtocolFee(&_FeeManager.CallOpts, arg0)
}

// DefaultProtocolFee is a free data retrieval call binding the contract method 0xd4de871c.
//
// Solidity: function defaultProtocolFee(uint16 ) view returns(uint24)
func (_FeeManager *FeeManagerCallerSession) DefaultProtocolFee(arg0 uint16) (*big.Int, error) {
	return _FeeManager.Contract.DefaultProtocolFee(&_FeeManager.CallOpts, arg0)
}

// DefaultSwapFee is a free data retrieval call binding the contract method 0x2fa57520.
//
// Solidity: function defaultSwapFee(uint16 poolType) view returns(uint24)
func (_FeeManager *FeeManagerCaller) DefaultSwapFee(opts *bind.CallOpts, poolType uint16) (*big.Int, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "defaultSwapFee", poolType)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DefaultSwapFee is a free data retrieval call binding the contract method 0x2fa57520.
//
// Solidity: function defaultSwapFee(uint16 poolType) view returns(uint24)
func (_FeeManager *FeeManagerSession) DefaultSwapFee(poolType uint16) (*big.Int, error) {
	return _FeeManager.Contract.DefaultSwapFee(&_FeeManager.CallOpts, poolType)
}

// DefaultSwapFee is a free data retrieval call binding the contract method 0x2fa57520.
//
// Solidity: function defaultSwapFee(uint16 poolType) view returns(uint24)
func (_FeeManager *FeeManagerCallerSession) DefaultSwapFee(poolType uint16) (*big.Int, error) {
	return _FeeManager.Contract.DefaultSwapFee(&_FeeManager.CallOpts, poolType)
}

// DefaultSwapFeeData is a free data retrieval call binding the contract method 0x2df7aab5.
//
// Solidity: function defaultSwapFeeData(uint16 ) view returns(uint256 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerCaller) DefaultSwapFeeData(opts *bind.CallOpts, arg0 uint16) (struct {
	Gamma  *big.Int
	MinFee *big.Int
	MaxFee *big.Int
}, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "defaultSwapFeeData", arg0)

	outstruct := new(struct {
		Gamma  *big.Int
		MinFee *big.Int
		MaxFee *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Gamma = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.MinFee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.MaxFee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// DefaultSwapFeeData is a free data retrieval call binding the contract method 0x2df7aab5.
//
// Solidity: function defaultSwapFeeData(uint16 ) view returns(uint256 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerSession) DefaultSwapFeeData(arg0 uint16) (struct {
	Gamma  *big.Int
	MinFee *big.Int
	MaxFee *big.Int
}, error) {
	return _FeeManager.Contract.DefaultSwapFeeData(&_FeeManager.CallOpts, arg0)
}

// DefaultSwapFeeData is a free data retrieval call binding the contract method 0x2df7aab5.
//
// Solidity: function defaultSwapFeeData(uint16 ) view returns(uint256 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerCallerSession) DefaultSwapFeeData(arg0 uint16) (struct {
	Gamma  *big.Int
	MinFee *big.Int
	MaxFee *big.Int
}, error) {
	return _FeeManager.Contract.DefaultSwapFeeData(&_FeeManager.CallOpts, arg0)
}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_FeeManager *FeeManagerCaller) FeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "feeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_FeeManager *FeeManagerSession) FeeRecipient() (common.Address, error) {
	return _FeeManager.Contract.FeeRecipient(&_FeeManager.CallOpts)
}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_FeeManager *FeeManagerCallerSession) FeeRecipient() (common.Address, error) {
	return _FeeManager.Contract.FeeRecipient(&_FeeManager.CallOpts)
}

// GetFeeRecipient is a free data retrieval call binding the contract method 0x4ccb20c0.
//
// Solidity: function getFeeRecipient() view returns(address)
func (_FeeManager *FeeManagerCaller) GetFeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "getFeeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetFeeRecipient is a free data retrieval call binding the contract method 0x4ccb20c0.
//
// Solidity: function getFeeRecipient() view returns(address)
func (_FeeManager *FeeManagerSession) GetFeeRecipient() (common.Address, error) {
	return _FeeManager.Contract.GetFeeRecipient(&_FeeManager.CallOpts)
}

// GetFeeRecipient is a free data retrieval call binding the contract method 0x4ccb20c0.
//
// Solidity: function getFeeRecipient() view returns(address)
func (_FeeManager *FeeManagerCallerSession) GetFeeRecipient() (common.Address, error) {
	return _FeeManager.Contract.GetFeeRecipient(&_FeeManager.CallOpts)
}

// GetProtocolFee is a free data retrieval call binding the contract method 0x0a992e0c.
//
// Solidity: function getProtocolFee(address pool) view returns(uint24 fee)
func (_FeeManager *FeeManagerCaller) GetProtocolFee(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "getProtocolFee", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetProtocolFee is a free data retrieval call binding the contract method 0x0a992e0c.
//
// Solidity: function getProtocolFee(address pool) view returns(uint24 fee)
func (_FeeManager *FeeManagerSession) GetProtocolFee(pool common.Address) (*big.Int, error) {
	return _FeeManager.Contract.GetProtocolFee(&_FeeManager.CallOpts, pool)
}

// GetProtocolFee is a free data retrieval call binding the contract method 0x0a992e0c.
//
// Solidity: function getProtocolFee(address pool) view returns(uint24 fee)
func (_FeeManager *FeeManagerCallerSession) GetProtocolFee(pool common.Address) (*big.Int, error) {
	return _FeeManager.Contract.GetProtocolFee(&_FeeManager.CallOpts, pool)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x4625a94d.
//
// Solidity: function getSwapFee(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns(uint24 fee)
func (_FeeManager *FeeManagerCaller) GetSwapFee(opts *bind.CallOpts, pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (*big.Int, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "getSwapFee", pool, sender, tokenIn, tokenOut, data)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFee is a free data retrieval call binding the contract method 0x4625a94d.
//
// Solidity: function getSwapFee(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns(uint24 fee)
func (_FeeManager *FeeManagerSession) GetSwapFee(pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (*big.Int, error) {
	return _FeeManager.Contract.GetSwapFee(&_FeeManager.CallOpts, pool, sender, tokenIn, tokenOut, data)
}

// GetSwapFee is a free data retrieval call binding the contract method 0x4625a94d.
//
// Solidity: function getSwapFee(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns(uint24 fee)
func (_FeeManager *FeeManagerCallerSession) GetSwapFee(pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (*big.Int, error) {
	return _FeeManager.Contract.GetSwapFee(&_FeeManager.CallOpts, pool, sender, tokenIn, tokenOut, data)
}

// GetSwapFeeData is a free data retrieval call binding the contract method 0xb4b2c436.
//
// Solidity: function getSwapFeeData(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns((uint256,uint24,uint24))
func (_FeeManager *FeeManagerCaller) GetSwapFeeData(opts *bind.CallOpts, pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (IFeeManagerV2FeeData, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "getSwapFeeData", pool, sender, tokenIn, tokenOut, data)

	if err != nil {
		return *new(IFeeManagerV2FeeData), err
	}

	out0 := *abi.ConvertType(out[0], new(IFeeManagerV2FeeData)).(*IFeeManagerV2FeeData)

	return out0, err

}

// GetSwapFeeData is a free data retrieval call binding the contract method 0xb4b2c436.
//
// Solidity: function getSwapFeeData(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns((uint256,uint24,uint24))
func (_FeeManager *FeeManagerSession) GetSwapFeeData(pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (IFeeManagerV2FeeData, error) {
	return _FeeManager.Contract.GetSwapFeeData(&_FeeManager.CallOpts, pool, sender, tokenIn, tokenOut, data)
}

// GetSwapFeeData is a free data retrieval call binding the contract method 0xb4b2c436.
//
// Solidity: function getSwapFeeData(address pool, address sender, address tokenIn, address tokenOut, bytes data) view returns((uint256,uint24,uint24))
func (_FeeManager *FeeManagerCallerSession) GetSwapFeeData(pool common.Address, sender common.Address, tokenIn common.Address, tokenOut common.Address, data []byte) (IFeeManagerV2FeeData, error) {
	return _FeeManager.Contract.GetSwapFeeData(&_FeeManager.CallOpts, pool, sender, tokenIn, tokenOut, data)
}

// GetSwapFeeHook is a free data retrieval call binding the contract method 0x4d6b7e86.
//
// Solidity: function getSwapFeeHook() view returns(address)
func (_FeeManager *FeeManagerCaller) GetSwapFeeHook(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "getSwapFeeHook")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetSwapFeeHook is a free data retrieval call binding the contract method 0x4d6b7e86.
//
// Solidity: function getSwapFeeHook() view returns(address)
func (_FeeManager *FeeManagerSession) GetSwapFeeHook() (common.Address, error) {
	return _FeeManager.Contract.GetSwapFeeHook(&_FeeManager.CallOpts)
}

// GetSwapFeeHook is a free data retrieval call binding the contract method 0x4d6b7e86.
//
// Solidity: function getSwapFeeHook() view returns(address)
func (_FeeManager *FeeManagerCallerSession) GetSwapFeeHook() (common.Address, error) {
	return _FeeManager.Contract.GetSwapFeeHook(&_FeeManager.CallOpts)
}

// PoolProtocolFee is a free data retrieval call binding the contract method 0x13809b83.
//
// Solidity: function poolProtocolFee(address ) view returns(uint24)
func (_FeeManager *FeeManagerCaller) PoolProtocolFee(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "poolProtocolFee", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PoolProtocolFee is a free data retrieval call binding the contract method 0x13809b83.
//
// Solidity: function poolProtocolFee(address ) view returns(uint24)
func (_FeeManager *FeeManagerSession) PoolProtocolFee(arg0 common.Address) (*big.Int, error) {
	return _FeeManager.Contract.PoolProtocolFee(&_FeeManager.CallOpts, arg0)
}

// PoolProtocolFee is a free data retrieval call binding the contract method 0x13809b83.
//
// Solidity: function poolProtocolFee(address ) view returns(uint24)
func (_FeeManager *FeeManagerCallerSession) PoolProtocolFee(arg0 common.Address) (*big.Int, error) {
	return _FeeManager.Contract.PoolProtocolFee(&_FeeManager.CallOpts, arg0)
}

// PoolSwapFeeData is a free data retrieval call binding the contract method 0x8e21692c.
//
// Solidity: function poolSwapFeeData(address , address ) view returns(uint256 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerCaller) PoolSwapFeeData(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (struct {
	Gamma  *big.Int
	MinFee *big.Int
	MaxFee *big.Int
}, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "poolSwapFeeData", arg0, arg1)

	outstruct := new(struct {
		Gamma  *big.Int
		MinFee *big.Int
		MaxFee *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Gamma = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.MinFee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.MaxFee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// PoolSwapFeeData is a free data retrieval call binding the contract method 0x8e21692c.
//
// Solidity: function poolSwapFeeData(address , address ) view returns(uint256 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerSession) PoolSwapFeeData(arg0 common.Address, arg1 common.Address) (struct {
	Gamma  *big.Int
	MinFee *big.Int
	MaxFee *big.Int
}, error) {
	return _FeeManager.Contract.PoolSwapFeeData(&_FeeManager.CallOpts, arg0, arg1)
}

// PoolSwapFeeData is a free data retrieval call binding the contract method 0x8e21692c.
//
// Solidity: function poolSwapFeeData(address , address ) view returns(uint256 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerCallerSession) PoolSwapFeeData(arg0 common.Address, arg1 common.Address) (struct {
	Gamma  *big.Int
	MinFee *big.Int
	MaxFee *big.Int
}, error) {
	return _FeeManager.Contract.PoolSwapFeeData(&_FeeManager.CallOpts, arg0, arg1)
}

// SwapFeeHook is a free data retrieval call binding the contract method 0x011b66b2.
//
// Solidity: function swapFeeHook() view returns(address)
func (_FeeManager *FeeManagerCaller) SwapFeeHook(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _FeeManager.contract.Call(opts, &out, "swapFeeHook")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SwapFeeHook is a free data retrieval call binding the contract method 0x011b66b2.
//
// Solidity: function swapFeeHook() view returns(address)
func (_FeeManager *FeeManagerSession) SwapFeeHook() (common.Address, error) {
	return _FeeManager.Contract.SwapFeeHook(&_FeeManager.CallOpts)
}

// SwapFeeHook is a free data retrieval call binding the contract method 0x011b66b2.
//
// Solidity: function swapFeeHook() view returns(address)
func (_FeeManager *FeeManagerCallerSession) SwapFeeHook() (common.Address, error) {
	return _FeeManager.Contract.SwapFeeHook(&_FeeManager.CallOpts)
}

// SetDefaultProtocolFee is a paid mutator transaction binding the contract method 0x4190a660.
//
// Solidity: function setDefaultProtocolFee(uint16 poolType, uint24 fee) returns()
func (_FeeManager *FeeManagerTransactor) SetDefaultProtocolFee(opts *bind.TransactOpts, poolType uint16, fee *big.Int) (*types.Transaction, error) {
	return _FeeManager.contract.Transact(opts, "setDefaultProtocolFee", poolType, fee)
}

// SetDefaultProtocolFee is a paid mutator transaction binding the contract method 0x4190a660.
//
// Solidity: function setDefaultProtocolFee(uint16 poolType, uint24 fee) returns()
func (_FeeManager *FeeManagerSession) SetDefaultProtocolFee(poolType uint16, fee *big.Int) (*types.Transaction, error) {
	return _FeeManager.Contract.SetDefaultProtocolFee(&_FeeManager.TransactOpts, poolType, fee)
}

// SetDefaultProtocolFee is a paid mutator transaction binding the contract method 0x4190a660.
//
// Solidity: function setDefaultProtocolFee(uint16 poolType, uint24 fee) returns()
func (_FeeManager *FeeManagerTransactorSession) SetDefaultProtocolFee(poolType uint16, fee *big.Int) (*types.Transaction, error) {
	return _FeeManager.Contract.SetDefaultProtocolFee(&_FeeManager.TransactOpts, poolType, fee)
}

// SetDefaultSwapFeeData is a paid mutator transaction binding the contract method 0xbf83d4a0.
//
// Solidity: function setDefaultSwapFeeData(uint16 poolType, uint64 gamma, uint24 minFee, uint24 maxFee) returns()
func (_FeeManager *FeeManagerTransactor) SetDefaultSwapFeeData(opts *bind.TransactOpts, poolType uint16, gamma uint64, minFee *big.Int, maxFee *big.Int) (*types.Transaction, error) {
	return _FeeManager.contract.Transact(opts, "setDefaultSwapFeeData", poolType, gamma, minFee, maxFee)
}

// SetDefaultSwapFeeData is a paid mutator transaction binding the contract method 0xbf83d4a0.
//
// Solidity: function setDefaultSwapFeeData(uint16 poolType, uint64 gamma, uint24 minFee, uint24 maxFee) returns()
func (_FeeManager *FeeManagerSession) SetDefaultSwapFeeData(poolType uint16, gamma uint64, minFee *big.Int, maxFee *big.Int) (*types.Transaction, error) {
	return _FeeManager.Contract.SetDefaultSwapFeeData(&_FeeManager.TransactOpts, poolType, gamma, minFee, maxFee)
}

// SetDefaultSwapFeeData is a paid mutator transaction binding the contract method 0xbf83d4a0.
//
// Solidity: function setDefaultSwapFeeData(uint16 poolType, uint64 gamma, uint24 minFee, uint24 maxFee) returns()
func (_FeeManager *FeeManagerTransactorSession) SetDefaultSwapFeeData(poolType uint16, gamma uint64, minFee *big.Int, maxFee *big.Int) (*types.Transaction, error) {
	return _FeeManager.Contract.SetDefaultSwapFeeData(&_FeeManager.TransactOpts, poolType, gamma, minFee, maxFee)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address _feeRecipient) returns()
func (_FeeManager *FeeManagerTransactor) SetFeeRecipient(opts *bind.TransactOpts, _feeRecipient common.Address) (*types.Transaction, error) {
	return _FeeManager.contract.Transact(opts, "setFeeRecipient", _feeRecipient)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address _feeRecipient) returns()
func (_FeeManager *FeeManagerSession) SetFeeRecipient(_feeRecipient common.Address) (*types.Transaction, error) {
	return _FeeManager.Contract.SetFeeRecipient(&_FeeManager.TransactOpts, _feeRecipient)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address _feeRecipient) returns()
func (_FeeManager *FeeManagerTransactorSession) SetFeeRecipient(_feeRecipient common.Address) (*types.Transaction, error) {
	return _FeeManager.Contract.SetFeeRecipient(&_FeeManager.TransactOpts, _feeRecipient)
}

// SetPoolProtocolFee is a paid mutator transaction binding the contract method 0x53561915.
//
// Solidity: function setPoolProtocolFee(address pool, uint24 fee) returns()
func (_FeeManager *FeeManagerTransactor) SetPoolProtocolFee(opts *bind.TransactOpts, pool common.Address, fee *big.Int) (*types.Transaction, error) {
	return _FeeManager.contract.Transact(opts, "setPoolProtocolFee", pool, fee)
}

// SetPoolProtocolFee is a paid mutator transaction binding the contract method 0x53561915.
//
// Solidity: function setPoolProtocolFee(address pool, uint24 fee) returns()
func (_FeeManager *FeeManagerSession) SetPoolProtocolFee(pool common.Address, fee *big.Int) (*types.Transaction, error) {
	return _FeeManager.Contract.SetPoolProtocolFee(&_FeeManager.TransactOpts, pool, fee)
}

// SetPoolProtocolFee is a paid mutator transaction binding the contract method 0x53561915.
//
// Solidity: function setPoolProtocolFee(address pool, uint24 fee) returns()
func (_FeeManager *FeeManagerTransactorSession) SetPoolProtocolFee(pool common.Address, fee *big.Int) (*types.Transaction, error) {
	return _FeeManager.Contract.SetPoolProtocolFee(&_FeeManager.TransactOpts, pool, fee)
}

// SetPoolSwapFeeData is a paid mutator transaction binding the contract method 0x44a3ee7e.
//
// Solidity: function setPoolSwapFeeData(address pool, address tokenIn, uint64 gamma, uint24 minFee, uint24 maxFee) returns()
func (_FeeManager *FeeManagerTransactor) SetPoolSwapFeeData(opts *bind.TransactOpts, pool common.Address, tokenIn common.Address, gamma uint64, minFee *big.Int, maxFee *big.Int) (*types.Transaction, error) {
	return _FeeManager.contract.Transact(opts, "setPoolSwapFeeData", pool, tokenIn, gamma, minFee, maxFee)
}

// SetPoolSwapFeeData is a paid mutator transaction binding the contract method 0x44a3ee7e.
//
// Solidity: function setPoolSwapFeeData(address pool, address tokenIn, uint64 gamma, uint24 minFee, uint24 maxFee) returns()
func (_FeeManager *FeeManagerSession) SetPoolSwapFeeData(pool common.Address, tokenIn common.Address, gamma uint64, minFee *big.Int, maxFee *big.Int) (*types.Transaction, error) {
	return _FeeManager.Contract.SetPoolSwapFeeData(&_FeeManager.TransactOpts, pool, tokenIn, gamma, minFee, maxFee)
}

// SetPoolSwapFeeData is a paid mutator transaction binding the contract method 0x44a3ee7e.
//
// Solidity: function setPoolSwapFeeData(address pool, address tokenIn, uint64 gamma, uint24 minFee, uint24 maxFee) returns()
func (_FeeManager *FeeManagerTransactorSession) SetPoolSwapFeeData(pool common.Address, tokenIn common.Address, gamma uint64, minFee *big.Int, maxFee *big.Int) (*types.Transaction, error) {
	return _FeeManager.Contract.SetPoolSwapFeeData(&_FeeManager.TransactOpts, pool, tokenIn, gamma, minFee, maxFee)
}

// SetSwapFeeHook is a paid mutator transaction binding the contract method 0x062182ba.
//
// Solidity: function setSwapFeeHook(address _swapFeeHook) returns()
func (_FeeManager *FeeManagerTransactor) SetSwapFeeHook(opts *bind.TransactOpts, _swapFeeHook common.Address) (*types.Transaction, error) {
	return _FeeManager.contract.Transact(opts, "setSwapFeeHook", _swapFeeHook)
}

// SetSwapFeeHook is a paid mutator transaction binding the contract method 0x062182ba.
//
// Solidity: function setSwapFeeHook(address _swapFeeHook) returns()
func (_FeeManager *FeeManagerSession) SetSwapFeeHook(_swapFeeHook common.Address) (*types.Transaction, error) {
	return _FeeManager.Contract.SetSwapFeeHook(&_FeeManager.TransactOpts, _swapFeeHook)
}

// SetSwapFeeHook is a paid mutator transaction binding the contract method 0x062182ba.
//
// Solidity: function setSwapFeeHook(address _swapFeeHook) returns()
func (_FeeManager *FeeManagerTransactorSession) SetSwapFeeHook(_swapFeeHook common.Address) (*types.Transaction, error) {
	return _FeeManager.Contract.SetSwapFeeHook(&_FeeManager.TransactOpts, _swapFeeHook)
}

// FeeManagerSetDefaultProtocolFeeIterator is returned from FilterSetDefaultProtocolFee and is used to iterate over the raw logs and unpacked data for SetDefaultProtocolFee events raised by the FeeManager contract.
type FeeManagerSetDefaultProtocolFeeIterator struct {
	Event *FeeManagerSetDefaultProtocolFee // Event containing the contract specifics and raw log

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
func (it *FeeManagerSetDefaultProtocolFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeeManagerSetDefaultProtocolFee)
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
		it.Event = new(FeeManagerSetDefaultProtocolFee)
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
func (it *FeeManagerSetDefaultProtocolFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeeManagerSetDefaultProtocolFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeeManagerSetDefaultProtocolFee represents a SetDefaultProtocolFee event raised by the FeeManager contract.
type FeeManagerSetDefaultProtocolFee struct {
	PoolType uint16
	Fee      *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSetDefaultProtocolFee is a free log retrieval operation binding the contract event 0x61872494e8d71fce11c9bbe3dccd1397924c2286652fd1df919466e097a91c29.
//
// Solidity: event SetDefaultProtocolFee(uint16 indexed poolType, uint24 fee)
func (_FeeManager *FeeManagerFilterer) FilterSetDefaultProtocolFee(opts *bind.FilterOpts, poolType []uint16) (*FeeManagerSetDefaultProtocolFeeIterator, error) {

	var poolTypeRule []interface{}
	for _, poolTypeItem := range poolType {
		poolTypeRule = append(poolTypeRule, poolTypeItem)
	}

	logs, sub, err := _FeeManager.contract.FilterLogs(opts, "SetDefaultProtocolFee", poolTypeRule)
	if err != nil {
		return nil, err
	}
	return &FeeManagerSetDefaultProtocolFeeIterator{contract: _FeeManager.contract, event: "SetDefaultProtocolFee", logs: logs, sub: sub}, nil
}

// WatchSetDefaultProtocolFee is a free log subscription operation binding the contract event 0x61872494e8d71fce11c9bbe3dccd1397924c2286652fd1df919466e097a91c29.
//
// Solidity: event SetDefaultProtocolFee(uint16 indexed poolType, uint24 fee)
func (_FeeManager *FeeManagerFilterer) WatchSetDefaultProtocolFee(opts *bind.WatchOpts, sink chan<- *FeeManagerSetDefaultProtocolFee, poolType []uint16) (event.Subscription, error) {

	var poolTypeRule []interface{}
	for _, poolTypeItem := range poolType {
		poolTypeRule = append(poolTypeRule, poolTypeItem)
	}

	logs, sub, err := _FeeManager.contract.WatchLogs(opts, "SetDefaultProtocolFee", poolTypeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeeManagerSetDefaultProtocolFee)
				if err := _FeeManager.contract.UnpackLog(event, "SetDefaultProtocolFee", log); err != nil {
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

// ParseSetDefaultProtocolFee is a log parse operation binding the contract event 0x61872494e8d71fce11c9bbe3dccd1397924c2286652fd1df919466e097a91c29.
//
// Solidity: event SetDefaultProtocolFee(uint16 indexed poolType, uint24 fee)
func (_FeeManager *FeeManagerFilterer) ParseSetDefaultProtocolFee(log types.Log) (*FeeManagerSetDefaultProtocolFee, error) {
	event := new(FeeManagerSetDefaultProtocolFee)
	if err := _FeeManager.contract.UnpackLog(event, "SetDefaultProtocolFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FeeManagerSetDefaultSwapFeeIterator is returned from FilterSetDefaultSwapFee and is used to iterate over the raw logs and unpacked data for SetDefaultSwapFee events raised by the FeeManager contract.
type FeeManagerSetDefaultSwapFeeIterator struct {
	Event *FeeManagerSetDefaultSwapFee // Event containing the contract specifics and raw log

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
func (it *FeeManagerSetDefaultSwapFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeeManagerSetDefaultSwapFee)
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
		it.Event = new(FeeManagerSetDefaultSwapFee)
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
func (it *FeeManagerSetDefaultSwapFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeeManagerSetDefaultSwapFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeeManagerSetDefaultSwapFee represents a SetDefaultSwapFee event raised by the FeeManager contract.
type FeeManagerSetDefaultSwapFee struct {
	PoolType uint16
	Fee      *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSetDefaultSwapFee is a free log retrieval operation binding the contract event 0x3720b8426e46454f51262d464ce706a163ff74ddb8fe1cc7793e246be2cfdd97.
//
// Solidity: event SetDefaultSwapFee(uint16 indexed poolType, uint24 fee)
func (_FeeManager *FeeManagerFilterer) FilterSetDefaultSwapFee(opts *bind.FilterOpts, poolType []uint16) (*FeeManagerSetDefaultSwapFeeIterator, error) {

	var poolTypeRule []interface{}
	for _, poolTypeItem := range poolType {
		poolTypeRule = append(poolTypeRule, poolTypeItem)
	}

	logs, sub, err := _FeeManager.contract.FilterLogs(opts, "SetDefaultSwapFee", poolTypeRule)
	if err != nil {
		return nil, err
	}
	return &FeeManagerSetDefaultSwapFeeIterator{contract: _FeeManager.contract, event: "SetDefaultSwapFee", logs: logs, sub: sub}, nil
}

// WatchSetDefaultSwapFee is a free log subscription operation binding the contract event 0x3720b8426e46454f51262d464ce706a163ff74ddb8fe1cc7793e246be2cfdd97.
//
// Solidity: event SetDefaultSwapFee(uint16 indexed poolType, uint24 fee)
func (_FeeManager *FeeManagerFilterer) WatchSetDefaultSwapFee(opts *bind.WatchOpts, sink chan<- *FeeManagerSetDefaultSwapFee, poolType []uint16) (event.Subscription, error) {

	var poolTypeRule []interface{}
	for _, poolTypeItem := range poolType {
		poolTypeRule = append(poolTypeRule, poolTypeItem)
	}

	logs, sub, err := _FeeManager.contract.WatchLogs(opts, "SetDefaultSwapFee", poolTypeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeeManagerSetDefaultSwapFee)
				if err := _FeeManager.contract.UnpackLog(event, "SetDefaultSwapFee", log); err != nil {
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

// ParseSetDefaultSwapFee is a log parse operation binding the contract event 0x3720b8426e46454f51262d464ce706a163ff74ddb8fe1cc7793e246be2cfdd97.
//
// Solidity: event SetDefaultSwapFee(uint16 indexed poolType, uint24 fee)
func (_FeeManager *FeeManagerFilterer) ParseSetDefaultSwapFee(log types.Log) (*FeeManagerSetDefaultSwapFee, error) {
	event := new(FeeManagerSetDefaultSwapFee)
	if err := _FeeManager.contract.UnpackLog(event, "SetDefaultSwapFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FeeManagerSetDefaultSwapFeeDataIterator is returned from FilterSetDefaultSwapFeeData and is used to iterate over the raw logs and unpacked data for SetDefaultSwapFeeData events raised by the FeeManager contract.
type FeeManagerSetDefaultSwapFeeDataIterator struct {
	Event *FeeManagerSetDefaultSwapFeeData // Event containing the contract specifics and raw log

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
func (it *FeeManagerSetDefaultSwapFeeDataIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeeManagerSetDefaultSwapFeeData)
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
		it.Event = new(FeeManagerSetDefaultSwapFeeData)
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
func (it *FeeManagerSetDefaultSwapFeeDataIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeeManagerSetDefaultSwapFeeDataIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeeManagerSetDefaultSwapFeeData represents a SetDefaultSwapFeeData event raised by the FeeManager contract.
type FeeManagerSetDefaultSwapFeeData struct {
	PoolType uint16
	Gamma    uint64
	MinFee   *big.Int
	MaxFee   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSetDefaultSwapFeeData is a free log retrieval operation binding the contract event 0xda21dce8bf380592b43ec77ab7c1be9739196b162cd3a9d828e4a933f73aaad7.
//
// Solidity: event SetDefaultSwapFeeData(uint16 indexed poolType, uint64 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerFilterer) FilterSetDefaultSwapFeeData(opts *bind.FilterOpts, poolType []uint16) (*FeeManagerSetDefaultSwapFeeDataIterator, error) {

	var poolTypeRule []interface{}
	for _, poolTypeItem := range poolType {
		poolTypeRule = append(poolTypeRule, poolTypeItem)
	}

	logs, sub, err := _FeeManager.contract.FilterLogs(opts, "SetDefaultSwapFeeData", poolTypeRule)
	if err != nil {
		return nil, err
	}
	return &FeeManagerSetDefaultSwapFeeDataIterator{contract: _FeeManager.contract, event: "SetDefaultSwapFeeData", logs: logs, sub: sub}, nil
}

// WatchSetDefaultSwapFeeData is a free log subscription operation binding the contract event 0xda21dce8bf380592b43ec77ab7c1be9739196b162cd3a9d828e4a933f73aaad7.
//
// Solidity: event SetDefaultSwapFeeData(uint16 indexed poolType, uint64 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerFilterer) WatchSetDefaultSwapFeeData(opts *bind.WatchOpts, sink chan<- *FeeManagerSetDefaultSwapFeeData, poolType []uint16) (event.Subscription, error) {

	var poolTypeRule []interface{}
	for _, poolTypeItem := range poolType {
		poolTypeRule = append(poolTypeRule, poolTypeItem)
	}

	logs, sub, err := _FeeManager.contract.WatchLogs(opts, "SetDefaultSwapFeeData", poolTypeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeeManagerSetDefaultSwapFeeData)
				if err := _FeeManager.contract.UnpackLog(event, "SetDefaultSwapFeeData", log); err != nil {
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

// ParseSetDefaultSwapFeeData is a log parse operation binding the contract event 0xda21dce8bf380592b43ec77ab7c1be9739196b162cd3a9d828e4a933f73aaad7.
//
// Solidity: event SetDefaultSwapFeeData(uint16 indexed poolType, uint64 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerFilterer) ParseSetDefaultSwapFeeData(log types.Log) (*FeeManagerSetDefaultSwapFeeData, error) {
	event := new(FeeManagerSetDefaultSwapFeeData)
	if err := _FeeManager.contract.UnpackLog(event, "SetDefaultSwapFeeData", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FeeManagerSetFeeRecipientIterator is returned from FilterSetFeeRecipient and is used to iterate over the raw logs and unpacked data for SetFeeRecipient events raised by the FeeManager contract.
type FeeManagerSetFeeRecipientIterator struct {
	Event *FeeManagerSetFeeRecipient // Event containing the contract specifics and raw log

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
func (it *FeeManagerSetFeeRecipientIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeeManagerSetFeeRecipient)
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
		it.Event = new(FeeManagerSetFeeRecipient)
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
func (it *FeeManagerSetFeeRecipientIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeeManagerSetFeeRecipientIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeeManagerSetFeeRecipient represents a SetFeeRecipient event raised by the FeeManager contract.
type FeeManagerSetFeeRecipient struct {
	PreviousFeeRecipient common.Address
	NewFeeRecipient      common.Address
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterSetFeeRecipient is a free log retrieval operation binding the contract event 0xd9d6b85b6d670cd443496fc6d03390f739bbff47f96a8e33fb0cdd52ad26f5c2.
//
// Solidity: event SetFeeRecipient(address indexed previousFeeRecipient, address indexed newFeeRecipient)
func (_FeeManager *FeeManagerFilterer) FilterSetFeeRecipient(opts *bind.FilterOpts, previousFeeRecipient []common.Address, newFeeRecipient []common.Address) (*FeeManagerSetFeeRecipientIterator, error) {

	var previousFeeRecipientRule []interface{}
	for _, previousFeeRecipientItem := range previousFeeRecipient {
		previousFeeRecipientRule = append(previousFeeRecipientRule, previousFeeRecipientItem)
	}
	var newFeeRecipientRule []interface{}
	for _, newFeeRecipientItem := range newFeeRecipient {
		newFeeRecipientRule = append(newFeeRecipientRule, newFeeRecipientItem)
	}

	logs, sub, err := _FeeManager.contract.FilterLogs(opts, "SetFeeRecipient", previousFeeRecipientRule, newFeeRecipientRule)
	if err != nil {
		return nil, err
	}
	return &FeeManagerSetFeeRecipientIterator{contract: _FeeManager.contract, event: "SetFeeRecipient", logs: logs, sub: sub}, nil
}

// WatchSetFeeRecipient is a free log subscription operation binding the contract event 0xd9d6b85b6d670cd443496fc6d03390f739bbff47f96a8e33fb0cdd52ad26f5c2.
//
// Solidity: event SetFeeRecipient(address indexed previousFeeRecipient, address indexed newFeeRecipient)
func (_FeeManager *FeeManagerFilterer) WatchSetFeeRecipient(opts *bind.WatchOpts, sink chan<- *FeeManagerSetFeeRecipient, previousFeeRecipient []common.Address, newFeeRecipient []common.Address) (event.Subscription, error) {

	var previousFeeRecipientRule []interface{}
	for _, previousFeeRecipientItem := range previousFeeRecipient {
		previousFeeRecipientRule = append(previousFeeRecipientRule, previousFeeRecipientItem)
	}
	var newFeeRecipientRule []interface{}
	for _, newFeeRecipientItem := range newFeeRecipient {
		newFeeRecipientRule = append(newFeeRecipientRule, newFeeRecipientItem)
	}

	logs, sub, err := _FeeManager.contract.WatchLogs(opts, "SetFeeRecipient", previousFeeRecipientRule, newFeeRecipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeeManagerSetFeeRecipient)
				if err := _FeeManager.contract.UnpackLog(event, "SetFeeRecipient", log); err != nil {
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

// ParseSetFeeRecipient is a log parse operation binding the contract event 0xd9d6b85b6d670cd443496fc6d03390f739bbff47f96a8e33fb0cdd52ad26f5c2.
//
// Solidity: event SetFeeRecipient(address indexed previousFeeRecipient, address indexed newFeeRecipient)
func (_FeeManager *FeeManagerFilterer) ParseSetFeeRecipient(log types.Log) (*FeeManagerSetFeeRecipient, error) {
	event := new(FeeManagerSetFeeRecipient)
	if err := _FeeManager.contract.UnpackLog(event, "SetFeeRecipient", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FeeManagerSetPoolProtocolFeeIterator is returned from FilterSetPoolProtocolFee and is used to iterate over the raw logs and unpacked data for SetPoolProtocolFee events raised by the FeeManager contract.
type FeeManagerSetPoolProtocolFeeIterator struct {
	Event *FeeManagerSetPoolProtocolFee // Event containing the contract specifics and raw log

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
func (it *FeeManagerSetPoolProtocolFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeeManagerSetPoolProtocolFee)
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
		it.Event = new(FeeManagerSetPoolProtocolFee)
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
func (it *FeeManagerSetPoolProtocolFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeeManagerSetPoolProtocolFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeeManagerSetPoolProtocolFee represents a SetPoolProtocolFee event raised by the FeeManager contract.
type FeeManagerSetPoolProtocolFee struct {
	Pool common.Address
	Fee  *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterSetPoolProtocolFee is a free log retrieval operation binding the contract event 0xbe5efbf26461d15e902f8139b0c620e154419b084f850bfd44a5f47de8b4e936.
//
// Solidity: event SetPoolProtocolFee(address indexed pool, uint24 fee)
func (_FeeManager *FeeManagerFilterer) FilterSetPoolProtocolFee(opts *bind.FilterOpts, pool []common.Address) (*FeeManagerSetPoolProtocolFeeIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _FeeManager.contract.FilterLogs(opts, "SetPoolProtocolFee", poolRule)
	if err != nil {
		return nil, err
	}
	return &FeeManagerSetPoolProtocolFeeIterator{contract: _FeeManager.contract, event: "SetPoolProtocolFee", logs: logs, sub: sub}, nil
}

// WatchSetPoolProtocolFee is a free log subscription operation binding the contract event 0xbe5efbf26461d15e902f8139b0c620e154419b084f850bfd44a5f47de8b4e936.
//
// Solidity: event SetPoolProtocolFee(address indexed pool, uint24 fee)
func (_FeeManager *FeeManagerFilterer) WatchSetPoolProtocolFee(opts *bind.WatchOpts, sink chan<- *FeeManagerSetPoolProtocolFee, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _FeeManager.contract.WatchLogs(opts, "SetPoolProtocolFee", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeeManagerSetPoolProtocolFee)
				if err := _FeeManager.contract.UnpackLog(event, "SetPoolProtocolFee", log); err != nil {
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

// ParseSetPoolProtocolFee is a log parse operation binding the contract event 0xbe5efbf26461d15e902f8139b0c620e154419b084f850bfd44a5f47de8b4e936.
//
// Solidity: event SetPoolProtocolFee(address indexed pool, uint24 fee)
func (_FeeManager *FeeManagerFilterer) ParseSetPoolProtocolFee(log types.Log) (*FeeManagerSetPoolProtocolFee, error) {
	event := new(FeeManagerSetPoolProtocolFee)
	if err := _FeeManager.contract.UnpackLog(event, "SetPoolProtocolFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FeeManagerSetPoolSwapFeeDataIterator is returned from FilterSetPoolSwapFeeData and is used to iterate over the raw logs and unpacked data for SetPoolSwapFeeData events raised by the FeeManager contract.
type FeeManagerSetPoolSwapFeeDataIterator struct {
	Event *FeeManagerSetPoolSwapFeeData // Event containing the contract specifics and raw log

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
func (it *FeeManagerSetPoolSwapFeeDataIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeeManagerSetPoolSwapFeeData)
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
		it.Event = new(FeeManagerSetPoolSwapFeeData)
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
func (it *FeeManagerSetPoolSwapFeeDataIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeeManagerSetPoolSwapFeeDataIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeeManagerSetPoolSwapFeeData represents a SetPoolSwapFeeData event raised by the FeeManager contract.
type FeeManagerSetPoolSwapFeeData struct {
	Pool    common.Address
	TokenIn common.Address
	Gamma   uint64
	MinFee  *big.Int
	MaxFee  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterSetPoolSwapFeeData is a free log retrieval operation binding the contract event 0xca7454f950e1da43a62f913725f7fc229480ff11f1ac6c33ed67146e7a988ff5.
//
// Solidity: event SetPoolSwapFeeData(address indexed pool, address indexed tokenIn, uint64 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerFilterer) FilterSetPoolSwapFeeData(opts *bind.FilterOpts, pool []common.Address, tokenIn []common.Address) (*FeeManagerSetPoolSwapFeeDataIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}

	logs, sub, err := _FeeManager.contract.FilterLogs(opts, "SetPoolSwapFeeData", poolRule, tokenInRule)
	if err != nil {
		return nil, err
	}
	return &FeeManagerSetPoolSwapFeeDataIterator{contract: _FeeManager.contract, event: "SetPoolSwapFeeData", logs: logs, sub: sub}, nil
}

// WatchSetPoolSwapFeeData is a free log subscription operation binding the contract event 0xca7454f950e1da43a62f913725f7fc229480ff11f1ac6c33ed67146e7a988ff5.
//
// Solidity: event SetPoolSwapFeeData(address indexed pool, address indexed tokenIn, uint64 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerFilterer) WatchSetPoolSwapFeeData(opts *bind.WatchOpts, sink chan<- *FeeManagerSetPoolSwapFeeData, pool []common.Address, tokenIn []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}

	logs, sub, err := _FeeManager.contract.WatchLogs(opts, "SetPoolSwapFeeData", poolRule, tokenInRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeeManagerSetPoolSwapFeeData)
				if err := _FeeManager.contract.UnpackLog(event, "SetPoolSwapFeeData", log); err != nil {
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

// ParseSetPoolSwapFeeData is a log parse operation binding the contract event 0xca7454f950e1da43a62f913725f7fc229480ff11f1ac6c33ed67146e7a988ff5.
//
// Solidity: event SetPoolSwapFeeData(address indexed pool, address indexed tokenIn, uint64 gamma, uint24 minFee, uint24 maxFee)
func (_FeeManager *FeeManagerFilterer) ParseSetPoolSwapFeeData(log types.Log) (*FeeManagerSetPoolSwapFeeData, error) {
	event := new(FeeManagerSetPoolSwapFeeData)
	if err := _FeeManager.contract.UnpackLog(event, "SetPoolSwapFeeData", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FeeManagerSetSwapFeeHookIterator is returned from FilterSetSwapFeeHook and is used to iterate over the raw logs and unpacked data for SetSwapFeeHook events raised by the FeeManager contract.
type FeeManagerSetSwapFeeHookIterator struct {
	Event *FeeManagerSetSwapFeeHook // Event containing the contract specifics and raw log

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
func (it *FeeManagerSetSwapFeeHookIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeeManagerSetSwapFeeHook)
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
		it.Event = new(FeeManagerSetSwapFeeHook)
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
func (it *FeeManagerSetSwapFeeHookIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeeManagerSetSwapFeeHookIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeeManagerSetSwapFeeHook represents a SetSwapFeeHook event raised by the FeeManager contract.
type FeeManagerSetSwapFeeHook struct {
	PreviousSwapFeeHook common.Address
	NewSwapFeeHook      common.Address
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterSetSwapFeeHook is a free log retrieval operation binding the contract event 0xa0b383b5be8f02d28eb86ac2d91193a67ba821d065d10a1843f1e681013793bf.
//
// Solidity: event SetSwapFeeHook(address indexed previousSwapFeeHook, address indexed newSwapFeeHook)
func (_FeeManager *FeeManagerFilterer) FilterSetSwapFeeHook(opts *bind.FilterOpts, previousSwapFeeHook []common.Address, newSwapFeeHook []common.Address) (*FeeManagerSetSwapFeeHookIterator, error) {

	var previousSwapFeeHookRule []interface{}
	for _, previousSwapFeeHookItem := range previousSwapFeeHook {
		previousSwapFeeHookRule = append(previousSwapFeeHookRule, previousSwapFeeHookItem)
	}
	var newSwapFeeHookRule []interface{}
	for _, newSwapFeeHookItem := range newSwapFeeHook {
		newSwapFeeHookRule = append(newSwapFeeHookRule, newSwapFeeHookItem)
	}

	logs, sub, err := _FeeManager.contract.FilterLogs(opts, "SetSwapFeeHook", previousSwapFeeHookRule, newSwapFeeHookRule)
	if err != nil {
		return nil, err
	}
	return &FeeManagerSetSwapFeeHookIterator{contract: _FeeManager.contract, event: "SetSwapFeeHook", logs: logs, sub: sub}, nil
}

// WatchSetSwapFeeHook is a free log subscription operation binding the contract event 0xa0b383b5be8f02d28eb86ac2d91193a67ba821d065d10a1843f1e681013793bf.
//
// Solidity: event SetSwapFeeHook(address indexed previousSwapFeeHook, address indexed newSwapFeeHook)
func (_FeeManager *FeeManagerFilterer) WatchSetSwapFeeHook(opts *bind.WatchOpts, sink chan<- *FeeManagerSetSwapFeeHook, previousSwapFeeHook []common.Address, newSwapFeeHook []common.Address) (event.Subscription, error) {

	var previousSwapFeeHookRule []interface{}
	for _, previousSwapFeeHookItem := range previousSwapFeeHook {
		previousSwapFeeHookRule = append(previousSwapFeeHookRule, previousSwapFeeHookItem)
	}
	var newSwapFeeHookRule []interface{}
	for _, newSwapFeeHookItem := range newSwapFeeHook {
		newSwapFeeHookRule = append(newSwapFeeHookRule, newSwapFeeHookItem)
	}

	logs, sub, err := _FeeManager.contract.WatchLogs(opts, "SetSwapFeeHook", previousSwapFeeHookRule, newSwapFeeHookRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeeManagerSetSwapFeeHook)
				if err := _FeeManager.contract.UnpackLog(event, "SetSwapFeeHook", log); err != nil {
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

// ParseSetSwapFeeHook is a log parse operation binding the contract event 0xa0b383b5be8f02d28eb86ac2d91193a67ba821d065d10a1843f1e681013793bf.
//
// Solidity: event SetSwapFeeHook(address indexed previousSwapFeeHook, address indexed newSwapFeeHook)
func (_FeeManager *FeeManagerFilterer) ParseSetSwapFeeHook(log types.Log) (*FeeManagerSetSwapFeeHook, error) {
	event := new(FeeManagerSetSwapFeeHook)
	if err := _FeeManager.contract.UnpackLog(event, "SetSwapFeeHook", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// FeeManagerSetTokenSwapFeeIterator is returned from FilterSetTokenSwapFee and is used to iterate over the raw logs and unpacked data for SetTokenSwapFee events raised by the FeeManager contract.
type FeeManagerSetTokenSwapFeeIterator struct {
	Event *FeeManagerSetTokenSwapFee // Event containing the contract specifics and raw log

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
func (it *FeeManagerSetTokenSwapFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(FeeManagerSetTokenSwapFee)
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
		it.Event = new(FeeManagerSetTokenSwapFee)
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
func (it *FeeManagerSetTokenSwapFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *FeeManagerSetTokenSwapFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// FeeManagerSetTokenSwapFee represents a SetTokenSwapFee event raised by the FeeManager contract.
type FeeManagerSetTokenSwapFee struct {
	TokenIn  common.Address
	TokenOut common.Address
	Fee      *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSetTokenSwapFee is a free log retrieval operation binding the contract event 0xaea7118d3afc16a09b2f7431f1541737392de863febea6ad2a5688da86fb91f0.
//
// Solidity: event SetTokenSwapFee(address indexed tokenIn, address indexed tokenOut, uint24 fee)
func (_FeeManager *FeeManagerFilterer) FilterSetTokenSwapFee(opts *bind.FilterOpts, tokenIn []common.Address, tokenOut []common.Address) (*FeeManagerSetTokenSwapFeeIterator, error) {

	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _FeeManager.contract.FilterLogs(opts, "SetTokenSwapFee", tokenInRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return &FeeManagerSetTokenSwapFeeIterator{contract: _FeeManager.contract, event: "SetTokenSwapFee", logs: logs, sub: sub}, nil
}

// WatchSetTokenSwapFee is a free log subscription operation binding the contract event 0xaea7118d3afc16a09b2f7431f1541737392de863febea6ad2a5688da86fb91f0.
//
// Solidity: event SetTokenSwapFee(address indexed tokenIn, address indexed tokenOut, uint24 fee)
func (_FeeManager *FeeManagerFilterer) WatchSetTokenSwapFee(opts *bind.WatchOpts, sink chan<- *FeeManagerSetTokenSwapFee, tokenIn []common.Address, tokenOut []common.Address) (event.Subscription, error) {

	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _FeeManager.contract.WatchLogs(opts, "SetTokenSwapFee", tokenInRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(FeeManagerSetTokenSwapFee)
				if err := _FeeManager.contract.UnpackLog(event, "SetTokenSwapFee", log); err != nil {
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

// ParseSetTokenSwapFee is a log parse operation binding the contract event 0xaea7118d3afc16a09b2f7431f1541737392de863febea6ad2a5688da86fb91f0.
//
// Solidity: event SetTokenSwapFee(address indexed tokenIn, address indexed tokenOut, uint24 fee)
func (_FeeManager *FeeManagerFilterer) ParseSetTokenSwapFee(log types.Log) (*FeeManagerSetTokenSwapFee, error) {
	event := new(FeeManagerSetTokenSwapFee)
	if err := _FeeManager.contract.UnpackLog(event, "SetTokenSwapFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
