// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package pyth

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

// PythAggregatorMetaData contains all meta data concerning the PythAggregator contract.
var PythAggregatorMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pyth\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_priceId\",\"type\":\"bytes32\"},{\"internalType\":\"uint8\",\"name\":\"__decimals\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"__inputDecimals\",\"type\":\"uint8\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"description\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"getAnswer\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint80\",\"name\":\"_roundId\",\"type\":\"uint80\"}],\"name\":\"getRoundData\",\"outputs\":[{\"internalType\":\"uint80\",\"name\":\"roundId\",\"type\":\"uint80\"},{\"internalType\":\"int256\",\"name\":\"answer\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"startedAt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"updatedAt\",\"type\":\"uint256\"},{\"internalType\":\"uint80\",\"name\":\"answeredInRound\",\"type\":\"uint80\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"getTimestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestAnswer\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestRound\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestRoundData\",\"outputs\":[{\"internalType\":\"uint80\",\"name\":\"roundId\",\"type\":\"uint80\"},{\"internalType\":\"int256\",\"name\":\"answer\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"startedAt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"updatedAt\",\"type\":\"uint256\"},{\"internalType\":\"uint80\",\"name\":\"answeredInRound\",\"type\":\"uint80\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestTimestamp\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pyth\",\"outputs\":[{\"internalType\":\"contractIPyth\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"priceUpdateData\",\"type\":\"bytes[]\"}],\"name\":\"updateFeeds\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"publishTime\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"int64\",\"name\":\"price\",\"type\":\"int64\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"conf\",\"type\":\"uint64\"}],\"name\":\"PriceFeedUpdate\",\"type\":\"event\"}]",
}

// PythAggregatorABI is the input ABI used to generate the binding from.
// Deprecated: Use PythAggregatorMetaData.ABI instead.
var PythAggregatorABI = PythAggregatorMetaData.ABI

// PythAggregator is an auto generated Go binding around an Ethereum contract.
type PythAggregator struct {
	PythAggregatorCaller     // Read-only binding to the contract
	PythAggregatorTransactor // Write-only binding to the contract
	PythAggregatorFilterer   // Log filterer for contract events
}

// PythAggregatorCaller is an auto generated read-only Go binding around an Ethereum contract.
type PythAggregatorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PythAggregatorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PythAggregatorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PythAggregatorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PythAggregatorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PythAggregatorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PythAggregatorSession struct {
	Contract     *PythAggregator   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PythAggregatorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PythAggregatorCallerSession struct {
	Contract *PythAggregatorCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// PythAggregatorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PythAggregatorTransactorSession struct {
	Contract     *PythAggregatorTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// PythAggregatorRaw is an auto generated low-level Go binding around an Ethereum contract.
type PythAggregatorRaw struct {
	Contract *PythAggregator // Generic contract binding to access the raw methods on
}

// PythAggregatorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PythAggregatorCallerRaw struct {
	Contract *PythAggregatorCaller // Generic read-only contract binding to access the raw methods on
}

// PythAggregatorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PythAggregatorTransactorRaw struct {
	Contract *PythAggregatorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPythAggregator creates a new instance of PythAggregator, bound to a specific deployed contract.
func NewPythAggregator(address common.Address, backend bind.ContractBackend) (*PythAggregator, error) {
	contract, err := bindPythAggregator(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PythAggregator{PythAggregatorCaller: PythAggregatorCaller{contract: contract}, PythAggregatorTransactor: PythAggregatorTransactor{contract: contract}, PythAggregatorFilterer: PythAggregatorFilterer{contract: contract}}, nil
}

// NewPythAggregatorCaller creates a new read-only instance of PythAggregator, bound to a specific deployed contract.
func NewPythAggregatorCaller(address common.Address, caller bind.ContractCaller) (*PythAggregatorCaller, error) {
	contract, err := bindPythAggregator(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PythAggregatorCaller{contract: contract}, nil
}

// NewPythAggregatorTransactor creates a new write-only instance of PythAggregator, bound to a specific deployed contract.
func NewPythAggregatorTransactor(address common.Address, transactor bind.ContractTransactor) (*PythAggregatorTransactor, error) {
	contract, err := bindPythAggregator(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PythAggregatorTransactor{contract: contract}, nil
}

// NewPythAggregatorFilterer creates a new log filterer instance of PythAggregator, bound to a specific deployed contract.
func NewPythAggregatorFilterer(address common.Address, filterer bind.ContractFilterer) (*PythAggregatorFilterer, error) {
	contract, err := bindPythAggregator(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PythAggregatorFilterer{contract: contract}, nil
}

// bindPythAggregator binds a generic wrapper to an already deployed contract.
func bindPythAggregator(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PythAggregatorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PythAggregator *PythAggregatorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PythAggregator.Contract.PythAggregatorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PythAggregator *PythAggregatorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PythAggregator.Contract.PythAggregatorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PythAggregator *PythAggregatorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PythAggregator.Contract.PythAggregatorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PythAggregator *PythAggregatorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PythAggregator.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PythAggregator *PythAggregatorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PythAggregator.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PythAggregator *PythAggregatorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PythAggregator.Contract.contract.Transact(opts, method, params...)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PythAggregator *PythAggregatorCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PythAggregator *PythAggregatorSession) Decimals() (uint8, error) {
	return _PythAggregator.Contract.Decimals(&_PythAggregator.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_PythAggregator *PythAggregatorCallerSession) Decimals() (uint8, error) {
	return _PythAggregator.Contract.Decimals(&_PythAggregator.CallOpts)
}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() pure returns(string)
func (_PythAggregator *PythAggregatorCaller) Description(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "description")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() pure returns(string)
func (_PythAggregator *PythAggregatorSession) Description() (string, error) {
	return _PythAggregator.Contract.Description(&_PythAggregator.CallOpts)
}

// Description is a free data retrieval call binding the contract method 0x7284e416.
//
// Solidity: function description() pure returns(string)
func (_PythAggregator *PythAggregatorCallerSession) Description() (string, error) {
	return _PythAggregator.Contract.Description(&_PythAggregator.CallOpts)
}

// GetAnswer is a free data retrieval call binding the contract method 0xb5ab58dc.
//
// Solidity: function getAnswer(uint256 ) view returns(int256)
func (_PythAggregator *PythAggregatorCaller) GetAnswer(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "getAnswer", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAnswer is a free data retrieval call binding the contract method 0xb5ab58dc.
//
// Solidity: function getAnswer(uint256 ) view returns(int256)
func (_PythAggregator *PythAggregatorSession) GetAnswer(arg0 *big.Int) (*big.Int, error) {
	return _PythAggregator.Contract.GetAnswer(&_PythAggregator.CallOpts, arg0)
}

// GetAnswer is a free data retrieval call binding the contract method 0xb5ab58dc.
//
// Solidity: function getAnswer(uint256 ) view returns(int256)
func (_PythAggregator *PythAggregatorCallerSession) GetAnswer(arg0 *big.Int) (*big.Int, error) {
	return _PythAggregator.Contract.GetAnswer(&_PythAggregator.CallOpts, arg0)
}

// GetRoundData is a free data retrieval call binding the contract method 0x9a6fc8f5.
//
// Solidity: function getRoundData(uint80 _roundId) view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythAggregator *PythAggregatorCaller) GetRoundData(opts *bind.CallOpts, _roundId *big.Int) (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "getRoundData", _roundId)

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
func (_PythAggregator *PythAggregatorSession) GetRoundData(_roundId *big.Int) (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	return _PythAggregator.Contract.GetRoundData(&_PythAggregator.CallOpts, _roundId)
}

// GetRoundData is a free data retrieval call binding the contract method 0x9a6fc8f5.
//
// Solidity: function getRoundData(uint80 _roundId) view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythAggregator *PythAggregatorCallerSession) GetRoundData(_roundId *big.Int) (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	return _PythAggregator.Contract.GetRoundData(&_PythAggregator.CallOpts, _roundId)
}

// GetTimestamp is a free data retrieval call binding the contract method 0xb633620c.
//
// Solidity: function getTimestamp(uint256 ) view returns(uint256)
func (_PythAggregator *PythAggregatorCaller) GetTimestamp(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "getTimestamp", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTimestamp is a free data retrieval call binding the contract method 0xb633620c.
//
// Solidity: function getTimestamp(uint256 ) view returns(uint256)
func (_PythAggregator *PythAggregatorSession) GetTimestamp(arg0 *big.Int) (*big.Int, error) {
	return _PythAggregator.Contract.GetTimestamp(&_PythAggregator.CallOpts, arg0)
}

// GetTimestamp is a free data retrieval call binding the contract method 0xb633620c.
//
// Solidity: function getTimestamp(uint256 ) view returns(uint256)
func (_PythAggregator *PythAggregatorCallerSession) GetTimestamp(arg0 *big.Int) (*big.Int, error) {
	return _PythAggregator.Contract.GetTimestamp(&_PythAggregator.CallOpts, arg0)
}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_PythAggregator *PythAggregatorCaller) LatestAnswer(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "latestAnswer")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_PythAggregator *PythAggregatorSession) LatestAnswer() (*big.Int, error) {
	return _PythAggregator.Contract.LatestAnswer(&_PythAggregator.CallOpts)
}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_PythAggregator *PythAggregatorCallerSession) LatestAnswer() (*big.Int, error) {
	return _PythAggregator.Contract.LatestAnswer(&_PythAggregator.CallOpts)
}

// LatestRound is a free data retrieval call binding the contract method 0x668a0f02.
//
// Solidity: function latestRound() view returns(uint256)
func (_PythAggregator *PythAggregatorCaller) LatestRound(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "latestRound")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LatestRound is a free data retrieval call binding the contract method 0x668a0f02.
//
// Solidity: function latestRound() view returns(uint256)
func (_PythAggregator *PythAggregatorSession) LatestRound() (*big.Int, error) {
	return _PythAggregator.Contract.LatestRound(&_PythAggregator.CallOpts)
}

// LatestRound is a free data retrieval call binding the contract method 0x668a0f02.
//
// Solidity: function latestRound() view returns(uint256)
func (_PythAggregator *PythAggregatorCallerSession) LatestRound() (*big.Int, error) {
	return _PythAggregator.Contract.LatestRound(&_PythAggregator.CallOpts)
}

// LatestRoundData is a free data retrieval call binding the contract method 0xfeaf968c.
//
// Solidity: function latestRoundData() view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythAggregator *PythAggregatorCaller) LatestRoundData(opts *bind.CallOpts) (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "latestRoundData")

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
func (_PythAggregator *PythAggregatorSession) LatestRoundData() (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	return _PythAggregator.Contract.LatestRoundData(&_PythAggregator.CallOpts)
}

// LatestRoundData is a free data retrieval call binding the contract method 0xfeaf968c.
//
// Solidity: function latestRoundData() view returns(uint80 roundId, int256 answer, uint256 startedAt, uint256 updatedAt, uint80 answeredInRound)
func (_PythAggregator *PythAggregatorCallerSession) LatestRoundData() (struct {
	RoundId         *big.Int
	Answer          *big.Int
	StartedAt       *big.Int
	UpdatedAt       *big.Int
	AnsweredInRound *big.Int
}, error) {
	return _PythAggregator.Contract.LatestRoundData(&_PythAggregator.CallOpts)
}

// LatestTimestamp is a free data retrieval call binding the contract method 0x8205bf6a.
//
// Solidity: function latestTimestamp() view returns(uint256)
func (_PythAggregator *PythAggregatorCaller) LatestTimestamp(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "latestTimestamp")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LatestTimestamp is a free data retrieval call binding the contract method 0x8205bf6a.
//
// Solidity: function latestTimestamp() view returns(uint256)
func (_PythAggregator *PythAggregatorSession) LatestTimestamp() (*big.Int, error) {
	return _PythAggregator.Contract.LatestTimestamp(&_PythAggregator.CallOpts)
}

// LatestTimestamp is a free data retrieval call binding the contract method 0x8205bf6a.
//
// Solidity: function latestTimestamp() view returns(uint256)
func (_PythAggregator *PythAggregatorCallerSession) LatestTimestamp() (*big.Int, error) {
	return _PythAggregator.Contract.LatestTimestamp(&_PythAggregator.CallOpts)
}

// PriceId is a free data retrieval call binding the contract method 0x31189334.
//
// Solidity: function priceId() view returns(bytes32)
func (_PythAggregator *PythAggregatorCaller) PriceId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "priceId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PriceId is a free data retrieval call binding the contract method 0x31189334.
//
// Solidity: function priceId() view returns(bytes32)
func (_PythAggregator *PythAggregatorSession) PriceId() ([32]byte, error) {
	return _PythAggregator.Contract.PriceId(&_PythAggregator.CallOpts)
}

// PriceId is a free data retrieval call binding the contract method 0x31189334.
//
// Solidity: function priceId() view returns(bytes32)
func (_PythAggregator *PythAggregatorCallerSession) PriceId() ([32]byte, error) {
	return _PythAggregator.Contract.PriceId(&_PythAggregator.CallOpts)
}

// Pyth is a free data retrieval call binding the contract method 0xf98d06f0.
//
// Solidity: function pyth() view returns(address)
func (_PythAggregator *PythAggregatorCaller) Pyth(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "pyth")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Pyth is a free data retrieval call binding the contract method 0xf98d06f0.
//
// Solidity: function pyth() view returns(address)
func (_PythAggregator *PythAggregatorSession) Pyth() (common.Address, error) {
	return _PythAggregator.Contract.Pyth(&_PythAggregator.CallOpts)
}

// Pyth is a free data retrieval call binding the contract method 0xf98d06f0.
//
// Solidity: function pyth() view returns(address)
func (_PythAggregator *PythAggregatorCallerSession) Pyth() (common.Address, error) {
	return _PythAggregator.Contract.Pyth(&_PythAggregator.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_PythAggregator *PythAggregatorCaller) Version(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PythAggregator.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_PythAggregator *PythAggregatorSession) Version() (*big.Int, error) {
	return _PythAggregator.Contract.Version(&_PythAggregator.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(uint256)
func (_PythAggregator *PythAggregatorCallerSession) Version() (*big.Int, error) {
	return _PythAggregator.Contract.Version(&_PythAggregator.CallOpts)
}

// UpdateFeeds is a paid mutator transaction binding the contract method 0xbc36c0a9.
//
// Solidity: function updateFeeds(bytes[] priceUpdateData) payable returns()
func (_PythAggregator *PythAggregatorTransactor) UpdateFeeds(opts *bind.TransactOpts, priceUpdateData [][]byte) (*types.Transaction, error) {
	return _PythAggregator.contract.Transact(opts, "updateFeeds", priceUpdateData)
}

// UpdateFeeds is a paid mutator transaction binding the contract method 0xbc36c0a9.
//
// Solidity: function updateFeeds(bytes[] priceUpdateData) payable returns()
func (_PythAggregator *PythAggregatorSession) UpdateFeeds(priceUpdateData [][]byte) (*types.Transaction, error) {
	return _PythAggregator.Contract.UpdateFeeds(&_PythAggregator.TransactOpts, priceUpdateData)
}

// UpdateFeeds is a paid mutator transaction binding the contract method 0xbc36c0a9.
//
// Solidity: function updateFeeds(bytes[] priceUpdateData) payable returns()
func (_PythAggregator *PythAggregatorTransactorSession) UpdateFeeds(priceUpdateData [][]byte) (*types.Transaction, error) {
	return _PythAggregator.Contract.UpdateFeeds(&_PythAggregator.TransactOpts, priceUpdateData)
}

// PythAggregatorPriceFeedUpdateIterator is returned from FilterPriceFeedUpdate and is used to iterate over the raw logs and unpacked data for PriceFeedUpdate events raised by the PythAggregator contract.
type PythAggregatorPriceFeedUpdateIterator struct {
	Event *PythAggregatorPriceFeedUpdate // Event containing the contract specifics and raw log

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
func (it *PythAggregatorPriceFeedUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PythAggregatorPriceFeedUpdate)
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
		it.Event = new(PythAggregatorPriceFeedUpdate)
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
func (it *PythAggregatorPriceFeedUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PythAggregatorPriceFeedUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PythAggregatorPriceFeedUpdate represents a PriceFeedUpdate event raised by the PythAggregator contract.
type PythAggregatorPriceFeedUpdate struct {
	Id          [32]byte
	PublishTime uint64
	Price       int64
	Conf        uint64
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterPriceFeedUpdate is a free log retrieval operation binding the contract event 0xd06a6b7f4918494b3719217d1802786c1f5112a6c1d88fe2cfec00b4584f6aec.
//
// Solidity: event PriceFeedUpdate(bytes32 indexed id, uint64 publishTime, int64 price, uint64 conf)
func (_PythAggregator *PythAggregatorFilterer) FilterPriceFeedUpdate(opts *bind.FilterOpts, id [][32]byte) (*PythAggregatorPriceFeedUpdateIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PythAggregator.contract.FilterLogs(opts, "PriceFeedUpdate", idRule)
	if err != nil {
		return nil, err
	}
	return &PythAggregatorPriceFeedUpdateIterator{contract: _PythAggregator.contract, event: "PriceFeedUpdate", logs: logs, sub: sub}, nil
}

// WatchPriceFeedUpdate is a free log subscription operation binding the contract event 0xd06a6b7f4918494b3719217d1802786c1f5112a6c1d88fe2cfec00b4584f6aec.
//
// Solidity: event PriceFeedUpdate(bytes32 indexed id, uint64 publishTime, int64 price, uint64 conf)
func (_PythAggregator *PythAggregatorFilterer) WatchPriceFeedUpdate(opts *bind.WatchOpts, sink chan<- *PythAggregatorPriceFeedUpdate, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PythAggregator.contract.WatchLogs(opts, "PriceFeedUpdate", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PythAggregatorPriceFeedUpdate)
				if err := _PythAggregator.contract.UnpackLog(event, "PriceFeedUpdate", log); err != nil {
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
func (_PythAggregator *PythAggregatorFilterer) ParsePriceFeedUpdate(log types.Log) (*PythAggregatorPriceFeedUpdate, error) {
	event := new(PythAggregatorPriceFeedUpdate)
	if err := _PythAggregator.contract.UnpackLog(event, "PriceFeedUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
