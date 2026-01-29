// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package uniswap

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

// PopulatedBitmap is an auto generated low-level Go binding around an user-defined struct.
type PopulatedBitmap struct {
	Index int16
	Value *big.Int
}

// PopulatedTick is an auto generated low-level Go binding around an user-defined struct.
type PopulatedTick struct {
	Tick           *big.Int
	LiquidityNet   *big.Int
	LiquidityGross *big.Int
}

// IPoolIdTickLensMetaData contains all meta data concerning the IPoolIdTickLens contract.
var IPoolIdTickLensMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"int16\",\"name\":\"fromBitmapIndex\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"toBitmapIndex\",\"type\":\"int16\"}],\"name\":\"getNonEmptyTickBitmaps\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structPopulatedBitmap[]\",\"name\":\"populatedBitmaps\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapIndex\",\"type\":\"int16\"}],\"name\":\"getPopulatedTicksInWord\",\"outputs\":[{\"components\":[{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"}],\"internalType\":\"structPopulatedTick[]\",\"name\":\"populatedTicks\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapIndex\",\"type\":\"int16\"}],\"name\":\"getPopulatedTicksInWord\",\"outputs\":[{\"components\":[{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"}],\"internalType\":\"structPopulatedTick[]\",\"name\":\"populatedTicks\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IPoolIdTickLensABI is the input ABI used to generate the binding from.
// Deprecated: Use IPoolIdTickLensMetaData.ABI instead.
var IPoolIdTickLensABI = IPoolIdTickLensMetaData.ABI

// IPoolIdTickLens is an auto generated Go binding around an Ethereum contract.
type IPoolIdTickLens struct {
	IPoolIdTickLensCaller     // Read-only binding to the contract
	IPoolIdTickLensTransactor // Write-only binding to the contract
	IPoolIdTickLensFilterer   // Log filterer for contract events
}

// IPoolIdTickLensCaller is an auto generated read-only Go binding around an Ethereum contract.
type IPoolIdTickLensCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPoolIdTickLensTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IPoolIdTickLensTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPoolIdTickLensFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IPoolIdTickLensFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IPoolIdTickLensSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IPoolIdTickLensSession struct {
	Contract     *IPoolIdTickLens  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IPoolIdTickLensCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IPoolIdTickLensCallerSession struct {
	Contract *IPoolIdTickLensCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// IPoolIdTickLensTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IPoolIdTickLensTransactorSession struct {
	Contract     *IPoolIdTickLensTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// IPoolIdTickLensRaw is an auto generated low-level Go binding around an Ethereum contract.
type IPoolIdTickLensRaw struct {
	Contract *IPoolIdTickLens // Generic contract binding to access the raw methods on
}

// IPoolIdTickLensCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IPoolIdTickLensCallerRaw struct {
	Contract *IPoolIdTickLensCaller // Generic read-only contract binding to access the raw methods on
}

// IPoolIdTickLensTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IPoolIdTickLensTransactorRaw struct {
	Contract *IPoolIdTickLensTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIPoolIdTickLens creates a new instance of IPoolIdTickLens, bound to a specific deployed contract.
func NewIPoolIdTickLens(address common.Address, backend bind.ContractBackend) (*IPoolIdTickLens, error) {
	contract, err := bindIPoolIdTickLens(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IPoolIdTickLens{IPoolIdTickLensCaller: IPoolIdTickLensCaller{contract: contract}, IPoolIdTickLensTransactor: IPoolIdTickLensTransactor{contract: contract}, IPoolIdTickLensFilterer: IPoolIdTickLensFilterer{contract: contract}}, nil
}

// NewIPoolIdTickLensCaller creates a new read-only instance of IPoolIdTickLens, bound to a specific deployed contract.
func NewIPoolIdTickLensCaller(address common.Address, caller bind.ContractCaller) (*IPoolIdTickLensCaller, error) {
	contract, err := bindIPoolIdTickLens(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IPoolIdTickLensCaller{contract: contract}, nil
}

// NewIPoolIdTickLensTransactor creates a new write-only instance of IPoolIdTickLens, bound to a specific deployed contract.
func NewIPoolIdTickLensTransactor(address common.Address, transactor bind.ContractTransactor) (*IPoolIdTickLensTransactor, error) {
	contract, err := bindIPoolIdTickLens(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IPoolIdTickLensTransactor{contract: contract}, nil
}

// NewIPoolIdTickLensFilterer creates a new log filterer instance of IPoolIdTickLens, bound to a specific deployed contract.
func NewIPoolIdTickLensFilterer(address common.Address, filterer bind.ContractFilterer) (*IPoolIdTickLensFilterer, error) {
	contract, err := bindIPoolIdTickLens(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IPoolIdTickLensFilterer{contract: contract}, nil
}

// bindIPoolIdTickLens binds a generic wrapper to an already deployed contract.
func bindIPoolIdTickLens(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IPoolIdTickLensMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IPoolIdTickLens *IPoolIdTickLensRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IPoolIdTickLens.Contract.IPoolIdTickLensCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IPoolIdTickLens *IPoolIdTickLensRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IPoolIdTickLens.Contract.IPoolIdTickLensTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IPoolIdTickLens *IPoolIdTickLensRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IPoolIdTickLens.Contract.IPoolIdTickLensTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IPoolIdTickLens *IPoolIdTickLensCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IPoolIdTickLens.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IPoolIdTickLens *IPoolIdTickLensTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IPoolIdTickLens.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IPoolIdTickLens *IPoolIdTickLensTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IPoolIdTickLens.Contract.contract.Transact(opts, method, params...)
}

// GetNonEmptyTickBitmaps is a free data retrieval call binding the contract method 0x59fe9c8c.
//
// Solidity: function getNonEmptyTickBitmaps(bytes32 poolId, int16 fromBitmapIndex, int16 toBitmapIndex) view returns((int16,uint256)[] populatedBitmaps)
func (_IPoolIdTickLens *IPoolIdTickLensCaller) GetNonEmptyTickBitmaps(opts *bind.CallOpts, poolId [32]byte, fromBitmapIndex int16, toBitmapIndex int16) ([]PopulatedBitmap, error) {
	var out []interface{}
	err := _IPoolIdTickLens.contract.Call(opts, &out, "getNonEmptyTickBitmaps", poolId, fromBitmapIndex, toBitmapIndex)

	if err != nil {
		return *new([]PopulatedBitmap), err
	}

	out0 := *abi.ConvertType(out[0], new([]PopulatedBitmap)).(*[]PopulatedBitmap)

	return out0, err

}

// GetNonEmptyTickBitmaps is a free data retrieval call binding the contract method 0x59fe9c8c.
//
// Solidity: function getNonEmptyTickBitmaps(bytes32 poolId, int16 fromBitmapIndex, int16 toBitmapIndex) view returns((int16,uint256)[] populatedBitmaps)
func (_IPoolIdTickLens *IPoolIdTickLensSession) GetNonEmptyTickBitmaps(poolId [32]byte, fromBitmapIndex int16, toBitmapIndex int16) ([]PopulatedBitmap, error) {
	return _IPoolIdTickLens.Contract.GetNonEmptyTickBitmaps(&_IPoolIdTickLens.CallOpts, poolId, fromBitmapIndex, toBitmapIndex)
}

// GetNonEmptyTickBitmaps is a free data retrieval call binding the contract method 0x59fe9c8c.
//
// Solidity: function getNonEmptyTickBitmaps(bytes32 poolId, int16 fromBitmapIndex, int16 toBitmapIndex) view returns((int16,uint256)[] populatedBitmaps)
func (_IPoolIdTickLens *IPoolIdTickLensCallerSession) GetNonEmptyTickBitmaps(poolId [32]byte, fromBitmapIndex int16, toBitmapIndex int16) ([]PopulatedBitmap, error) {
	return _IPoolIdTickLens.Contract.GetNonEmptyTickBitmaps(&_IPoolIdTickLens.CallOpts, poolId, fromBitmapIndex, toBitmapIndex)
}

// GetPopulatedTicksInWord is a free data retrieval call binding the contract method 0xb4cf4996.
//
// Solidity: function getPopulatedTicksInWord(bytes32 poolId, int16 tickBitmapIndex) view returns((int24,int128,uint128)[] populatedTicks)
func (_IPoolIdTickLens *IPoolIdTickLensCaller) GetPopulatedTicksInWord(opts *bind.CallOpts, poolId [32]byte, tickBitmapIndex int16) ([]PopulatedTick, error) {
	var out []interface{}
	err := _IPoolIdTickLens.contract.Call(opts, &out, "getPopulatedTicksInWord", poolId, tickBitmapIndex)

	if err != nil {
		return *new([]PopulatedTick), err
	}

	out0 := *abi.ConvertType(out[0], new([]PopulatedTick)).(*[]PopulatedTick)

	return out0, err

}

// GetPopulatedTicksInWord is a free data retrieval call binding the contract method 0xb4cf4996.
//
// Solidity: function getPopulatedTicksInWord(bytes32 poolId, int16 tickBitmapIndex) view returns((int24,int128,uint128)[] populatedTicks)
func (_IPoolIdTickLens *IPoolIdTickLensSession) GetPopulatedTicksInWord(poolId [32]byte, tickBitmapIndex int16) ([]PopulatedTick, error) {
	return _IPoolIdTickLens.Contract.GetPopulatedTicksInWord(&_IPoolIdTickLens.CallOpts, poolId, tickBitmapIndex)
}

// GetPopulatedTicksInWord is a free data retrieval call binding the contract method 0xb4cf4996.
//
// Solidity: function getPopulatedTicksInWord(bytes32 poolId, int16 tickBitmapIndex) view returns((int24,int128,uint128)[] populatedTicks)
func (_IPoolIdTickLens *IPoolIdTickLensCallerSession) GetPopulatedTicksInWord(poolId [32]byte, tickBitmapIndex int16) ([]PopulatedTick, error) {
	return _IPoolIdTickLens.Contract.GetPopulatedTicksInWord(&_IPoolIdTickLens.CallOpts, poolId, tickBitmapIndex)
}

// GetPopulatedTicksInWord0 is a free data retrieval call binding the contract method 0xcc790d9e.
//
// Solidity: function getPopulatedTicksInWord(bytes32 poolId, int24 tickSpacing, int16 tickBitmapIndex) view returns((int24,int128,uint128)[] populatedTicks)
func (_IPoolIdTickLens *IPoolIdTickLensCaller) GetPopulatedTicksInWord0(opts *bind.CallOpts, poolId [32]byte, tickSpacing *big.Int, tickBitmapIndex int16) ([]PopulatedTick, error) {
	var out []interface{}
	err := _IPoolIdTickLens.contract.Call(opts, &out, "getPopulatedTicksInWord0", poolId, tickSpacing, tickBitmapIndex)

	if err != nil {
		return *new([]PopulatedTick), err
	}

	out0 := *abi.ConvertType(out[0], new([]PopulatedTick)).(*[]PopulatedTick)

	return out0, err

}

// GetPopulatedTicksInWord0 is a free data retrieval call binding the contract method 0xcc790d9e.
//
// Solidity: function getPopulatedTicksInWord(bytes32 poolId, int24 tickSpacing, int16 tickBitmapIndex) view returns((int24,int128,uint128)[] populatedTicks)
func (_IPoolIdTickLens *IPoolIdTickLensSession) GetPopulatedTicksInWord0(poolId [32]byte, tickSpacing *big.Int, tickBitmapIndex int16) ([]PopulatedTick, error) {
	return _IPoolIdTickLens.Contract.GetPopulatedTicksInWord0(&_IPoolIdTickLens.CallOpts, poolId, tickSpacing, tickBitmapIndex)
}

// GetPopulatedTicksInWord0 is a free data retrieval call binding the contract method 0xcc790d9e.
//
// Solidity: function getPopulatedTicksInWord(bytes32 poolId, int24 tickSpacing, int16 tickBitmapIndex) view returns((int24,int128,uint128)[] populatedTicks)
func (_IPoolIdTickLens *IPoolIdTickLensCallerSession) GetPopulatedTicksInWord0(poolId [32]byte, tickSpacing *big.Int, tickBitmapIndex int16) ([]PopulatedTick, error) {
	return _IPoolIdTickLens.Contract.GetPopulatedTicksInWord0(&_IPoolIdTickLens.CallOpts, poolId, tickSpacing, tickBitmapIndex)
}
