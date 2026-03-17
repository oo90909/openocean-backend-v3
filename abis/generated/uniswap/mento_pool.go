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

// IFPMMFPMMParams is an auto generated low-level Go binding around an user-defined struct.
type IFPMMFPMMParams struct {
	LpFee                   *big.Int
	ProtocolFee             *big.Int
	ProtocolFeeRecipient    common.Address
	FeeSetter               common.Address
	RebalanceIncentive      *big.Int
	RebalanceThresholdAbove *big.Int
	RebalanceThresholdBelow *big.Int
}

// ITradingLimitsV2Config is an auto generated low-level Go binding around an user-defined struct.
type ITradingLimitsV2Config struct {
	Limit0   *big.Int
	Limit1   *big.Int
	Decimals uint8
}

// ITradingLimitsV2State is an auto generated low-level Go binding around an user-defined struct.
type ITradingLimitsV2State struct {
	LastUpdated0 uint32
	LastUpdated1 uint32
	Netflow0     *big.Int
	Netflow1     *big.Int
}

// MentoPoolMetaData contains all meta data concerning the MentoPool contract.
var MentoPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"disable\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"FeeTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientAmount0In\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientAmount1In\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientInputAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientLiquidity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientLiquidityBurned\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientLiquidityMinted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientOutputAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Int96AdditionOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidDecimals\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidToAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTokenDecimals\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L0LimitExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"L1LimitExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Limit1MustBeGreaterThanLimit0\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LimitDoesNotFitInInt120\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotFeeSetter\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotLiquidityStrategy\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OneOutputAmountRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PriceDifferenceMovedInWrongDirection\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PriceDifferenceMovedTooFarFromThresholds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PriceDifferenceNotImproved\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PriceDifferenceTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProtocolFeeRecipientRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RebalanceDirectionInvalid\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RebalanceIncentiveTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RebalanceThresholdTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReferenceRateNotSet\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReserveValueDecreased\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReservesEmpty\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ValueExceedsInt96Bounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldFeeSetter\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newFeeSetter\",\"type\":\"address\"}],\"name\":\"FeeSetterUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"oldInvertRateFeed\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"newInvertRateFeed\",\"type\":\"bool\"}],\"name\":\"InvertRateFeedUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldFee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFee\",\"type\":\"uint256\"}],\"name\":\"LPFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"strategy\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"LiquidityStrategyUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldOracleAdapter\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOracleAdapter\",\"type\":\"address\"}],\"name\":\"OracleAdapterUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldRecipient\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newRecipient\",\"type\":\"address\"}],\"name\":\"ProtocolFeeRecipientUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldFee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newFee\",\"type\":\"uint256\"}],\"name\":\"ProtocolFeeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldIncentive\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newIncentive\",\"type\":\"uint256\"}],\"name\":\"RebalanceIncentiveUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldThresholdAbove\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldThresholdBelow\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newThresholdAbove\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newThresholdBelow\",\"type\":\"uint256\"}],\"name\":\"RebalanceThresholdUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"priceDifferenceBefore\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"priceDifferenceAfter\",\"type\":\"uint256\"}],\"name\":\"Rebalanced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldRateFeedID\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newRateFeedID\",\"type\":\"address\"}],\"name\":\"ReferenceRateFeedIDUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1In\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"int120\",\"name\":\"limit0\",\"type\":\"int120\"},{\"internalType\":\"int120\",\"name\":\"limit1\",\"type\":\"int120\"},{\"internalType\":\"uint8\",\"name\":\"decimals\",\"type\":\"uint8\"}],\"indexed\":false,\"internalType\":\"structITradingLimitsV2.Config\",\"name\":\"config\",\"type\":\"tuple\"}],\"name\":\"TradingLimitConfigured\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve0\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"reserve1\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"blockTimestamp\",\"type\":\"uint256\"}],\"name\":\"UpdateReserves\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"BASIS_POINTS_DENOMINATOR\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINIMUM_LIQUIDITY\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"TRADING_MODE_BIDIRECTIONAL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"blockTimestampLast\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"limit0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit1\",\"type\":\"uint256\"}],\"name\":\"configureTradingLimit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals0\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals1\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeSetter\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"}],\"name\":\"getAmountOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRebalancingState\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"oraclePriceNumerator\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oraclePriceDenominator\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reservePriceNumerator\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"reservePriceDenominator\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"reservePriceAboveOraclePrice\",\"type\":\"bool\"},{\"internalType\":\"uint16\",\"name\":\"rebalanceThreshold\",\"type\":\"uint16\"},{\"internalType\":\"uint256\",\"name\":\"priceDifference\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_reserve0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_reserve1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_blockTimestampLast\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getTradingLimits\",\"outputs\":[{\"components\":[{\"internalType\":\"int120\",\"name\":\"limit0\",\"type\":\"int120\"},{\"internalType\":\"int120\",\"name\":\"limit1\",\"type\":\"int120\"},{\"internalType\":\"uint8\",\"name\":\"decimals\",\"type\":\"uint8\"}],\"internalType\":\"structITradingLimitsV2.Config\",\"name\":\"config\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"lastUpdated0\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"lastUpdated1\",\"type\":\"uint32\"},{\"internalType\":\"int96\",\"name\":\"netflow0\",\"type\":\"int96\"},{\"internalType\":\"int96\",\"name\":\"netflow1\",\"type\":\"int96\"}],\"internalType\":\"structITradingLimitsV2.State\",\"name\":\"state\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_token0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token1\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_oracleAdapter\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_referenceRateFeedID\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_invertRateFeed\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"_initialOwner\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"lpFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolFee\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"protocolFeeRecipient\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"feeSetter\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"rebalanceIncentive\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rebalanceThresholdAbove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"rebalanceThresholdBelow\",\"type\":\"uint256\"}],\"internalType\":\"structIFPMM.FPMMParams\",\"name\":\"_params\",\"type\":\"tuple\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"invertRateFeed\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"strategy\",\"type\":\"address\"}],\"name\":\"liquidityStrategy\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lpFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"metadata\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"dec0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"dec1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"r0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"r1\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"t0\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"t1\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"liquidity\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"oracleAdapter\",\"outputs\":[{\"internalType\":\"contractIOracleAdapter\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFeeRecipient\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"rebalance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebalanceIncentive\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebalanceThresholdAbove\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebalanceThresholdBelow\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"referenceRateFeedID\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserve0\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reserve1\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeSetter\",\"type\":\"address\"}],\"name\":\"setFeeSetter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_invertRateFeed\",\"type\":\"bool\"}],\"name\":\"setInvertRateFeed\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_lpFee\",\"type\":\"uint256\"}],\"name\":\"setLPFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"strategy\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"state\",\"type\":\"bool\"}],\"name\":\"setLiquidityStrategy\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_oracleAdapter\",\"type\":\"address\"}],\"name\":\"setOracleAdapter\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_protocolFee\",\"type\":\"uint256\"}],\"name\":\"setProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_protocolFeeRecipient\",\"type\":\"address\"}],\"name\":\"setProtocolFeeRecipient\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_rebalanceIncentive\",\"type\":\"uint256\"}],\"name\":\"setRebalanceIncentive\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_rebalanceThresholdAbove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_rebalanceThresholdBelow\",\"type\":\"uint256\"}],\"name\":\"setRebalanceThresholds\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_referenceRateFeedID\",\"type\":\"address\"}],\"name\":\"setReferenceRateFeedID\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount0Out\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amount1Out\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token0\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token1\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokens\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// MentoPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use MentoPoolMetaData.ABI instead.
var MentoPoolABI = MentoPoolMetaData.ABI

// MentoPool is an auto generated Go binding around an Ethereum contract.
type MentoPool struct {
	MentoPoolCaller     // Read-only binding to the contract
	MentoPoolTransactor // Write-only binding to the contract
	MentoPoolFilterer   // Log filterer for contract events
}

// MentoPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type MentoPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MentoPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MentoPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MentoPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MentoPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MentoPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MentoPoolSession struct {
	Contract     *MentoPool        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MentoPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MentoPoolCallerSession struct {
	Contract *MentoPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// MentoPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MentoPoolTransactorSession struct {
	Contract     *MentoPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// MentoPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type MentoPoolRaw struct {
	Contract *MentoPool // Generic contract binding to access the raw methods on
}

// MentoPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MentoPoolCallerRaw struct {
	Contract *MentoPoolCaller // Generic read-only contract binding to access the raw methods on
}

// MentoPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MentoPoolTransactorRaw struct {
	Contract *MentoPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMentoPool creates a new instance of MentoPool, bound to a specific deployed contract.
func NewMentoPool(address common.Address, backend bind.ContractBackend) (*MentoPool, error) {
	contract, err := bindMentoPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MentoPool{MentoPoolCaller: MentoPoolCaller{contract: contract}, MentoPoolTransactor: MentoPoolTransactor{contract: contract}, MentoPoolFilterer: MentoPoolFilterer{contract: contract}}, nil
}

// NewMentoPoolCaller creates a new read-only instance of MentoPool, bound to a specific deployed contract.
func NewMentoPoolCaller(address common.Address, caller bind.ContractCaller) (*MentoPoolCaller, error) {
	contract, err := bindMentoPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MentoPoolCaller{contract: contract}, nil
}

// NewMentoPoolTransactor creates a new write-only instance of MentoPool, bound to a specific deployed contract.
func NewMentoPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*MentoPoolTransactor, error) {
	contract, err := bindMentoPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MentoPoolTransactor{contract: contract}, nil
}

// NewMentoPoolFilterer creates a new log filterer instance of MentoPool, bound to a specific deployed contract.
func NewMentoPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*MentoPoolFilterer, error) {
	contract, err := bindMentoPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MentoPoolFilterer{contract: contract}, nil
}

// bindMentoPool binds a generic wrapper to an already deployed contract.
func bindMentoPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MentoPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MentoPool *MentoPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MentoPool.Contract.MentoPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MentoPool *MentoPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MentoPool.Contract.MentoPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MentoPool *MentoPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MentoPool.Contract.MentoPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MentoPool *MentoPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MentoPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MentoPool *MentoPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MentoPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MentoPool *MentoPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MentoPool.Contract.contract.Transact(opts, method, params...)
}

// BASISPOINTSDENOMINATOR is a free data retrieval call binding the contract method 0xcfa498a3.
//
// Solidity: function BASIS_POINTS_DENOMINATOR() view returns(uint256)
func (_MentoPool *MentoPoolCaller) BASISPOINTSDENOMINATOR(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "BASIS_POINTS_DENOMINATOR")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASISPOINTSDENOMINATOR is a free data retrieval call binding the contract method 0xcfa498a3.
//
// Solidity: function BASIS_POINTS_DENOMINATOR() view returns(uint256)
func (_MentoPool *MentoPoolSession) BASISPOINTSDENOMINATOR() (*big.Int, error) {
	return _MentoPool.Contract.BASISPOINTSDENOMINATOR(&_MentoPool.CallOpts)
}

// BASISPOINTSDENOMINATOR is a free data retrieval call binding the contract method 0xcfa498a3.
//
// Solidity: function BASIS_POINTS_DENOMINATOR() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) BASISPOINTSDENOMINATOR() (*big.Int, error) {
	return _MentoPool.Contract.BASISPOINTSDENOMINATOR(&_MentoPool.CallOpts)
}

// MINIMUMLIQUIDITY is a free data retrieval call binding the contract method 0xba9a7a56.
//
// Solidity: function MINIMUM_LIQUIDITY() view returns(uint256)
func (_MentoPool *MentoPoolCaller) MINIMUMLIQUIDITY(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "MINIMUM_LIQUIDITY")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINIMUMLIQUIDITY is a free data retrieval call binding the contract method 0xba9a7a56.
//
// Solidity: function MINIMUM_LIQUIDITY() view returns(uint256)
func (_MentoPool *MentoPoolSession) MINIMUMLIQUIDITY() (*big.Int, error) {
	return _MentoPool.Contract.MINIMUMLIQUIDITY(&_MentoPool.CallOpts)
}

// MINIMUMLIQUIDITY is a free data retrieval call binding the contract method 0xba9a7a56.
//
// Solidity: function MINIMUM_LIQUIDITY() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) MINIMUMLIQUIDITY() (*big.Int, error) {
	return _MentoPool.Contract.MINIMUMLIQUIDITY(&_MentoPool.CallOpts)
}

// TRADINGMODEBIDIRECTIONAL is a free data retrieval call binding the contract method 0x5ca0c578.
//
// Solidity: function TRADING_MODE_BIDIRECTIONAL() view returns(uint256)
func (_MentoPool *MentoPoolCaller) TRADINGMODEBIDIRECTIONAL(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "TRADING_MODE_BIDIRECTIONAL")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TRADINGMODEBIDIRECTIONAL is a free data retrieval call binding the contract method 0x5ca0c578.
//
// Solidity: function TRADING_MODE_BIDIRECTIONAL() view returns(uint256)
func (_MentoPool *MentoPoolSession) TRADINGMODEBIDIRECTIONAL() (*big.Int, error) {
	return _MentoPool.Contract.TRADINGMODEBIDIRECTIONAL(&_MentoPool.CallOpts)
}

// TRADINGMODEBIDIRECTIONAL is a free data retrieval call binding the contract method 0x5ca0c578.
//
// Solidity: function TRADING_MODE_BIDIRECTIONAL() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) TRADINGMODEBIDIRECTIONAL() (*big.Int, error) {
	return _MentoPool.Contract.TRADINGMODEBIDIRECTIONAL(&_MentoPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_MentoPool *MentoPoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_MentoPool *MentoPoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _MentoPool.Contract.Allowance(&_MentoPool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _MentoPool.Contract.Allowance(&_MentoPool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_MentoPool *MentoPoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_MentoPool *MentoPoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _MentoPool.Contract.BalanceOf(&_MentoPool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _MentoPool.Contract.BalanceOf(&_MentoPool.CallOpts, account)
}

// BlockTimestampLast is a free data retrieval call binding the contract method 0xc5700a02.
//
// Solidity: function blockTimestampLast() view returns(uint256)
func (_MentoPool *MentoPoolCaller) BlockTimestampLast(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "blockTimestampLast")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BlockTimestampLast is a free data retrieval call binding the contract method 0xc5700a02.
//
// Solidity: function blockTimestampLast() view returns(uint256)
func (_MentoPool *MentoPoolSession) BlockTimestampLast() (*big.Int, error) {
	return _MentoPool.Contract.BlockTimestampLast(&_MentoPool.CallOpts)
}

// BlockTimestampLast is a free data retrieval call binding the contract method 0xc5700a02.
//
// Solidity: function blockTimestampLast() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) BlockTimestampLast() (*big.Int, error) {
	return _MentoPool.Contract.BlockTimestampLast(&_MentoPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MentoPool *MentoPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MentoPool *MentoPoolSession) Decimals() (uint8, error) {
	return _MentoPool.Contract.Decimals(&_MentoPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_MentoPool *MentoPoolCallerSession) Decimals() (uint8, error) {
	return _MentoPool.Contract.Decimals(&_MentoPool.CallOpts)
}

// Decimals0 is a free data retrieval call binding the contract method 0x7bdd6b44.
//
// Solidity: function decimals0() view returns(uint256)
func (_MentoPool *MentoPoolCaller) Decimals0(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "decimals0")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Decimals0 is a free data retrieval call binding the contract method 0x7bdd6b44.
//
// Solidity: function decimals0() view returns(uint256)
func (_MentoPool *MentoPoolSession) Decimals0() (*big.Int, error) {
	return _MentoPool.Contract.Decimals0(&_MentoPool.CallOpts)
}

// Decimals0 is a free data retrieval call binding the contract method 0x7bdd6b44.
//
// Solidity: function decimals0() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) Decimals0() (*big.Int, error) {
	return _MentoPool.Contract.Decimals0(&_MentoPool.CallOpts)
}

// Decimals1 is a free data retrieval call binding the contract method 0xa28af8a4.
//
// Solidity: function decimals1() view returns(uint256)
func (_MentoPool *MentoPoolCaller) Decimals1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "decimals1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Decimals1 is a free data retrieval call binding the contract method 0xa28af8a4.
//
// Solidity: function decimals1() view returns(uint256)
func (_MentoPool *MentoPoolSession) Decimals1() (*big.Int, error) {
	return _MentoPool.Contract.Decimals1(&_MentoPool.CallOpts)
}

// Decimals1 is a free data retrieval call binding the contract method 0xa28af8a4.
//
// Solidity: function decimals1() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) Decimals1() (*big.Int, error) {
	return _MentoPool.Contract.Decimals1(&_MentoPool.CallOpts)
}

// FeeSetter is a free data retrieval call binding the contract method 0x87cf3ef4.
//
// Solidity: function feeSetter() view returns(address)
func (_MentoPool *MentoPoolCaller) FeeSetter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "feeSetter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeSetter is a free data retrieval call binding the contract method 0x87cf3ef4.
//
// Solidity: function feeSetter() view returns(address)
func (_MentoPool *MentoPoolSession) FeeSetter() (common.Address, error) {
	return _MentoPool.Contract.FeeSetter(&_MentoPool.CallOpts)
}

// FeeSetter is a free data retrieval call binding the contract method 0x87cf3ef4.
//
// Solidity: function feeSetter() view returns(address)
func (_MentoPool *MentoPoolCallerSession) FeeSetter() (common.Address, error) {
	return _MentoPool.Contract.FeeSetter(&_MentoPool.CallOpts)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xf140a35a.
//
// Solidity: function getAmountOut(uint256 amountIn, address tokenIn) view returns(uint256 amountOut)
func (_MentoPool *MentoPoolCaller) GetAmountOut(opts *bind.CallOpts, amountIn *big.Int, tokenIn common.Address) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "getAmountOut", amountIn, tokenIn)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountOut is a free data retrieval call binding the contract method 0xf140a35a.
//
// Solidity: function getAmountOut(uint256 amountIn, address tokenIn) view returns(uint256 amountOut)
func (_MentoPool *MentoPoolSession) GetAmountOut(amountIn *big.Int, tokenIn common.Address) (*big.Int, error) {
	return _MentoPool.Contract.GetAmountOut(&_MentoPool.CallOpts, amountIn, tokenIn)
}

// GetAmountOut is a free data retrieval call binding the contract method 0xf140a35a.
//
// Solidity: function getAmountOut(uint256 amountIn, address tokenIn) view returns(uint256 amountOut)
func (_MentoPool *MentoPoolCallerSession) GetAmountOut(amountIn *big.Int, tokenIn common.Address) (*big.Int, error) {
	return _MentoPool.Contract.GetAmountOut(&_MentoPool.CallOpts, amountIn, tokenIn)
}

// GetRebalancingState is a free data retrieval call binding the contract method 0x93965ec9.
//
// Solidity: function getRebalancingState() view returns(uint256 oraclePriceNumerator, uint256 oraclePriceDenominator, uint256 reservePriceNumerator, uint256 reservePriceDenominator, bool reservePriceAboveOraclePrice, uint16 rebalanceThreshold, uint256 priceDifference)
func (_MentoPool *MentoPoolCaller) GetRebalancingState(opts *bind.CallOpts) (struct {
	OraclePriceNumerator         *big.Int
	OraclePriceDenominator       *big.Int
	ReservePriceNumerator        *big.Int
	ReservePriceDenominator      *big.Int
	ReservePriceAboveOraclePrice bool
	RebalanceThreshold           uint16
	PriceDifference              *big.Int
}, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "getRebalancingState")

	outstruct := new(struct {
		OraclePriceNumerator         *big.Int
		OraclePriceDenominator       *big.Int
		ReservePriceNumerator        *big.Int
		ReservePriceDenominator      *big.Int
		ReservePriceAboveOraclePrice bool
		RebalanceThreshold           uint16
		PriceDifference              *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.OraclePriceNumerator = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.OraclePriceDenominator = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ReservePriceNumerator = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ReservePriceDenominator = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.ReservePriceAboveOraclePrice = *abi.ConvertType(out[4], new(bool)).(*bool)
	outstruct.RebalanceThreshold = *abi.ConvertType(out[5], new(uint16)).(*uint16)
	outstruct.PriceDifference = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetRebalancingState is a free data retrieval call binding the contract method 0x93965ec9.
//
// Solidity: function getRebalancingState() view returns(uint256 oraclePriceNumerator, uint256 oraclePriceDenominator, uint256 reservePriceNumerator, uint256 reservePriceDenominator, bool reservePriceAboveOraclePrice, uint16 rebalanceThreshold, uint256 priceDifference)
func (_MentoPool *MentoPoolSession) GetRebalancingState() (struct {
	OraclePriceNumerator         *big.Int
	OraclePriceDenominator       *big.Int
	ReservePriceNumerator        *big.Int
	ReservePriceDenominator      *big.Int
	ReservePriceAboveOraclePrice bool
	RebalanceThreshold           uint16
	PriceDifference              *big.Int
}, error) {
	return _MentoPool.Contract.GetRebalancingState(&_MentoPool.CallOpts)
}

// GetRebalancingState is a free data retrieval call binding the contract method 0x93965ec9.
//
// Solidity: function getRebalancingState() view returns(uint256 oraclePriceNumerator, uint256 oraclePriceDenominator, uint256 reservePriceNumerator, uint256 reservePriceDenominator, bool reservePriceAboveOraclePrice, uint16 rebalanceThreshold, uint256 priceDifference)
func (_MentoPool *MentoPoolCallerSession) GetRebalancingState() (struct {
	OraclePriceNumerator         *big.Int
	OraclePriceDenominator       *big.Int
	ReservePriceNumerator        *big.Int
	ReservePriceDenominator      *big.Int
	ReservePriceAboveOraclePrice bool
	RebalanceThreshold           uint16
	PriceDifference              *big.Int
}, error) {
	return _MentoPool.Contract.GetRebalancingState(&_MentoPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1, uint256 _blockTimestampLast)
func (_MentoPool *MentoPoolCaller) GetReserves(opts *bind.CallOpts) (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast *big.Int
}, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "getReserves")

	outstruct := new(struct {
		Reserve0           *big.Int
		Reserve1           *big.Int
		BlockTimestampLast *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Reserve0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Reserve1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BlockTimestampLast = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1, uint256 _blockTimestampLast)
func (_MentoPool *MentoPoolSession) GetReserves() (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast *big.Int
}, error) {
	return _MentoPool.Contract.GetReserves(&_MentoPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 _reserve0, uint256 _reserve1, uint256 _blockTimestampLast)
func (_MentoPool *MentoPoolCallerSession) GetReserves() (struct {
	Reserve0           *big.Int
	Reserve1           *big.Int
	BlockTimestampLast *big.Int
}, error) {
	return _MentoPool.Contract.GetReserves(&_MentoPool.CallOpts)
}

// GetTradingLimits is a free data retrieval call binding the contract method 0x6391f7db.
//
// Solidity: function getTradingLimits(address token) view returns((int120,int120,uint8) config, (uint32,uint32,int96,int96) state)
func (_MentoPool *MentoPoolCaller) GetTradingLimits(opts *bind.CallOpts, token common.Address) (struct {
	Config ITradingLimitsV2Config
	State  ITradingLimitsV2State
}, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "getTradingLimits", token)

	outstruct := new(struct {
		Config ITradingLimitsV2Config
		State  ITradingLimitsV2State
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Config = *abi.ConvertType(out[0], new(ITradingLimitsV2Config)).(*ITradingLimitsV2Config)
	outstruct.State = *abi.ConvertType(out[1], new(ITradingLimitsV2State)).(*ITradingLimitsV2State)

	return *outstruct, err

}

// GetTradingLimits is a free data retrieval call binding the contract method 0x6391f7db.
//
// Solidity: function getTradingLimits(address token) view returns((int120,int120,uint8) config, (uint32,uint32,int96,int96) state)
func (_MentoPool *MentoPoolSession) GetTradingLimits(token common.Address) (struct {
	Config ITradingLimitsV2Config
	State  ITradingLimitsV2State
}, error) {
	return _MentoPool.Contract.GetTradingLimits(&_MentoPool.CallOpts, token)
}

// GetTradingLimits is a free data retrieval call binding the contract method 0x6391f7db.
//
// Solidity: function getTradingLimits(address token) view returns((int120,int120,uint8) config, (uint32,uint32,int96,int96) state)
func (_MentoPool *MentoPoolCallerSession) GetTradingLimits(token common.Address) (struct {
	Config ITradingLimitsV2Config
	State  ITradingLimitsV2State
}, error) {
	return _MentoPool.Contract.GetTradingLimits(&_MentoPool.CallOpts, token)
}

// InvertRateFeed is a free data retrieval call binding the contract method 0xea9274b8.
//
// Solidity: function invertRateFeed() view returns(bool)
func (_MentoPool *MentoPoolCaller) InvertRateFeed(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "invertRateFeed")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// InvertRateFeed is a free data retrieval call binding the contract method 0xea9274b8.
//
// Solidity: function invertRateFeed() view returns(bool)
func (_MentoPool *MentoPoolSession) InvertRateFeed() (bool, error) {
	return _MentoPool.Contract.InvertRateFeed(&_MentoPool.CallOpts)
}

// InvertRateFeed is a free data retrieval call binding the contract method 0xea9274b8.
//
// Solidity: function invertRateFeed() view returns(bool)
func (_MentoPool *MentoPoolCallerSession) InvertRateFeed() (bool, error) {
	return _MentoPool.Contract.InvertRateFeed(&_MentoPool.CallOpts)
}

// LiquidityStrategy is a free data retrieval call binding the contract method 0xce746e66.
//
// Solidity: function liquidityStrategy(address strategy) view returns(bool)
func (_MentoPool *MentoPoolCaller) LiquidityStrategy(opts *bind.CallOpts, strategy common.Address) (bool, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "liquidityStrategy", strategy)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// LiquidityStrategy is a free data retrieval call binding the contract method 0xce746e66.
//
// Solidity: function liquidityStrategy(address strategy) view returns(bool)
func (_MentoPool *MentoPoolSession) LiquidityStrategy(strategy common.Address) (bool, error) {
	return _MentoPool.Contract.LiquidityStrategy(&_MentoPool.CallOpts, strategy)
}

// LiquidityStrategy is a free data retrieval call binding the contract method 0xce746e66.
//
// Solidity: function liquidityStrategy(address strategy) view returns(bool)
func (_MentoPool *MentoPoolCallerSession) LiquidityStrategy(strategy common.Address) (bool, error) {
	return _MentoPool.Contract.LiquidityStrategy(&_MentoPool.CallOpts, strategy)
}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_MentoPool *MentoPoolCaller) LpFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "lpFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_MentoPool *MentoPoolSession) LpFee() (*big.Int, error) {
	return _MentoPool.Contract.LpFee(&_MentoPool.CallOpts)
}

// LpFee is a free data retrieval call binding the contract method 0x704ce43e.
//
// Solidity: function lpFee() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) LpFee() (*big.Int, error) {
	return _MentoPool.Contract.LpFee(&_MentoPool.CallOpts)
}

// Metadata is a free data retrieval call binding the contract method 0x392f37e9.
//
// Solidity: function metadata() view returns(uint256 dec0, uint256 dec1, uint256 r0, uint256 r1, address t0, address t1)
func (_MentoPool *MentoPoolCaller) Metadata(opts *bind.CallOpts) (struct {
	Dec0 *big.Int
	Dec1 *big.Int
	R0   *big.Int
	R1   *big.Int
	T0   common.Address
	T1   common.Address
}, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "metadata")

	outstruct := new(struct {
		Dec0 *big.Int
		Dec1 *big.Int
		R0   *big.Int
		R1   *big.Int
		T0   common.Address
		T1   common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Dec0 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Dec1 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.R0 = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.R1 = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.T0 = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.T1 = *abi.ConvertType(out[5], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// Metadata is a free data retrieval call binding the contract method 0x392f37e9.
//
// Solidity: function metadata() view returns(uint256 dec0, uint256 dec1, uint256 r0, uint256 r1, address t0, address t1)
func (_MentoPool *MentoPoolSession) Metadata() (struct {
	Dec0 *big.Int
	Dec1 *big.Int
	R0   *big.Int
	R1   *big.Int
	T0   common.Address
	T1   common.Address
}, error) {
	return _MentoPool.Contract.Metadata(&_MentoPool.CallOpts)
}

// Metadata is a free data retrieval call binding the contract method 0x392f37e9.
//
// Solidity: function metadata() view returns(uint256 dec0, uint256 dec1, uint256 r0, uint256 r1, address t0, address t1)
func (_MentoPool *MentoPoolCallerSession) Metadata() (struct {
	Dec0 *big.Int
	Dec1 *big.Int
	R0   *big.Int
	R1   *big.Int
	T0   common.Address
	T1   common.Address
}, error) {
	return _MentoPool.Contract.Metadata(&_MentoPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MentoPool *MentoPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MentoPool *MentoPoolSession) Name() (string, error) {
	return _MentoPool.Contract.Name(&_MentoPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_MentoPool *MentoPoolCallerSession) Name() (string, error) {
	return _MentoPool.Contract.Name(&_MentoPool.CallOpts)
}

// OracleAdapter is a free data retrieval call binding the contract method 0x3d9f3163.
//
// Solidity: function oracleAdapter() view returns(address)
func (_MentoPool *MentoPoolCaller) OracleAdapter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "oracleAdapter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OracleAdapter is a free data retrieval call binding the contract method 0x3d9f3163.
//
// Solidity: function oracleAdapter() view returns(address)
func (_MentoPool *MentoPoolSession) OracleAdapter() (common.Address, error) {
	return _MentoPool.Contract.OracleAdapter(&_MentoPool.CallOpts)
}

// OracleAdapter is a free data retrieval call binding the contract method 0x3d9f3163.
//
// Solidity: function oracleAdapter() view returns(address)
func (_MentoPool *MentoPoolCallerSession) OracleAdapter() (common.Address, error) {
	return _MentoPool.Contract.OracleAdapter(&_MentoPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MentoPool *MentoPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MentoPool *MentoPoolSession) Owner() (common.Address, error) {
	return _MentoPool.Contract.Owner(&_MentoPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_MentoPool *MentoPoolCallerSession) Owner() (common.Address, error) {
	return _MentoPool.Contract.Owner(&_MentoPool.CallOpts)
}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_MentoPool *MentoPoolCaller) ProtocolFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "protocolFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_MentoPool *MentoPoolSession) ProtocolFee() (*big.Int, error) {
	return _MentoPool.Contract.ProtocolFee(&_MentoPool.CallOpts)
}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) ProtocolFee() (*big.Int, error) {
	return _MentoPool.Contract.ProtocolFee(&_MentoPool.CallOpts)
}

// ProtocolFeeRecipient is a free data retrieval call binding the contract method 0x64df049e.
//
// Solidity: function protocolFeeRecipient() view returns(address)
func (_MentoPool *MentoPoolCaller) ProtocolFeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "protocolFeeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ProtocolFeeRecipient is a free data retrieval call binding the contract method 0x64df049e.
//
// Solidity: function protocolFeeRecipient() view returns(address)
func (_MentoPool *MentoPoolSession) ProtocolFeeRecipient() (common.Address, error) {
	return _MentoPool.Contract.ProtocolFeeRecipient(&_MentoPool.CallOpts)
}

// ProtocolFeeRecipient is a free data retrieval call binding the contract method 0x64df049e.
//
// Solidity: function protocolFeeRecipient() view returns(address)
func (_MentoPool *MentoPoolCallerSession) ProtocolFeeRecipient() (common.Address, error) {
	return _MentoPool.Contract.ProtocolFeeRecipient(&_MentoPool.CallOpts)
}

// RebalanceIncentive is a free data retrieval call binding the contract method 0xd4ac7353.
//
// Solidity: function rebalanceIncentive() view returns(uint256)
func (_MentoPool *MentoPoolCaller) RebalanceIncentive(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "rebalanceIncentive")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RebalanceIncentive is a free data retrieval call binding the contract method 0xd4ac7353.
//
// Solidity: function rebalanceIncentive() view returns(uint256)
func (_MentoPool *MentoPoolSession) RebalanceIncentive() (*big.Int, error) {
	return _MentoPool.Contract.RebalanceIncentive(&_MentoPool.CallOpts)
}

// RebalanceIncentive is a free data retrieval call binding the contract method 0xd4ac7353.
//
// Solidity: function rebalanceIncentive() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) RebalanceIncentive() (*big.Int, error) {
	return _MentoPool.Contract.RebalanceIncentive(&_MentoPool.CallOpts)
}

// RebalanceThresholdAbove is a free data retrieval call binding the contract method 0x56bd16ab.
//
// Solidity: function rebalanceThresholdAbove() view returns(uint256)
func (_MentoPool *MentoPoolCaller) RebalanceThresholdAbove(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "rebalanceThresholdAbove")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RebalanceThresholdAbove is a free data retrieval call binding the contract method 0x56bd16ab.
//
// Solidity: function rebalanceThresholdAbove() view returns(uint256)
func (_MentoPool *MentoPoolSession) RebalanceThresholdAbove() (*big.Int, error) {
	return _MentoPool.Contract.RebalanceThresholdAbove(&_MentoPool.CallOpts)
}

// RebalanceThresholdAbove is a free data retrieval call binding the contract method 0x56bd16ab.
//
// Solidity: function rebalanceThresholdAbove() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) RebalanceThresholdAbove() (*big.Int, error) {
	return _MentoPool.Contract.RebalanceThresholdAbove(&_MentoPool.CallOpts)
}

// RebalanceThresholdBelow is a free data retrieval call binding the contract method 0x0c99c084.
//
// Solidity: function rebalanceThresholdBelow() view returns(uint256)
func (_MentoPool *MentoPoolCaller) RebalanceThresholdBelow(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "rebalanceThresholdBelow")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RebalanceThresholdBelow is a free data retrieval call binding the contract method 0x0c99c084.
//
// Solidity: function rebalanceThresholdBelow() view returns(uint256)
func (_MentoPool *MentoPoolSession) RebalanceThresholdBelow() (*big.Int, error) {
	return _MentoPool.Contract.RebalanceThresholdBelow(&_MentoPool.CallOpts)
}

// RebalanceThresholdBelow is a free data retrieval call binding the contract method 0x0c99c084.
//
// Solidity: function rebalanceThresholdBelow() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) RebalanceThresholdBelow() (*big.Int, error) {
	return _MentoPool.Contract.RebalanceThresholdBelow(&_MentoPool.CallOpts)
}

// ReferenceRateFeedID is a free data retrieval call binding the contract method 0xfb1a6375.
//
// Solidity: function referenceRateFeedID() view returns(address)
func (_MentoPool *MentoPoolCaller) ReferenceRateFeedID(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "referenceRateFeedID")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ReferenceRateFeedID is a free data retrieval call binding the contract method 0xfb1a6375.
//
// Solidity: function referenceRateFeedID() view returns(address)
func (_MentoPool *MentoPoolSession) ReferenceRateFeedID() (common.Address, error) {
	return _MentoPool.Contract.ReferenceRateFeedID(&_MentoPool.CallOpts)
}

// ReferenceRateFeedID is a free data retrieval call binding the contract method 0xfb1a6375.
//
// Solidity: function referenceRateFeedID() view returns(address)
func (_MentoPool *MentoPoolCallerSession) ReferenceRateFeedID() (common.Address, error) {
	return _MentoPool.Contract.ReferenceRateFeedID(&_MentoPool.CallOpts)
}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256)
func (_MentoPool *MentoPoolCaller) Reserve0(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "reserve0")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256)
func (_MentoPool *MentoPoolSession) Reserve0() (*big.Int, error) {
	return _MentoPool.Contract.Reserve0(&_MentoPool.CallOpts)
}

// Reserve0 is a free data retrieval call binding the contract method 0x443cb4bc.
//
// Solidity: function reserve0() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) Reserve0() (*big.Int, error) {
	return _MentoPool.Contract.Reserve0(&_MentoPool.CallOpts)
}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256)
func (_MentoPool *MentoPoolCaller) Reserve1(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "reserve1")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256)
func (_MentoPool *MentoPoolSession) Reserve1() (*big.Int, error) {
	return _MentoPool.Contract.Reserve1(&_MentoPool.CallOpts)
}

// Reserve1 is a free data retrieval call binding the contract method 0x5a76f25e.
//
// Solidity: function reserve1() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) Reserve1() (*big.Int, error) {
	return _MentoPool.Contract.Reserve1(&_MentoPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MentoPool *MentoPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MentoPool *MentoPoolSession) Symbol() (string, error) {
	return _MentoPool.Contract.Symbol(&_MentoPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_MentoPool *MentoPoolCallerSession) Symbol() (string, error) {
	return _MentoPool.Contract.Symbol(&_MentoPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_MentoPool *MentoPoolCaller) Token0(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "token0")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_MentoPool *MentoPoolSession) Token0() (common.Address, error) {
	return _MentoPool.Contract.Token0(&_MentoPool.CallOpts)
}

// Token0 is a free data retrieval call binding the contract method 0x0dfe1681.
//
// Solidity: function token0() view returns(address)
func (_MentoPool *MentoPoolCallerSession) Token0() (common.Address, error) {
	return _MentoPool.Contract.Token0(&_MentoPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_MentoPool *MentoPoolCaller) Token1(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "token1")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_MentoPool *MentoPoolSession) Token1() (common.Address, error) {
	return _MentoPool.Contract.Token1(&_MentoPool.CallOpts)
}

// Token1 is a free data retrieval call binding the contract method 0xd21220a7.
//
// Solidity: function token1() view returns(address)
func (_MentoPool *MentoPoolCallerSession) Token1() (common.Address, error) {
	return _MentoPool.Contract.Token1(&_MentoPool.CallOpts)
}

// Tokens is a free data retrieval call binding the contract method 0x9d63848a.
//
// Solidity: function tokens() view returns(address, address)
func (_MentoPool *MentoPoolCaller) Tokens(opts *bind.CallOpts) (common.Address, common.Address, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "tokens")

	if err != nil {
		return *new(common.Address), *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	out1 := *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return out0, out1, err

}

// Tokens is a free data retrieval call binding the contract method 0x9d63848a.
//
// Solidity: function tokens() view returns(address, address)
func (_MentoPool *MentoPoolSession) Tokens() (common.Address, common.Address, error) {
	return _MentoPool.Contract.Tokens(&_MentoPool.CallOpts)
}

// Tokens is a free data retrieval call binding the contract method 0x9d63848a.
//
// Solidity: function tokens() view returns(address, address)
func (_MentoPool *MentoPoolCallerSession) Tokens() (common.Address, common.Address, error) {
	return _MentoPool.Contract.Tokens(&_MentoPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MentoPool *MentoPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MentoPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MentoPool *MentoPoolSession) TotalSupply() (*big.Int, error) {
	return _MentoPool.Contract.TotalSupply(&_MentoPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_MentoPool *MentoPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _MentoPool.Contract.TotalSupply(&_MentoPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.Approve(&_MentoPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.Approve(&_MentoPool.TransactOpts, spender, amount)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_MentoPool *MentoPoolTransactor) Burn(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "burn", to)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_MentoPool *MentoPoolSession) Burn(to common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.Burn(&_MentoPool.TransactOpts, to)
}

// Burn is a paid mutator transaction binding the contract method 0x89afcb44.
//
// Solidity: function burn(address to) returns(uint256 amount0, uint256 amount1)
func (_MentoPool *MentoPoolTransactorSession) Burn(to common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.Burn(&_MentoPool.TransactOpts, to)
}

// ConfigureTradingLimit is a paid mutator transaction binding the contract method 0xda7ddb8f.
//
// Solidity: function configureTradingLimit(address token, uint256 limit0, uint256 limit1) returns()
func (_MentoPool *MentoPoolTransactor) ConfigureTradingLimit(opts *bind.TransactOpts, token common.Address, limit0 *big.Int, limit1 *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "configureTradingLimit", token, limit0, limit1)
}

// ConfigureTradingLimit is a paid mutator transaction binding the contract method 0xda7ddb8f.
//
// Solidity: function configureTradingLimit(address token, uint256 limit0, uint256 limit1) returns()
func (_MentoPool *MentoPoolSession) ConfigureTradingLimit(token common.Address, limit0 *big.Int, limit1 *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.ConfigureTradingLimit(&_MentoPool.TransactOpts, token, limit0, limit1)
}

// ConfigureTradingLimit is a paid mutator transaction binding the contract method 0xda7ddb8f.
//
// Solidity: function configureTradingLimit(address token, uint256 limit0, uint256 limit1) returns()
func (_MentoPool *MentoPoolTransactorSession) ConfigureTradingLimit(token common.Address, limit0 *big.Int, limit1 *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.ConfigureTradingLimit(&_MentoPool.TransactOpts, token, limit0, limit1)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MentoPool *MentoPoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MentoPool *MentoPoolSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.DecreaseAllowance(&_MentoPool.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_MentoPool *MentoPoolTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.DecreaseAllowance(&_MentoPool.TransactOpts, spender, subtractedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MentoPool *MentoPoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MentoPool *MentoPoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.IncreaseAllowance(&_MentoPool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_MentoPool *MentoPoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.IncreaseAllowance(&_MentoPool.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0xc20a9ca5.
//
// Solidity: function initialize(address _token0, address _token1, address _oracleAdapter, address _referenceRateFeedID, bool _invertRateFeed, address _initialOwner, (uint256,uint256,address,address,uint256,uint256,uint256) _params) returns()
func (_MentoPool *MentoPoolTransactor) Initialize(opts *bind.TransactOpts, _token0 common.Address, _token1 common.Address, _oracleAdapter common.Address, _referenceRateFeedID common.Address, _invertRateFeed bool, _initialOwner common.Address, _params IFPMMFPMMParams) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "initialize", _token0, _token1, _oracleAdapter, _referenceRateFeedID, _invertRateFeed, _initialOwner, _params)
}

// Initialize is a paid mutator transaction binding the contract method 0xc20a9ca5.
//
// Solidity: function initialize(address _token0, address _token1, address _oracleAdapter, address _referenceRateFeedID, bool _invertRateFeed, address _initialOwner, (uint256,uint256,address,address,uint256,uint256,uint256) _params) returns()
func (_MentoPool *MentoPoolSession) Initialize(_token0 common.Address, _token1 common.Address, _oracleAdapter common.Address, _referenceRateFeedID common.Address, _invertRateFeed bool, _initialOwner common.Address, _params IFPMMFPMMParams) (*types.Transaction, error) {
	return _MentoPool.Contract.Initialize(&_MentoPool.TransactOpts, _token0, _token1, _oracleAdapter, _referenceRateFeedID, _invertRateFeed, _initialOwner, _params)
}

// Initialize is a paid mutator transaction binding the contract method 0xc20a9ca5.
//
// Solidity: function initialize(address _token0, address _token1, address _oracleAdapter, address _referenceRateFeedID, bool _invertRateFeed, address _initialOwner, (uint256,uint256,address,address,uint256,uint256,uint256) _params) returns()
func (_MentoPool *MentoPoolTransactorSession) Initialize(_token0 common.Address, _token1 common.Address, _oracleAdapter common.Address, _referenceRateFeedID common.Address, _invertRateFeed bool, _initialOwner common.Address, _params IFPMMFPMMParams) (*types.Transaction, error) {
	return _MentoPool.Contract.Initialize(&_MentoPool.TransactOpts, _token0, _token1, _oracleAdapter, _referenceRateFeedID, _invertRateFeed, _initialOwner, _params)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_MentoPool *MentoPoolTransactor) Mint(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "mint", to)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_MentoPool *MentoPoolSession) Mint(to common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.Mint(&_MentoPool.TransactOpts, to)
}

// Mint is a paid mutator transaction binding the contract method 0x6a627842.
//
// Solidity: function mint(address to) returns(uint256 liquidity)
func (_MentoPool *MentoPoolTransactorSession) Mint(to common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.Mint(&_MentoPool.TransactOpts, to)
}

// Rebalance is a paid mutator transaction binding the contract method 0xc60801b7.
//
// Solidity: function rebalance(uint256 amount0Out, uint256 amount1Out, bytes data) returns()
func (_MentoPool *MentoPoolTransactor) Rebalance(opts *bind.TransactOpts, amount0Out *big.Int, amount1Out *big.Int, data []byte) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "rebalance", amount0Out, amount1Out, data)
}

// Rebalance is a paid mutator transaction binding the contract method 0xc60801b7.
//
// Solidity: function rebalance(uint256 amount0Out, uint256 amount1Out, bytes data) returns()
func (_MentoPool *MentoPoolSession) Rebalance(amount0Out *big.Int, amount1Out *big.Int, data []byte) (*types.Transaction, error) {
	return _MentoPool.Contract.Rebalance(&_MentoPool.TransactOpts, amount0Out, amount1Out, data)
}

// Rebalance is a paid mutator transaction binding the contract method 0xc60801b7.
//
// Solidity: function rebalance(uint256 amount0Out, uint256 amount1Out, bytes data) returns()
func (_MentoPool *MentoPoolTransactorSession) Rebalance(amount0Out *big.Int, amount1Out *big.Int, data []byte) (*types.Transaction, error) {
	return _MentoPool.Contract.Rebalance(&_MentoPool.TransactOpts, amount0Out, amount1Out, data)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MentoPool *MentoPoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MentoPool *MentoPoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _MentoPool.Contract.RenounceOwnership(&_MentoPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_MentoPool *MentoPoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _MentoPool.Contract.RenounceOwnership(&_MentoPool.TransactOpts)
}

// SetFeeSetter is a paid mutator transaction binding the contract method 0xb19805af.
//
// Solidity: function setFeeSetter(address _feeSetter) returns()
func (_MentoPool *MentoPoolTransactor) SetFeeSetter(opts *bind.TransactOpts, _feeSetter common.Address) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setFeeSetter", _feeSetter)
}

// SetFeeSetter is a paid mutator transaction binding the contract method 0xb19805af.
//
// Solidity: function setFeeSetter(address _feeSetter) returns()
func (_MentoPool *MentoPoolSession) SetFeeSetter(_feeSetter common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.SetFeeSetter(&_MentoPool.TransactOpts, _feeSetter)
}

// SetFeeSetter is a paid mutator transaction binding the contract method 0xb19805af.
//
// Solidity: function setFeeSetter(address _feeSetter) returns()
func (_MentoPool *MentoPoolTransactorSession) SetFeeSetter(_feeSetter common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.SetFeeSetter(&_MentoPool.TransactOpts, _feeSetter)
}

// SetInvertRateFeed is a paid mutator transaction binding the contract method 0x96cd3bce.
//
// Solidity: function setInvertRateFeed(bool _invertRateFeed) returns()
func (_MentoPool *MentoPoolTransactor) SetInvertRateFeed(opts *bind.TransactOpts, _invertRateFeed bool) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setInvertRateFeed", _invertRateFeed)
}

// SetInvertRateFeed is a paid mutator transaction binding the contract method 0x96cd3bce.
//
// Solidity: function setInvertRateFeed(bool _invertRateFeed) returns()
func (_MentoPool *MentoPoolSession) SetInvertRateFeed(_invertRateFeed bool) (*types.Transaction, error) {
	return _MentoPool.Contract.SetInvertRateFeed(&_MentoPool.TransactOpts, _invertRateFeed)
}

// SetInvertRateFeed is a paid mutator transaction binding the contract method 0x96cd3bce.
//
// Solidity: function setInvertRateFeed(bool _invertRateFeed) returns()
func (_MentoPool *MentoPoolTransactorSession) SetInvertRateFeed(_invertRateFeed bool) (*types.Transaction, error) {
	return _MentoPool.Contract.SetInvertRateFeed(&_MentoPool.TransactOpts, _invertRateFeed)
}

// SetLPFee is a paid mutator transaction binding the contract method 0x53cb6a5e.
//
// Solidity: function setLPFee(uint256 _lpFee) returns()
func (_MentoPool *MentoPoolTransactor) SetLPFee(opts *bind.TransactOpts, _lpFee *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setLPFee", _lpFee)
}

// SetLPFee is a paid mutator transaction binding the contract method 0x53cb6a5e.
//
// Solidity: function setLPFee(uint256 _lpFee) returns()
func (_MentoPool *MentoPoolSession) SetLPFee(_lpFee *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.SetLPFee(&_MentoPool.TransactOpts, _lpFee)
}

// SetLPFee is a paid mutator transaction binding the contract method 0x53cb6a5e.
//
// Solidity: function setLPFee(uint256 _lpFee) returns()
func (_MentoPool *MentoPoolTransactorSession) SetLPFee(_lpFee *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.SetLPFee(&_MentoPool.TransactOpts, _lpFee)
}

// SetLiquidityStrategy is a paid mutator transaction binding the contract method 0xcce441a3.
//
// Solidity: function setLiquidityStrategy(address strategy, bool state) returns()
func (_MentoPool *MentoPoolTransactor) SetLiquidityStrategy(opts *bind.TransactOpts, strategy common.Address, state bool) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setLiquidityStrategy", strategy, state)
}

// SetLiquidityStrategy is a paid mutator transaction binding the contract method 0xcce441a3.
//
// Solidity: function setLiquidityStrategy(address strategy, bool state) returns()
func (_MentoPool *MentoPoolSession) SetLiquidityStrategy(strategy common.Address, state bool) (*types.Transaction, error) {
	return _MentoPool.Contract.SetLiquidityStrategy(&_MentoPool.TransactOpts, strategy, state)
}

// SetLiquidityStrategy is a paid mutator transaction binding the contract method 0xcce441a3.
//
// Solidity: function setLiquidityStrategy(address strategy, bool state) returns()
func (_MentoPool *MentoPoolTransactorSession) SetLiquidityStrategy(strategy common.Address, state bool) (*types.Transaction, error) {
	return _MentoPool.Contract.SetLiquidityStrategy(&_MentoPool.TransactOpts, strategy, state)
}

// SetOracleAdapter is a paid mutator transaction binding the contract method 0xedb6d075.
//
// Solidity: function setOracleAdapter(address _oracleAdapter) returns()
func (_MentoPool *MentoPoolTransactor) SetOracleAdapter(opts *bind.TransactOpts, _oracleAdapter common.Address) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setOracleAdapter", _oracleAdapter)
}

// SetOracleAdapter is a paid mutator transaction binding the contract method 0xedb6d075.
//
// Solidity: function setOracleAdapter(address _oracleAdapter) returns()
func (_MentoPool *MentoPoolSession) SetOracleAdapter(_oracleAdapter common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.SetOracleAdapter(&_MentoPool.TransactOpts, _oracleAdapter)
}

// SetOracleAdapter is a paid mutator transaction binding the contract method 0xedb6d075.
//
// Solidity: function setOracleAdapter(address _oracleAdapter) returns()
func (_MentoPool *MentoPoolTransactorSession) SetOracleAdapter(_oracleAdapter common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.SetOracleAdapter(&_MentoPool.TransactOpts, _oracleAdapter)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x787dce3d.
//
// Solidity: function setProtocolFee(uint256 _protocolFee) returns()
func (_MentoPool *MentoPoolTransactor) SetProtocolFee(opts *bind.TransactOpts, _protocolFee *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setProtocolFee", _protocolFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x787dce3d.
//
// Solidity: function setProtocolFee(uint256 _protocolFee) returns()
func (_MentoPool *MentoPoolSession) SetProtocolFee(_protocolFee *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.SetProtocolFee(&_MentoPool.TransactOpts, _protocolFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x787dce3d.
//
// Solidity: function setProtocolFee(uint256 _protocolFee) returns()
func (_MentoPool *MentoPoolTransactorSession) SetProtocolFee(_protocolFee *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.SetProtocolFee(&_MentoPool.TransactOpts, _protocolFee)
}

// SetProtocolFeeRecipient is a paid mutator transaction binding the contract method 0xe521cb92.
//
// Solidity: function setProtocolFeeRecipient(address _protocolFeeRecipient) returns()
func (_MentoPool *MentoPoolTransactor) SetProtocolFeeRecipient(opts *bind.TransactOpts, _protocolFeeRecipient common.Address) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setProtocolFeeRecipient", _protocolFeeRecipient)
}

// SetProtocolFeeRecipient is a paid mutator transaction binding the contract method 0xe521cb92.
//
// Solidity: function setProtocolFeeRecipient(address _protocolFeeRecipient) returns()
func (_MentoPool *MentoPoolSession) SetProtocolFeeRecipient(_protocolFeeRecipient common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.SetProtocolFeeRecipient(&_MentoPool.TransactOpts, _protocolFeeRecipient)
}

// SetProtocolFeeRecipient is a paid mutator transaction binding the contract method 0xe521cb92.
//
// Solidity: function setProtocolFeeRecipient(address _protocolFeeRecipient) returns()
func (_MentoPool *MentoPoolTransactorSession) SetProtocolFeeRecipient(_protocolFeeRecipient common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.SetProtocolFeeRecipient(&_MentoPool.TransactOpts, _protocolFeeRecipient)
}

// SetRebalanceIncentive is a paid mutator transaction binding the contract method 0x63e979c1.
//
// Solidity: function setRebalanceIncentive(uint256 _rebalanceIncentive) returns()
func (_MentoPool *MentoPoolTransactor) SetRebalanceIncentive(opts *bind.TransactOpts, _rebalanceIncentive *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setRebalanceIncentive", _rebalanceIncentive)
}

// SetRebalanceIncentive is a paid mutator transaction binding the contract method 0x63e979c1.
//
// Solidity: function setRebalanceIncentive(uint256 _rebalanceIncentive) returns()
func (_MentoPool *MentoPoolSession) SetRebalanceIncentive(_rebalanceIncentive *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.SetRebalanceIncentive(&_MentoPool.TransactOpts, _rebalanceIncentive)
}

// SetRebalanceIncentive is a paid mutator transaction binding the contract method 0x63e979c1.
//
// Solidity: function setRebalanceIncentive(uint256 _rebalanceIncentive) returns()
func (_MentoPool *MentoPoolTransactorSession) SetRebalanceIncentive(_rebalanceIncentive *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.SetRebalanceIncentive(&_MentoPool.TransactOpts, _rebalanceIncentive)
}

// SetRebalanceThresholds is a paid mutator transaction binding the contract method 0xc6bf3420.
//
// Solidity: function setRebalanceThresholds(uint256 _rebalanceThresholdAbove, uint256 _rebalanceThresholdBelow) returns()
func (_MentoPool *MentoPoolTransactor) SetRebalanceThresholds(opts *bind.TransactOpts, _rebalanceThresholdAbove *big.Int, _rebalanceThresholdBelow *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setRebalanceThresholds", _rebalanceThresholdAbove, _rebalanceThresholdBelow)
}

// SetRebalanceThresholds is a paid mutator transaction binding the contract method 0xc6bf3420.
//
// Solidity: function setRebalanceThresholds(uint256 _rebalanceThresholdAbove, uint256 _rebalanceThresholdBelow) returns()
func (_MentoPool *MentoPoolSession) SetRebalanceThresholds(_rebalanceThresholdAbove *big.Int, _rebalanceThresholdBelow *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.SetRebalanceThresholds(&_MentoPool.TransactOpts, _rebalanceThresholdAbove, _rebalanceThresholdBelow)
}

// SetRebalanceThresholds is a paid mutator transaction binding the contract method 0xc6bf3420.
//
// Solidity: function setRebalanceThresholds(uint256 _rebalanceThresholdAbove, uint256 _rebalanceThresholdBelow) returns()
func (_MentoPool *MentoPoolTransactorSession) SetRebalanceThresholds(_rebalanceThresholdAbove *big.Int, _rebalanceThresholdBelow *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.SetRebalanceThresholds(&_MentoPool.TransactOpts, _rebalanceThresholdAbove, _rebalanceThresholdBelow)
}

// SetReferenceRateFeedID is a paid mutator transaction binding the contract method 0xe4da518a.
//
// Solidity: function setReferenceRateFeedID(address _referenceRateFeedID) returns()
func (_MentoPool *MentoPoolTransactor) SetReferenceRateFeedID(opts *bind.TransactOpts, _referenceRateFeedID common.Address) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "setReferenceRateFeedID", _referenceRateFeedID)
}

// SetReferenceRateFeedID is a paid mutator transaction binding the contract method 0xe4da518a.
//
// Solidity: function setReferenceRateFeedID(address _referenceRateFeedID) returns()
func (_MentoPool *MentoPoolSession) SetReferenceRateFeedID(_referenceRateFeedID common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.SetReferenceRateFeedID(&_MentoPool.TransactOpts, _referenceRateFeedID)
}

// SetReferenceRateFeedID is a paid mutator transaction binding the contract method 0xe4da518a.
//
// Solidity: function setReferenceRateFeedID(address _referenceRateFeedID) returns()
func (_MentoPool *MentoPoolTransactorSession) SetReferenceRateFeedID(_referenceRateFeedID common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.SetReferenceRateFeedID(&_MentoPool.TransactOpts, _referenceRateFeedID)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes data) returns()
func (_MentoPool *MentoPoolTransactor) Swap(opts *bind.TransactOpts, amount0Out *big.Int, amount1Out *big.Int, to common.Address, data []byte) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "swap", amount0Out, amount1Out, to, data)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes data) returns()
func (_MentoPool *MentoPoolSession) Swap(amount0Out *big.Int, amount1Out *big.Int, to common.Address, data []byte) (*types.Transaction, error) {
	return _MentoPool.Contract.Swap(&_MentoPool.TransactOpts, amount0Out, amount1Out, to, data)
}

// Swap is a paid mutator transaction binding the contract method 0x022c0d9f.
//
// Solidity: function swap(uint256 amount0Out, uint256 amount1Out, address to, bytes data) returns()
func (_MentoPool *MentoPoolTransactorSession) Swap(amount0Out *big.Int, amount1Out *big.Int, to common.Address, data []byte) (*types.Transaction, error) {
	return _MentoPool.Contract.Swap(&_MentoPool.TransactOpts, amount0Out, amount1Out, to, data)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.Transfer(&_MentoPool.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.Transfer(&_MentoPool.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.TransferFrom(&_MentoPool.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_MentoPool *MentoPoolTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _MentoPool.Contract.TransferFrom(&_MentoPool.TransactOpts, from, to, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MentoPool *MentoPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _MentoPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MentoPool *MentoPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.TransferOwnership(&_MentoPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_MentoPool *MentoPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _MentoPool.Contract.TransferOwnership(&_MentoPool.TransactOpts, newOwner)
}

// MentoPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the MentoPool contract.
type MentoPoolApprovalIterator struct {
	Event *MentoPoolApproval // Event containing the contract specifics and raw log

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
func (it *MentoPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolApproval)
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
		it.Event = new(MentoPoolApproval)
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
func (it *MentoPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolApproval represents a Approval event raised by the MentoPool contract.
type MentoPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_MentoPool *MentoPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*MentoPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolApprovalIterator{contract: _MentoPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_MentoPool *MentoPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *MentoPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolApproval)
				if err := _MentoPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_MentoPool *MentoPoolFilterer) ParseApproval(log types.Log) (*MentoPoolApproval, error) {
	event := new(MentoPoolApproval)
	if err := _MentoPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the MentoPool contract.
type MentoPoolBurnIterator struct {
	Event *MentoPoolBurn // Event containing the contract specifics and raw log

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
func (it *MentoPoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolBurn)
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
		it.Event = new(MentoPoolBurn)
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
func (it *MentoPoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolBurn represents a Burn event raised by the MentoPool contract.
type MentoPoolBurn struct {
	Sender    common.Address
	Amount0   *big.Int
	Amount1   *big.Int
	Liquidity *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0xd175a80c109434bb89948928ab2475a6647c94244cb70002197896423c883363.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_MentoPool *MentoPoolFilterer) FilterBurn(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*MentoPoolBurnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolBurnIterator{contract: _MentoPool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0xd175a80c109434bb89948928ab2475a6647c94244cb70002197896423c883363.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_MentoPool *MentoPoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *MentoPoolBurn, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "Burn", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolBurn)
				if err := _MentoPool.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0xd175a80c109434bb89948928ab2475a6647c94244cb70002197896423c883363.
//
// Solidity: event Burn(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_MentoPool *MentoPoolFilterer) ParseBurn(log types.Log) (*MentoPoolBurn, error) {
	event := new(MentoPoolBurn)
	if err := _MentoPool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolFeeSetterUpdatedIterator is returned from FilterFeeSetterUpdated and is used to iterate over the raw logs and unpacked data for FeeSetterUpdated events raised by the MentoPool contract.
type MentoPoolFeeSetterUpdatedIterator struct {
	Event *MentoPoolFeeSetterUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolFeeSetterUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolFeeSetterUpdated)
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
		it.Event = new(MentoPoolFeeSetterUpdated)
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
func (it *MentoPoolFeeSetterUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolFeeSetterUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolFeeSetterUpdated represents a FeeSetterUpdated event raised by the MentoPool contract.
type MentoPoolFeeSetterUpdated struct {
	OldFeeSetter common.Address
	NewFeeSetter common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterFeeSetterUpdated is a free log retrieval operation binding the contract event 0x83b887657b0e2cbbed6d7b9468d78fe27ce257d950e1c7e36572b3a24f82e41c.
//
// Solidity: event FeeSetterUpdated(address indexed oldFeeSetter, address indexed newFeeSetter)
func (_MentoPool *MentoPoolFilterer) FilterFeeSetterUpdated(opts *bind.FilterOpts, oldFeeSetter []common.Address, newFeeSetter []common.Address) (*MentoPoolFeeSetterUpdatedIterator, error) {

	var oldFeeSetterRule []interface{}
	for _, oldFeeSetterItem := range oldFeeSetter {
		oldFeeSetterRule = append(oldFeeSetterRule, oldFeeSetterItem)
	}
	var newFeeSetterRule []interface{}
	for _, newFeeSetterItem := range newFeeSetter {
		newFeeSetterRule = append(newFeeSetterRule, newFeeSetterItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "FeeSetterUpdated", oldFeeSetterRule, newFeeSetterRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolFeeSetterUpdatedIterator{contract: _MentoPool.contract, event: "FeeSetterUpdated", logs: logs, sub: sub}, nil
}

// WatchFeeSetterUpdated is a free log subscription operation binding the contract event 0x83b887657b0e2cbbed6d7b9468d78fe27ce257d950e1c7e36572b3a24f82e41c.
//
// Solidity: event FeeSetterUpdated(address indexed oldFeeSetter, address indexed newFeeSetter)
func (_MentoPool *MentoPoolFilterer) WatchFeeSetterUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolFeeSetterUpdated, oldFeeSetter []common.Address, newFeeSetter []common.Address) (event.Subscription, error) {

	var oldFeeSetterRule []interface{}
	for _, oldFeeSetterItem := range oldFeeSetter {
		oldFeeSetterRule = append(oldFeeSetterRule, oldFeeSetterItem)
	}
	var newFeeSetterRule []interface{}
	for _, newFeeSetterItem := range newFeeSetter {
		newFeeSetterRule = append(newFeeSetterRule, newFeeSetterItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "FeeSetterUpdated", oldFeeSetterRule, newFeeSetterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolFeeSetterUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "FeeSetterUpdated", log); err != nil {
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

// ParseFeeSetterUpdated is a log parse operation binding the contract event 0x83b887657b0e2cbbed6d7b9468d78fe27ce257d950e1c7e36572b3a24f82e41c.
//
// Solidity: event FeeSetterUpdated(address indexed oldFeeSetter, address indexed newFeeSetter)
func (_MentoPool *MentoPoolFilterer) ParseFeeSetterUpdated(log types.Log) (*MentoPoolFeeSetterUpdated, error) {
	event := new(MentoPoolFeeSetterUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "FeeSetterUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the MentoPool contract.
type MentoPoolInitializedIterator struct {
	Event *MentoPoolInitialized // Event containing the contract specifics and raw log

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
func (it *MentoPoolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolInitialized)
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
		it.Event = new(MentoPoolInitialized)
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
func (it *MentoPoolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolInitialized represents a Initialized event raised by the MentoPool contract.
type MentoPoolInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MentoPool *MentoPoolFilterer) FilterInitialized(opts *bind.FilterOpts) (*MentoPoolInitializedIterator, error) {

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &MentoPoolInitializedIterator{contract: _MentoPool.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MentoPool *MentoPoolFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *MentoPoolInitialized) (event.Subscription, error) {

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolInitialized)
				if err := _MentoPool.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_MentoPool *MentoPoolFilterer) ParseInitialized(log types.Log) (*MentoPoolInitialized, error) {
	event := new(MentoPoolInitialized)
	if err := _MentoPool.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolInvertRateFeedUpdatedIterator is returned from FilterInvertRateFeedUpdated and is used to iterate over the raw logs and unpacked data for InvertRateFeedUpdated events raised by the MentoPool contract.
type MentoPoolInvertRateFeedUpdatedIterator struct {
	Event *MentoPoolInvertRateFeedUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolInvertRateFeedUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolInvertRateFeedUpdated)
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
		it.Event = new(MentoPoolInvertRateFeedUpdated)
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
func (it *MentoPoolInvertRateFeedUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolInvertRateFeedUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolInvertRateFeedUpdated represents a InvertRateFeedUpdated event raised by the MentoPool contract.
type MentoPoolInvertRateFeedUpdated struct {
	OldInvertRateFeed bool
	NewInvertRateFeed bool
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterInvertRateFeedUpdated is a free log retrieval operation binding the contract event 0x00af8726a3679feb41b28b0996e403259aceb28ec6f3c6c3dc7a4c4fe6c8fce1.
//
// Solidity: event InvertRateFeedUpdated(bool oldInvertRateFeed, bool newInvertRateFeed)
func (_MentoPool *MentoPoolFilterer) FilterInvertRateFeedUpdated(opts *bind.FilterOpts) (*MentoPoolInvertRateFeedUpdatedIterator, error) {

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "InvertRateFeedUpdated")
	if err != nil {
		return nil, err
	}
	return &MentoPoolInvertRateFeedUpdatedIterator{contract: _MentoPool.contract, event: "InvertRateFeedUpdated", logs: logs, sub: sub}, nil
}

// WatchInvertRateFeedUpdated is a free log subscription operation binding the contract event 0x00af8726a3679feb41b28b0996e403259aceb28ec6f3c6c3dc7a4c4fe6c8fce1.
//
// Solidity: event InvertRateFeedUpdated(bool oldInvertRateFeed, bool newInvertRateFeed)
func (_MentoPool *MentoPoolFilterer) WatchInvertRateFeedUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolInvertRateFeedUpdated) (event.Subscription, error) {

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "InvertRateFeedUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolInvertRateFeedUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "InvertRateFeedUpdated", log); err != nil {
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

// ParseInvertRateFeedUpdated is a log parse operation binding the contract event 0x00af8726a3679feb41b28b0996e403259aceb28ec6f3c6c3dc7a4c4fe6c8fce1.
//
// Solidity: event InvertRateFeedUpdated(bool oldInvertRateFeed, bool newInvertRateFeed)
func (_MentoPool *MentoPoolFilterer) ParseInvertRateFeedUpdated(log types.Log) (*MentoPoolInvertRateFeedUpdated, error) {
	event := new(MentoPoolInvertRateFeedUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "InvertRateFeedUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolLPFeeUpdatedIterator is returned from FilterLPFeeUpdated and is used to iterate over the raw logs and unpacked data for LPFeeUpdated events raised by the MentoPool contract.
type MentoPoolLPFeeUpdatedIterator struct {
	Event *MentoPoolLPFeeUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolLPFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolLPFeeUpdated)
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
		it.Event = new(MentoPoolLPFeeUpdated)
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
func (it *MentoPoolLPFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolLPFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolLPFeeUpdated represents a LPFeeUpdated event raised by the MentoPool contract.
type MentoPoolLPFeeUpdated struct {
	OldFee *big.Int
	NewFee *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterLPFeeUpdated is a free log retrieval operation binding the contract event 0xb5d5dda8af4f1e40a5cc4aa66c39ca5aac7f90947261313b07527eb3bdd98bc7.
//
// Solidity: event LPFeeUpdated(uint256 oldFee, uint256 newFee)
func (_MentoPool *MentoPoolFilterer) FilterLPFeeUpdated(opts *bind.FilterOpts) (*MentoPoolLPFeeUpdatedIterator, error) {

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "LPFeeUpdated")
	if err != nil {
		return nil, err
	}
	return &MentoPoolLPFeeUpdatedIterator{contract: _MentoPool.contract, event: "LPFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchLPFeeUpdated is a free log subscription operation binding the contract event 0xb5d5dda8af4f1e40a5cc4aa66c39ca5aac7f90947261313b07527eb3bdd98bc7.
//
// Solidity: event LPFeeUpdated(uint256 oldFee, uint256 newFee)
func (_MentoPool *MentoPoolFilterer) WatchLPFeeUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolLPFeeUpdated) (event.Subscription, error) {

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "LPFeeUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolLPFeeUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "LPFeeUpdated", log); err != nil {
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

// ParseLPFeeUpdated is a log parse operation binding the contract event 0xb5d5dda8af4f1e40a5cc4aa66c39ca5aac7f90947261313b07527eb3bdd98bc7.
//
// Solidity: event LPFeeUpdated(uint256 oldFee, uint256 newFee)
func (_MentoPool *MentoPoolFilterer) ParseLPFeeUpdated(log types.Log) (*MentoPoolLPFeeUpdated, error) {
	event := new(MentoPoolLPFeeUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "LPFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolLiquidityStrategyUpdatedIterator is returned from FilterLiquidityStrategyUpdated and is used to iterate over the raw logs and unpacked data for LiquidityStrategyUpdated events raised by the MentoPool contract.
type MentoPoolLiquidityStrategyUpdatedIterator struct {
	Event *MentoPoolLiquidityStrategyUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolLiquidityStrategyUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolLiquidityStrategyUpdated)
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
		it.Event = new(MentoPoolLiquidityStrategyUpdated)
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
func (it *MentoPoolLiquidityStrategyUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolLiquidityStrategyUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolLiquidityStrategyUpdated represents a LiquidityStrategyUpdated event raised by the MentoPool contract.
type MentoPoolLiquidityStrategyUpdated struct {
	Strategy common.Address
	Status   bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterLiquidityStrategyUpdated is a free log retrieval operation binding the contract event 0x133037347700fe9a7e5fffb139c832853fc52536035550fc6bc3b3f6207fd875.
//
// Solidity: event LiquidityStrategyUpdated(address indexed strategy, bool status)
func (_MentoPool *MentoPoolFilterer) FilterLiquidityStrategyUpdated(opts *bind.FilterOpts, strategy []common.Address) (*MentoPoolLiquidityStrategyUpdatedIterator, error) {

	var strategyRule []interface{}
	for _, strategyItem := range strategy {
		strategyRule = append(strategyRule, strategyItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "LiquidityStrategyUpdated", strategyRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolLiquidityStrategyUpdatedIterator{contract: _MentoPool.contract, event: "LiquidityStrategyUpdated", logs: logs, sub: sub}, nil
}

// WatchLiquidityStrategyUpdated is a free log subscription operation binding the contract event 0x133037347700fe9a7e5fffb139c832853fc52536035550fc6bc3b3f6207fd875.
//
// Solidity: event LiquidityStrategyUpdated(address indexed strategy, bool status)
func (_MentoPool *MentoPoolFilterer) WatchLiquidityStrategyUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolLiquidityStrategyUpdated, strategy []common.Address) (event.Subscription, error) {

	var strategyRule []interface{}
	for _, strategyItem := range strategy {
		strategyRule = append(strategyRule, strategyItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "LiquidityStrategyUpdated", strategyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolLiquidityStrategyUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "LiquidityStrategyUpdated", log); err != nil {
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

// ParseLiquidityStrategyUpdated is a log parse operation binding the contract event 0x133037347700fe9a7e5fffb139c832853fc52536035550fc6bc3b3f6207fd875.
//
// Solidity: event LiquidityStrategyUpdated(address indexed strategy, bool status)
func (_MentoPool *MentoPoolFilterer) ParseLiquidityStrategyUpdated(log types.Log) (*MentoPoolLiquidityStrategyUpdated, error) {
	event := new(MentoPoolLiquidityStrategyUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "LiquidityStrategyUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the MentoPool contract.
type MentoPoolMintIterator struct {
	Event *MentoPoolMint // Event containing the contract specifics and raw log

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
func (it *MentoPoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolMint)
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
		it.Event = new(MentoPoolMint)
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
func (it *MentoPoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolMint represents a Mint event raised by the MentoPool contract.
type MentoPoolMint struct {
	Sender    common.Address
	Amount0   *big.Int
	Amount1   *big.Int
	Liquidity *big.Int
	To        common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0xa8137fff86647d8a402117b9c5dbda627f721d3773338fb9678c83e54ed39080.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_MentoPool *MentoPoolFilterer) FilterMint(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*MentoPoolMintIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "Mint", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolMintIterator{contract: _MentoPool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0xa8137fff86647d8a402117b9c5dbda627f721d3773338fb9678c83e54ed39080.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_MentoPool *MentoPoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *MentoPoolMint, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "Mint", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolMint)
				if err := _MentoPool.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0xa8137fff86647d8a402117b9c5dbda627f721d3773338fb9678c83e54ed39080.
//
// Solidity: event Mint(address indexed sender, uint256 amount0, uint256 amount1, uint256 liquidity, address indexed to)
func (_MentoPool *MentoPoolFilterer) ParseMint(log types.Log) (*MentoPoolMint, error) {
	event := new(MentoPoolMint)
	if err := _MentoPool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolOracleAdapterUpdatedIterator is returned from FilterOracleAdapterUpdated and is used to iterate over the raw logs and unpacked data for OracleAdapterUpdated events raised by the MentoPool contract.
type MentoPoolOracleAdapterUpdatedIterator struct {
	Event *MentoPoolOracleAdapterUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolOracleAdapterUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolOracleAdapterUpdated)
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
		it.Event = new(MentoPoolOracleAdapterUpdated)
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
func (it *MentoPoolOracleAdapterUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolOracleAdapterUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolOracleAdapterUpdated represents a OracleAdapterUpdated event raised by the MentoPool contract.
type MentoPoolOracleAdapterUpdated struct {
	OldOracleAdapter common.Address
	NewOracleAdapter common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterOracleAdapterUpdated is a free log retrieval operation binding the contract event 0xe4630e6e66d263636ccf946c97182b0edb7bbea539a79dfa121bab7444e83b79.
//
// Solidity: event OracleAdapterUpdated(address indexed oldOracleAdapter, address indexed newOracleAdapter)
func (_MentoPool *MentoPoolFilterer) FilterOracleAdapterUpdated(opts *bind.FilterOpts, oldOracleAdapter []common.Address, newOracleAdapter []common.Address) (*MentoPoolOracleAdapterUpdatedIterator, error) {

	var oldOracleAdapterRule []interface{}
	for _, oldOracleAdapterItem := range oldOracleAdapter {
		oldOracleAdapterRule = append(oldOracleAdapterRule, oldOracleAdapterItem)
	}
	var newOracleAdapterRule []interface{}
	for _, newOracleAdapterItem := range newOracleAdapter {
		newOracleAdapterRule = append(newOracleAdapterRule, newOracleAdapterItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "OracleAdapterUpdated", oldOracleAdapterRule, newOracleAdapterRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolOracleAdapterUpdatedIterator{contract: _MentoPool.contract, event: "OracleAdapterUpdated", logs: logs, sub: sub}, nil
}

// WatchOracleAdapterUpdated is a free log subscription operation binding the contract event 0xe4630e6e66d263636ccf946c97182b0edb7bbea539a79dfa121bab7444e83b79.
//
// Solidity: event OracleAdapterUpdated(address indexed oldOracleAdapter, address indexed newOracleAdapter)
func (_MentoPool *MentoPoolFilterer) WatchOracleAdapterUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolOracleAdapterUpdated, oldOracleAdapter []common.Address, newOracleAdapter []common.Address) (event.Subscription, error) {

	var oldOracleAdapterRule []interface{}
	for _, oldOracleAdapterItem := range oldOracleAdapter {
		oldOracleAdapterRule = append(oldOracleAdapterRule, oldOracleAdapterItem)
	}
	var newOracleAdapterRule []interface{}
	for _, newOracleAdapterItem := range newOracleAdapter {
		newOracleAdapterRule = append(newOracleAdapterRule, newOracleAdapterItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "OracleAdapterUpdated", oldOracleAdapterRule, newOracleAdapterRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolOracleAdapterUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "OracleAdapterUpdated", log); err != nil {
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

// ParseOracleAdapterUpdated is a log parse operation binding the contract event 0xe4630e6e66d263636ccf946c97182b0edb7bbea539a79dfa121bab7444e83b79.
//
// Solidity: event OracleAdapterUpdated(address indexed oldOracleAdapter, address indexed newOracleAdapter)
func (_MentoPool *MentoPoolFilterer) ParseOracleAdapterUpdated(log types.Log) (*MentoPoolOracleAdapterUpdated, error) {
	event := new(MentoPoolOracleAdapterUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "OracleAdapterUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the MentoPool contract.
type MentoPoolOwnershipTransferredIterator struct {
	Event *MentoPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *MentoPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolOwnershipTransferred)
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
		it.Event = new(MentoPoolOwnershipTransferred)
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
func (it *MentoPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolOwnershipTransferred represents a OwnershipTransferred event raised by the MentoPool contract.
type MentoPoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MentoPool *MentoPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*MentoPoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolOwnershipTransferredIterator{contract: _MentoPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_MentoPool *MentoPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *MentoPoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolOwnershipTransferred)
				if err := _MentoPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_MentoPool *MentoPoolFilterer) ParseOwnershipTransferred(log types.Log) (*MentoPoolOwnershipTransferred, error) {
	event := new(MentoPoolOwnershipTransferred)
	if err := _MentoPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolProtocolFeeRecipientUpdatedIterator is returned from FilterProtocolFeeRecipientUpdated and is used to iterate over the raw logs and unpacked data for ProtocolFeeRecipientUpdated events raised by the MentoPool contract.
type MentoPoolProtocolFeeRecipientUpdatedIterator struct {
	Event *MentoPoolProtocolFeeRecipientUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolProtocolFeeRecipientUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolProtocolFeeRecipientUpdated)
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
		it.Event = new(MentoPoolProtocolFeeRecipientUpdated)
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
func (it *MentoPoolProtocolFeeRecipientUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolProtocolFeeRecipientUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolProtocolFeeRecipientUpdated represents a ProtocolFeeRecipientUpdated event raised by the MentoPool contract.
type MentoPoolProtocolFeeRecipientUpdated struct {
	OldRecipient common.Address
	NewRecipient common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeRecipientUpdated is a free log retrieval operation binding the contract event 0xd3890fc76afcfc31cba1dcf2c27b50e2541e4d75039c981855b5b5e03682aea0.
//
// Solidity: event ProtocolFeeRecipientUpdated(address indexed oldRecipient, address indexed newRecipient)
func (_MentoPool *MentoPoolFilterer) FilterProtocolFeeRecipientUpdated(opts *bind.FilterOpts, oldRecipient []common.Address, newRecipient []common.Address) (*MentoPoolProtocolFeeRecipientUpdatedIterator, error) {

	var oldRecipientRule []interface{}
	for _, oldRecipientItem := range oldRecipient {
		oldRecipientRule = append(oldRecipientRule, oldRecipientItem)
	}
	var newRecipientRule []interface{}
	for _, newRecipientItem := range newRecipient {
		newRecipientRule = append(newRecipientRule, newRecipientItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "ProtocolFeeRecipientUpdated", oldRecipientRule, newRecipientRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolProtocolFeeRecipientUpdatedIterator{contract: _MentoPool.contract, event: "ProtocolFeeRecipientUpdated", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeRecipientUpdated is a free log subscription operation binding the contract event 0xd3890fc76afcfc31cba1dcf2c27b50e2541e4d75039c981855b5b5e03682aea0.
//
// Solidity: event ProtocolFeeRecipientUpdated(address indexed oldRecipient, address indexed newRecipient)
func (_MentoPool *MentoPoolFilterer) WatchProtocolFeeRecipientUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolProtocolFeeRecipientUpdated, oldRecipient []common.Address, newRecipient []common.Address) (event.Subscription, error) {

	var oldRecipientRule []interface{}
	for _, oldRecipientItem := range oldRecipient {
		oldRecipientRule = append(oldRecipientRule, oldRecipientItem)
	}
	var newRecipientRule []interface{}
	for _, newRecipientItem := range newRecipient {
		newRecipientRule = append(newRecipientRule, newRecipientItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "ProtocolFeeRecipientUpdated", oldRecipientRule, newRecipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolProtocolFeeRecipientUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "ProtocolFeeRecipientUpdated", log); err != nil {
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

// ParseProtocolFeeRecipientUpdated is a log parse operation binding the contract event 0xd3890fc76afcfc31cba1dcf2c27b50e2541e4d75039c981855b5b5e03682aea0.
//
// Solidity: event ProtocolFeeRecipientUpdated(address indexed oldRecipient, address indexed newRecipient)
func (_MentoPool *MentoPoolFilterer) ParseProtocolFeeRecipientUpdated(log types.Log) (*MentoPoolProtocolFeeRecipientUpdated, error) {
	event := new(MentoPoolProtocolFeeRecipientUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "ProtocolFeeRecipientUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolProtocolFeeUpdatedIterator is returned from FilterProtocolFeeUpdated and is used to iterate over the raw logs and unpacked data for ProtocolFeeUpdated events raised by the MentoPool contract.
type MentoPoolProtocolFeeUpdatedIterator struct {
	Event *MentoPoolProtocolFeeUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolProtocolFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolProtocolFeeUpdated)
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
		it.Event = new(MentoPoolProtocolFeeUpdated)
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
func (it *MentoPoolProtocolFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolProtocolFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolProtocolFeeUpdated represents a ProtocolFeeUpdated event raised by the MentoPool contract.
type MentoPoolProtocolFeeUpdated struct {
	OldFee *big.Int
	NewFee *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeUpdated is a free log retrieval operation binding the contract event 0xb404cac19fb1cbeff98d325795b08886e3cd8fe8cb1a2f193aac66f13fb239c3.
//
// Solidity: event ProtocolFeeUpdated(uint256 oldFee, uint256 newFee)
func (_MentoPool *MentoPoolFilterer) FilterProtocolFeeUpdated(opts *bind.FilterOpts) (*MentoPoolProtocolFeeUpdatedIterator, error) {

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "ProtocolFeeUpdated")
	if err != nil {
		return nil, err
	}
	return &MentoPoolProtocolFeeUpdatedIterator{contract: _MentoPool.contract, event: "ProtocolFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeUpdated is a free log subscription operation binding the contract event 0xb404cac19fb1cbeff98d325795b08886e3cd8fe8cb1a2f193aac66f13fb239c3.
//
// Solidity: event ProtocolFeeUpdated(uint256 oldFee, uint256 newFee)
func (_MentoPool *MentoPoolFilterer) WatchProtocolFeeUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolProtocolFeeUpdated) (event.Subscription, error) {

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "ProtocolFeeUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolProtocolFeeUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "ProtocolFeeUpdated", log); err != nil {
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

// ParseProtocolFeeUpdated is a log parse operation binding the contract event 0xb404cac19fb1cbeff98d325795b08886e3cd8fe8cb1a2f193aac66f13fb239c3.
//
// Solidity: event ProtocolFeeUpdated(uint256 oldFee, uint256 newFee)
func (_MentoPool *MentoPoolFilterer) ParseProtocolFeeUpdated(log types.Log) (*MentoPoolProtocolFeeUpdated, error) {
	event := new(MentoPoolProtocolFeeUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "ProtocolFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolRebalanceIncentiveUpdatedIterator is returned from FilterRebalanceIncentiveUpdated and is used to iterate over the raw logs and unpacked data for RebalanceIncentiveUpdated events raised by the MentoPool contract.
type MentoPoolRebalanceIncentiveUpdatedIterator struct {
	Event *MentoPoolRebalanceIncentiveUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolRebalanceIncentiveUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolRebalanceIncentiveUpdated)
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
		it.Event = new(MentoPoolRebalanceIncentiveUpdated)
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
func (it *MentoPoolRebalanceIncentiveUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolRebalanceIncentiveUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolRebalanceIncentiveUpdated represents a RebalanceIncentiveUpdated event raised by the MentoPool contract.
type MentoPoolRebalanceIncentiveUpdated struct {
	OldIncentive *big.Int
	NewIncentive *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRebalanceIncentiveUpdated is a free log retrieval operation binding the contract event 0xb273226859e3e49fd86c9ac8f721eaa74e677de0877db704918e0f43ec8d23bc.
//
// Solidity: event RebalanceIncentiveUpdated(uint256 oldIncentive, uint256 newIncentive)
func (_MentoPool *MentoPoolFilterer) FilterRebalanceIncentiveUpdated(opts *bind.FilterOpts) (*MentoPoolRebalanceIncentiveUpdatedIterator, error) {

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "RebalanceIncentiveUpdated")
	if err != nil {
		return nil, err
	}
	return &MentoPoolRebalanceIncentiveUpdatedIterator{contract: _MentoPool.contract, event: "RebalanceIncentiveUpdated", logs: logs, sub: sub}, nil
}

// WatchRebalanceIncentiveUpdated is a free log subscription operation binding the contract event 0xb273226859e3e49fd86c9ac8f721eaa74e677de0877db704918e0f43ec8d23bc.
//
// Solidity: event RebalanceIncentiveUpdated(uint256 oldIncentive, uint256 newIncentive)
func (_MentoPool *MentoPoolFilterer) WatchRebalanceIncentiveUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolRebalanceIncentiveUpdated) (event.Subscription, error) {

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "RebalanceIncentiveUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolRebalanceIncentiveUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "RebalanceIncentiveUpdated", log); err != nil {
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

// ParseRebalanceIncentiveUpdated is a log parse operation binding the contract event 0xb273226859e3e49fd86c9ac8f721eaa74e677de0877db704918e0f43ec8d23bc.
//
// Solidity: event RebalanceIncentiveUpdated(uint256 oldIncentive, uint256 newIncentive)
func (_MentoPool *MentoPoolFilterer) ParseRebalanceIncentiveUpdated(log types.Log) (*MentoPoolRebalanceIncentiveUpdated, error) {
	event := new(MentoPoolRebalanceIncentiveUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "RebalanceIncentiveUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolRebalanceThresholdUpdatedIterator is returned from FilterRebalanceThresholdUpdated and is used to iterate over the raw logs and unpacked data for RebalanceThresholdUpdated events raised by the MentoPool contract.
type MentoPoolRebalanceThresholdUpdatedIterator struct {
	Event *MentoPoolRebalanceThresholdUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolRebalanceThresholdUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolRebalanceThresholdUpdated)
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
		it.Event = new(MentoPoolRebalanceThresholdUpdated)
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
func (it *MentoPoolRebalanceThresholdUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolRebalanceThresholdUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolRebalanceThresholdUpdated represents a RebalanceThresholdUpdated event raised by the MentoPool contract.
type MentoPoolRebalanceThresholdUpdated struct {
	OldThresholdAbove *big.Int
	OldThresholdBelow *big.Int
	NewThresholdAbove *big.Int
	NewThresholdBelow *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRebalanceThresholdUpdated is a free log retrieval operation binding the contract event 0x77c5ddba87b3d3f970242eda9bb1263ade9e4aed3eca233d5fa1af00a574b025.
//
// Solidity: event RebalanceThresholdUpdated(uint256 oldThresholdAbove, uint256 oldThresholdBelow, uint256 newThresholdAbove, uint256 newThresholdBelow)
func (_MentoPool *MentoPoolFilterer) FilterRebalanceThresholdUpdated(opts *bind.FilterOpts) (*MentoPoolRebalanceThresholdUpdatedIterator, error) {

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "RebalanceThresholdUpdated")
	if err != nil {
		return nil, err
	}
	return &MentoPoolRebalanceThresholdUpdatedIterator{contract: _MentoPool.contract, event: "RebalanceThresholdUpdated", logs: logs, sub: sub}, nil
}

// WatchRebalanceThresholdUpdated is a free log subscription operation binding the contract event 0x77c5ddba87b3d3f970242eda9bb1263ade9e4aed3eca233d5fa1af00a574b025.
//
// Solidity: event RebalanceThresholdUpdated(uint256 oldThresholdAbove, uint256 oldThresholdBelow, uint256 newThresholdAbove, uint256 newThresholdBelow)
func (_MentoPool *MentoPoolFilterer) WatchRebalanceThresholdUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolRebalanceThresholdUpdated) (event.Subscription, error) {

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "RebalanceThresholdUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolRebalanceThresholdUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "RebalanceThresholdUpdated", log); err != nil {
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

// ParseRebalanceThresholdUpdated is a log parse operation binding the contract event 0x77c5ddba87b3d3f970242eda9bb1263ade9e4aed3eca233d5fa1af00a574b025.
//
// Solidity: event RebalanceThresholdUpdated(uint256 oldThresholdAbove, uint256 oldThresholdBelow, uint256 newThresholdAbove, uint256 newThresholdBelow)
func (_MentoPool *MentoPoolFilterer) ParseRebalanceThresholdUpdated(log types.Log) (*MentoPoolRebalanceThresholdUpdated, error) {
	event := new(MentoPoolRebalanceThresholdUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "RebalanceThresholdUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolRebalancedIterator is returned from FilterRebalanced and is used to iterate over the raw logs and unpacked data for Rebalanced events raised by the MentoPool contract.
type MentoPoolRebalancedIterator struct {
	Event *MentoPoolRebalanced // Event containing the contract specifics and raw log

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
func (it *MentoPoolRebalancedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolRebalanced)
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
		it.Event = new(MentoPoolRebalanced)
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
func (it *MentoPoolRebalancedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolRebalancedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolRebalanced represents a Rebalanced event raised by the MentoPool contract.
type MentoPoolRebalanced struct {
	Sender                common.Address
	PriceDifferenceBefore *big.Int
	PriceDifferenceAfter  *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterRebalanced is a free log retrieval operation binding the contract event 0x3645b7cfbb41ac8e6dcc3c4877ede2c60b467a0374b7a7fc7563f0a09580999e.
//
// Solidity: event Rebalanced(address indexed sender, uint256 priceDifferenceBefore, uint256 priceDifferenceAfter)
func (_MentoPool *MentoPoolFilterer) FilterRebalanced(opts *bind.FilterOpts, sender []common.Address) (*MentoPoolRebalancedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "Rebalanced", senderRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolRebalancedIterator{contract: _MentoPool.contract, event: "Rebalanced", logs: logs, sub: sub}, nil
}

// WatchRebalanced is a free log subscription operation binding the contract event 0x3645b7cfbb41ac8e6dcc3c4877ede2c60b467a0374b7a7fc7563f0a09580999e.
//
// Solidity: event Rebalanced(address indexed sender, uint256 priceDifferenceBefore, uint256 priceDifferenceAfter)
func (_MentoPool *MentoPoolFilterer) WatchRebalanced(opts *bind.WatchOpts, sink chan<- *MentoPoolRebalanced, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "Rebalanced", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolRebalanced)
				if err := _MentoPool.contract.UnpackLog(event, "Rebalanced", log); err != nil {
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

// ParseRebalanced is a log parse operation binding the contract event 0x3645b7cfbb41ac8e6dcc3c4877ede2c60b467a0374b7a7fc7563f0a09580999e.
//
// Solidity: event Rebalanced(address indexed sender, uint256 priceDifferenceBefore, uint256 priceDifferenceAfter)
func (_MentoPool *MentoPoolFilterer) ParseRebalanced(log types.Log) (*MentoPoolRebalanced, error) {
	event := new(MentoPoolRebalanced)
	if err := _MentoPool.contract.UnpackLog(event, "Rebalanced", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolReferenceRateFeedIDUpdatedIterator is returned from FilterReferenceRateFeedIDUpdated and is used to iterate over the raw logs and unpacked data for ReferenceRateFeedIDUpdated events raised by the MentoPool contract.
type MentoPoolReferenceRateFeedIDUpdatedIterator struct {
	Event *MentoPoolReferenceRateFeedIDUpdated // Event containing the contract specifics and raw log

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
func (it *MentoPoolReferenceRateFeedIDUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolReferenceRateFeedIDUpdated)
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
		it.Event = new(MentoPoolReferenceRateFeedIDUpdated)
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
func (it *MentoPoolReferenceRateFeedIDUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolReferenceRateFeedIDUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolReferenceRateFeedIDUpdated represents a ReferenceRateFeedIDUpdated event raised by the MentoPool contract.
type MentoPoolReferenceRateFeedIDUpdated struct {
	OldRateFeedID common.Address
	NewRateFeedID common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterReferenceRateFeedIDUpdated is a free log retrieval operation binding the contract event 0xc1ba25a60afffd747fd25304e169131b7ae93932f7f3e508a8cec0e18fa12842.
//
// Solidity: event ReferenceRateFeedIDUpdated(address indexed oldRateFeedID, address indexed newRateFeedID)
func (_MentoPool *MentoPoolFilterer) FilterReferenceRateFeedIDUpdated(opts *bind.FilterOpts, oldRateFeedID []common.Address, newRateFeedID []common.Address) (*MentoPoolReferenceRateFeedIDUpdatedIterator, error) {

	var oldRateFeedIDRule []interface{}
	for _, oldRateFeedIDItem := range oldRateFeedID {
		oldRateFeedIDRule = append(oldRateFeedIDRule, oldRateFeedIDItem)
	}
	var newRateFeedIDRule []interface{}
	for _, newRateFeedIDItem := range newRateFeedID {
		newRateFeedIDRule = append(newRateFeedIDRule, newRateFeedIDItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "ReferenceRateFeedIDUpdated", oldRateFeedIDRule, newRateFeedIDRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolReferenceRateFeedIDUpdatedIterator{contract: _MentoPool.contract, event: "ReferenceRateFeedIDUpdated", logs: logs, sub: sub}, nil
}

// WatchReferenceRateFeedIDUpdated is a free log subscription operation binding the contract event 0xc1ba25a60afffd747fd25304e169131b7ae93932f7f3e508a8cec0e18fa12842.
//
// Solidity: event ReferenceRateFeedIDUpdated(address indexed oldRateFeedID, address indexed newRateFeedID)
func (_MentoPool *MentoPoolFilterer) WatchReferenceRateFeedIDUpdated(opts *bind.WatchOpts, sink chan<- *MentoPoolReferenceRateFeedIDUpdated, oldRateFeedID []common.Address, newRateFeedID []common.Address) (event.Subscription, error) {

	var oldRateFeedIDRule []interface{}
	for _, oldRateFeedIDItem := range oldRateFeedID {
		oldRateFeedIDRule = append(oldRateFeedIDRule, oldRateFeedIDItem)
	}
	var newRateFeedIDRule []interface{}
	for _, newRateFeedIDItem := range newRateFeedID {
		newRateFeedIDRule = append(newRateFeedIDRule, newRateFeedIDItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "ReferenceRateFeedIDUpdated", oldRateFeedIDRule, newRateFeedIDRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolReferenceRateFeedIDUpdated)
				if err := _MentoPool.contract.UnpackLog(event, "ReferenceRateFeedIDUpdated", log); err != nil {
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

// ParseReferenceRateFeedIDUpdated is a log parse operation binding the contract event 0xc1ba25a60afffd747fd25304e169131b7ae93932f7f3e508a8cec0e18fa12842.
//
// Solidity: event ReferenceRateFeedIDUpdated(address indexed oldRateFeedID, address indexed newRateFeedID)
func (_MentoPool *MentoPoolFilterer) ParseReferenceRateFeedIDUpdated(log types.Log) (*MentoPoolReferenceRateFeedIDUpdated, error) {
	event := new(MentoPoolReferenceRateFeedIDUpdated)
	if err := _MentoPool.contract.UnpackLog(event, "ReferenceRateFeedIDUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the MentoPool contract.
type MentoPoolSwapIterator struct {
	Event *MentoPoolSwap // Event containing the contract specifics and raw log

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
func (it *MentoPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolSwap)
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
		it.Event = new(MentoPoolSwap)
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
func (it *MentoPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolSwap represents a Swap event raised by the MentoPool contract.
type MentoPoolSwap struct {
	Sender     common.Address
	Amount0In  *big.Int
	Amount1In  *big.Int
	Amount0Out *big.Int
	Amount1Out *big.Int
	To         common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to)
func (_MentoPool *MentoPoolFilterer) FilterSwap(opts *bind.FilterOpts, sender []common.Address, to []common.Address) (*MentoPoolSwapIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolSwapIterator{contract: _MentoPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to)
func (_MentoPool *MentoPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *MentoPoolSwap, sender []common.Address, to []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "Swap", senderRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolSwap)
				if err := _MentoPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xd78ad95fa46c994b6551d0da85fc275fe613ce37657fb8d5e3d130840159d822.
//
// Solidity: event Swap(address indexed sender, uint256 amount0In, uint256 amount1In, uint256 amount0Out, uint256 amount1Out, address indexed to)
func (_MentoPool *MentoPoolFilterer) ParseSwap(log types.Log) (*MentoPoolSwap, error) {
	event := new(MentoPoolSwap)
	if err := _MentoPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolTradingLimitConfiguredIterator is returned from FilterTradingLimitConfigured and is used to iterate over the raw logs and unpacked data for TradingLimitConfigured events raised by the MentoPool contract.
type MentoPoolTradingLimitConfiguredIterator struct {
	Event *MentoPoolTradingLimitConfigured // Event containing the contract specifics and raw log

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
func (it *MentoPoolTradingLimitConfiguredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolTradingLimitConfigured)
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
		it.Event = new(MentoPoolTradingLimitConfigured)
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
func (it *MentoPoolTradingLimitConfiguredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolTradingLimitConfiguredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolTradingLimitConfigured represents a TradingLimitConfigured event raised by the MentoPool contract.
type MentoPoolTradingLimitConfigured struct {
	Token  common.Address
	Config ITradingLimitsV2Config
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTradingLimitConfigured is a free log retrieval operation binding the contract event 0x0a59d45890c37e353ebb4ff4a00b4e5002b27b21e3a308daea7646097c12533f.
//
// Solidity: event TradingLimitConfigured(address indexed token, (int120,int120,uint8) config)
func (_MentoPool *MentoPoolFilterer) FilterTradingLimitConfigured(opts *bind.FilterOpts, token []common.Address) (*MentoPoolTradingLimitConfiguredIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "TradingLimitConfigured", tokenRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolTradingLimitConfiguredIterator{contract: _MentoPool.contract, event: "TradingLimitConfigured", logs: logs, sub: sub}, nil
}

// WatchTradingLimitConfigured is a free log subscription operation binding the contract event 0x0a59d45890c37e353ebb4ff4a00b4e5002b27b21e3a308daea7646097c12533f.
//
// Solidity: event TradingLimitConfigured(address indexed token, (int120,int120,uint8) config)
func (_MentoPool *MentoPoolFilterer) WatchTradingLimitConfigured(opts *bind.WatchOpts, sink chan<- *MentoPoolTradingLimitConfigured, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "TradingLimitConfigured", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolTradingLimitConfigured)
				if err := _MentoPool.contract.UnpackLog(event, "TradingLimitConfigured", log); err != nil {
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

// ParseTradingLimitConfigured is a log parse operation binding the contract event 0x0a59d45890c37e353ebb4ff4a00b4e5002b27b21e3a308daea7646097c12533f.
//
// Solidity: event TradingLimitConfigured(address indexed token, (int120,int120,uint8) config)
func (_MentoPool *MentoPoolFilterer) ParseTradingLimitConfigured(log types.Log) (*MentoPoolTradingLimitConfigured, error) {
	event := new(MentoPoolTradingLimitConfigured)
	if err := _MentoPool.contract.UnpackLog(event, "TradingLimitConfigured", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the MentoPool contract.
type MentoPoolTransferIterator struct {
	Event *MentoPoolTransfer // Event containing the contract specifics and raw log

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
func (it *MentoPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolTransfer)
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
		it.Event = new(MentoPoolTransfer)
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
func (it *MentoPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolTransfer represents a Transfer event raised by the MentoPool contract.
type MentoPoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_MentoPool *MentoPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*MentoPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &MentoPoolTransferIterator{contract: _MentoPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_MentoPool *MentoPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *MentoPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolTransfer)
				if err := _MentoPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_MentoPool *MentoPoolFilterer) ParseTransfer(log types.Log) (*MentoPoolTransfer, error) {
	event := new(MentoPoolTransfer)
	if err := _MentoPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MentoPoolUpdateReservesIterator is returned from FilterUpdateReserves and is used to iterate over the raw logs and unpacked data for UpdateReserves events raised by the MentoPool contract.
type MentoPoolUpdateReservesIterator struct {
	Event *MentoPoolUpdateReserves // Event containing the contract specifics and raw log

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
func (it *MentoPoolUpdateReservesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MentoPoolUpdateReserves)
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
		it.Event = new(MentoPoolUpdateReserves)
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
func (it *MentoPoolUpdateReservesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MentoPoolUpdateReservesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MentoPoolUpdateReserves represents a UpdateReserves event raised by the MentoPool contract.
type MentoPoolUpdateReserves struct {
	Reserve0       *big.Int
	Reserve1       *big.Int
	BlockTimestamp *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpdateReserves is a free log retrieval operation binding the contract event 0xf71a0e183fe1c86e734de92237976be5699cb46fd28373d6ace2f8eafea2857c.
//
// Solidity: event UpdateReserves(uint256 reserve0, uint256 reserve1, uint256 blockTimestamp)
func (_MentoPool *MentoPoolFilterer) FilterUpdateReserves(opts *bind.FilterOpts) (*MentoPoolUpdateReservesIterator, error) {

	logs, sub, err := _MentoPool.contract.FilterLogs(opts, "UpdateReserves")
	if err != nil {
		return nil, err
	}
	return &MentoPoolUpdateReservesIterator{contract: _MentoPool.contract, event: "UpdateReserves", logs: logs, sub: sub}, nil
}

// WatchUpdateReserves is a free log subscription operation binding the contract event 0xf71a0e183fe1c86e734de92237976be5699cb46fd28373d6ace2f8eafea2857c.
//
// Solidity: event UpdateReserves(uint256 reserve0, uint256 reserve1, uint256 blockTimestamp)
func (_MentoPool *MentoPoolFilterer) WatchUpdateReserves(opts *bind.WatchOpts, sink chan<- *MentoPoolUpdateReserves) (event.Subscription, error) {

	logs, sub, err := _MentoPool.contract.WatchLogs(opts, "UpdateReserves")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MentoPoolUpdateReserves)
				if err := _MentoPool.contract.UnpackLog(event, "UpdateReserves", log); err != nil {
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

// ParseUpdateReserves is a log parse operation binding the contract event 0xf71a0e183fe1c86e734de92237976be5699cb46fd28373d6ace2f8eafea2857c.
//
// Solidity: event UpdateReserves(uint256 reserve0, uint256 reserve1, uint256 blockTimestamp)
func (_MentoPool *MentoPoolFilterer) ParseUpdateReserves(log types.Log) (*MentoPoolUpdateReserves, error) {
	event := new(MentoPoolUpdateReserves)
	if err := _MentoPool.contract.UnpackLog(event, "UpdateReserves", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
