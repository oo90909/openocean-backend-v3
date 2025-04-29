// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package traderjoe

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

// BinPoolMintArrays is an auto generated low-level Go binding around an user-defined struct.
type BinPoolMintArrays struct {
	Ids             []*big.Int
	Amounts         [][32]byte
	LiquidityMinted []*big.Int
}

// BinPositionInfo is an auto generated low-level Go binding around an user-defined struct.
type BinPositionInfo struct {
	Share *big.Int
}

// IBinPoolManagerBurnParams is an auto generated low-level Go binding around an user-defined struct.
type IBinPoolManagerBurnParams struct {
	Ids           []*big.Int
	AmountsToBurn []*big.Int
	Salt          [32]byte
}

// IBinPoolManagerMintParams is an auto generated low-level Go binding around an user-defined struct.
type IBinPoolManagerMintParams struct {
	LiquidityConfigs [][32]byte
	AmountIn         [32]byte
	Salt             [32]byte
}

// PoolKey is an auto generated low-level Go binding around an user-defined struct.
type PoolKey struct {
	Currency0   common.Address
	Currency1   common.Address
	Hooks       common.Address
	PoolManager common.Address
	Fee         *big.Int
	Parameters  [32]byte
}

// PancakeV4BinPoolManagerMetaData contains all meta data concerning the PancakeV4BinPoolManager contract.
var PancakeV4BinPoolManagerMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AmountSpecifiedIsZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"BinHelper__CompositionFactorFlawed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"BinPool__BurnZeroAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BinPool__EmptyLiquidityConfigs\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BinPool__InsufficientAmountUnSpecified\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BinPool__InvalidBurnInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BinPool__MaxLiquidityPerBinExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BinPool__NoLiquidityToReceiveFees\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"BinPool__ZeroAmountsOut\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"id\",\"type\":\"uint24\"}],\"name\":\"BinPool__ZeroShares\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"binStep\",\"type\":\"uint16\"}],\"name\":\"BinStepTooLarge\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"binStep\",\"type\":\"uint16\"}],\"name\":\"BinStepTooSmall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"currency1\",\"type\":\"address\"}],\"name\":\"CurrenciesInitializedOutOfOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"HookConfigValidationError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"HookDeltaExceedsSwapAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"HookPermissionsValidationError\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"InsufficientBinShareForDonate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCaller\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidHookResponse\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"LPFeeTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LiquidityConfigurations__InvalidConfig\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"maxBinStep\",\"type\":\"uint16\"}],\"name\":\"MaxBinStepTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PackedUint128Math__AddOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PackedUint128Math__SubUnderflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolAlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolManagerMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PoolNotInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProtocolFeeCannotBeFetched\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"}],\"name\":\"ProtocolFeeTooLarge\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"x\",\"type\":\"uint256\"},{\"internalType\":\"int256\",\"name\":\"y\",\"type\":\"int256\"}],\"name\":\"Uint128x128Math__PowUnderflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Uint256x256Math__MulDivOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Uint256x256Math__MulShiftOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnauthorizedDynamicLPFeeUpdate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnusedBitsNonZero\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"amounts\",\"type\":\"bytes32[]\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"amount0\",\"type\":\"int128\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"amount1\",\"type\":\"int128\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"binId\",\"type\":\"uint24\"}],\"name\":\"Donate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"dynamicLPFee\",\"type\":\"uint24\"}],\"name\":\"DynamicLPFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"activeId\",\"type\":\"uint24\"}],\"name\":\"Initialize\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32[]\",\"name\":\"amounts\",\"type\":\"bytes32[]\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"compositionFeeAmount\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"feeAmountToProtocol\",\"type\":\"bytes32\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"protocolFeeController\",\"type\":\"address\"}],\"name\":\"ProtocolFeeControllerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"protocolFee\",\"type\":\"uint24\"}],\"name\":\"ProtocolFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"maxBinStep\",\"type\":\"uint16\"}],\"name\":\"SetMaxBinStep\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"minLiquidity\",\"type\":\"uint256\"}],\"name\":\"SetMinBinSharesForDonate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"amount0\",\"type\":\"int128\"},{\"indexed\":false,\"internalType\":\"int128\",\"name\":\"amount1\",\"type\":\"int128\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"activeId\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"uint16\",\"name\":\"protocolFee\",\"type\":\"uint16\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MIN_BIN_STEP\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsToBurn\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIBinPoolManager.BurnParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"collectProtocolFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountCollected\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint128\",\"name\":\"amount0\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"amount1\",\"type\":\"uint128\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"donate\",\"outputs\":[{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"},{\"internalType\":\"uint24\",\"name\":\"binId\",\"type\":\"uint24\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"slot\",\"type\":\"bytes32\"}],\"name\":\"extsload\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"slots\",\"type\":\"bytes32[]\"}],\"name\":\"extsload\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"uint24\",\"name\":\"binId\",\"type\":\"uint24\"}],\"name\":\"getBin\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"binReserveX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"binReserveY\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"binLiquidity\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalShares\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"bool\",\"name\":\"swapForY\",\"type\":\"bool\"},{\"internalType\":\"uint24\",\"name\":\"binId\",\"type\":\"uint24\"}],\"name\":\"getNextNonEmptyBin\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"nextId\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"binId\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"name\":\"getPosition\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"share\",\"type\":\"uint256\"}],\"internalType\":\"structBinPosition.Info\",\"name\":\"position\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"getSlot0\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"activeId\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"protocolFee\",\"type\":\"uint24\"},{\"internalType\":\"uint24\",\"name\":\"lpFee\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint24\",\"name\":\"activeId\",\"type\":\"uint24\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maxBinStep\",\"outputs\":[{\"internalType\":\"uint16\",\"name\":\"\",\"type\":\"uint16\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minBinShareForDonate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bytes32[]\",\"name\":\"liquidityConfigs\",\"type\":\"bytes32[]\"},{\"internalType\":\"bytes32\",\"name\":\"amountIn\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"}],\"internalType\":\"structIBinPoolManager.MintParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"},{\"components\":[{\"internalType\":\"uint256[]\",\"name\":\"ids\",\"type\":\"uint256[]\"},{\"internalType\":\"bytes32[]\",\"name\":\"amounts\",\"type\":\"bytes32[]\"},{\"internalType\":\"uint256[]\",\"name\":\"liquidityMinted\",\"type\":\"uint256[]\"}],\"internalType\":\"structBinPool.MintArrays\",\"name\":\"mintArray\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"res\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"poolIdToPoolKey\",\"outputs\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"PoolId\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"pools\",\"outputs\":[{\"internalType\":\"BinSlot0\",\"name\":\"slot0\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"level0\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFeeController\",\"outputs\":[{\"internalType\":\"contractIProtocolFeeController\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"Currency\",\"name\":\"currency\",\"type\":\"address\"}],\"name\":\"protocolFeesAccrued\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"newMaxBinStep\",\"type\":\"uint16\"}],\"name\":\"setMaxBinStep\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"minBinShare\",\"type\":\"uint256\"}],\"name\":\"setMinBinSharesForDonate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint24\",\"name\":\"newProtocolFee\",\"type\":\"uint24\"}],\"name\":\"setProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIProtocolFeeController\",\"name\":\"controller\",\"type\":\"address\"}],\"name\":\"setProtocolFeeController\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"bool\",\"name\":\"swapForY\",\"type\":\"bool\"},{\"internalType\":\"int128\",\"name\":\"amountSpecified\",\"type\":\"int128\"},{\"internalType\":\"bytes\",\"name\":\"hookData\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[{\"internalType\":\"BalanceDelta\",\"name\":\"delta\",\"type\":\"int256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"Currency\",\"name\":\"currency0\",\"type\":\"address\"},{\"internalType\":\"Currency\",\"name\":\"currency1\",\"type\":\"address\"},{\"internalType\":\"contractIHooks\",\"name\":\"hooks\",\"type\":\"address\"},{\"internalType\":\"contractIPoolManager\",\"name\":\"poolManager\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"internalType\":\"bytes32\",\"name\":\"parameters\",\"type\":\"bytes32\"}],\"internalType\":\"structPoolKey\",\"name\":\"key\",\"type\":\"tuple\"},{\"internalType\":\"uint24\",\"name\":\"newDynamicLPFee\",\"type\":\"uint24\"}],\"name\":\"updateDynamicLPFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// PancakeV4BinPoolManagerABI is the input ABI used to generate the binding from.
// Deprecated: Use PancakeV4BinPoolManagerMetaData.ABI instead.
var PancakeV4BinPoolManagerABI = PancakeV4BinPoolManagerMetaData.ABI

// PancakeV4BinPoolManager is an auto generated Go binding around an Ethereum contract.
type PancakeV4BinPoolManager struct {
	PancakeV4BinPoolManagerCaller     // Read-only binding to the contract
	PancakeV4BinPoolManagerTransactor // Write-only binding to the contract
	PancakeV4BinPoolManagerFilterer   // Log filterer for contract events
}

// PancakeV4BinPoolManagerCaller is an auto generated read-only Go binding around an Ethereum contract.
type PancakeV4BinPoolManagerCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV4BinPoolManagerTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PancakeV4BinPoolManagerTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV4BinPoolManagerFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PancakeV4BinPoolManagerFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PancakeV4BinPoolManagerSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PancakeV4BinPoolManagerSession struct {
	Contract     *PancakeV4BinPoolManager // Generic contract binding to set the session for
	CallOpts     bind.CallOpts            // Call options to use throughout this session
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// PancakeV4BinPoolManagerCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PancakeV4BinPoolManagerCallerSession struct {
	Contract *PancakeV4BinPoolManagerCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                  // Call options to use throughout this session
}

// PancakeV4BinPoolManagerTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PancakeV4BinPoolManagerTransactorSession struct {
	Contract     *PancakeV4BinPoolManagerTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                  // Transaction auth options to use throughout this session
}

// PancakeV4BinPoolManagerRaw is an auto generated low-level Go binding around an Ethereum contract.
type PancakeV4BinPoolManagerRaw struct {
	Contract *PancakeV4BinPoolManager // Generic contract binding to access the raw methods on
}

// PancakeV4BinPoolManagerCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PancakeV4BinPoolManagerCallerRaw struct {
	Contract *PancakeV4BinPoolManagerCaller // Generic read-only contract binding to access the raw methods on
}

// PancakeV4BinPoolManagerTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PancakeV4BinPoolManagerTransactorRaw struct {
	Contract *PancakeV4BinPoolManagerTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPancakeV4BinPoolManager creates a new instance of PancakeV4BinPoolManager, bound to a specific deployed contract.
func NewPancakeV4BinPoolManager(address common.Address, backend bind.ContractBackend) (*PancakeV4BinPoolManager, error) {
	contract, err := bindPancakeV4BinPoolManager(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManager{PancakeV4BinPoolManagerCaller: PancakeV4BinPoolManagerCaller{contract: contract}, PancakeV4BinPoolManagerTransactor: PancakeV4BinPoolManagerTransactor{contract: contract}, PancakeV4BinPoolManagerFilterer: PancakeV4BinPoolManagerFilterer{contract: contract}}, nil
}

// NewPancakeV4BinPoolManagerCaller creates a new read-only instance of PancakeV4BinPoolManager, bound to a specific deployed contract.
func NewPancakeV4BinPoolManagerCaller(address common.Address, caller bind.ContractCaller) (*PancakeV4BinPoolManagerCaller, error) {
	contract, err := bindPancakeV4BinPoolManager(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerCaller{contract: contract}, nil
}

// NewPancakeV4BinPoolManagerTransactor creates a new write-only instance of PancakeV4BinPoolManager, bound to a specific deployed contract.
func NewPancakeV4BinPoolManagerTransactor(address common.Address, transactor bind.ContractTransactor) (*PancakeV4BinPoolManagerTransactor, error) {
	contract, err := bindPancakeV4BinPoolManager(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerTransactor{contract: contract}, nil
}

// NewPancakeV4BinPoolManagerFilterer creates a new log filterer instance of PancakeV4BinPoolManager, bound to a specific deployed contract.
func NewPancakeV4BinPoolManagerFilterer(address common.Address, filterer bind.ContractFilterer) (*PancakeV4BinPoolManagerFilterer, error) {
	contract, err := bindPancakeV4BinPoolManager(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerFilterer{contract: contract}, nil
}

// bindPancakeV4BinPoolManager binds a generic wrapper to an already deployed contract.
func bindPancakeV4BinPoolManager(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PancakeV4BinPoolManagerMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PancakeV4BinPoolManager.Contract.PancakeV4BinPoolManagerCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.PancakeV4BinPoolManagerTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.PancakeV4BinPoolManagerTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _PancakeV4BinPoolManager.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.contract.Transact(opts, method, params...)
}

// MINBINSTEP is a free data retrieval call binding the contract method 0x7df880e3.
//
// Solidity: function MIN_BIN_STEP() view returns(uint16)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) MINBINSTEP(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "MIN_BIN_STEP")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// MINBINSTEP is a free data retrieval call binding the contract method 0x7df880e3.
//
// Solidity: function MIN_BIN_STEP() view returns(uint16)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) MINBINSTEP() (uint16, error) {
	return _PancakeV4BinPoolManager.Contract.MINBINSTEP(&_PancakeV4BinPoolManager.CallOpts)
}

// MINBINSTEP is a free data retrieval call binding the contract method 0x7df880e3.
//
// Solidity: function MIN_BIN_STEP() view returns(uint16)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) MINBINSTEP() (uint16, error) {
	return _PancakeV4BinPoolManager.Contract.MINBINSTEP(&_PancakeV4BinPoolManager.CallOpts)
}

// Extsload is a free data retrieval call binding the contract method 0x1e2eaeaf.
//
// Solidity: function extsload(bytes32 slot) view returns(bytes32)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) Extsload(opts *bind.CallOpts, slot [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "extsload", slot)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// Extsload is a free data retrieval call binding the contract method 0x1e2eaeaf.
//
// Solidity: function extsload(bytes32 slot) view returns(bytes32)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Extsload(slot [32]byte) ([32]byte, error) {
	return _PancakeV4BinPoolManager.Contract.Extsload(&_PancakeV4BinPoolManager.CallOpts, slot)
}

// Extsload is a free data retrieval call binding the contract method 0x1e2eaeaf.
//
// Solidity: function extsload(bytes32 slot) view returns(bytes32)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) Extsload(slot [32]byte) ([32]byte, error) {
	return _PancakeV4BinPoolManager.Contract.Extsload(&_PancakeV4BinPoolManager.CallOpts, slot)
}

// Extsload0 is a free data retrieval call binding the contract method 0xdbd035ff.
//
// Solidity: function extsload(bytes32[] slots) view returns(bytes32[])
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) Extsload0(opts *bind.CallOpts, slots [][32]byte) ([][32]byte, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "extsload0", slots)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// Extsload0 is a free data retrieval call binding the contract method 0xdbd035ff.
//
// Solidity: function extsload(bytes32[] slots) view returns(bytes32[])
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Extsload0(slots [][32]byte) ([][32]byte, error) {
	return _PancakeV4BinPoolManager.Contract.Extsload0(&_PancakeV4BinPoolManager.CallOpts, slots)
}

// Extsload0 is a free data retrieval call binding the contract method 0xdbd035ff.
//
// Solidity: function extsload(bytes32[] slots) view returns(bytes32[])
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) Extsload0(slots [][32]byte) ([][32]byte, error) {
	return _PancakeV4BinPoolManager.Contract.Extsload0(&_PancakeV4BinPoolManager.CallOpts, slots)
}

// GetBin is a free data retrieval call binding the contract method 0x4580c3c5.
//
// Solidity: function getBin(bytes32 id, uint24 binId) view returns(uint128 binReserveX, uint128 binReserveY, uint256 binLiquidity, uint256 totalShares)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) GetBin(opts *bind.CallOpts, id [32]byte, binId *big.Int) (struct {
	BinReserveX  *big.Int
	BinReserveY  *big.Int
	BinLiquidity *big.Int
	TotalShares  *big.Int
}, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "getBin", id, binId)

	outstruct := new(struct {
		BinReserveX  *big.Int
		BinReserveY  *big.Int
		BinLiquidity *big.Int
		TotalShares  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BinReserveX = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.BinReserveY = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BinLiquidity = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.TotalShares = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetBin is a free data retrieval call binding the contract method 0x4580c3c5.
//
// Solidity: function getBin(bytes32 id, uint24 binId) view returns(uint128 binReserveX, uint128 binReserveY, uint256 binLiquidity, uint256 totalShares)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) GetBin(id [32]byte, binId *big.Int) (struct {
	BinReserveX  *big.Int
	BinReserveY  *big.Int
	BinLiquidity *big.Int
	TotalShares  *big.Int
}, error) {
	return _PancakeV4BinPoolManager.Contract.GetBin(&_PancakeV4BinPoolManager.CallOpts, id, binId)
}

// GetBin is a free data retrieval call binding the contract method 0x4580c3c5.
//
// Solidity: function getBin(bytes32 id, uint24 binId) view returns(uint128 binReserveX, uint128 binReserveY, uint256 binLiquidity, uint256 totalShares)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) GetBin(id [32]byte, binId *big.Int) (struct {
	BinReserveX  *big.Int
	BinReserveY  *big.Int
	BinLiquidity *big.Int
	TotalShares  *big.Int
}, error) {
	return _PancakeV4BinPoolManager.Contract.GetBin(&_PancakeV4BinPoolManager.CallOpts, id, binId)
}

// GetNextNonEmptyBin is a free data retrieval call binding the contract method 0xbf7b7286.
//
// Solidity: function getNextNonEmptyBin(bytes32 id, bool swapForY, uint24 binId) view returns(uint24 nextId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) GetNextNonEmptyBin(opts *bind.CallOpts, id [32]byte, swapForY bool, binId *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "getNextNonEmptyBin", id, swapForY, binId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNextNonEmptyBin is a free data retrieval call binding the contract method 0xbf7b7286.
//
// Solidity: function getNextNonEmptyBin(bytes32 id, bool swapForY, uint24 binId) view returns(uint24 nextId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) GetNextNonEmptyBin(id [32]byte, swapForY bool, binId *big.Int) (*big.Int, error) {
	return _PancakeV4BinPoolManager.Contract.GetNextNonEmptyBin(&_PancakeV4BinPoolManager.CallOpts, id, swapForY, binId)
}

// GetNextNonEmptyBin is a free data retrieval call binding the contract method 0xbf7b7286.
//
// Solidity: function getNextNonEmptyBin(bytes32 id, bool swapForY, uint24 binId) view returns(uint24 nextId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) GetNextNonEmptyBin(id [32]byte, swapForY bool, binId *big.Int) (*big.Int, error) {
	return _PancakeV4BinPoolManager.Contract.GetNextNonEmptyBin(&_PancakeV4BinPoolManager.CallOpts, id, swapForY, binId)
}

// GetPosition is a free data retrieval call binding the contract method 0xa4a9a549.
//
// Solidity: function getPosition(bytes32 id, address owner, uint24 binId, bytes32 salt) view returns((uint256) position)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) GetPosition(opts *bind.CallOpts, id [32]byte, owner common.Address, binId *big.Int, salt [32]byte) (BinPositionInfo, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "getPosition", id, owner, binId, salt)

	if err != nil {
		return *new(BinPositionInfo), err
	}

	out0 := *abi.ConvertType(out[0], new(BinPositionInfo)).(*BinPositionInfo)

	return out0, err

}

// GetPosition is a free data retrieval call binding the contract method 0xa4a9a549.
//
// Solidity: function getPosition(bytes32 id, address owner, uint24 binId, bytes32 salt) view returns((uint256) position)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) GetPosition(id [32]byte, owner common.Address, binId *big.Int, salt [32]byte) (BinPositionInfo, error) {
	return _PancakeV4BinPoolManager.Contract.GetPosition(&_PancakeV4BinPoolManager.CallOpts, id, owner, binId, salt)
}

// GetPosition is a free data retrieval call binding the contract method 0xa4a9a549.
//
// Solidity: function getPosition(bytes32 id, address owner, uint24 binId, bytes32 salt) view returns((uint256) position)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) GetPosition(id [32]byte, owner common.Address, binId *big.Int, salt [32]byte) (BinPositionInfo, error) {
	return _PancakeV4BinPoolManager.Contract.GetPosition(&_PancakeV4BinPoolManager.CallOpts, id, owner, binId, salt)
}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 id) view returns(uint24 activeId, uint24 protocolFee, uint24 lpFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) GetSlot0(opts *bind.CallOpts, id [32]byte) (struct {
	ActiveId    *big.Int
	ProtocolFee *big.Int
	LpFee       *big.Int
}, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "getSlot0", id)

	outstruct := new(struct {
		ActiveId    *big.Int
		ProtocolFee *big.Int
		LpFee       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ActiveId = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ProtocolFee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.LpFee = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 id) view returns(uint24 activeId, uint24 protocolFee, uint24 lpFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) GetSlot0(id [32]byte) (struct {
	ActiveId    *big.Int
	ProtocolFee *big.Int
	LpFee       *big.Int
}, error) {
	return _PancakeV4BinPoolManager.Contract.GetSlot0(&_PancakeV4BinPoolManager.CallOpts, id)
}

// GetSlot0 is a free data retrieval call binding the contract method 0xc815641c.
//
// Solidity: function getSlot0(bytes32 id) view returns(uint24 activeId, uint24 protocolFee, uint24 lpFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) GetSlot0(id [32]byte) (struct {
	ActiveId    *big.Int
	ProtocolFee *big.Int
	LpFee       *big.Int
}, error) {
	return _PancakeV4BinPoolManager.Contract.GetSlot0(&_PancakeV4BinPoolManager.CallOpts, id)
}

// MaxBinStep is a free data retrieval call binding the contract method 0x615188b7.
//
// Solidity: function maxBinStep() view returns(uint16)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) MaxBinStep(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "maxBinStep")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// MaxBinStep is a free data retrieval call binding the contract method 0x615188b7.
//
// Solidity: function maxBinStep() view returns(uint16)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) MaxBinStep() (uint16, error) {
	return _PancakeV4BinPoolManager.Contract.MaxBinStep(&_PancakeV4BinPoolManager.CallOpts)
}

// MaxBinStep is a free data retrieval call binding the contract method 0x615188b7.
//
// Solidity: function maxBinStep() view returns(uint16)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) MaxBinStep() (uint16, error) {
	return _PancakeV4BinPoolManager.Contract.MaxBinStep(&_PancakeV4BinPoolManager.CallOpts)
}

// MinBinShareForDonate is a free data retrieval call binding the contract method 0xb1def7f4.
//
// Solidity: function minBinShareForDonate() view returns(uint256)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) MinBinShareForDonate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "minBinShareForDonate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinBinShareForDonate is a free data retrieval call binding the contract method 0xb1def7f4.
//
// Solidity: function minBinShareForDonate() view returns(uint256)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) MinBinShareForDonate() (*big.Int, error) {
	return _PancakeV4BinPoolManager.Contract.MinBinShareForDonate(&_PancakeV4BinPoolManager.CallOpts)
}

// MinBinShareForDonate is a free data retrieval call binding the contract method 0xb1def7f4.
//
// Solidity: function minBinShareForDonate() view returns(uint256)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) MinBinShareForDonate() (*big.Int, error) {
	return _PancakeV4BinPoolManager.Contract.MinBinShareForDonate(&_PancakeV4BinPoolManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Owner() (common.Address, error) {
	return _PancakeV4BinPoolManager.Contract.Owner(&_PancakeV4BinPoolManager.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) Owner() (common.Address, error) {
	return _PancakeV4BinPoolManager.Contract.Owner(&_PancakeV4BinPoolManager.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool res)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool res)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Paused() (bool, error) {
	return _PancakeV4BinPoolManager.Contract.Paused(&_PancakeV4BinPoolManager.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool res)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) Paused() (bool, error) {
	return _PancakeV4BinPoolManager.Contract.Paused(&_PancakeV4BinPoolManager.CallOpts)
}

// PoolIdToPoolKey is a free data retrieval call binding the contract method 0x0e2d484a.
//
// Solidity: function poolIdToPoolKey(bytes32 id) view returns(address currency0, address currency1, address hooks, address poolManager, uint24 fee, bytes32 parameters)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) PoolIdToPoolKey(opts *bind.CallOpts, id [32]byte) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Hooks       common.Address
	PoolManager common.Address
	Fee         *big.Int
	Parameters  [32]byte
}, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "poolIdToPoolKey", id)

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
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) PoolIdToPoolKey(id [32]byte) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Hooks       common.Address
	PoolManager common.Address
	Fee         *big.Int
	Parameters  [32]byte
}, error) {
	return _PancakeV4BinPoolManager.Contract.PoolIdToPoolKey(&_PancakeV4BinPoolManager.CallOpts, id)
}

// PoolIdToPoolKey is a free data retrieval call binding the contract method 0x0e2d484a.
//
// Solidity: function poolIdToPoolKey(bytes32 id) view returns(address currency0, address currency1, address hooks, address poolManager, uint24 fee, bytes32 parameters)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) PoolIdToPoolKey(id [32]byte) (struct {
	Currency0   common.Address
	Currency1   common.Address
	Hooks       common.Address
	PoolManager common.Address
	Fee         *big.Int
	Parameters  [32]byte
}, error) {
	return _PancakeV4BinPoolManager.Contract.PoolIdToPoolKey(&_PancakeV4BinPoolManager.CallOpts, id)
}

// Pools is a free data retrieval call binding the contract method 0xb5217bb4.
//
// Solidity: function pools(bytes32 id) view returns(bytes32 slot0, bytes32 level0)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) Pools(opts *bind.CallOpts, id [32]byte) (struct {
	Slot0  [32]byte
	Level0 [32]byte
}, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "pools", id)

	outstruct := new(struct {
		Slot0  [32]byte
		Level0 [32]byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Slot0 = *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)
	outstruct.Level0 = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)

	return *outstruct, err

}

// Pools is a free data retrieval call binding the contract method 0xb5217bb4.
//
// Solidity: function pools(bytes32 id) view returns(bytes32 slot0, bytes32 level0)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Pools(id [32]byte) (struct {
	Slot0  [32]byte
	Level0 [32]byte
}, error) {
	return _PancakeV4BinPoolManager.Contract.Pools(&_PancakeV4BinPoolManager.CallOpts, id)
}

// Pools is a free data retrieval call binding the contract method 0xb5217bb4.
//
// Solidity: function pools(bytes32 id) view returns(bytes32 slot0, bytes32 level0)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) Pools(id [32]byte) (struct {
	Slot0  [32]byte
	Level0 [32]byte
}, error) {
	return _PancakeV4BinPoolManager.Contract.Pools(&_PancakeV4BinPoolManager.CallOpts, id)
}

// ProtocolFeeController is a free data retrieval call binding the contract method 0xf02de3b2.
//
// Solidity: function protocolFeeController() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) ProtocolFeeController(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "protocolFeeController")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ProtocolFeeController is a free data retrieval call binding the contract method 0xf02de3b2.
//
// Solidity: function protocolFeeController() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) ProtocolFeeController() (common.Address, error) {
	return _PancakeV4BinPoolManager.Contract.ProtocolFeeController(&_PancakeV4BinPoolManager.CallOpts)
}

// ProtocolFeeController is a free data retrieval call binding the contract method 0xf02de3b2.
//
// Solidity: function protocolFeeController() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) ProtocolFeeController() (common.Address, error) {
	return _PancakeV4BinPoolManager.Contract.ProtocolFeeController(&_PancakeV4BinPoolManager.CallOpts)
}

// ProtocolFeesAccrued is a free data retrieval call binding the contract method 0x97e8cd4e.
//
// Solidity: function protocolFeesAccrued(address currency) view returns(uint256 amount)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) ProtocolFeesAccrued(opts *bind.CallOpts, currency common.Address) (*big.Int, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "protocolFeesAccrued", currency)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProtocolFeesAccrued is a free data retrieval call binding the contract method 0x97e8cd4e.
//
// Solidity: function protocolFeesAccrued(address currency) view returns(uint256 amount)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) ProtocolFeesAccrued(currency common.Address) (*big.Int, error) {
	return _PancakeV4BinPoolManager.Contract.ProtocolFeesAccrued(&_PancakeV4BinPoolManager.CallOpts, currency)
}

// ProtocolFeesAccrued is a free data retrieval call binding the contract method 0x97e8cd4e.
//
// Solidity: function protocolFeesAccrued(address currency) view returns(uint256 amount)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) ProtocolFeesAccrued(currency common.Address) (*big.Int, error) {
	return _PancakeV4BinPoolManager.Contract.ProtocolFeesAccrued(&_PancakeV4BinPoolManager.CallOpts, currency)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _PancakeV4BinPoolManager.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Vault() (common.Address, error) {
	return _PancakeV4BinPoolManager.Contract.Vault(&_PancakeV4BinPoolManager.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerCallerSession) Vault() (common.Address, error) {
	return _PancakeV4BinPoolManager.Contract.Vault(&_PancakeV4BinPoolManager.CallOpts)
}

// Burn is a paid mutator transaction binding the contract method 0xbc5348f2.
//
// Solidity: function burn((address,address,address,address,uint24,bytes32) key, (uint256[],uint256[],bytes32) params, bytes hookData) returns(int256 delta)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) Burn(opts *bind.TransactOpts, key PoolKey, params IBinPoolManagerBurnParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "burn", key, params, hookData)
}

// Burn is a paid mutator transaction binding the contract method 0xbc5348f2.
//
// Solidity: function burn((address,address,address,address,uint24,bytes32) key, (uint256[],uint256[],bytes32) params, bytes hookData) returns(int256 delta)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Burn(key PoolKey, params IBinPoolManagerBurnParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Burn(&_PancakeV4BinPoolManager.TransactOpts, key, params, hookData)
}

// Burn is a paid mutator transaction binding the contract method 0xbc5348f2.
//
// Solidity: function burn((address,address,address,address,uint24,bytes32) key, (uint256[],uint256[],bytes32) params, bytes hookData) returns(int256 delta)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) Burn(key PoolKey, params IBinPoolManagerBurnParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Burn(&_PancakeV4BinPoolManager.TransactOpts, key, params, hookData)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0x8161b874.
//
// Solidity: function collectProtocolFees(address recipient, address currency, uint256 amount) returns(uint256 amountCollected)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) CollectProtocolFees(opts *bind.TransactOpts, recipient common.Address, currency common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "collectProtocolFees", recipient, currency, amount)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0x8161b874.
//
// Solidity: function collectProtocolFees(address recipient, address currency, uint256 amount) returns(uint256 amountCollected)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) CollectProtocolFees(recipient common.Address, currency common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.CollectProtocolFees(&_PancakeV4BinPoolManager.TransactOpts, recipient, currency, amount)
}

// CollectProtocolFees is a paid mutator transaction binding the contract method 0x8161b874.
//
// Solidity: function collectProtocolFees(address recipient, address currency, uint256 amount) returns(uint256 amountCollected)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) CollectProtocolFees(recipient common.Address, currency common.Address, amount *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.CollectProtocolFees(&_PancakeV4BinPoolManager.TransactOpts, recipient, currency, amount)
}

// Donate is a paid mutator transaction binding the contract method 0x57738174.
//
// Solidity: function donate((address,address,address,address,uint24,bytes32) key, uint128 amount0, uint128 amount1, bytes hookData) returns(int256 delta, uint24 binId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) Donate(opts *bind.TransactOpts, key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "donate", key, amount0, amount1, hookData)
}

// Donate is a paid mutator transaction binding the contract method 0x57738174.
//
// Solidity: function donate((address,address,address,address,uint24,bytes32) key, uint128 amount0, uint128 amount1, bytes hookData) returns(int256 delta, uint24 binId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Donate(key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Donate(&_PancakeV4BinPoolManager.TransactOpts, key, amount0, amount1, hookData)
}

// Donate is a paid mutator transaction binding the contract method 0x57738174.
//
// Solidity: function donate((address,address,address,address,uint24,bytes32) key, uint128 amount0, uint128 amount1, bytes hookData) returns(int256 delta, uint24 binId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) Donate(key PoolKey, amount0 *big.Int, amount1 *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Donate(&_PancakeV4BinPoolManager.TransactOpts, key, amount0, amount1, hookData)
}

// Initialize is a paid mutator transaction binding the contract method 0xdc2ab18c.
//
// Solidity: function initialize((address,address,address,address,uint24,bytes32) key, uint24 activeId) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) Initialize(opts *bind.TransactOpts, key PoolKey, activeId *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "initialize", key, activeId)
}

// Initialize is a paid mutator transaction binding the contract method 0xdc2ab18c.
//
// Solidity: function initialize((address,address,address,address,uint24,bytes32) key, uint24 activeId) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Initialize(key PoolKey, activeId *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Initialize(&_PancakeV4BinPoolManager.TransactOpts, key, activeId)
}

// Initialize is a paid mutator transaction binding the contract method 0xdc2ab18c.
//
// Solidity: function initialize((address,address,address,address,uint24,bytes32) key, uint24 activeId) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) Initialize(key PoolKey, activeId *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Initialize(&_PancakeV4BinPoolManager.TransactOpts, key, activeId)
}

// Mint is a paid mutator transaction binding the contract method 0xebc413e0.
//
// Solidity: function mint((address,address,address,address,uint24,bytes32) key, (bytes32[],bytes32,bytes32) params, bytes hookData) returns(int256 delta, (uint256[],bytes32[],uint256[]) mintArray)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) Mint(opts *bind.TransactOpts, key PoolKey, params IBinPoolManagerMintParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "mint", key, params, hookData)
}

// Mint is a paid mutator transaction binding the contract method 0xebc413e0.
//
// Solidity: function mint((address,address,address,address,uint24,bytes32) key, (bytes32[],bytes32,bytes32) params, bytes hookData) returns(int256 delta, (uint256[],bytes32[],uint256[]) mintArray)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Mint(key PoolKey, params IBinPoolManagerMintParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Mint(&_PancakeV4BinPoolManager.TransactOpts, key, params, hookData)
}

// Mint is a paid mutator transaction binding the contract method 0xebc413e0.
//
// Solidity: function mint((address,address,address,address,uint24,bytes32) key, (bytes32[],bytes32,bytes32) params, bytes hookData) returns(int256 delta, (uint256[],bytes32[],uint256[]) mintArray)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) Mint(key PoolKey, params IBinPoolManagerMintParams, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Mint(&_PancakeV4BinPoolManager.TransactOpts, key, params, hookData)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Pause() (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Pause(&_PancakeV4BinPoolManager.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) Pause() (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Pause(&_PancakeV4BinPoolManager.TransactOpts)
}

// SetMaxBinStep is a paid mutator transaction binding the contract method 0x5cf7d255.
//
// Solidity: function setMaxBinStep(uint16 newMaxBinStep) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) SetMaxBinStep(opts *bind.TransactOpts, newMaxBinStep uint16) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "setMaxBinStep", newMaxBinStep)
}

// SetMaxBinStep is a paid mutator transaction binding the contract method 0x5cf7d255.
//
// Solidity: function setMaxBinStep(uint16 newMaxBinStep) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) SetMaxBinStep(newMaxBinStep uint16) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.SetMaxBinStep(&_PancakeV4BinPoolManager.TransactOpts, newMaxBinStep)
}

// SetMaxBinStep is a paid mutator transaction binding the contract method 0x5cf7d255.
//
// Solidity: function setMaxBinStep(uint16 newMaxBinStep) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) SetMaxBinStep(newMaxBinStep uint16) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.SetMaxBinStep(&_PancakeV4BinPoolManager.TransactOpts, newMaxBinStep)
}

// SetMinBinSharesForDonate is a paid mutator transaction binding the contract method 0xc3b226f7.
//
// Solidity: function setMinBinSharesForDonate(uint256 minBinShare) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) SetMinBinSharesForDonate(opts *bind.TransactOpts, minBinShare *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "setMinBinSharesForDonate", minBinShare)
}

// SetMinBinSharesForDonate is a paid mutator transaction binding the contract method 0xc3b226f7.
//
// Solidity: function setMinBinSharesForDonate(uint256 minBinShare) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) SetMinBinSharesForDonate(minBinShare *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.SetMinBinSharesForDonate(&_PancakeV4BinPoolManager.TransactOpts, minBinShare)
}

// SetMinBinSharesForDonate is a paid mutator transaction binding the contract method 0xc3b226f7.
//
// Solidity: function setMinBinSharesForDonate(uint256 minBinShare) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) SetMinBinSharesForDonate(minBinShare *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.SetMinBinSharesForDonate(&_PancakeV4BinPoolManager.TransactOpts, minBinShare)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x81a250a1.
//
// Solidity: function setProtocolFee((address,address,address,address,uint24,bytes32) key, uint24 newProtocolFee) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) SetProtocolFee(opts *bind.TransactOpts, key PoolKey, newProtocolFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "setProtocolFee", key, newProtocolFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x81a250a1.
//
// Solidity: function setProtocolFee((address,address,address,address,uint24,bytes32) key, uint24 newProtocolFee) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) SetProtocolFee(key PoolKey, newProtocolFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.SetProtocolFee(&_PancakeV4BinPoolManager.TransactOpts, key, newProtocolFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x81a250a1.
//
// Solidity: function setProtocolFee((address,address,address,address,uint24,bytes32) key, uint24 newProtocolFee) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) SetProtocolFee(key PoolKey, newProtocolFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.SetProtocolFee(&_PancakeV4BinPoolManager.TransactOpts, key, newProtocolFee)
}

// SetProtocolFeeController is a paid mutator transaction binding the contract method 0x2d771389.
//
// Solidity: function setProtocolFeeController(address controller) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) SetProtocolFeeController(opts *bind.TransactOpts, controller common.Address) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "setProtocolFeeController", controller)
}

// SetProtocolFeeController is a paid mutator transaction binding the contract method 0x2d771389.
//
// Solidity: function setProtocolFeeController(address controller) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) SetProtocolFeeController(controller common.Address) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.SetProtocolFeeController(&_PancakeV4BinPoolManager.TransactOpts, controller)
}

// SetProtocolFeeController is a paid mutator transaction binding the contract method 0x2d771389.
//
// Solidity: function setProtocolFeeController(address controller) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) SetProtocolFeeController(controller common.Address) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.SetProtocolFeeController(&_PancakeV4BinPoolManager.TransactOpts, controller)
}

// Swap is a paid mutator transaction binding the contract method 0x911a63b7.
//
// Solidity: function swap((address,address,address,address,uint24,bytes32) key, bool swapForY, int128 amountSpecified, bytes hookData) returns(int256 delta)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) Swap(opts *bind.TransactOpts, key PoolKey, swapForY bool, amountSpecified *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "swap", key, swapForY, amountSpecified, hookData)
}

// Swap is a paid mutator transaction binding the contract method 0x911a63b7.
//
// Solidity: function swap((address,address,address,address,uint24,bytes32) key, bool swapForY, int128 amountSpecified, bytes hookData) returns(int256 delta)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Swap(key PoolKey, swapForY bool, amountSpecified *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Swap(&_PancakeV4BinPoolManager.TransactOpts, key, swapForY, amountSpecified, hookData)
}

// Swap is a paid mutator transaction binding the contract method 0x911a63b7.
//
// Solidity: function swap((address,address,address,address,uint24,bytes32) key, bool swapForY, int128 amountSpecified, bytes hookData) returns(int256 delta)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) Swap(key PoolKey, swapForY bool, amountSpecified *big.Int, hookData []byte) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Swap(&_PancakeV4BinPoolManager.TransactOpts, key, swapForY, amountSpecified, hookData)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.TransferOwnership(&_PancakeV4BinPoolManager.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.TransferOwnership(&_PancakeV4BinPoolManager.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) Unpause() (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Unpause(&_PancakeV4BinPoolManager.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) Unpause() (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.Unpause(&_PancakeV4BinPoolManager.TransactOpts)
}

// UpdateDynamicLPFee is a paid mutator transaction binding the contract method 0xad4cc2d3.
//
// Solidity: function updateDynamicLPFee((address,address,address,address,uint24,bytes32) key, uint24 newDynamicLPFee) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactor) UpdateDynamicLPFee(opts *bind.TransactOpts, key PoolKey, newDynamicLPFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.contract.Transact(opts, "updateDynamicLPFee", key, newDynamicLPFee)
}

// UpdateDynamicLPFee is a paid mutator transaction binding the contract method 0xad4cc2d3.
//
// Solidity: function updateDynamicLPFee((address,address,address,address,uint24,bytes32) key, uint24 newDynamicLPFee) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerSession) UpdateDynamicLPFee(key PoolKey, newDynamicLPFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.UpdateDynamicLPFee(&_PancakeV4BinPoolManager.TransactOpts, key, newDynamicLPFee)
}

// UpdateDynamicLPFee is a paid mutator transaction binding the contract method 0xad4cc2d3.
//
// Solidity: function updateDynamicLPFee((address,address,address,address,uint24,bytes32) key, uint24 newDynamicLPFee) returns()
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerTransactorSession) UpdateDynamicLPFee(key PoolKey, newDynamicLPFee *big.Int) (*types.Transaction, error) {
	return _PancakeV4BinPoolManager.Contract.UpdateDynamicLPFee(&_PancakeV4BinPoolManager.TransactOpts, key, newDynamicLPFee)
}

// PancakeV4BinPoolManagerBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerBurnIterator struct {
	Event *PancakeV4BinPoolManagerBurn // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerBurn)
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
		it.Event = new(PancakeV4BinPoolManagerBurn)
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
func (it *PancakeV4BinPoolManagerBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerBurn represents a Burn event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerBurn struct {
	Id      [32]byte
	Sender  common.Address
	Ids     []*big.Int
	Salt    [32]byte
	Amounts [][32]byte
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0x16d40aa4e497175b58e47cbf101544758de8c01d92a760c738943044c758df8a.
//
// Solidity: event Burn(bytes32 indexed id, address indexed sender, uint256[] ids, bytes32 salt, bytes32[] amounts)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterBurn(opts *bind.FilterOpts, id [][32]byte, sender []common.Address) (*PancakeV4BinPoolManagerBurnIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "Burn", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerBurnIterator{contract: _PancakeV4BinPoolManager.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0x16d40aa4e497175b58e47cbf101544758de8c01d92a760c738943044c758df8a.
//
// Solidity: event Burn(bytes32 indexed id, address indexed sender, uint256[] ids, bytes32 salt, bytes32[] amounts)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerBurn, id [][32]byte, sender []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "Burn", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerBurn)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0x16d40aa4e497175b58e47cbf101544758de8c01d92a760c738943044c758df8a.
//
// Solidity: event Burn(bytes32 indexed id, address indexed sender, uint256[] ids, bytes32 salt, bytes32[] amounts)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseBurn(log types.Log) (*PancakeV4BinPoolManagerBurn, error) {
	event := new(PancakeV4BinPoolManagerBurn)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerDonateIterator is returned from FilterDonate and is used to iterate over the raw logs and unpacked data for Donate events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerDonateIterator struct {
	Event *PancakeV4BinPoolManagerDonate // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerDonateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerDonate)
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
		it.Event = new(PancakeV4BinPoolManagerDonate)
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
func (it *PancakeV4BinPoolManagerDonateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerDonateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerDonate represents a Donate event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerDonate struct {
	Id      [32]byte
	Sender  common.Address
	Amount0 *big.Int
	Amount1 *big.Int
	BinId   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterDonate is a free log retrieval operation binding the contract event 0xfc18146d5586318640b3febea90b094b834f09982812258534a1c07bdda12954.
//
// Solidity: event Donate(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint24 binId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterDonate(opts *bind.FilterOpts, id [][32]byte, sender []common.Address) (*PancakeV4BinPoolManagerDonateIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "Donate", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerDonateIterator{contract: _PancakeV4BinPoolManager.contract, event: "Donate", logs: logs, sub: sub}, nil
}

// WatchDonate is a free log subscription operation binding the contract event 0xfc18146d5586318640b3febea90b094b834f09982812258534a1c07bdda12954.
//
// Solidity: event Donate(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint24 binId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchDonate(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerDonate, id [][32]byte, sender []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "Donate", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerDonate)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Donate", log); err != nil {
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

// ParseDonate is a log parse operation binding the contract event 0xfc18146d5586318640b3febea90b094b834f09982812258534a1c07bdda12954.
//
// Solidity: event Donate(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint24 binId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseDonate(log types.Log) (*PancakeV4BinPoolManagerDonate, error) {
	event := new(PancakeV4BinPoolManagerDonate)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Donate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerDynamicLPFeeUpdatedIterator is returned from FilterDynamicLPFeeUpdated and is used to iterate over the raw logs and unpacked data for DynamicLPFeeUpdated events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerDynamicLPFeeUpdatedIterator struct {
	Event *PancakeV4BinPoolManagerDynamicLPFeeUpdated // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerDynamicLPFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerDynamicLPFeeUpdated)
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
		it.Event = new(PancakeV4BinPoolManagerDynamicLPFeeUpdated)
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
func (it *PancakeV4BinPoolManagerDynamicLPFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerDynamicLPFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerDynamicLPFeeUpdated represents a DynamicLPFeeUpdated event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerDynamicLPFeeUpdated struct {
	Id           [32]byte
	DynamicLPFee *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterDynamicLPFeeUpdated is a free log retrieval operation binding the contract event 0x14b2b80e0d62303dc85494859f35a84579160aafbd650180ddf526b1ab547bd6.
//
// Solidity: event DynamicLPFeeUpdated(bytes32 indexed id, uint24 dynamicLPFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterDynamicLPFeeUpdated(opts *bind.FilterOpts, id [][32]byte) (*PancakeV4BinPoolManagerDynamicLPFeeUpdatedIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "DynamicLPFeeUpdated", idRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerDynamicLPFeeUpdatedIterator{contract: _PancakeV4BinPoolManager.contract, event: "DynamicLPFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchDynamicLPFeeUpdated is a free log subscription operation binding the contract event 0x14b2b80e0d62303dc85494859f35a84579160aafbd650180ddf526b1ab547bd6.
//
// Solidity: event DynamicLPFeeUpdated(bytes32 indexed id, uint24 dynamicLPFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchDynamicLPFeeUpdated(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerDynamicLPFeeUpdated, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "DynamicLPFeeUpdated", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerDynamicLPFeeUpdated)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "DynamicLPFeeUpdated", log); err != nil {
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
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseDynamicLPFeeUpdated(log types.Log) (*PancakeV4BinPoolManagerDynamicLPFeeUpdated, error) {
	event := new(PancakeV4BinPoolManagerDynamicLPFeeUpdated)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "DynamicLPFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerInitializeIterator is returned from FilterInitialize and is used to iterate over the raw logs and unpacked data for Initialize events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerInitializeIterator struct {
	Event *PancakeV4BinPoolManagerInitialize // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerInitializeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerInitialize)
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
		it.Event = new(PancakeV4BinPoolManagerInitialize)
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
func (it *PancakeV4BinPoolManagerInitializeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerInitializeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerInitialize represents a Initialize event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerInitialize struct {
	Id         [32]byte
	Currency0  common.Address
	Currency1  common.Address
	Hooks      common.Address
	Fee        *big.Int
	Parameters [32]byte
	ActiveId   *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterInitialize is a free log retrieval operation binding the contract event 0xddfde5903015c0eb1671976c6c8f760f1328bec57f15286b6bdab2f955cab9c9.
//
// Solidity: event Initialize(bytes32 indexed id, address indexed currency0, address indexed currency1, address hooks, uint24 fee, bytes32 parameters, uint24 activeId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterInitialize(opts *bind.FilterOpts, id [][32]byte, currency0 []common.Address, currency1 []common.Address) (*PancakeV4BinPoolManagerInitializeIterator, error) {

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

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "Initialize", idRule, currency0Rule, currency1Rule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerInitializeIterator{contract: _PancakeV4BinPoolManager.contract, event: "Initialize", logs: logs, sub: sub}, nil
}

// WatchInitialize is a free log subscription operation binding the contract event 0xddfde5903015c0eb1671976c6c8f760f1328bec57f15286b6bdab2f955cab9c9.
//
// Solidity: event Initialize(bytes32 indexed id, address indexed currency0, address indexed currency1, address hooks, uint24 fee, bytes32 parameters, uint24 activeId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchInitialize(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerInitialize, id [][32]byte, currency0 []common.Address, currency1 []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "Initialize", idRule, currency0Rule, currency1Rule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerInitialize)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Initialize", log); err != nil {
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

// ParseInitialize is a log parse operation binding the contract event 0xddfde5903015c0eb1671976c6c8f760f1328bec57f15286b6bdab2f955cab9c9.
//
// Solidity: event Initialize(bytes32 indexed id, address indexed currency0, address indexed currency1, address hooks, uint24 fee, bytes32 parameters, uint24 activeId)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseInitialize(log types.Log) (*PancakeV4BinPoolManagerInitialize, error) {
	event := new(PancakeV4BinPoolManagerInitialize)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Initialize", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerMintIterator struct {
	Event *PancakeV4BinPoolManagerMint // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerMint)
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
		it.Event = new(PancakeV4BinPoolManagerMint)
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
func (it *PancakeV4BinPoolManagerMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerMint represents a Mint event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerMint struct {
	Id                   [32]byte
	Sender               common.Address
	Ids                  []*big.Int
	Salt                 [32]byte
	Amounts              [][32]byte
	CompositionFeeAmount [32]byte
	FeeAmountToProtocol  [32]byte
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x7b6bc49b385af8644341f07a67cd976bf9daf2bdd5d71668e651a3a792e318e1.
//
// Solidity: event Mint(bytes32 indexed id, address indexed sender, uint256[] ids, bytes32 salt, bytes32[] amounts, bytes32 compositionFeeAmount, bytes32 feeAmountToProtocol)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterMint(opts *bind.FilterOpts, id [][32]byte, sender []common.Address) (*PancakeV4BinPoolManagerMintIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "Mint", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerMintIterator{contract: _PancakeV4BinPoolManager.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x7b6bc49b385af8644341f07a67cd976bf9daf2bdd5d71668e651a3a792e318e1.
//
// Solidity: event Mint(bytes32 indexed id, address indexed sender, uint256[] ids, bytes32 salt, bytes32[] amounts, bytes32 compositionFeeAmount, bytes32 feeAmountToProtocol)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerMint, id [][32]byte, sender []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "Mint", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerMint)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0x7b6bc49b385af8644341f07a67cd976bf9daf2bdd5d71668e651a3a792e318e1.
//
// Solidity: event Mint(bytes32 indexed id, address indexed sender, uint256[] ids, bytes32 salt, bytes32[] amounts, bytes32 compositionFeeAmount, bytes32 feeAmountToProtocol)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseMint(log types.Log) (*PancakeV4BinPoolManagerMint, error) {
	event := new(PancakeV4BinPoolManagerMint)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerOwnershipTransferredIterator struct {
	Event *PancakeV4BinPoolManagerOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerOwnershipTransferred)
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
		it.Event = new(PancakeV4BinPoolManagerOwnershipTransferred)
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
func (it *PancakeV4BinPoolManagerOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerOwnershipTransferred represents a OwnershipTransferred event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PancakeV4BinPoolManagerOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerOwnershipTransferredIterator{contract: _PancakeV4BinPoolManager.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerOwnershipTransferred)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseOwnershipTransferred(log types.Log) (*PancakeV4BinPoolManagerOwnershipTransferred, error) {
	event := new(PancakeV4BinPoolManagerOwnershipTransferred)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerPausedIterator struct {
	Event *PancakeV4BinPoolManagerPaused // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerPaused)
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
		it.Event = new(PancakeV4BinPoolManagerPaused)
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
func (it *PancakeV4BinPoolManagerPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerPaused represents a Paused event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterPaused(opts *bind.FilterOpts) (*PancakeV4BinPoolManagerPausedIterator, error) {

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerPausedIterator{contract: _PancakeV4BinPoolManager.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerPaused) (event.Subscription, error) {

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerPaused)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParsePaused(log types.Log) (*PancakeV4BinPoolManagerPaused, error) {
	event := new(PancakeV4BinPoolManagerPaused)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerProtocolFeeControllerUpdatedIterator is returned from FilterProtocolFeeControllerUpdated and is used to iterate over the raw logs and unpacked data for ProtocolFeeControllerUpdated events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerProtocolFeeControllerUpdatedIterator struct {
	Event *PancakeV4BinPoolManagerProtocolFeeControllerUpdated // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerProtocolFeeControllerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerProtocolFeeControllerUpdated)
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
		it.Event = new(PancakeV4BinPoolManagerProtocolFeeControllerUpdated)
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
func (it *PancakeV4BinPoolManagerProtocolFeeControllerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerProtocolFeeControllerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerProtocolFeeControllerUpdated represents a ProtocolFeeControllerUpdated event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerProtocolFeeControllerUpdated struct {
	ProtocolFeeController common.Address
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeControllerUpdated is a free log retrieval operation binding the contract event 0xb4bd8ef53df690b9943d3318996006dbb82a25f54719d8c8035b516a2a5b8acc.
//
// Solidity: event ProtocolFeeControllerUpdated(address indexed protocolFeeController)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterProtocolFeeControllerUpdated(opts *bind.FilterOpts, protocolFeeController []common.Address) (*PancakeV4BinPoolManagerProtocolFeeControllerUpdatedIterator, error) {

	var protocolFeeControllerRule []interface{}
	for _, protocolFeeControllerItem := range protocolFeeController {
		protocolFeeControllerRule = append(protocolFeeControllerRule, protocolFeeControllerItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "ProtocolFeeControllerUpdated", protocolFeeControllerRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerProtocolFeeControllerUpdatedIterator{contract: _PancakeV4BinPoolManager.contract, event: "ProtocolFeeControllerUpdated", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeControllerUpdated is a free log subscription operation binding the contract event 0xb4bd8ef53df690b9943d3318996006dbb82a25f54719d8c8035b516a2a5b8acc.
//
// Solidity: event ProtocolFeeControllerUpdated(address indexed protocolFeeController)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchProtocolFeeControllerUpdated(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerProtocolFeeControllerUpdated, protocolFeeController []common.Address) (event.Subscription, error) {

	var protocolFeeControllerRule []interface{}
	for _, protocolFeeControllerItem := range protocolFeeController {
		protocolFeeControllerRule = append(protocolFeeControllerRule, protocolFeeControllerItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "ProtocolFeeControllerUpdated", protocolFeeControllerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerProtocolFeeControllerUpdated)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "ProtocolFeeControllerUpdated", log); err != nil {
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
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseProtocolFeeControllerUpdated(log types.Log) (*PancakeV4BinPoolManagerProtocolFeeControllerUpdated, error) {
	event := new(PancakeV4BinPoolManagerProtocolFeeControllerUpdated)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "ProtocolFeeControllerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerProtocolFeeUpdatedIterator is returned from FilterProtocolFeeUpdated and is used to iterate over the raw logs and unpacked data for ProtocolFeeUpdated events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerProtocolFeeUpdatedIterator struct {
	Event *PancakeV4BinPoolManagerProtocolFeeUpdated // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerProtocolFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerProtocolFeeUpdated)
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
		it.Event = new(PancakeV4BinPoolManagerProtocolFeeUpdated)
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
func (it *PancakeV4BinPoolManagerProtocolFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerProtocolFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerProtocolFeeUpdated represents a ProtocolFeeUpdated event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerProtocolFeeUpdated struct {
	Id          [32]byte
	ProtocolFee *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeUpdated is a free log retrieval operation binding the contract event 0xe9c42593e71f84403b84352cd168d693e2c9fcd1fdbcc3feb21d92b43e6696f9.
//
// Solidity: event ProtocolFeeUpdated(bytes32 indexed id, uint24 protocolFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterProtocolFeeUpdated(opts *bind.FilterOpts, id [][32]byte) (*PancakeV4BinPoolManagerProtocolFeeUpdatedIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "ProtocolFeeUpdated", idRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerProtocolFeeUpdatedIterator{contract: _PancakeV4BinPoolManager.contract, event: "ProtocolFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeUpdated is a free log subscription operation binding the contract event 0xe9c42593e71f84403b84352cd168d693e2c9fcd1fdbcc3feb21d92b43e6696f9.
//
// Solidity: event ProtocolFeeUpdated(bytes32 indexed id, uint24 protocolFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchProtocolFeeUpdated(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerProtocolFeeUpdated, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "ProtocolFeeUpdated", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerProtocolFeeUpdated)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "ProtocolFeeUpdated", log); err != nil {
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
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseProtocolFeeUpdated(log types.Log) (*PancakeV4BinPoolManagerProtocolFeeUpdated, error) {
	event := new(PancakeV4BinPoolManagerProtocolFeeUpdated)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "ProtocolFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerSetMaxBinStepIterator is returned from FilterSetMaxBinStep and is used to iterate over the raw logs and unpacked data for SetMaxBinStep events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerSetMaxBinStepIterator struct {
	Event *PancakeV4BinPoolManagerSetMaxBinStep // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerSetMaxBinStepIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerSetMaxBinStep)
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
		it.Event = new(PancakeV4BinPoolManagerSetMaxBinStep)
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
func (it *PancakeV4BinPoolManagerSetMaxBinStepIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerSetMaxBinStepIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerSetMaxBinStep represents a SetMaxBinStep event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerSetMaxBinStep struct {
	MaxBinStep uint16
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSetMaxBinStep is a free log retrieval operation binding the contract event 0x02172f85720dcdece86093a50de7b9578583a2b7a567992be89d92868feba494.
//
// Solidity: event SetMaxBinStep(uint16 maxBinStep)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterSetMaxBinStep(opts *bind.FilterOpts) (*PancakeV4BinPoolManagerSetMaxBinStepIterator, error) {

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "SetMaxBinStep")
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerSetMaxBinStepIterator{contract: _PancakeV4BinPoolManager.contract, event: "SetMaxBinStep", logs: logs, sub: sub}, nil
}

// WatchSetMaxBinStep is a free log subscription operation binding the contract event 0x02172f85720dcdece86093a50de7b9578583a2b7a567992be89d92868feba494.
//
// Solidity: event SetMaxBinStep(uint16 maxBinStep)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchSetMaxBinStep(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerSetMaxBinStep) (event.Subscription, error) {

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "SetMaxBinStep")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerSetMaxBinStep)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "SetMaxBinStep", log); err != nil {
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

// ParseSetMaxBinStep is a log parse operation binding the contract event 0x02172f85720dcdece86093a50de7b9578583a2b7a567992be89d92868feba494.
//
// Solidity: event SetMaxBinStep(uint16 maxBinStep)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseSetMaxBinStep(log types.Log) (*PancakeV4BinPoolManagerSetMaxBinStep, error) {
	event := new(PancakeV4BinPoolManagerSetMaxBinStep)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "SetMaxBinStep", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerSetMinBinSharesForDonateIterator is returned from FilterSetMinBinSharesForDonate and is used to iterate over the raw logs and unpacked data for SetMinBinSharesForDonate events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerSetMinBinSharesForDonateIterator struct {
	Event *PancakeV4BinPoolManagerSetMinBinSharesForDonate // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerSetMinBinSharesForDonateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerSetMinBinSharesForDonate)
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
		it.Event = new(PancakeV4BinPoolManagerSetMinBinSharesForDonate)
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
func (it *PancakeV4BinPoolManagerSetMinBinSharesForDonateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerSetMinBinSharesForDonateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerSetMinBinSharesForDonate represents a SetMinBinSharesForDonate event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerSetMinBinSharesForDonate struct {
	MinLiquidity *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSetMinBinSharesForDonate is a free log retrieval operation binding the contract event 0xd752b38d4cbf2c0d2ceecee3d2f43840ec77bd9cde6b733b94cc065bdab931a3.
//
// Solidity: event SetMinBinSharesForDonate(uint256 minLiquidity)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterSetMinBinSharesForDonate(opts *bind.FilterOpts) (*PancakeV4BinPoolManagerSetMinBinSharesForDonateIterator, error) {

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "SetMinBinSharesForDonate")
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerSetMinBinSharesForDonateIterator{contract: _PancakeV4BinPoolManager.contract, event: "SetMinBinSharesForDonate", logs: logs, sub: sub}, nil
}

// WatchSetMinBinSharesForDonate is a free log subscription operation binding the contract event 0xd752b38d4cbf2c0d2ceecee3d2f43840ec77bd9cde6b733b94cc065bdab931a3.
//
// Solidity: event SetMinBinSharesForDonate(uint256 minLiquidity)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchSetMinBinSharesForDonate(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerSetMinBinSharesForDonate) (event.Subscription, error) {

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "SetMinBinSharesForDonate")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerSetMinBinSharesForDonate)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "SetMinBinSharesForDonate", log); err != nil {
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

// ParseSetMinBinSharesForDonate is a log parse operation binding the contract event 0xd752b38d4cbf2c0d2ceecee3d2f43840ec77bd9cde6b733b94cc065bdab931a3.
//
// Solidity: event SetMinBinSharesForDonate(uint256 minLiquidity)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseSetMinBinSharesForDonate(log types.Log) (*PancakeV4BinPoolManagerSetMinBinSharesForDonate, error) {
	event := new(PancakeV4BinPoolManagerSetMinBinSharesForDonate)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "SetMinBinSharesForDonate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerSwapIterator struct {
	Event *PancakeV4BinPoolManagerSwap // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerSwap)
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
		it.Event = new(PancakeV4BinPoolManagerSwap)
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
func (it *PancakeV4BinPoolManagerSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerSwap represents a Swap event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerSwap struct {
	Id          [32]byte
	Sender      common.Address
	Amount0     *big.Int
	Amount1     *big.Int
	ActiveId    *big.Int
	Fee         *big.Int
	ProtocolFee uint16
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x3e8aae37f890eb1f9d63dd4d2062f3f0be757848a0f0760e4f3e53dad556e861.
//
// Solidity: event Swap(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint24 activeId, uint24 fee, uint16 protocolFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterSwap(opts *bind.FilterOpts, id [][32]byte, sender []common.Address) (*PancakeV4BinPoolManagerSwapIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "Swap", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerSwapIterator{contract: _PancakeV4BinPoolManager.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x3e8aae37f890eb1f9d63dd4d2062f3f0be757848a0f0760e4f3e53dad556e861.
//
// Solidity: event Swap(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint24 activeId, uint24 fee, uint16 protocolFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerSwap, id [][32]byte, sender []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "Swap", idRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerSwap)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x3e8aae37f890eb1f9d63dd4d2062f3f0be757848a0f0760e4f3e53dad556e861.
//
// Solidity: event Swap(bytes32 indexed id, address indexed sender, int128 amount0, int128 amount1, uint24 activeId, uint24 fee, uint16 protocolFee)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseSwap(log types.Log) (*PancakeV4BinPoolManagerSwap, error) {
	event := new(PancakeV4BinPoolManagerSwap)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PancakeV4BinPoolManagerUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerUnpausedIterator struct {
	Event *PancakeV4BinPoolManagerUnpaused // Event containing the contract specifics and raw log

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
func (it *PancakeV4BinPoolManagerUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PancakeV4BinPoolManagerUnpaused)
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
		it.Event = new(PancakeV4BinPoolManagerUnpaused)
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
func (it *PancakeV4BinPoolManagerUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PancakeV4BinPoolManagerUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PancakeV4BinPoolManagerUnpaused represents a Unpaused event raised by the PancakeV4BinPoolManager contract.
type PancakeV4BinPoolManagerUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) FilterUnpaused(opts *bind.FilterOpts) (*PancakeV4BinPoolManagerUnpausedIterator, error) {

	logs, sub, err := _PancakeV4BinPoolManager.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &PancakeV4BinPoolManagerUnpausedIterator{contract: _PancakeV4BinPoolManager.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *PancakeV4BinPoolManagerUnpaused) (event.Subscription, error) {

	logs, sub, err := _PancakeV4BinPoolManager.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PancakeV4BinPoolManagerUnpaused)
				if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_PancakeV4BinPoolManager *PancakeV4BinPoolManagerFilterer) ParseUnpaused(log types.Log) (*PancakeV4BinPoolManagerUnpaused, error) {
	event := new(PancakeV4BinPoolManagerUnpaused)
	if err := _PancakeV4BinPoolManager.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
