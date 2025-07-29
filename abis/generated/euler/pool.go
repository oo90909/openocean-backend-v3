// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package euler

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

// HooksPermissions is an auto generated low-level Go binding around an user-defined struct.
type HooksPermissions struct {
	BeforeInitialize                bool
	AfterInitialize                 bool
	BeforeAddLiquidity              bool
	AfterAddLiquidity               bool
	BeforeRemoveLiquidity           bool
	AfterRemoveLiquidity            bool
	BeforeSwap                      bool
	AfterSwap                       bool
	BeforeDonate                    bool
	AfterDonate                     bool
	BeforeSwapReturnDelta           bool
	AfterSwapReturnDelta            bool
	AfterAddLiquidityReturnDelta    bool
	AfterRemoveLiquidityReturnDelta bool
}

// IEulerSwapInitialState is an auto generated low-level Go binding around an user-defined struct.
type IEulerSwapInitialState struct {
	CurrReserve0 *big.Int
	CurrReserve1 *big.Int
}

// IEulerSwapParams is an auto generated low-level Go binding around an user-defined struct.
type IEulerSwapParams struct {
	Vault0               common.Address
	Vault1               common.Address
	EulerAccount         common.Address
	EquilibriumReserve0  *big.Int
	EquilibriumReserve1  *big.Int
	PriceX               *big.Int
	PriceY               *big.Int
	ConcentrationX       *big.Int
	ConcentrationY       *big.Int
	Fee                  *big.Int
	ProtocolFee          *big.Int
	ProtocolFeeRecipient common.Address
}

// IPoolManagerModifyLiquidityParams is an auto generated low-level Go binding around an user-defined struct.
type IPoolManagerModifyLiquidityParams struct {
	TickLower      *big.Int
	TickUpper      *big.Int
	LiquidityDelta *big.Int
	Salt           [32]byte
}

// IPoolManagerSwapParams is an auto generated low-level Go binding around an user-defined struct.
type IPoolManagerSwapParams struct {
	ZeroForOne        bool
	AmountSpecified   *big.Int
	SqrtPriceLimitX96 *big.Int
}

// PoolKey is an auto generated low-level Go binding around an user-defined struct.
type PoolKey struct {
	Currency0   common.Address
	Currency1   common.Address
	Fee         *big.Int
	TickSpacing *big.Int
	Hooks       common.Address
}

// EulerSwapPoolMetaData contains all meta data concerning the EulerSwapPool contract.
var EulerSwapPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"evc_\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"poolManager_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadyActivated\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountTooBig\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AssetsOutOfOrderOrEqual\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BadParam\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ControllerDisabled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CurveViolation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"reason\",\"type\":\"bytes\"}],\"name\":\"DepositFailure\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EVC_InvalidAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"HookNotImplemented\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientCalldata\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Locked\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LockedHook\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotAuthorized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotPoolManager\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OperatorNotInstalled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Overflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SwapLimitExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnsupportedPair\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset1\",\"type\":\"address\"}],\"name\":\"EulerSwapActivated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint112\",\"name\":\"reserve0\",\"type\":\"uint112\"},{\"indexed\":false,\"internalType\":\"uint112\",\"name\":\"reserve1\",\"type\":\"uint112\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"EVC\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint112\",\"name\":\"currReserve0\",\"type\":\"uint112\"},{\"internalType\":\"uint112\",\"name\":\"currReserve1\",\"type\":\"uint112\"}],\"internalType\":\"structIEulerSwap.InitialState\",\"name\":\"initialState\",\"type\":\"tuple\"}],\"name\":\"activate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIPoolManager.ModifyLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"},{\"internalType\":\"BalanceDelta\",\"name\":\"feesAccrued\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"afterAddLiquidity\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"},{\"internalType\":\"BalanceDelta\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"afterDonate\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"tick\",\"type\":\"int24\"}],\"name\":\"afterInitialize\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIPoolManager.ModifyLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"},{\"internalType\":\"BalanceDelta\",\"name\":\"feesAccrued\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"afterRemoveLiquidity\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"},{\"internalType\":\"BalanceDelta\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"amountSpecified\",\"type\":\"int256\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceLimitX96\",\"type\":\"uint160\"}],\"internalType\":\"structIPoolManager.SwapParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"afterSwap\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"},{\"internalType\":\"int128\",\"name\":\"\",\"type\":\"int128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIPoolManager.ModifyLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"beforeAddLiquidity\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"beforeDonate\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceX96\",\"type\":\"uint160\"}],\"name\":\"beforeInitialize\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"int24\",\"name\":\"tickLower\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"tickUpper\",\"type\":\"int24\"},{\"internalType\":\"int256\",\"name\":\"liquidityDelta\",\"type\":\"int256\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIPoolManager.ModifyLiquidityParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"beforeRemoveLiquidity\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"zeroForOne\",\"type\":\"bool\"},{\"internalType\":\"int256\",\"name\":\"amountSpecified\",\"type\":\"int256\"},{\"internalType\":\"uint160\",\"name\":\"sqrtPriceLimitX96\",\"type\":\"uint160\"}],\"internalType\":\"structIPoolManager.SwapParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"beforeSwap\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"},{\"internalType\":\"BeforeSwapDelta\",\"name\":\"\",\"type\":\"int256\"},{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"exactIn\",\"type\":\"bool\"}],\"name\":\"computeQuote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"curve\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAssets\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"asset0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"asset1\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getHookPermissions\",\"outputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"beforeInitialize\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterInitialize\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeAddLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterAddLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeRemoveLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterRemoveLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeSwap\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterSwap\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeDonate\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterDonate\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"beforeSwapReturnDelta\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterSwapReturnDelta\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterAddLiquidityReturnDelta\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"afterRemoveLiquidityReturnDelta\",\"type\":\"bool\"}],\"internalType\":\"structHooks.Permissions\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"}],\"name\":\"getLimits\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getParams\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"vault0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"vault1\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"eulerAccount\",\"type\":\"address\"},{\"internalType\":\"uint112\",\"name\":\"equilibriumReserve0\",\"type\":\"uint112\"},{\"internalType\":\"uint112\",\"name\":\"equilibriumReserve1\",\"type\":\"uint112\"},{\"internalType\":\"uint256\",\"name\":\"priceX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"priceY\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"concentrationX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"concentrationY\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"protocolFeeRecipient\",\"type\":\"address\"}],\"internalType\":\"structIEulerSwap.Params\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"},{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"},{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolKey\",\"outputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"tickSpacing\",\"type\":\"int24\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"}],\"internalType\":\"structPoolKey\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poolManager\",\"outputs\":[{\"internalType\":\"contractIPoolManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// EulerSwapPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use EulerSwapPoolMetaData.ABI instead.
var EulerSwapPoolABI = EulerSwapPoolMetaData.ABI

// EulerSwapPool is an auto generated Go binding around an Ethereum contract.
type EulerSwapPool struct {
	EulerSwapPoolCaller     // Read-only binding to the contract
	EulerSwapPoolTransactor // Write-only binding to the contract
	EulerSwapPoolFilterer   // Log filterer for contract events
}

// EulerSwapPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type EulerSwapPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EulerSwapPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EulerSwapPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EulerSwapPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EulerSwapPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EulerSwapPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EulerSwapPoolSession struct {
	Contract     *EulerSwapPool    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// EulerSwapPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EulerSwapPoolCallerSession struct {
	Contract *EulerSwapPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// EulerSwapPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EulerSwapPoolTransactorSession struct {
	Contract     *EulerSwapPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// EulerSwapPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type EulerSwapPoolRaw struct {
	Contract *EulerSwapPool // Generic contract binding to access the raw methods on
}

// EulerSwapPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EulerSwapPoolCallerRaw struct {
	Contract *EulerSwapPoolCaller // Generic read-only contract binding to access the raw methods on
}

// EulerSwapPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EulerSwapPoolTransactorRaw struct {
	Contract *EulerSwapPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEulerSwapPool creates a new instance of EulerSwapPool, bound to a specific deployed contract.
func NewEulerSwapPool(address common.Address, backend bind.ContractBackend) (*EulerSwapPool, error) {
	contract, err := bindEulerSwapPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EulerSwapPool{EulerSwapPoolCaller: EulerSwapPoolCaller{contract: contract}, EulerSwapPoolTransactor: EulerSwapPoolTransactor{contract: contract}, EulerSwapPoolFilterer: EulerSwapPoolFilterer{contract: contract}}, nil
}

// NewEulerSwapPoolCaller creates a new read-only instance of EulerSwapPool, bound to a specific deployed contract.
func NewEulerSwapPoolCaller(address common.Address, caller bind.ContractCaller) (*EulerSwapPoolCaller, error) {
	contract, err := bindEulerSwapPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EulerSwapPoolCaller{contract: contract}, nil
}

// NewEulerSwapPoolTransactor creates a new write-only instance of EulerSwapPool, bound to a specific deployed contract.
func NewEulerSwapPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*EulerSwapPoolTransactor, error) {
	contract, err := bindEulerSwapPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EulerSwapPoolTransactor{contract: contract}, nil
}

// NewEulerSwapPoolFilterer creates a new log filterer instance of EulerSwapPool, bound to a specific deployed contract.
func NewEulerSwapPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*EulerSwapPoolFilterer, error) {
	contract, err := bindEulerSwapPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EulerSwapPoolFilterer{contract: contract}, nil
}

// bindEulerSwapPool binds a generic wrapper to an already deployed contract.
func bindEulerSwapPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EulerSwapPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EulerSwapPool *EulerSwapPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EulerSwapPool.Contract.EulerSwapPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EulerSwapPool *EulerSwapPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.EulerSwapPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EulerSwapPool *EulerSwapPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.EulerSwapPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EulerSwapPool *EulerSwapPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EulerSwapPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EulerSwapPool *EulerSwapPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EulerSwapPool *EulerSwapPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.contract.Transact(opts, method, params...)
}

// EVC is a free data retrieval call binding the contract method 0xa70354a1.
//
// Solidity: function EVC() view returns(address)
func (_EulerSwapPool *EulerSwapPoolCaller) EVC(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "EVC")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EVC is a free data retrieval call binding the contract method 0xa70354a1.
//
// Solidity: function EVC() view returns(address)
func (_EulerSwapPool *EulerSwapPoolSession) EVC() (common.Address, error) {
	return _EulerSwapPool.Contract.EVC(&_EulerSwapPool.CallOpts)
}

// EVC is a free data retrieval call binding the contract method 0xa70354a1.
//
// Solidity: function EVC() view returns(address)
func (_EulerSwapPool *EulerSwapPoolCallerSession) EVC() (common.Address, error) {
	return _EulerSwapPool.Contract.EVC(&_EulerSwapPool.CallOpts)
}

// ComputeQuote is a free data retrieval call binding the contract method 0x8e0dc28d.
//
// Solidity: function computeQuote(address tokenIn, address tokenOut, uint256 amount, bool exactIn) view returns(uint256)
func (_EulerSwapPool *EulerSwapPoolCaller) ComputeQuote(opts *bind.CallOpts, tokenIn common.Address, tokenOut common.Address, amount *big.Int, exactIn bool) (*big.Int, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "computeQuote", tokenIn, tokenOut, amount, exactIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ComputeQuote is a free data retrieval call binding the contract method 0x8e0dc28d.
//
// Solidity: function computeQuote(address tokenIn, address tokenOut, uint256 amount, bool exactIn) view returns(uint256)
func (_EulerSwapPool *EulerSwapPoolSession) ComputeQuote(tokenIn common.Address, tokenOut common.Address, amount *big.Int, exactIn bool) (*big.Int, error) {
	return _EulerSwapPool.Contract.ComputeQuote(&_EulerSwapPool.CallOpts, tokenIn, tokenOut, amount, exactIn)
}

// ComputeQuote is a free data retrieval call binding the contract method 0x8e0dc28d.
//
// Solidity: function computeQuote(address tokenIn, address tokenOut, uint256 amount, bool exactIn) view returns(uint256)
func (_EulerSwapPool *EulerSwapPoolCallerSession) ComputeQuote(tokenIn common.Address, tokenOut common.Address, amount *big.Int, exactIn bool) (*big.Int, error) {
	return _EulerSwapPool.Contract.ComputeQuote(&_EulerSwapPool.CallOpts, tokenIn, tokenOut, amount, exactIn)
}

// Curve is a free data retrieval call binding the contract method 0x7165485d.
//
// Solidity: function curve() view returns(bytes32)
func (_EulerSwapPool *EulerSwapPoolCaller) Curve(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "curve")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Curve is a free data retrieval call binding the contract method 0x7165485d.
//
// Solidity: function curve() view returns(bytes32)
func (_EulerSwapPool *EulerSwapPoolSession) Curve() ([32]byte, error) {
	return _EulerSwapPool.Contract.Curve(&_EulerSwapPool.CallOpts)
}

// Curve is a free data retrieval call binding the contract method 0x7165485d.
//
// Solidity: function curve() view returns(bytes32)
func (_EulerSwapPool *EulerSwapPoolCallerSession) Curve() ([32]byte, error) {
	return _EulerSwapPool.Contract.Curve(&_EulerSwapPool.CallOpts)
}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address asset0, address asset1)
func (_EulerSwapPool *EulerSwapPoolCaller) GetAssets(opts *bind.CallOpts) (struct {
	Asset0 common.Address
	Asset1 common.Address
}, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "getAssets")

	outstruct := new(struct {
		Asset0 common.Address
		Asset1 common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Asset0 = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Asset1 = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address asset0, address asset1)
func (_EulerSwapPool *EulerSwapPoolSession) GetAssets() (struct {
	Asset0 common.Address
	Asset1 common.Address
}, error) {
	return _EulerSwapPool.Contract.GetAssets(&_EulerSwapPool.CallOpts)
}

// GetAssets is a free data retrieval call binding the contract method 0x67e4ac2c.
//
// Solidity: function getAssets() view returns(address asset0, address asset1)
func (_EulerSwapPool *EulerSwapPoolCallerSession) GetAssets() (struct {
	Asset0 common.Address
	Asset1 common.Address
}, error) {
	return _EulerSwapPool.Contract.GetAssets(&_EulerSwapPool.CallOpts)
}

// GetHookPermissions is a free data retrieval call binding the contract method 0xc4e833ce.
//
// Solidity: function getHookPermissions() pure returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool))
func (_EulerSwapPool *EulerSwapPoolCaller) GetHookPermissions(opts *bind.CallOpts) (HooksPermissions, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "getHookPermissions")

	if err != nil {
		return *new(HooksPermissions), err
	}

	out0 := *abi.ConvertType(out[0], new(HooksPermissions)).(*HooksPermissions)

	return out0, err

}

// GetHookPermissions is a free data retrieval call binding the contract method 0xc4e833ce.
//
// Solidity: function getHookPermissions() pure returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool))
func (_EulerSwapPool *EulerSwapPoolSession) GetHookPermissions() (HooksPermissions, error) {
	return _EulerSwapPool.Contract.GetHookPermissions(&_EulerSwapPool.CallOpts)
}

// GetHookPermissions is a free data retrieval call binding the contract method 0xc4e833ce.
//
// Solidity: function getHookPermissions() pure returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,bool))
func (_EulerSwapPool *EulerSwapPoolCallerSession) GetHookPermissions() (HooksPermissions, error) {
	return _EulerSwapPool.Contract.GetHookPermissions(&_EulerSwapPool.CallOpts)
}

// GetLimits is a free data retrieval call binding the contract method 0xaaed87a3.
//
// Solidity: function getLimits(address tokenIn, address tokenOut) view returns(uint256, uint256)
func (_EulerSwapPool *EulerSwapPoolCaller) GetLimits(opts *bind.CallOpts, tokenIn common.Address, tokenOut common.Address) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "getLimits", tokenIn, tokenOut)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetLimits is a free data retrieval call binding the contract method 0xaaed87a3.
//
// Solidity: function getLimits(address tokenIn, address tokenOut) view returns(uint256, uint256)
func (_EulerSwapPool *EulerSwapPoolSession) GetLimits(tokenIn common.Address, tokenOut common.Address) (*big.Int, *big.Int, error) {
	return _EulerSwapPool.Contract.GetLimits(&_EulerSwapPool.CallOpts, tokenIn, tokenOut)
}

// GetLimits is a free data retrieval call binding the contract method 0xaaed87a3.
//
// Solidity: function getLimits(address tokenIn, address tokenOut) view returns(uint256, uint256)
func (_EulerSwapPool *EulerSwapPoolCallerSession) GetLimits(tokenIn common.Address, tokenOut common.Address) (*big.Int, *big.Int, error) {
	return _EulerSwapPool.Contract.GetLimits(&_EulerSwapPool.CallOpts, tokenIn, tokenOut)
}

// GetParams is a free data retrieval call binding the contract method 0x5e615a6b.
//
// Solidity: function getParams() pure returns((address,address,address,uint112,uint112,uint256,uint256,uint256,uint256,uint256,uint256,address))
func (_EulerSwapPool *EulerSwapPoolCaller) GetParams(opts *bind.CallOpts) (IEulerSwapParams, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "getParams")

	if err != nil {
		return *new(IEulerSwapParams), err
	}

	out0 := *abi.ConvertType(out[0], new(IEulerSwapParams)).(*IEulerSwapParams)

	return out0, err

}

// GetParams is a free data retrieval call binding the contract method 0x5e615a6b.
//
// Solidity: function getParams() pure returns((address,address,address,uint112,uint112,uint256,uint256,uint256,uint256,uint256,uint256,address))
func (_EulerSwapPool *EulerSwapPoolSession) GetParams() (IEulerSwapParams, error) {
	return _EulerSwapPool.Contract.GetParams(&_EulerSwapPool.CallOpts)
}

// GetParams is a free data retrieval call binding the contract method 0x5e615a6b.
//
// Solidity: function getParams() pure returns((address,address,address,uint112,uint112,uint256,uint256,uint256,uint256,uint256,uint256,address))
func (_EulerSwapPool *EulerSwapPoolCallerSession) GetParams() (IEulerSwapParams, error) {
	return _EulerSwapPool.Contract.GetParams(&_EulerSwapPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112, uint112, uint32)
func (_EulerSwapPool *EulerSwapPoolCaller) GetReserves(opts *bind.CallOpts) (*big.Int, *big.Int, uint32, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "getReserves")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(uint32)).(*uint32)

	return out0, out1, out2, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112, uint112, uint32)
func (_EulerSwapPool *EulerSwapPoolSession) GetReserves() (*big.Int, *big.Int, uint32, error) {
	return _EulerSwapPool.Contract.GetReserves(&_EulerSwapPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint112, uint112, uint32)
func (_EulerSwapPool *EulerSwapPoolCallerSession) GetReserves() (*big.Int, *big.Int, uint32, error) {
	return _EulerSwapPool.Contract.GetReserves(&_EulerSwapPool.CallOpts)
}

// PoolKey is a free data retrieval call binding the contract method 0x182148ef.
//
// Solidity: function poolKey() view returns((address,address,uint24,int24,address))
func (_EulerSwapPool *EulerSwapPoolCaller) PoolKey(opts *bind.CallOpts) (PoolKey, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "poolKey")

	if err != nil {
		return *new(PoolKey), err
	}

	out0 := *abi.ConvertType(out[0], new(PoolKey)).(*PoolKey)

	return out0, err

}

// PoolKey is a free data retrieval call binding the contract method 0x182148ef.
//
// Solidity: function poolKey() view returns((address,address,uint24,int24,address))
func (_EulerSwapPool *EulerSwapPoolSession) PoolKey() (PoolKey, error) {
	return _EulerSwapPool.Contract.PoolKey(&_EulerSwapPool.CallOpts)
}

// PoolKey is a free data retrieval call binding the contract method 0x182148ef.
//
// Solidity: function poolKey() view returns((address,address,uint24,int24,address))
func (_EulerSwapPool *EulerSwapPoolCallerSession) PoolKey() (PoolKey, error) {
	return _EulerSwapPool.Contract.PoolKey(&_EulerSwapPool.CallOpts)
}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_EulerSwapPool *EulerSwapPoolCaller) PoolManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _EulerSwapPool.contract.Call(opts, &out, "poolManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_EulerSwapPool *EulerSwapPoolSession) PoolManager() (common.Address, error) {
	return _EulerSwapPool.Contract.PoolManager(&_EulerSwapPool.CallOpts)
}

// PoolManager is a free data retrieval call binding the contract method 0xdc4c90d3.
//
// Solidity: function poolManager() view returns(address)
func (_EulerSwapPool *EulerSwapPoolCallerSession) PoolManager() (common.Address, error) {
	return _EulerSwapPool.Contract.PoolManager(&_EulerSwapPool.CallOpts)
}

// Activate is a paid mutator transaction binding the contract method 0x536aeb72.
//
// Solidity: function activate((uint112,uint112) initialState) returns()
func (_EulerSwapPool *EulerSwapPoolTransactor) Activate(opts *bind.TransactOpts, initialState IEulerSwapInitialState) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "activate", initialState)
}

// Activate is a paid mutator transaction binding the contract method 0x536aeb72.
//
// Solidity: function activate((uint112,uint112) initialState) returns()
func (_EulerSwapPool *EulerSwapPoolSession) Activate(initialState IEulerSwapInitialState) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.Activate(&_EulerSwapPool.TransactOpts, initialState)
}

// Activate is a paid mutator transaction binding the contract method 0x536aeb72.
//
// Solidity: function activate((uint112,uint112) initialState) returns()
func (_EulerSwapPool *EulerSwapPoolTransactorSession) Activate(initialState IEulerSwapInitialState) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.Activate(&_EulerSwapPool.TransactOpts, initialState)
}

// AfterAddLiquidity is a paid mutator transaction binding the contract method 0x9f063efc.
//
// Solidity: function afterAddLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, int256 delta, int256 feesAccrued, bytes hookData) returns(bytes4, int256)
func (_EulerSwapPool *EulerSwapPoolTransactor) AfterAddLiquidity(opts *bind.TransactOpts, sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, delta *big.Int, feesAccrued *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "afterAddLiquidity", sender, key, params, delta, feesAccrued, hookData)
}

// AfterAddLiquidity is a paid mutator transaction binding the contract method 0x9f063efc.
//
// Solidity: function afterAddLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, int256 delta, int256 feesAccrued, bytes hookData) returns(bytes4, int256)
func (_EulerSwapPool *EulerSwapPoolSession) AfterAddLiquidity(sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, delta *big.Int, feesAccrued *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterAddLiquidity(&_EulerSwapPool.TransactOpts, sender, key, params, delta, feesAccrued, hookData)
}

// AfterAddLiquidity is a paid mutator transaction binding the contract method 0x9f063efc.
//
// Solidity: function afterAddLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, int256 delta, int256 feesAccrued, bytes hookData) returns(bytes4, int256)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) AfterAddLiquidity(sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, delta *big.Int, feesAccrued *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterAddLiquidity(&_EulerSwapPool.TransactOpts, sender, key, params, delta, feesAccrued, hookData)
}

// AfterDonate is a paid mutator transaction binding the contract method 0xe1b4af69.
//
// Solidity: function afterDonate(address sender, (address,address,uint24,int24,address) key, uint256 amount0, uint256 amount1, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactor) AfterDonate(opts *bind.TransactOpts, sender common.Address, key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "afterDonate", sender, key, amount0, amount1, hookData)
}

// AfterDonate is a paid mutator transaction binding the contract method 0xe1b4af69.
//
// Solidity: function afterDonate(address sender, (address,address,uint24,int24,address) key, uint256 amount0, uint256 amount1, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolSession) AfterDonate(sender common.Address, key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterDonate(&_EulerSwapPool.TransactOpts, sender, key, amount0, amount1, hookData)
}

// AfterDonate is a paid mutator transaction binding the contract method 0xe1b4af69.
//
// Solidity: function afterDonate(address sender, (address,address,uint24,int24,address) key, uint256 amount0, uint256 amount1, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) AfterDonate(sender common.Address, key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterDonate(&_EulerSwapPool.TransactOpts, sender, key, amount0, amount1, hookData)
}

// AfterInitialize is a paid mutator transaction binding the contract method 0x6fe7e6eb.
//
// Solidity: function afterInitialize(address sender, (address,address,uint24,int24,address) key, uint160 sqrtPriceX96, int24 tick) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactor) AfterInitialize(opts *bind.TransactOpts, sender common.Address, key PoolKey, sqrtPriceX96 *big.Int, tick *big.Int) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "afterInitialize", sender, key, sqrtPriceX96, tick)
}

// AfterInitialize is a paid mutator transaction binding the contract method 0x6fe7e6eb.
//
// Solidity: function afterInitialize(address sender, (address,address,uint24,int24,address) key, uint160 sqrtPriceX96, int24 tick) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolSession) AfterInitialize(sender common.Address, key PoolKey, sqrtPriceX96 *big.Int, tick *big.Int) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterInitialize(&_EulerSwapPool.TransactOpts, sender, key, sqrtPriceX96, tick)
}

// AfterInitialize is a paid mutator transaction binding the contract method 0x6fe7e6eb.
//
// Solidity: function afterInitialize(address sender, (address,address,uint24,int24,address) key, uint160 sqrtPriceX96, int24 tick) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) AfterInitialize(sender common.Address, key PoolKey, sqrtPriceX96 *big.Int, tick *big.Int) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterInitialize(&_EulerSwapPool.TransactOpts, sender, key, sqrtPriceX96, tick)
}

// AfterRemoveLiquidity is a paid mutator transaction binding the contract method 0x6c2bbe7e.
//
// Solidity: function afterRemoveLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, int256 delta, int256 feesAccrued, bytes hookData) returns(bytes4, int256)
func (_EulerSwapPool *EulerSwapPoolTransactor) AfterRemoveLiquidity(opts *bind.TransactOpts, sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, delta *big.Int, feesAccrued *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "afterRemoveLiquidity", sender, key, params, delta, feesAccrued, hookData)
}

// AfterRemoveLiquidity is a paid mutator transaction binding the contract method 0x6c2bbe7e.
//
// Solidity: function afterRemoveLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, int256 delta, int256 feesAccrued, bytes hookData) returns(bytes4, int256)
func (_EulerSwapPool *EulerSwapPoolSession) AfterRemoveLiquidity(sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, delta *big.Int, feesAccrued *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterRemoveLiquidity(&_EulerSwapPool.TransactOpts, sender, key, params, delta, feesAccrued, hookData)
}

// AfterRemoveLiquidity is a paid mutator transaction binding the contract method 0x6c2bbe7e.
//
// Solidity: function afterRemoveLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, int256 delta, int256 feesAccrued, bytes hookData) returns(bytes4, int256)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) AfterRemoveLiquidity(sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, delta *big.Int, feesAccrued *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterRemoveLiquidity(&_EulerSwapPool.TransactOpts, sender, key, params, delta, feesAccrued, hookData)
}

// AfterSwap is a paid mutator transaction binding the contract method 0xb47b2fb1.
//
// Solidity: function afterSwap(address sender, (address,address,uint24,int24,address) key, (bool,int256,uint160) params, int256 delta, bytes hookData) returns(bytes4, int128)
func (_EulerSwapPool *EulerSwapPoolTransactor) AfterSwap(opts *bind.TransactOpts, sender common.Address, key PoolKey, params IPoolManagerSwapParams, delta *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "afterSwap", sender, key, params, delta, hookData)
}

// AfterSwap is a paid mutator transaction binding the contract method 0xb47b2fb1.
//
// Solidity: function afterSwap(address sender, (address,address,uint24,int24,address) key, (bool,int256,uint160) params, int256 delta, bytes hookData) returns(bytes4, int128)
func (_EulerSwapPool *EulerSwapPoolSession) AfterSwap(sender common.Address, key PoolKey, params IPoolManagerSwapParams, delta *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterSwap(&_EulerSwapPool.TransactOpts, sender, key, params, delta, hookData)
}

// AfterSwap is a paid mutator transaction binding the contract method 0xb47b2fb1.
//
// Solidity: function afterSwap(address sender, (address,address,uint24,int24,address) key, (bool,int256,uint160) params, int256 delta, bytes hookData) returns(bytes4, int128)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) AfterSwap(sender common.Address, key PoolKey, params IPoolManagerSwapParams, delta *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.AfterSwap(&_EulerSwapPool.TransactOpts, sender, key, params, delta, hookData)
}

// BeforeAddLiquidity is a paid mutator transaction binding the contract method 0x259982e5.
//
// Solidity: function beforeAddLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactor) BeforeAddLiquidity(opts *bind.TransactOpts, sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "beforeAddLiquidity", sender, key, params, hookData)
}

// BeforeAddLiquidity is a paid mutator transaction binding the contract method 0x259982e5.
//
// Solidity: function beforeAddLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolSession) BeforeAddLiquidity(sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeAddLiquidity(&_EulerSwapPool.TransactOpts, sender, key, params, hookData)
}

// BeforeAddLiquidity is a paid mutator transaction binding the contract method 0x259982e5.
//
// Solidity: function beforeAddLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) BeforeAddLiquidity(sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeAddLiquidity(&_EulerSwapPool.TransactOpts, sender, key, params, hookData)
}

// BeforeDonate is a paid mutator transaction binding the contract method 0xb6a8b0fa.
//
// Solidity: function beforeDonate(address sender, (address,address,uint24,int24,address) key, uint256 amount0, uint256 amount1, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactor) BeforeDonate(opts *bind.TransactOpts, sender common.Address, key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "beforeDonate", sender, key, amount0, amount1, hookData)
}

// BeforeDonate is a paid mutator transaction binding the contract method 0xb6a8b0fa.
//
// Solidity: function beforeDonate(address sender, (address,address,uint24,int24,address) key, uint256 amount0, uint256 amount1, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolSession) BeforeDonate(sender common.Address, key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeDonate(&_EulerSwapPool.TransactOpts, sender, key, amount0, amount1, hookData)
}

// BeforeDonate is a paid mutator transaction binding the contract method 0xb6a8b0fa.
//
// Solidity: function beforeDonate(address sender, (address,address,uint24,int24,address) key, uint256 amount0, uint256 amount1, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) BeforeDonate(sender common.Address, key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeDonate(&_EulerSwapPool.TransactOpts, sender, key, amount0, amount1, hookData)
}

// BeforeInitialize is a paid mutator transaction binding the contract method 0xdc98354e.
//
// Solidity: function beforeInitialize(address sender, (address,address,uint24,int24,address) key, uint160 sqrtPriceX96) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactor) BeforeInitialize(opts *bind.TransactOpts, sender common.Address, key PoolKey, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "beforeInitialize", sender, key, sqrtPriceX96)
}

// BeforeInitialize is a paid mutator transaction binding the contract method 0xdc98354e.
//
// Solidity: function beforeInitialize(address sender, (address,address,uint24,int24,address) key, uint160 sqrtPriceX96) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolSession) BeforeInitialize(sender common.Address, key PoolKey, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeInitialize(&_EulerSwapPool.TransactOpts, sender, key, sqrtPriceX96)
}

// BeforeInitialize is a paid mutator transaction binding the contract method 0xdc98354e.
//
// Solidity: function beforeInitialize(address sender, (address,address,uint24,int24,address) key, uint160 sqrtPriceX96) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) BeforeInitialize(sender common.Address, key PoolKey, sqrtPriceX96 *big.Int) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeInitialize(&_EulerSwapPool.TransactOpts, sender, key, sqrtPriceX96)
}

// BeforeRemoveLiquidity is a paid mutator transaction binding the contract method 0x21d0ee70.
//
// Solidity: function beforeRemoveLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactor) BeforeRemoveLiquidity(opts *bind.TransactOpts, sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "beforeRemoveLiquidity", sender, key, params, hookData)
}

// BeforeRemoveLiquidity is a paid mutator transaction binding the contract method 0x21d0ee70.
//
// Solidity: function beforeRemoveLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolSession) BeforeRemoveLiquidity(sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeRemoveLiquidity(&_EulerSwapPool.TransactOpts, sender, key, params, hookData)
}

// BeforeRemoveLiquidity is a paid mutator transaction binding the contract method 0x21d0ee70.
//
// Solidity: function beforeRemoveLiquidity(address sender, (address,address,uint24,int24,address) key, (int24,int24,int256,bytes32) params, bytes hookData) returns(bytes4)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) BeforeRemoveLiquidity(sender common.Address, key PoolKey, params IPoolManagerModifyLiquidityParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeRemoveLiquidity(&_EulerSwapPool.TransactOpts, sender, key, params, hookData)
}

// BeforeSwap is a paid mutator transaction binding the contract method 0x575e24b4.
//
// Solidity: function beforeSwap(address sender, (address,address,uint24,int24,address) key, (bool,int256,uint160) params, bytes hookData) returns(bytes4, int256, uint24)
func (_EulerSwapPool *EulerSwapPoolTransactor) BeforeSwap(opts *bind.TransactOpts, sender common.Address, key PoolKey, params IPoolManagerSwapParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "beforeSwap", sender, key, params, hookData)
}

// BeforeSwap is a paid mutator transaction binding the contract method 0x575e24b4.
//
// Solidity: function beforeSwap(address sender, (address,address,uint24,int24,address) key, (bool,int256,uint160) params, bytes hookData) returns(bytes4, int256, uint24)
func (_EulerSwapPool *EulerSwapPoolSession) BeforeSwap(sender common.Address, key PoolKey, params IPoolManagerSwapParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeSwap(&_EulerSwapPool.TransactOpts, sender, key, params, hookData)
}

// BeforeSwap is a paid mutator transaction binding the contract method 0x575e24b4.
//
// Solidity: function beforeSwap(address sender, (address,address,uint24,int24,address) key, (bool,int256,uint160) params, bytes hookData) returns(bytes4, int256, uint24)
func (_EulerSwapPool *EulerSwapPoolTransactorSession) BeforeSwap(sender common.Address, key PoolKey, params IPoolManagerSwapParams, hookData []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.BeforeSwap(&_EulerSwapPool.TransactOpts, sender, key, params, hookData)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes data) returns()
func (_EulerSwapPool *EulerSwapPoolTransactor) Swap(opts *bind.TransactOpts, amount0Out *big.Int, amount1Out *big.Int, to common.Address, data []byte) (*types.Transaction, error) {
	return _EulerSwapPool.contract.Transact(opts, "swap", amount0Out, amount1Out, to, data)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes data) returns()
func (_EulerSwapPool *EulerSwapPoolSession) Swap(amount0Out *big.Int, amount1Out *big.Int, to common.Address, data []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.Swap(&_EulerSwapPool.TransactOpts, amount0Out, amount1Out, to, data)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes data) returns()
func (_EulerSwapPool *EulerSwapPoolTransactorSession) Swap(amount0Out *big.Int, amount1Out *big.Int, to common.Address, data []byte) (*types.Transaction, error) {
	return _EulerSwapPool.Contract.Swap(&_EulerSwapPool.TransactOpts, amount0Out, amount1Out, to, data)
}

// EulerSwapPoolEulerSwapActivatedIterator is returned from FilterEulerSwapActivated and is used to iterate over the raw logs and unpacked data for EulerSwapActivated events raised by the EulerSwapPool contract.
type EulerSwapPoolEulerSwapActivatedIterator struct {
	Event *EulerSwapPoolEulerSwapActivated // Event containing the contract specifics and raw log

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
func (it *EulerSwapPoolEulerSwapActivatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EulerSwapPoolEulerSwapActivated)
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
		it.Event = new(EulerSwapPoolEulerSwapActivated)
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
func (it *EulerSwapPoolEulerSwapActivatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EulerSwapPoolEulerSwapActivatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EulerSwapPoolEulerSwapActivated represents a EulerSwapActivated event raised by the EulerSwapPool contract.
type EulerSwapPoolEulerSwapActivated struct {
	Asset0 common.Address
	Asset1 common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterEulerSwapActivated is a free log retrieval operation binding the contract event 0xe9944f93cd869a79abb7a39884b29cf3572456b35cd63ac130a2749a0d90d56d.
//
// Solidity: event EulerSwapActivated(address indexed asset0, address indexed asset1)
func (_EulerSwapPool *EulerSwapPoolFilterer) FilterEulerSwapActivated(opts *bind.FilterOpts, asset0 []common.Address, asset1 []common.Address) (*EulerSwapPoolEulerSwapActivatedIterator, error) {

	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}

	logs, sub, err := _EulerSwapPool.contract.FilterLogs(opts, "EulerSwapActivated", asset0Rule, asset1Rule)
	if err != nil {
		return nil, err
	}
	return &EulerSwapPoolEulerSwapActivatedIterator{contract: _EulerSwapPool.contract, event: "EulerSwapActivated", logs: logs, sub: sub}, nil
}

// WatchEulerSwapActivated is a free log subscription operation binding the contract event 0xe9944f93cd869a79abb7a39884b29cf3572456b35cd63ac130a2749a0d90d56d.
//
// Solidity: event EulerSwapActivated(address indexed asset0, address indexed asset1)
func (_EulerSwapPool *EulerSwapPoolFilterer) WatchEulerSwapActivated(opts *bind.WatchOpts, sink chan<- *EulerSwapPoolEulerSwapActivated, asset0 []common.Address, asset1 []common.Address) (event.Subscription, error) {

	var asset0Rule []interface{}
	for _, asset0Item := range asset0 {
		asset0Rule = append(asset0Rule, asset0Item)
	}
	var asset1Rule []interface{}
	for _, asset1Item := range asset1 {
		asset1Rule = append(asset1Rule, asset1Item)
	}

	logs, sub, err := _EulerSwapPool.contract.WatchLogs(opts, "EulerSwapActivated", asset0Rule, asset1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EulerSwapPoolEulerSwapActivated)
				if err := _EulerSwapPool.contract.UnpackLog(event, "EulerSwapActivated", log); err != nil {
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

// ParseEulerSwapActivated is a log parse operation binding the contract event 0xe9944f93cd869a79abb7a39884b29cf3572456b35cd63ac130a2749a0d90d56d.
//
// Solidity: event EulerSwapActivated(address indexed asset0, address indexed asset1)
func (_EulerSwapPool *EulerSwapPoolFilterer) ParseEulerSwapActivated(log types.Log) (*EulerSwapPoolEulerSwapActivated, error) {
	event := new(EulerSwapPoolEulerSwapActivated)
	if err := _EulerSwapPool.contract.UnpackLog(event, "EulerSwapActivated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// EulerSwapPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the EulerSwapPool contract.
type EulerSwapPoolSwapIterator struct {
	Event *EulerSwapPoolSwap // Event containing the contract specifics and raw log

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
func (it *EulerSwapPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(EulerSwapPoolSwap)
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
		it.Event = new(EulerSwapPoolSwap)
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
func (it *EulerSwapPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *EulerSwapPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// EulerSwapPoolSwap represents a Swap event raised by the EulerSwapPool contract.
type EulerSwapPoolSwap struct {
	Sender     common.Address
	Amount0In  *big.Int
	Amount1In  *big.Int
	Amount0Out *big.Int
	Amount1Out *big.Int
	Reserve0   *big.Int
	Reserve1   *big.Int
	To         common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x4813b0ad1586a6c47f088a07b488c1eadc58e7e7a9c3f1a71b3f33c5379133aa.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, uint112 reserve0, uint112 reserve1, address indexed to)
func (_EulerSwapPool *EulerSwapPoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*EulerSwapPoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _EulerSwapPool.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &EulerSwapPoolSwapIterator{contract: _EulerSwapPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x4813b0ad1586a6c47f088a07b488c1eadc58e7e7a9c3f1a71b3f33c5379133aa.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, uint112 reserve0, uint112 reserve1, address indexed to)
func (_EulerSwapPool *EulerSwapPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *EulerSwapPoolSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _EulerSwapPool.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(EulerSwapPoolSwap)
				if err := _EulerSwapPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x4813b0ad1586a6c47f088a07b488c1eadc58e7e7a9c3f1a71b3f33c5379133aa.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, uint112 reserve0, uint112 reserve1, address indexed to)
func (_EulerSwapPool *EulerSwapPoolFilterer) ParseSwap(log types.Log) (*EulerSwapPoolSwap, error) {
	event := new(EulerSwapPoolSwap)
	if err := _EulerSwapPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
