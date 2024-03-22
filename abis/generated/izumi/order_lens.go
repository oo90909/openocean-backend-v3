// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package izumi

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

// IzumiOrderLensPopulatedOrder is an auto generated low-level Go binding around an user-defined struct.
type IzumiOrderLensPopulatedOrder struct {
	Point          *big.Int
	DeltaLiquidity *big.Int
	SellingX       *big.Int
	SellingY       *big.Int
}

// IzumiOrderLensMetaData contains all meta data concerning the IzumiOrderLens contract.
var IzumiOrderLensMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"pointBitmapIndex\",\"type\":\"int16\"}],\"name\":\"getPopulatedOrdersInWord\",\"outputs\":[{\"components\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"int128\",\"name\":\"deltaLiquidity\",\"type\":\"int128\"},{\"internalType\":\"uint128\",\"name\":\"sellingX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"sellingY\",\"type\":\"uint128\"}],\"internalType\":\"structIzumiOrderLens.PopulatedOrder[]\",\"name\":\"populatedOrders\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IzumiOrderLensABI is the input ABI used to generate the binding from.
// Deprecated: Use IzumiOrderLensMetaData.ABI instead.
var IzumiOrderLensABI = IzumiOrderLensMetaData.ABI

// IzumiOrderLens is an auto generated Go binding around an Ethereum contract.
type IzumiOrderLens struct {
	IzumiOrderLensCaller     // Read-only binding to the contract
	IzumiOrderLensTransactor // Write-only binding to the contract
	IzumiOrderLensFilterer   // Log filterer for contract events
}

// IzumiOrderLensCaller is an auto generated read-only Go binding around an Ethereum contract.
type IzumiOrderLensCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiOrderLensTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IzumiOrderLensTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiOrderLensFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IzumiOrderLensFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiOrderLensSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IzumiOrderLensSession struct {
	Contract     *IzumiOrderLens   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IzumiOrderLensCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IzumiOrderLensCallerSession struct {
	Contract *IzumiOrderLensCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// IzumiOrderLensTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IzumiOrderLensTransactorSession struct {
	Contract     *IzumiOrderLensTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// IzumiOrderLensRaw is an auto generated low-level Go binding around an Ethereum contract.
type IzumiOrderLensRaw struct {
	Contract *IzumiOrderLens // Generic contract binding to access the raw methods on
}

// IzumiOrderLensCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IzumiOrderLensCallerRaw struct {
	Contract *IzumiOrderLensCaller // Generic read-only contract binding to access the raw methods on
}

// IzumiOrderLensTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IzumiOrderLensTransactorRaw struct {
	Contract *IzumiOrderLensTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIzumiOrderLens creates a new instance of IzumiOrderLens, bound to a specific deployed contract.
func NewIzumiOrderLens(address common.Address, backend bind.ContractBackend) (*IzumiOrderLens, error) {
	contract, err := bindIzumiOrderLens(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IzumiOrderLens{IzumiOrderLensCaller: IzumiOrderLensCaller{contract: contract}, IzumiOrderLensTransactor: IzumiOrderLensTransactor{contract: contract}, IzumiOrderLensFilterer: IzumiOrderLensFilterer{contract: contract}}, nil
}

// NewIzumiOrderLensCaller creates a new read-only instance of IzumiOrderLens, bound to a specific deployed contract.
func NewIzumiOrderLensCaller(address common.Address, caller bind.ContractCaller) (*IzumiOrderLensCaller, error) {
	contract, err := bindIzumiOrderLens(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IzumiOrderLensCaller{contract: contract}, nil
}

// NewIzumiOrderLensTransactor creates a new write-only instance of IzumiOrderLens, bound to a specific deployed contract.
func NewIzumiOrderLensTransactor(address common.Address, transactor bind.ContractTransactor) (*IzumiOrderLensTransactor, error) {
	contract, err := bindIzumiOrderLens(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IzumiOrderLensTransactor{contract: contract}, nil
}

// NewIzumiOrderLensFilterer creates a new log filterer instance of IzumiOrderLens, bound to a specific deployed contract.
func NewIzumiOrderLensFilterer(address common.Address, filterer bind.ContractFilterer) (*IzumiOrderLensFilterer, error) {
	contract, err := bindIzumiOrderLens(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IzumiOrderLensFilterer{contract: contract}, nil
}

// bindIzumiOrderLens binds a generic wrapper to an already deployed contract.
func bindIzumiOrderLens(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IzumiOrderLensMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IzumiOrderLens *IzumiOrderLensRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IzumiOrderLens.Contract.IzumiOrderLensCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IzumiOrderLens *IzumiOrderLensRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiOrderLens.Contract.IzumiOrderLensTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IzumiOrderLens *IzumiOrderLensRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IzumiOrderLens.Contract.IzumiOrderLensTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IzumiOrderLens *IzumiOrderLensCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IzumiOrderLens.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IzumiOrderLens *IzumiOrderLensTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiOrderLens.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IzumiOrderLens *IzumiOrderLensTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IzumiOrderLens.Contract.contract.Transact(opts, method, params...)
}

// GetPopulatedOrdersInWord is a free data retrieval call binding the contract method 0xe4e58dd2.
//
// Solidity: function getPopulatedOrdersInWord(address pool, int16 pointBitmapIndex) view returns((int24,int128,uint128,uint128)[] populatedOrders)
func (_IzumiOrderLens *IzumiOrderLensCaller) GetPopulatedOrdersInWord(opts *bind.CallOpts, pool common.Address, pointBitmapIndex int16) ([]IzumiOrderLensPopulatedOrder, error) {
	var out []interface{}
	err := _IzumiOrderLens.contract.Call(opts, &out, "getPopulatedOrdersInWord", pool, pointBitmapIndex)

	if err != nil {
		return *new([]IzumiOrderLensPopulatedOrder), err
	}

	out0 := *abi.ConvertType(out[0], new([]IzumiOrderLensPopulatedOrder)).(*[]IzumiOrderLensPopulatedOrder)

	return out0, err

}

// GetPopulatedOrdersInWord is a free data retrieval call binding the contract method 0xe4e58dd2.
//
// Solidity: function getPopulatedOrdersInWord(address pool, int16 pointBitmapIndex) view returns((int24,int128,uint128,uint128)[] populatedOrders)
func (_IzumiOrderLens *IzumiOrderLensSession) GetPopulatedOrdersInWord(pool common.Address, pointBitmapIndex int16) ([]IzumiOrderLensPopulatedOrder, error) {
	return _IzumiOrderLens.Contract.GetPopulatedOrdersInWord(&_IzumiOrderLens.CallOpts, pool, pointBitmapIndex)
}

// GetPopulatedOrdersInWord is a free data retrieval call binding the contract method 0xe4e58dd2.
//
// Solidity: function getPopulatedOrdersInWord(address pool, int16 pointBitmapIndex) view returns((int24,int128,uint128,uint128)[] populatedOrders)
func (_IzumiOrderLens *IzumiOrderLensCallerSession) GetPopulatedOrdersInWord(pool common.Address, pointBitmapIndex int16) ([]IzumiOrderLensPopulatedOrder, error) {
	return _IzumiOrderLens.Contract.GetPopulatedOrdersInWord(&_IzumiOrderLens.CallOpts, pool, pointBitmapIndex)
}
