// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package algebra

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

// IAlgebraStateMulticallGlobalState is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraStateMulticallGlobalState struct {
	Price              *big.Int
	Tick               *big.Int
	Fee                uint16
	TimepointIndex     uint16
	CommunityFeeToken0 uint8
	CommunityFeeToken1 uint8
	Unlocked           bool
}

// IAlgebraStateMulticallStateResult is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraStateMulticallStateResult struct {
	Pool                common.Address
	BlockTimestamp      *big.Int
	GlobalState         IAlgebraStateMulticallGlobalState
	Liquidity           *big.Int
	TickSpacing         *big.Int
	MaxLiquidityPerTick *big.Int
	Timepoints          IAlgebraStateMulticallTimepoints
	TickBitmap          []IAlgebraStateMulticallTickBitMapMappings
	Ticks               []IAlgebraStateMulticallTickInfoMappings
}

// IAlgebraStateMulticallTickBitMapMappings is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraStateMulticallTickBitMapMappings struct {
	Index int16
	Value *big.Int
}

// IAlgebraStateMulticallTickInfo is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraStateMulticallTickInfo struct {
	LiquidityGross                 *big.Int
	LiquidityNet                   *big.Int
	TickCumulativeOutside          *big.Int
	SecondsPerLiquidityOutsideX128 *big.Int
	SecondsOutside                 uint32
	Initialized                    bool
}

// IAlgebraStateMulticallTickInfoMappings is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraStateMulticallTickInfoMappings struct {
	Index *big.Int
	Value IAlgebraStateMulticallTickInfo
}

// IAlgebraStateMulticallTimepoints is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraStateMulticallTimepoints struct {
	Initialized                   bool
	BlockTimestamp                uint32
	TickCumulative                *big.Int
	SecondsPerLiquidityCumulative *big.Int
	VolatilityCumulative          *big.Int
	AverageTick                   *big.Int
	VolumePerLiquidityCumulative  *big.Int
}

// AlgebraStateMulticallMetaData contains all meta data concerning the AlgebraStateMulticall contract.
var AlgebraStateMulticallMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraStateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraStateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIAlgebraStateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraStateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullState\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"fee\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken0\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken1\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraStateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulative\",\"type\":\"uint160\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint144\",\"name\":\"volumePerLiquidityCumulative\",\"type\":\"uint144\"}],\"internalType\":\"structIAlgebraStateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraStateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraStateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIAlgebraStateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIAlgebraStateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"leftBitmapAmount\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"rightBitmapAmount\",\"type\":\"int16\"}],\"name\":\"getFullStateWithRelativeBitmaps\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"fee\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken0\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken1\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraStateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulative\",\"type\":\"uint160\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint144\",\"name\":\"volumePerLiquidityCumulative\",\"type\":\"uint144\"}],\"internalType\":\"structIAlgebraStateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraStateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraStateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIAlgebraStateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIAlgebraStateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullStateWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"fee\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken0\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken1\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraStateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulative\",\"type\":\"uint160\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint144\",\"name\":\"volumePerLiquidityCumulative\",\"type\":\"uint144\"}],\"internalType\":\"structIAlgebraStateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraStateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraStateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIAlgebraStateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIAlgebraStateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// AlgebraStateMulticallABI is the input ABI used to generate the binding from.
// Deprecated: Use AlgebraStateMulticallMetaData.ABI instead.
var AlgebraStateMulticallABI = AlgebraStateMulticallMetaData.ABI

// AlgebraStateMulticall is an auto generated Go binding around an Ethereum contract.
type AlgebraStateMulticall struct {
	AlgebraStateMulticallCaller     // Read-only binding to the contract
	AlgebraStateMulticallTransactor // Write-only binding to the contract
	AlgebraStateMulticallFilterer   // Log filterer for contract events
}

// AlgebraStateMulticallCaller is an auto generated read-only Go binding around an Ethereum contract.
type AlgebraStateMulticallCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraStateMulticallTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AlgebraStateMulticallTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraStateMulticallFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AlgebraStateMulticallFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraStateMulticallSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AlgebraStateMulticallSession struct {
	Contract     *AlgebraStateMulticall // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// AlgebraStateMulticallCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AlgebraStateMulticallCallerSession struct {
	Contract *AlgebraStateMulticallCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// AlgebraStateMulticallTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AlgebraStateMulticallTransactorSession struct {
	Contract     *AlgebraStateMulticallTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// AlgebraStateMulticallRaw is an auto generated low-level Go binding around an Ethereum contract.
type AlgebraStateMulticallRaw struct {
	Contract *AlgebraStateMulticall // Generic contract binding to access the raw methods on
}

// AlgebraStateMulticallCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AlgebraStateMulticallCallerRaw struct {
	Contract *AlgebraStateMulticallCaller // Generic read-only contract binding to access the raw methods on
}

// AlgebraStateMulticallTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AlgebraStateMulticallTransactorRaw struct {
	Contract *AlgebraStateMulticallTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAlgebraStateMulticall creates a new instance of AlgebraStateMulticall, bound to a specific deployed contract.
func NewAlgebraStateMulticall(address common.Address, backend bind.ContractBackend) (*AlgebraStateMulticall, error) {
	contract, err := bindAlgebraStateMulticall(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AlgebraStateMulticall{AlgebraStateMulticallCaller: AlgebraStateMulticallCaller{contract: contract}, AlgebraStateMulticallTransactor: AlgebraStateMulticallTransactor{contract: contract}, AlgebraStateMulticallFilterer: AlgebraStateMulticallFilterer{contract: contract}}, nil
}

// NewAlgebraStateMulticallCaller creates a new read-only instance of AlgebraStateMulticall, bound to a specific deployed contract.
func NewAlgebraStateMulticallCaller(address common.Address, caller bind.ContractCaller) (*AlgebraStateMulticallCaller, error) {
	contract, err := bindAlgebraStateMulticall(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AlgebraStateMulticallCaller{contract: contract}, nil
}

// NewAlgebraStateMulticallTransactor creates a new write-only instance of AlgebraStateMulticall, bound to a specific deployed contract.
func NewAlgebraStateMulticallTransactor(address common.Address, transactor bind.ContractTransactor) (*AlgebraStateMulticallTransactor, error) {
	contract, err := bindAlgebraStateMulticall(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AlgebraStateMulticallTransactor{contract: contract}, nil
}

// NewAlgebraStateMulticallFilterer creates a new log filterer instance of AlgebraStateMulticall, bound to a specific deployed contract.
func NewAlgebraStateMulticallFilterer(address common.Address, filterer bind.ContractFilterer) (*AlgebraStateMulticallFilterer, error) {
	contract, err := bindAlgebraStateMulticall(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AlgebraStateMulticallFilterer{contract: contract}, nil
}

// bindAlgebraStateMulticall binds a generic wrapper to an already deployed contract.
func bindAlgebraStateMulticall(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AlgebraStateMulticallMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AlgebraStateMulticall *AlgebraStateMulticallRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AlgebraStateMulticall.Contract.AlgebraStateMulticallCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AlgebraStateMulticall *AlgebraStateMulticallRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AlgebraStateMulticall.Contract.AlgebraStateMulticallTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AlgebraStateMulticall *AlgebraStateMulticallRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AlgebraStateMulticall.Contract.AlgebraStateMulticallTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AlgebraStateMulticall *AlgebraStateMulticallCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AlgebraStateMulticall.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AlgebraStateMulticall *AlgebraStateMulticallTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AlgebraStateMulticall.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AlgebraStateMulticall *AlgebraStateMulticallTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AlgebraStateMulticall.Contract.contract.Transact(opts, method, params...)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_AlgebraStateMulticall *AlgebraStateMulticallCaller) GetAdditionalBitmapWithTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IAlgebraStateMulticallTickBitMapMappings
	Ticks      []IAlgebraStateMulticallTickInfoMappings
}, error) {
	var out []interface{}
	err := _AlgebraStateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	outstruct := new(struct {
		TickBitmap []IAlgebraStateMulticallTickBitMapMappings
		Ticks      []IAlgebraStateMulticallTickInfoMappings
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TickBitmap = *abi.ConvertType(out[0], new([]IAlgebraStateMulticallTickBitMapMappings)).(*[]IAlgebraStateMulticallTickBitMapMappings)
	outstruct.Ticks = *abi.ConvertType(out[1], new([]IAlgebraStateMulticallTickInfoMappings)).(*[]IAlgebraStateMulticallTickInfoMappings)

	return *outstruct, err

}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_AlgebraStateMulticall *AlgebraStateMulticallSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IAlgebraStateMulticallTickBitMapMappings
	Ticks      []IAlgebraStateMulticallTickInfoMappings
}, error) {
	return _AlgebraStateMulticall.Contract.GetAdditionalBitmapWithTicks(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_AlgebraStateMulticall *AlgebraStateMulticallCallerSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IAlgebraStateMulticallTickBitMapMappings
	Ticks      []IAlgebraStateMulticallTickInfoMappings
}, error) {
	return _AlgebraStateMulticall.Contract.GetAdditionalBitmapWithTicks(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_AlgebraStateMulticall *AlgebraStateMulticallCaller) GetAdditionalBitmapWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]IAlgebraStateMulticallTickBitMapMappings, error) {
	var out []interface{}
	err := _AlgebraStateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithoutTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new([]IAlgebraStateMulticallTickBitMapMappings), err
	}

	out0 := *abi.ConvertType(out[0], new([]IAlgebraStateMulticallTickBitMapMappings)).(*[]IAlgebraStateMulticallTickBitMapMappings)

	return out0, err

}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_AlgebraStateMulticall *AlgebraStateMulticallSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]IAlgebraStateMulticallTickBitMapMappings, error) {
	return _AlgebraStateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_AlgebraStateMulticall *AlgebraStateMulticallCallerSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]IAlgebraStateMulticallTickBitMapMappings, error) {
	return _AlgebraStateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallCaller) GetFullState(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraStateMulticallStateResult, error) {
	var out []interface{}
	err := _AlgebraStateMulticall.contract.Call(opts, &out, "getFullState", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(IAlgebraStateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IAlgebraStateMulticallStateResult)).(*IAlgebraStateMulticallStateResult)

	return out0, err

}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraStateMulticallStateResult, error) {
	return _AlgebraStateMulticall.Contract.GetFullState(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallCallerSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraStateMulticallStateResult, error) {
	return _AlgebraStateMulticall.Contract.GetFullState(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallCaller) GetFullStateWithRelativeBitmaps(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (IAlgebraStateMulticallStateResult, error) {
	var out []interface{}
	err := _AlgebraStateMulticall.contract.Call(opts, &out, "getFullStateWithRelativeBitmaps", factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)

	if err != nil {
		return *new(IAlgebraStateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IAlgebraStateMulticallStateResult)).(*IAlgebraStateMulticallStateResult)

	return out0, err

}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (IAlgebraStateMulticallStateResult, error) {
	return _AlgebraStateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallCallerSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (IAlgebraStateMulticallStateResult, error) {
	return _AlgebraStateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallCaller) GetFullStateWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraStateMulticallStateResult, error) {
	var out []interface{}
	err := _AlgebraStateMulticall.contract.Call(opts, &out, "getFullStateWithoutTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(IAlgebraStateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IAlgebraStateMulticallStateResult)).(*IAlgebraStateMulticallStateResult)

	return out0, err

}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraStateMulticallStateResult, error) {
	return _AlgebraStateMulticall.Contract.GetFullStateWithoutTicks(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraStateMulticall *AlgebraStateMulticallCallerSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraStateMulticallStateResult, error) {
	return _AlgebraStateMulticall.Contract.GetFullStateWithoutTicks(&_AlgebraStateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}
