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

// PopulatedBin is an auto generated low-level Go binding around an user-defined struct.
type PopulatedBin struct {
	BinId    *big.Int
	ReserveX *big.Int
	ReserveY *big.Int
}

// IPoolIdBinLensMetaData contains all meta data concerning the IPoolIdBinLens contract.
var IPoolIdBinLensMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"}],\"name\":\"getNonEmptyBinIds\",\"outputs\":[{\"internalType\":\"uint24[]\",\"name\":\"binIds\",\"type\":\"uint24[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"uint24\",\"name\":\"binId\",\"type\":\"uint24\"}],\"name\":\"getBin\",\"outputs\":[{\"components\":[{\"internalType\":\"uint24\",\"name\":\"binId\",\"type\":\"uint24\"},{\"internalType\":\"uint256\",\"name\":\"reserveX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveY\",\"type\":\"uint256\"}],\"internalType\":\"structPopulatedBin\",\"name\":\"bin\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IPoolIdBinLensABI is the input ABI used to generate the binding from.
// Deprecated: Use IPoolIdBinLensMetaData.ABI instead.
var IPoolIdBinLensABI = IPoolIdBinLensMetaData.ABI

// IPoolIdBinLens is an auto generated Go binding around an Ethereum contract.
type IPoolIdBinLens struct {
	IPoolIdBinLensCaller     // Read-only binding to the contract
	IPoolIdBinLensTransactor // Write-only binding to the contract
	IPoolIdBinLensFilterer   // Log filterer for contract events
}

// IPoolIdBinLensCaller is an auto generated read-only Go binding around an Ethereum contract.
type IPoolIdBinLensCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPoolIdBinLensTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IPoolIdBinLensTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPoolIdBinLensFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IPoolIdBinLensFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPoolIdBinLensSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IPoolIdBinLensSession struct {
	Contract     *IPoolIdBinLens   // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IPoolIdBinLensCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IPoolIdBinLensCallerSession struct {
	Contract *IPoolIdBinLensCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts         // Call options to use throughout this session
}

// IPoolIdBinLensTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IPoolIdBinLensTransactorSession struct {
	Contract     *IPoolIdBinLensTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// IPoolIdBinLensRaw is an auto generated low-level Go binding around an Ethereum contract.
type IPoolIdBinLensRaw struct {
	Contract *IPoolIdBinLens // Generic contract binding to access the raw methods on
}

// IPoolIdBinLensCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IPoolIdBinLensCallerRaw struct {
	Contract *IPoolIdBinLensCaller // Generic read-only contract binding to access the raw methods on
}

// IPoolIdBinLensTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IPoolIdBinLensTransactorRaw struct {
	Contract *IPoolIdBinLensTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIPoolIdBinLens creates a new instance of IPoolIdBinLens, bound to a specific deployed contract.
func NewIPoolIdBinLens(address common.Address, backend bind.ContractBackend) (*IPoolIdBinLens, error) {
	contract, err := bindIPoolIdBinLens(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IPoolIdBinLens{IPoolIdBinLensCaller: IPoolIdBinLensCaller{contract: contract}, IPoolIdBinLensTransactor: IPoolIdBinLensTransactor{contract: contract}, IPoolIdBinLensFilterer: IPoolIdBinLensFilterer{contract: contract}}, nil
}

// NewIPoolIdBinLensCaller creates a new read-only instance of IPoolIdBinLens, bound to a specific deployed contract.
func NewIPoolIdBinLensCaller(address common.Address, caller bind.ContractCaller) (*IPoolIdBinLensCaller, error) {
	contract, err := bindIPoolIdBinLens(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IPoolIdBinLensCaller{contract: contract}, nil
}

// NewIPoolIdBinLensTransactor creates a new write-only instance of IPoolIdBinLens, bound to a specific deployed contract.
func NewIPoolIdBinLensTransactor(address common.Address, transactor bind.ContractTransactor) (*IPoolIdBinLensTransactor, error) {
	contract, err := bindIPoolIdBinLens(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IPoolIdBinLensTransactor{contract: contract}, nil
}

// NewIPoolIdBinLensFilterer creates a new log filterer instance of IPoolIdBinLens, bound to a specific deployed contract.
func NewIPoolIdBinLensFilterer(address common.Address, filterer bind.ContractFilterer) (*IPoolIdBinLensFilterer, error) {
	contract, err := bindIPoolIdBinLens(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IPoolIdBinLensFilterer{contract: contract}, nil
}

// bindIPoolIdBinLens binds a generic wrapper to an already deployed contract.
func bindIPoolIdBinLens(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IPoolIdBinLensMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IPoolIdBinLens *IPoolIdBinLensRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IPoolIdBinLens.Contract.IPoolIdBinLensCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IPoolIdBinLens *IPoolIdBinLensRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IPoolIdBinLens.Contract.IPoolIdBinLensTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IPoolIdBinLens *IPoolIdBinLensRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IPoolIdBinLens.Contract.IPoolIdBinLensTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IPoolIdBinLens *IPoolIdBinLensCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IPoolIdBinLens.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IPoolIdBinLens *IPoolIdBinLensTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IPoolIdBinLens.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IPoolIdBinLens *IPoolIdBinLensTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IPoolIdBinLens.Contract.contract.Transact(opts, method, params...)
}

// GetBin is a free data retrieval call binding the contract method 0x4580c3c5.
//
// Solidity: function getBin(bytes32 poolId, uint24 binId) view returns((uint24,uint256,uint256) bin)
func (_IPoolIdBinLens *IPoolIdBinLensCaller) GetBin(opts *bind.CallOpts, poolId [32]byte, binId *big.Int) (PopulatedBin, error) {
	var out []interface{}
	err := _IPoolIdBinLens.contract.Call(opts, &out, "getBin", poolId, binId)

	if err != nil {
		return *new(PopulatedBin), err
	}

	out0 := *abi.ConvertType(out[0], new(PopulatedBin)).(*PopulatedBin)

	return out0, err

}

// GetBin is a free data retrieval call binding the contract method 0x4580c3c5.
//
// Solidity: function getBin(bytes32 poolId, uint24 binId) view returns((uint24,uint256,uint256) bin)
func (_IPoolIdBinLens *IPoolIdBinLensSession) GetBin(poolId [32]byte, binId *big.Int) (PopulatedBin, error) {
	return _IPoolIdBinLens.Contract.GetBin(&_IPoolIdBinLens.CallOpts, poolId, binId)
}

// GetBin is a free data retrieval call binding the contract method 0x4580c3c5.
//
// Solidity: function getBin(bytes32 poolId, uint24 binId) view returns((uint24,uint256,uint256) bin)
func (_IPoolIdBinLens *IPoolIdBinLensCallerSession) GetBin(poolId [32]byte, binId *big.Int) (PopulatedBin, error) {
	return _IPoolIdBinLens.Contract.GetBin(&_IPoolIdBinLens.CallOpts, poolId, binId)
}

// GetNonEmptyBinIds is a free data retrieval call binding the contract method 0x49338e34.
//
// Solidity: function getNonEmptyBinIds(bytes32 poolId) view returns(uint24[] binIds)
func (_IPoolIdBinLens *IPoolIdBinLensCaller) GetNonEmptyBinIds(opts *bind.CallOpts, poolId [32]byte) ([]*big.Int, error) {
	var out []interface{}
	err := _IPoolIdBinLens.contract.Call(opts, &out, "getNonEmptyBinIds", poolId)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetNonEmptyBinIds is a free data retrieval call binding the contract method 0x49338e34.
//
// Solidity: function getNonEmptyBinIds(bytes32 poolId) view returns(uint24[] binIds)
func (_IPoolIdBinLens *IPoolIdBinLensSession) GetNonEmptyBinIds(poolId [32]byte) ([]*big.Int, error) {
	return _IPoolIdBinLens.Contract.GetNonEmptyBinIds(&_IPoolIdBinLens.CallOpts, poolId)
}

// GetNonEmptyBinIds is a free data retrieval call binding the contract method 0x49338e34.
//
// Solidity: function getNonEmptyBinIds(bytes32 poolId) view returns(uint24[] binIds)
func (_IPoolIdBinLens *IPoolIdBinLensCallerSession) GetNonEmptyBinIds(poolId [32]byte) ([]*big.Int, error) {
	return _IPoolIdBinLens.Contract.GetNonEmptyBinIds(&_IPoolIdBinLens.CallOpts, poolId)
}
