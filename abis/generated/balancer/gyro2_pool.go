// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package balancer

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

// ExtensibleWeightedPool2TokensNewPoolParams is an auto generated low-level Go binding around an user-defined struct.
type ExtensibleWeightedPool2TokensNewPoolParams struct {
	Vault                common.Address
	Name                 string
	Symbol               string
	Token0               common.Address
	Token1               common.Address
	SwapFeePercentage    *big.Int
	PauseWindowDuration  *big.Int
	BufferPeriodDuration *big.Int
	OracleEnabled        bool
	Owner                common.Address
}

// Gyro2CLPPoolGyroParams is an auto generated low-level Go binding around an user-defined struct.
type Gyro2CLPPoolGyroParams struct {
	BaseParams   ExtensibleWeightedPool2TokensNewPoolParams
	SqrtAlpha    *big.Int
	SqrtBeta     *big.Int
	CapManager   common.Address
	CapParams    ICappedLiquidityCapParams
	PauseManager common.Address
}

// Gyro2CLPPoolImmutableData is an auto generated low-level Go binding around an user-defined struct.
type Gyro2CLPPoolImmutableData struct {
	Tokens                []common.Address
	DecimalScalingFactors []*big.Int
	SqrtAlpha             *big.Int
	SqrtBeta              *big.Int
}

// ICappedLiquidityCapParams is an auto generated low-level Go binding around an user-defined struct.
type ICappedLiquidityCapParams struct {
	CapEnabled    bool
	PerAddressCap *big.Int
	GlobalCap     *big.Int
}

// IPoolSwapStructsSwapRequest is an auto generated low-level Go binding around an user-defined struct.
type IPoolSwapStructsSwapRequest struct {
	Kind            uint8
	TokenIn         common.Address
	TokenOut        common.Address
	Amount          *big.Int
	PoolId          [32]byte
	LastChangeBlock *big.Int
	From            common.Address
	To              common.Address
	UserData        []byte
}

// BalancerV2Gyro2PoolMetaData contains all meta data concerning the BalancerV2Gyro2Pool contract.
var BalancerV2Gyro2PoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"contractIERC20\",\"name\":\"token0\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"token1\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodDuration\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"oracleEnabled\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"internalType\":\"structExtensibleWeightedPool2Tokens.NewPoolParams\",\"name\":\"baseParams\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"sqrtAlpha\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sqrtBeta\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"capManager\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"capEnabled\",\"type\":\"bool\"},{\"internalType\":\"uint120\",\"name\":\"perAddressCap\",\"type\":\"uint120\"},{\"internalType\":\"uint128\",\"name\":\"globalCap\",\"type\":\"uint128\"}],\"internalType\":\"structICappedLiquidity.CapParams\",\"name\":\"capParams\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"pauseManager\",\"type\":\"address\"}],\"internalType\":\"structGyro2CLPPool.GyroParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"configAddress\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"capManager\",\"type\":\"address\"}],\"name\":\"CapManagerUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"capEnabled\",\"type\":\"bool\"},{\"internalType\":\"uint120\",\"name\":\"perAddressCap\",\"type\":\"uint120\"},{\"internalType\":\"uint128\",\"name\":\"globalCap\",\"type\":\"uint128\"}],\"indexed\":false,\"internalType\":\"structICappedLiquidity.CapParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"CapParamsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"OracleEnabledChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldPauseManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newPauseManager\",\"type\":\"address\"}],\"name\":\"PauseManagerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"PausedLocally\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"PausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"SwapFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"UnpausedLocally\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"balanceTokenIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"balanceTokenOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"tokenInIsToken0\",\"type\":\"bool\"}],\"name\":\"calculateCurrentValues\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"currentInvariant\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"virtualParamIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"virtualParamOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"capManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"capParams\",\"outputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"capEnabled\",\"type\":\"bool\"},{\"internalType\":\"uint120\",\"name\":\"perAddressCap\",\"type\":\"uint120\"},{\"internalType\":\"uint128\",\"name\":\"globalCap\",\"type\":\"uint128\"}],\"internalType\":\"structICappedLiquidity.CapParams\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_pauseManager\",\"type\":\"address\"}],\"name\":\"changePauseManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endIndex\",\"type\":\"uint256\"}],\"name\":\"dirtyUninitializedOracleSamples\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"getActionId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getInvariant\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLargestSafeQueryWindow\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastInvariant\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumIPriceOracle.Variable\",\"name\":\"variable\",\"type\":\"uint8\"}],\"name\":\"getLatest\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMiscData\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"logInvariant\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"logTotalSupply\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"oracleSampleCreationTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oracleIndex\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"oracleEnabled\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNormalizedWeights\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPausedState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodEndTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getSample\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"logPairPrice\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"accLogPairPrice\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"logBptPrice\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"accLogBptPrice\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"logInvariant\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"accLogInvariant\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSqrtParameters\",\"outputs\":[{\"internalType\":\"uint256[2]\",\"name\":\"\",\"type\":\"uint256[2]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSwapFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalSamples\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVirtualParameters\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"virtualParams\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"gyroConfig\",\"outputs\":[{\"internalType\":\"contractIGyroConfig\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onExitPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onJoinPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"dueProtocolFeeAmounts\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumIVault.SwapKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structIPoolSwapStructs.SwapRequest\",\"name\":\"request\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"balanceTokenIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"balanceTokenOut\",\"type\":\"uint256\"}],\"name\":\"onSwap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauseManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryExit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryJoin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_capManager\",\"type\":\"address\"}],\"name\":\"setCapManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"capEnabled\",\"type\":\"bool\"},{\"internalType\":\"uint120\",\"name\":\"perAddressCap\",\"type\":\"uint120\"},{\"internalType\":\"uint128\",\"name\":\"globalCap\",\"type\":\"uint128\"}],\"internalType\":\"structICappedLiquidity.CapParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"setCapParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"setSwapFeePercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getGyro2CLPPoolImmutableData\",\"outputs\":[{\"components\":[{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"decimalScalingFactors\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"sqrtAlpha\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"sqrtBeta\",\"type\":\"uint256\"}],\"internalType\":\"structGyro2CLPPoolImmutableData\",\"name\":\"data\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// BalancerV2Gyro2PoolABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV2Gyro2PoolMetaData.ABI instead.
var BalancerV2Gyro2PoolABI = BalancerV2Gyro2PoolMetaData.ABI

// BalancerV2Gyro2Pool is an auto generated Go binding around an Ethereum contract.
type BalancerV2Gyro2Pool struct {
	BalancerV2Gyro2PoolCaller     // Read-only binding to the contract
	BalancerV2Gyro2PoolTransactor // Write-only binding to the contract
	BalancerV2Gyro2PoolFilterer   // Log filterer for contract events
}

// BalancerV2Gyro2PoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV2Gyro2PoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2Gyro2PoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV2Gyro2PoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2Gyro2PoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV2Gyro2PoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2Gyro2PoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV2Gyro2PoolSession struct {
	Contract     *BalancerV2Gyro2Pool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// BalancerV2Gyro2PoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV2Gyro2PoolCallerSession struct {
	Contract *BalancerV2Gyro2PoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// BalancerV2Gyro2PoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV2Gyro2PoolTransactorSession struct {
	Contract     *BalancerV2Gyro2PoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// BalancerV2Gyro2PoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV2Gyro2PoolRaw struct {
	Contract *BalancerV2Gyro2Pool // Generic contract binding to access the raw methods on
}

// BalancerV2Gyro2PoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV2Gyro2PoolCallerRaw struct {
	Contract *BalancerV2Gyro2PoolCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV2Gyro2PoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV2Gyro2PoolTransactorRaw struct {
	Contract *BalancerV2Gyro2PoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV2Gyro2Pool creates a new instance of BalancerV2Gyro2Pool, bound to a specific deployed contract.
func NewBalancerV2Gyro2Pool(address common.Address, backend bind.ContractBackend) (*BalancerV2Gyro2Pool, error) {
	contract, err := bindBalancerV2Gyro2Pool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2Pool{BalancerV2Gyro2PoolCaller: BalancerV2Gyro2PoolCaller{contract: contract}, BalancerV2Gyro2PoolTransactor: BalancerV2Gyro2PoolTransactor{contract: contract}, BalancerV2Gyro2PoolFilterer: BalancerV2Gyro2PoolFilterer{contract: contract}}, nil
}

// NewBalancerV2Gyro2PoolCaller creates a new read-only instance of BalancerV2Gyro2Pool, bound to a specific deployed contract.
func NewBalancerV2Gyro2PoolCaller(address common.Address, caller bind.ContractCaller) (*BalancerV2Gyro2PoolCaller, error) {
	contract, err := bindBalancerV2Gyro2Pool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolCaller{contract: contract}, nil
}

// NewBalancerV2Gyro2PoolTransactor creates a new write-only instance of BalancerV2Gyro2Pool, bound to a specific deployed contract.
func NewBalancerV2Gyro2PoolTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV2Gyro2PoolTransactor, error) {
	contract, err := bindBalancerV2Gyro2Pool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolTransactor{contract: contract}, nil
}

// NewBalancerV2Gyro2PoolFilterer creates a new log filterer instance of BalancerV2Gyro2Pool, bound to a specific deployed contract.
func NewBalancerV2Gyro2PoolFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV2Gyro2PoolFilterer, error) {
	contract, err := bindBalancerV2Gyro2Pool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolFilterer{contract: contract}, nil
}

// bindBalancerV2Gyro2Pool binds a generic wrapper to an already deployed contract.
func bindBalancerV2Gyro2Pool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV2Gyro2PoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2Gyro2Pool.Contract.BalancerV2Gyro2PoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.BalancerV2Gyro2PoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.BalancerV2Gyro2PoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2Gyro2Pool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2Gyro2Pool.Contract.DOMAINSEPARATOR(&_BalancerV2Gyro2Pool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2Gyro2Pool.Contract.DOMAINSEPARATOR(&_BalancerV2Gyro2Pool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.Allowance(&_BalancerV2Gyro2Pool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.Allowance(&_BalancerV2Gyro2Pool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.BalanceOf(&_BalancerV2Gyro2Pool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.BalanceOf(&_BalancerV2Gyro2Pool.CallOpts, account)
}

// CalculateCurrentValues is a free data retrieval call binding the contract method 0x3c4dd5bb.
//
// Solidity: function calculateCurrentValues(uint256 balanceTokenIn, uint256 balanceTokenOut, bool tokenInIsToken0) view returns(uint256 currentInvariant, uint256 virtualParamIn, uint256 virtualParamOut)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) CalculateCurrentValues(opts *bind.CallOpts, balanceTokenIn *big.Int, balanceTokenOut *big.Int, tokenInIsToken0 bool) (struct {
	CurrentInvariant *big.Int
	VirtualParamIn   *big.Int
	VirtualParamOut  *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "calculateCurrentValues", balanceTokenIn, balanceTokenOut, tokenInIsToken0)

	outstruct := new(struct {
		CurrentInvariant *big.Int
		VirtualParamIn   *big.Int
		VirtualParamOut  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.CurrentInvariant = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.VirtualParamIn = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.VirtualParamOut = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// CalculateCurrentValues is a free data retrieval call binding the contract method 0x3c4dd5bb.
//
// Solidity: function calculateCurrentValues(uint256 balanceTokenIn, uint256 balanceTokenOut, bool tokenInIsToken0) view returns(uint256 currentInvariant, uint256 virtualParamIn, uint256 virtualParamOut)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) CalculateCurrentValues(balanceTokenIn *big.Int, balanceTokenOut *big.Int, tokenInIsToken0 bool) (struct {
	CurrentInvariant *big.Int
	VirtualParamIn   *big.Int
	VirtualParamOut  *big.Int
}, error) {
	return _BalancerV2Gyro2Pool.Contract.CalculateCurrentValues(&_BalancerV2Gyro2Pool.CallOpts, balanceTokenIn, balanceTokenOut, tokenInIsToken0)
}

// CalculateCurrentValues is a free data retrieval call binding the contract method 0x3c4dd5bb.
//
// Solidity: function calculateCurrentValues(uint256 balanceTokenIn, uint256 balanceTokenOut, bool tokenInIsToken0) view returns(uint256 currentInvariant, uint256 virtualParamIn, uint256 virtualParamOut)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) CalculateCurrentValues(balanceTokenIn *big.Int, balanceTokenOut *big.Int, tokenInIsToken0 bool) (struct {
	CurrentInvariant *big.Int
	VirtualParamIn   *big.Int
	VirtualParamOut  *big.Int
}, error) {
	return _BalancerV2Gyro2Pool.Contract.CalculateCurrentValues(&_BalancerV2Gyro2Pool.CallOpts, balanceTokenIn, balanceTokenOut, tokenInIsToken0)
}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) CapManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "capManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) CapManager() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.CapManager(&_BalancerV2Gyro2Pool.CallOpts)
}

// CapManager is a free data retrieval call binding the contract method 0x6d785a87.
//
// Solidity: function capManager() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) CapManager() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.CapManager(&_BalancerV2Gyro2Pool.CallOpts)
}

// CapParams is a free data retrieval call binding the contract method 0x3aeae0d3.
//
// Solidity: function capParams() view returns((bool,uint120,uint128))
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) CapParams(opts *bind.CallOpts) (ICappedLiquidityCapParams, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "capParams")

	if err != nil {
		return *new(ICappedLiquidityCapParams), err
	}

	out0 := *abi.ConvertType(out[0], new(ICappedLiquidityCapParams)).(*ICappedLiquidityCapParams)

	return out0, err

}

// CapParams is a free data retrieval call binding the contract method 0x3aeae0d3.
//
// Solidity: function capParams() view returns((bool,uint120,uint128))
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) CapParams() (ICappedLiquidityCapParams, error) {
	return _BalancerV2Gyro2Pool.Contract.CapParams(&_BalancerV2Gyro2Pool.CallOpts)
}

// CapParams is a free data retrieval call binding the contract method 0x3aeae0d3.
//
// Solidity: function capParams() view returns((bool,uint120,uint128))
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) CapParams() (ICappedLiquidityCapParams, error) {
	return _BalancerV2Gyro2Pool.Contract.CapParams(&_BalancerV2Gyro2Pool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Decimals() (uint8, error) {
	return _BalancerV2Gyro2Pool.Contract.Decimals(&_BalancerV2Gyro2Pool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) Decimals() (uint8, error) {
	return _BalancerV2Gyro2Pool.Contract.Decimals(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetActionId(opts *bind.CallOpts, selector [4]byte) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getActionId", selector)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2Gyro2Pool.Contract.GetActionId(&_BalancerV2Gyro2Pool.CallOpts, selector)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2Gyro2Pool.Contract.GetActionId(&_BalancerV2Gyro2Pool.CallOpts, selector)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.GetAuthorizer(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.GetAuthorizer(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetGyro2CLPPoolImmutableData is a free data retrieval call binding the contract method 0x7e148d61.
//
// Solidity: function getGyro2CLPPoolImmutableData() view returns((address[],uint256[],uint256,uint256) data)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetGyro2CLPPoolImmutableData(opts *bind.CallOpts) (Gyro2CLPPoolImmutableData, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getGyro2CLPPoolImmutableData")

	if err != nil {
		return *new(Gyro2CLPPoolImmutableData), err
	}

	out0 := *abi.ConvertType(out[0], new(Gyro2CLPPoolImmutableData)).(*Gyro2CLPPoolImmutableData)

	return out0, err

}

// GetGyro2CLPPoolImmutableData is a free data retrieval call binding the contract method 0x7e148d61.
//
// Solidity: function getGyro2CLPPoolImmutableData() view returns((address[],uint256[],uint256,uint256) data)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetGyro2CLPPoolImmutableData() (Gyro2CLPPoolImmutableData, error) {
	return _BalancerV2Gyro2Pool.Contract.GetGyro2CLPPoolImmutableData(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetGyro2CLPPoolImmutableData is a free data retrieval call binding the contract method 0x7e148d61.
//
// Solidity: function getGyro2CLPPoolImmutableData() view returns((address[],uint256[],uint256,uint256) data)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetGyro2CLPPoolImmutableData() (Gyro2CLPPoolImmutableData, error) {
	return _BalancerV2Gyro2Pool.Contract.GetGyro2CLPPoolImmutableData(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetInvariant(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getInvariant")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetInvariant() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetInvariant(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetInvariant is a free data retrieval call binding the contract method 0xc0ff1a15.
//
// Solidity: function getInvariant() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetInvariant() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetInvariant(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetLargestSafeQueryWindow is a free data retrieval call binding the contract method 0xffd088eb.
//
// Solidity: function getLargestSafeQueryWindow() pure returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetLargestSafeQueryWindow(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getLargestSafeQueryWindow")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLargestSafeQueryWindow is a free data retrieval call binding the contract method 0xffd088eb.
//
// Solidity: function getLargestSafeQueryWindow() pure returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetLargestSafeQueryWindow() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetLargestSafeQueryWindow(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetLargestSafeQueryWindow is a free data retrieval call binding the contract method 0xffd088eb.
//
// Solidity: function getLargestSafeQueryWindow() pure returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetLargestSafeQueryWindow() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetLargestSafeQueryWindow(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetLastInvariant(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getLastInvariant")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetLastInvariant() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetLastInvariant(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetLastInvariant() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetLastInvariant(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetLatest is a free data retrieval call binding the contract method 0xb10be739.
//
// Solidity: function getLatest(uint8 variable) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetLatest(opts *bind.CallOpts, variable uint8) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getLatest", variable)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLatest is a free data retrieval call binding the contract method 0xb10be739.
//
// Solidity: function getLatest(uint8 variable) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetLatest(variable uint8) (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetLatest(&_BalancerV2Gyro2Pool.CallOpts, variable)
}

// GetLatest is a free data retrieval call binding the contract method 0xb10be739.
//
// Solidity: function getLatest(uint8 variable) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetLatest(variable uint8) (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetLatest(&_BalancerV2Gyro2Pool.CallOpts, variable)
}

// GetMiscData is a free data retrieval call binding the contract method 0x4a6b0b15.
//
// Solidity: function getMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled, uint256 swapFeePercentage)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetMiscData(opts *bind.CallOpts) (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
	SwapFeePercentage             *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getMiscData")

	outstruct := new(struct {
		LogInvariant                  *big.Int
		LogTotalSupply                *big.Int
		OracleSampleCreationTimestamp *big.Int
		OracleIndex                   *big.Int
		OracleEnabled                 bool
		SwapFeePercentage             *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LogInvariant = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LogTotalSupply = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.OracleSampleCreationTimestamp = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.OracleIndex = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.OracleEnabled = *abi.ConvertType(out[4], new(bool)).(*bool)
	outstruct.SwapFeePercentage = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetMiscData is a free data retrieval call binding the contract method 0x4a6b0b15.
//
// Solidity: function getMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled, uint256 swapFeePercentage)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetMiscData() (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
	SwapFeePercentage             *big.Int
}, error) {
	return _BalancerV2Gyro2Pool.Contract.GetMiscData(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetMiscData is a free data retrieval call binding the contract method 0x4a6b0b15.
//
// Solidity: function getMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled, uint256 swapFeePercentage)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetMiscData() (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
	SwapFeePercentage             *big.Int
}, error) {
	return _BalancerV2Gyro2Pool.Contract.GetMiscData(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetNormalizedWeights(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getNormalizedWeights")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetNormalizedWeights() ([]*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetNormalizedWeights(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetNormalizedWeights is a free data retrieval call binding the contract method 0xf89f27ed.
//
// Solidity: function getNormalizedWeights() view returns(uint256[])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetNormalizedWeights() ([]*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetNormalizedWeights(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetOwner() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.GetOwner(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetOwner() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.GetOwner(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetPausedState(opts *bind.CallOpts) (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getPausedState")

	outstruct := new(struct {
		Paused              bool
		PauseWindowEndTime  *big.Int
		BufferPeriodEndTime *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Paused = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.PauseWindowEndTime = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BufferPeriodEndTime = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2Gyro2Pool.Contract.GetPausedState(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2Gyro2Pool.Contract.GetPausedState(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetPoolId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getPoolId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2Gyro2Pool.Contract.GetPoolId(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2Gyro2Pool.Contract.GetPoolId(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetRate() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetRate(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetRate() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetRate(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetSample is a free data retrieval call binding the contract method 0x60d1507c.
//
// Solidity: function getSample(uint256 index) view returns(int256 logPairPrice, int256 accLogPairPrice, int256 logBptPrice, int256 accLogBptPrice, int256 logInvariant, int256 accLogInvariant, uint256 timestamp)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetSample(opts *bind.CallOpts, index *big.Int) (struct {
	LogPairPrice    *big.Int
	AccLogPairPrice *big.Int
	LogBptPrice     *big.Int
	AccLogBptPrice  *big.Int
	LogInvariant    *big.Int
	AccLogInvariant *big.Int
	Timestamp       *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getSample", index)

	outstruct := new(struct {
		LogPairPrice    *big.Int
		AccLogPairPrice *big.Int
		LogBptPrice     *big.Int
		AccLogBptPrice  *big.Int
		LogInvariant    *big.Int
		AccLogInvariant *big.Int
		Timestamp       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LogPairPrice = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.AccLogPairPrice = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.LogBptPrice = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.AccLogBptPrice = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.LogInvariant = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.AccLogInvariant = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.Timestamp = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetSample is a free data retrieval call binding the contract method 0x60d1507c.
//
// Solidity: function getSample(uint256 index) view returns(int256 logPairPrice, int256 accLogPairPrice, int256 logBptPrice, int256 accLogBptPrice, int256 logInvariant, int256 accLogInvariant, uint256 timestamp)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetSample(index *big.Int) (struct {
	LogPairPrice    *big.Int
	AccLogPairPrice *big.Int
	LogBptPrice     *big.Int
	AccLogBptPrice  *big.Int
	LogInvariant    *big.Int
	AccLogInvariant *big.Int
	Timestamp       *big.Int
}, error) {
	return _BalancerV2Gyro2Pool.Contract.GetSample(&_BalancerV2Gyro2Pool.CallOpts, index)
}

// GetSample is a free data retrieval call binding the contract method 0x60d1507c.
//
// Solidity: function getSample(uint256 index) view returns(int256 logPairPrice, int256 accLogPairPrice, int256 logBptPrice, int256 accLogBptPrice, int256 logInvariant, int256 accLogInvariant, uint256 timestamp)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetSample(index *big.Int) (struct {
	LogPairPrice    *big.Int
	AccLogPairPrice *big.Int
	LogBptPrice     *big.Int
	AccLogBptPrice  *big.Int
	LogInvariant    *big.Int
	AccLogInvariant *big.Int
	Timestamp       *big.Int
}, error) {
	return _BalancerV2Gyro2Pool.Contract.GetSample(&_BalancerV2Gyro2Pool.CallOpts, index)
}

// GetSqrtParameters is a free data retrieval call binding the contract method 0x707dcd1e.
//
// Solidity: function getSqrtParameters() view returns(uint256[2])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetSqrtParameters(opts *bind.CallOpts) ([2]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getSqrtParameters")

	if err != nil {
		return *new([2]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([2]*big.Int)).(*[2]*big.Int)

	return out0, err

}

// GetSqrtParameters is a free data retrieval call binding the contract method 0x707dcd1e.
//
// Solidity: function getSqrtParameters() view returns(uint256[2])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetSqrtParameters() ([2]*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetSqrtParameters(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetSqrtParameters is a free data retrieval call binding the contract method 0x707dcd1e.
//
// Solidity: function getSqrtParameters() view returns(uint256[2])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetSqrtParameters() ([2]*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetSqrtParameters(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetSwapFeePercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getSwapFeePercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetSwapFeePercentage(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetSwapFeePercentage(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetTotalSamples is a free data retrieval call binding the contract method 0xb48b5b40.
//
// Solidity: function getTotalSamples() pure returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetTotalSamples(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getTotalSamples")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalSamples is a free data retrieval call binding the contract method 0xb48b5b40.
//
// Solidity: function getTotalSamples() pure returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetTotalSamples() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetTotalSamples(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetTotalSamples is a free data retrieval call binding the contract method 0xb48b5b40.
//
// Solidity: function getTotalSamples() pure returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetTotalSamples() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetTotalSamples(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetVault() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.GetVault(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetVault() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.GetVault(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetVirtualParameters is a free data retrieval call binding the contract method 0x8dd9f89d.
//
// Solidity: function getVirtualParameters() view returns(uint256[] virtualParams)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GetVirtualParameters(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "getVirtualParameters")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetVirtualParameters is a free data retrieval call binding the contract method 0x8dd9f89d.
//
// Solidity: function getVirtualParameters() view returns(uint256[] virtualParams)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GetVirtualParameters() ([]*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetVirtualParameters(&_BalancerV2Gyro2Pool.CallOpts)
}

// GetVirtualParameters is a free data retrieval call binding the contract method 0x8dd9f89d.
//
// Solidity: function getVirtualParameters() view returns(uint256[] virtualParams)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GetVirtualParameters() ([]*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.GetVirtualParameters(&_BalancerV2Gyro2Pool.CallOpts)
}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) GyroConfig(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "gyroConfig")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) GyroConfig() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.GyroConfig(&_BalancerV2Gyro2Pool.CallOpts)
}

// GyroConfig is a free data retrieval call binding the contract method 0x44bbdb55.
//
// Solidity: function gyroConfig() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) GyroConfig() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.GyroConfig(&_BalancerV2Gyro2Pool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Name() (string, error) {
	return _BalancerV2Gyro2Pool.Contract.Name(&_BalancerV2Gyro2Pool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) Name() (string, error) {
	return _BalancerV2Gyro2Pool.Contract.Name(&_BalancerV2Gyro2Pool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.Nonces(&_BalancerV2Gyro2Pool.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.Nonces(&_BalancerV2Gyro2Pool.CallOpts, owner)
}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) PauseManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "pauseManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) PauseManager() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.PauseManager(&_BalancerV2Gyro2Pool.CallOpts)
}

// PauseManager is a free data retrieval call binding the contract method 0xabd13afe.
//
// Solidity: function pauseManager() view returns(address)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) PauseManager() (common.Address, error) {
	return _BalancerV2Gyro2Pool.Contract.PauseManager(&_BalancerV2Gyro2Pool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Symbol() (string, error) {
	return _BalancerV2Gyro2Pool.Contract.Symbol(&_BalancerV2Gyro2Pool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) Symbol() (string, error) {
	return _BalancerV2Gyro2Pool.Contract.Symbol(&_BalancerV2Gyro2Pool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2Gyro2Pool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.TotalSupply(&_BalancerV2Gyro2Pool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolCallerSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2Gyro2Pool.Contract.TotalSupply(&_BalancerV2Gyro2Pool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Approve(&_BalancerV2Gyro2Pool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Approve(&_BalancerV2Gyro2Pool.TransactOpts, spender, amount)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) ChangePauseManager(opts *bind.TransactOpts, _pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "changePauseManager", _pauseManager)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) ChangePauseManager(_pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.ChangePauseManager(&_BalancerV2Gyro2Pool.TransactOpts, _pauseManager)
}

// ChangePauseManager is a paid mutator transaction binding the contract method 0x8002df18.
//
// Solidity: function changePauseManager(address _pauseManager) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) ChangePauseManager(_pauseManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.ChangePauseManager(&_BalancerV2Gyro2Pool.TransactOpts, _pauseManager)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "decreaseAllowance", spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.DecreaseAllowance(&_BalancerV2Gyro2Pool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.DecreaseAllowance(&_BalancerV2Gyro2Pool.TransactOpts, spender, amount)
}

// DirtyUninitializedOracleSamples is a paid mutator transaction binding the contract method 0x3331bc36.
//
// Solidity: function dirtyUninitializedOracleSamples(uint256 startIndex, uint256 endIndex) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) DirtyUninitializedOracleSamples(opts *bind.TransactOpts, startIndex *big.Int, endIndex *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "dirtyUninitializedOracleSamples", startIndex, endIndex)
}

// DirtyUninitializedOracleSamples is a paid mutator transaction binding the contract method 0x3331bc36.
//
// Solidity: function dirtyUninitializedOracleSamples(uint256 startIndex, uint256 endIndex) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) DirtyUninitializedOracleSamples(startIndex *big.Int, endIndex *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.DirtyUninitializedOracleSamples(&_BalancerV2Gyro2Pool.TransactOpts, startIndex, endIndex)
}

// DirtyUninitializedOracleSamples is a paid mutator transaction binding the contract method 0x3331bc36.
//
// Solidity: function dirtyUninitializedOracleSamples(uint256 startIndex, uint256 endIndex) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) DirtyUninitializedOracleSamples(startIndex *big.Int, endIndex *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.DirtyUninitializedOracleSamples(&_BalancerV2Gyro2Pool.TransactOpts, startIndex, endIndex)
}

// EnableOracle is a paid mutator transaction binding the contract method 0x292c914a.
//
// Solidity: function enableOracle() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) EnableOracle(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "enableOracle")
}

// EnableOracle is a paid mutator transaction binding the contract method 0x292c914a.
//
// Solidity: function enableOracle() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) EnableOracle() (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.EnableOracle(&_BalancerV2Gyro2Pool.TransactOpts)
}

// EnableOracle is a paid mutator transaction binding the contract method 0x292c914a.
//
// Solidity: function enableOracle() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) EnableOracle() (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.EnableOracle(&_BalancerV2Gyro2Pool.TransactOpts)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.IncreaseAllowance(&_BalancerV2Gyro2Pool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.IncreaseAllowance(&_BalancerV2Gyro2Pool.TransactOpts, spender, addedValue)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) OnExitPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "onExitPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.OnExitPool(&_BalancerV2Gyro2Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.OnExitPool(&_BalancerV2Gyro2Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) OnJoinPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "onJoinPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.OnJoinPool(&_BalancerV2Gyro2Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.OnJoinPool(&_BalancerV2Gyro2Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnSwap is a paid mutator transaction binding the contract method 0x9d2c110c.
//
// Solidity: function onSwap((uint8,address,address,uint256,bytes32,uint256,address,address,bytes) request, uint256 balanceTokenIn, uint256 balanceTokenOut) returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) OnSwap(opts *bind.TransactOpts, request IPoolSwapStructsSwapRequest, balanceTokenIn *big.Int, balanceTokenOut *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "onSwap", request, balanceTokenIn, balanceTokenOut)
}

// OnSwap is a paid mutator transaction binding the contract method 0x9d2c110c.
//
// Solidity: function onSwap((uint8,address,address,uint256,bytes32,uint256,address,address,bytes) request, uint256 balanceTokenIn, uint256 balanceTokenOut) returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) OnSwap(request IPoolSwapStructsSwapRequest, balanceTokenIn *big.Int, balanceTokenOut *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.OnSwap(&_BalancerV2Gyro2Pool.TransactOpts, request, balanceTokenIn, balanceTokenOut)
}

// OnSwap is a paid mutator transaction binding the contract method 0x9d2c110c.
//
// Solidity: function onSwap((uint8,address,address,uint256,bytes32,uint256,address,address,bytes) request, uint256 balanceTokenIn, uint256 balanceTokenOut) returns(uint256)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) OnSwap(request IPoolSwapStructsSwapRequest, balanceTokenIn *big.Int, balanceTokenOut *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.OnSwap(&_BalancerV2Gyro2Pool.TransactOpts, request, balanceTokenIn, balanceTokenOut)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Pause() (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Pause(&_BalancerV2Gyro2Pool.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) Pause() (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Pause(&_BalancerV2Gyro2Pool.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Permit(&_BalancerV2Gyro2Pool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Permit(&_BalancerV2Gyro2Pool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) QueryExit(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "queryExit", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.QueryExit(&_BalancerV2Gyro2Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.QueryExit(&_BalancerV2Gyro2Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) QueryJoin(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "queryJoin", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.QueryJoin(&_BalancerV2Gyro2Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.QueryJoin(&_BalancerV2Gyro2Pool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) SetCapManager(opts *bind.TransactOpts, _capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "setCapManager", _capManager)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) SetCapManager(_capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.SetCapManager(&_BalancerV2Gyro2Pool.TransactOpts, _capManager)
}

// SetCapManager is a paid mutator transaction binding the contract method 0x0e608b30.
//
// Solidity: function setCapManager(address _capManager) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) SetCapManager(_capManager common.Address) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.SetCapManager(&_BalancerV2Gyro2Pool.TransactOpts, _capManager)
}

// SetCapParams is a paid mutator transaction binding the contract method 0x76e54a46.
//
// Solidity: function setCapParams((bool,uint120,uint128) params) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) SetCapParams(opts *bind.TransactOpts, params ICappedLiquidityCapParams) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "setCapParams", params)
}

// SetCapParams is a paid mutator transaction binding the contract method 0x76e54a46.
//
// Solidity: function setCapParams((bool,uint120,uint128) params) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) SetCapParams(params ICappedLiquidityCapParams) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.SetCapParams(&_BalancerV2Gyro2Pool.TransactOpts, params)
}

// SetCapParams is a paid mutator transaction binding the contract method 0x76e54a46.
//
// Solidity: function setCapParams((bool,uint120,uint128) params) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) SetCapParams(params ICappedLiquidityCapParams) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.SetCapParams(&_BalancerV2Gyro2Pool.TransactOpts, params)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) SetPaused(opts *bind.TransactOpts, paused bool) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "setPaused", paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.SetPaused(&_BalancerV2Gyro2Pool.TransactOpts, paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.SetPaused(&_BalancerV2Gyro2Pool.TransactOpts, paused)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) SetSwapFeePercentage(opts *bind.TransactOpts, swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "setSwapFeePercentage", swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.SetSwapFeePercentage(&_BalancerV2Gyro2Pool.TransactOpts, swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.SetSwapFeePercentage(&_BalancerV2Gyro2Pool.TransactOpts, swapFeePercentage)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Transfer(&_BalancerV2Gyro2Pool.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Transfer(&_BalancerV2Gyro2Pool.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.TransferFrom(&_BalancerV2Gyro2Pool.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.TransferFrom(&_BalancerV2Gyro2Pool.TransactOpts, sender, recipient, amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Unpause(&_BalancerV2Gyro2Pool.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolTransactorSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2Gyro2Pool.Contract.Unpause(&_BalancerV2Gyro2Pool.TransactOpts)
}

// BalancerV2Gyro2PoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolApprovalIterator struct {
	Event *BalancerV2Gyro2PoolApproval // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolApproval)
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
		it.Event = new(BalancerV2Gyro2PoolApproval)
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
func (it *BalancerV2Gyro2PoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolApproval represents a Approval event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*BalancerV2Gyro2PoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolApprovalIterator{contract: _BalancerV2Gyro2Pool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolApproval)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParseApproval(log types.Log) (*BalancerV2Gyro2PoolApproval, error) {
	event := new(BalancerV2Gyro2PoolApproval)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolCapManagerUpdatedIterator is returned from FilterCapManagerUpdated and is used to iterate over the raw logs and unpacked data for CapManagerUpdated events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolCapManagerUpdatedIterator struct {
	Event *BalancerV2Gyro2PoolCapManagerUpdated // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolCapManagerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolCapManagerUpdated)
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
		it.Event = new(BalancerV2Gyro2PoolCapManagerUpdated)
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
func (it *BalancerV2Gyro2PoolCapManagerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolCapManagerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolCapManagerUpdated represents a CapManagerUpdated event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolCapManagerUpdated struct {
	CapManager common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterCapManagerUpdated is a free log retrieval operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterCapManagerUpdated(opts *bind.FilterOpts) (*BalancerV2Gyro2PoolCapManagerUpdatedIterator, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "CapManagerUpdated")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolCapManagerUpdatedIterator{contract: _BalancerV2Gyro2Pool.contract, event: "CapManagerUpdated", logs: logs, sub: sub}, nil
}

// WatchCapManagerUpdated is a free log subscription operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchCapManagerUpdated(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolCapManagerUpdated) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "CapManagerUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolCapManagerUpdated)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "CapManagerUpdated", log); err != nil {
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

// ParseCapManagerUpdated is a log parse operation binding the contract event 0xb8fd9afc34c38fcd13b9a3b7646482eb1fddcefb40af2c70609972816eba3208.
//
// Solidity: event CapManagerUpdated(address capManager)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParseCapManagerUpdated(log types.Log) (*BalancerV2Gyro2PoolCapManagerUpdated, error) {
	event := new(BalancerV2Gyro2PoolCapManagerUpdated)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "CapManagerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolCapParamsUpdatedIterator is returned from FilterCapParamsUpdated and is used to iterate over the raw logs and unpacked data for CapParamsUpdated events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolCapParamsUpdatedIterator struct {
	Event *BalancerV2Gyro2PoolCapParamsUpdated // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolCapParamsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolCapParamsUpdated)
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
		it.Event = new(BalancerV2Gyro2PoolCapParamsUpdated)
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
func (it *BalancerV2Gyro2PoolCapParamsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolCapParamsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolCapParamsUpdated represents a CapParamsUpdated event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolCapParamsUpdated struct {
	Params ICappedLiquidityCapParams
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterCapParamsUpdated is a free log retrieval operation binding the contract event 0x2abf5970d7bc1a2b36eaae52dd2cc353edb0337c7284ef8a01973081b4e04424.
//
// Solidity: event CapParamsUpdated((bool,uint120,uint128) params)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterCapParamsUpdated(opts *bind.FilterOpts) (*BalancerV2Gyro2PoolCapParamsUpdatedIterator, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "CapParamsUpdated")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolCapParamsUpdatedIterator{contract: _BalancerV2Gyro2Pool.contract, event: "CapParamsUpdated", logs: logs, sub: sub}, nil
}

// WatchCapParamsUpdated is a free log subscription operation binding the contract event 0x2abf5970d7bc1a2b36eaae52dd2cc353edb0337c7284ef8a01973081b4e04424.
//
// Solidity: event CapParamsUpdated((bool,uint120,uint128) params)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchCapParamsUpdated(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolCapParamsUpdated) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "CapParamsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolCapParamsUpdated)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "CapParamsUpdated", log); err != nil {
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

// ParseCapParamsUpdated is a log parse operation binding the contract event 0x2abf5970d7bc1a2b36eaae52dd2cc353edb0337c7284ef8a01973081b4e04424.
//
// Solidity: event CapParamsUpdated((bool,uint120,uint128) params)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParseCapParamsUpdated(log types.Log) (*BalancerV2Gyro2PoolCapParamsUpdated, error) {
	event := new(BalancerV2Gyro2PoolCapParamsUpdated)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "CapParamsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolOracleEnabledChangedIterator is returned from FilterOracleEnabledChanged and is used to iterate over the raw logs and unpacked data for OracleEnabledChanged events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolOracleEnabledChangedIterator struct {
	Event *BalancerV2Gyro2PoolOracleEnabledChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolOracleEnabledChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolOracleEnabledChanged)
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
		it.Event = new(BalancerV2Gyro2PoolOracleEnabledChanged)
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
func (it *BalancerV2Gyro2PoolOracleEnabledChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolOracleEnabledChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolOracleEnabledChanged represents a OracleEnabledChanged event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolOracleEnabledChanged struct {
	Enabled bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOracleEnabledChanged is a free log retrieval operation binding the contract event 0x3e350b41e86a8e10f804ade6d35340d620be35569cc75ac943e8bb14ab80ead1.
//
// Solidity: event OracleEnabledChanged(bool enabled)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterOracleEnabledChanged(opts *bind.FilterOpts) (*BalancerV2Gyro2PoolOracleEnabledChangedIterator, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "OracleEnabledChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolOracleEnabledChangedIterator{contract: _BalancerV2Gyro2Pool.contract, event: "OracleEnabledChanged", logs: logs, sub: sub}, nil
}

// WatchOracleEnabledChanged is a free log subscription operation binding the contract event 0x3e350b41e86a8e10f804ade6d35340d620be35569cc75ac943e8bb14ab80ead1.
//
// Solidity: event OracleEnabledChanged(bool enabled)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchOracleEnabledChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolOracleEnabledChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "OracleEnabledChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolOracleEnabledChanged)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "OracleEnabledChanged", log); err != nil {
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

// ParseOracleEnabledChanged is a log parse operation binding the contract event 0x3e350b41e86a8e10f804ade6d35340d620be35569cc75ac943e8bb14ab80ead1.
//
// Solidity: event OracleEnabledChanged(bool enabled)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParseOracleEnabledChanged(log types.Log) (*BalancerV2Gyro2PoolOracleEnabledChanged, error) {
	event := new(BalancerV2Gyro2PoolOracleEnabledChanged)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "OracleEnabledChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolPauseManagerChangedIterator is returned from FilterPauseManagerChanged and is used to iterate over the raw logs and unpacked data for PauseManagerChanged events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolPauseManagerChangedIterator struct {
	Event *BalancerV2Gyro2PoolPauseManagerChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolPauseManagerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolPauseManagerChanged)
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
		it.Event = new(BalancerV2Gyro2PoolPauseManagerChanged)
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
func (it *BalancerV2Gyro2PoolPauseManagerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolPauseManagerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolPauseManagerChanged represents a PauseManagerChanged event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolPauseManagerChanged struct {
	OldPauseManager common.Address
	NewPauseManager common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPauseManagerChanged is a free log retrieval operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterPauseManagerChanged(opts *bind.FilterOpts) (*BalancerV2Gyro2PoolPauseManagerChangedIterator, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "PauseManagerChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolPauseManagerChangedIterator{contract: _BalancerV2Gyro2Pool.contract, event: "PauseManagerChanged", logs: logs, sub: sub}, nil
}

// WatchPauseManagerChanged is a free log subscription operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchPauseManagerChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolPauseManagerChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "PauseManagerChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolPauseManagerChanged)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "PauseManagerChanged", log); err != nil {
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

// ParsePauseManagerChanged is a log parse operation binding the contract event 0x1ffccd1fa96f4fb3415df8048a0fd107344e262d2d246c85105e2a3f8f3e8198.
//
// Solidity: event PauseManagerChanged(address oldPauseManager, address newPauseManager)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParsePauseManagerChanged(log types.Log) (*BalancerV2Gyro2PoolPauseManagerChanged, error) {
	event := new(BalancerV2Gyro2PoolPauseManagerChanged)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "PauseManagerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolPausedLocallyIterator is returned from FilterPausedLocally and is used to iterate over the raw logs and unpacked data for PausedLocally events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolPausedLocallyIterator struct {
	Event *BalancerV2Gyro2PoolPausedLocally // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolPausedLocallyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolPausedLocally)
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
		it.Event = new(BalancerV2Gyro2PoolPausedLocally)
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
func (it *BalancerV2Gyro2PoolPausedLocallyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolPausedLocallyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolPausedLocally represents a PausedLocally event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolPausedLocally struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterPausedLocally is a free log retrieval operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterPausedLocally(opts *bind.FilterOpts) (*BalancerV2Gyro2PoolPausedLocallyIterator, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "PausedLocally")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolPausedLocallyIterator{contract: _BalancerV2Gyro2Pool.contract, event: "PausedLocally", logs: logs, sub: sub}, nil
}

// WatchPausedLocally is a free log subscription operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchPausedLocally(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolPausedLocally) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "PausedLocally")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolPausedLocally)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "PausedLocally", log); err != nil {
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

// ParsePausedLocally is a log parse operation binding the contract event 0x681eace576127d0553b224436a09801fb47d042942cbff59d7d4ff04d8fa03d7.
//
// Solidity: event PausedLocally()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParsePausedLocally(log types.Log) (*BalancerV2Gyro2PoolPausedLocally, error) {
	event := new(BalancerV2Gyro2PoolPausedLocally)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "PausedLocally", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolPausedStateChangedIterator is returned from FilterPausedStateChanged and is used to iterate over the raw logs and unpacked data for PausedStateChanged events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolPausedStateChangedIterator struct {
	Event *BalancerV2Gyro2PoolPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolPausedStateChanged)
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
		it.Event = new(BalancerV2Gyro2PoolPausedStateChanged)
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
func (it *BalancerV2Gyro2PoolPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolPausedStateChanged represents a PausedStateChanged event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolPausedStateChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPausedStateChanged is a free log retrieval operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterPausedStateChanged(opts *bind.FilterOpts) (*BalancerV2Gyro2PoolPausedStateChangedIterator, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolPausedStateChangedIterator{contract: _BalancerV2Gyro2Pool.contract, event: "PausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchPausedStateChanged is a free log subscription operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolPausedStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolPausedStateChanged)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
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

// ParsePausedStateChanged is a log parse operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParsePausedStateChanged(log types.Log) (*BalancerV2Gyro2PoolPausedStateChanged, error) {
	event := new(BalancerV2Gyro2PoolPausedStateChanged)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolSwapFeePercentageChangedIterator is returned from FilterSwapFeePercentageChanged and is used to iterate over the raw logs and unpacked data for SwapFeePercentageChanged events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolSwapFeePercentageChangedIterator struct {
	Event *BalancerV2Gyro2PoolSwapFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolSwapFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolSwapFeePercentageChanged)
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
		it.Event = new(BalancerV2Gyro2PoolSwapFeePercentageChanged)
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
func (it *BalancerV2Gyro2PoolSwapFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolSwapFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolSwapFeePercentageChanged represents a SwapFeePercentageChanged event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolSwapFeePercentageChanged struct {
	SwapFeePercentage *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapFeePercentageChanged is a free log retrieval operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterSwapFeePercentageChanged(opts *bind.FilterOpts) (*BalancerV2Gyro2PoolSwapFeePercentageChangedIterator, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolSwapFeePercentageChangedIterator{contract: _BalancerV2Gyro2Pool.contract, event: "SwapFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeePercentageChanged is a free log subscription operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchSwapFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolSwapFeePercentageChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolSwapFeePercentageChanged)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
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

// ParseSwapFeePercentageChanged is a log parse operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParseSwapFeePercentageChanged(log types.Log) (*BalancerV2Gyro2PoolSwapFeePercentageChanged, error) {
	event := new(BalancerV2Gyro2PoolSwapFeePercentageChanged)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolTransferIterator struct {
	Event *BalancerV2Gyro2PoolTransfer // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolTransfer)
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
		it.Event = new(BalancerV2Gyro2PoolTransfer)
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
func (it *BalancerV2Gyro2PoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolTransfer represents a Transfer event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*BalancerV2Gyro2PoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolTransferIterator{contract: _BalancerV2Gyro2Pool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolTransfer)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParseTransfer(log types.Log) (*BalancerV2Gyro2PoolTransfer, error) {
	event := new(BalancerV2Gyro2PoolTransfer)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2Gyro2PoolUnpausedLocallyIterator is returned from FilterUnpausedLocally and is used to iterate over the raw logs and unpacked data for UnpausedLocally events raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolUnpausedLocallyIterator struct {
	Event *BalancerV2Gyro2PoolUnpausedLocally // Event containing the contract specifics and raw log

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
func (it *BalancerV2Gyro2PoolUnpausedLocallyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2Gyro2PoolUnpausedLocally)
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
		it.Event = new(BalancerV2Gyro2PoolUnpausedLocally)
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
func (it *BalancerV2Gyro2PoolUnpausedLocallyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2Gyro2PoolUnpausedLocallyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2Gyro2PoolUnpausedLocally represents a UnpausedLocally event raised by the BalancerV2Gyro2Pool contract.
type BalancerV2Gyro2PoolUnpausedLocally struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterUnpausedLocally is a free log retrieval operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) FilterUnpausedLocally(opts *bind.FilterOpts) (*BalancerV2Gyro2PoolUnpausedLocallyIterator, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.FilterLogs(opts, "UnpausedLocally")
	if err != nil {
		return nil, err
	}
	return &BalancerV2Gyro2PoolUnpausedLocallyIterator{contract: _BalancerV2Gyro2Pool.contract, event: "UnpausedLocally", logs: logs, sub: sub}, nil
}

// WatchUnpausedLocally is a free log subscription operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) WatchUnpausedLocally(opts *bind.WatchOpts, sink chan<- *BalancerV2Gyro2PoolUnpausedLocally) (event.Subscription, error) {

	logs, sub, err := _BalancerV2Gyro2Pool.contract.WatchLogs(opts, "UnpausedLocally")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2Gyro2PoolUnpausedLocally)
				if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "UnpausedLocally", log); err != nil {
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

// ParseUnpausedLocally is a log parse operation binding the contract event 0x215385c8bfc731925ec8068d7baa50f6b6f34417cc7804f7273dc2c0b3db2790.
//
// Solidity: event UnpausedLocally()
func (_BalancerV2Gyro2Pool *BalancerV2Gyro2PoolFilterer) ParseUnpausedLocally(log types.Log) (*BalancerV2Gyro2PoolUnpausedLocally, error) {
	event := new(BalancerV2Gyro2PoolUnpausedLocally)
	if err := _BalancerV2Gyro2Pool.contract.UnpackLog(event, "UnpausedLocally", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
