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

// IPancakeV3StateMulticallObservation is an auto generated low-level Go binding around an user-defined struct.
type IPancakeV3StateMulticallObservation struct {
	BlockTimestamp                    uint32
	TickCumulative                    *big.Int
	SecondsPerLiquidityCumulativeX128 *big.Int
	Initialized                       bool
}

// IPancakeV3StateMulticallSlot0 is an auto generated low-level Go binding around an user-defined struct.
type IPancakeV3StateMulticallSlot0 struct {
	SqrtPriceX96               *big.Int
	Tick                       *big.Int
	ObservationIndex           uint16
	ObservationCardinality     uint16
	ObservationCardinalityNext uint16
	FeeProtocol                uint32
	Unlocked                   bool
}

// IPancakeV3StateMulticallStateResult is an auto generated low-level Go binding around an user-defined struct.
type IPancakeV3StateMulticallStateResult struct {
	Pool                common.Address
	BlockTimestamp      *big.Int
	Slot0               IPancakeV3StateMulticallSlot0
	Liquidity           *big.Int
	TickSpacing         *big.Int
	MaxLiquidityPerTick *big.Int
	Observation         IPancakeV3StateMulticallObservation
	TickBitmap          []IPancakeV3StateMulticallTickBitMapMappings
	Ticks               []IPancakeV3StateMulticallTickInfoMappings
}

// IPancakeV3StateMulticallTickBitMapMappings is an auto generated low-level Go binding around an user-defined struct.
type IPancakeV3StateMulticallTickBitMapMappings struct {
	Index int16
	Value *big.Int
}

// IPancakeV3StateMulticallTickInfo is an auto generated low-level Go binding around an user-defined struct.
type IPancakeV3StateMulticallTickInfo struct {
	LiquidityGross                 *big.Int
	LiquidityNet                   *big.Int
	TickCumulativeOutside          *big.Int
	SecondsPerLiquidityOutsideX128 *big.Int
	SecondsOutside                 uint32
	Initialized                    bool
}

// IPancakeV3StateMulticallTickInfoMappings is an auto generated low-level Go binding around an user-defined struct.
type IPancakeV3StateMulticallTickInfoMappings struct {
	Index *big.Int
	Value IPancakeV3StateMulticallTickInfo
}

// PancakeV3StateMulticallMetaData contains all meta data concerning the PancakeV3StateMulticall contract.
var PancakeV3StateMulticallMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIPancakeV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPancakeV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPancakeV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullState\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIPancakeV3Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"observationIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinality\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinalityNext\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"feeProtocol\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.Slot0\",\"name\":\"slot0\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulativeX128\",\"type\":\"uint160\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.Observation\",\"name\":\"observation\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIPancakeV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPancakeV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"leftBitmapAmount\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"rightBitmapAmount\",\"type\":\"int16\"}],\"name\":\"getFullStateWithRelativeBitmaps\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIPancakeV3Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"observationIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinality\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinalityNext\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"feeProtocol\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.Slot0\",\"name\":\"slot0\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulativeX128\",\"type\":\"uint160\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.Observation\",\"name\":\"observation\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIPancakeV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIPancakeV3Factory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullStateWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIPancakeV3Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"observationIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinality\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationCardinalityNext\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"feeProtocol\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.Slot0\",\"name\":\"slot0\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityCumulativeX128\",\"type\":\"uint160\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.Observation\",\"name\":\"observation\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"int56\",\"name\":\"tickCumulativeOutside\",\"type\":\"int56\"},{\"internalType\":\"uint160\",\"name\":\"secondsPerLiquidityOutsideX128\",\"type\":\"uint160\"},{\"internalType\":\"uint32\",\"name\":\"secondsOutside\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structIPancakeV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structIPancakeV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// PancakeV3StateMulticallABI is the input ABI used to generate the binding from.
// Deprecated: Use PancakeV3StateMulticallMetaData.ABI instead.
var PancakeV3StateMulticallABI = PancakeV3StateMulticallMetaData.ABI

// PancakeV3StateMulticall is an auto generated Go binding around an Ethereum contract.
type PancakeV3StateMulticall struct {
	PancakeV3StateMulticallCaller     // Read-only binding to the contract
	PancakeV3StateMulticallTransactor // Write-only binding to the contract
	PancakeV3StateMulticallFilterer   // Log filterer for contract events
}

// PancakeV3StateMulticallCaller is an auto generated read-only Go binding around an Ethereum contract.
type PancakeV3StateMulticallCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV3StateMulticallTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PancakeV3StateMulticallTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV3StateMulticallFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PancakeV3StateMulticallFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV3StateMulticallSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PancakeV3StateMulticallSession struct {
	Contract     *PancakeV3StateMulticall // Generic contract binding to set the session for
	CallOpts     bind.CallOpts            // Call options to use throughout this session
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// PancakeV3StateMulticallCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PancakeV3StateMulticallCallerSession struct {
	Contract *PancakeV3StateMulticallCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                  // Call options to use throughout this session
}

// PancakeV3StateMulticallTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PancakeV3StateMulticallTransactorSession struct {
	Contract     *PancakeV3StateMulticallTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                  // Transaction auth options to use throughout this session
}

// PancakeV3StateMulticallRaw is an auto generated low-level Go binding around an Ethereum contract.
type PancakeV3StateMulticallRaw struct {
	Contract *PancakeV3StateMulticall // Generic contract binding to access the raw methods on
}

// PancakeV3StateMulticallCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PancakeV3StateMulticallCallerRaw struct {
	Contract *PancakeV3StateMulticallCaller // Generic read-only contract binding to access the raw methods on
}

// PancakeV3StateMulticallTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PancakeV3StateMulticallTransactorRaw struct {
	Contract *PancakeV3StateMulticallTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPancakeV3StateMulticall creates a new instance of PancakeV3StateMulticall, bound to a specific deployed contract.
func NewPancakeV3StateMulticall(address common.Address, backend bind.ContractBackend) (*PancakeV3StateMulticall, error) {
	contract, err := bindPancakeV3StateMulticall(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PancakeV3StateMulticall{PancakeV3StateMulticallCaller: PancakeV3StateMulticallCaller{contract: contract}, PancakeV3StateMulticallTransactor: PancakeV3StateMulticallTransactor{contract: contract}, PancakeV3StateMulticallFilterer: PancakeV3StateMulticallFilterer{contract: contract}}, nil
}

// NewPancakeV3StateMulticallCaller creates a new read-only instance of PancakeV3StateMulticall, bound to a specific deployed contract.
func NewPancakeV3StateMulticallCaller(address common.Address, caller bind.ContractCaller) (*PancakeV3StateMulticallCaller, error) {
	contract, err := bindPancakeV3StateMulticall(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PancakeV3StateMulticallCaller{contract: contract}, nil
}

// NewPancakeV3StateMulticallTransactor creates a new write-only instance of PancakeV3StateMulticall, bound to a specific deployed contract.
func NewPancakeV3StateMulticallTransactor(address common.Address, transactor bind.ContractTransactor) (*PancakeV3StateMulticallTransactor, error) {
	contract, err := bindPancakeV3StateMulticall(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PancakeV3StateMulticallTransactor{contract: contract}, nil
}

// NewPancakeV3StateMulticallFilterer creates a new log filterer instance of PancakeV3StateMulticall, bound to a specific deployed contract.
func NewPancakeV3StateMulticallFilterer(address common.Address, filterer bind.ContractFilterer) (*PancakeV3StateMulticallFilterer, error) {
	contract, err := bindPancakeV3StateMulticall(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PancakeV3StateMulticallFilterer{contract: contract}, nil
}

// bindPancakeV3StateMulticall binds a generic wrapper to an already deployed contract.
func bindPancakeV3StateMulticall(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PancakeV3StateMulticallMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PancakeV3StateMulticall *PancakeV3StateMulticallRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PancakeV3StateMulticall.Contract.PancakeV3StateMulticallCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PancakeV3StateMulticall *PancakeV3StateMulticallRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV3StateMulticall.Contract.PancakeV3StateMulticallTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PancakeV3StateMulticall *PancakeV3StateMulticallRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PancakeV3StateMulticall.Contract.PancakeV3StateMulticallTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PancakeV3StateMulticall.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PancakeV3StateMulticall *PancakeV3StateMulticallTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV3StateMulticall.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PancakeV3StateMulticall *PancakeV3StateMulticallTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PancakeV3StateMulticall.Contract.contract.Transact(opts, method, params...)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x1d5167f4.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCaller) GetAdditionalBitmapWithTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IPancakeV3StateMulticallTickBitMapMappings
	Ticks      []IPancakeV3StateMulticallTickInfoMappings
}, error) {
	var out []interface{}
	err := _PancakeV3StateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithTicks", factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)

	outstruct := new(struct {
		TickBitmap []IPancakeV3StateMulticallTickBitMapMappings
		Ticks      []IPancakeV3StateMulticallTickInfoMappings
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TickBitmap = *abi.ConvertType(out[0], new([]IPancakeV3StateMulticallTickBitMapMappings)).(*[]IPancakeV3StateMulticallTickBitMapMappings)
	outstruct.Ticks = *abi.ConvertType(out[1], new([]IPancakeV3StateMulticallTickInfoMappings)).(*[]IPancakeV3StateMulticallTickInfoMappings)

	return *outstruct, err

}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x1d5167f4.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IPancakeV3StateMulticallTickBitMapMappings
	Ticks      []IPancakeV3StateMulticallTickInfoMappings
}, error) {
	return _PancakeV3StateMulticall.Contract.GetAdditionalBitmapWithTicks(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x1d5167f4.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint128,int128,int56,uint160,uint32,bool))[] ticks)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCallerSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []IPancakeV3StateMulticallTickBitMapMappings
	Ticks      []IPancakeV3StateMulticallTickInfoMappings
}, error) {
	return _PancakeV3StateMulticall.Contract.GetAdditionalBitmapWithTicks(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xdb529c65.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCaller) GetAdditionalBitmapWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) ([]IPancakeV3StateMulticallTickBitMapMappings, error) {
	var out []interface{}
	err := _PancakeV3StateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithoutTicks", factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new([]IPancakeV3StateMulticallTickBitMapMappings), err
	}

	out0 := *abi.ConvertType(out[0], new([]IPancakeV3StateMulticallTickBitMapMappings)).(*[]IPancakeV3StateMulticallTickBitMapMappings)

	return out0, err

}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xdb529c65.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) ([]IPancakeV3StateMulticallTickBitMapMappings, error) {
	return _PancakeV3StateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xdb529c65.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCallerSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) ([]IPancakeV3StateMulticallTickBitMapMappings, error) {
	return _PancakeV3StateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x18a1c585.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCaller) GetFullState(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IPancakeV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _PancakeV3StateMulticall.contract.Call(opts, &out, "getFullState", factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(IPancakeV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IPancakeV3StateMulticallStateResult)).(*IPancakeV3StateMulticallStateResult)

	return out0, err

}

// GetFullState is a free data retrieval call binding the contract method 0x18a1c585.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IPancakeV3StateMulticallStateResult, error) {
	return _PancakeV3StateMulticall.Contract.GetFullState(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x18a1c585.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCallerSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IPancakeV3StateMulticallStateResult, error) {
	return _PancakeV3StateMulticall.Contract.GetFullState(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0xea086e4f.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, uint24 fee, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCaller) GetFullStateWithRelativeBitmaps(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, leftBitmapAmount int16, rightBitmapAmount int16) (IPancakeV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _PancakeV3StateMulticall.contract.Call(opts, &out, "getFullStateWithRelativeBitmaps", factory, tokenIn, tokenOut, fee, leftBitmapAmount, rightBitmapAmount)

	if err != nil {
		return *new(IPancakeV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IPancakeV3StateMulticallStateResult)).(*IPancakeV3StateMulticallStateResult)

	return out0, err

}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0xea086e4f.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, uint24 fee, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, leftBitmapAmount int16, rightBitmapAmount int16) (IPancakeV3StateMulticallStateResult, error) {
	return _PancakeV3StateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0xea086e4f.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, uint24 fee, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCallerSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, leftBitmapAmount int16, rightBitmapAmount int16) (IPancakeV3StateMulticallStateResult, error) {
	return _PancakeV3StateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x46c6c47e.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCaller) GetFullStateWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IPancakeV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _PancakeV3StateMulticall.contract.Call(opts, &out, "getFullStateWithoutTicks", factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(IPancakeV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(IPancakeV3StateMulticallStateResult)).(*IPancakeV3StateMulticallStateResult)

	return out0, err

}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x46c6c47e.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IPancakeV3StateMulticallStateResult, error) {
	return _PancakeV3StateMulticall.Contract.GetFullStateWithoutTicks(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x46c6c47e.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, uint24 fee, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint16,uint16,uint32,bool),uint128,int24,uint128,(uint32,int56,uint160,bool),(int16,uint256)[],(int24,(uint128,int128,int56,uint160,uint32,bool))[]) state)
func (_PancakeV3StateMulticall *PancakeV3StateMulticallCallerSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, fee *big.Int, tickBitmapStart int16, tickBitmapEnd int16) (IPancakeV3StateMulticallStateResult, error) {
	return _PancakeV3StateMulticall.Contract.GetFullStateWithoutTicks(&_PancakeV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, fee, tickBitmapStart, tickBitmapEnd)
}
