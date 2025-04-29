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

// CLPositionInfo is an auto generated low-level Go binding around an user-defined struct.
type CLPositionInfo struct {
	Liquidity                *big.Int
	FeeGrowthInside0LastX128 *big.Int
	FeeGrowthInside1LastX128 *big.Int
}

// ClPoolKey is an auto generated low-level Go binding around an user-defined struct.
type ClPoolKey struct {
	Currency0   common.Address
	Currency1   common.Address
	Hooks       common.Address
	PoolManager common.Address
	Fee         *big.Int
	Parameters  [32]byte
}

// ICLPoolManagerModifyLiquidityParams is an auto generated low-level Go binding around an user-defined struct.
type ICLPoolManagerModifyLiquidityParams struct {
	TickLower      *big.Int
	TickUpper      *big.Int
	LiquidityDelta *big.Int
	Salt           [32]byte
}

// ICLPoolManagerSwapParams is an auto generated low-level Go binding around an user-defined struct.
type ICLPoolManagerSwapParams struct {
	ZeroForOne        bool
	AmountSpecified   *big.Int
	SqrtPriceLimitX96 *big.Int
}

// TickInfo is an auto generated low-level Go binding around an user-defined struct.
type TickInfo struct {
	LiquidityGross        *big.Int
	LiquidityNet          *big.Int
	FeeGrowthOutside0X128 *big.Int
	FeeGrowthOutside1X128 *big.Int
}

// PancakeV4ClPoolManagerMetaData contains all meta data concerning the PancakeV4ClPoolManager contract.
var PancakeV4ClPoolManagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVault\",\"name\":\"_vault\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"CannotUpdateEmptyPosition\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"currency1\",\"type\":\"address\"}],\"name\":\"CurrenciesInitializedOutOfOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"HookConfigValidationError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"HookDeltaExceedsSwapAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"HookPermissionsValidationError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCaller\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidFeeForExactOut\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidHookResponse\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceCurrentX96\",\"type\":\"uint160\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceLimitX96\",\"type\":\"uint160\"}],\"name\":\"InvalidSqrtPriceLimit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"}],\"name\":\"InvalidSqrtRatio\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"InvalidTick\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"LPFeeTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoLiquidityToReceiveFees\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolAlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolManagerMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolNotInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProtocolFeeCannotBeFetched\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"ProtocolFeeTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SwapAmountCannotBeZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"TickLiquidityOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"}],\"name\":\"TickLowerOutOfBounds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"}],\"name\":\"TickSpacingTooLarge\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"}],\"name\":\"TickSpacingTooSmall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"}],\"name\":\"TickUpperOutOfBounds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"}],\"name\":\"TicksMisordered\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnauthorizedDynamicLPFeeUpdate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnusedBitsNonZero\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"Donate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"dynamicLPFee\",\"type\":\"uint24\"}],\"name\":\"DynamicLPFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"Initialize\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"name\":\"ModifyLiquidity\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"protocolFeeController\",\"type\":\"address\"}],\"name\":\"ProtocolFeeControllerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"protocolFee\",\"type\":\"uint24\"}],\"name\":\"ProtocolFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"amount0\",\"type\":\"int128\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"amount1\",\"type\":\"int128\"},{\"indexed\":false,\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"protocolFee\",\"type\":\"uint16\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"collectProtocolFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountCollected\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structClPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"donate\",\"outputs\":[{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"slot\",\"type\":\"bytes32\"}],\"name\":\"extsload\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"slots\",\"type\":\"bytes32[]\"}],\"name\":\"extsload\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"getFeeGrowthGlobals\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"feeGrowthGlobal0x128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthGlobal1x128\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"name\":\"getLiquidity\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"getLiquidity\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"int16\",\"name\":\"word\",\"type\":\"int16\"}],\"name\":\"getPoolBitmapInfo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"tickBitmap\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"getPoolTickInfo\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidityGross\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidityNet\",\"type\":\"int128\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthOutside0X128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthOutside1X128\",\"type\":\"uint256\"}],\"internalType\":\"structTick.Info\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"name\":\"getPosition\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInside0LastX128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"feeGrowthInside1LastX128\",\"type\":\"uint256\"}],\"internalType\":\"structCLPosition.Info\",\"name\":\"position\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"getSlot0\",\"outputs\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"},{\"internalType\":\"uint24\",\"name\":\"protocolFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"lpFee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structClPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"}],\"name\":\"initialize\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structClPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structICLPoolManager.ModifyLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"modifyLiquidity\",\"outputs\":[{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"},{\"internalType\":\"BalanceDelta\",\"name\":\"feeDelta\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"res\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"poolIdToPoolKey\",\"outputs\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFeeController\",\"outputs\":[{\"internalType\":\"contractIProtocolFeeController\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"}],\"name\":\"protocolFeesAccrued\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structClPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint24\",\"name\":\"newProtocolFee\",\"type\":\"uint24\"}],\"name\":\"setProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIProtocolFeeController\",\"name\":\"controller\",\"type\":\"address\"}],\"name\":\"setProtocolFeeController\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structClPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"amountSpecified\",\"type\":\"int256\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceLimitX96\",\"type\":\"uint160\"}],\"internalType\":\"structICLPoolManager.SwapParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structClPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint24\",\"name\":\"newDynamicLPFee\",\"type\":\"uint24\"}],\"name\":\"updateDynamicLPFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// PancakeV4ClPoolManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use PancakeV4ClPoolManagerMetaData.ABI instead.
var PancakeV4ClPoolManagerABI = PancakeV4ClPoolManagerMetaData.ABI

// PancakeV4ClPoolManager is an auto generated Go binding around an Ethereum contract.
type PancakeV4ClPoolManager struct {
	PancakeV4ClPoolManagerCaller     // Read-only binding to the contract
	PancakeV4ClPoolManagerTransactor // Write-only binding to the contract
	PancakeV4ClPoolManagerFilterer   // Log filterer for contract events
}

// PancakeV4ClPoolManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type PancakeV4ClPoolManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV4ClPoolManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PancakeV4ClPoolManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV4ClPoolManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PancakeV4ClPoolManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV4ClPoolManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PancakeV4ClPoolManagerSession struct {
	Contract     *PancakeV4ClPoolManager // Generic contract binding to set the session for
	CallOpts     bind.CallOpts           // Call options to use throughout this session
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// PancakeV4ClPoolManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PancakeV4ClPoolManagerCallerSession struct {
	Contract *PancakeV4ClPoolManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                 // Call options to use throughout this session
}

// PancakeV4ClPoolManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PancakeV4ClPoolManagerTransactorSession struct {
	Contract     *PancakeV4ClPoolManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                 // Transaction auth options to use throughout this session
}

// PancakeV4ClPoolManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type PancakeV4ClPoolManagerRaw struct {
	Contract *PancakeV4ClPoolManager // Generic contract binding to access the raw methods on
}

// PancakeV4ClPoolManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PancakeV4ClPoolManagerCallerRaw struct {
	Contract *PancakeV4ClPoolManagerCaller // Generic read-only contract binding to access the raw methods on
}

// PancakeV4ClPoolManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PancakeV4ClPoolManagerTransactorRaw struct {
	Contract *PancakeV4ClPoolManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPancakeV4ClPoolManager creates a new instance of PancakeV4ClPoolManager, bound to a specific deployed contract.
func NewPancakeV4ClPoolManager(address common.Address, backend bind.ContractBackend) (*PancakeV4ClPoolManager, error) {
	contract, err := bindPancakeV4ClPoolManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManager{PancakeV4ClPoolManagerCaller: PancakeV4ClPoolManagerCaller{contract: contract}, PancakeV4ClPoolManagerTransactor: PancakeV4ClPoolManagerTransactor{contract: contract}, PancakeV4ClPoolManagerFilterer: PancakeV4ClPoolManagerFilterer{contract: contract}}, nil
}

// NewPancakeV4ClPoolManagerCaller creates a new read-only instance of PancakeV4ClPoolManager, bound to a specific deployed contract.
func NewPancakeV4ClPoolManagerCaller(address common.Address, caller bind.ContractCaller) (*PancakeV4ClPoolManagerCaller, error) {
	contract, err := bindPancakeV4ClPoolManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerCaller{contract: contract}, nil
}

// NewPancakeV4ClPoolManagerTransactor creates a new write-only instance of PancakeV4ClPoolManager, bound to a specific deployed contract.
func NewPancakeV4ClPoolManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*PancakeV4ClPoolManagerTransactor, error) {
	contract, err := bindPancakeV4ClPoolManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerTransactor{contract: contract}, nil
}

// NewPancakeV4ClPoolManagerFilterer creates a new log filterer instance of PancakeV4ClPoolManager, bound to a specific deployed contract.
func NewPancakeV4ClPoolManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*PancakeV4ClPoolManagerFilterer, error) {
	contract, err := bindPancakeV4ClPoolManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerFilterer{contract: contract}, nil
}

// bindPancakeV4ClPoolManager binds a generic wrapper to an already deployed contract.
func bindPancakeV4ClPoolManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PancakeV4ClPoolManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PancakeV4ClPoolManager.Contract.PancakeV4ClPoolManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.PancakeV4ClPoolManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.PancakeV4ClPoolManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PancakeV4ClPoolManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.contract.Transact(opts, method, params...)
}

// Extsload is a free data retrieval call binding the contract method 0x1e2eaeaf.
//
// Solidity: function extsload(bytes32 slot) view returns(bytes32)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) Extsload(opts *bind.CallOpts, slot [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "extsload", slot)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Extsload is a free data retrieval call binding the contract method 0x1e2eaeaf.
//
// Solidity: function extsload(bytes32 slot) view returns(bytes32)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Extsload(slot [32]byte) ([32]byte, error) {
	return _PancakeV4ClPoolManager.Contract.Extsload(&_PancakeV4ClPoolManager.CallOpts, slot)
}

// Extsload is a free data retrieval call binding the contract method 0x1e2eaeaf.
//
// Solidity: function extsload(bytes32 slot) view returns(bytes32)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) Extsload(slot [32]byte) ([32]byte, error) {
	return _PancakeV4ClPoolManager.Contract.Extsload(&_PancakeV4ClPoolManager.CallOpts, slot)
}

// Extsload0 is a free data retrieval call binding the contract method 0xdbd035ff.
//
// Solidity: function extsload(bytes32[] slots) view returns(bytes32[])
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) Extsload0(opts *bind.CallOpts, slots [][32]byte) ([][32]byte, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "extsload0", slots)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// Extsload0 is a free data retrieval call binding the contract method 0xdbd035ff.
//
// Solidity: function extsload(bytes32[] slots) view returns(bytes32[])
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Extsload0(slots [][32]byte) ([][32]byte, error) {
	return _PancakeV4ClPoolManager.Contract.Extsload0(&_PancakeV4ClPoolManager.CallOpts, slots)
}

// Extsload0 is a free data retrieval call binding the contract method 0xdbd035ff.
//
// Solidity: function extsload(bytes32[] slots) view returns(bytes32[])
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) Extsload0(slots [][32]byte) ([][32]byte, error) {
	return _PancakeV4ClPoolManager.Contract.Extsload0(&_PancakeV4ClPoolManager.CallOpts, slots)
}

// GetFeeGrowthGlobals is a free data retrieval call binding the contract method 0x9ec538c8.
//
// Solidity: function getFeeGrowthGlobals(bytes32 id) view returns(uint256 feeGrowthGlobal0x128, uint256 feeGrowthGlobal1x128)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) GetFeeGrowthGlobals(opts *bind.CallOpts, id [32]byte) (struct {
	FeeGrowthGlobal0x128 *big.Int
	FeeGrowthGlobal1x128 *big.Int
}, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "getFeeGrowthGlobals", id)

	outstruct := new(struct {
		FeeGrowthGlobal0x128 *big.Int
		FeeGrowthGlobal1x128 *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.FeeGrowthGlobal0x128 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.FeeGrowthGlobal1x128 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetFeeGrowthGlobals is a free data retrieval call binding the contract method 0x9ec538c8.
//
// Solidity: function getFeeGrowthGlobals(bytes32 id) view returns(uint256 feeGrowthGlobal0x128, uint256 feeGrowthGlobal1x128)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) GetFeeGrowthGlobals(id [32]byte) (struct {
	FeeGrowthGlobal0x128 *big.Int
	FeeGrowthGlobal1x128 *big.Int
}, error) {
	return _PancakeV4ClPoolManager.Contract.GetFeeGrowthGlobals(&_PancakeV4ClPoolManager.CallOpts, id)
}

// GetFeeGrowthGlobals is a free data retrieval call binding the contract method 0x9ec538c8.
//
// Solidity: function getFeeGrowthGlobals(bytes32 id) view returns(uint256 feeGrowthGlobal0x128, uint256 feeGrowthGlobal1x128)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) GetFeeGrowthGlobals(id [32]byte) (struct {
	FeeGrowthGlobal0x128 *big.Int
	FeeGrowthGlobal1x128 *big.Int
}, error) {
	return _PancakeV4ClPoolManager.Contract.GetFeeGrowthGlobals(&_PancakeV4ClPoolManager.CallOpts, id)
}

// GetLiquidity is a free data retrieval call binding the contract method 0x50b6157b.
//
// Solidity: function getLiquidity(bytes32 id, address _owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns(uint128 liquidity)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) GetLiquidity(opts *bind.CallOpts, id [32]byte, _owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "getLiquidity", id, _owner, tickLower, tickUpper, salt)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLiquidity is a free data retrieval call binding the contract method 0x50b6157b.
//
// Solidity: function getLiquidity(bytes32 id, address _owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns(uint128 liquidity)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) GetLiquidity(id [32]byte, _owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (*big.Int, error) {
	return _PancakeV4ClPoolManager.Contract.GetLiquidity(&_PancakeV4ClPoolManager.CallOpts, id, _owner, tickLower, tickUpper, salt)
}

// GetLiquidity is a free data retrieval call binding the contract method 0x50b6157b.
//
// Solidity: function getLiquidity(bytes32 id, address _owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns(uint128 liquidity)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) GetLiquidity(id [32]byte, _owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (*big.Int, error) {
	return _PancakeV4ClPoolManager.Contract.GetLiquidity(&_PancakeV4ClPoolManager.CallOpts, id, _owner, tickLower, tickUpper, salt)
}

// GetLiquidity0 is a free data retrieval call binding the contract method 0xfa6793d5.
//
// Solidity: function getLiquidity(bytes32 id) view returns(uint128 liquidity)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) GetLiquidity0(opts *bind.CallOpts, id [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "getLiquidity0", id)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLiquidity0 is a free data retrieval call binding the contract method 0xfa6793d5.
//
// Solidity: function getLiquidity(bytes32 id) view returns(uint128 liquidity)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) GetLiquidity0(id [32]byte) (*big.Int, error) {
	return _PancakeV4ClPoolManager.Contract.GetLiquidity0(&_PancakeV4ClPoolManager.CallOpts, id)
}

// GetLiquidity0 is a free data retrieval call binding the contract method 0xfa6793d5.
//
// Solidity: function getLiquidity(bytes32 id) view returns(uint128 liquidity)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) GetLiquidity0(id [32]byte) (*big.Int, error) {
	return _PancakeV4ClPoolManager.Contract.GetLiquidity0(&_PancakeV4ClPoolManager.CallOpts, id)
}

// GetPoolBitmapInfo is a free data retrieval call binding the contract method 0x7c352ef6.
//
// Solidity: function getPoolBitmapInfo(bytes32 id, int16 word) view returns(uint256 tickBitmap)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) GetPoolBitmapInfo(opts *bind.CallOpts, id [32]byte, word int16) (*big.Int, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "getPoolBitmapInfo", id, word)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPoolBitmapInfo is a free data retrieval call binding the contract method 0x7c352ef6.
//
// Solidity: function getPoolBitmapInfo(bytes32 id, int16 word) view returns(uint256 tickBitmap)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) GetPoolBitmapInfo(id [32]byte, word int16) (*big.Int, error) {
	return _PancakeV4ClPoolManager.Contract.GetPoolBitmapInfo(&_PancakeV4ClPoolManager.CallOpts, id, word)
}

// GetPoolBitmapInfo is a free data retrieval call binding the contract method 0x7c352ef6.
//
// Solidity: function getPoolBitmapInfo(bytes32 id, int16 word) view returns(uint256 tickBitmap)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) GetPoolBitmapInfo(id [32]byte, word int16) (*big.Int, error) {
	return _PancakeV4ClPoolManager.Contract.GetPoolBitmapInfo(&_PancakeV4ClPoolManager.CallOpts, id, word)
}

// GetPoolTickInfo is a free data retrieval call binding the contract method 0x5aa208a4.
//
// Solidity: function getPoolTickInfo(bytes32 id, int24 tick) view returns((uint128,int128,uint256,uint256))
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) GetPoolTickInfo(opts *bind.CallOpts, id [32]byte, tick *big.Int) (TickInfo, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "getPoolTickInfo", id, tick)

	if err != nil {
		return *new(TickInfo), err
	}

	out0 := *abi.ConvertType(out[0], new(TickInfo)).(*TickInfo)

	return out0, err

}

// GetPoolTickInfo is a free data retrieval call binding the contract method 0x5aa208a4.
//
// Solidity: function getPoolTickInfo(bytes32 id, int24 tick) view returns((uint128,int128,uint256,uint256))
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) GetPoolTickInfo(id [32]byte, tick *big.Int) (TickInfo, error) {
	return _PancakeV4ClPoolManager.Contract.GetPoolTickInfo(&_PancakeV4ClPoolManager.CallOpts, id, tick)
}

// GetPoolTickInfo is a free data retrieval call binding the contract method 0x5aa208a4.
//
// Solidity: function getPoolTickInfo(bytes32 id, int24 tick) view returns((uint128,int128,uint256,uint256))
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) GetPoolTickInfo(id [32]byte, tick *big.Int) (TickInfo, error) {
	return _PancakeV4ClPoolManager.Contract.GetPoolTickInfo(&_PancakeV4ClPoolManager.CallOpts, id, tick)
}

// GetPosition is a free data retrieval call binding the contract method 0x7388426b.
//
// Solidity: function getPosition(bytes32 id, address owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns((uint128,uint256,uint256) position)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) GetPosition(opts *bind.CallOpts, id [32]byte, owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (CLPositionInfo, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "getPosition", id, owner, tickLower, tickUpper, salt)

	if err != nil {
		return *new(CLPositionInfo), err
	}

	out0 := *abi.ConvertType(out[0], new(CLPositionInfo)).(*CLPositionInfo)

	return out0, err

}

// GetPosition is a free data retrieval call binding the contract method 0x7388426b.
//
// Solidity: function getPosition(bytes32 id, address owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns((uint128,uint256,uint256) position)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) GetPosition(id [32]byte, owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (CLPositionInfo, error) {
	return _PancakeV4ClPoolManager.Contract.GetPosition(&_PancakeV4ClPoolManager.CallOpts, id, owner, tickLower, tickUpper, salt)
}

// GetPosition is a free data retrieval call binding the contract method 0x7388426b.
//
// Solidity: function getPosition(bytes32 id, address owner, int24 tickLower, int24 tickUpper, bytes32 salt) view returns((uint128,uint256,uint256) position)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) GetPosition(id [32]byte, owner common.Address, tickLower *big.Int, tickUpper *big.Int, salt [32]byte) (CLPositionInfo, error) {
	return _PancakeV4ClPoolManager.Contract.GetPosition(&_PancakeV4ClPoolManager.CallOpts, id, owner, tickLower, tickUpper, salt)
}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 id) view returns(uint160 sqrtPriceX96, int24 tick, uint24 protocolFee, uint24 lpFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) GetSlot0(opts *bind.CallOpts, id [32]byte) (struct {
	SqrtPriceX96 *big.Int
	Tick         *big.Int
	ProtocolFee  *big.Int
	LpFee        *big.Int
}, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "getSlot0", id)

	outstruct := new(struct {
		SqrtPriceX96 *big.Int
		Tick         *big.Int
		ProtocolFee  *big.Int
		LpFee        *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SqrtPriceX96 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Tick = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ProtocolFee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.LpFee = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 id) view returns(uint160 sqrtPriceX96, int24 tick, uint24 protocolFee, uint24 lpFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) GetSlot0(id [32]byte) (struct {
	SqrtPriceX96 *big.Int
	Tick         *big.Int
	ProtocolFee  *big.Int
	LpFee        *big.Int
}, error) {
	return _PancakeV4ClPoolManager.Contract.GetSlot0(&_PancakeV4ClPoolManager.CallOpts, id)
}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 id) view returns(uint160 sqrtPriceX96, int24 tick, uint24 protocolFee, uint24 lpFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) GetSlot0(id [32]byte) (struct {
	SqrtPriceX96 *big.Int
	Tick         *big.Int
	ProtocolFee  *big.Int
	LpFee        *big.Int
}, error) {
	return _PancakeV4ClPoolManager.Contract.GetSlot0(&_PancakeV4ClPoolManager.CallOpts, id)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Owner() (common.Address, error) {
	return _PancakeV4ClPoolManager.Contract.Owner(&_PancakeV4ClPoolManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) Owner() (common.Address, error) {
	return _PancakeV4ClPoolManager.Contract.Owner(&_PancakeV4ClPoolManager.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool res)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool res)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Paused() (bool, error) {
	return _PancakeV4ClPoolManager.Contract.Paused(&_PancakeV4ClPoolManager.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool res)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) Paused() (bool, error) {
	return _PancakeV4ClPoolManager.Contract.Paused(&_PancakeV4ClPoolManager.CallOpts)
}

// PoolIdToPoolKey is a free data retrieval call binding the contract method 0x0e2d484a.
//
// Solidity: function poolIdToPoolKey(bytes32 id) view returns(address currency0, address currency1, address hooks, address poolManager, uint24 fee, bytes32 parameters)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) PoolIdToPoolKey(opts *bind.CallOpts, id [32]byte) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Hooks       common.Address
	PoolManager common.Address
	Fee         *big.Int
	Parameters  [32]byte
}, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "poolIdToPoolKey", id)

	outstruct := new(struct {
		Currency0   common.Address
		Currency1   common.Address
		Hooks       common.Address
		PoolManager common.Address
		Fee         *big.Int
		Parameters  [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Currency0 = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Currency1 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Hooks = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.PoolManager = *abi.ConvertType(out[3], new(common.Address)).(*common.Address)
	outstruct.Fee = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.Parameters = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// PoolIdToPoolKey is a free data retrieval call binding the contract method 0x0e2d484a.
//
// Solidity: function poolIdToPoolKey(bytes32 id) view returns(address currency0, address currency1, address hooks, address poolManager, uint24 fee, bytes32 parameters)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) PoolIdToPoolKey(id [32]byte) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Hooks       common.Address
	PoolManager common.Address
	Fee         *big.Int
	Parameters  [32]byte
}, error) {
	return _PancakeV4ClPoolManager.Contract.PoolIdToPoolKey(&_PancakeV4ClPoolManager.CallOpts, id)
}

// PoolIdToPoolKey is a free data retrieval call binding the contract method 0x0e2d484a.
//
// Solidity: function poolIdToPoolKey(bytes32 id) view returns(address currency0, address currency1, address hooks, address poolManager, uint24 fee, bytes32 parameters)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) PoolIdToPoolKey(id [32]byte) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Hooks       common.Address
	PoolManager common.Address
	Fee         *big.Int
	Parameters  [32]byte
}, error) {
	return _PancakeV4ClPoolManager.Contract.PoolIdToPoolKey(&_PancakeV4ClPoolManager.CallOpts, id)
}

// ProtocolFeeController is a free data retrieval call binding the contract method 0xf02de3b2.
//
// Solidity: function protocolFeeController() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) ProtocolFeeController(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "protocolFeeController")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ProtocolFeeController is a free data retrieval call binding the contract method 0xf02de3b2.
//
// Solidity: function protocolFeeController() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) ProtocolFeeController() (common.Address, error) {
	return _PancakeV4ClPoolManager.Contract.ProtocolFeeController(&_PancakeV4ClPoolManager.CallOpts)
}

// ProtocolFeeController is a free data retrieval call binding the contract method 0xf02de3b2.
//
// Solidity: function protocolFeeController() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) ProtocolFeeController() (common.Address, error) {
	return _PancakeV4ClPoolManager.Contract.ProtocolFeeController(&_PancakeV4ClPoolManager.CallOpts)
}

// ProtocolFeesAccrued is a free data retrieval call binding the contract method 0x97e8cd4e.
//
// Solidity: function protocolFeesAccrued(address currency) view returns(uint256 amount)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) ProtocolFeesAccrued(opts *bind.CallOpts, currency common.Address) (*big.Int, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "protocolFeesAccrued", currency)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProtocolFeesAccrued is a free data retrieval call binding the contract method 0x97e8cd4e.
//
// Solidity: function protocolFeesAccrued(address currency) view returns(uint256 amount)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) ProtocolFeesAccrued(currency common.Address) (*big.Int, error) {
	return _PancakeV4ClPoolManager.Contract.ProtocolFeesAccrued(&_PancakeV4ClPoolManager.CallOpts, currency)
}

// ProtocolFeesAccrued is a free data retrieval call binding the contract method 0x97e8cd4e.
//
// Solidity: function protocolFeesAccrued(address currency) view returns(uint256 amount)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) ProtocolFeesAccrued(currency common.Address) (*big.Int, error) {
	return _PancakeV4ClPoolManager.Contract.ProtocolFeesAccrued(&_PancakeV4ClPoolManager.CallOpts, currency)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PancakeV4ClPoolManager.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Vault() (common.Address, error) {
	return _PancakeV4ClPoolManager.Contract.Vault(&_PancakeV4ClPoolManager.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerCallerSession) Vault() (common.Address, error) {
	return _PancakeV4ClPoolManager.Contract.Vault(&_PancakeV4ClPoolManager.CallOpts)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0x8161b874.
//
// Solidity: function collectProtocolFees(address recipient, address currency, uint256 amount) returns(uint256 amountCollected)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) CollectProtocolFees(opts *bind.TransactOpts, recipient common.Address, currency common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "collectProtocolFees", recipient, currency, amount)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0x8161b874.
//
// Solidity: function collectProtocolFees(address recipient, address currency, uint256 amount) returns(uint256 amountCollected)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) CollectProtocolFees(recipient common.Address, currency common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.CollectProtocolFees(&_PancakeV4ClPoolManager.TransactOpts, recipient, currency, amount)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0x8161b874.
//
// Solidity: function collectProtocolFees(address recipient, address currency, uint256 amount) returns(uint256 amountCollected)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) CollectProtocolFees(recipient common.Address, currency common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.CollectProtocolFees(&_PancakeV4ClPoolManager.TransactOpts, recipient, currency, amount)
}

// Donate is a paid mutator transaction binding the contract method 0xf15b275f.
//
// Solidity: function donate((address,address,address,address,uint24,bytes32) key, uint256 amount0, uint256 amount1, bytes hookData) returns(int256 delta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) Donate(opts *bind.TransactOpts, key ClPoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "donate", key, amount0, amount1, hookData)
}

// Donate is a paid mutator transaction binding the contract method 0xf15b275f.
//
// Solidity: function donate((address,address,address,address,uint24,bytes32) key, uint256 amount0, uint256 amount1, bytes hookData) returns(int256 delta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Donate(key ClPoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Donate(&_PancakeV4ClPoolManager.TransactOpts, key, amount0, amount1, hookData)
}

// Donate is a paid mutator transaction binding the contract method 0xf15b275f.
//
// Solidity: function donate((address,address,address,address,uint24,bytes32) key, uint256 amount0, uint256 amount1, bytes hookData) returns(int256 delta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) Donate(key ClPoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Donate(&_PancakeV4ClPoolManager.TransactOpts, key, amount0, amount1, hookData)
}

// Initialize is a paid mutator transaction binding the contract method 0x8b0c1b22.
//
// Solidity: function initialize((address,address,address,address,uint24,bytes32) key, uint160 sqrtPriceX96) returns(int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) Initialize(opts *bind.TransactOpts, key ClPoolKey, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "initialize", key, sqrtPriceX96)
}

// Initialize is a paid mutator transaction binding the contract method 0x8b0c1b22.
//
// Solidity: function initialize((address,address,address,address,uint24,bytes32) key, uint160 sqrtPriceX96) returns(int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Initialize(key ClPoolKey, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Initialize(&_PancakeV4ClPoolManager.TransactOpts, key, sqrtPriceX96)
}

// Initialize is a paid mutator transaction binding the contract method 0x8b0c1b22.
//
// Solidity: function initialize((address,address,address,address,uint24,bytes32) key, uint160 sqrtPriceX96) returns(int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) Initialize(key ClPoolKey, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Initialize(&_PancakeV4ClPoolManager.TransactOpts, key, sqrtPriceX96)
}

// ModifyLiquidity is a paid mutator transaction binding the contract method 0x9371d115.
//
// Solidity: function modifyLiquidity((address,address,address,address,uint24,bytes32) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(int256 delta, int256 feeDelta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) ModifyLiquidity(opts *bind.TransactOpts, key ClPoolKey, params ICLPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "modifyLiquidity", key, params, hookData)
}

// ModifyLiquidity is a paid mutator transaction binding the contract method 0x9371d115.
//
// Solidity: function modifyLiquidity((address,address,address,address,uint24,bytes32) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(int256 delta, int256 feeDelta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) ModifyLiquidity(key ClPoolKey, params ICLPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.ModifyLiquidity(&_PancakeV4ClPoolManager.TransactOpts, key, params, hookData)
}

// ModifyLiquidity is a paid mutator transaction binding the contract method 0x9371d115.
//
// Solidity: function modifyLiquidity((address,address,address,address,uint24,bytes32) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(int256 delta, int256 feeDelta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) ModifyLiquidity(key ClPoolKey, params ICLPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.ModifyLiquidity(&_PancakeV4ClPoolManager.TransactOpts, key, params, hookData)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Pause() (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Pause(&_PancakeV4ClPoolManager.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) Pause() (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Pause(&_PancakeV4ClPoolManager.TransactOpts)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x81a250a1.
//
// Solidity: function setProtocolFee((address,address,address,address,uint24,bytes32) key, uint24 newProtocolFee) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) SetProtocolFee(opts *bind.TransactOpts, key ClPoolKey, newProtocolFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "setProtocolFee", key, newProtocolFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x81a250a1.
//
// Solidity: function setProtocolFee((address,address,address,address,uint24,bytes32) key, uint24 newProtocolFee) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) SetProtocolFee(key ClPoolKey, newProtocolFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.SetProtocolFee(&_PancakeV4ClPoolManager.TransactOpts, key, newProtocolFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x81a250a1.
//
// Solidity: function setProtocolFee((address,address,address,address,uint24,bytes32) key, uint24 newProtocolFee) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) SetProtocolFee(key ClPoolKey, newProtocolFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.SetProtocolFee(&_PancakeV4ClPoolManager.TransactOpts, key, newProtocolFee)
}

// SetProtocolFeeController is a paid mutator transaction binding the contract method 0x2d771389.
//
// Solidity: function setProtocolFeeController(address controller) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) SetProtocolFeeController(opts *bind.TransactOpts, controller common.Address) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "setProtocolFeeController", controller)
}

// SetProtocolFeeController is a paid mutator transaction binding the contract method 0x2d771389.
//
// Solidity: function setProtocolFeeController(address controller) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) SetProtocolFeeController(controller common.Address) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.SetProtocolFeeController(&_PancakeV4ClPoolManager.TransactOpts, controller)
}

// SetProtocolFeeController is a paid mutator transaction binding the contract method 0x2d771389.
//
// Solidity: function setProtocolFeeController(address controller) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) SetProtocolFeeController(controller common.Address) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.SetProtocolFeeController(&_PancakeV4ClPoolManager.TransactOpts, controller)
}

// Swap is a paid mutator transaction binding the contract method 0xcd0cc1ce.
//
// Solidity: function swap((address,address,address,address,uint24,bytes32) key, (bool,int256,uint160) params, bytes hookData) returns(int256 delta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) Swap(opts *bind.TransactOpts, key ClPoolKey, params ICLPoolManagerSwapParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "swap", key, params, hookData)
}

// Swap is a paid mutator transaction binding the contract method 0xcd0cc1ce.
//
// Solidity: function swap((address,address,address,address,uint24,bytes32) key, (bool,int256,uint160) params, bytes hookData) returns(int256 delta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Swap(key ClPoolKey, params ICLPoolManagerSwapParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Swap(&_PancakeV4ClPoolManager.TransactOpts, key, params, hookData)
}

// Swap is a paid mutator transaction binding the contract method 0xcd0cc1ce.
//
// Solidity: function swap((address,address,address,address,uint24,bytes32) key, (bool,int256,uint160) params, bytes hookData) returns(int256 delta)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) Swap(key ClPoolKey, params ICLPoolManagerSwapParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Swap(&_PancakeV4ClPoolManager.TransactOpts, key, params, hookData)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.TransferOwnership(&_PancakeV4ClPoolManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.TransferOwnership(&_PancakeV4ClPoolManager.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) Unpause() (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Unpause(&_PancakeV4ClPoolManager.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) Unpause() (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.Unpause(&_PancakeV4ClPoolManager.TransactOpts)
}

// UpdateDynamicLPFee is a paid mutator transaction binding the contract method 0xad4cc2d3.
//
// Solidity: function updateDynamicLPFee((address,address,address,address,uint24,bytes32) key, uint24 newDynamicLPFee) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactor) UpdateDynamicLPFee(opts *bind.TransactOpts, key ClPoolKey, newDynamicLPFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.contract.Transact(opts, "updateDynamicLPFee", key, newDynamicLPFee)
}

// UpdateDynamicLPFee is a paid mutator transaction binding the contract method 0xad4cc2d3.
//
// Solidity: function updateDynamicLPFee((address,address,address,address,uint24,bytes32) key, uint24 newDynamicLPFee) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerSession) UpdateDynamicLPFee(key ClPoolKey, newDynamicLPFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.UpdateDynamicLPFee(&_PancakeV4ClPoolManager.TransactOpts, key, newDynamicLPFee)
}

// UpdateDynamicLPFee is a paid mutator transaction binding the contract method 0xad4cc2d3.
//
// Solidity: function updateDynamicLPFee((address,address,address,address,uint24,bytes32) key, uint24 newDynamicLPFee) returns()
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerTransactorSession) UpdateDynamicLPFee(key ClPoolKey, newDynamicLPFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4ClPoolManager.Contract.UpdateDynamicLPFee(&_PancakeV4ClPoolManager.TransactOpts, key, newDynamicLPFee)
}

// PancakeV4ClPoolManagerDonateIterator is returned from FilterDonate and is used to iterate over the raw logs and unpacked data for Donate events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerDonateIterator struct {
	Event *PancakeV4ClPoolManagerDonate // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerDonateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerDonate)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerDonate)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerDonateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerDonateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerDonate represents a Donate event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerDonate struct {
	Id      [32]byte
	Sender  common.Address
	Amount0 *big.Int
	Amount1 *big.Int
	Tick    *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterDonate is a free log retrieval operation binding the contract event 0xbe708911656ae186ac3fc26a794e5f1319609ce340a14c63524f985fee4bc841.
//
// Solidity: event Donate(bytes32 indexed id, address indexed sender, uint256 amount0, uint256 amount1, int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterDonate(opts *bind.FilterOpts, id [][32]byte, sender []common.Address) (*PancakeV4ClPoolManagerDonateIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "Donate", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerDonateIterator{contract: _PancakeV4ClPoolManager.contract, event: "Donate", logs: logs, sub: sub}, nil
}

// WatchDonate is a free log subscription operation binding the contract event 0xbe708911656ae186ac3fc26a794e5f1319609ce340a14c63524f985fee4bc841.
//
// Solidity: event Donate(bytes32 indexed id, address indexed sender, uint256 amount0, uint256 amount1, int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchDonate(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerDonate, id [][32]byte, sender []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "Donate", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerDonate)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Donate", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDonate is a log parse operation binding the contract event 0xbe708911656ae186ac3fc26a794e5f1319609ce340a14c63524f985fee4bc841.
//
// Solidity: event Donate(bytes32 indexed id, address indexed sender, uint256 amount0, uint256 amount1, int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseDonate(log types.Log) (*PancakeV4ClPoolManagerDonate, error) {
	event := new(PancakeV4ClPoolManagerDonate)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Donate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerDynamicLPFeeUpdatedIterator is returned from FilterDynamicLPFeeUpdated and is used to iterate over the raw logs and unpacked data for DynamicLPFeeUpdated events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerDynamicLPFeeUpdatedIterator struct {
	Event *PancakeV4ClPoolManagerDynamicLPFeeUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerDynamicLPFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerDynamicLPFeeUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerDynamicLPFeeUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerDynamicLPFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerDynamicLPFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerDynamicLPFeeUpdated represents a DynamicLPFeeUpdated event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerDynamicLPFeeUpdated struct {
	Id           [32]byte
	DynamicLPFee *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterDynamicLPFeeUpdated is a free log retrieval operation binding the contract event 0x14b2b80e0d62303dc85494859f35a84579160aafbd650180ddf526b1ab547bd6.
//
// Solidity: event DynamicLPFeeUpdated(bytes32 indexed id, uint24 dynamicLPFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterDynamicLPFeeUpdated(opts *bind.FilterOpts, id [][32]byte) (*PancakeV4ClPoolManagerDynamicLPFeeUpdatedIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "DynamicLPFeeUpdated", idRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerDynamicLPFeeUpdatedIterator{contract: _PancakeV4ClPoolManager.contract, event: "DynamicLPFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchDynamicLPFeeUpdated is a free log subscription operation binding the contract event 0x14b2b80e0d62303dc85494859f35a84579160aafbd650180ddf526b1ab547bd6.
//
// Solidity: event DynamicLPFeeUpdated(bytes32 indexed id, uint24 dynamicLPFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchDynamicLPFeeUpdated(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerDynamicLPFeeUpdated, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "DynamicLPFeeUpdated", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerDynamicLPFeeUpdated)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "DynamicLPFeeUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDynamicLPFeeUpdated is a log parse operation binding the contract event 0x14b2b80e0d62303dc85494859f35a84579160aafbd650180ddf526b1ab547bd6.
//
// Solidity: event DynamicLPFeeUpdated(bytes32 indexed id, uint24 dynamicLPFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseDynamicLPFeeUpdated(log types.Log) (*PancakeV4ClPoolManagerDynamicLPFeeUpdated, error) {
	event := new(PancakeV4ClPoolManagerDynamicLPFeeUpdated)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "DynamicLPFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerInitializeIterator is returned from FilterInitialize and is used to iterate over the raw logs and unpacked data for Initialize events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerInitializeIterator struct {
	Event *PancakeV4ClPoolManagerInitialize // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerInitializeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerInitialize)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerInitialize)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerInitializeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerInitializeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerInitialize represents a Initialize event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerInitialize struct {
	Id           [32]byte
	Currency0    common.Address
	Currency1    common.Address
	Hooks        common.Address
	Fee          *big.Int
	Parameters   [32]byte
	SqrtPriceX96 *big.Int
	Tick         *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterInitialize is a free log retrieval operation binding the contract event 0x426cc62fe6a33a40ba2788c2c87a9c34ee4582b95bc9fa5a7bb7ae70b750b99c.
//
// Solidity: event Initialize(bytes32 indexed id, address indexed currency0, address indexed currency1, address hooks, uint24 fee, bytes32 parameters, uint160 sqrtPriceX96, int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterInitialize(opts *bind.FilterOpts, id [][32]byte, currency0 []common.Address, currency1 []common.Address) (*PancakeV4ClPoolManagerInitializeIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var currency0Rule []interface{}
	for _, currency0Item := range currency0 {
		currency0Rule = append(currency0Rule, currency0Item)
	}
	var currency1Rule []interface{}
	for _, currency1Item := range currency1 {
		currency1Rule = append(currency1Rule, currency1Item)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "Initialize", idRule, currency0Rule, currency1Rule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerInitializeIterator{contract: _PancakeV4ClPoolManager.contract, event: "Initialize", logs: logs, sub: sub}, nil
}

// WatchInitialize is a free log subscription operation binding the contract event 0x426cc62fe6a33a40ba2788c2c87a9c34ee4582b95bc9fa5a7bb7ae70b750b99c.
//
// Solidity: event Initialize(bytes32 indexed id, address indexed currency0, address indexed currency1, address hooks, uint24 fee, bytes32 parameters, uint160 sqrtPriceX96, int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchInitialize(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerInitialize, id [][32]byte, currency0 []common.Address, currency1 []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var currency0Rule []interface{}
	for _, currency0Item := range currency0 {
		currency0Rule = append(currency0Rule, currency0Item)
	}
	var currency1Rule []interface{}
	for _, currency1Item := range currency1 {
		currency1Rule = append(currency1Rule, currency1Item)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "Initialize", idRule, currency0Rule, currency1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerInitialize)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Initialize", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialize is a log parse operation binding the contract event 0x426cc62fe6a33a40ba2788c2c87a9c34ee4582b95bc9fa5a7bb7ae70b750b99c.
//
// Solidity: event Initialize(bytes32 indexed id, address indexed currency0, address indexed currency1, address hooks, uint24 fee, bytes32 parameters, uint160 sqrtPriceX96, int24 tick)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseInitialize(log types.Log) (*PancakeV4ClPoolManagerInitialize, error) {
	event := new(PancakeV4ClPoolManagerInitialize)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Initialize", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerModifyLiquidityIterator is returned from FilterModifyLiquidity and is used to iterate over the raw logs and unpacked data for ModifyLiquidity events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerModifyLiquidityIterator struct {
	Event *PancakeV4ClPoolManagerModifyLiquidity // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerModifyLiquidityIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerModifyLiquidity)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerModifyLiquidity)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerModifyLiquidityIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerModifyLiquidityIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerModifyLiquidity represents a ModifyLiquidity event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerModifyLiquidity struct {
	Id             [32]byte
	Sender         common.Address
	TickLower      *big.Int
	TickUpper      *big.Int
	LiquidityDelta *big.Int
	Salt           [32]byte
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterModifyLiquidity is a free log retrieval operation binding the contract event 0xf208f4912782fd25c7f114ca3723a2d5dd6f3bcc3ac8db5af63baa85f711d5ec.
//
// Solidity: event ModifyLiquidity(bytes32 indexed id, address indexed sender, int24 tickLower, int24 tickUpper, int256 liquidityDelta, bytes32 salt)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterModifyLiquidity(opts *bind.FilterOpts, id [][32]byte, sender []common.Address) (*PancakeV4ClPoolManagerModifyLiquidityIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "ModifyLiquidity", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerModifyLiquidityIterator{contract: _PancakeV4ClPoolManager.contract, event: "ModifyLiquidity", logs: logs, sub: sub}, nil
}

// WatchModifyLiquidity is a free log subscription operation binding the contract event 0xf208f4912782fd25c7f114ca3723a2d5dd6f3bcc3ac8db5af63baa85f711d5ec.
//
// Solidity: event ModifyLiquidity(bytes32 indexed id, address indexed sender, int24 tickLower, int24 tickUpper, int256 liquidityDelta, bytes32 salt)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchModifyLiquidity(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerModifyLiquidity, id [][32]byte, sender []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "ModifyLiquidity", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerModifyLiquidity)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "ModifyLiquidity", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseModifyLiquidity is a log parse operation binding the contract event 0xf208f4912782fd25c7f114ca3723a2d5dd6f3bcc3ac8db5af63baa85f711d5ec.
//
// Solidity: event ModifyLiquidity(bytes32 indexed id, address indexed sender, int24 tickLower, int24 tickUpper, int256 liquidityDelta, bytes32 salt)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseModifyLiquidity(log types.Log) (*PancakeV4ClPoolManagerModifyLiquidity, error) {
	event := new(PancakeV4ClPoolManagerModifyLiquidity)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "ModifyLiquidity", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerOwnershipTransferredIterator struct {
	Event *PancakeV4ClPoolManagerOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerOwnershipTransferred represents a OwnershipTransferred event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PancakeV4ClPoolManagerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerOwnershipTransferredIterator{contract: _PancakeV4ClPoolManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerOwnershipTransferred)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseOwnershipTransferred(log types.Log) (*PancakeV4ClPoolManagerOwnershipTransferred, error) {
	event := new(PancakeV4ClPoolManagerOwnershipTransferred)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerPausedIterator struct {
	Event *PancakeV4ClPoolManagerPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerPaused represents a Paused event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterPaused(opts *bind.FilterOpts) (*PancakeV4ClPoolManagerPausedIterator, error) {

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerPausedIterator{contract: _PancakeV4ClPoolManager.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerPaused) (event.Subscription, error) {

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerPaused)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Paused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParsePaused(log types.Log) (*PancakeV4ClPoolManagerPaused, error) {
	event := new(PancakeV4ClPoolManagerPaused)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerProtocolFeeControllerUpdatedIterator is returned from FilterProtocolFeeControllerUpdated and is used to iterate over the raw logs and unpacked data for ProtocolFeeControllerUpdated events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerProtocolFeeControllerUpdatedIterator struct {
	Event *PancakeV4ClPoolManagerProtocolFeeControllerUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerProtocolFeeControllerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerProtocolFeeControllerUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerProtocolFeeControllerUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerProtocolFeeControllerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerProtocolFeeControllerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerProtocolFeeControllerUpdated represents a ProtocolFeeControllerUpdated event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerProtocolFeeControllerUpdated struct {
	ProtocolFeeController common.Address
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeControllerUpdated is a free log retrieval operation binding the contract event 0xb4bd8ef53df690b9943d3318996006dbb82a25f54719d8c8035b516a2a5b8acc.
//
// Solidity: event ProtocolFeeControllerUpdated(address indexed protocolFeeController)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterProtocolFeeControllerUpdated(opts *bind.FilterOpts, protocolFeeController []common.Address) (*PancakeV4ClPoolManagerProtocolFeeControllerUpdatedIterator, error) {

	var protocolFeeControllerRule []interface{}
	for _, protocolFeeControllerItem := range protocolFeeController {
		protocolFeeControllerRule = append(protocolFeeControllerRule, protocolFeeControllerItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "ProtocolFeeControllerUpdated", protocolFeeControllerRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerProtocolFeeControllerUpdatedIterator{contract: _PancakeV4ClPoolManager.contract, event: "ProtocolFeeControllerUpdated", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeControllerUpdated is a free log subscription operation binding the contract event 0xb4bd8ef53df690b9943d3318996006dbb82a25f54719d8c8035b516a2a5b8acc.
//
// Solidity: event ProtocolFeeControllerUpdated(address indexed protocolFeeController)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchProtocolFeeControllerUpdated(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerProtocolFeeControllerUpdated, protocolFeeController []common.Address) (event.Subscription, error) {

	var protocolFeeControllerRule []interface{}
	for _, protocolFeeControllerItem := range protocolFeeController {
		protocolFeeControllerRule = append(protocolFeeControllerRule, protocolFeeControllerItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "ProtocolFeeControllerUpdated", protocolFeeControllerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerProtocolFeeControllerUpdated)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "ProtocolFeeControllerUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProtocolFeeControllerUpdated is a log parse operation binding the contract event 0xb4bd8ef53df690b9943d3318996006dbb82a25f54719d8c8035b516a2a5b8acc.
//
// Solidity: event ProtocolFeeControllerUpdated(address indexed protocolFeeController)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseProtocolFeeControllerUpdated(log types.Log) (*PancakeV4ClPoolManagerProtocolFeeControllerUpdated, error) {
	event := new(PancakeV4ClPoolManagerProtocolFeeControllerUpdated)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "ProtocolFeeControllerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerProtocolFeeUpdatedIterator is returned from FilterProtocolFeeUpdated and is used to iterate over the raw logs and unpacked data for ProtocolFeeUpdated events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerProtocolFeeUpdatedIterator struct {
	Event *PancakeV4ClPoolManagerProtocolFeeUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerProtocolFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerProtocolFeeUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerProtocolFeeUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerProtocolFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerProtocolFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerProtocolFeeUpdated represents a ProtocolFeeUpdated event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerProtocolFeeUpdated struct {
	Id          [32]byte
	ProtocolFee *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeUpdated is a free log retrieval operation binding the contract event 0xe9c42593e71f84403b84352cd168d693e2c9fcd1fdbcc3feb21d92b43e6696f9.
//
// Solidity: event ProtocolFeeUpdated(bytes32 indexed id, uint24 protocolFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterProtocolFeeUpdated(opts *bind.FilterOpts, id [][32]byte) (*PancakeV4ClPoolManagerProtocolFeeUpdatedIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "ProtocolFeeUpdated", idRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerProtocolFeeUpdatedIterator{contract: _PancakeV4ClPoolManager.contract, event: "ProtocolFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeUpdated is a free log subscription operation binding the contract event 0xe9c42593e71f84403b84352cd168d693e2c9fcd1fdbcc3feb21d92b43e6696f9.
//
// Solidity: event ProtocolFeeUpdated(bytes32 indexed id, uint24 protocolFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchProtocolFeeUpdated(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerProtocolFeeUpdated, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "ProtocolFeeUpdated", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerProtocolFeeUpdated)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "ProtocolFeeUpdated", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseProtocolFeeUpdated is a log parse operation binding the contract event 0xe9c42593e71f84403b84352cd168d693e2c9fcd1fdbcc3feb21d92b43e6696f9.
//
// Solidity: event ProtocolFeeUpdated(bytes32 indexed id, uint24 protocolFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseProtocolFeeUpdated(log types.Log) (*PancakeV4ClPoolManagerProtocolFeeUpdated, error) {
	event := new(PancakeV4ClPoolManagerProtocolFeeUpdated)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "ProtocolFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerSwapIterator struct {
	Event *PancakeV4ClPoolManagerSwap // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerSwap)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerSwap)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerSwap represents a Swap event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerSwap struct {
	Id           [32]byte
	Sender       common.Address
	Amount0      *big.Int
	Amount1      *big.Int
	SqrtPriceX96 *big.Int
	Liquidity    *big.Int
	Tick         *big.Int
	Fee          *big.Int
	ProtocolFee  uint16
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x04206ad2b7c0f463bff3dd4f33c5735b0f2957a351e4f79763a4fa9e775dd237.
//
// Solidity: event Swap(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint160 sqrtPriceX96, uint128 liquidity, int24 tick, uint24 fee, uint16 protocolFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterSwap(opts *bind.FilterOpts, id [][32]byte, sender []common.Address) (*PancakeV4ClPoolManagerSwapIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "Swap", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerSwapIterator{contract: _PancakeV4ClPoolManager.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x04206ad2b7c0f463bff3dd4f33c5735b0f2957a351e4f79763a4fa9e775dd237.
//
// Solidity: event Swap(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint160 sqrtPriceX96, uint128 liquidity, int24 tick, uint24 fee, uint16 protocolFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerSwap, id [][32]byte, sender []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "Swap", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerSwap)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Swap", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSwap is a log parse operation binding the contract event 0x04206ad2b7c0f463bff3dd4f33c5735b0f2957a351e4f79763a4fa9e775dd237.
//
// Solidity: event Swap(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint160 sqrtPriceX96, uint128 liquidity, int24 tick, uint24 fee, uint16 protocolFee)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseSwap(log types.Log) (*PancakeV4ClPoolManagerSwap, error) {
	event := new(PancakeV4ClPoolManagerSwap)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4ClPoolManagerUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerUnpausedIterator struct {
	Event *PancakeV4ClPoolManagerUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *PancakeV4ClPoolManagerUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4ClPoolManagerUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(PancakeV4ClPoolManagerUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *PancakeV4ClPoolManagerUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4ClPoolManagerUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4ClPoolManagerUnpaused represents a Unpaused event raised by the PancakeV4ClPoolManager contract.
type PancakeV4ClPoolManagerUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) FilterUnpaused(opts *bind.FilterOpts) (*PancakeV4ClPoolManagerUnpausedIterator, error) {

	logs, sub, err := _PancakeV4ClPoolManager.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &PancakeV4ClPoolManagerUnpausedIterator{contract: _PancakeV4ClPoolManager.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *PancakeV4ClPoolManagerUnpaused) (event.Subscription, error) {

	logs, sub, err := _PancakeV4ClPoolManager.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4ClPoolManagerUnpaused)
				if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Unpaused", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_PancakeV4ClPoolManager *PancakeV4ClPoolManagerFilterer) ParseUnpaused(log types.Log) (*PancakeV4ClPoolManagerUnpaused, error) {
	event := new(PancakeV4ClPoolManagerUnpaused)
	if err := _PancakeV4ClPoolManager.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
