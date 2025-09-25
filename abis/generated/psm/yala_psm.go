// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package psm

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

// YalaPsmMetaData contains all meta data concerning the YalaPsm contract.
var YalaPsmMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_yalaCore\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_debtToken\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountDebtToken\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountPegToken\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"Buy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newCeiling\",\"type\":\"uint256\"}],\"name\":\"DebtCeilingUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeIn\",\"type\":\"uint256\"}],\"name\":\"FeeInUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"feeOut\",\"type\":\"uint256\"}],\"name\":\"FeeOutUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"contractIERC20Metadata\",\"name\":\"pegToken\",\"type\":\"address\"}],\"name\":\"PegTokenUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountDebtToken\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountPegToken\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"name\":\"Sell\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newCap\",\"type\":\"uint256\"}],\"name\":\"SupplyCapUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DECIMAL_PRECISIONS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"YALA_CORE\",\"outputs\":[{\"internalType\":\"contractIYalaCore\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountPegToken\",\"type\":\"uint256\"}],\"name\":\"buy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountDebtTokenReceived\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"debtToken\",\"outputs\":[{\"internalType\":\"contractIDebtToken\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountPegToken\",\"type\":\"uint256\"}],\"name\":\"estimateBuy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountDebtTokenReceived\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountDebtToken\",\"type\":\"uint256\"}],\"name\":\"estimateSell\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountPegTokenReceived\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"guardian\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20Metadata\",\"name\":\"_pegToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_feeIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_feeOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_supplyCap\",\"type\":\"uint256\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pegToken\",\"outputs\":[{\"internalType\":\"contractIERC20Metadata\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceFactor\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountDebtToken\",\"type\":\"uint256\"}],\"name\":\"sell\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountPegTokenReceived\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_feeIn\",\"type\":\"uint256\"}],\"name\":\"setFeeIn\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_feeOut\",\"type\":\"uint256\"}],\"name\":\"setFeeOut\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_supplyCap\",\"type\":\"uint256\"}],\"name\":\"setSupplyCap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"supplyCap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalActivedebt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// YalaPsmABI is the input ABI used to generate the binding from.
// Deprecated: Use YalaPsmMetaData.ABI instead.
var YalaPsmABI = YalaPsmMetaData.ABI

// YalaPsm is an auto generated Go binding around an Ethereum contract.
type YalaPsm struct {
	YalaPsmCaller     // Read-only binding to the contract
	YalaPsmTransactor // Write-only binding to the contract
	YalaPsmFilterer   // Log filterer for contract events
}

// YalaPsmCaller is an auto generated read-only Go binding around an Ethereum contract.
type YalaPsmCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// YalaPsmTransactor is an auto generated write-only Go binding around an Ethereum contract.
type YalaPsmTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// YalaPsmFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type YalaPsmFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// YalaPsmSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type YalaPsmSession struct {
	Contract     *YalaPsm          // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// YalaPsmCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type YalaPsmCallerSession struct {
	Contract *YalaPsmCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts  // Call options to use throughout this session
}

// YalaPsmTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type YalaPsmTransactorSession struct {
	Contract     *YalaPsmTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts  // Transaction auth options to use throughout this session
}

// YalaPsmRaw is an auto generated low-level Go binding around an Ethereum contract.
type YalaPsmRaw struct {
	Contract *YalaPsm // Generic contract binding to access the raw methods on
}

// YalaPsmCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type YalaPsmCallerRaw struct {
	Contract *YalaPsmCaller // Generic read-only contract binding to access the raw methods on
}

// YalaPsmTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type YalaPsmTransactorRaw struct {
	Contract *YalaPsmTransactor // Generic write-only contract binding to access the raw methods on
}

// NewYalaPsm creates a new instance of YalaPsm, bound to a specific deployed contract.
func NewYalaPsm(address common.Address, backend bind.ContractBackend) (*YalaPsm, error) {
	contract, err := bindYalaPsm(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &YalaPsm{YalaPsmCaller: YalaPsmCaller{contract: contract}, YalaPsmTransactor: YalaPsmTransactor{contract: contract}, YalaPsmFilterer: YalaPsmFilterer{contract: contract}}, nil
}

// NewYalaPsmCaller creates a new read-only instance of YalaPsm, bound to a specific deployed contract.
func NewYalaPsmCaller(address common.Address, caller bind.ContractCaller) (*YalaPsmCaller, error) {
	contract, err := bindYalaPsm(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &YalaPsmCaller{contract: contract}, nil
}

// NewYalaPsmTransactor creates a new write-only instance of YalaPsm, bound to a specific deployed contract.
func NewYalaPsmTransactor(address common.Address, transactor bind.ContractTransactor) (*YalaPsmTransactor, error) {
	contract, err := bindYalaPsm(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &YalaPsmTransactor{contract: contract}, nil
}

// NewYalaPsmFilterer creates a new log filterer instance of YalaPsm, bound to a specific deployed contract.
func NewYalaPsmFilterer(address common.Address, filterer bind.ContractFilterer) (*YalaPsmFilterer, error) {
	contract, err := bindYalaPsm(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &YalaPsmFilterer{contract: contract}, nil
}

// bindYalaPsm binds a generic wrapper to an already deployed contract.
func bindYalaPsm(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := YalaPsmMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_YalaPsm *YalaPsmRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _YalaPsm.Contract.YalaPsmCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_YalaPsm *YalaPsmRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _YalaPsm.Contract.YalaPsmTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_YalaPsm *YalaPsmRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _YalaPsm.Contract.YalaPsmTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_YalaPsm *YalaPsmCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _YalaPsm.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_YalaPsm *YalaPsmTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _YalaPsm.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_YalaPsm *YalaPsmTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _YalaPsm.Contract.contract.Transact(opts, method, params...)
}

// DECIMALPRECISIONS is a free data retrieval call binding the contract method 0x706c6ba9.
//
// Solidity: function DECIMAL_PRECISIONS() view returns(uint256)
func (_YalaPsm *YalaPsmCaller) DECIMALPRECISIONS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "DECIMAL_PRECISIONS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DECIMALPRECISIONS is a free data retrieval call binding the contract method 0x706c6ba9.
//
// Solidity: function DECIMAL_PRECISIONS() view returns(uint256)
func (_YalaPsm *YalaPsmSession) DECIMALPRECISIONS() (*big.Int, error) {
	return _YalaPsm.Contract.DECIMALPRECISIONS(&_YalaPsm.CallOpts)
}

// DECIMALPRECISIONS is a free data retrieval call binding the contract method 0x706c6ba9.
//
// Solidity: function DECIMAL_PRECISIONS() view returns(uint256)
func (_YalaPsm *YalaPsmCallerSession) DECIMALPRECISIONS() (*big.Int, error) {
	return _YalaPsm.Contract.DECIMALPRECISIONS(&_YalaPsm.CallOpts)
}

// YALACORE is a free data retrieval call binding the contract method 0x08b6ab95.
//
// Solidity: function YALA_CORE() view returns(address)
func (_YalaPsm *YalaPsmCaller) YALACORE(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "YALA_CORE")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// YALACORE is a free data retrieval call binding the contract method 0x08b6ab95.
//
// Solidity: function YALA_CORE() view returns(address)
func (_YalaPsm *YalaPsmSession) YALACORE() (common.Address, error) {
	return _YalaPsm.Contract.YALACORE(&_YalaPsm.CallOpts)
}

// YALACORE is a free data retrieval call binding the contract method 0x08b6ab95.
//
// Solidity: function YALA_CORE() view returns(address)
func (_YalaPsm *YalaPsmCallerSession) YALACORE() (common.Address, error) {
	return _YalaPsm.Contract.YALACORE(&_YalaPsm.CallOpts)
}

// DebtToken is a free data retrieval call binding the contract method 0xf8d89898.
//
// Solidity: function debtToken() view returns(address)
func (_YalaPsm *YalaPsmCaller) DebtToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "debtToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DebtToken is a free data retrieval call binding the contract method 0xf8d89898.
//
// Solidity: function debtToken() view returns(address)
func (_YalaPsm *YalaPsmSession) DebtToken() (common.Address, error) {
	return _YalaPsm.Contract.DebtToken(&_YalaPsm.CallOpts)
}

// DebtToken is a free data retrieval call binding the contract method 0xf8d89898.
//
// Solidity: function debtToken() view returns(address)
func (_YalaPsm *YalaPsmCallerSession) DebtToken() (common.Address, error) {
	return _YalaPsm.Contract.DebtToken(&_YalaPsm.CallOpts)
}

// EstimateBuy is a free data retrieval call binding the contract method 0x18d685f6.
//
// Solidity: function estimateBuy(uint256 amountPegToken) view returns(uint256 amountDebtTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmCaller) EstimateBuy(opts *bind.CallOpts, amountPegToken *big.Int) (struct {
	AmountDebtTokenReceived *big.Int
	Fee                     *big.Int
}, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "estimateBuy", amountPegToken)

	outstruct := new(struct {
		AmountDebtTokenReceived *big.Int
		Fee                     *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountDebtTokenReceived = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Fee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// EstimateBuy is a free data retrieval call binding the contract method 0x18d685f6.
//
// Solidity: function estimateBuy(uint256 amountPegToken) view returns(uint256 amountDebtTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmSession) EstimateBuy(amountPegToken *big.Int) (struct {
	AmountDebtTokenReceived *big.Int
	Fee                     *big.Int
}, error) {
	return _YalaPsm.Contract.EstimateBuy(&_YalaPsm.CallOpts, amountPegToken)
}

// EstimateBuy is a free data retrieval call binding the contract method 0x18d685f6.
//
// Solidity: function estimateBuy(uint256 amountPegToken) view returns(uint256 amountDebtTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmCallerSession) EstimateBuy(amountPegToken *big.Int) (struct {
	AmountDebtTokenReceived *big.Int
	Fee                     *big.Int
}, error) {
	return _YalaPsm.Contract.EstimateBuy(&_YalaPsm.CallOpts, amountPegToken)
}

// EstimateSell is a free data retrieval call binding the contract method 0x5994866d.
//
// Solidity: function estimateSell(uint256 amountDebtToken) view returns(uint256 amountPegTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmCaller) EstimateSell(opts *bind.CallOpts, amountDebtToken *big.Int) (struct {
	AmountPegTokenReceived *big.Int
	Fee                    *big.Int
}, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "estimateSell", amountDebtToken)

	outstruct := new(struct {
		AmountPegTokenReceived *big.Int
		Fee                    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountPegTokenReceived = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Fee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// EstimateSell is a free data retrieval call binding the contract method 0x5994866d.
//
// Solidity: function estimateSell(uint256 amountDebtToken) view returns(uint256 amountPegTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmSession) EstimateSell(amountDebtToken *big.Int) (struct {
	AmountPegTokenReceived *big.Int
	Fee                    *big.Int
}, error) {
	return _YalaPsm.Contract.EstimateSell(&_YalaPsm.CallOpts, amountDebtToken)
}

// EstimateSell is a free data retrieval call binding the contract method 0x5994866d.
//
// Solidity: function estimateSell(uint256 amountDebtToken) view returns(uint256 amountPegTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmCallerSession) EstimateSell(amountDebtToken *big.Int) (struct {
	AmountPegTokenReceived *big.Int
	Fee                    *big.Int
}, error) {
	return _YalaPsm.Contract.EstimateSell(&_YalaPsm.CallOpts, amountDebtToken)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_YalaPsm *YalaPsmCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_YalaPsm *YalaPsmSession) Factory() (common.Address, error) {
	return _YalaPsm.Contract.Factory(&_YalaPsm.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_YalaPsm *YalaPsmCallerSession) Factory() (common.Address, error) {
	return _YalaPsm.Contract.Factory(&_YalaPsm.CallOpts)
}

// FeeIn is a free data retrieval call binding the contract method 0x769a48d9.
//
// Solidity: function feeIn() view returns(uint256)
func (_YalaPsm *YalaPsmCaller) FeeIn(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "feeIn")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeIn is a free data retrieval call binding the contract method 0x769a48d9.
//
// Solidity: function feeIn() view returns(uint256)
func (_YalaPsm *YalaPsmSession) FeeIn() (*big.Int, error) {
	return _YalaPsm.Contract.FeeIn(&_YalaPsm.CallOpts)
}

// FeeIn is a free data retrieval call binding the contract method 0x769a48d9.
//
// Solidity: function feeIn() view returns(uint256)
func (_YalaPsm *YalaPsmCallerSession) FeeIn() (*big.Int, error) {
	return _YalaPsm.Contract.FeeIn(&_YalaPsm.CallOpts)
}

// FeeOut is a free data retrieval call binding the contract method 0x0696819f.
//
// Solidity: function feeOut() view returns(uint256)
func (_YalaPsm *YalaPsmCaller) FeeOut(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "feeOut")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeOut is a free data retrieval call binding the contract method 0x0696819f.
//
// Solidity: function feeOut() view returns(uint256)
func (_YalaPsm *YalaPsmSession) FeeOut() (*big.Int, error) {
	return _YalaPsm.Contract.FeeOut(&_YalaPsm.CallOpts)
}

// FeeOut is a free data retrieval call binding the contract method 0x0696819f.
//
// Solidity: function feeOut() view returns(uint256)
func (_YalaPsm *YalaPsmCallerSession) FeeOut() (*big.Int, error) {
	return _YalaPsm.Contract.FeeOut(&_YalaPsm.CallOpts)
}

// Guardian is a free data retrieval call binding the contract method 0x452a9320.
//
// Solidity: function guardian() view returns(address)
func (_YalaPsm *YalaPsmCaller) Guardian(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "guardian")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Guardian is a free data retrieval call binding the contract method 0x452a9320.
//
// Solidity: function guardian() view returns(address)
func (_YalaPsm *YalaPsmSession) Guardian() (common.Address, error) {
	return _YalaPsm.Contract.Guardian(&_YalaPsm.CallOpts)
}

// Guardian is a free data retrieval call binding the contract method 0x452a9320.
//
// Solidity: function guardian() view returns(address)
func (_YalaPsm *YalaPsmCallerSession) Guardian() (common.Address, error) {
	return _YalaPsm.Contract.Guardian(&_YalaPsm.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_YalaPsm *YalaPsmCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_YalaPsm *YalaPsmSession) Owner() (common.Address, error) {
	return _YalaPsm.Contract.Owner(&_YalaPsm.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_YalaPsm *YalaPsmCallerSession) Owner() (common.Address, error) {
	return _YalaPsm.Contract.Owner(&_YalaPsm.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_YalaPsm *YalaPsmCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_YalaPsm *YalaPsmSession) Paused() (bool, error) {
	return _YalaPsm.Contract.Paused(&_YalaPsm.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_YalaPsm *YalaPsmCallerSession) Paused() (bool, error) {
	return _YalaPsm.Contract.Paused(&_YalaPsm.CallOpts)
}

// PegToken is a free data retrieval call binding the contract method 0xadda69f5.
//
// Solidity: function pegToken() view returns(address)
func (_YalaPsm *YalaPsmCaller) PegToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "pegToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PegToken is a free data retrieval call binding the contract method 0xadda69f5.
//
// Solidity: function pegToken() view returns(address)
func (_YalaPsm *YalaPsmSession) PegToken() (common.Address, error) {
	return _YalaPsm.Contract.PegToken(&_YalaPsm.CallOpts)
}

// PegToken is a free data retrieval call binding the contract method 0xadda69f5.
//
// Solidity: function pegToken() view returns(address)
func (_YalaPsm *YalaPsmCallerSession) PegToken() (common.Address, error) {
	return _YalaPsm.Contract.PegToken(&_YalaPsm.CallOpts)
}

// PriceFactor is a free data retrieval call binding the contract method 0xdfb2866d.
//
// Solidity: function priceFactor() view returns(uint256)
func (_YalaPsm *YalaPsmCaller) PriceFactor(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "priceFactor")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PriceFactor is a free data retrieval call binding the contract method 0xdfb2866d.
//
// Solidity: function priceFactor() view returns(uint256)
func (_YalaPsm *YalaPsmSession) PriceFactor() (*big.Int, error) {
	return _YalaPsm.Contract.PriceFactor(&_YalaPsm.CallOpts)
}

// PriceFactor is a free data retrieval call binding the contract method 0xdfb2866d.
//
// Solidity: function priceFactor() view returns(uint256)
func (_YalaPsm *YalaPsmCallerSession) PriceFactor() (*big.Int, error) {
	return _YalaPsm.Contract.PriceFactor(&_YalaPsm.CallOpts)
}

// SupplyCap is a free data retrieval call binding the contract method 0x8f770ad0.
//
// Solidity: function supplyCap() view returns(uint256)
func (_YalaPsm *YalaPsmCaller) SupplyCap(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "supplyCap")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SupplyCap is a free data retrieval call binding the contract method 0x8f770ad0.
//
// Solidity: function supplyCap() view returns(uint256)
func (_YalaPsm *YalaPsmSession) SupplyCap() (*big.Int, error) {
	return _YalaPsm.Contract.SupplyCap(&_YalaPsm.CallOpts)
}

// SupplyCap is a free data retrieval call binding the contract method 0x8f770ad0.
//
// Solidity: function supplyCap() view returns(uint256)
func (_YalaPsm *YalaPsmCallerSession) SupplyCap() (*big.Int, error) {
	return _YalaPsm.Contract.SupplyCap(&_YalaPsm.CallOpts)
}

// TotalActivedebt is a free data retrieval call binding the contract method 0xb26b29ce.
//
// Solidity: function totalActivedebt() view returns(uint256)
func (_YalaPsm *YalaPsmCaller) TotalActivedebt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _YalaPsm.contract.Call(opts, &out, "totalActivedebt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalActivedebt is a free data retrieval call binding the contract method 0xb26b29ce.
//
// Solidity: function totalActivedebt() view returns(uint256)
func (_YalaPsm *YalaPsmSession) TotalActivedebt() (*big.Int, error) {
	return _YalaPsm.Contract.TotalActivedebt(&_YalaPsm.CallOpts)
}

// TotalActivedebt is a free data retrieval call binding the contract method 0xb26b29ce.
//
// Solidity: function totalActivedebt() view returns(uint256)
func (_YalaPsm *YalaPsmCallerSession) TotalActivedebt() (*big.Int, error) {
	return _YalaPsm.Contract.TotalActivedebt(&_YalaPsm.CallOpts)
}

// Buy is a paid mutator transaction binding the contract method 0xd96a094a.
//
// Solidity: function buy(uint256 amountPegToken) returns(uint256 amountDebtTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmTransactor) Buy(opts *bind.TransactOpts, amountPegToken *big.Int) (*types.Transaction, error) {
	return _YalaPsm.contract.Transact(opts, "buy", amountPegToken)
}

// Buy is a paid mutator transaction binding the contract method 0xd96a094a.
//
// Solidity: function buy(uint256 amountPegToken) returns(uint256 amountDebtTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmSession) Buy(amountPegToken *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.Buy(&_YalaPsm.TransactOpts, amountPegToken)
}

// Buy is a paid mutator transaction binding the contract method 0xd96a094a.
//
// Solidity: function buy(uint256 amountPegToken) returns(uint256 amountDebtTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmTransactorSession) Buy(amountPegToken *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.Buy(&_YalaPsm.TransactOpts, amountPegToken)
}

// Initialize is a paid mutator transaction binding the contract method 0x4ec81af1.
//
// Solidity: function initialize(address _pegToken, uint256 _feeIn, uint256 _feeOut, uint256 _supplyCap) returns()
func (_YalaPsm *YalaPsmTransactor) Initialize(opts *bind.TransactOpts, _pegToken common.Address, _feeIn *big.Int, _feeOut *big.Int, _supplyCap *big.Int) (*types.Transaction, error) {
	return _YalaPsm.contract.Transact(opts, "initialize", _pegToken, _feeIn, _feeOut, _supplyCap)
}

// Initialize is a paid mutator transaction binding the contract method 0x4ec81af1.
//
// Solidity: function initialize(address _pegToken, uint256 _feeIn, uint256 _feeOut, uint256 _supplyCap) returns()
func (_YalaPsm *YalaPsmSession) Initialize(_pegToken common.Address, _feeIn *big.Int, _feeOut *big.Int, _supplyCap *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.Initialize(&_YalaPsm.TransactOpts, _pegToken, _feeIn, _feeOut, _supplyCap)
}

// Initialize is a paid mutator transaction binding the contract method 0x4ec81af1.
//
// Solidity: function initialize(address _pegToken, uint256 _feeIn, uint256 _feeOut, uint256 _supplyCap) returns()
func (_YalaPsm *YalaPsmTransactorSession) Initialize(_pegToken common.Address, _feeIn *big.Int, _feeOut *big.Int, _supplyCap *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.Initialize(&_YalaPsm.TransactOpts, _pegToken, _feeIn, _feeOut, _supplyCap)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_YalaPsm *YalaPsmTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _YalaPsm.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_YalaPsm *YalaPsmSession) Pause() (*types.Transaction, error) {
	return _YalaPsm.Contract.Pause(&_YalaPsm.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_YalaPsm *YalaPsmTransactorSession) Pause() (*types.Transaction, error) {
	return _YalaPsm.Contract.Pause(&_YalaPsm.TransactOpts)
}

// Sell is a paid mutator transaction binding the contract method 0xe4849b32.
//
// Solidity: function sell(uint256 amountDebtToken) returns(uint256 amountPegTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmTransactor) Sell(opts *bind.TransactOpts, amountDebtToken *big.Int) (*types.Transaction, error) {
	return _YalaPsm.contract.Transact(opts, "sell", amountDebtToken)
}

// Sell is a paid mutator transaction binding the contract method 0xe4849b32.
//
// Solidity: function sell(uint256 amountDebtToken) returns(uint256 amountPegTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmSession) Sell(amountDebtToken *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.Sell(&_YalaPsm.TransactOpts, amountDebtToken)
}

// Sell is a paid mutator transaction binding the contract method 0xe4849b32.
//
// Solidity: function sell(uint256 amountDebtToken) returns(uint256 amountPegTokenReceived, uint256 fee)
func (_YalaPsm *YalaPsmTransactorSession) Sell(amountDebtToken *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.Sell(&_YalaPsm.TransactOpts, amountDebtToken)
}

// SetFeeIn is a paid mutator transaction binding the contract method 0x55725d41.
//
// Solidity: function setFeeIn(uint256 _feeIn) returns()
func (_YalaPsm *YalaPsmTransactor) SetFeeIn(opts *bind.TransactOpts, _feeIn *big.Int) (*types.Transaction, error) {
	return _YalaPsm.contract.Transact(opts, "setFeeIn", _feeIn)
}

// SetFeeIn is a paid mutator transaction binding the contract method 0x55725d41.
//
// Solidity: function setFeeIn(uint256 _feeIn) returns()
func (_YalaPsm *YalaPsmSession) SetFeeIn(_feeIn *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.SetFeeIn(&_YalaPsm.TransactOpts, _feeIn)
}

// SetFeeIn is a paid mutator transaction binding the contract method 0x55725d41.
//
// Solidity: function setFeeIn(uint256 _feeIn) returns()
func (_YalaPsm *YalaPsmTransactorSession) SetFeeIn(_feeIn *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.SetFeeIn(&_YalaPsm.TransactOpts, _feeIn)
}

// SetFeeOut is a paid mutator transaction binding the contract method 0x42e8a972.
//
// Solidity: function setFeeOut(uint256 _feeOut) returns()
func (_YalaPsm *YalaPsmTransactor) SetFeeOut(opts *bind.TransactOpts, _feeOut *big.Int) (*types.Transaction, error) {
	return _YalaPsm.contract.Transact(opts, "setFeeOut", _feeOut)
}

// SetFeeOut is a paid mutator transaction binding the contract method 0x42e8a972.
//
// Solidity: function setFeeOut(uint256 _feeOut) returns()
func (_YalaPsm *YalaPsmSession) SetFeeOut(_feeOut *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.SetFeeOut(&_YalaPsm.TransactOpts, _feeOut)
}

// SetFeeOut is a paid mutator transaction binding the contract method 0x42e8a972.
//
// Solidity: function setFeeOut(uint256 _feeOut) returns()
func (_YalaPsm *YalaPsmTransactorSession) SetFeeOut(_feeOut *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.SetFeeOut(&_YalaPsm.TransactOpts, _feeOut)
}

// SetSupplyCap is a paid mutator transaction binding the contract method 0xb6a3f59a.
//
// Solidity: function setSupplyCap(uint256 _supplyCap) returns()
func (_YalaPsm *YalaPsmTransactor) SetSupplyCap(opts *bind.TransactOpts, _supplyCap *big.Int) (*types.Transaction, error) {
	return _YalaPsm.contract.Transact(opts, "setSupplyCap", _supplyCap)
}

// SetSupplyCap is a paid mutator transaction binding the contract method 0xb6a3f59a.
//
// Solidity: function setSupplyCap(uint256 _supplyCap) returns()
func (_YalaPsm *YalaPsmSession) SetSupplyCap(_supplyCap *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.SetSupplyCap(&_YalaPsm.TransactOpts, _supplyCap)
}

// SetSupplyCap is a paid mutator transaction binding the contract method 0xb6a3f59a.
//
// Solidity: function setSupplyCap(uint256 _supplyCap) returns()
func (_YalaPsm *YalaPsmTransactorSession) SetSupplyCap(_supplyCap *big.Int) (*types.Transaction, error) {
	return _YalaPsm.Contract.SetSupplyCap(&_YalaPsm.TransactOpts, _supplyCap)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_YalaPsm *YalaPsmTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _YalaPsm.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_YalaPsm *YalaPsmSession) Unpause() (*types.Transaction, error) {
	return _YalaPsm.Contract.Unpause(&_YalaPsm.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_YalaPsm *YalaPsmTransactorSession) Unpause() (*types.Transaction, error) {
	return _YalaPsm.Contract.Unpause(&_YalaPsm.TransactOpts)
}

// YalaPsmBuyIterator is returned from FilterBuy and is used to iterate over the raw logs and unpacked data for Buy events raised by the YalaPsm contract.
type YalaPsmBuyIterator struct {
	Event *YalaPsmBuy // Event containing the contract specifics and raw log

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
func (it *YalaPsmBuyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmBuy)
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
		it.Event = new(YalaPsmBuy)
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
func (it *YalaPsmBuyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmBuyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmBuy represents a Buy event raised by the YalaPsm contract.
type YalaPsmBuy struct {
	From            common.Address
	AmountDebtToken *big.Int
	AmountPegToken  *big.Int
	Fee             *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterBuy is a free log retrieval operation binding the contract event 0xbeae048c6d270d9469f86cf6e8fedda3c60ad770f16c24c9fc131c8e9a09101d.
//
// Solidity: event Buy(address from, uint256 amountDebtToken, uint256 amountPegToken, uint256 fee)
func (_YalaPsm *YalaPsmFilterer) FilterBuy(opts *bind.FilterOpts) (*YalaPsmBuyIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "Buy")
	if err != nil {
		return nil, err
	}
	return &YalaPsmBuyIterator{contract: _YalaPsm.contract, event: "Buy", logs: logs, sub: sub}, nil
}

// WatchBuy is a free log subscription operation binding the contract event 0xbeae048c6d270d9469f86cf6e8fedda3c60ad770f16c24c9fc131c8e9a09101d.
//
// Solidity: event Buy(address from, uint256 amountDebtToken, uint256 amountPegToken, uint256 fee)
func (_YalaPsm *YalaPsmFilterer) WatchBuy(opts *bind.WatchOpts, sink chan<- *YalaPsmBuy) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "Buy")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmBuy)
				if err := _YalaPsm.contract.UnpackLog(event, "Buy", log); err != nil {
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

// ParseBuy is a log parse operation binding the contract event 0xbeae048c6d270d9469f86cf6e8fedda3c60ad770f16c24c9fc131c8e9a09101d.
//
// Solidity: event Buy(address from, uint256 amountDebtToken, uint256 amountPegToken, uint256 fee)
func (_YalaPsm *YalaPsmFilterer) ParseBuy(log types.Log) (*YalaPsmBuy, error) {
	event := new(YalaPsmBuy)
	if err := _YalaPsm.contract.UnpackLog(event, "Buy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// YalaPsmDebtCeilingUpdatedIterator is returned from FilterDebtCeilingUpdated and is used to iterate over the raw logs and unpacked data for DebtCeilingUpdated events raised by the YalaPsm contract.
type YalaPsmDebtCeilingUpdatedIterator struct {
	Event *YalaPsmDebtCeilingUpdated // Event containing the contract specifics and raw log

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
func (it *YalaPsmDebtCeilingUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmDebtCeilingUpdated)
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
		it.Event = new(YalaPsmDebtCeilingUpdated)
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
func (it *YalaPsmDebtCeilingUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmDebtCeilingUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmDebtCeilingUpdated represents a DebtCeilingUpdated event raised by the YalaPsm contract.
type YalaPsmDebtCeilingUpdated struct {
	NewCeiling *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDebtCeilingUpdated is a free log retrieval operation binding the contract event 0xdd63b3dcdbebad734892f7c7a26d0f647fbc7eec973e0775f5229018ac4ab47a.
//
// Solidity: event DebtCeilingUpdated(uint256 newCeiling)
func (_YalaPsm *YalaPsmFilterer) FilterDebtCeilingUpdated(opts *bind.FilterOpts) (*YalaPsmDebtCeilingUpdatedIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "DebtCeilingUpdated")
	if err != nil {
		return nil, err
	}
	return &YalaPsmDebtCeilingUpdatedIterator{contract: _YalaPsm.contract, event: "DebtCeilingUpdated", logs: logs, sub: sub}, nil
}

// WatchDebtCeilingUpdated is a free log subscription operation binding the contract event 0xdd63b3dcdbebad734892f7c7a26d0f647fbc7eec973e0775f5229018ac4ab47a.
//
// Solidity: event DebtCeilingUpdated(uint256 newCeiling)
func (_YalaPsm *YalaPsmFilterer) WatchDebtCeilingUpdated(opts *bind.WatchOpts, sink chan<- *YalaPsmDebtCeilingUpdated) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "DebtCeilingUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmDebtCeilingUpdated)
				if err := _YalaPsm.contract.UnpackLog(event, "DebtCeilingUpdated", log); err != nil {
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

// ParseDebtCeilingUpdated is a log parse operation binding the contract event 0xdd63b3dcdbebad734892f7c7a26d0f647fbc7eec973e0775f5229018ac4ab47a.
//
// Solidity: event DebtCeilingUpdated(uint256 newCeiling)
func (_YalaPsm *YalaPsmFilterer) ParseDebtCeilingUpdated(log types.Log) (*YalaPsmDebtCeilingUpdated, error) {
	event := new(YalaPsmDebtCeilingUpdated)
	if err := _YalaPsm.contract.UnpackLog(event, "DebtCeilingUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// YalaPsmFeeInUpdatedIterator is returned from FilterFeeInUpdated and is used to iterate over the raw logs and unpacked data for FeeInUpdated events raised by the YalaPsm contract.
type YalaPsmFeeInUpdatedIterator struct {
	Event *YalaPsmFeeInUpdated // Event containing the contract specifics and raw log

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
func (it *YalaPsmFeeInUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmFeeInUpdated)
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
		it.Event = new(YalaPsmFeeInUpdated)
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
func (it *YalaPsmFeeInUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmFeeInUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmFeeInUpdated represents a FeeInUpdated event raised by the YalaPsm contract.
type YalaPsmFeeInUpdated struct {
	FeeIn *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterFeeInUpdated is a free log retrieval operation binding the contract event 0xff0820d4a966e720b42069d65760181a2e125c538830d790dd7162339c5d8a36.
//
// Solidity: event FeeInUpdated(uint256 feeIn)
func (_YalaPsm *YalaPsmFilterer) FilterFeeInUpdated(opts *bind.FilterOpts) (*YalaPsmFeeInUpdatedIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "FeeInUpdated")
	if err != nil {
		return nil, err
	}
	return &YalaPsmFeeInUpdatedIterator{contract: _YalaPsm.contract, event: "FeeInUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeInUpdated is a free log subscription operation binding the contract event 0xff0820d4a966e720b42069d65760181a2e125c538830d790dd7162339c5d8a36.
//
// Solidity: event FeeInUpdated(uint256 feeIn)
func (_YalaPsm *YalaPsmFilterer) WatchFeeInUpdated(opts *bind.WatchOpts, sink chan<- *YalaPsmFeeInUpdated) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "FeeInUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmFeeInUpdated)
				if err := _YalaPsm.contract.UnpackLog(event, "FeeInUpdated", log); err != nil {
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

// ParseFeeInUpdated is a log parse operation binding the contract event 0xff0820d4a966e720b42069d65760181a2e125c538830d790dd7162339c5d8a36.
//
// Solidity: event FeeInUpdated(uint256 feeIn)
func (_YalaPsm *YalaPsmFilterer) ParseFeeInUpdated(log types.Log) (*YalaPsmFeeInUpdated, error) {
	event := new(YalaPsmFeeInUpdated)
	if err := _YalaPsm.contract.UnpackLog(event, "FeeInUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// YalaPsmFeeOutUpdatedIterator is returned from FilterFeeOutUpdated and is used to iterate over the raw logs and unpacked data for FeeOutUpdated events raised by the YalaPsm contract.
type YalaPsmFeeOutUpdatedIterator struct {
	Event *YalaPsmFeeOutUpdated // Event containing the contract specifics and raw log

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
func (it *YalaPsmFeeOutUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmFeeOutUpdated)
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
		it.Event = new(YalaPsmFeeOutUpdated)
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
func (it *YalaPsmFeeOutUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmFeeOutUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmFeeOutUpdated represents a FeeOutUpdated event raised by the YalaPsm contract.
type YalaPsmFeeOutUpdated struct {
	FeeOut *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFeeOutUpdated is a free log retrieval operation binding the contract event 0xffe2d8ac27f6f13ca88b27974f94d4d42e33b14c98c3253eb28c6c0197bae292.
//
// Solidity: event FeeOutUpdated(uint256 feeOut)
func (_YalaPsm *YalaPsmFilterer) FilterFeeOutUpdated(opts *bind.FilterOpts) (*YalaPsmFeeOutUpdatedIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "FeeOutUpdated")
	if err != nil {
		return nil, err
	}
	return &YalaPsmFeeOutUpdatedIterator{contract: _YalaPsm.contract, event: "FeeOutUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeOutUpdated is a free log subscription operation binding the contract event 0xffe2d8ac27f6f13ca88b27974f94d4d42e33b14c98c3253eb28c6c0197bae292.
//
// Solidity: event FeeOutUpdated(uint256 feeOut)
func (_YalaPsm *YalaPsmFilterer) WatchFeeOutUpdated(opts *bind.WatchOpts, sink chan<- *YalaPsmFeeOutUpdated) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "FeeOutUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmFeeOutUpdated)
				if err := _YalaPsm.contract.UnpackLog(event, "FeeOutUpdated", log); err != nil {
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

// ParseFeeOutUpdated is a log parse operation binding the contract event 0xffe2d8ac27f6f13ca88b27974f94d4d42e33b14c98c3253eb28c6c0197bae292.
//
// Solidity: event FeeOutUpdated(uint256 feeOut)
func (_YalaPsm *YalaPsmFilterer) ParseFeeOutUpdated(log types.Log) (*YalaPsmFeeOutUpdated, error) {
	event := new(YalaPsmFeeOutUpdated)
	if err := _YalaPsm.contract.UnpackLog(event, "FeeOutUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// YalaPsmPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the YalaPsm contract.
type YalaPsmPausedIterator struct {
	Event *YalaPsmPaused // Event containing the contract specifics and raw log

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
func (it *YalaPsmPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmPaused)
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
		it.Event = new(YalaPsmPaused)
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
func (it *YalaPsmPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmPaused represents a Paused event raised by the YalaPsm contract.
type YalaPsmPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_YalaPsm *YalaPsmFilterer) FilterPaused(opts *bind.FilterOpts) (*YalaPsmPausedIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &YalaPsmPausedIterator{contract: _YalaPsm.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_YalaPsm *YalaPsmFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *YalaPsmPaused) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmPaused)
				if err := _YalaPsm.contract.UnpackLog(event, "Paused", log); err != nil {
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

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_YalaPsm *YalaPsmFilterer) ParsePaused(log types.Log) (*YalaPsmPaused, error) {
	event := new(YalaPsmPaused)
	if err := _YalaPsm.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// YalaPsmPegTokenUpdatedIterator is returned from FilterPegTokenUpdated and is used to iterate over the raw logs and unpacked data for PegTokenUpdated events raised by the YalaPsm contract.
type YalaPsmPegTokenUpdatedIterator struct {
	Event *YalaPsmPegTokenUpdated // Event containing the contract specifics and raw log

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
func (it *YalaPsmPegTokenUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmPegTokenUpdated)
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
		it.Event = new(YalaPsmPegTokenUpdated)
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
func (it *YalaPsmPegTokenUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmPegTokenUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmPegTokenUpdated represents a PegTokenUpdated event raised by the YalaPsm contract.
type YalaPsmPegTokenUpdated struct {
	PegToken common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterPegTokenUpdated is a free log retrieval operation binding the contract event 0x7c6647cd6bcbaeac4e13108bb4749ea91102cf87f3bfd1ba7747064a05bec615.
//
// Solidity: event PegTokenUpdated(address pegToken)
func (_YalaPsm *YalaPsmFilterer) FilterPegTokenUpdated(opts *bind.FilterOpts) (*YalaPsmPegTokenUpdatedIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "PegTokenUpdated")
	if err != nil {
		return nil, err
	}
	return &YalaPsmPegTokenUpdatedIterator{contract: _YalaPsm.contract, event: "PegTokenUpdated", logs: logs, sub: sub}, nil
}

// WatchPegTokenUpdated is a free log subscription operation binding the contract event 0x7c6647cd6bcbaeac4e13108bb4749ea91102cf87f3bfd1ba7747064a05bec615.
//
// Solidity: event PegTokenUpdated(address pegToken)
func (_YalaPsm *YalaPsmFilterer) WatchPegTokenUpdated(opts *bind.WatchOpts, sink chan<- *YalaPsmPegTokenUpdated) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "PegTokenUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmPegTokenUpdated)
				if err := _YalaPsm.contract.UnpackLog(event, "PegTokenUpdated", log); err != nil {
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

// ParsePegTokenUpdated is a log parse operation binding the contract event 0x7c6647cd6bcbaeac4e13108bb4749ea91102cf87f3bfd1ba7747064a05bec615.
//
// Solidity: event PegTokenUpdated(address pegToken)
func (_YalaPsm *YalaPsmFilterer) ParsePegTokenUpdated(log types.Log) (*YalaPsmPegTokenUpdated, error) {
	event := new(YalaPsmPegTokenUpdated)
	if err := _YalaPsm.contract.UnpackLog(event, "PegTokenUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// YalaPsmSellIterator is returned from FilterSell and is used to iterate over the raw logs and unpacked data for Sell events raised by the YalaPsm contract.
type YalaPsmSellIterator struct {
	Event *YalaPsmSell // Event containing the contract specifics and raw log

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
func (it *YalaPsmSellIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmSell)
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
		it.Event = new(YalaPsmSell)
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
func (it *YalaPsmSellIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmSellIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmSell represents a Sell event raised by the YalaPsm contract.
type YalaPsmSell struct {
	From            common.Address
	AmountDebtToken *big.Int
	AmountPegToken  *big.Int
	Fee             *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSell is a free log retrieval operation binding the contract event 0x846c37eef631e0943682d87352ec117c20008eb7f425c9b85ac011a6d4774cc0.
//
// Solidity: event Sell(address from, uint256 amountDebtToken, uint256 amountPegToken, uint256 fee)
func (_YalaPsm *YalaPsmFilterer) FilterSell(opts *bind.FilterOpts) (*YalaPsmSellIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "Sell")
	if err != nil {
		return nil, err
	}
	return &YalaPsmSellIterator{contract: _YalaPsm.contract, event: "Sell", logs: logs, sub: sub}, nil
}

// WatchSell is a free log subscription operation binding the contract event 0x846c37eef631e0943682d87352ec117c20008eb7f425c9b85ac011a6d4774cc0.
//
// Solidity: event Sell(address from, uint256 amountDebtToken, uint256 amountPegToken, uint256 fee)
func (_YalaPsm *YalaPsmFilterer) WatchSell(opts *bind.WatchOpts, sink chan<- *YalaPsmSell) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "Sell")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmSell)
				if err := _YalaPsm.contract.UnpackLog(event, "Sell", log); err != nil {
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

// ParseSell is a log parse operation binding the contract event 0x846c37eef631e0943682d87352ec117c20008eb7f425c9b85ac011a6d4774cc0.
//
// Solidity: event Sell(address from, uint256 amountDebtToken, uint256 amountPegToken, uint256 fee)
func (_YalaPsm *YalaPsmFilterer) ParseSell(log types.Log) (*YalaPsmSell, error) {
	event := new(YalaPsmSell)
	if err := _YalaPsm.contract.UnpackLog(event, "Sell", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// YalaPsmSupplyCapUpdatedIterator is returned from FilterSupplyCapUpdated and is used to iterate over the raw logs and unpacked data for SupplyCapUpdated events raised by the YalaPsm contract.
type YalaPsmSupplyCapUpdatedIterator struct {
	Event *YalaPsmSupplyCapUpdated // Event containing the contract specifics and raw log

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
func (it *YalaPsmSupplyCapUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmSupplyCapUpdated)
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
		it.Event = new(YalaPsmSupplyCapUpdated)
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
func (it *YalaPsmSupplyCapUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmSupplyCapUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmSupplyCapUpdated represents a SupplyCapUpdated event raised by the YalaPsm contract.
type YalaPsmSupplyCapUpdated struct {
	NewCap *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSupplyCapUpdated is a free log retrieval operation binding the contract event 0x4e44c8be34d12f1b7f56b13b4bbe97e64ca37a91916f86c73412da80c21748e2.
//
// Solidity: event SupplyCapUpdated(uint256 newCap)
func (_YalaPsm *YalaPsmFilterer) FilterSupplyCapUpdated(opts *bind.FilterOpts) (*YalaPsmSupplyCapUpdatedIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "SupplyCapUpdated")
	if err != nil {
		return nil, err
	}
	return &YalaPsmSupplyCapUpdatedIterator{contract: _YalaPsm.contract, event: "SupplyCapUpdated", logs: logs, sub: sub}, nil
}

// WatchSupplyCapUpdated is a free log subscription operation binding the contract event 0x4e44c8be34d12f1b7f56b13b4bbe97e64ca37a91916f86c73412da80c21748e2.
//
// Solidity: event SupplyCapUpdated(uint256 newCap)
func (_YalaPsm *YalaPsmFilterer) WatchSupplyCapUpdated(opts *bind.WatchOpts, sink chan<- *YalaPsmSupplyCapUpdated) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "SupplyCapUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmSupplyCapUpdated)
				if err := _YalaPsm.contract.UnpackLog(event, "SupplyCapUpdated", log); err != nil {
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

// ParseSupplyCapUpdated is a log parse operation binding the contract event 0x4e44c8be34d12f1b7f56b13b4bbe97e64ca37a91916f86c73412da80c21748e2.
//
// Solidity: event SupplyCapUpdated(uint256 newCap)
func (_YalaPsm *YalaPsmFilterer) ParseSupplyCapUpdated(log types.Log) (*YalaPsmSupplyCapUpdated, error) {
	event := new(YalaPsmSupplyCapUpdated)
	if err := _YalaPsm.contract.UnpackLog(event, "SupplyCapUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// YalaPsmUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the YalaPsm contract.
type YalaPsmUnpausedIterator struct {
	Event *YalaPsmUnpaused // Event containing the contract specifics and raw log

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
func (it *YalaPsmUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(YalaPsmUnpaused)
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
		it.Event = new(YalaPsmUnpaused)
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
func (it *YalaPsmUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *YalaPsmUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// YalaPsmUnpaused represents a Unpaused event raised by the YalaPsm contract.
type YalaPsmUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_YalaPsm *YalaPsmFilterer) FilterUnpaused(opts *bind.FilterOpts) (*YalaPsmUnpausedIterator, error) {

	logs, sub, err := _YalaPsm.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &YalaPsmUnpausedIterator{contract: _YalaPsm.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_YalaPsm *YalaPsmFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *YalaPsmUnpaused) (event.Subscription, error) {

	logs, sub, err := _YalaPsm.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(YalaPsmUnpaused)
				if err := _YalaPsm.contract.UnpackLog(event, "Unpaused", log); err != nil {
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

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_YalaPsm *YalaPsmFilterer) ParseUnpaused(log types.Log) (*YalaPsmUnpaused, error) {
	event := new(YalaPsmUnpaused)
	if err := _YalaPsm.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
