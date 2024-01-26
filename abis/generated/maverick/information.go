// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package maverick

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

// IPoolInformationBinInfo is an auto generated low-level Go binding around an user-defined struct.
type IPoolInformationBinInfo struct {
	Id        *big.Int
	Kind      uint8
	LowerTick int32
	ReserveA  *big.Int
	ReserveB  *big.Int
	MergeId   *big.Int
}

// IPoolInformationBinState is an auto generated low-level Go binding around an user-defined struct.
type IPoolInformationBinState struct {
	ReserveA        *big.Int
	ReserveB        *big.Int
	MergeBinBalance *big.Int
	MergeId         *big.Int
	TotalSupply     *big.Int
	Kind            uint8
	LowerTick       int32
}

// MaverickPoolInformationMetaData contains all meta data concerning the MaverickPoolInformation contract.
var MaverickPoolInformationMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"}],\"name\":\"PRBMathUD60x18__SqrtOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"prod1\",\"type\":\"uint256\"}],\"name\":\"PRBMath__MulDivFixedPointOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"prod1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"denominator\",\"type\":\"uint256\"}],\"name\":\"PRBMath__MulDivOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"activeTickLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"sqrtPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveB\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"bool\",\"name\":\"tokenAIn\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"exactOutput\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"sqrtPriceLimit\",\"type\":\"uint256\"}],\"name\":\"calculateSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"returnAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"startBinIndex\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"endBinIndex\",\"type\":\"uint128\"}],\"name\":\"getActiveBins\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"id\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"lowerTick\",\"type\":\"int32\"},{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"mergeId\",\"type\":\"uint128\"}],\"internalType\":\"structIPoolInformation.BinInfo[]\",\"name\":\"bins\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"binId\",\"type\":\"uint128\"}],\"name\":\"getBinDepth\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"depth\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"tick\",\"type\":\"int32\"}],\"name\":\"getBinsAtTick\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"mergeBinBalance\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"mergeId\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"lowerTick\",\"type\":\"int32\"}],\"internalType\":\"structIPoolInformation.BinState[]\",\"name\":\"bins\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getSqrtPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"sqrtPrice\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"_data\",\"type\":\"bytes\"}],\"name\":\"swapCallback\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"tick\",\"type\":\"int32\"}],\"name\":\"tickLiquidity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"sqrtPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reserveB\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// MaverickPoolInformationABI is the input ABI used to generate the binding from.
// Deprecated: Use MaverickPoolInformationMetaData.ABI instead.
var MaverickPoolInformationABI = MaverickPoolInformationMetaData.ABI

// MaverickPoolInformation is an auto generated Go binding around an Ethereum contract.
type MaverickPoolInformation struct {
	MaverickPoolInformationCaller     // Read-only binding to the contract
	MaverickPoolInformationTransactor // Write-only binding to the contract
	MaverickPoolInformationFilterer   // Log filterer for contract events
}

// MaverickPoolInformationCaller is an auto generated read-only Go binding around an Ethereum contract.
type MaverickPoolInformationCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickPoolInformationTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MaverickPoolInformationTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickPoolInformationFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MaverickPoolInformationFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickPoolInformationSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MaverickPoolInformationSession struct {
	Contract     *MaverickPoolInformation // Generic contract binding to set the session for
	CallOpts     bind.CallOpts            // Call options to use throughout this session
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// MaverickPoolInformationCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MaverickPoolInformationCallerSession struct {
	Contract *MaverickPoolInformationCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                  // Call options to use throughout this session
}

// MaverickPoolInformationTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MaverickPoolInformationTransactorSession struct {
	Contract     *MaverickPoolInformationTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                  // Transaction auth options to use throughout this session
}

// MaverickPoolInformationRaw is an auto generated low-level Go binding around an Ethereum contract.
type MaverickPoolInformationRaw struct {
	Contract *MaverickPoolInformation // Generic contract binding to access the raw methods on
}

// MaverickPoolInformationCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MaverickPoolInformationCallerRaw struct {
	Contract *MaverickPoolInformationCaller // Generic read-only contract binding to access the raw methods on
}

// MaverickPoolInformationTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MaverickPoolInformationTransactorRaw struct {
	Contract *MaverickPoolInformationTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMaverickPoolInformation creates a new instance of MaverickPoolInformation, bound to a specific deployed contract.
func NewMaverickPoolInformation(address common.Address, backend bind.ContractBackend) (*MaverickPoolInformation, error) {
	contract, err := bindMaverickPoolInformation(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolInformation{MaverickPoolInformationCaller: MaverickPoolInformationCaller{contract: contract}, MaverickPoolInformationTransactor: MaverickPoolInformationTransactor{contract: contract}, MaverickPoolInformationFilterer: MaverickPoolInformationFilterer{contract: contract}}, nil
}

// NewMaverickPoolInformationCaller creates a new read-only instance of MaverickPoolInformation, bound to a specific deployed contract.
func NewMaverickPoolInformationCaller(address common.Address, caller bind.ContractCaller) (*MaverickPoolInformationCaller, error) {
	contract, err := bindMaverickPoolInformation(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolInformationCaller{contract: contract}, nil
}

// NewMaverickPoolInformationTransactor creates a new write-only instance of MaverickPoolInformation, bound to a specific deployed contract.
func NewMaverickPoolInformationTransactor(address common.Address, transactor bind.ContractTransactor) (*MaverickPoolInformationTransactor, error) {
	contract, err := bindMaverickPoolInformation(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolInformationTransactor{contract: contract}, nil
}

// NewMaverickPoolInformationFilterer creates a new log filterer instance of MaverickPoolInformation, bound to a specific deployed contract.
func NewMaverickPoolInformationFilterer(address common.Address, filterer bind.ContractFilterer) (*MaverickPoolInformationFilterer, error) {
	contract, err := bindMaverickPoolInformation(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MaverickPoolInformationFilterer{contract: contract}, nil
}

// bindMaverickPoolInformation binds a generic wrapper to an already deployed contract.
func bindMaverickPoolInformation(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MaverickPoolInformationMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickPoolInformation *MaverickPoolInformationRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickPoolInformation.Contract.MaverickPoolInformationCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickPoolInformation *MaverickPoolInformationRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickPoolInformation.Contract.MaverickPoolInformationTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickPoolInformation *MaverickPoolInformationRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickPoolInformation.Contract.MaverickPoolInformationTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickPoolInformation *MaverickPoolInformationCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickPoolInformation.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickPoolInformation *MaverickPoolInformationTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickPoolInformation.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickPoolInformation *MaverickPoolInformationTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickPoolInformation.Contract.contract.Transact(opts, method, params...)
}

// ActiveTickLiquidity is a free data retrieval call binding the contract method 0xa3a5d06d.
//
// Solidity: function activeTickLiquidity(address pool) view returns(uint256 sqrtPrice, uint256 liquidity, uint256 reserveA, uint256 reserveB)
func (_MaverickPoolInformation *MaverickPoolInformationCaller) ActiveTickLiquidity(opts *bind.CallOpts, pool common.Address) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
	ReserveA  *big.Int
	ReserveB  *big.Int
}, error) {
	var out []interface{}
	err := _MaverickPoolInformation.contract.Call(opts, &out, "activeTickLiquidity", pool)

	outstruct := new(struct {
		SqrtPrice *big.Int
		Liquidity *big.Int
		ReserveA  *big.Int
		ReserveB  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SqrtPrice = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Liquidity = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ReserveA = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ReserveB = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// ActiveTickLiquidity is a free data retrieval call binding the contract method 0xa3a5d06d.
//
// Solidity: function activeTickLiquidity(address pool) view returns(uint256 sqrtPrice, uint256 liquidity, uint256 reserveA, uint256 reserveB)
func (_MaverickPoolInformation *MaverickPoolInformationSession) ActiveTickLiquidity(pool common.Address) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
	ReserveA  *big.Int
	ReserveB  *big.Int
}, error) {
	return _MaverickPoolInformation.Contract.ActiveTickLiquidity(&_MaverickPoolInformation.CallOpts, pool)
}

// ActiveTickLiquidity is a free data retrieval call binding the contract method 0xa3a5d06d.
//
// Solidity: function activeTickLiquidity(address pool) view returns(uint256 sqrtPrice, uint256 liquidity, uint256 reserveA, uint256 reserveB)
func (_MaverickPoolInformation *MaverickPoolInformationCallerSession) ActiveTickLiquidity(pool common.Address) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
	ReserveA  *big.Int
	ReserveB  *big.Int
}, error) {
	return _MaverickPoolInformation.Contract.ActiveTickLiquidity(&_MaverickPoolInformation.CallOpts, pool)
}

// GetActiveBins is a free data retrieval call binding the contract method 0x2d4c5a38.
//
// Solidity: function getActiveBins(address pool, uint128 startBinIndex, uint128 endBinIndex) view returns((uint128,uint8,int32,uint128,uint128,uint128)[] bins)
func (_MaverickPoolInformation *MaverickPoolInformationCaller) GetActiveBins(opts *bind.CallOpts, pool common.Address, startBinIndex *big.Int, endBinIndex *big.Int) ([]IPoolInformationBinInfo, error) {
	var out []interface{}
	err := _MaverickPoolInformation.contract.Call(opts, &out, "getActiveBins", pool, startBinIndex, endBinIndex)

	if err != nil {
		return *new([]IPoolInformationBinInfo), err
	}

	out0 := *abi.ConvertType(out[0], new([]IPoolInformationBinInfo)).(*[]IPoolInformationBinInfo)

	return out0, err

}

// GetActiveBins is a free data retrieval call binding the contract method 0x2d4c5a38.
//
// Solidity: function getActiveBins(address pool, uint128 startBinIndex, uint128 endBinIndex) view returns((uint128,uint8,int32,uint128,uint128,uint128)[] bins)
func (_MaverickPoolInformation *MaverickPoolInformationSession) GetActiveBins(pool common.Address, startBinIndex *big.Int, endBinIndex *big.Int) ([]IPoolInformationBinInfo, error) {
	return _MaverickPoolInformation.Contract.GetActiveBins(&_MaverickPoolInformation.CallOpts, pool, startBinIndex, endBinIndex)
}

// GetActiveBins is a free data retrieval call binding the contract method 0x2d4c5a38.
//
// Solidity: function getActiveBins(address pool, uint128 startBinIndex, uint128 endBinIndex) view returns((uint128,uint8,int32,uint128,uint128,uint128)[] bins)
func (_MaverickPoolInformation *MaverickPoolInformationCallerSession) GetActiveBins(pool common.Address, startBinIndex *big.Int, endBinIndex *big.Int) ([]IPoolInformationBinInfo, error) {
	return _MaverickPoolInformation.Contract.GetActiveBins(&_MaverickPoolInformation.CallOpts, pool, startBinIndex, endBinIndex)
}

// GetBinDepth is a free data retrieval call binding the contract method 0x136c7589.
//
// Solidity: function getBinDepth(address pool, uint128 binId) view returns(uint256 depth)
func (_MaverickPoolInformation *MaverickPoolInformationCaller) GetBinDepth(opts *bind.CallOpts, pool common.Address, binId *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPoolInformation.contract.Call(opts, &out, "getBinDepth", pool, binId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBinDepth is a free data retrieval call binding the contract method 0x136c7589.
//
// Solidity: function getBinDepth(address pool, uint128 binId) view returns(uint256 depth)
func (_MaverickPoolInformation *MaverickPoolInformationSession) GetBinDepth(pool common.Address, binId *big.Int) (*big.Int, error) {
	return _MaverickPoolInformation.Contract.GetBinDepth(&_MaverickPoolInformation.CallOpts, pool, binId)
}

// GetBinDepth is a free data retrieval call binding the contract method 0x136c7589.
//
// Solidity: function getBinDepth(address pool, uint128 binId) view returns(uint256 depth)
func (_MaverickPoolInformation *MaverickPoolInformationCallerSession) GetBinDepth(pool common.Address, binId *big.Int) (*big.Int, error) {
	return _MaverickPoolInformation.Contract.GetBinDepth(&_MaverickPoolInformation.CallOpts, pool, binId)
}

// GetBinsAtTick is a free data retrieval call binding the contract method 0xd12e2bb2.
//
// Solidity: function getBinsAtTick(address pool, int32 tick) view returns((uint128,uint128,uint128,uint128,uint128,uint8,int32)[] bins)
func (_MaverickPoolInformation *MaverickPoolInformationCaller) GetBinsAtTick(opts *bind.CallOpts, pool common.Address, tick int32) ([]IPoolInformationBinState, error) {
	var out []interface{}
	err := _MaverickPoolInformation.contract.Call(opts, &out, "getBinsAtTick", pool, tick)

	if err != nil {
		return *new([]IPoolInformationBinState), err
	}

	out0 := *abi.ConvertType(out[0], new([]IPoolInformationBinState)).(*[]IPoolInformationBinState)

	return out0, err

}

// GetBinsAtTick is a free data retrieval call binding the contract method 0xd12e2bb2.
//
// Solidity: function getBinsAtTick(address pool, int32 tick) view returns((uint128,uint128,uint128,uint128,uint128,uint8,int32)[] bins)
func (_MaverickPoolInformation *MaverickPoolInformationSession) GetBinsAtTick(pool common.Address, tick int32) ([]IPoolInformationBinState, error) {
	return _MaverickPoolInformation.Contract.GetBinsAtTick(&_MaverickPoolInformation.CallOpts, pool, tick)
}

// GetBinsAtTick is a free data retrieval call binding the contract method 0xd12e2bb2.
//
// Solidity: function getBinsAtTick(address pool, int32 tick) view returns((uint128,uint128,uint128,uint128,uint128,uint8,int32)[] bins)
func (_MaverickPoolInformation *MaverickPoolInformationCallerSession) GetBinsAtTick(pool common.Address, tick int32) ([]IPoolInformationBinState, error) {
	return _MaverickPoolInformation.Contract.GetBinsAtTick(&_MaverickPoolInformation.CallOpts, pool, tick)
}

// GetSqrtPrice is a free data retrieval call binding the contract method 0x91c0914e.
//
// Solidity: function getSqrtPrice(address pool) view returns(uint256 sqrtPrice)
func (_MaverickPoolInformation *MaverickPoolInformationCaller) GetSqrtPrice(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MaverickPoolInformation.contract.Call(opts, &out, "getSqrtPrice", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSqrtPrice is a free data retrieval call binding the contract method 0x91c0914e.
//
// Solidity: function getSqrtPrice(address pool) view returns(uint256 sqrtPrice)
func (_MaverickPoolInformation *MaverickPoolInformationSession) GetSqrtPrice(pool common.Address) (*big.Int, error) {
	return _MaverickPoolInformation.Contract.GetSqrtPrice(&_MaverickPoolInformation.CallOpts, pool)
}

// GetSqrtPrice is a free data retrieval call binding the contract method 0x91c0914e.
//
// Solidity: function getSqrtPrice(address pool) view returns(uint256 sqrtPrice)
func (_MaverickPoolInformation *MaverickPoolInformationCallerSession) GetSqrtPrice(pool common.Address) (*big.Int, error) {
	return _MaverickPoolInformation.Contract.GetSqrtPrice(&_MaverickPoolInformation.CallOpts, pool)
}

// SwapCallback is a free data retrieval call binding the contract method 0x923b8a2a.
//
// Solidity: function swapCallback(uint256 amountIn, uint256 amountOut, bytes _data) pure returns()
func (_MaverickPoolInformation *MaverickPoolInformationCaller) SwapCallback(opts *bind.CallOpts, amountIn *big.Int, amountOut *big.Int, _data []byte) error {
	var out []interface{}
	err := _MaverickPoolInformation.contract.Call(opts, &out, "swapCallback", amountIn, amountOut, _data)

	if err != nil {
		return err
	}

	return err

}

// SwapCallback is a free data retrieval call binding the contract method 0x923b8a2a.
//
// Solidity: function swapCallback(uint256 amountIn, uint256 amountOut, bytes _data) pure returns()
func (_MaverickPoolInformation *MaverickPoolInformationSession) SwapCallback(amountIn *big.Int, amountOut *big.Int, _data []byte) error {
	return _MaverickPoolInformation.Contract.SwapCallback(&_MaverickPoolInformation.CallOpts, amountIn, amountOut, _data)
}

// SwapCallback is a free data retrieval call binding the contract method 0x923b8a2a.
//
// Solidity: function swapCallback(uint256 amountIn, uint256 amountOut, bytes _data) pure returns()
func (_MaverickPoolInformation *MaverickPoolInformationCallerSession) SwapCallback(amountIn *big.Int, amountOut *big.Int, _data []byte) error {
	return _MaverickPoolInformation.Contract.SwapCallback(&_MaverickPoolInformation.CallOpts, amountIn, amountOut, _data)
}

// TickLiquidity is a free data retrieval call binding the contract method 0xd388a5a6.
//
// Solidity: function tickLiquidity(address pool, int32 tick) view returns(uint256 sqrtPrice, uint256 liquidity, uint256 reserveA, uint256 reserveB)
func (_MaverickPoolInformation *MaverickPoolInformationCaller) TickLiquidity(opts *bind.CallOpts, pool common.Address, tick int32) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
	ReserveA  *big.Int
	ReserveB  *big.Int
}, error) {
	var out []interface{}
	err := _MaverickPoolInformation.contract.Call(opts, &out, "tickLiquidity", pool, tick)

	outstruct := new(struct {
		SqrtPrice *big.Int
		Liquidity *big.Int
		ReserveA  *big.Int
		ReserveB  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SqrtPrice = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Liquidity = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ReserveA = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ReserveB = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// TickLiquidity is a free data retrieval call binding the contract method 0xd388a5a6.
//
// Solidity: function tickLiquidity(address pool, int32 tick) view returns(uint256 sqrtPrice, uint256 liquidity, uint256 reserveA, uint256 reserveB)
func (_MaverickPoolInformation *MaverickPoolInformationSession) TickLiquidity(pool common.Address, tick int32) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
	ReserveA  *big.Int
	ReserveB  *big.Int
}, error) {
	return _MaverickPoolInformation.Contract.TickLiquidity(&_MaverickPoolInformation.CallOpts, pool, tick)
}

// TickLiquidity is a free data retrieval call binding the contract method 0xd388a5a6.
//
// Solidity: function tickLiquidity(address pool, int32 tick) view returns(uint256 sqrtPrice, uint256 liquidity, uint256 reserveA, uint256 reserveB)
func (_MaverickPoolInformation *MaverickPoolInformationCallerSession) TickLiquidity(pool common.Address, tick int32) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
	ReserveA  *big.Int
	ReserveB  *big.Int
}, error) {
	return _MaverickPoolInformation.Contract.TickLiquidity(&_MaverickPoolInformation.CallOpts, pool, tick)
}

// CalculateSwap is a paid mutator transaction binding the contract method 0x2764cd0b.
//
// Solidity: function calculateSwap(address pool, uint128 amount, bool tokenAIn, bool exactOutput, uint256 sqrtPriceLimit) returns(uint256 returnAmount)
func (_MaverickPoolInformation *MaverickPoolInformationTransactor) CalculateSwap(opts *bind.TransactOpts, pool common.Address, amount *big.Int, tokenAIn bool, exactOutput bool, sqrtPriceLimit *big.Int) (*types.Transaction, error) {
	return _MaverickPoolInformation.contract.Transact(opts, "calculateSwap", pool, amount, tokenAIn, exactOutput, sqrtPriceLimit)
}

// CalculateSwap is a paid mutator transaction binding the contract method 0x2764cd0b.
//
// Solidity: function calculateSwap(address pool, uint128 amount, bool tokenAIn, bool exactOutput, uint256 sqrtPriceLimit) returns(uint256 returnAmount)
func (_MaverickPoolInformation *MaverickPoolInformationSession) CalculateSwap(pool common.Address, amount *big.Int, tokenAIn bool, exactOutput bool, sqrtPriceLimit *big.Int) (*types.Transaction, error) {
	return _MaverickPoolInformation.Contract.CalculateSwap(&_MaverickPoolInformation.TransactOpts, pool, amount, tokenAIn, exactOutput, sqrtPriceLimit)
}

// CalculateSwap is a paid mutator transaction binding the contract method 0x2764cd0b.
//
// Solidity: function calculateSwap(address pool, uint128 amount, bool tokenAIn, bool exactOutput, uint256 sqrtPriceLimit) returns(uint256 returnAmount)
func (_MaverickPoolInformation *MaverickPoolInformationTransactorSession) CalculateSwap(pool common.Address, amount *big.Int, tokenAIn bool, exactOutput bool, sqrtPriceLimit *big.Int) (*types.Transaction, error) {
	return _MaverickPoolInformation.Contract.CalculateSwap(&_MaverickPoolInformation.TransactOpts, pool, amount, tokenAIn, exactOutput, sqrtPriceLimit)
}
