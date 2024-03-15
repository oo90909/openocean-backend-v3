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

// IAlgebraV19StateMulticallGlobalState is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraV19StateMulticallGlobalState struct {
	Price              *big.Int
	Tick               *big.Int
	FeeZto             uint16
	FeeOtz             uint16
	TimepointIndex     uint16
	CommunityFeeToken0 uint8
	CommunityFeeToken1 uint8
	Unlocked           bool
}

// IAlgebraV19StateMulticallStateResult is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraV19StateMulticallStateResult struct {
	Pool                common.Address
	BlockTimestamp      *big.Int
	GlobalState         IAlgebraV19StateMulticallGlobalState
	Liquidity           *big.Int
	TickSpacing         *big.Int
	MaxLiquidityPerTick *big.Int
	Timepoints          IAlgebraV19StateMulticallTimepoints
	TickBitmap          []IAlgebraV19StateMulticallTickBitMapMappings
	Ticks               []IAlgebraV19StateMulticallTickInfoMappings
}

// IAlgebraV19StateMulticallTickBitMapMappings is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraV19StateMulticallTickBitMapMappings struct {
	Index int16
	Value *big.Int
}

// IAlgebraV19StateMulticallTickInfo is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraV19StateMulticallTickInfo struct {
	LiquidityGross                 *big.Int
	LiquidityNet                   *big.Int
	TickCumulativeOutside          *big.Int
	SecondsPerLiquidityOutsideX128 *big.Int
	SecondsOutside                 uint32
	Initialized                    bool
}

// IAlgebraV19StateMulticallTickInfoMappings is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraV19StateMulticallTickInfoMappings struct {
	Index *big.Int
	Value IAlgebraV19StateMulticallTickInfo
}

// IAlgebraV19StateMulticallTimepoints is an auto generated low-level Go binding around an user-defined struct.
type IAlgebraV19StateMulticallTimepoints struct {
	Initialized                   bool
	BlockTimestamp                uint32
	TickCumulative                *big.Int
	SecondsPerLiquidityCumulative *big.Int
	VolatilityCumulative          *big.Int
	AverageTick                   *big.Int
	VolumePerLiquidityCumulative  *big.Int
}

// AlgebraV19StateMulticallMetaData contains all meta data concerning the AlgebraV19StateMulticall contract.
var AlgebraV19StateMulticallMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIAlgebraV19Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraV19Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraV19Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullState\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraV19Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"feeZto\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeOtz\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken0\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken1\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraV19StateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulative\",\"type\":\"uint160\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint144\",\"name\":\"volumePerLiquidityCumulative\",\"type\":\"uint144\"}],\"internalType\":\"structIAlgebraV19StateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIAlgebraV19StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraV19Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"leftBitmapAmount\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"rightBitmapAmount\",\"type\":\"int16\"}],\"name\":\"getFullStateWithRelativeBitmaps\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraV19Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"feeZto\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeOtz\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken0\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken1\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraV19StateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulative\",\"type\":\"uint160\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint144\",\"name\":\"volumePerLiquidityCumulative\",\"type\":\"uint144\"}],\"internalType\":\"structIAlgebraV19StateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIAlgebraV19StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraV19Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullStateWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraV19Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"feeZto\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeOtz\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken0\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"communityFeeToken1\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraV19StateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulative\",\"type\":\"uint160\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint144\",\"name\":\"volumePerLiquidityCumulative\",\"type\":\"uint144\"}],\"internalType\":\"structIAlgebraV19StateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIAlgebraV19StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIAlgebraV19StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// AlgebraV19StateMulticallABI is the input ABI used to generate the binding from.
// Deprecated: Use AlgebraV19StateMulticallMetaData.ABI instead.
var AlgebraV19StateMulticallABI = AlgebraV19StateMulticallMetaData.ABI

// AlgebraV19StateMulticall is an auto generated Go binding around an Ethereum contract.
type AlgebraV19StateMulticall struct {
	AlgebraV19StateMulticallCaller     // Read-only binding to the contract
	AlgebraV19StateMulticallTransactor // Write-only binding to the contract
	AlgebraV19StateMulticallFilterer   // Log filterer for contract events
}

// AlgebraV19StateMulticallCaller is an auto generated read-only Go binding around an Ethereum contract.
type AlgebraV19StateMulticallCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraV19StateMulticallTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AlgebraV19StateMulticallTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraV19StateMulticallFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AlgebraV19StateMulticallFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AlgebraV19StateMulticallSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AlgebraV19StateMulticallSession struct {
	Contract     *AlgebraV19StateMulticall // Generic contract binding to set the session for
	CallOpts     bind.CallOpts             // Call options to use throughout this session
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// AlgebraV19StateMulticallCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AlgebraV19StateMulticallCallerSession struct {
	Contract *AlgebraV19StateMulticallCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                   // Call options to use throughout this session
}

// AlgebraV19StateMulticallTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AlgebraV19StateMulticallTransactorSession struct {
	Contract     *AlgebraV19StateMulticallTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                   // Transaction auth options to use throughout this session
}

// AlgebraV19StateMulticallRaw is an auto generated low-level Go binding around an Ethereum contract.
type AlgebraV19StateMulticallRaw struct {
	Contract *AlgebraV19StateMulticall // Generic contract binding to access the raw methods on
}

// AlgebraV19StateMulticallCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AlgebraV19StateMulticallCallerRaw struct {
	Contract *AlgebraV19StateMulticallCaller // Generic read-only contract binding to access the raw methods on
}

// AlgebraV19StateMulticallTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AlgebraV19StateMulticallTransactorRaw struct {
	Contract *AlgebraV19StateMulticallTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAlgebraV19StateMulticall creates a new instance of AlgebraV19StateMulticall, bound to a specific deployed contract.
func NewAlgebraV19StateMulticall(address common.Address, backend bind.ContractBackend) (*AlgebraV19StateMulticall, error) {
	contract, err := bindAlgebraV19StateMulticall(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AlgebraV19StateMulticall{AlgebraV19StateMulticallCaller: AlgebraV19StateMulticallCaller{contract: contract}, AlgebraV19StateMulticallTransactor: AlgebraV19StateMulticallTransactor{contract: contract}, AlgebraV19StateMulticallFilterer: AlgebraV19StateMulticallFilterer{contract: contract}}, nil
}

// NewAlgebraV19StateMulticallCaller creates a new read-only instance of AlgebraV19StateMulticall, bound to a specific deployed contract.
func NewAlgebraV19StateMulticallCaller(address common.Address, caller bind.ContractCaller) (*AlgebraV19StateMulticallCaller, error) {
	contract, err := bindAlgebraV19StateMulticall(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AlgebraV19StateMulticallCaller{contract: contract}, nil
}

// NewAlgebraV19StateMulticallTransactor creates a new write-only instance of AlgebraV19StateMulticall, bound to a specific deployed contract.
func NewAlgebraV19StateMulticallTransactor(address common.Address, transactor bind.ContractTransactor) (*AlgebraV19StateMulticallTransactor, error) {
	contract, err := bindAlgebraV19StateMulticall(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AlgebraV19StateMulticallTransactor{contract: contract}, nil
}

// NewAlgebraV19StateMulticallFilterer creates a new log filterer instance of AlgebraV19StateMulticall, bound to a specific deployed contract.
func NewAlgebraV19StateMulticallFilterer(address common.Address, filterer bind.ContractFilterer) (*AlgebraV19StateMulticallFilterer, error) {
	contract, err := bindAlgebraV19StateMulticall(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AlgebraV19StateMulticallFilterer{contract: contract}, nil
}

// bindAlgebraV19StateMulticall binds a generic wrapper to an already deployed contract.
func bindAlgebraV19StateMulticall(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AlgebraV19StateMulticallMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AlgebraV19StateMulticall.Contract.AlgebraV19StateMulticallCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AlgebraV19StateMulticall.Contract.AlgebraV19StateMulticallTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AlgebraV19StateMulticall.Contract.AlgebraV19StateMulticallTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AlgebraV19StateMulticall.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AlgebraV19StateMulticall.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AlgebraV19StateMulticall.Contract.contract.Transact(opts, method, params...)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCaller) GetAdditionalBitmapWithTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IAlgebraV19StateMulticallTickBitMapMappings
	Ticks      []IAlgebraV19StateMulticallTickInfoMappings
}, error) {
	var out []interface{}
	err := _AlgebraV19StateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	outstruct := new(struct {
		TickBitmap []IAlgebraV19StateMulticallTickBitMapMappings
		Ticks      []IAlgebraV19StateMulticallTickInfoMappings
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TickBitmap = *abi.ConvertType(out[0], new([]IAlgebraV19StateMulticallTickBitMapMappings)).(*[]IAlgebraV19StateMulticallTickBitMapMappings)
	outstruct.Ticks = *abi.ConvertType(out[1], new([]IAlgebraV19StateMulticallTickInfoMappings)).(*[]IAlgebraV19StateMulticallTickInfoMappings)

	return *outstruct, err

}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IAlgebraV19StateMulticallTickBitMapMappings
	Ticks      []IAlgebraV19StateMulticallTickInfoMappings
}, error) {
	return _AlgebraV19StateMulticall.Contract.GetAdditionalBitmapWithTicks(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCallerSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IAlgebraV19StateMulticallTickBitMapMappings
	Ticks      []IAlgebraV19StateMulticallTickInfoMappings
}, error) {
	return _AlgebraV19StateMulticall.Contract.GetAdditionalBitmapWithTicks(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCaller) GetAdditionalBitmapWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]IAlgebraV19StateMulticallTickBitMapMappings, error) {
	var out []interface{}
	err := _AlgebraV19StateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithoutTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new([]IAlgebraV19StateMulticallTickBitMapMappings), err
	}

	out0 := *abi.ConvertType(out[0], new([]IAlgebraV19StateMulticallTickBitMapMappings)).(*[]IAlgebraV19StateMulticallTickBitMapMappings)

	return out0, err

}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]IAlgebraV19StateMulticallTickBitMapMappings, error) {
	return _AlgebraV19StateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCallerSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]IAlgebraV19StateMulticallTickBitMapMappings, error) {
	return _AlgebraV19StateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCaller) GetFullState(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraV19StateMulticallStateResult, error) {
	var out []interface{}
	err := _AlgebraV19StateMulticall.contract.Call(opts, &out, "getFullState", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(IAlgebraV19StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IAlgebraV19StateMulticallStateResult)).(*IAlgebraV19StateMulticallStateResult)

	return out0, err

}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraV19StateMulticallStateResult, error) {
	return _AlgebraV19StateMulticall.Contract.GetFullState(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCallerSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraV19StateMulticallStateResult, error) {
	return _AlgebraV19StateMulticall.Contract.GetFullState(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCaller) GetFullStateWithRelativeBitmaps(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (IAlgebraV19StateMulticallStateResult, error) {
	var out []interface{}
	err := _AlgebraV19StateMulticall.contract.Call(opts, &out, "getFullStateWithRelativeBitmaps", factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)

	if err != nil {
		return *new(IAlgebraV19StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IAlgebraV19StateMulticallStateResult)).(*IAlgebraV19StateMulticallStateResult)

	return out0, err

}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (IAlgebraV19StateMulticallStateResult, error) {
	return _AlgebraV19StateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCallerSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (IAlgebraV19StateMulticallStateResult, error) {
	return _AlgebraV19StateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCaller) GetFullStateWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraV19StateMulticallStateResult, error) {
	var out []interface{}
	err := _AlgebraV19StateMulticall.contract.Call(opts, &out, "getFullStateWithoutTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(IAlgebraV19StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IAlgebraV19StateMulticallStateResult)).(*IAlgebraV19StateMulticallStateResult)

	return out0, err

}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraV19StateMulticallStateResult, error) {
	return _AlgebraV19StateMulticall.Contract.GetFullStateWithoutTicks(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,uint8,bool),uint128,int24,uint128,(bool,uint32,int56,uint160,uint88,int24,uint144),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_AlgebraV19StateMulticall *AlgebraV19StateMulticallCallerSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (IAlgebraV19StateMulticallStateResult, error) {
	return _AlgebraV19StateMulticall.Contract.GetFullStateWithoutTicks(&_AlgebraV19StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}
