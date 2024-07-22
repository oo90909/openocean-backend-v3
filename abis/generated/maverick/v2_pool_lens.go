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

// IMaverickV2PoolLensAddLiquidityParams is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensAddLiquidityParams struct {
	Kind    uint8
	Ticks   []int32
	Amounts []*big.Int
}

// IMaverickV2PoolLensAddParamsSpecification is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensAddParamsSpecification struct {
	SlippageFactorD18          *big.Int
	NumberOfPriceBreaksPerSide *big.Int
	TargetAmount               *big.Int
	TargetIsA                  bool
}

// IMaverickV2PoolLensAddParamsViewInputs is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensAddParamsViewInputs struct {
	Pool                     common.Address
	Kind                     uint8
	Ticks                    []int32
	RelativeLiquidityAmounts []*big.Int
	AddSpec                  IMaverickV2PoolLensAddParamsSpecification
}

// IMaverickV2PoolLensBinPositionKinds is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensBinPositionKinds struct {
	Values [4]*big.Int
}

// IMaverickV2PoolLensBinState is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensBinState struct {
	MergeBinBalance *big.Int
	TickBalance     *big.Int
	TotalSupply     *big.Int
	Kind            uint8
	Tick            int32
	MergeId         uint32
}

// IMaverickV2PoolLensBoostedPositionSpecification is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensBoostedPositionSpecification struct {
	Pool   common.Address
	BinIds []uint32
	Ratios []*big.Int
	Kind   uint8
}

// IMaverickV2PoolLensCreateAndAddParamsInputs is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensCreateAndAddParamsInputs struct {
	FeeAIn          uint64
	FeeBIn          uint64
	TickSpacing     uint16
	Lookback        uint32
	TokenA          common.Address
	TokenB          common.Address
	ActiveTick      int32
	Kinds           uint8
	DonateParams    IMaverickV2PoolLensAddLiquidityParams
	SwapAmount      *big.Int
	AddParams       IMaverickV2PoolLensAddLiquidityParams
	PackedAddParams [][]byte
	DeltaAOut       *big.Int
	DeltaBOut       *big.Int
	PreAddReserveA  *big.Int
	PreAddReserveB  *big.Int
}

// IMaverickV2PoolLensCreateAndAddParamsViewInputs is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensCreateAndAddParamsViewInputs struct {
	FeeAIn                   uint64
	FeeBIn                   uint64
	TickSpacing              uint16
	Lookback                 uint32
	TokenA                   common.Address
	TokenB                   common.Address
	ActiveTick               int32
	Kinds                    uint8
	InitialTargetB           *big.Int
	SqrtPrice                *big.Int
	Kind                     uint8
	Ticks                    []int32
	RelativeLiquidityAmounts []*big.Int
	TargetAmount             *big.Int
	TargetIsA                bool
}

// IMaverickV2PoolLensPoolState is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensPoolState struct {
	TickStateMapping       []IMaverickV2PoolLensTickState
	BinStateMapping        []IMaverickV2PoolLensBinState
	BinIdByTickKindMapping []IMaverickV2PoolLensBinPositionKinds
	State                  IMaverickV2PoolLensState
	ProtocolFees           IMaverickV2PoolLensReserves
}

// IMaverickV2PoolLensReserves is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensReserves struct {
	AmountA *big.Int
	AmountB *big.Int
}

// IMaverickV2PoolLensState is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensState struct {
	ReserveA           *big.Int
	ReserveB           *big.Int
	LastTwaD8          int64
	LastLogPriceD8     int64
	LastTimestamp      *big.Int
	ActiveTick         int32
	IsLocked           bool
	BinCounter         uint32
	ProtocolFeeRatioD3 uint8
}

// IMaverickV2PoolLensTickDeltas is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensTickDeltas struct {
	DeltaAOut *big.Int
	DeltaBOut *big.Int
	DeltaAs   []*big.Int
	DeltaBs   []*big.Int
}

// IMaverickV2PoolLensTickState is an auto generated low-level Go binding around an user-defined struct.
type IMaverickV2PoolLensTickState struct {
	ReserveA     *big.Int
	ReserveB     *big.Int
	TotalSupply  *big.Int
	BinIdsByTick [4]uint32
}

// MaverickV2PoolLensMetaData contains all meta data concerning the MaverickV2PoolLens contract.
var MaverickV2PoolLensMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"targetSqrtPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sqrtLowerTickPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sqrtUpperTickPrice\",\"type\":\"uint256\"}],\"name\":\"LensTargetPriceOutOfBounds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"targetIsA\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"deltaA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deltaB\",\"type\":\"uint256\"}],\"name\":\"LensTargetingTokenWithNoDelta\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"relativeLiquidityAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deltaA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deltaB\",\"type\":\"uint256\"}],\"name\":\"LensTooLittleLiquidity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LiquidityUtilitiesFailedToFindDeltaAmounts\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"initialTargetB\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deltaLpBalance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minimumRequiredLpBalance\",\"type\":\"uint256\"}],\"name\":\"LiquidityUtilitiesInitialTargetBTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LiquidityUtilitiesNoSwapLiquidity\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"targetSqrtPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sqrtLowerTickPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sqrtUpperTickPrice\",\"type\":\"uint256\"}],\"name\":\"LiquidityUtilitiesTargetPriceOutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MathOverflowedMulDiv\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"bits\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintDowncast\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"tick\",\"type\":\"int256\"}],\"name\":\"TickMaxExceeded\",\"type\":\"error\"},{\"inputs\":[{\"components\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"relativeLiquidityAmounts\",\"type\":\"uint128[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"slippageFactorD18\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"numberOfPriceBreaksPerSide\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"targetAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"targetIsA\",\"type\":\"bool\"}],\"internalType\":\"structIMaverickV2PoolLens.AddParamsSpecification\",\"name\":\"addSpec\",\"type\":\"tuple\"}],\"internalType\":\"structIMaverickV2PoolLens.AddParamsViewInputs\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"getAddLiquidityParams\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"packedSqrtPriceBreaks\",\"type\":\"bytes\"},{\"internalType\":\"bytes[]\",\"name\":\"packedArgs\",\"type\":\"bytes[]\"},{\"internalType\":\"uint88[]\",\"name\":\"sqrtPriceBreaks\",\"type\":\"uint88[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"internalType\":\"structIMaverickV2PoolLens.AddLiquidityParams[]\",\"name\":\"addParams\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deltaAOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deltaBOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"deltaAs\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"deltaBs\",\"type\":\"uint256[]\"}],\"internalType\":\"structIMaverickV2PoolLens.TickDeltas[]\",\"name\":\"tickDeltas\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2BoostedPosition\",\"name\":\"boostedPosition\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"slippageFactorD18\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"numberOfPriceBreaksPerSide\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"targetAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"targetIsA\",\"type\":\"bool\"}],\"internalType\":\"structIMaverickV2PoolLens.AddParamsSpecification\",\"name\":\"addSpec\",\"type\":\"tuple\"}],\"name\":\"getAddLiquidityParamsForBoostedPosition\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"packedSqrtPriceBreaks\",\"type\":\"bytes\"},{\"internalType\":\"bytes[]\",\"name\":\"packedArgs\",\"type\":\"bytes[]\"},{\"internalType\":\"uint88[]\",\"name\":\"sqrtPriceBreaks\",\"type\":\"uint88[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"internalType\":\"structIMaverickV2PoolLens.AddLiquidityParams[]\",\"name\":\"addParams\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deltaAOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deltaBOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"deltaAs\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"deltaBs\",\"type\":\"uint256[]\"}],\"internalType\":\"structIMaverickV2PoolLens.TickDeltas[]\",\"name\":\"tickDeltas\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint32[]\",\"name\":\"binIds\",\"type\":\"uint32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"ratios\",\"type\":\"uint128[]\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"}],\"internalType\":\"structIMaverickV2PoolLens.BoostedPositionSpecification\",\"name\":\"bpSpec\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"slippageFactorD18\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"numberOfPriceBreaksPerSide\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"targetAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"targetIsA\",\"type\":\"bool\"}],\"internalType\":\"structIMaverickV2PoolLens.AddParamsSpecification\",\"name\":\"addSpec\",\"type\":\"tuple\"}],\"name\":\"getCreateBoostedPositionParams\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"packedSqrtPriceBreaks\",\"type\":\"bytes\"},{\"internalType\":\"bytes[]\",\"name\":\"packedArgs\",\"type\":\"bytes[]\"},{\"internalType\":\"uint88[]\",\"name\":\"sqrtPriceBreaks\",\"type\":\"uint88[]\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"internalType\":\"structIMaverickV2PoolLens.AddLiquidityParams[]\",\"name\":\"addParams\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"deltaAOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deltaBOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"deltaAs\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"deltaBs\",\"type\":\"uint256[]\"}],\"internalType\":\"structIMaverickV2PoolLens.TickDeltas[]\",\"name\":\"tickDeltas\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"feeAIn\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"feeBIn\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"tickSpacing\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"lookback\",\"type\":\"uint32\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"initialTargetB\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sqrtPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"relativeLiquidityAmounts\",\"type\":\"uint128[]\"},{\"internalType\":\"uint256\",\"name\":\"targetAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"targetIsA\",\"type\":\"bool\"}],\"internalType\":\"structIMaverickV2PoolLens.CreateAndAddParamsViewInputs\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"contractIMaverickV2Factory\",\"name\":\"factory\",\"type\":\"address\"}],\"name\":\"getCreatePoolAtPriceAndAddLiquidityParams\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"feeAIn\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"feeBIn\",\"type\":\"uint64\"},{\"internalType\":\"uint16\",\"name\":\"tickSpacing\",\"type\":\"uint16\"},{\"internalType\":\"uint32\",\"name\":\"lookback\",\"type\":\"uint32\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenA\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenB\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint8\",\"name\":\"kinds\",\"type\":\"uint8\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"internalType\":\"structIMaverickV2PoolLens.AddLiquidityParams\",\"name\":\"donateParams\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"swapAmount\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"internalType\":\"uint128[]\",\"name\":\"amounts\",\"type\":\"uint128[]\"}],\"internalType\":\"structIMaverickV2PoolLens.AddLiquidityParams\",\"name\":\"addParams\",\"type\":\"tuple\"},{\"internalType\":\"bytes[]\",\"name\":\"packedAddParams\",\"type\":\"bytes[]\"},{\"internalType\":\"uint256\",\"name\":\"deltaAOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deltaBOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"preAddReserveA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"preAddReserveB\",\"type\":\"uint256\"}],\"internalType\":\"structIMaverickV2PoolLens.CreateAndAddParamsInputs\",\"name\":\"output\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"binStart\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"binEnd\",\"type\":\"uint32\"}],\"name\":\"getFullPoolState\",\"outputs\":[{\"components\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint32[4]\",\"name\":\"binIdsByTick\",\"type\":\"uint32[4]\"}],\"internalType\":\"structIMaverickV2PoolLens.TickState[]\",\"name\":\"tickStateMapping\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"mergeBinBalance\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"tickBalance\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint8\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"int32\",\"name\":\"tick\",\"type\":\"int32\"},{\"internalType\":\"uint32\",\"name\":\"mergeId\",\"type\":\"uint32\"}],\"internalType\":\"structIMaverickV2PoolLens.BinState[]\",\"name\":\"binStateMapping\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint128[4]\",\"name\":\"values\",\"type\":\"uint128[4]\"}],\"internalType\":\"structIMaverickV2PoolLens.BinPositionKinds[]\",\"name\":\"binIdByTickKindMapping\",\"type\":\"tuple[]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"int64\",\"name\":\"lastTwaD8\",\"type\":\"int64\"},{\"internalType\":\"int64\",\"name\":\"lastLogPriceD8\",\"type\":\"int64\"},{\"internalType\":\"uint40\",\"name\":\"lastTimestamp\",\"type\":\"uint40\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"bool\",\"name\":\"isLocked\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"binCounter\",\"type\":\"uint32\"},{\"internalType\":\"uint8\",\"name\":\"protocolFeeRatioD3\",\"type\":\"uint8\"}],\"internalType\":\"structIMaverickV2PoolLens.State\",\"name\":\"state\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amountA\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountB\",\"type\":\"uint256\"}],\"internalType\":\"structIMaverickV2PoolLens.Reserves\",\"name\":\"protocolFees\",\"type\":\"tuple\"}],\"internalType\":\"structIMaverickV2PoolLens.PoolState\",\"name\":\"poolState\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolSqrtPrice\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"sqrtPrice\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"tick\",\"type\":\"int32\"}],\"name\":\"getTickSqrtPriceAndL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"sqrtPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"tickStart\",\"type\":\"int32\"},{\"internalType\":\"int32\",\"name\":\"tickEnd\",\"type\":\"int32\"}],\"name\":\"getTicks\",\"outputs\":[{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint32[4]\",\"name\":\"binIdsByTick\",\"type\":\"uint32[4]\"}],\"internalType\":\"structIMaverickV2PoolLens.TickState[]\",\"name\":\"tickStates\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"tickRadius\",\"type\":\"int32\"}],\"name\":\"getTicksAroundActive\",\"outputs\":[{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint32[4]\",\"name\":\"binIdsByTick\",\"type\":\"uint32[4]\"}],\"internalType\":\"structIMaverickV2PoolLens.TickState[]\",\"name\":\"tickStates\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"tickRadius\",\"type\":\"int32\"}],\"name\":\"getTicksAroundActiveWLiquidity\",\"outputs\":[{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint32[4]\",\"name\":\"binIdsByTick\",\"type\":\"uint32[4]\"}],\"internalType\":\"structIMaverickV2PoolLens.TickState[]\",\"name\":\"tickStates\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"liquidities\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"sqrtLowerTickPrices\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"sqrtUpperTickPrices\",\"type\":\"uint256[]\"},{\"internalType\":\"int32\",\"name\":\"activeTick\",\"type\":\"int32\"},{\"internalType\":\"uint256\",\"name\":\"feeAIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeBIn\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"int32\",\"name\":\"tickStart\",\"type\":\"int32\"},{\"internalType\":\"int32\",\"name\":\"tickEnd\",\"type\":\"int32\"}],\"name\":\"getTicksWLiqudity\",\"outputs\":[{\"internalType\":\"int32[]\",\"name\":\"ticks\",\"type\":\"int32[]\"},{\"components\":[{\"internalType\":\"uint128\",\"name\":\"reserveA\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"reserveB\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"totalSupply\",\"type\":\"uint128\"},{\"internalType\":\"uint32[4]\",\"name\":\"binIdsByTick\",\"type\":\"uint32[4]\"}],\"internalType\":\"structIMaverickV2PoolLens.TickState[]\",\"name\":\"tickStates\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"liquidities\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"sqrtLowerTickPrices\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"sqrtUpperTickPrices\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIMaverickV2Pool\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"tokenScales\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAScale\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenBScale\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// MaverickV2PoolLensABI is the input ABI used to generate the binding from.
// Deprecated: Use MaverickV2PoolLensMetaData.ABI instead.
var MaverickV2PoolLensABI = MaverickV2PoolLensMetaData.ABI

// MaverickV2PoolLens is an auto generated Go binding around an Ethereum contract.
type MaverickV2PoolLens struct {
	MaverickV2PoolLensCaller     // Read-only binding to the contract
	MaverickV2PoolLensTransactor // Write-only binding to the contract
	MaverickV2PoolLensFilterer   // Log filterer for contract events
}

// MaverickV2PoolLensCaller is an auto generated read-only Go binding around an Ethereum contract.
type MaverickV2PoolLensCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2PoolLensTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MaverickV2PoolLensTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2PoolLensFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MaverickV2PoolLensFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MaverickV2PoolLensSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MaverickV2PoolLensSession struct {
	Contract     *MaverickV2PoolLens // Generic contract binding to set the session for
	CallOpts     bind.CallOpts       // Call options to use throughout this session
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// MaverickV2PoolLensCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MaverickV2PoolLensCallerSession struct {
	Contract *MaverickV2PoolLensCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts             // Call options to use throughout this session
}

// MaverickV2PoolLensTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MaverickV2PoolLensTransactorSession struct {
	Contract     *MaverickV2PoolLensTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// MaverickV2PoolLensRaw is an auto generated low-level Go binding around an Ethereum contract.
type MaverickV2PoolLensRaw struct {
	Contract *MaverickV2PoolLens // Generic contract binding to access the raw methods on
}

// MaverickV2PoolLensCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MaverickV2PoolLensCallerRaw struct {
	Contract *MaverickV2PoolLensCaller // Generic read-only contract binding to access the raw methods on
}

// MaverickV2PoolLensTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MaverickV2PoolLensTransactorRaw struct {
	Contract *MaverickV2PoolLensTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMaverickV2PoolLens creates a new instance of MaverickV2PoolLens, bound to a specific deployed contract.
func NewMaverickV2PoolLens(address common.Address, backend bind.ContractBackend) (*MaverickV2PoolLens, error) {
	contract, err := bindMaverickV2PoolLens(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolLens{MaverickV2PoolLensCaller: MaverickV2PoolLensCaller{contract: contract}, MaverickV2PoolLensTransactor: MaverickV2PoolLensTransactor{contract: contract}, MaverickV2PoolLensFilterer: MaverickV2PoolLensFilterer{contract: contract}}, nil
}

// NewMaverickV2PoolLensCaller creates a new read-only instance of MaverickV2PoolLens, bound to a specific deployed contract.
func NewMaverickV2PoolLensCaller(address common.Address, caller bind.ContractCaller) (*MaverickV2PoolLensCaller, error) {
	contract, err := bindMaverickV2PoolLens(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolLensCaller{contract: contract}, nil
}

// NewMaverickV2PoolLensTransactor creates a new write-only instance of MaverickV2PoolLens, bound to a specific deployed contract.
func NewMaverickV2PoolLensTransactor(address common.Address, transactor bind.ContractTransactor) (*MaverickV2PoolLensTransactor, error) {
	contract, err := bindMaverickV2PoolLens(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolLensTransactor{contract: contract}, nil
}

// NewMaverickV2PoolLensFilterer creates a new log filterer instance of MaverickV2PoolLens, bound to a specific deployed contract.
func NewMaverickV2PoolLensFilterer(address common.Address, filterer bind.ContractFilterer) (*MaverickV2PoolLensFilterer, error) {
	contract, err := bindMaverickV2PoolLens(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MaverickV2PoolLensFilterer{contract: contract}, nil
}

// bindMaverickV2PoolLens binds a generic wrapper to an already deployed contract.
func bindMaverickV2PoolLens(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MaverickV2PoolLensMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickV2PoolLens *MaverickV2PoolLensRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickV2PoolLens.Contract.MaverickV2PoolLensCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickV2PoolLens *MaverickV2PoolLensRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickV2PoolLens.Contract.MaverickV2PoolLensTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickV2PoolLens *MaverickV2PoolLensRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickV2PoolLens.Contract.MaverickV2PoolLensTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MaverickV2PoolLens.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MaverickV2PoolLens *MaverickV2PoolLensTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MaverickV2PoolLens.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MaverickV2PoolLens *MaverickV2PoolLensTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MaverickV2PoolLens.Contract.contract.Transact(opts, method, params...)
}

// GetAddLiquidityParams is a free data retrieval call binding the contract method 0x6fbbf6a3.
//
// Solidity: function getAddLiquidityParams((address,uint8,int32[],uint128[],(uint256,uint256,uint256,bool)) params) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetAddLiquidityParams(opts *bind.CallOpts, params IMaverickV2PoolLensAddParamsViewInputs) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getAddLiquidityParams", params)

	outstruct := new(struct {
		PackedSqrtPriceBreaks []byte
		PackedArgs            [][]byte
		SqrtPriceBreaks       []*big.Int
		AddParams             []IMaverickV2PoolLensAddLiquidityParams
		TickDeltas            []IMaverickV2PoolLensTickDeltas
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PackedSqrtPriceBreaks = *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	outstruct.PackedArgs = *abi.ConvertType(out[1], new([][]byte)).(*[][]byte)
	outstruct.SqrtPriceBreaks = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)
	outstruct.AddParams = *abi.ConvertType(out[3], new([]IMaverickV2PoolLensAddLiquidityParams)).(*[]IMaverickV2PoolLensAddLiquidityParams)
	outstruct.TickDeltas = *abi.ConvertType(out[4], new([]IMaverickV2PoolLensTickDeltas)).(*[]IMaverickV2PoolLensTickDeltas)

	return *outstruct, err

}

// GetAddLiquidityParams is a free data retrieval call binding the contract method 0x6fbbf6a3.
//
// Solidity: function getAddLiquidityParams((address,uint8,int32[],uint128[],(uint256,uint256,uint256,bool)) params) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetAddLiquidityParams(params IMaverickV2PoolLensAddParamsViewInputs) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	return _MaverickV2PoolLens.Contract.GetAddLiquidityParams(&_MaverickV2PoolLens.CallOpts, params)
}

// GetAddLiquidityParams is a free data retrieval call binding the contract method 0x6fbbf6a3.
//
// Solidity: function getAddLiquidityParams((address,uint8,int32[],uint128[],(uint256,uint256,uint256,bool)) params) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetAddLiquidityParams(params IMaverickV2PoolLensAddParamsViewInputs) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	return _MaverickV2PoolLens.Contract.GetAddLiquidityParams(&_MaverickV2PoolLens.CallOpts, params)
}

// GetAddLiquidityParamsForBoostedPosition is a free data retrieval call binding the contract method 0xe8fd7f32.
//
// Solidity: function getAddLiquidityParamsForBoostedPosition(address boostedPosition, (uint256,uint256,uint256,bool) addSpec) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetAddLiquidityParamsForBoostedPosition(opts *bind.CallOpts, boostedPosition common.Address, addSpec IMaverickV2PoolLensAddParamsSpecification) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getAddLiquidityParamsForBoostedPosition", boostedPosition, addSpec)

	outstruct := new(struct {
		PackedSqrtPriceBreaks []byte
		PackedArgs            [][]byte
		SqrtPriceBreaks       []*big.Int
		AddParams             []IMaverickV2PoolLensAddLiquidityParams
		TickDeltas            []IMaverickV2PoolLensTickDeltas
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PackedSqrtPriceBreaks = *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	outstruct.PackedArgs = *abi.ConvertType(out[1], new([][]byte)).(*[][]byte)
	outstruct.SqrtPriceBreaks = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)
	outstruct.AddParams = *abi.ConvertType(out[3], new([]IMaverickV2PoolLensAddLiquidityParams)).(*[]IMaverickV2PoolLensAddLiquidityParams)
	outstruct.TickDeltas = *abi.ConvertType(out[4], new([]IMaverickV2PoolLensTickDeltas)).(*[]IMaverickV2PoolLensTickDeltas)

	return *outstruct, err

}

// GetAddLiquidityParamsForBoostedPosition is a free data retrieval call binding the contract method 0xe8fd7f32.
//
// Solidity: function getAddLiquidityParamsForBoostedPosition(address boostedPosition, (uint256,uint256,uint256,bool) addSpec) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetAddLiquidityParamsForBoostedPosition(boostedPosition common.Address, addSpec IMaverickV2PoolLensAddParamsSpecification) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	return _MaverickV2PoolLens.Contract.GetAddLiquidityParamsForBoostedPosition(&_MaverickV2PoolLens.CallOpts, boostedPosition, addSpec)
}

// GetAddLiquidityParamsForBoostedPosition is a free data retrieval call binding the contract method 0xe8fd7f32.
//
// Solidity: function getAddLiquidityParamsForBoostedPosition(address boostedPosition, (uint256,uint256,uint256,bool) addSpec) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetAddLiquidityParamsForBoostedPosition(boostedPosition common.Address, addSpec IMaverickV2PoolLensAddParamsSpecification) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	return _MaverickV2PoolLens.Contract.GetAddLiquidityParamsForBoostedPosition(&_MaverickV2PoolLens.CallOpts, boostedPosition, addSpec)
}

// GetCreateBoostedPositionParams is a free data retrieval call binding the contract method 0x91062e7f.
//
// Solidity: function getCreateBoostedPositionParams((address,uint32[],uint128[],uint8) bpSpec, (uint256,uint256,uint256,bool) addSpec) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetCreateBoostedPositionParams(opts *bind.CallOpts, bpSpec IMaverickV2PoolLensBoostedPositionSpecification, addSpec IMaverickV2PoolLensAddParamsSpecification) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getCreateBoostedPositionParams", bpSpec, addSpec)

	outstruct := new(struct {
		PackedSqrtPriceBreaks []byte
		PackedArgs            [][]byte
		SqrtPriceBreaks       []*big.Int
		AddParams             []IMaverickV2PoolLensAddLiquidityParams
		TickDeltas            []IMaverickV2PoolLensTickDeltas
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.PackedSqrtPriceBreaks = *abi.ConvertType(out[0], new([]byte)).(*[]byte)
	outstruct.PackedArgs = *abi.ConvertType(out[1], new([][]byte)).(*[][]byte)
	outstruct.SqrtPriceBreaks = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)
	outstruct.AddParams = *abi.ConvertType(out[3], new([]IMaverickV2PoolLensAddLiquidityParams)).(*[]IMaverickV2PoolLensAddLiquidityParams)
	outstruct.TickDeltas = *abi.ConvertType(out[4], new([]IMaverickV2PoolLensTickDeltas)).(*[]IMaverickV2PoolLensTickDeltas)

	return *outstruct, err

}

// GetCreateBoostedPositionParams is a free data retrieval call binding the contract method 0x91062e7f.
//
// Solidity: function getCreateBoostedPositionParams((address,uint32[],uint128[],uint8) bpSpec, (uint256,uint256,uint256,bool) addSpec) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetCreateBoostedPositionParams(bpSpec IMaverickV2PoolLensBoostedPositionSpecification, addSpec IMaverickV2PoolLensAddParamsSpecification) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	return _MaverickV2PoolLens.Contract.GetCreateBoostedPositionParams(&_MaverickV2PoolLens.CallOpts, bpSpec, addSpec)
}

// GetCreateBoostedPositionParams is a free data retrieval call binding the contract method 0x91062e7f.
//
// Solidity: function getCreateBoostedPositionParams((address,uint32[],uint128[],uint8) bpSpec, (uint256,uint256,uint256,bool) addSpec) view returns(bytes packedSqrtPriceBreaks, bytes[] packedArgs, uint88[] sqrtPriceBreaks, (uint8,int32[],uint128[])[] addParams, (uint256,uint256,uint256[],uint256[])[] tickDeltas)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetCreateBoostedPositionParams(bpSpec IMaverickV2PoolLensBoostedPositionSpecification, addSpec IMaverickV2PoolLensAddParamsSpecification) (struct {
	PackedSqrtPriceBreaks []byte
	PackedArgs            [][]byte
	SqrtPriceBreaks       []*big.Int
	AddParams             []IMaverickV2PoolLensAddLiquidityParams
	TickDeltas            []IMaverickV2PoolLensTickDeltas
}, error) {
	return _MaverickV2PoolLens.Contract.GetCreateBoostedPositionParams(&_MaverickV2PoolLens.CallOpts, bpSpec, addSpec)
}

// GetCreatePoolAtPriceAndAddLiquidityParams is a free data retrieval call binding the contract method 0xc81c23eb.
//
// Solidity: function getCreatePoolAtPriceAndAddLiquidityParams((uint64,uint64,uint16,uint32,address,address,int32,uint8,uint256,uint256,uint8,int32[],uint128[],uint256,bool) params, address factory) view returns((uint64,uint64,uint16,uint32,address,address,int32,uint8,(uint8,int32[],uint128[]),uint256,(uint8,int32[],uint128[]),bytes[],uint256,uint256,uint256,uint256) output)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetCreatePoolAtPriceAndAddLiquidityParams(opts *bind.CallOpts, params IMaverickV2PoolLensCreateAndAddParamsViewInputs, factory common.Address) (IMaverickV2PoolLensCreateAndAddParamsInputs, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getCreatePoolAtPriceAndAddLiquidityParams", params, factory)

	if err != nil {
		return *new(IMaverickV2PoolLensCreateAndAddParamsInputs), err
	}

	out0 := *abi.ConvertType(out[0], new(IMaverickV2PoolLensCreateAndAddParamsInputs)).(*IMaverickV2PoolLensCreateAndAddParamsInputs)

	return out0, err

}

// GetCreatePoolAtPriceAndAddLiquidityParams is a free data retrieval call binding the contract method 0xc81c23eb.
//
// Solidity: function getCreatePoolAtPriceAndAddLiquidityParams((uint64,uint64,uint16,uint32,address,address,int32,uint8,uint256,uint256,uint8,int32[],uint128[],uint256,bool) params, address factory) view returns((uint64,uint64,uint16,uint32,address,address,int32,uint8,(uint8,int32[],uint128[]),uint256,(uint8,int32[],uint128[]),bytes[],uint256,uint256,uint256,uint256) output)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetCreatePoolAtPriceAndAddLiquidityParams(params IMaverickV2PoolLensCreateAndAddParamsViewInputs, factory common.Address) (IMaverickV2PoolLensCreateAndAddParamsInputs, error) {
	return _MaverickV2PoolLens.Contract.GetCreatePoolAtPriceAndAddLiquidityParams(&_MaverickV2PoolLens.CallOpts, params, factory)
}

// GetCreatePoolAtPriceAndAddLiquidityParams is a free data retrieval call binding the contract method 0xc81c23eb.
//
// Solidity: function getCreatePoolAtPriceAndAddLiquidityParams((uint64,uint64,uint16,uint32,address,address,int32,uint8,uint256,uint256,uint8,int32[],uint128[],uint256,bool) params, address factory) view returns((uint64,uint64,uint16,uint32,address,address,int32,uint8,(uint8,int32[],uint128[]),uint256,(uint8,int32[],uint128[]),bytes[],uint256,uint256,uint256,uint256) output)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetCreatePoolAtPriceAndAddLiquidityParams(params IMaverickV2PoolLensCreateAndAddParamsViewInputs, factory common.Address) (IMaverickV2PoolLensCreateAndAddParamsInputs, error) {
	return _MaverickV2PoolLens.Contract.GetCreatePoolAtPriceAndAddLiquidityParams(&_MaverickV2PoolLens.CallOpts, params, factory)
}

// GetFullPoolState is a free data retrieval call binding the contract method 0xec1eef21.
//
// Solidity: function getFullPoolState(address pool, uint32 binStart, uint32 binEnd) view returns(((uint128,uint128,uint128,uint32[4])[],(uint128,uint128,uint128,uint8,int32,uint32)[],(uint128[4])[],(uint128,uint128,int64,int64,uint40,int32,bool,uint32,uint8),(uint256,uint256)) poolState)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetFullPoolState(opts *bind.CallOpts, pool common.Address, binStart uint32, binEnd uint32) (IMaverickV2PoolLensPoolState, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getFullPoolState", pool, binStart, binEnd)

	if err != nil {
		return *new(IMaverickV2PoolLensPoolState), err
	}

	out0 := *abi.ConvertType(out[0], new(IMaverickV2PoolLensPoolState)).(*IMaverickV2PoolLensPoolState)

	return out0, err

}

// GetFullPoolState is a free data retrieval call binding the contract method 0xec1eef21.
//
// Solidity: function getFullPoolState(address pool, uint32 binStart, uint32 binEnd) view returns(((uint128,uint128,uint128,uint32[4])[],(uint128,uint128,uint128,uint8,int32,uint32)[],(uint128[4])[],(uint128,uint128,int64,int64,uint40,int32,bool,uint32,uint8),(uint256,uint256)) poolState)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetFullPoolState(pool common.Address, binStart uint32, binEnd uint32) (IMaverickV2PoolLensPoolState, error) {
	return _MaverickV2PoolLens.Contract.GetFullPoolState(&_MaverickV2PoolLens.CallOpts, pool, binStart, binEnd)
}

// GetFullPoolState is a free data retrieval call binding the contract method 0xec1eef21.
//
// Solidity: function getFullPoolState(address pool, uint32 binStart, uint32 binEnd) view returns(((uint128,uint128,uint128,uint32[4])[],(uint128,uint128,uint128,uint8,int32,uint32)[],(uint128[4])[],(uint128,uint128,int64,int64,uint40,int32,bool,uint32,uint8),(uint256,uint256)) poolState)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetFullPoolState(pool common.Address, binStart uint32, binEnd uint32) (IMaverickV2PoolLensPoolState, error) {
	return _MaverickV2PoolLens.Contract.GetFullPoolState(&_MaverickV2PoolLens.CallOpts, pool, binStart, binEnd)
}

// GetPoolPrice is a free data retrieval call binding the contract method 0x0a6de2c9.
//
// Solidity: function getPoolPrice(address pool) view returns(uint256 price)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetPoolPrice(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getPoolPrice", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolPrice is a free data retrieval call binding the contract method 0x0a6de2c9.
//
// Solidity: function getPoolPrice(address pool) view returns(uint256 price)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetPoolPrice(pool common.Address) (*big.Int, error) {
	return _MaverickV2PoolLens.Contract.GetPoolPrice(&_MaverickV2PoolLens.CallOpts, pool)
}

// GetPoolPrice is a free data retrieval call binding the contract method 0x0a6de2c9.
//
// Solidity: function getPoolPrice(address pool) view returns(uint256 price)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetPoolPrice(pool common.Address) (*big.Int, error) {
	return _MaverickV2PoolLens.Contract.GetPoolPrice(&_MaverickV2PoolLens.CallOpts, pool)
}

// GetPoolSqrtPrice is a free data retrieval call binding the contract method 0x90264845.
//
// Solidity: function getPoolSqrtPrice(address pool) view returns(uint256 sqrtPrice)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetPoolSqrtPrice(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getPoolSqrtPrice", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolSqrtPrice is a free data retrieval call binding the contract method 0x90264845.
//
// Solidity: function getPoolSqrtPrice(address pool) view returns(uint256 sqrtPrice)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetPoolSqrtPrice(pool common.Address) (*big.Int, error) {
	return _MaverickV2PoolLens.Contract.GetPoolSqrtPrice(&_MaverickV2PoolLens.CallOpts, pool)
}

// GetPoolSqrtPrice is a free data retrieval call binding the contract method 0x90264845.
//
// Solidity: function getPoolSqrtPrice(address pool) view returns(uint256 sqrtPrice)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetPoolSqrtPrice(pool common.Address) (*big.Int, error) {
	return _MaverickV2PoolLens.Contract.GetPoolSqrtPrice(&_MaverickV2PoolLens.CallOpts, pool)
}

// GetTickSqrtPriceAndL is a free data retrieval call binding the contract method 0x93c0ffc2.
//
// Solidity: function getTickSqrtPriceAndL(address pool, int32 tick) view returns(uint256 sqrtPrice, uint256 liquidity)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetTickSqrtPriceAndL(opts *bind.CallOpts, pool common.Address, tick int32) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getTickSqrtPriceAndL", pool, tick)

	outstruct := new(struct {
		SqrtPrice *big.Int
		Liquidity *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SqrtPrice = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Liquidity = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTickSqrtPriceAndL is a free data retrieval call binding the contract method 0x93c0ffc2.
//
// Solidity: function getTickSqrtPriceAndL(address pool, int32 tick) view returns(uint256 sqrtPrice, uint256 liquidity)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetTickSqrtPriceAndL(pool common.Address, tick int32) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
}, error) {
	return _MaverickV2PoolLens.Contract.GetTickSqrtPriceAndL(&_MaverickV2PoolLens.CallOpts, pool, tick)
}

// GetTickSqrtPriceAndL is a free data retrieval call binding the contract method 0x93c0ffc2.
//
// Solidity: function getTickSqrtPriceAndL(address pool, int32 tick) view returns(uint256 sqrtPrice, uint256 liquidity)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetTickSqrtPriceAndL(pool common.Address, tick int32) (struct {
	SqrtPrice *big.Int
	Liquidity *big.Int
}, error) {
	return _MaverickV2PoolLens.Contract.GetTickSqrtPriceAndL(&_MaverickV2PoolLens.CallOpts, pool, tick)
}

// GetTicks is a free data retrieval call binding the contract method 0xd2ffb823.
//
// Solidity: function getTicks(address pool, int32 tickStart, int32 tickEnd) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetTicks(opts *bind.CallOpts, pool common.Address, tickStart int32, tickEnd int32) (struct {
	Ticks      []int32
	TickStates []IMaverickV2PoolLensTickState
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getTicks", pool, tickStart, tickEnd)

	outstruct := new(struct {
		Ticks      []int32
		TickStates []IMaverickV2PoolLensTickState
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Ticks = *abi.ConvertType(out[0], new([]int32)).(*[]int32)
	outstruct.TickStates = *abi.ConvertType(out[1], new([]IMaverickV2PoolLensTickState)).(*[]IMaverickV2PoolLensTickState)

	return *outstruct, err

}

// GetTicks is a free data retrieval call binding the contract method 0xd2ffb823.
//
// Solidity: function getTicks(address pool, int32 tickStart, int32 tickEnd) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetTicks(pool common.Address, tickStart int32, tickEnd int32) (struct {
	Ticks      []int32
	TickStates []IMaverickV2PoolLensTickState
}, error) {
	return _MaverickV2PoolLens.Contract.GetTicks(&_MaverickV2PoolLens.CallOpts, pool, tickStart, tickEnd)
}

// GetTicks is a free data retrieval call binding the contract method 0xd2ffb823.
//
// Solidity: function getTicks(address pool, int32 tickStart, int32 tickEnd) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetTicks(pool common.Address, tickStart int32, tickEnd int32) (struct {
	Ticks      []int32
	TickStates []IMaverickV2PoolLensTickState
}, error) {
	return _MaverickV2PoolLens.Contract.GetTicks(&_MaverickV2PoolLens.CallOpts, pool, tickStart, tickEnd)
}

// GetTicksAroundActive is a free data retrieval call binding the contract method 0xa45b3ef8.
//
// Solidity: function getTicksAroundActive(address pool, int32 tickRadius) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetTicksAroundActive(opts *bind.CallOpts, pool common.Address, tickRadius int32) (struct {
	Ticks      []int32
	TickStates []IMaverickV2PoolLensTickState
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getTicksAroundActive", pool, tickRadius)

	outstruct := new(struct {
		Ticks      []int32
		TickStates []IMaverickV2PoolLensTickState
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Ticks = *abi.ConvertType(out[0], new([]int32)).(*[]int32)
	outstruct.TickStates = *abi.ConvertType(out[1], new([]IMaverickV2PoolLensTickState)).(*[]IMaverickV2PoolLensTickState)

	return *outstruct, err

}

// GetTicksAroundActive is a free data retrieval call binding the contract method 0xa45b3ef8.
//
// Solidity: function getTicksAroundActive(address pool, int32 tickRadius) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetTicksAroundActive(pool common.Address, tickRadius int32) (struct {
	Ticks      []int32
	TickStates []IMaverickV2PoolLensTickState
}, error) {
	return _MaverickV2PoolLens.Contract.GetTicksAroundActive(&_MaverickV2PoolLens.CallOpts, pool, tickRadius)
}

// GetTicksAroundActive is a free data retrieval call binding the contract method 0xa45b3ef8.
//
// Solidity: function getTicksAroundActive(address pool, int32 tickRadius) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetTicksAroundActive(pool common.Address, tickRadius int32) (struct {
	Ticks      []int32
	TickStates []IMaverickV2PoolLensTickState
}, error) {
	return _MaverickV2PoolLens.Contract.GetTicksAroundActive(&_MaverickV2PoolLens.CallOpts, pool, tickRadius)
}

// GetTicksAroundActiveWLiquidity is a free data retrieval call binding the contract method 0xd00bbce4.
//
// Solidity: function getTicksAroundActiveWLiquidity(address pool, int32 tickRadius) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates, uint256[] liquidities, uint256[] sqrtLowerTickPrices, uint256[] sqrtUpperTickPrices, int32 activeTick, uint256 feeAIn, uint256 feeBIn)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetTicksAroundActiveWLiquidity(opts *bind.CallOpts, pool common.Address, tickRadius int32) (struct {
	Ticks               []int32
	TickStates          []IMaverickV2PoolLensTickState
	Liquidities         []*big.Int
	SqrtLowerTickPrices []*big.Int
	SqrtUpperTickPrices []*big.Int
	ActiveTick          int32
	FeeAIn              *big.Int
	FeeBIn              *big.Int
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getTicksAroundActiveWLiquidity", pool, tickRadius)

	outstruct := new(struct {
		Ticks               []int32
		TickStates          []IMaverickV2PoolLensTickState
		Liquidities         []*big.Int
		SqrtLowerTickPrices []*big.Int
		SqrtUpperTickPrices []*big.Int
		ActiveTick          int32
		FeeAIn              *big.Int
		FeeBIn              *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Ticks = *abi.ConvertType(out[0], new([]int32)).(*[]int32)
	outstruct.TickStates = *abi.ConvertType(out[1], new([]IMaverickV2PoolLensTickState)).(*[]IMaverickV2PoolLensTickState)
	outstruct.Liquidities = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)
	outstruct.SqrtLowerTickPrices = *abi.ConvertType(out[3], new([]*big.Int)).(*[]*big.Int)
	outstruct.SqrtUpperTickPrices = *abi.ConvertType(out[4], new([]*big.Int)).(*[]*big.Int)
	outstruct.ActiveTick = *abi.ConvertType(out[5], new(int32)).(*int32)
	outstruct.FeeAIn = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	outstruct.FeeBIn = *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTicksAroundActiveWLiquidity is a free data retrieval call binding the contract method 0xd00bbce4.
//
// Solidity: function getTicksAroundActiveWLiquidity(address pool, int32 tickRadius) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates, uint256[] liquidities, uint256[] sqrtLowerTickPrices, uint256[] sqrtUpperTickPrices, int32 activeTick, uint256 feeAIn, uint256 feeBIn)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetTicksAroundActiveWLiquidity(pool common.Address, tickRadius int32) (struct {
	Ticks               []int32
	TickStates          []IMaverickV2PoolLensTickState
	Liquidities         []*big.Int
	SqrtLowerTickPrices []*big.Int
	SqrtUpperTickPrices []*big.Int
	ActiveTick          int32
	FeeAIn              *big.Int
	FeeBIn              *big.Int
}, error) {
	return _MaverickV2PoolLens.Contract.GetTicksAroundActiveWLiquidity(&_MaverickV2PoolLens.CallOpts, pool, tickRadius)
}

// GetTicksAroundActiveWLiquidity is a free data retrieval call binding the contract method 0xd00bbce4.
//
// Solidity: function getTicksAroundActiveWLiquidity(address pool, int32 tickRadius) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates, uint256[] liquidities, uint256[] sqrtLowerTickPrices, uint256[] sqrtUpperTickPrices, int32 activeTick, uint256 feeAIn, uint256 feeBIn)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetTicksAroundActiveWLiquidity(pool common.Address, tickRadius int32) (struct {
	Ticks               []int32
	TickStates          []IMaverickV2PoolLensTickState
	Liquidities         []*big.Int
	SqrtLowerTickPrices []*big.Int
	SqrtUpperTickPrices []*big.Int
	ActiveTick          int32
	FeeAIn              *big.Int
	FeeBIn              *big.Int
}, error) {
	return _MaverickV2PoolLens.Contract.GetTicksAroundActiveWLiquidity(&_MaverickV2PoolLens.CallOpts, pool, tickRadius)
}

// GetTicksWLiqudity is a free data retrieval call binding the contract method 0x8dff85fe.
//
// Solidity: function getTicksWLiqudity(address pool, int32 tickStart, int32 tickEnd) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates, uint256[] liquidities, uint256[] sqrtLowerTickPrices, uint256[] sqrtUpperTickPrices)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) GetTicksWLiqudity(opts *bind.CallOpts, pool common.Address, tickStart int32, tickEnd int32) (struct {
	Ticks               []int32
	TickStates          []IMaverickV2PoolLensTickState
	Liquidities         []*big.Int
	SqrtLowerTickPrices []*big.Int
	SqrtUpperTickPrices []*big.Int
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "getTicksWLiqudity", pool, tickStart, tickEnd)

	outstruct := new(struct {
		Ticks               []int32
		TickStates          []IMaverickV2PoolLensTickState
		Liquidities         []*big.Int
		SqrtLowerTickPrices []*big.Int
		SqrtUpperTickPrices []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Ticks = *abi.ConvertType(out[0], new([]int32)).(*[]int32)
	outstruct.TickStates = *abi.ConvertType(out[1], new([]IMaverickV2PoolLensTickState)).(*[]IMaverickV2PoolLensTickState)
	outstruct.Liquidities = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)
	outstruct.SqrtLowerTickPrices = *abi.ConvertType(out[3], new([]*big.Int)).(*[]*big.Int)
	outstruct.SqrtUpperTickPrices = *abi.ConvertType(out[4], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetTicksWLiqudity is a free data retrieval call binding the contract method 0x8dff85fe.
//
// Solidity: function getTicksWLiqudity(address pool, int32 tickStart, int32 tickEnd) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates, uint256[] liquidities, uint256[] sqrtLowerTickPrices, uint256[] sqrtUpperTickPrices)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) GetTicksWLiqudity(pool common.Address, tickStart int32, tickEnd int32) (struct {
	Ticks               []int32
	TickStates          []IMaverickV2PoolLensTickState
	Liquidities         []*big.Int
	SqrtLowerTickPrices []*big.Int
	SqrtUpperTickPrices []*big.Int
}, error) {
	return _MaverickV2PoolLens.Contract.GetTicksWLiqudity(&_MaverickV2PoolLens.CallOpts, pool, tickStart, tickEnd)
}

// GetTicksWLiqudity is a free data retrieval call binding the contract method 0x8dff85fe.
//
// Solidity: function getTicksWLiqudity(address pool, int32 tickStart, int32 tickEnd) view returns(int32[] ticks, (uint128,uint128,uint128,uint32[4])[] tickStates, uint256[] liquidities, uint256[] sqrtLowerTickPrices, uint256[] sqrtUpperTickPrices)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) GetTicksWLiqudity(pool common.Address, tickStart int32, tickEnd int32) (struct {
	Ticks               []int32
	TickStates          []IMaverickV2PoolLensTickState
	Liquidities         []*big.Int
	SqrtLowerTickPrices []*big.Int
	SqrtUpperTickPrices []*big.Int
}, error) {
	return _MaverickV2PoolLens.Contract.GetTicksWLiqudity(&_MaverickV2PoolLens.CallOpts, pool, tickStart, tickEnd)
}

// TokenScales is a free data retrieval call binding the contract method 0xfbc0020e.
//
// Solidity: function tokenScales(address pool) view returns(uint256 tokenAScale, uint256 tokenBScale)
func (_MaverickV2PoolLens *MaverickV2PoolLensCaller) TokenScales(opts *bind.CallOpts, pool common.Address) (struct {
	TokenAScale *big.Int
	TokenBScale *big.Int
}, error) {
	var out []interface{}
	err := _MaverickV2PoolLens.contract.Call(opts, &out, "tokenScales", pool)

	outstruct := new(struct {
		TokenAScale *big.Int
		TokenBScale *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TokenAScale = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.TokenBScale = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// TokenScales is a free data retrieval call binding the contract method 0xfbc0020e.
//
// Solidity: function tokenScales(address pool) view returns(uint256 tokenAScale, uint256 tokenBScale)
func (_MaverickV2PoolLens *MaverickV2PoolLensSession) TokenScales(pool common.Address) (struct {
	TokenAScale *big.Int
	TokenBScale *big.Int
}, error) {
	return _MaverickV2PoolLens.Contract.TokenScales(&_MaverickV2PoolLens.CallOpts, pool)
}

// TokenScales is a free data retrieval call binding the contract method 0xfbc0020e.
//
// Solidity: function tokenScales(address pool) view returns(uint256 tokenAScale, uint256 tokenBScale)
func (_MaverickV2PoolLens *MaverickV2PoolLensCallerSession) TokenScales(pool common.Address) (struct {
	TokenAScale *big.Int
	TokenBScale *big.Int
}, error) {
	return _MaverickV2PoolLens.Contract.TokenScales(&_MaverickV2PoolLens.CallOpts, pool)
}
