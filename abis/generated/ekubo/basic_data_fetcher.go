// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package ekubo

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

// PoolKey is an auto generated low-level Go binding around an user-defined struct.
type PoolKey struct {
	Token0 common.Address
	Token1 common.Address
	Config [32]byte
}

// QuoteData is an auto generated low-level Go binding around an user-defined struct.
type QuoteData struct {
	Tick      int32
	SqrtRatio *big.Int
	Liquidity *big.Int
	MinTick   int32
	MaxTick   int32
	Ticks     []TickDelta
}

// TickDelta is an auto generated low-level Go binding around an user-defined struct.
type TickDelta struct {
	Number         int32
	LiquidityDelta *big.Int
}

// EkuboBasicDataFetcherMetaData contains all meta data concerning the EkuboBasicDataFetcher contract.
var EkuboBasicDataFetcherMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"function\",\"name\":\"getInitializedTicksInRange\",\"inputs\":[{\"name\":\"poolKey\",\"type\":\"tuple\",\"internalType\":\"structPoolKey\",\"components\":[{\"name\":\"token0\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"token1\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"config\",\"type\":\"bytes32\",\"internalType\":\"Config\"}]},{\"name\":\"fromTick\",\"type\":\"int32\",\"internalType\":\"int32\"},{\"name\":\"toTick\",\"type\":\"int32\",\"internalType\":\"int32\"}],\"outputs\":[{\"name\":\"ticks\",\"type\":\"tuple[]\",\"internalType\":\"structTickDelta[]\",\"components\":[{\"name\":\"number\",\"type\":\"int32\",\"internalType\":\"int32\"},{\"name\":\"liquidityDelta\",\"type\":\"int128\",\"internalType\":\"int128\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"getQuoteData\",\"inputs\":[{\"name\":\"poolKeys\",\"type\":\"tuple[]\",\"internalType\":\"structPoolKey[]\",\"components\":[{\"name\":\"token0\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"token1\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"config\",\"type\":\"bytes32\",\"internalType\":\"Config\"}]},{\"name\":\"minTickSpacings\",\"type\":\"uint32\",\"internalType\":\"uint32\"}],\"outputs\":[{\"name\":\"results\",\"type\":\"tuple[]\",\"internalType\":\"structQuoteData[]\",\"components\":[{\"name\":\"tick\",\"type\":\"int32\",\"internalType\":\"int32\"},{\"name\":\"sqrtRatio\",\"type\":\"uint96\",\"internalType\":\"SqrtRatio\"},{\"name\":\"liquidity\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"minTick\",\"type\":\"int32\",\"internalType\":\"int32\"},{\"name\":\"maxTick\",\"type\":\"int32\",\"internalType\":\"int32\"},{\"name\":\"ticks\",\"type\":\"tuple[]\",\"internalType\":\"structTickDelta[]\",\"components\":[{\"name\":\"number\",\"type\":\"int32\",\"internalType\":\"int32\"},{\"name\":\"liquidityDelta\",\"type\":\"int128\",\"internalType\":\"int128\"}]}]}],\"stateMutability\":\"view\"}]",
}

// EkuboBasicDataFetcherABI is the input ABI used to generate the binding from.
// Deprecated: Use EkuboBasicDataFetcherMetaData.ABI instead.
var EkuboBasicDataFetcherABI = EkuboBasicDataFetcherMetaData.ABI

// EkuboBasicDataFetcher is an auto generated Go binding around an Ethereum contract.
type EkuboBasicDataFetcher struct {
	EkuboBasicDataFetcherCaller     // Read-only binding to the contract
	EkuboBasicDataFetcherTransactor // Write-only binding to the contract
	EkuboBasicDataFetcherFilterer   // Log filterer for contract events
}

// EkuboBasicDataFetcherCaller is an auto generated read-only Go binding around an Ethereum contract.
type EkuboBasicDataFetcherCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EkuboBasicDataFetcherTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EkuboBasicDataFetcherTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EkuboBasicDataFetcherFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EkuboBasicDataFetcherFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EkuboBasicDataFetcherSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EkuboBasicDataFetcherSession struct {
	Contract     *EkuboBasicDataFetcher // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// EkuboBasicDataFetcherCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EkuboBasicDataFetcherCallerSession struct {
	Contract *EkuboBasicDataFetcherCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// EkuboBasicDataFetcherTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EkuboBasicDataFetcherTransactorSession struct {
	Contract     *EkuboBasicDataFetcherTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// EkuboBasicDataFetcherRaw is an auto generated low-level Go binding around an Ethereum contract.
type EkuboBasicDataFetcherRaw struct {
	Contract *EkuboBasicDataFetcher // Generic contract binding to access the raw methods on
}

// EkuboBasicDataFetcherCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EkuboBasicDataFetcherCallerRaw struct {
	Contract *EkuboBasicDataFetcherCaller // Generic read-only contract binding to access the raw methods on
}

// EkuboBasicDataFetcherTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EkuboBasicDataFetcherTransactorRaw struct {
	Contract *EkuboBasicDataFetcherTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEkuboBasicDataFetcher creates a new instance of EkuboBasicDataFetcher, bound to a specific deployed contract.
func NewEkuboBasicDataFetcher(address common.Address, backend bind.ContractBackend) (*EkuboBasicDataFetcher, error) {
	contract, err := bindEkuboBasicDataFetcher(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EkuboBasicDataFetcher{EkuboBasicDataFetcherCaller: EkuboBasicDataFetcherCaller{contract: contract}, EkuboBasicDataFetcherTransactor: EkuboBasicDataFetcherTransactor{contract: contract}, EkuboBasicDataFetcherFilterer: EkuboBasicDataFetcherFilterer{contract: contract}}, nil
}

// NewEkuboBasicDataFetcherCaller creates a new read-only instance of EkuboBasicDataFetcher, bound to a specific deployed contract.
func NewEkuboBasicDataFetcherCaller(address common.Address, caller bind.ContractCaller) (*EkuboBasicDataFetcherCaller, error) {
	contract, err := bindEkuboBasicDataFetcher(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EkuboBasicDataFetcherCaller{contract: contract}, nil
}

// NewEkuboBasicDataFetcherTransactor creates a new write-only instance of EkuboBasicDataFetcher, bound to a specific deployed contract.
func NewEkuboBasicDataFetcherTransactor(address common.Address, transactor bind.ContractTransactor) (*EkuboBasicDataFetcherTransactor, error) {
	contract, err := bindEkuboBasicDataFetcher(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EkuboBasicDataFetcherTransactor{contract: contract}, nil
}

// NewEkuboBasicDataFetcherFilterer creates a new log filterer instance of EkuboBasicDataFetcher, bound to a specific deployed contract.
func NewEkuboBasicDataFetcherFilterer(address common.Address, filterer bind.ContractFilterer) (*EkuboBasicDataFetcherFilterer, error) {
	contract, err := bindEkuboBasicDataFetcher(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EkuboBasicDataFetcherFilterer{contract: contract}, nil
}

// bindEkuboBasicDataFetcher binds a generic wrapper to an already deployed contract.
func bindEkuboBasicDataFetcher(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EkuboBasicDataFetcherMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EkuboBasicDataFetcher.Contract.EkuboBasicDataFetcherCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EkuboBasicDataFetcher.Contract.EkuboBasicDataFetcherTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EkuboBasicDataFetcher.Contract.EkuboBasicDataFetcherTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EkuboBasicDataFetcher.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EkuboBasicDataFetcher.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EkuboBasicDataFetcher.Contract.contract.Transact(opts, method, params...)
}

// GetInitializedTicksInRange is a free data retrieval call binding the contract method 0xe784a84a.
//
// Solidity: function getInitializedTicksInRange((address,address,bytes32) poolKey, int32 fromTick, int32 toTick) view returns((int32,int128)[] ticks)
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherCaller) GetInitializedTicksInRange(opts *bind.CallOpts, poolKey PoolKey, fromTick int32, toTick int32) ([]TickDelta, error) {
	var out []interface{}
	err := _EkuboBasicDataFetcher.contract.Call(opts, &out, "getInitializedTicksInRange", poolKey, fromTick, toTick)

	if err != nil {
		return *new([]TickDelta), err
	}

	out0 := *abi.ConvertType(out[0], new([]TickDelta)).(*[]TickDelta)

	return out0, err

}

// GetInitializedTicksInRange is a free data retrieval call binding the contract method 0xe784a84a.
//
// Solidity: function getInitializedTicksInRange((address,address,bytes32) poolKey, int32 fromTick, int32 toTick) view returns((int32,int128)[] ticks)
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherSession) GetInitializedTicksInRange(poolKey PoolKey, fromTick int32, toTick int32) ([]TickDelta, error) {
	return _EkuboBasicDataFetcher.Contract.GetInitializedTicksInRange(&_EkuboBasicDataFetcher.CallOpts, poolKey, fromTick, toTick)
}

// GetInitializedTicksInRange is a free data retrieval call binding the contract method 0xe784a84a.
//
// Solidity: function getInitializedTicksInRange((address,address,bytes32) poolKey, int32 fromTick, int32 toTick) view returns((int32,int128)[] ticks)
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherCallerSession) GetInitializedTicksInRange(poolKey PoolKey, fromTick int32, toTick int32) ([]TickDelta, error) {
	return _EkuboBasicDataFetcher.Contract.GetInitializedTicksInRange(&_EkuboBasicDataFetcher.CallOpts, poolKey, fromTick, toTick)
}

// GetQuoteData is a free data retrieval call binding the contract method 0x1a2b199e.
//
// Solidity: function getQuoteData((address,address,bytes32)[] poolKeys, uint32 minTickSpacings) view returns((int32,uint96,uint128,int32,int32,(int32,int128)[])[] results)
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherCaller) GetQuoteData(opts *bind.CallOpts, poolKeys []PoolKey, minTickSpacings uint32) ([]QuoteData, error) {
	var out []interface{}
	err := _EkuboBasicDataFetcher.contract.Call(opts, &out, "getQuoteData", poolKeys, minTickSpacings)

	if err != nil {
		return *new([]QuoteData), err
	}

	out0 := *abi.ConvertType(out[0], new([]QuoteData)).(*[]QuoteData)

	return out0, err

}

// GetQuoteData is a free data retrieval call binding the contract method 0x1a2b199e.
//
// Solidity: function getQuoteData((address,address,bytes32)[] poolKeys, uint32 minTickSpacings) view returns((int32,uint96,uint128,int32,int32,(int32,int128)[])[] results)
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherSession) GetQuoteData(poolKeys []PoolKey, minTickSpacings uint32) ([]QuoteData, error) {
	return _EkuboBasicDataFetcher.Contract.GetQuoteData(&_EkuboBasicDataFetcher.CallOpts, poolKeys, minTickSpacings)
}

// GetQuoteData is a free data retrieval call binding the contract method 0x1a2b199e.
//
// Solidity: function getQuoteData((address,address,bytes32)[] poolKeys, uint32 minTickSpacings) view returns((int32,uint96,uint128,int32,int32,(int32,int128)[])[] results)
func (_EkuboBasicDataFetcher *EkuboBasicDataFetcherCallerSession) GetQuoteData(poolKeys []PoolKey, minTickSpacings uint32) ([]QuoteData, error) {
	return _EkuboBasicDataFetcher.Contract.GetQuoteData(&_EkuboBasicDataFetcher.CallOpts, poolKeys, minTickSpacings)
}
