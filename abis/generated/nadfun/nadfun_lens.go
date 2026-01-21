// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package nadfun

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

// NadFunLensMetaData contains all meta data concerning the NadFunLens contract.
var NadFunLensMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"availableBuyTokens\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"availableBuyToken\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"requiredMonAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getAmountIn\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amountOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_isBuy\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[{\"name\":\"router\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amountIn\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getAmountOut\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_amountIn\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"_isBuy\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[{\"name\":\"router\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"amountOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getInitialBuyAmountOut\",\"inputs\":[{\"name\":\"_amountIn\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"amountOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getProgress\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"progress\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isGraduated\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"isGraduated\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isLocked\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"isLocked\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"}]",
}

// NadFunLensABI is the input ABI used to generate the binding from.
// Deprecated: Use NadFunLensMetaData.ABI instead.
var NadFunLensABI = NadFunLensMetaData.ABI

// NadFunLens is an auto generated Go binding around an Ethereum contract.
type NadFunLens struct {
	NadFunLensCaller     // Read-only binding to the contract
	NadFunLensTransactor // Write-only binding to the contract
	NadFunLensFilterer   // Log filterer for contract events
}

// NadFunLensCaller is an auto generated read-only Go binding around an Ethereum contract.
type NadFunLensCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunLensTransactor is an auto generated write-only Go binding around an Ethereum contract.
type NadFunLensTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunLensFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type NadFunLensFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// NadFunLensSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type NadFunLensSession struct {
	Contract     *NadFunLens       // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// NadFunLensCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type NadFunLensCallerSession struct {
	Contract *NadFunLensCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts     // Call options to use throughout this session
}

// NadFunLensTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type NadFunLensTransactorSession struct {
	Contract     *NadFunLensTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// NadFunLensRaw is an auto generated low-level Go binding around an Ethereum contract.
type NadFunLensRaw struct {
	Contract *NadFunLens // Generic contract binding to access the raw methods on
}

// NadFunLensCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type NadFunLensCallerRaw struct {
	Contract *NadFunLensCaller // Generic read-only contract binding to access the raw methods on
}

// NadFunLensTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type NadFunLensTransactorRaw struct {
	Contract *NadFunLensTransactor // Generic write-only contract binding to access the raw methods on
}

// NewNadFunLens creates a new instance of NadFunLens, bound to a specific deployed contract.
func NewNadFunLens(address common.Address, backend bind.ContractBackend) (*NadFunLens, error) {
	contract, err := bindNadFunLens(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &NadFunLens{NadFunLensCaller: NadFunLensCaller{contract: contract}, NadFunLensTransactor: NadFunLensTransactor{contract: contract}, NadFunLensFilterer: NadFunLensFilterer{contract: contract}}, nil
}

// NewNadFunLensCaller creates a new read-only instance of NadFunLens, bound to a specific deployed contract.
func NewNadFunLensCaller(address common.Address, caller bind.ContractCaller) (*NadFunLensCaller, error) {
	contract, err := bindNadFunLens(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &NadFunLensCaller{contract: contract}, nil
}

// NewNadFunLensTransactor creates a new write-only instance of NadFunLens, bound to a specific deployed contract.
func NewNadFunLensTransactor(address common.Address, transactor bind.ContractTransactor) (*NadFunLensTransactor, error) {
	contract, err := bindNadFunLens(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &NadFunLensTransactor{contract: contract}, nil
}

// NewNadFunLensFilterer creates a new log filterer instance of NadFunLens, bound to a specific deployed contract.
func NewNadFunLensFilterer(address common.Address, filterer bind.ContractFilterer) (*NadFunLensFilterer, error) {
	contract, err := bindNadFunLens(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &NadFunLensFilterer{contract: contract}, nil
}

// bindNadFunLens binds a generic wrapper to an already deployed contract.
func bindNadFunLens(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := NadFunLensMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NadFunLens *NadFunLensRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NadFunLens.Contract.NadFunLensCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NadFunLens *NadFunLensRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NadFunLens.Contract.NadFunLensTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NadFunLens *NadFunLensRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NadFunLens.Contract.NadFunLensTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_NadFunLens *NadFunLensCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _NadFunLens.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_NadFunLens *NadFunLensTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _NadFunLens.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_NadFunLens *NadFunLensTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _NadFunLens.Contract.contract.Transact(opts, method, params...)
}

// AvailableBuyTokens is a free data retrieval call binding the contract method 0x0924e219.
//
// Solidity: function availableBuyTokens(address _token) view returns(uint256 availableBuyToken, uint256 requiredMonAmount)
func (_NadFunLens *NadFunLensCaller) AvailableBuyTokens(opts *bind.CallOpts, _token common.Address) (struct {
	AvailableBuyToken *big.Int
	RequiredMonAmount *big.Int
}, error) {
	var out []interface{}
	err := _NadFunLens.contract.Call(opts, &out, "availableBuyTokens", _token)

	outstruct := new(struct {
		AvailableBuyToken *big.Int
		RequiredMonAmount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AvailableBuyToken = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.RequiredMonAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// AvailableBuyTokens is a free data retrieval call binding the contract method 0x0924e219.
//
// Solidity: function availableBuyTokens(address _token) view returns(uint256 availableBuyToken, uint256 requiredMonAmount)
func (_NadFunLens *NadFunLensSession) AvailableBuyTokens(_token common.Address) (struct {
	AvailableBuyToken *big.Int
	RequiredMonAmount *big.Int
}, error) {
	return _NadFunLens.Contract.AvailableBuyTokens(&_NadFunLens.CallOpts, _token)
}

// AvailableBuyTokens is a free data retrieval call binding the contract method 0x0924e219.
//
// Solidity: function availableBuyTokens(address _token) view returns(uint256 availableBuyToken, uint256 requiredMonAmount)
func (_NadFunLens *NadFunLensCallerSession) AvailableBuyTokens(_token common.Address) (struct {
	AvailableBuyToken *big.Int
	RequiredMonAmount *big.Int
}, error) {
	return _NadFunLens.Contract.AvailableBuyTokens(&_NadFunLens.CallOpts, _token)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x4cdedfe4.
//
// Solidity: function getAmountIn(address _token, uint256 _amountOut, bool _isBuy) view returns(address router, uint256 amountIn)
func (_NadFunLens *NadFunLensCaller) GetAmountIn(opts *bind.CallOpts, _token common.Address, _amountOut *big.Int, _isBuy bool) (struct {
	Router   common.Address
	AmountIn *big.Int
}, error) {
	var out []interface{}
	err := _NadFunLens.contract.Call(opts, &out, "getAmountIn", _token, _amountOut, _isBuy)

	outstruct := new(struct {
		Router   common.Address
		AmountIn *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Router = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.AmountIn = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetAmountIn is a free data retrieval call binding the contract method 0x4cdedfe4.
//
// Solidity: function getAmountIn(address _token, uint256 _amountOut, bool _isBuy) view returns(address router, uint256 amountIn)
func (_NadFunLens *NadFunLensSession) GetAmountIn(_token common.Address, _amountOut *big.Int, _isBuy bool) (struct {
	Router   common.Address
	AmountIn *big.Int
}, error) {
	return _NadFunLens.Contract.GetAmountIn(&_NadFunLens.CallOpts, _token, _amountOut, _isBuy)
}

// GetAmountIn is a free data retrieval call binding the contract method 0x4cdedfe4.
//
// Solidity: function getAmountIn(address _token, uint256 _amountOut, bool _isBuy) view returns(address router, uint256 amountIn)
func (_NadFunLens *NadFunLensCallerSession) GetAmountIn(_token common.Address, _amountOut *big.Int, _isBuy bool) (struct {
	Router   common.Address
	AmountIn *big.Int
}, error) {
	return _NadFunLens.Contract.GetAmountIn(&_NadFunLens.CallOpts, _token, _amountOut, _isBuy)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xf2d65617.
//
// Solidity: function getAmountOut(address _token, uint256 _amountIn, bool _isBuy) view returns(address router, uint256 amountOut)
func (_NadFunLens *NadFunLensCaller) GetAmountOut(opts *bind.CallOpts, _token common.Address, _amountIn *big.Int, _isBuy bool) (struct {
	Router    common.Address
	AmountOut *big.Int
}, error) {
	var out []interface{}
	err := _NadFunLens.contract.Call(opts, &out, "getAmountOut", _token, _amountIn, _isBuy)

	outstruct := new(struct {
		Router    common.Address
		AmountOut *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Router = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.AmountOut = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0xf2d65617.
//
// Solidity: function getAmountOut(address _token, uint256 _amountIn, bool _isBuy) view returns(address router, uint256 amountOut)
func (_NadFunLens *NadFunLensSession) GetAmountOut(_token common.Address, _amountIn *big.Int, _isBuy bool) (struct {
	Router    common.Address
	AmountOut *big.Int
}, error) {
	return _NadFunLens.Contract.GetAmountOut(&_NadFunLens.CallOpts, _token, _amountIn, _isBuy)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xf2d65617.
//
// Solidity: function getAmountOut(address _token, uint256 _amountIn, bool _isBuy) view returns(address router, uint256 amountOut)
func (_NadFunLens *NadFunLensCallerSession) GetAmountOut(_token common.Address, _amountIn *big.Int, _isBuy bool) (struct {
	Router    common.Address
	AmountOut *big.Int
}, error) {
	return _NadFunLens.Contract.GetAmountOut(&_NadFunLens.CallOpts, _token, _amountIn, _isBuy)
}

// GetInitialBuyAmountOut is a free data retrieval call binding the contract method 0x538d8b8b.
//
// Solidity: function getInitialBuyAmountOut(uint256 _amountIn) view returns(uint256 amountOut)
func (_NadFunLens *NadFunLensCaller) GetInitialBuyAmountOut(opts *bind.CallOpts, _amountIn *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _NadFunLens.contract.Call(opts, &out, "getInitialBuyAmountOut", _amountIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetInitialBuyAmountOut is a free data retrieval call binding the contract method 0x538d8b8b.
//
// Solidity: function getInitialBuyAmountOut(uint256 _amountIn) view returns(uint256 amountOut)
func (_NadFunLens *NadFunLensSession) GetInitialBuyAmountOut(_amountIn *big.Int) (*big.Int, error) {
	return _NadFunLens.Contract.GetInitialBuyAmountOut(&_NadFunLens.CallOpts, _amountIn)
}

// GetInitialBuyAmountOut is a free data retrieval call binding the contract method 0x538d8b8b.
//
// Solidity: function getInitialBuyAmountOut(uint256 _amountIn) view returns(uint256 amountOut)
func (_NadFunLens *NadFunLensCallerSession) GetInitialBuyAmountOut(_amountIn *big.Int) (*big.Int, error) {
	return _NadFunLens.Contract.GetInitialBuyAmountOut(&_NadFunLens.CallOpts, _amountIn)
}

// GetProgress is a free data retrieval call binding the contract method 0xaef76501.
//
// Solidity: function getProgress(address _token) view returns(uint256 progress)
func (_NadFunLens *NadFunLensCaller) GetProgress(opts *bind.CallOpts, _token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _NadFunLens.contract.Call(opts, &out, "getProgress", _token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetProgress is a free data retrieval call binding the contract method 0xaef76501.
//
// Solidity: function getProgress(address _token) view returns(uint256 progress)
func (_NadFunLens *NadFunLensSession) GetProgress(_token common.Address) (*big.Int, error) {
	return _NadFunLens.Contract.GetProgress(&_NadFunLens.CallOpts, _token)
}

// GetProgress is a free data retrieval call binding the contract method 0xaef76501.
//
// Solidity: function getProgress(address _token) view returns(uint256 progress)
func (_NadFunLens *NadFunLensCallerSession) GetProgress(_token common.Address) (*big.Int, error) {
	return _NadFunLens.Contract.GetProgress(&_NadFunLens.CallOpts, _token)
}

// IsGraduated is a free data retrieval call binding the contract method 0x68a4c8b7.
//
// Solidity: function isGraduated(address _token) view returns(bool isGraduated)
func (_NadFunLens *NadFunLensCaller) IsGraduated(opts *bind.CallOpts, _token common.Address) (bool, error) {
	var out []interface{}
	err := _NadFunLens.contract.Call(opts, &out, "isGraduated", _token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsGraduated is a free data retrieval call binding the contract method 0x68a4c8b7.
//
// Solidity: function isGraduated(address _token) view returns(bool isGraduated)
func (_NadFunLens *NadFunLensSession) IsGraduated(_token common.Address) (bool, error) {
	return _NadFunLens.Contract.IsGraduated(&_NadFunLens.CallOpts, _token)
}

// IsGraduated is a free data retrieval call binding the contract method 0x68a4c8b7.
//
// Solidity: function isGraduated(address _token) view returns(bool isGraduated)
func (_NadFunLens *NadFunLensCallerSession) IsGraduated(_token common.Address) (bool, error) {
	return _NadFunLens.Contract.IsGraduated(&_NadFunLens.CallOpts, _token)
}

// IsLocked is a free data retrieval call binding the contract method 0x4a4fbeec.
//
// Solidity: function isLocked(address _token) view returns(bool isLocked)
func (_NadFunLens *NadFunLensCaller) IsLocked(opts *bind.CallOpts, _token common.Address) (bool, error) {
	var out []interface{}
	err := _NadFunLens.contract.Call(opts, &out, "isLocked", _token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsLocked is a free data retrieval call binding the contract method 0x4a4fbeec.
//
// Solidity: function isLocked(address _token) view returns(bool isLocked)
func (_NadFunLens *NadFunLensSession) IsLocked(_token common.Address) (bool, error) {
	return _NadFunLens.Contract.IsLocked(&_NadFunLens.CallOpts, _token)
}

// IsLocked is a free data retrieval call binding the contract method 0x4a4fbeec.
//
// Solidity: function isLocked(address _token) view returns(bool isLocked)
func (_NadFunLens *NadFunLensCallerSession) IsLocked(_token common.Address) (bool, error) {
	return _NadFunLens.Contract.IsLocked(&_NadFunLens.CallOpts, _token)
}
