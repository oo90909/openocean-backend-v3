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

// IUniswapV3StateMulticallObservation is an auto generated low-level Go binding around an user-defined struct.
type IUniswapV3StateMulticallObservation struct {
	BlockTimestamp                    uint32
	TickCumulative                    *big.Int
	SecondsPerLiquidityCumulativeX128 *big.Int
	Initialized                       bool
}

// IUniswapV3StateMulticallSlot0 is an auto generated low-level Go binding around an user-defined struct.
type IUniswapV3StateMulticallSlot0 struct {
	SqrtPriceX96               *big.Int
	Tick                       *big.Int
	ObservationIndex           uint16
	ObservationCardinality     uint16
	ObservationCardinalityNext uint16
	FeeProtocol                uint8
	Unlocked                   bool
}

// IUniswapV3StateMulticallStateResult is an auto generated low-level Go binding around an user-defined struct.
type IUniswapV3StateMulticallStateResult struct {
	Pool                common.Address
	BlockTimestamp      *big.Int
	Slot0               IUniswapV3StateMulticallSlot0
	Liquidity           *big.Int
	TickSpacing         *big.Int
	MaxLiquidityPerTick *big.Int
	Observation         IUniswapV3StateMulticallObservation
	TickBitmap          []IUniswapV3StateMulticallTickBitMapMappings
	Ticks               []IUniswapV3StateMulticallTickInfoMappings
}

// IUniswapV3StateMulticallTickBitMapMappings is an auto generated low-level Go binding around an user-defined struct.
type IUniswapV3StateMulticallTickBitMapMappings struct {
	Index int16
	Value *big.Int
}

// IUniswapV3StateMulticallTickInfo is an auto generated low-level Go binding around an user-defined struct.
type IUniswapV3StateMulticallTickInfo struct {
	LiquidityGross                 *big.Int
	LiquidityNet                   *big.Int
	TickCumulativeOutside          *big.Int
	SecondsPerLiquidityOutsideX128 *big.Int
	SecondsOutside                 uint32
	Initialized                    bool
}

// IUniswapV3StateMulticallTickInfoMappings is an auto generated low-level Go binding around an user-defined struct.
type IUniswapV3StateMulticallTickInfoMappings struct {
	Index *big.Int
	Value IUniswapV3StateMulticallTickInfo
}

// V3StateMulticallMetaData contains all meta data concerning the V3StateMulticall contract.
var V3StateMulticallMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIUniswapV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIUniswapV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIUniswapV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullState\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIUniswapV3Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"observationIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinality\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinalityNext\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"feeProtocol\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.Slot0\",\"name\":\"slot0\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulativeX128\",\"type\":\"uint160\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.Observation\",\"name\":\"observation\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIUniswapV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIUniswapV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"leftBitmapAmount\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"rightBitmapAmount\",\"type\":\"int16\"}],\"name\":\"getFullStateWithRelativeBitmaps\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIUniswapV3Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"observationIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinality\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinalityNext\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"feeProtocol\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.Slot0\",\"name\":\"slot0\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulativeX128\",\"type\":\"uint160\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.Observation\",\"name\":\"observation\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIUniswapV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIUniswapV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullStateWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIUniswapV3Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"observationIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinality\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinalityNext\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"feeProtocol\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.Slot0\",\"name\":\"slot0\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulativeX128\",\"type\":\"uint160\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.Observation\",\"name\":\"observation\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIUniswapV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIUniswapV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// V3StateMulticallABI is the input ABI used to generate the binding from.
// Deprecated: Use V3StateMulticallMetaData.ABI instead.
var V3StateMulticallABI = V3StateMulticallMetaData.ABI

// V3StateMulticall is an auto generated Go binding around an Ethereum contract.
type V3StateMulticall struct {
	V3StateMulticallCaller     // Read-only binding to the contract
	V3StateMulticallTransactor // Write-only binding to the contract
	V3StateMulticallFilterer   // Log filterer for contract events
}

// V3StateMulticallCaller is an auto generated read-only Go binding around an Ethereum contract.
type V3StateMulticallCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// V3StateMulticallTransactor is an auto generated write-only Go binding around an Ethereum contract.
type V3StateMulticallTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// V3StateMulticallFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type V3StateMulticallFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// V3StateMulticallSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type V3StateMulticallSession struct {
	Contract     *V3StateMulticall // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// V3StateMulticallCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type V3StateMulticallCallerSession struct {
	Contract *V3StateMulticallCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// V3StateMulticallTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type V3StateMulticallTransactorSession struct {
	Contract     *V3StateMulticallTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// V3StateMulticallRaw is an auto generated low-level Go binding around an Ethereum contract.
type V3StateMulticallRaw struct {
	Contract *V3StateMulticall // Generic contract binding to access the raw methods on
}

// V3StateMulticallCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type V3StateMulticallCallerRaw struct {
	Contract *V3StateMulticallCaller // Generic read-only contract binding to access the raw methods on
}

// V3StateMulticallTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type V3StateMulticallTransactorRaw struct {
	Contract *V3StateMulticallTransactor // Generic write-only contract binding to access the raw methods on
}

// NewV3StateMulticall creates a new instance of V3StateMulticall, bound to a specific deployed contract.
func NewV3StateMulticall(address common.Address, backend bind.ContractBackend) (*V3StateMulticall, error) {
	contract, err := bindV3StateMulticall(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &V3StateMulticall{V3StateMulticallCaller: V3StateMulticallCaller{contract: contract}, V3StateMulticallTransactor: V3StateMulticallTransactor{contract: contract}, V3StateMulticallFilterer: V3StateMulticallFilterer{contract: contract}}, nil
}

// NewV3StateMulticallCaller creates a new read-only instance of V3StateMulticall, bound to a specific deployed contract.
func NewV3StateMulticallCaller(address common.Address, caller bind.ContractCaller) (*V3StateMulticallCaller, error) {
	contract, err := bindV3StateMulticall(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &V3StateMulticallCaller{contract: contract}, nil
}

// NewV3StateMulticallTransactor creates a new write-only instance of V3StateMulticall, bound to a specific deployed contract.
func NewV3StateMulticallTransactor(address common.Address, transactor bind.ContractTransactor) (*V3StateMulticallTransactor, error) {
	contract, err := bindV3StateMulticall(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &V3StateMulticallTransactor{contract: contract}, nil
}

// NewV3StateMulticallFilterer creates a new log filterer instance of V3StateMulticall, bound to a specific deployed contract.
func NewV3StateMulticallFilterer(address common.Address, filterer bind.ContractFilterer) (*V3StateMulticallFilterer, error) {
	contract, err := bindV3StateMulticall(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &V3StateMulticallFilterer{contract: contract}, nil
}

// bindV3StateMulticall binds a generic wrapper to an already deployed contract.
func bindV3StateMulticall(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := V3StateMulticallMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_V3StateMulticall *V3StateMulticallRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _V3StateMulticall.Contract.V3StateMulticallCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_V3StateMulticall *V3StateMulticallRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _V3StateMulticall.Contract.V3StateMulticallTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_V3StateMulticall *V3StateMulticallRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _V3StateMulticall.Contract.V3StateMulticallTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_V3StateMulticall *V3StateMulticallCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _V3StateMulticall.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_V3StateMulticall *V3StateMulticallTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _V3StateMulticall.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_V3StateMulticall *V3StateMulticallTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _V3StateMulticall.Contract.contract.Transact(opts, method, params...)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x1d5167f4.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_V3StateMulticall *V3StateMulticallCaller) GetAdditionalBitmapWithTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IUniswapV3StateMulticallTickBitMapMappings
	Ticks      []IUniswapV3StateMulticallTickInfoMappings
}, error) {
	var out []interface{}
	err := _V3StateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithTicks", factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)

	outstruct := new(struct {
		TickBitmap []IUniswapV3StateMulticallTickBitMapMappings
		Ticks      []IUniswapV3StateMulticallTickInfoMappings
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TickBitmap = *abi.ConvertType(out[0], new([]IUniswapV3StateMulticallTickBitMapMappings)).(*[]IUniswapV3StateMulticallTickBitMapMappings)
	outstruct.Ticks = *abi.ConvertType(out[1], new([]IUniswapV3StateMulticallTickInfoMappings)).(*[]IUniswapV3StateMulticallTickInfoMappings)

	return *outstruct, err

}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x1d5167f4.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_V3StateMulticall *V3StateMulticallSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IUniswapV3StateMulticallTickBitMapMappings
	Ticks      []IUniswapV3StateMulticallTickInfoMappings
}, error) {
	return _V3StateMulticall.Contract.GetAdditionalBitmapWithTicks(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x1d5167f4.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_V3StateMulticall *V3StateMulticallCallerSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IUniswapV3StateMulticallTickBitMapMappings
	Ticks      []IUniswapV3StateMulticallTickInfoMappings
}, error) {
	return _V3StateMulticall.Contract.GetAdditionalBitmapWithTicks(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xdb529c65.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_V3StateMulticall *V3StateMulticallCaller) GetAdditionalBitmapWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) ([]IUniswapV3StateMulticallTickBitMapMappings, error) {
	var out []interface{}
	err := _V3StateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithoutTicks", factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new([]IUniswapV3StateMulticallTickBitMapMappings), err
	}

	out0 := *abi.ConvertType(out[0], new([]IUniswapV3StateMulticallTickBitMapMappings)).(*[]IUniswapV3StateMulticallTickBitMapMappings)

	return out0, err

}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xdb529c65.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_V3StateMulticall *V3StateMulticallSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) ([]IUniswapV3StateMulticallTickBitMapMappings, error) {
	return _V3StateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xdb529c65.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_V3StateMulticall *V3StateMulticallCallerSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) ([]IUniswapV3StateMulticallTickBitMapMappings, error) {
	return _V3StateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x18a1c585.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallCaller) GetFullState(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IUniswapV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _V3StateMulticall.contract.Call(opts, &out, "getFullState", factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(IUniswapV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IUniswapV3StateMulticallStateResult)).(*IUniswapV3StateMulticallStateResult)

	return out0, err

}

// GetFullState is a free data retrieval call binding the contract method 0x18a1c585.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IUniswapV3StateMulticallStateResult, error) {
	return _V3StateMulticall.Contract.GetFullState(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x18a1c585.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallCallerSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IUniswapV3StateMulticallStateResult, error) {
	return _V3StateMulticall.Contract.GetFullState(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0xea086e4f.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, uint24 fee, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallCaller) GetFullStateWithRelativeBitmaps(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, leftBitmapAmount int16, rightBitmapAmount int16) (IUniswapV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _V3StateMulticall.contract.Call(opts, &out, "getFullStateWithRelativeBitmaps", factory, tokenIn, tokenOut, fee, leftBitmapAmount, rightBitmapAmount)

	if err != nil {
		return *new(IUniswapV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IUniswapV3StateMulticallStateResult)).(*IUniswapV3StateMulticallStateResult)

	return out0, err

}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0xea086e4f.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, uint24 fee, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, leftBitmapAmount int16, rightBitmapAmount int16) (IUniswapV3StateMulticallStateResult, error) {
	return _V3StateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0xea086e4f.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, uint24 fee, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallCallerSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, leftBitmapAmount int16, rightBitmapAmount int16) (IUniswapV3StateMulticallStateResult, error) {
	return _V3StateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x46c6c47e.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallCaller) GetFullStateWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IUniswapV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _V3StateMulticall.contract.Call(opts, &out, "getFullStateWithoutTicks", factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(IUniswapV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IUniswapV3StateMulticallStateResult)).(*IUniswapV3StateMulticallStateResult)

	return out0, err

}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x46c6c47e.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IUniswapV3StateMulticallStateResult, error) {
	return _V3StateMulticall.Contract.GetFullStateWithoutTicks(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x46c6c47e.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint8,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_V3StateMulticall *V3StateMulticallCallerSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IUniswapV3StateMulticallStateResult, error) {
	return _V3StateMulticall.Contract.GetFullStateWithoutTicks(&_V3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}
