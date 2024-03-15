// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package traderjoe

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

// ITraderJoeBinLensPopulatedBin is an auto generated low-level Go binding around an user-defined struct.
type ITraderJoeBinLensPopulatedBin struct {
	BinId    *big.Int
	ReserveX *big.Int
	ReserveY *big.Int
}

// TraderJoeBinLensMetaData contains all meta data concerning the TraderJoeBinLens contract.
var TraderJoeBinLensMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pair\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"length\",\"type\":\"uint32\"}],\"name\":\"getBinsInRangeBidirection\",\"outputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"binId\",\"type\":\"uint24\"},{\"internalType\":\"uint256\",\"name\":\"reserveX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveY\",\"type\":\"uint256\"}],\"internalType\":\"structITraderJoeBinLens.PopulatedBin[]\",\"name\":\"bins\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// TraderJoeBinLensABI is the input ABI used to generate the binding from.
// Deprecated: Use TraderJoeBinLensMetaData.ABI instead.
var TraderJoeBinLensABI = TraderJoeBinLensMetaData.ABI

// TraderJoeBinLens is an auto generated Go binding around an Ethereum contract.
type TraderJoeBinLens struct {
	TraderJoeBinLensCaller     // Read-only binding to the contract
	TraderJoeBinLensTransactor // Write-only binding to the contract
	TraderJoeBinLensFilterer   // Log filterer for contract events
}

// TraderJoeBinLensCaller is an auto generated read-only Go binding around an Ethereum contract.
type TraderJoeBinLensCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeBinLensTransactor is an auto generated write-only Go binding around an Ethereum contract.
type TraderJoeBinLensTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeBinLensFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type TraderJoeBinLensFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// TraderJoeBinLensSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type TraderJoeBinLensSession struct {
	Contract     *TraderJoeBinLens // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// TraderJoeBinLensCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type TraderJoeBinLensCallerSession struct {
	Contract *TraderJoeBinLensCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// TraderJoeBinLensTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type TraderJoeBinLensTransactorSession struct {
	Contract     *TraderJoeBinLensTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// TraderJoeBinLensRaw is an auto generated low-level Go binding around an Ethereum contract.
type TraderJoeBinLensRaw struct {
	Contract *TraderJoeBinLens // Generic contract binding to access the raw methods on
}

// TraderJoeBinLensCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type TraderJoeBinLensCallerRaw struct {
	Contract *TraderJoeBinLensCaller // Generic read-only contract binding to access the raw methods on
}

// TraderJoeBinLensTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type TraderJoeBinLensTransactorRaw struct {
	Contract *TraderJoeBinLensTransactor // Generic write-only contract binding to access the raw methods on
}

// NewTraderJoeBinLens creates a new instance of TraderJoeBinLens, bound to a specific deployed contract.
func NewTraderJoeBinLens(address common.Address, backend bind.ContractBackend) (*TraderJoeBinLens, error) {
	contract, err := bindTraderJoeBinLens(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &TraderJoeBinLens{TraderJoeBinLensCaller: TraderJoeBinLensCaller{contract: contract}, TraderJoeBinLensTransactor: TraderJoeBinLensTransactor{contract: contract}, TraderJoeBinLensFilterer: TraderJoeBinLensFilterer{contract: contract}}, nil
}

// NewTraderJoeBinLensCaller creates a new read-only instance of TraderJoeBinLens, bound to a specific deployed contract.
func NewTraderJoeBinLensCaller(address common.Address, caller bind.ContractCaller) (*TraderJoeBinLensCaller, error) {
	contract, err := bindTraderJoeBinLens(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &TraderJoeBinLensCaller{contract: contract}, nil
}

// NewTraderJoeBinLensTransactor creates a new write-only instance of TraderJoeBinLens, bound to a specific deployed contract.
func NewTraderJoeBinLensTransactor(address common.Address, transactor bind.ContractTransactor) (*TraderJoeBinLensTransactor, error) {
	contract, err := bindTraderJoeBinLens(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &TraderJoeBinLensTransactor{contract: contract}, nil
}

// NewTraderJoeBinLensFilterer creates a new log filterer instance of TraderJoeBinLens, bound to a specific deployed contract.
func NewTraderJoeBinLensFilterer(address common.Address, filterer bind.ContractFilterer) (*TraderJoeBinLensFilterer, error) {
	contract, err := bindTraderJoeBinLens(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &TraderJoeBinLensFilterer{contract: contract}, nil
}

// bindTraderJoeBinLens binds a generic wrapper to an already deployed contract.
func bindTraderJoeBinLens(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := TraderJoeBinLensMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TraderJoeBinLens *TraderJoeBinLensRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TraderJoeBinLens.Contract.TraderJoeBinLensCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TraderJoeBinLens *TraderJoeBinLensRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeBinLens.Contract.TraderJoeBinLensTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TraderJoeBinLens *TraderJoeBinLensRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TraderJoeBinLens.Contract.TraderJoeBinLensTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_TraderJoeBinLens *TraderJoeBinLensCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _TraderJoeBinLens.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_TraderJoeBinLens *TraderJoeBinLensTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _TraderJoeBinLens.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_TraderJoeBinLens *TraderJoeBinLensTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _TraderJoeBinLens.Contract.contract.Transact(opts, method, params...)
}

// GetBinsInRangeBidirection is a free data retrieval call binding the contract method 0xc6650f54.
//
// Solidity: function getBinsInRangeBidirection(address pair, uint32 length) view returns((uint24,uint256,uint256)[] bins)
func (_TraderJoeBinLens *TraderJoeBinLensCaller) GetBinsInRangeBidirection(opts *bind.CallOpts, pair common.Address, length uint32) ([]ITraderJoeBinLensPopulatedBin, error) {
	var out []interface{}
	err := _TraderJoeBinLens.contract.Call(opts, &out, "getBinsInRangeBidirection", pair, length)

	if err != nil {
		return *new([]ITraderJoeBinLensPopulatedBin), err
	}

	out0 := *abi.ConvertType(out[0], new([]ITraderJoeBinLensPopulatedBin)).(*[]ITraderJoeBinLensPopulatedBin)

	return out0, err

}

// GetBinsInRangeBidirection is a free data retrieval call binding the contract method 0xc6650f54.
//
// Solidity: function getBinsInRangeBidirection(address pair, uint32 length) view returns((uint24,uint256,uint256)[] bins)
func (_TraderJoeBinLens *TraderJoeBinLensSession) GetBinsInRangeBidirection(pair common.Address, length uint32) ([]ITraderJoeBinLensPopulatedBin, error) {
	return _TraderJoeBinLens.Contract.GetBinsInRangeBidirection(&_TraderJoeBinLens.CallOpts, pair, length)
}

// GetBinsInRangeBidirection is a free data retrieval call binding the contract method 0xc6650f54.
//
// Solidity: function getBinsInRangeBidirection(address pair, uint32 length) view returns((uint24,uint256,uint256)[] bins)
func (_TraderJoeBinLens *TraderJoeBinLensCallerSession) GetBinsInRangeBidirection(pair common.Address, length uint32) ([]ITraderJoeBinLensPopulatedBin, error) {
	return _TraderJoeBinLens.Contract.GetBinsInRangeBidirection(&_TraderJoeBinLens.CallOpts, pair, length)
}
