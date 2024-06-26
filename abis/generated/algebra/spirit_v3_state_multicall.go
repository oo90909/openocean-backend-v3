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

// ISpiritV3StateMulticallGlobalState is an auto generated low-level Go binding around an user-defined struct.
type ISpiritV3StateMulticallGlobalState struct {
	Price          *big.Int
	Tick           *big.Int
	LastFee        uint16
	PluginConfig   uint8
	CommunityFee   uint16
	FeeZto         uint16
	FeeOtz         uint16
	TimepointIndex uint16
	Unlocked       bool
}

// ISpiritV3StateMulticallStateResult is an auto generated low-level Go binding around an user-defined struct.
type ISpiritV3StateMulticallStateResult struct {
	Pool                common.Address
	BlockTimestamp      *big.Int
	GlobalState         ISpiritV3StateMulticallGlobalState
	Liquidity           *big.Int
	TickSpacing         *big.Int
	MaxLiquidityPerTick *big.Int
	Timepoints          ISpiritV3StateMulticallTimepoints
	TickBitmap          []ISpiritV3StateMulticallTickBitMapMappings
	Ticks               []ISpiritV3StateMulticallTickInfoMappings
}

// ISpiritV3StateMulticallTickBitMapMappings is an auto generated low-level Go binding around an user-defined struct.
type ISpiritV3StateMulticallTickBitMapMappings struct {
	Index int16
	Value *big.Int
}

// ISpiritV3StateMulticallTickInfo is an auto generated low-level Go binding around an user-defined struct.
type ISpiritV3StateMulticallTickInfo struct {
	LiquidityTotal       *big.Int
	LiquidityDelta       *big.Int
	PrevTick             *big.Int
	NextTick             *big.Int
	OuterFeeGrowth0Token *big.Int
	OuterFeeGrowth1Token *big.Int
}

// ISpiritV3StateMulticallTickInfoMappings is an auto generated low-level Go binding around an user-defined struct.
type ISpiritV3StateMulticallTickInfoMappings struct {
	Index *big.Int
	Value ISpiritV3StateMulticallTickInfo
}

// ISpiritV3StateMulticallTimepoints is an auto generated low-level Go binding around an user-defined struct.
type ISpiritV3StateMulticallTimepoints struct {
	Initialized          bool
	BlockTimestamp       uint32
	TickCumulative       *big.Int
	VolatilityCumulative *big.Int
	Tick                 *big.Int
	AverageTick          *big.Int
	WindowStartIndex     uint16
}

// SpiritV3StateMulticallMetaData contains all meta data concerning the SpiritV3StateMulticall contract.
var SpiritV3StateMulticallMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_oracletwap\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"liquidityTotal\",\"type\":\"uint256\"},{\"internalType\":\"int128\",\"name\":\"liquidityDelta\",\"type\":\"int128\"},{\"internalType\":\"int24\",\"name\":\"prevTick\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"nextTick\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"outerFeeGrowth0Token\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outerFeeGrowth1Token\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structISpiritV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getAdditionalBitmapWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullState\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"lastFee\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"pluginConfig\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"communityFee\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeZto\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeOtz\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structISpiritV3StateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"windowStartIndex\",\"type\":\"uint16\"}],\"internalType\":\"structISpiritV3StateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"liquidityTotal\",\"type\":\"uint256\"},{\"internalType\":\"int128\",\"name\":\"liquidityDelta\",\"type\":\"int128\"},{\"internalType\":\"int24\",\"name\":\"prevTick\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"nextTick\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"outerFeeGrowth0Token\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outerFeeGrowth1Token\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structISpiritV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structISpiritV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"leftBitmapAmount\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"rightBitmapAmount\",\"type\":\"int16\"}],\"name\":\"getFullStateWithRelativeBitmaps\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"lastFee\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"pluginConfig\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"communityFee\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeZto\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeOtz\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structISpiritV3StateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"windowStartIndex\",\"type\":\"uint16\"}],\"internalType\":\"structISpiritV3StateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"liquidityTotal\",\"type\":\"uint256\"},{\"internalType\":\"int128\",\"name\":\"liquidityDelta\",\"type\":\"int128\"},{\"internalType\":\"int24\",\"name\":\"prevTick\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"nextTick\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"outerFeeGrowth0Token\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outerFeeGrowth1Token\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structISpiritV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structISpiritV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIAlgebraFactory\",\"name\":\"factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapStart\",\"type\":\"int16\"},{\"internalType\":\"int16\",\"name\":\"tickBitmapEnd\",\"type\":\"int16\"}],\"name\":\"getFullStateWithoutTicks\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIAlgebraPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint160\",\"name\":\"price\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"lastFee\",\"type\":\"uint16\"},{\"internalType\":\"uint8\",\"name\":\"pluginConfig\",\"type\":\"uint8\"},{\"internalType\":\"uint16\",\"name\":\"communityFee\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeZto\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"feeOtz\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"timepointIndex\",\"type\":\"uint16\"},{\"internalType\":\"bool\",\"name\":\"unlocked\",\"type\":\"bool\"}],\"internalType\":\"structISpiritV3StateMulticall.GlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"maxLiquidityPerTick\",\"type\":\"uint128\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"initialized\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"blockTimestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"tickCumulative\",\"type\":\"int56\"},{\"internalType\":\"uint88\",\"name\":\"volatilityCumulative\",\"type\":\"uint88\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"averageTick\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"windowStartIndex\",\"type\":\"uint16\"}],\"internalType\":\"structISpiritV3StateMulticall.Timepoints\",\"name\":\"timepoints\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int16\",\"name\":\"index\",\"type\":\"int16\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickBitMapMappings[]\",\"name\":\"tickBitmap\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"index\",\"type\":\"int24\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"liquidityTotal\",\"type\":\"uint256\"},{\"internalType\":\"int128\",\"name\":\"liquidityDelta\",\"type\":\"int128\"},{\"internalType\":\"int24\",\"name\":\"prevTick\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"nextTick\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"outerFeeGrowth0Token\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"outerFeeGrowth1Token\",\"type\":\"uint256\"}],\"internalType\":\"structISpiritV3StateMulticall.TickInfo\",\"name\":\"value\",\"type\":\"tuple\"}],\"internalType\":\"structISpiritV3StateMulticall.TickInfoMappings[]\",\"name\":\"ticks\",\"type\":\"tuple[]\"}],\"internalType\":\"structISpiritV3StateMulticall.StateResult\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"oracleTwap\",\"outputs\":[{\"internalType\":\"contractIAlgebraOracleV1TWAP\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// SpiritV3StateMulticallABI is the input ABI used to generate the binding from.
// Deprecated: Use SpiritV3StateMulticallMetaData.ABI instead.
var SpiritV3StateMulticallABI = SpiritV3StateMulticallMetaData.ABI

// SpiritV3StateMulticall is an auto generated Go binding around an Ethereum contract.
type SpiritV3StateMulticall struct {
	SpiritV3StateMulticallCaller     // Read-only binding to the contract
	SpiritV3StateMulticallTransactor // Write-only binding to the contract
	SpiritV3StateMulticallFilterer   // Log filterer for contract events
}

// SpiritV3StateMulticallCaller is an auto generated read-only Go binding around an Ethereum contract.
type SpiritV3StateMulticallCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SpiritV3StateMulticallTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SpiritV3StateMulticallTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SpiritV3StateMulticallFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SpiritV3StateMulticallFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SpiritV3StateMulticallSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SpiritV3StateMulticallSession struct {
	Contract     *SpiritV3StateMulticall // Generic contract binding to set the session for
	CallOpts     bind.CallOpts           // Call options to use throughout this session
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// SpiritV3StateMulticallCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SpiritV3StateMulticallCallerSession struct {
	Contract *SpiritV3StateMulticallCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                 // Call options to use throughout this session
}

// SpiritV3StateMulticallTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SpiritV3StateMulticallTransactorSession struct {
	Contract     *SpiritV3StateMulticallTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                 // Transaction auth options to use throughout this session
}

// SpiritV3StateMulticallRaw is an auto generated low-level Go binding around an Ethereum contract.
type SpiritV3StateMulticallRaw struct {
	Contract *SpiritV3StateMulticall // Generic contract binding to access the raw methods on
}

// SpiritV3StateMulticallCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SpiritV3StateMulticallCallerRaw struct {
	Contract *SpiritV3StateMulticallCaller // Generic read-only contract binding to access the raw methods on
}

// SpiritV3StateMulticallTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SpiritV3StateMulticallTransactorRaw struct {
	Contract *SpiritV3StateMulticallTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSpiritV3StateMulticall creates a new instance of SpiritV3StateMulticall, bound to a specific deployed contract.
func NewSpiritV3StateMulticall(address common.Address, backend bind.ContractBackend) (*SpiritV3StateMulticall, error) {
	contract, err := bindSpiritV3StateMulticall(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SpiritV3StateMulticall{SpiritV3StateMulticallCaller: SpiritV3StateMulticallCaller{contract: contract}, SpiritV3StateMulticallTransactor: SpiritV3StateMulticallTransactor{contract: contract}, SpiritV3StateMulticallFilterer: SpiritV3StateMulticallFilterer{contract: contract}}, nil
}

// NewSpiritV3StateMulticallCaller creates a new read-only instance of SpiritV3StateMulticall, bound to a specific deployed contract.
func NewSpiritV3StateMulticallCaller(address common.Address, caller bind.ContractCaller) (*SpiritV3StateMulticallCaller, error) {
	contract, err := bindSpiritV3StateMulticall(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SpiritV3StateMulticallCaller{contract: contract}, nil
}

// NewSpiritV3StateMulticallTransactor creates a new write-only instance of SpiritV3StateMulticall, bound to a specific deployed contract.
func NewSpiritV3StateMulticallTransactor(address common.Address, transactor bind.ContractTransactor) (*SpiritV3StateMulticallTransactor, error) {
	contract, err := bindSpiritV3StateMulticall(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SpiritV3StateMulticallTransactor{contract: contract}, nil
}

// NewSpiritV3StateMulticallFilterer creates a new log filterer instance of SpiritV3StateMulticall, bound to a specific deployed contract.
func NewSpiritV3StateMulticallFilterer(address common.Address, filterer bind.ContractFilterer) (*SpiritV3StateMulticallFilterer, error) {
	contract, err := bindSpiritV3StateMulticall(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SpiritV3StateMulticallFilterer{contract: contract}, nil
}

// bindSpiritV3StateMulticall binds a generic wrapper to an already deployed contract.
func bindSpiritV3StateMulticall(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SpiritV3StateMulticallMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SpiritV3StateMulticall *SpiritV3StateMulticallRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SpiritV3StateMulticall.Contract.SpiritV3StateMulticallCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SpiritV3StateMulticall *SpiritV3StateMulticallRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpiritV3StateMulticall.Contract.SpiritV3StateMulticallTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SpiritV3StateMulticall *SpiritV3StateMulticallRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SpiritV3StateMulticall.Contract.SpiritV3StateMulticallTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SpiritV3StateMulticall.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SpiritV3StateMulticall *SpiritV3StateMulticallTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpiritV3StateMulticall.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SpiritV3StateMulticall *SpiritV3StateMulticallTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SpiritV3StateMulticall.Contract.contract.Transact(opts, method, params...)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint256,int128,int24,int24,uint256,uint256))[] ticks)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCaller) GetAdditionalBitmapWithTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []ISpiritV3StateMulticallTickBitMapMappings
	Ticks      []ISpiritV3StateMulticallTickInfoMappings
}, error) {
	var out []interface{}
	err := _SpiritV3StateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	outstruct := new(struct {
		TickBitmap []ISpiritV3StateMulticallTickBitMapMappings
		Ticks      []ISpiritV3StateMulticallTickInfoMappings
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TickBitmap = *abi.ConvertType(out[0], new([]ISpiritV3StateMulticallTickBitMapMappings)).(*[]ISpiritV3StateMulticallTickBitMapMappings)
	outstruct.Ticks = *abi.ConvertType(out[1], new([]ISpiritV3StateMulticallTickInfoMappings)).(*[]ISpiritV3StateMulticallTickInfoMappings)

	return *outstruct, err

}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint256,int128,int24,int24,uint256,uint256))[] ticks)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []ISpiritV3StateMulticallTickBitMapMappings
	Ticks      []ISpiritV3StateMulticallTickInfoMappings
}, error) {
	return _SpiritV3StateMulticall.Contract.GetAdditionalBitmapWithTicks(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithTicks is a free data retrieval call binding the contract method 0x8cad7c9e.
//
// Solidity: function getAdditionalBitmapWithTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap, (int24,(uint256,int128,int24,int24,uint256,uint256))[] ticks)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCallerSession) GetAdditionalBitmapWithTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (struct {
	TickBitmap []ISpiritV3StateMulticallTickBitMapMappings
	Ticks      []ISpiritV3StateMulticallTickInfoMappings
}, error) {
	return _SpiritV3StateMulticall.Contract.GetAdditionalBitmapWithTicks(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCaller) GetAdditionalBitmapWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]ISpiritV3StateMulticallTickBitMapMappings, error) {
	var out []interface{}
	err := _SpiritV3StateMulticall.contract.Call(opts, &out, "getAdditionalBitmapWithoutTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new([]ISpiritV3StateMulticallTickBitMapMappings), err
	}

	out0 := *abi.ConvertType(out[0], new([]ISpiritV3StateMulticallTickBitMapMappings)).(*[]ISpiritV3StateMulticallTickBitMapMappings)

	return out0, err

}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]ISpiritV3StateMulticallTickBitMapMappings, error) {
	return _SpiritV3StateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetAdditionalBitmapWithoutTicks is a free data retrieval call binding the contract method 0xbc34cce2.
//
// Solidity: function getAdditionalBitmapWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((int16,uint256)[] tickBitmap)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCallerSession) GetAdditionalBitmapWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) ([]ISpiritV3StateMulticallTickBitMapMappings, error) {
	return _SpiritV3StateMulticall.Contract.GetAdditionalBitmapWithoutTicks(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCaller) GetFullState(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (ISpiritV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _SpiritV3StateMulticall.contract.Call(opts, &out, "getFullState", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(ISpiritV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(ISpiritV3StateMulticallStateResult)).(*ISpiritV3StateMulticallStateResult)

	return out0, err

}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (ISpiritV3StateMulticallStateResult, error) {
	return _SpiritV3StateMulticall.Contract.GetFullState(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullState is a free data retrieval call binding the contract method 0x4cb74eb6.
//
// Solidity: function getFullState(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCallerSession) GetFullState(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (ISpiritV3StateMulticallStateResult, error) {
	return _SpiritV3StateMulticall.Contract.GetFullState(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCaller) GetFullStateWithRelativeBitmaps(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (ISpiritV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _SpiritV3StateMulticall.contract.Call(opts, &out, "getFullStateWithRelativeBitmaps", factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)

	if err != nil {
		return *new(ISpiritV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(ISpiritV3StateMulticallStateResult)).(*ISpiritV3StateMulticallStateResult)

	return out0, err

}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (ISpiritV3StateMulticallStateResult, error) {
	return _SpiritV3StateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithRelativeBitmaps is a free data retrieval call binding the contract method 0x06cbe3ba.
//
// Solidity: function getFullStateWithRelativeBitmaps(address factory, address tokenIn, address tokenOut, int16 leftBitmapAmount, int16 rightBitmapAmount) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCallerSession) GetFullStateWithRelativeBitmaps(factory common.Address, tokenIn common.Address, tokenOut common.Address, leftBitmapAmount int16, rightBitmapAmount int16) (ISpiritV3StateMulticallStateResult, error) {
	return _SpiritV3StateMulticall.Contract.GetFullStateWithRelativeBitmaps(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, leftBitmapAmount, rightBitmapAmount)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCaller) GetFullStateWithoutTicks(opts *bind.CallOpts, factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (ISpiritV3StateMulticallStateResult, error) {
	var out []interface{}
	err := _SpiritV3StateMulticall.contract.Call(opts, &out, "getFullStateWithoutTicks", factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)

	if err != nil {
		return *new(ISpiritV3StateMulticallStateResult), err
	}

	out0 := *abi.ConvertType(out[0], new(ISpiritV3StateMulticallStateResult)).(*ISpiritV3StateMulticallStateResult)

	return out0, err

}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (ISpiritV3StateMulticallStateResult, error) {
	return _SpiritV3StateMulticall.Contract.GetFullStateWithoutTicks(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// GetFullStateWithoutTicks is a free data retrieval call binding the contract method 0x6ae935db.
//
// Solidity: function getFullStateWithoutTicks(address factory, address tokenIn, address tokenOut, int16 tickBitmapStart, int16 tickBitmapEnd) view returns((address,uint256,(uint160,int24,uint16,uint8,uint16,uint16,uint16,uint16,bool),uint128,int24,uint128,(bool,uint32,int56,uint88,int24,int24,uint16),(int16,uint256)[],(int24,(uint256,int128,int24,int24,uint256,uint256))[]) state)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCallerSession) GetFullStateWithoutTicks(factory common.Address, tokenIn common.Address, tokenOut common.Address, tickBitmapStart int16, tickBitmapEnd int16) (ISpiritV3StateMulticallStateResult, error) {
	return _SpiritV3StateMulticall.Contract.GetFullStateWithoutTicks(&_SpiritV3StateMulticall.CallOpts, factory, tokenIn, tokenOut, tickBitmapStart, tickBitmapEnd)
}

// OracleTwap is a free data retrieval call binding the contract method 0xbf02e92f.
//
// Solidity: function oracleTwap() view returns(address)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCaller) OracleTwap(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SpiritV3StateMulticall.contract.Call(opts, &out, "oracleTwap")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OracleTwap is a free data retrieval call binding the contract method 0xbf02e92f.
//
// Solidity: function oracleTwap() view returns(address)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallSession) OracleTwap() (common.Address, error) {
	return _SpiritV3StateMulticall.Contract.OracleTwap(&_SpiritV3StateMulticall.CallOpts)
}

// OracleTwap is a free data retrieval call binding the contract method 0xbf02e92f.
//
// Solidity: function oracleTwap() view returns(address)
func (_SpiritV3StateMulticall *SpiritV3StateMulticallCallerSession) OracleTwap() (common.Address, error) {
	return _SpiritV3StateMulticall.Contract.OracleTwap(&_SpiritV3StateMulticall.CallOpts)
}
