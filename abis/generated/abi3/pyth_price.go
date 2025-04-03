// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package abi3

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

// PythPriceMetaData contains all meta data concerning the PythPrice contract.
var PythPriceMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pyth\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_priceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"__decimals\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"__inputDecimals\",\"type\":\"uint8\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"description\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"getAnswer\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint80\",\"name\":\"_roundId\",\"type\":\"uint80\"}],\"name\":\"getRoundData\",\"outputs\":[{\"internalType\":\"uint80\",\"name\":\"roundId\",\"type\":\"uint80\"},{\"internalType\":\"int256\",\"name\":\"answer\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"startedAt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"updatedAt\",\"type\":\"uint256\"},{\"internalType\":\"uint80\",\"name\":\"answeredInRound\",\"type\":\"uint80\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"getTimestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestAnswer\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestRound\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestRoundData\",\"outputs\":[{\"internalType\":\"uint80\",\"name\":\"roundId\",\"type\":\"uint80\"},{\"internalType\":\"int256\",\"name\":\"answer\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"startedAt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"updatedAt\",\"type\":\"uint256\"},{\"internalType\":\"uint80\",\"name\":\"answeredInRound\",\"type\":\"uint80\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestTimestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pyth\",\"outputs\":[{\"internalType\":\"contractIPyth\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"priceUpdateData\",\"type\":\"bytes[]\"}],\"name\":\"updateFeeds\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"publishTime\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"int64\",\"name\":\"price\",\"type\":\"int64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"conf\",\"type\":\"uint64\"}],\"name\":\"PriceFeedUpdate\",\"type\":\"event\"}]",
}

// PythPriceABI is the input ABI used to generate the binding from.
// Deprecated: Use PythPriceMetaData.ABI instead.
var PythPriceABI = PythPriceMetaData.ABI

// PythPrice is an auto generated Go binding around an Ethereum contract.
type PythPrice struct {
	PythPriceCaller     // Read-only binding to the contract
	PythPriceTransactor // Write-only binding to the contract
	PythPriceFilterer   // Log filterer for contract events
}

// PythPriceCaller is an auto generated read-only Go binding around an Ethereum contract.
type PythPriceCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PythPriceTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PythPriceTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PythPriceFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PythPriceFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PythPriceSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PythPriceSession struct {
	Contract     *PythPrice        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PythPriceCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PythPriceCallerSession struct {
	Contract *PythPriceCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// PythPriceTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PythPriceTransactorSession struct {
	Contract     *PythPriceTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// PythPriceRaw is an auto generated low-level Go binding around an Ethereum contract.
type PythPriceRaw struct {
	Contract *PythPrice // Generic contract binding to access the raw methods on
}

// PythPriceCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PythPriceCallerRaw struct {
	Contract *PythPriceCaller // Generic read-only contract binding to access the raw methods on
}

// PythPriceTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PythPriceTransactorRaw struct {
	Contract *PythPriceTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPythPrice creates a new instance of PythPrice, bound to a specific deployed contract.
func NewPythPrice(address common.Address, backend bind.ContractBackend) (*PythPrice, error) {
	contract, err := bindPythPrice(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PythPrice{PythPriceCaller: PythPriceCaller{contract: contract}, PythPriceTransactor: PythPriceTransactor{contract: contract}, PythPriceFilterer: PythPriceFilterer{contract: contract}}, nil
}

// NewPythPriceCaller creates a new read-only instance of PythPrice, bound to a specific deployed contract.
func NewPythPriceCaller(address common.Address, caller bind.ContractCaller) (*PythPriceCaller, error) {
	contract, err := bindPythPrice(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PythPriceCaller{contract: contract}, nil
}

// NewPythPriceTransactor creates a new write-only instance of PythPrice, bound to a specific deployed contract.
func NewPythPriceTransactor(address common.Address, transactor bind.ContractTransactor) (*PythPriceTransactor, error) {
	contract, err := bindPythPrice(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PythPriceTransactor{contract: contract}, nil
}

// NewPythPriceFilterer creates a new log filterer instance of PythPrice, bound to a specific deployed contract.
func NewPythPriceFilterer(address common.Address, filterer bind.ContractFilterer) (*PythPriceFilterer, error) {
	contract, err := bindPythPrice(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PythPriceFilterer{contract: contract}, nil
}

// bindPythPrice binds a generic wrapper to an already deployed contract.
func bindPythPrice(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PythPriceMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PythPrice *PythPriceRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PythPrice.Contract.PythPriceCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PythPrice *PythPriceRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PythPrice.Contract.PythPriceTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PythPrice *PythPriceRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PythPrice.Contract.PythPriceTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PythPrice *PythPriceCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PythPrice.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PythPrice *PythPriceTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PythPrice.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PythPrice *PythPriceTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PythPrice.Contract.contract.Transact(opts, method, params...)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PythPrice *PythPriceCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PythPrice *PythPriceSession) Decimals() (uint8, error) {
	return _PythPrice.Contract.Decimals(&_PythPrice.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PythPrice *PythPriceCallerSession) Decimals() (uint8, error) {
	return _PythPrice.Contract.Decimals(&_PythPrice.CallOpts)
}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() pure returns(string)
func (_PythPrice *PythPriceCaller) Description(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "description")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() pure returns(string)
func (_PythPrice *PythPriceSession) Description() (string, error) {
	return _PythPrice.Contract.Description(&_PythPrice.CallOpts)
}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() pure returns(string)
func (_PythPrice *PythPriceCallerSession) Description() (string, error) {
	return _PythPrice.Contract.Description(&_PythPrice.CallOpts)
}

// GetAnswer is a free data retrieval call binding the contract method 0xb5ab58dc.
//
// Solidity: function getAnswer(uint256 ) view returns(int256)
func (_PythPrice *PythPriceCaller) GetAnswer(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "getAnswer", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAnswer is a free data retrieval call binding the contract method 0xb5ab58dc.
//
// Solidity: function getAnswer(uint256 ) view returns(int256)
func (_PythPrice *PythPriceSession) GetAnswer(arg0 *big.Int) (*big.Int, error) {
	return _PythPrice.Contract.GetAnswer(&_PythPrice.CallOpts, arg0)
}

// GetAnswer is a free data retrieval call binding the contract method 0xb5ab58dc.
//
// Solidity: function getAnswer(uint256 ) view returns(int256)
func (_PythPrice *PythPriceCallerSession) GetAnswer(arg0 *big.Int) (*big.Int, error) {
	return _PythPrice.Contract.GetAnswer(&_PythPrice.CallOpts, arg0)
}

// GetRoundData is a free data retrieval call binding the contract method 0x9a6fc8f5.
//
// Solidity: function getRoundData(uint80 _roundId) view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythPrice *PythPriceCaller) GetRoundData(opts *bind.CallOpts, _roundId *big.Int) (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "getRoundData", _roundId)

	outstruct := new(struct {
		RoundId         *big.Int
		Answer          *big.Int
		StartedAt       *big.Int
		UpdatedAt       *big.Int
		AnsweredInRound *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.RoundId = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Answer = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.StartedAt = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.UpdatedAt = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.AnsweredInRound = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetRoundData is a free data retrieval call binding the contract method 0x9a6fc8f5.
//
// Solidity: function getRoundData(uint80 _roundId) view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythPrice *PythPriceSession) GetRoundData(_roundId *big.Int) (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	return _PythPrice.Contract.GetRoundData(&_PythPrice.CallOpts, _roundId)
}

// GetRoundData is a free data retrieval call binding the contract method 0x9a6fc8f5.
//
// Solidity: function getRoundData(uint80 _roundId) view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythPrice *PythPriceCallerSession) GetRoundData(_roundId *big.Int) (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	return _PythPrice.Contract.GetRoundData(&_PythPrice.CallOpts, _roundId)
}

// GetTimestamp is a free data retrieval call binding the contract method 0xb633620c.
//
// Solidity: function getTimestamp(uint256 ) view returns(uint256)
func (_PythPrice *PythPriceCaller) GetTimestamp(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "getTimestamp", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTimestamp is a free data retrieval call binding the contract method 0xb633620c.
//
// Solidity: function getTimestamp(uint256 ) view returns(uint256)
func (_PythPrice *PythPriceSession) GetTimestamp(arg0 *big.Int) (*big.Int, error) {
	return _PythPrice.Contract.GetTimestamp(&_PythPrice.CallOpts, arg0)
}

// GetTimestamp is a free data retrieval call binding the contract method 0xb633620c.
//
// Solidity: function getTimestamp(uint256 ) view returns(uint256)
func (_PythPrice *PythPriceCallerSession) GetTimestamp(arg0 *big.Int) (*big.Int, error) {
	return _PythPrice.Contract.GetTimestamp(&_PythPrice.CallOpts, arg0)
}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_PythPrice *PythPriceCaller) LatestAnswer(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "latestAnswer")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_PythPrice *PythPriceSession) LatestAnswer() (*big.Int, error) {
	return _PythPrice.Contract.LatestAnswer(&_PythPrice.CallOpts)
}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_PythPrice *PythPriceCallerSession) LatestAnswer() (*big.Int, error) {
	return _PythPrice.Contract.LatestAnswer(&_PythPrice.CallOpts)
}

// LatestRound is a free data retrieval call binding the contract method 0x668a0f02.
//
// Solidity: function latestRound() view returns(uint256)
func (_PythPrice *PythPriceCaller) LatestRound(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "latestRound")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LatestRound is a free data retrieval call binding the contract method 0x668a0f02.
//
// Solidity: function latestRound() view returns(uint256)
func (_PythPrice *PythPriceSession) LatestRound() (*big.Int, error) {
	return _PythPrice.Contract.LatestRound(&_PythPrice.CallOpts)
}

// LatestRound is a free data retrieval call binding the contract method 0x668a0f02.
//
// Solidity: function latestRound() view returns(uint256)
func (_PythPrice *PythPriceCallerSession) LatestRound() (*big.Int, error) {
	return _PythPrice.Contract.LatestRound(&_PythPrice.CallOpts)
}

// LatestRoundData is a free data retrieval call binding the contract method 0xfeaf968c.
//
// Solidity: function latestRoundData() view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythPrice *PythPriceCaller) LatestRoundData(opts *bind.CallOpts) (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "latestRoundData")

	outstruct := new(struct {
		RoundId         *big.Int
		Answer          *big.Int
		StartedAt       *big.Int
		UpdatedAt       *big.Int
		AnsweredInRound *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.RoundId = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Answer = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.StartedAt = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.UpdatedAt = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.AnsweredInRound = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// LatestRoundData is a free data retrieval call binding the contract method 0xfeaf968c.
//
// Solidity: function latestRoundData() view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythPrice *PythPriceSession) LatestRoundData() (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	return _PythPrice.Contract.LatestRoundData(&_PythPrice.CallOpts)
}

// LatestRoundData is a free data retrieval call binding the contract method 0xfeaf968c.
//
// Solidity: function latestRoundData() view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythPrice *PythPriceCallerSession) LatestRoundData() (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	return _PythPrice.Contract.LatestRoundData(&_PythPrice.CallOpts)
}

// LatestTimestamp is a free data retrieval call binding the contract method 0x8205bf6a.
//
// Solidity: function latestTimestamp() view returns(uint256)
func (_PythPrice *PythPriceCaller) LatestTimestamp(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "latestTimestamp")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LatestTimestamp is a free data retrieval call binding the contract method 0x8205bf6a.
//
// Solidity: function latestTimestamp() view returns(uint256)
func (_PythPrice *PythPriceSession) LatestTimestamp() (*big.Int, error) {
	return _PythPrice.Contract.LatestTimestamp(&_PythPrice.CallOpts)
}

// LatestTimestamp is a free data retrieval call binding the contract method 0x8205bf6a.
//
// Solidity: function latestTimestamp() view returns(uint256)
func (_PythPrice *PythPriceCallerSession) LatestTimestamp() (*big.Int, error) {
	return _PythPrice.Contract.LatestTimestamp(&_PythPrice.CallOpts)
}

// PriceId is a free data retrieval call binding the contract method 0x31189334.
//
// Solidity: function priceId() view returns(bytes32)
func (_PythPrice *PythPriceCaller) PriceId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "priceId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PriceId is a free data retrieval call binding the contract method 0x31189334.
//
// Solidity: function priceId() view returns(bytes32)
func (_PythPrice *PythPriceSession) PriceId() ([32]byte, error) {
	return _PythPrice.Contract.PriceId(&_PythPrice.CallOpts)
}

// PriceId is a free data retrieval call binding the contract method 0x31189334.
//
// Solidity: function priceId() view returns(bytes32)
func (_PythPrice *PythPriceCallerSession) PriceId() ([32]byte, error) {
	return _PythPrice.Contract.PriceId(&_PythPrice.CallOpts)
}

// Pyth is a free data retrieval call binding the contract method 0xf98d06f0.
//
// Solidity: function pyth() view returns(address)
func (_PythPrice *PythPriceCaller) Pyth(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "pyth")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pyth is a free data retrieval call binding the contract method 0xf98d06f0.
//
// Solidity: function pyth() view returns(address)
func (_PythPrice *PythPriceSession) Pyth() (common.Address, error) {
	return _PythPrice.Contract.Pyth(&_PythPrice.CallOpts)
}

// Pyth is a free data retrieval call binding the contract method 0xf98d06f0.
//
// Solidity: function pyth() view returns(address)
func (_PythPrice *PythPriceCallerSession) Pyth() (common.Address, error) {
	return _PythPrice.Contract.Pyth(&_PythPrice.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_PythPrice *PythPriceCaller) Version(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PythPrice.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_PythPrice *PythPriceSession) Version() (*big.Int, error) {
	return _PythPrice.Contract.Version(&_PythPrice.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_PythPrice *PythPriceCallerSession) Version() (*big.Int, error) {
	return _PythPrice.Contract.Version(&_PythPrice.CallOpts)
}

// UpdateFeeds is a paid mutator transaction binding the contract method 0xbc36c0a9.
//
// Solidity: function updateFeeds(bytes[] priceUpdateData) payable returns()
func (_PythPrice *PythPriceTransactor) UpdateFeeds(opts *bind.TransactOpts, priceUpdateData [][]byte) (*types.Transaction, error) {
	return _PythPrice.contract.Transact(opts, "updateFeeds", priceUpdateData)
}

// UpdateFeeds is a paid mutator transaction binding the contract method 0xbc36c0a9.
//
// Solidity: function updateFeeds(bytes[] priceUpdateData) payable returns()
func (_PythPrice *PythPriceSession) UpdateFeeds(priceUpdateData [][]byte) (*types.Transaction, error) {
	return _PythPrice.Contract.UpdateFeeds(&_PythPrice.TransactOpts, priceUpdateData)
}

// UpdateFeeds is a paid mutator transaction binding the contract method 0xbc36c0a9.
//
// Solidity: function updateFeeds(bytes[] priceUpdateData) payable returns()
func (_PythPrice *PythPriceTransactorSession) UpdateFeeds(priceUpdateData [][]byte) (*types.Transaction, error) {
	return _PythPrice.Contract.UpdateFeeds(&_PythPrice.TransactOpts, priceUpdateData)
}

// PythPricePriceFeedUpdateIterator is returned from FilterPriceFeedUpdate and is used to iterate over the raw logs and unpacked data for PriceFeedUpdate events raised by the PythPrice contract.
type PythPricePriceFeedUpdateIterator struct {
	Event *PythPricePriceFeedUpdate // Event containing the contract specifics and raw log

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
func (it *PythPricePriceFeedUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PythPricePriceFeedUpdate)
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
		it.Event = new(PythPricePriceFeedUpdate)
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
func (it *PythPricePriceFeedUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PythPricePriceFeedUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PythPricePriceFeedUpdate represents a PriceFeedUpdate event raised by the PythPrice contract.
type PythPricePriceFeedUpdate struct {
	Id          [32]byte
	PublishTime uint64
	Price       int64
	Conf        uint64
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterPriceFeedUpdate is a free log retrieval operation binding the contract event 0xd06a6b7f4918494b3719217d1802786c1f5112a6c1d88fe2cfec00b4584f6aec.
//
// Solidity: event PriceFeedUpdate(bytes32 indexed id, uint64 publishTime, int64 price, uint64 conf)
func (_PythPrice *PythPriceFilterer) FilterPriceFeedUpdate(opts *bind.FilterOpts, id [][32]byte) (*PythPricePriceFeedUpdateIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PythPrice.contract.FilterLogs(opts, "PriceFeedUpdate", idRule)
	if err != nil {
		return nil, err
	}
	return &PythPricePriceFeedUpdateIterator{contract: _PythPrice.contract, event: "PriceFeedUpdate", logs: logs, sub: sub}, nil
}

// WatchPriceFeedUpdate is a free log subscription operation binding the contract event 0xd06a6b7f4918494b3719217d1802786c1f5112a6c1d88fe2cfec00b4584f6aec.
//
// Solidity: event PriceFeedUpdate(bytes32 indexed id, uint64 publishTime, int64 price, uint64 conf)
func (_PythPrice *PythPriceFilterer) WatchPriceFeedUpdate(opts *bind.WatchOpts, sink chan<- *PythPricePriceFeedUpdate, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PythPrice.contract.WatchLogs(opts, "PriceFeedUpdate", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PythPricePriceFeedUpdate)
				if err := _PythPrice.contract.UnpackLog(event, "PriceFeedUpdate", log); err != nil {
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

// ParsePriceFeedUpdate is a log parse operation binding the contract event 0xd06a6b7f4918494b3719217d1802786c1f5112a6c1d88fe2cfec00b4584f6aec.
//
// Solidity: event PriceFeedUpdate(bytes32 indexed id, uint64 publishTime, int64 price, uint64 conf)
func (_PythPrice *PythPriceFilterer) ParsePriceFeedUpdate(log types.Log) (*PythPricePriceFeedUpdate, error) {
	event := new(PythPricePriceFeedUpdate)
	if err := _PythPrice.contract.UnpackLog(event, "PriceFeedUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
