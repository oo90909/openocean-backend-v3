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

// IPriceOracleOracleAccumulatorQuery is an auto generated low-level Go binding around an user-defined struct.
type IPriceOracleOracleAccumulatorQuery struct {
	Variable uint8
	Ago      *big.Int
}

// IPriceOracleOracleAverageQuery is an auto generated low-level Go binding around an user-defined struct.
type IPriceOracleOracleAverageQuery struct {
	Variable uint8
	Secs     *big.Int
	Ago      *big.Int
}

// MetaStablePoolNewPoolParams is an auto generated low-level Go binding around an user-defined struct.
type MetaStablePoolNewPoolParams struct {
	Vault                  common.Address
	Name                   string
	Symbol                 string
	Tokens                 []common.Address
	RateProviders          []common.Address
	PriceRateCacheDuration []*big.Int
	AmplificationParameter *big.Int
	SwapFeePercentage      *big.Int
	PauseWindowDuration    *big.Int
	BufferPeriodDuration   *big.Int
	OracleEnabled          bool
	Owner                  common.Address
}

// BalancerV2MetaStablePoolMetaData contains all meta data concerning the BalancerV2MetaStablePool contract.
var BalancerV2MetaStablePoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"contractIRateProvider[]\",\"name\":\"rateProviders\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"priceRateCacheDuration\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"amplificationParameter\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodDuration\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"oracleEnabled\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"internalType\":\"structMetaStablePool.NewPoolParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"endValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"endTime\",\"type\":\"uint256\"}],\"name\":\"AmpUpdateStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentValue\",\"type\":\"uint256\"}],\"name\":\"AmpUpdateStopped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"OracleEnabledChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"PausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"name\":\"PriceRateCacheUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIRateProvider\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"cacheDuration\",\"type\":\"uint256\"}],\"name\":\"PriceRateProviderSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"SwapFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"getActionId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAmplificationParameter\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isUpdating\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"precision\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLargestSafeQueryWindow\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastInvariant\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lastInvariant\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lastInvariantAmp\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumIPriceOracle.Variable\",\"name\":\"variable\",\"type\":\"uint8\"}],\"name\":\"getLatest\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOracleMiscData\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"logInvariant\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"logTotalSupply\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"oracleSampleCreationTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oracleIndex\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"oracleEnabled\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumIPriceOracle.Variable\",\"name\":\"variable\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"ago\",\"type\":\"uint256\"}],\"internalType\":\"structIPriceOracle.OracleAccumulatorQuery[]\",\"name\":\"queries\",\"type\":\"tuple[]\"}],\"name\":\"getPastAccumulators\",\"outputs\":[{\"internalType\":\"int256[]\",\"name\":\"results\",\"type\":\"int256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPausedState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodEndTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getPriceRateCache\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"duration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expires\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRateProviders\",\"outputs\":[{\"internalType\":\"contractIRateProvider[]\",\"name\":\"providers\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getSample\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"logPairPrice\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"accLogPairPrice\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"logBptPrice\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"accLogBptPrice\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"logInvariant\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"accLogInvariant\",\"type\":\"int256\"},{\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getScalingFactors\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSwapFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"enumIPriceOracle.Variable\",\"name\":\"variable\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"secs\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"ago\",\"type\":\"uint256\"}],\"internalType\":\"structIPriceOracle.OracleAverageQuery[]\",\"name\":\"queries\",\"type\":\"tuple[]\"}],\"name\":\"getTimeWeightedAverage\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"results\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalSamples\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onExitPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"dueProtocolFeeAmounts\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onJoinPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"dueProtocolFeeAmounts\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryExit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryJoin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"poolConfig\",\"type\":\"bytes\"}],\"name\":\"setAssetManagerPoolConfig\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"duration\",\"type\":\"uint256\"}],\"name\":\"setPriceRateCacheDuration\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"setSwapFeePercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"rawEndValue\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endTime\",\"type\":\"uint256\"}],\"name\":\"startAmplificationParameterUpdate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stopAmplificationParameterUpdate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"updatePriceRateCache\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// BalancerV2MetaStablePoolABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV2MetaStablePoolMetaData.ABI instead.
var BalancerV2MetaStablePoolABI = BalancerV2MetaStablePoolMetaData.ABI

// BalancerV2MetaStablePool is an auto generated Go binding around an Ethereum contract.
type BalancerV2MetaStablePool struct {
	BalancerV2MetaStablePoolCaller     // Read-only binding to the contract
	BalancerV2MetaStablePoolTransactor // Write-only binding to the contract
	BalancerV2MetaStablePoolFilterer   // Log filterer for contract events
}

// BalancerV2MetaStablePoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV2MetaStablePoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2MetaStablePoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV2MetaStablePoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2MetaStablePoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV2MetaStablePoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2MetaStablePoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV2MetaStablePoolSession struct {
	Contract     *BalancerV2MetaStablePool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts             // Call options to use throughout this session
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// BalancerV2MetaStablePoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV2MetaStablePoolCallerSession struct {
	Contract *BalancerV2MetaStablePoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                   // Call options to use throughout this session
}

// BalancerV2MetaStablePoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV2MetaStablePoolTransactorSession struct {
	Contract     *BalancerV2MetaStablePoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                   // Transaction auth options to use throughout this session
}

// BalancerV2MetaStablePoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV2MetaStablePoolRaw struct {
	Contract *BalancerV2MetaStablePool // Generic contract binding to access the raw methods on
}

// BalancerV2MetaStablePoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV2MetaStablePoolCallerRaw struct {
	Contract *BalancerV2MetaStablePoolCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV2MetaStablePoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV2MetaStablePoolTransactorRaw struct {
	Contract *BalancerV2MetaStablePoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV2MetaStablePool creates a new instance of BalancerV2MetaStablePool, bound to a specific deployed contract.
func NewBalancerV2MetaStablePool(address common.Address, backend bind.ContractBackend) (*BalancerV2MetaStablePool, error) {
	contract, err := bindBalancerV2MetaStablePool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePool{BalancerV2MetaStablePoolCaller: BalancerV2MetaStablePoolCaller{contract: contract}, BalancerV2MetaStablePoolTransactor: BalancerV2MetaStablePoolTransactor{contract: contract}, BalancerV2MetaStablePoolFilterer: BalancerV2MetaStablePoolFilterer{contract: contract}}, nil
}

// NewBalancerV2MetaStablePoolCaller creates a new read-only instance of BalancerV2MetaStablePool, bound to a specific deployed contract.
func NewBalancerV2MetaStablePoolCaller(address common.Address, caller bind.ContractCaller) (*BalancerV2MetaStablePoolCaller, error) {
	contract, err := bindBalancerV2MetaStablePool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolCaller{contract: contract}, nil
}

// NewBalancerV2MetaStablePoolTransactor creates a new write-only instance of BalancerV2MetaStablePool, bound to a specific deployed contract.
func NewBalancerV2MetaStablePoolTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV2MetaStablePoolTransactor, error) {
	contract, err := bindBalancerV2MetaStablePool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolTransactor{contract: contract}, nil
}

// NewBalancerV2MetaStablePoolFilterer creates a new log filterer instance of BalancerV2MetaStablePool, bound to a specific deployed contract.
func NewBalancerV2MetaStablePoolFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV2MetaStablePoolFilterer, error) {
	contract, err := bindBalancerV2MetaStablePool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolFilterer{contract: contract}, nil
}

// bindBalancerV2MetaStablePool binds a generic wrapper to an already deployed contract.
func bindBalancerV2MetaStablePool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV2MetaStablePoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2MetaStablePool.Contract.BalancerV2MetaStablePoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.BalancerV2MetaStablePoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.BalancerV2MetaStablePoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2MetaStablePool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2MetaStablePool.Contract.DOMAINSEPARATOR(&_BalancerV2MetaStablePool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2MetaStablePool.Contract.DOMAINSEPARATOR(&_BalancerV2MetaStablePool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.Allowance(&_BalancerV2MetaStablePool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.Allowance(&_BalancerV2MetaStablePool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.BalanceOf(&_BalancerV2MetaStablePool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.BalanceOf(&_BalancerV2MetaStablePool.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) Decimals() (uint8, error) {
	return _BalancerV2MetaStablePool.Contract.Decimals(&_BalancerV2MetaStablePool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) Decimals() (uint8, error) {
	return _BalancerV2MetaStablePool.Contract.Decimals(&_BalancerV2MetaStablePool.CallOpts)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetActionId(opts *bind.CallOpts, selector [4]byte) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getActionId", selector)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2MetaStablePool.Contract.GetActionId(&_BalancerV2MetaStablePool.CallOpts, selector)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2MetaStablePool.Contract.GetActionId(&_BalancerV2MetaStablePool.CallOpts, selector)
}

// GetAmplificationParameter is a free data retrieval call binding the contract method 0x6daccffa.
//
// Solidity: function getAmplificationParameter() view returns(uint256 value, bool isUpdating, uint256 precision)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetAmplificationParameter(opts *bind.CallOpts) (struct {
	Value      *big.Int
	IsUpdating bool
	Precision  *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getAmplificationParameter")

	outstruct := new(struct {
		Value      *big.Int
		IsUpdating bool
		Precision  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Value = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.IsUpdating = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.Precision = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetAmplificationParameter is a free data retrieval call binding the contract method 0x6daccffa.
//
// Solidity: function getAmplificationParameter() view returns(uint256 value, bool isUpdating, uint256 precision)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetAmplificationParameter() (struct {
	Value      *big.Int
	IsUpdating bool
	Precision  *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetAmplificationParameter(&_BalancerV2MetaStablePool.CallOpts)
}

// GetAmplificationParameter is a free data retrieval call binding the contract method 0x6daccffa.
//
// Solidity: function getAmplificationParameter() view returns(uint256 value, bool isUpdating, uint256 precision)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetAmplificationParameter() (struct {
	Value      *big.Int
	IsUpdating bool
	Precision  *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetAmplificationParameter(&_BalancerV2MetaStablePool.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2MetaStablePool.Contract.GetAuthorizer(&_BalancerV2MetaStablePool.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2MetaStablePool.Contract.GetAuthorizer(&_BalancerV2MetaStablePool.CallOpts)
}

// GetLargestSafeQueryWindow is a free data retrieval call binding the contract method 0xffd088eb.
//
// Solidity: function getLargestSafeQueryWindow() pure returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetLargestSafeQueryWindow(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getLargestSafeQueryWindow")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLargestSafeQueryWindow is a free data retrieval call binding the contract method 0xffd088eb.
//
// Solidity: function getLargestSafeQueryWindow() pure returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetLargestSafeQueryWindow() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetLargestSafeQueryWindow(&_BalancerV2MetaStablePool.CallOpts)
}

// GetLargestSafeQueryWindow is a free data retrieval call binding the contract method 0xffd088eb.
//
// Solidity: function getLargestSafeQueryWindow() pure returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetLargestSafeQueryWindow() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetLargestSafeQueryWindow(&_BalancerV2MetaStablePool.CallOpts)
}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256 lastInvariant, uint256 lastInvariantAmp)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetLastInvariant(opts *bind.CallOpts) (struct {
	LastInvariant    *big.Int
	LastInvariantAmp *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getLastInvariant")

	outstruct := new(struct {
		LastInvariant    *big.Int
		LastInvariantAmp *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LastInvariant = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LastInvariantAmp = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256 lastInvariant, uint256 lastInvariantAmp)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetLastInvariant() (struct {
	LastInvariant    *big.Int
	LastInvariantAmp *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetLastInvariant(&_BalancerV2MetaStablePool.CallOpts)
}

// GetLastInvariant is a free data retrieval call binding the contract method 0x9b02cdde.
//
// Solidity: function getLastInvariant() view returns(uint256 lastInvariant, uint256 lastInvariantAmp)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetLastInvariant() (struct {
	LastInvariant    *big.Int
	LastInvariantAmp *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetLastInvariant(&_BalancerV2MetaStablePool.CallOpts)
}

// GetLatest is a free data retrieval call binding the contract method 0xb10be739.
//
// Solidity: function getLatest(uint8 variable) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetLatest(opts *bind.CallOpts, variable uint8) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getLatest", variable)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLatest is a free data retrieval call binding the contract method 0xb10be739.
//
// Solidity: function getLatest(uint8 variable) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetLatest(variable uint8) (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetLatest(&_BalancerV2MetaStablePool.CallOpts, variable)
}

// GetLatest is a free data retrieval call binding the contract method 0xb10be739.
//
// Solidity: function getLatest(uint8 variable) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetLatest(variable uint8) (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetLatest(&_BalancerV2MetaStablePool.CallOpts, variable)
}

// GetOracleMiscData is a free data retrieval call binding the contract method 0x1ed4eddc.
//
// Solidity: function getOracleMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetOracleMiscData(opts *bind.CallOpts) (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
}, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getOracleMiscData")

	outstruct := new(struct {
		LogInvariant                  *big.Int
		LogTotalSupply                *big.Int
		OracleSampleCreationTimestamp *big.Int
		OracleIndex                   *big.Int
		OracleEnabled                 bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LogInvariant = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LogTotalSupply = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.OracleSampleCreationTimestamp = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.OracleIndex = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.OracleEnabled = *abi.ConvertType(out[4], new(bool)).(*bool)

	return *outstruct, err

}

// GetOracleMiscData is a free data retrieval call binding the contract method 0x1ed4eddc.
//
// Solidity: function getOracleMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetOracleMiscData() (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetOracleMiscData(&_BalancerV2MetaStablePool.CallOpts)
}

// GetOracleMiscData is a free data retrieval call binding the contract method 0x1ed4eddc.
//
// Solidity: function getOracleMiscData() view returns(int256 logInvariant, int256 logTotalSupply, uint256 oracleSampleCreationTimestamp, uint256 oracleIndex, bool oracleEnabled)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetOracleMiscData() (struct {
	LogInvariant                  *big.Int
	LogTotalSupply                *big.Int
	OracleSampleCreationTimestamp *big.Int
	OracleIndex                   *big.Int
	OracleEnabled                 bool
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetOracleMiscData(&_BalancerV2MetaStablePool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetOwner() (common.Address, error) {
	return _BalancerV2MetaStablePool.Contract.GetOwner(&_BalancerV2MetaStablePool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetOwner() (common.Address, error) {
	return _BalancerV2MetaStablePool.Contract.GetOwner(&_BalancerV2MetaStablePool.CallOpts)
}

// GetPastAccumulators is a free data retrieval call binding the contract method 0x6b843239.
//
// Solidity: function getPastAccumulators((uint8,uint256)[] queries) view returns(int256[] results)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetPastAccumulators(opts *bind.CallOpts, queries []IPriceOracleOracleAccumulatorQuery) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getPastAccumulators", queries)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetPastAccumulators is a free data retrieval call binding the contract method 0x6b843239.
//
// Solidity: function getPastAccumulators((uint8,uint256)[] queries) view returns(int256[] results)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetPastAccumulators(queries []IPriceOracleOracleAccumulatorQuery) ([]*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetPastAccumulators(&_BalancerV2MetaStablePool.CallOpts, queries)
}

// GetPastAccumulators is a free data retrieval call binding the contract method 0x6b843239.
//
// Solidity: function getPastAccumulators((uint8,uint256)[] queries) view returns(int256[] results)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetPastAccumulators(queries []IPriceOracleOracleAccumulatorQuery) ([]*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetPastAccumulators(&_BalancerV2MetaStablePool.CallOpts, queries)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetPausedState(opts *bind.CallOpts) (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getPausedState")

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
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetPausedState(&_BalancerV2MetaStablePool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetPausedState(&_BalancerV2MetaStablePool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetPoolId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getPoolId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2MetaStablePool.Contract.GetPoolId(&_BalancerV2MetaStablePool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2MetaStablePool.Contract.GetPoolId(&_BalancerV2MetaStablePool.CallOpts)
}

// GetPriceRateCache is a free data retrieval call binding the contract method 0xb867ee5a.
//
// Solidity: function getPriceRateCache(address token) view returns(uint256 rate, uint256 duration, uint256 expires)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetPriceRateCache(opts *bind.CallOpts, token common.Address) (struct {
	Rate     *big.Int
	Duration *big.Int
	Expires  *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getPriceRateCache", token)

	outstruct := new(struct {
		Rate     *big.Int
		Duration *big.Int
		Expires  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Rate = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Duration = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Expires = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPriceRateCache is a free data retrieval call binding the contract method 0xb867ee5a.
//
// Solidity: function getPriceRateCache(address token) view returns(uint256 rate, uint256 duration, uint256 expires)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetPriceRateCache(token common.Address) (struct {
	Rate     *big.Int
	Duration *big.Int
	Expires  *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetPriceRateCache(&_BalancerV2MetaStablePool.CallOpts, token)
}

// GetPriceRateCache is a free data retrieval call binding the contract method 0xb867ee5a.
//
// Solidity: function getPriceRateCache(address token) view returns(uint256 rate, uint256 duration, uint256 expires)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetPriceRateCache(token common.Address) (struct {
	Rate     *big.Int
	Duration *big.Int
	Expires  *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetPriceRateCache(&_BalancerV2MetaStablePool.CallOpts, token)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetRate() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetRate(&_BalancerV2MetaStablePool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetRate() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetRate(&_BalancerV2MetaStablePool.CallOpts)
}

// GetRateProviders is a free data retrieval call binding the contract method 0x238a2d59.
//
// Solidity: function getRateProviders() view returns(address[] providers)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetRateProviders(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getRateProviders")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetRateProviders is a free data retrieval call binding the contract method 0x238a2d59.
//
// Solidity: function getRateProviders() view returns(address[] providers)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetRateProviders() ([]common.Address, error) {
	return _BalancerV2MetaStablePool.Contract.GetRateProviders(&_BalancerV2MetaStablePool.CallOpts)
}

// GetRateProviders is a free data retrieval call binding the contract method 0x238a2d59.
//
// Solidity: function getRateProviders() view returns(address[] providers)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetRateProviders() ([]common.Address, error) {
	return _BalancerV2MetaStablePool.Contract.GetRateProviders(&_BalancerV2MetaStablePool.CallOpts)
}

// GetSample is a free data retrieval call binding the contract method 0x60d1507c.
//
// Solidity: function getSample(uint256 index) view returns(int256 logPairPrice, int256 accLogPairPrice, int256 logBptPrice, int256 accLogBptPrice, int256 logInvariant, int256 accLogInvariant, uint256 timestamp)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetSample(opts *bind.CallOpts, index *big.Int) (struct {
	LogPairPrice    *big.Int
	AccLogPairPrice *big.Int
	LogBptPrice     *big.Int
	AccLogBptPrice  *big.Int
	LogInvariant    *big.Int
	AccLogInvariant *big.Int
	Timestamp       *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getSample", index)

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
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetSample(index *big.Int) (struct {
	LogPairPrice    *big.Int
	AccLogPairPrice *big.Int
	LogBptPrice     *big.Int
	AccLogBptPrice  *big.Int
	LogInvariant    *big.Int
	AccLogInvariant *big.Int
	Timestamp       *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetSample(&_BalancerV2MetaStablePool.CallOpts, index)
}

// GetSample is a free data retrieval call binding the contract method 0x60d1507c.
//
// Solidity: function getSample(uint256 index) view returns(int256 logPairPrice, int256 accLogPairPrice, int256 logBptPrice, int256 accLogBptPrice, int256 logInvariant, int256 accLogInvariant, uint256 timestamp)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetSample(index *big.Int) (struct {
	LogPairPrice    *big.Int
	AccLogPairPrice *big.Int
	LogBptPrice     *big.Int
	AccLogBptPrice  *big.Int
	LogInvariant    *big.Int
	AccLogInvariant *big.Int
	Timestamp       *big.Int
}, error) {
	return _BalancerV2MetaStablePool.Contract.GetSample(&_BalancerV2MetaStablePool.CallOpts, index)
}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetScalingFactors(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getScalingFactors")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetScalingFactors() ([]*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetScalingFactors(&_BalancerV2MetaStablePool.CallOpts)
}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetScalingFactors() ([]*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetScalingFactors(&_BalancerV2MetaStablePool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetSwapFeePercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getSwapFeePercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetSwapFeePercentage(&_BalancerV2MetaStablePool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetSwapFeePercentage(&_BalancerV2MetaStablePool.CallOpts)
}

// GetTimeWeightedAverage is a free data retrieval call binding the contract method 0x1dccd830.
//
// Solidity: function getTimeWeightedAverage((uint8,uint256,uint256)[] queries) view returns(uint256[] results)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetTimeWeightedAverage(opts *bind.CallOpts, queries []IPriceOracleOracleAverageQuery) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getTimeWeightedAverage", queries)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetTimeWeightedAverage is a free data retrieval call binding the contract method 0x1dccd830.
//
// Solidity: function getTimeWeightedAverage((uint8,uint256,uint256)[] queries) view returns(uint256[] results)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetTimeWeightedAverage(queries []IPriceOracleOracleAverageQuery) ([]*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetTimeWeightedAverage(&_BalancerV2MetaStablePool.CallOpts, queries)
}

// GetTimeWeightedAverage is a free data retrieval call binding the contract method 0x1dccd830.
//
// Solidity: function getTimeWeightedAverage((uint8,uint256,uint256)[] queries) view returns(uint256[] results)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetTimeWeightedAverage(queries []IPriceOracleOracleAverageQuery) ([]*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetTimeWeightedAverage(&_BalancerV2MetaStablePool.CallOpts, queries)
}

// GetTotalSamples is a free data retrieval call binding the contract method 0xb48b5b40.
//
// Solidity: function getTotalSamples() pure returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetTotalSamples(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getTotalSamples")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalSamples is a free data retrieval call binding the contract method 0xb48b5b40.
//
// Solidity: function getTotalSamples() pure returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetTotalSamples() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetTotalSamples(&_BalancerV2MetaStablePool.CallOpts)
}

// GetTotalSamples is a free data retrieval call binding the contract method 0xb48b5b40.
//
// Solidity: function getTotalSamples() pure returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetTotalSamples() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.GetTotalSamples(&_BalancerV2MetaStablePool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) GetVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "getVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) GetVault() (common.Address, error) {
	return _BalancerV2MetaStablePool.Contract.GetVault(&_BalancerV2MetaStablePool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) GetVault() (common.Address, error) {
	return _BalancerV2MetaStablePool.Contract.GetVault(&_BalancerV2MetaStablePool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) Name() (string, error) {
	return _BalancerV2MetaStablePool.Contract.Name(&_BalancerV2MetaStablePool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) Name() (string, error) {
	return _BalancerV2MetaStablePool.Contract.Name(&_BalancerV2MetaStablePool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.Nonces(&_BalancerV2MetaStablePool.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.Nonces(&_BalancerV2MetaStablePool.CallOpts, owner)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) Symbol() (string, error) {
	return _BalancerV2MetaStablePool.Contract.Symbol(&_BalancerV2MetaStablePool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) Symbol() (string, error) {
	return _BalancerV2MetaStablePool.Contract.Symbol(&_BalancerV2MetaStablePool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2MetaStablePool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.TotalSupply(&_BalancerV2MetaStablePool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolCallerSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2MetaStablePool.Contract.TotalSupply(&_BalancerV2MetaStablePool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.Approve(&_BalancerV2MetaStablePool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.Approve(&_BalancerV2MetaStablePool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "decreaseAllowance", spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.DecreaseAllowance(&_BalancerV2MetaStablePool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.DecreaseAllowance(&_BalancerV2MetaStablePool.TransactOpts, spender, amount)
}

// EnableOracle is a paid mutator transaction binding the contract method 0x292c914a.
//
// Solidity: function enableOracle() returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) EnableOracle(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "enableOracle")
}

// EnableOracle is a paid mutator transaction binding the contract method 0x292c914a.
//
// Solidity: function enableOracle() returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) EnableOracle() (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.EnableOracle(&_BalancerV2MetaStablePool.TransactOpts)
}

// EnableOracle is a paid mutator transaction binding the contract method 0x292c914a.
//
// Solidity: function enableOracle() returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) EnableOracle() (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.EnableOracle(&_BalancerV2MetaStablePool.TransactOpts)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.IncreaseAllowance(&_BalancerV2MetaStablePool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.IncreaseAllowance(&_BalancerV2MetaStablePool.TransactOpts, spender, addedValue)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsOut, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) OnExitPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "onExitPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsOut, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.OnExitPool(&_BalancerV2MetaStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsOut, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.OnExitPool(&_BalancerV2MetaStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) OnJoinPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "onJoinPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.OnJoinPool(&_BalancerV2MetaStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[] amountsIn, uint256[] dueProtocolFeeAmounts)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.OnJoinPool(&_BalancerV2MetaStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.Permit(&_BalancerV2MetaStablePool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.Permit(&_BalancerV2MetaStablePool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) QueryExit(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "queryExit", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.QueryExit(&_BalancerV2MetaStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.QueryExit(&_BalancerV2MetaStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) QueryJoin(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "queryJoin", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.QueryJoin(&_BalancerV2MetaStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.QueryJoin(&_BalancerV2MetaStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) SetAssetManagerPoolConfig(opts *bind.TransactOpts, token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "setAssetManagerPoolConfig", token, poolConfig)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) SetAssetManagerPoolConfig(token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.SetAssetManagerPoolConfig(&_BalancerV2MetaStablePool.TransactOpts, token, poolConfig)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) SetAssetManagerPoolConfig(token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.SetAssetManagerPoolConfig(&_BalancerV2MetaStablePool.TransactOpts, token, poolConfig)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) SetPaused(opts *bind.TransactOpts, paused bool) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "setPaused", paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.SetPaused(&_BalancerV2MetaStablePool.TransactOpts, paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.SetPaused(&_BalancerV2MetaStablePool.TransactOpts, paused)
}

// SetPriceRateCacheDuration is a paid mutator transaction binding the contract method 0xb7710251.
//
// Solidity: function setPriceRateCacheDuration(address token, uint256 duration) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) SetPriceRateCacheDuration(opts *bind.TransactOpts, token common.Address, duration *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "setPriceRateCacheDuration", token, duration)
}

// SetPriceRateCacheDuration is a paid mutator transaction binding the contract method 0xb7710251.
//
// Solidity: function setPriceRateCacheDuration(address token, uint256 duration) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) SetPriceRateCacheDuration(token common.Address, duration *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.SetPriceRateCacheDuration(&_BalancerV2MetaStablePool.TransactOpts, token, duration)
}

// SetPriceRateCacheDuration is a paid mutator transaction binding the contract method 0xb7710251.
//
// Solidity: function setPriceRateCacheDuration(address token, uint256 duration) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) SetPriceRateCacheDuration(token common.Address, duration *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.SetPriceRateCacheDuration(&_BalancerV2MetaStablePool.TransactOpts, token, duration)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) SetSwapFeePercentage(opts *bind.TransactOpts, swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "setSwapFeePercentage", swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.SetSwapFeePercentage(&_BalancerV2MetaStablePool.TransactOpts, swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.SetSwapFeePercentage(&_BalancerV2MetaStablePool.TransactOpts, swapFeePercentage)
}

// StartAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0x2f1a0bc9.
//
// Solidity: function startAmplificationParameterUpdate(uint256 rawEndValue, uint256 endTime) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) StartAmplificationParameterUpdate(opts *bind.TransactOpts, rawEndValue *big.Int, endTime *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "startAmplificationParameterUpdate", rawEndValue, endTime)
}

// StartAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0x2f1a0bc9.
//
// Solidity: function startAmplificationParameterUpdate(uint256 rawEndValue, uint256 endTime) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) StartAmplificationParameterUpdate(rawEndValue *big.Int, endTime *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.StartAmplificationParameterUpdate(&_BalancerV2MetaStablePool.TransactOpts, rawEndValue, endTime)
}

// StartAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0x2f1a0bc9.
//
// Solidity: function startAmplificationParameterUpdate(uint256 rawEndValue, uint256 endTime) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) StartAmplificationParameterUpdate(rawEndValue *big.Int, endTime *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.StartAmplificationParameterUpdate(&_BalancerV2MetaStablePool.TransactOpts, rawEndValue, endTime)
}

// StopAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0xeb0f24d6.
//
// Solidity: function stopAmplificationParameterUpdate() returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) StopAmplificationParameterUpdate(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "stopAmplificationParameterUpdate")
}

// StopAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0xeb0f24d6.
//
// Solidity: function stopAmplificationParameterUpdate() returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) StopAmplificationParameterUpdate() (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.StopAmplificationParameterUpdate(&_BalancerV2MetaStablePool.TransactOpts)
}

// StopAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0xeb0f24d6.
//
// Solidity: function stopAmplificationParameterUpdate() returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) StopAmplificationParameterUpdate() (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.StopAmplificationParameterUpdate(&_BalancerV2MetaStablePool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.Transfer(&_BalancerV2MetaStablePool.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.Transfer(&_BalancerV2MetaStablePool.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.TransferFrom(&_BalancerV2MetaStablePool.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.TransferFrom(&_BalancerV2MetaStablePool.TransactOpts, sender, recipient, amount)
}

// UpdatePriceRateCache is a paid mutator transaction binding the contract method 0xa0daaed0.
//
// Solidity: function updatePriceRateCache(address token) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactor) UpdatePriceRateCache(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.contract.Transact(opts, "updatePriceRateCache", token)
}

// UpdatePriceRateCache is a paid mutator transaction binding the contract method 0xa0daaed0.
//
// Solidity: function updatePriceRateCache(address token) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolSession) UpdatePriceRateCache(token common.Address) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.UpdatePriceRateCache(&_BalancerV2MetaStablePool.TransactOpts, token)
}

// UpdatePriceRateCache is a paid mutator transaction binding the contract method 0xa0daaed0.
//
// Solidity: function updatePriceRateCache(address token) returns()
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolTransactorSession) UpdatePriceRateCache(token common.Address) (*types.Transaction, error) {
	return _BalancerV2MetaStablePool.Contract.UpdatePriceRateCache(&_BalancerV2MetaStablePool.TransactOpts, token)
}

// BalancerV2MetaStablePoolAmpUpdateStartedIterator is returned from FilterAmpUpdateStarted and is used to iterate over the raw logs and unpacked data for AmpUpdateStarted events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolAmpUpdateStartedIterator struct {
	Event *BalancerV2MetaStablePoolAmpUpdateStarted // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolAmpUpdateStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolAmpUpdateStarted)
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
		it.Event = new(BalancerV2MetaStablePoolAmpUpdateStarted)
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
func (it *BalancerV2MetaStablePoolAmpUpdateStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolAmpUpdateStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolAmpUpdateStarted represents a AmpUpdateStarted event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolAmpUpdateStarted struct {
	StartValue *big.Int
	EndValue   *big.Int
	StartTime  *big.Int
	EndTime    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAmpUpdateStarted is a free log retrieval operation binding the contract event 0x1835882ee7a34ac194f717a35e09bb1d24c82a3b9d854ab6c9749525b714cdf2.
//
// Solidity: event AmpUpdateStarted(uint256 startValue, uint256 endValue, uint256 startTime, uint256 endTime)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterAmpUpdateStarted(opts *bind.FilterOpts) (*BalancerV2MetaStablePoolAmpUpdateStartedIterator, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "AmpUpdateStarted")
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolAmpUpdateStartedIterator{contract: _BalancerV2MetaStablePool.contract, event: "AmpUpdateStarted", logs: logs, sub: sub}, nil
}

// WatchAmpUpdateStarted is a free log subscription operation binding the contract event 0x1835882ee7a34ac194f717a35e09bb1d24c82a3b9d854ab6c9749525b714cdf2.
//
// Solidity: event AmpUpdateStarted(uint256 startValue, uint256 endValue, uint256 startTime, uint256 endTime)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchAmpUpdateStarted(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolAmpUpdateStarted) (event.Subscription, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "AmpUpdateStarted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolAmpUpdateStarted)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "AmpUpdateStarted", log); err != nil {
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

// ParseAmpUpdateStarted is a log parse operation binding the contract event 0x1835882ee7a34ac194f717a35e09bb1d24c82a3b9d854ab6c9749525b714cdf2.
//
// Solidity: event AmpUpdateStarted(uint256 startValue, uint256 endValue, uint256 startTime, uint256 endTime)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParseAmpUpdateStarted(log types.Log) (*BalancerV2MetaStablePoolAmpUpdateStarted, error) {
	event := new(BalancerV2MetaStablePoolAmpUpdateStarted)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "AmpUpdateStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2MetaStablePoolAmpUpdateStoppedIterator is returned from FilterAmpUpdateStopped and is used to iterate over the raw logs and unpacked data for AmpUpdateStopped events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolAmpUpdateStoppedIterator struct {
	Event *BalancerV2MetaStablePoolAmpUpdateStopped // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolAmpUpdateStoppedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolAmpUpdateStopped)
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
		it.Event = new(BalancerV2MetaStablePoolAmpUpdateStopped)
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
func (it *BalancerV2MetaStablePoolAmpUpdateStoppedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolAmpUpdateStoppedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolAmpUpdateStopped represents a AmpUpdateStopped event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolAmpUpdateStopped struct {
	CurrentValue *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAmpUpdateStopped is a free log retrieval operation binding the contract event 0xa0d01593e47e69d07e0ccd87bece09411e07dd1ed40ca8f2e7af2976542a0233.
//
// Solidity: event AmpUpdateStopped(uint256 currentValue)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterAmpUpdateStopped(opts *bind.FilterOpts) (*BalancerV2MetaStablePoolAmpUpdateStoppedIterator, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "AmpUpdateStopped")
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolAmpUpdateStoppedIterator{contract: _BalancerV2MetaStablePool.contract, event: "AmpUpdateStopped", logs: logs, sub: sub}, nil
}

// WatchAmpUpdateStopped is a free log subscription operation binding the contract event 0xa0d01593e47e69d07e0ccd87bece09411e07dd1ed40ca8f2e7af2976542a0233.
//
// Solidity: event AmpUpdateStopped(uint256 currentValue)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchAmpUpdateStopped(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolAmpUpdateStopped) (event.Subscription, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "AmpUpdateStopped")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolAmpUpdateStopped)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "AmpUpdateStopped", log); err != nil {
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

// ParseAmpUpdateStopped is a log parse operation binding the contract event 0xa0d01593e47e69d07e0ccd87bece09411e07dd1ed40ca8f2e7af2976542a0233.
//
// Solidity: event AmpUpdateStopped(uint256 currentValue)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParseAmpUpdateStopped(log types.Log) (*BalancerV2MetaStablePoolAmpUpdateStopped, error) {
	event := new(BalancerV2MetaStablePoolAmpUpdateStopped)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "AmpUpdateStopped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2MetaStablePoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolApprovalIterator struct {
	Event *BalancerV2MetaStablePoolApproval // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolApproval)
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
		it.Event = new(BalancerV2MetaStablePoolApproval)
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
func (it *BalancerV2MetaStablePoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolApproval represents a Approval event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*BalancerV2MetaStablePoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolApprovalIterator{contract: _BalancerV2MetaStablePool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolApproval)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParseApproval(log types.Log) (*BalancerV2MetaStablePoolApproval, error) {
	event := new(BalancerV2MetaStablePoolApproval)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2MetaStablePoolOracleEnabledChangedIterator is returned from FilterOracleEnabledChanged and is used to iterate over the raw logs and unpacked data for OracleEnabledChanged events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolOracleEnabledChangedIterator struct {
	Event *BalancerV2MetaStablePoolOracleEnabledChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolOracleEnabledChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolOracleEnabledChanged)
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
		it.Event = new(BalancerV2MetaStablePoolOracleEnabledChanged)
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
func (it *BalancerV2MetaStablePoolOracleEnabledChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolOracleEnabledChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolOracleEnabledChanged represents a OracleEnabledChanged event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolOracleEnabledChanged struct {
	Enabled bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOracleEnabledChanged is a free log retrieval operation binding the contract event 0x3e350b41e86a8e10f804ade6d35340d620be35569cc75ac943e8bb14ab80ead1.
//
// Solidity: event OracleEnabledChanged(bool enabled)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterOracleEnabledChanged(opts *bind.FilterOpts) (*BalancerV2MetaStablePoolOracleEnabledChangedIterator, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "OracleEnabledChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolOracleEnabledChangedIterator{contract: _BalancerV2MetaStablePool.contract, event: "OracleEnabledChanged", logs: logs, sub: sub}, nil
}

// WatchOracleEnabledChanged is a free log subscription operation binding the contract event 0x3e350b41e86a8e10f804ade6d35340d620be35569cc75ac943e8bb14ab80ead1.
//
// Solidity: event OracleEnabledChanged(bool enabled)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchOracleEnabledChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolOracleEnabledChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "OracleEnabledChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolOracleEnabledChanged)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "OracleEnabledChanged", log); err != nil {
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
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParseOracleEnabledChanged(log types.Log) (*BalancerV2MetaStablePoolOracleEnabledChanged, error) {
	event := new(BalancerV2MetaStablePoolOracleEnabledChanged)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "OracleEnabledChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2MetaStablePoolPausedStateChangedIterator is returned from FilterPausedStateChanged and is used to iterate over the raw logs and unpacked data for PausedStateChanged events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolPausedStateChangedIterator struct {
	Event *BalancerV2MetaStablePoolPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolPausedStateChanged)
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
		it.Event = new(BalancerV2MetaStablePoolPausedStateChanged)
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
func (it *BalancerV2MetaStablePoolPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolPausedStateChanged represents a PausedStateChanged event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolPausedStateChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPausedStateChanged is a free log retrieval operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterPausedStateChanged(opts *bind.FilterOpts) (*BalancerV2MetaStablePoolPausedStateChangedIterator, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolPausedStateChangedIterator{contract: _BalancerV2MetaStablePool.contract, event: "PausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchPausedStateChanged is a free log subscription operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolPausedStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolPausedStateChanged)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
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
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParsePausedStateChanged(log types.Log) (*BalancerV2MetaStablePoolPausedStateChanged, error) {
	event := new(BalancerV2MetaStablePoolPausedStateChanged)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2MetaStablePoolPriceRateCacheUpdatedIterator is returned from FilterPriceRateCacheUpdated and is used to iterate over the raw logs and unpacked data for PriceRateCacheUpdated events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolPriceRateCacheUpdatedIterator struct {
	Event *BalancerV2MetaStablePoolPriceRateCacheUpdated // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolPriceRateCacheUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolPriceRateCacheUpdated)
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
		it.Event = new(BalancerV2MetaStablePoolPriceRateCacheUpdated)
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
func (it *BalancerV2MetaStablePoolPriceRateCacheUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolPriceRateCacheUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolPriceRateCacheUpdated represents a PriceRateCacheUpdated event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolPriceRateCacheUpdated struct {
	Token common.Address
	Rate  *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterPriceRateCacheUpdated is a free log retrieval operation binding the contract event 0xc1a224b14823b63c7711127f125fbf592434682f38881ebb61408747a303affc.
//
// Solidity: event PriceRateCacheUpdated(address indexed token, uint256 rate)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterPriceRateCacheUpdated(opts *bind.FilterOpts, token []common.Address) (*BalancerV2MetaStablePoolPriceRateCacheUpdatedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "PriceRateCacheUpdated", tokenRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolPriceRateCacheUpdatedIterator{contract: _BalancerV2MetaStablePool.contract, event: "PriceRateCacheUpdated", logs: logs, sub: sub}, nil
}

// WatchPriceRateCacheUpdated is a free log subscription operation binding the contract event 0xc1a224b14823b63c7711127f125fbf592434682f38881ebb61408747a303affc.
//
// Solidity: event PriceRateCacheUpdated(address indexed token, uint256 rate)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchPriceRateCacheUpdated(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolPriceRateCacheUpdated, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "PriceRateCacheUpdated", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolPriceRateCacheUpdated)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "PriceRateCacheUpdated", log); err != nil {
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

// ParsePriceRateCacheUpdated is a log parse operation binding the contract event 0xc1a224b14823b63c7711127f125fbf592434682f38881ebb61408747a303affc.
//
// Solidity: event PriceRateCacheUpdated(address indexed token, uint256 rate)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParsePriceRateCacheUpdated(log types.Log) (*BalancerV2MetaStablePoolPriceRateCacheUpdated, error) {
	event := new(BalancerV2MetaStablePoolPriceRateCacheUpdated)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "PriceRateCacheUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2MetaStablePoolPriceRateProviderSetIterator is returned from FilterPriceRateProviderSet and is used to iterate over the raw logs and unpacked data for PriceRateProviderSet events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolPriceRateProviderSetIterator struct {
	Event *BalancerV2MetaStablePoolPriceRateProviderSet // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolPriceRateProviderSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolPriceRateProviderSet)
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
		it.Event = new(BalancerV2MetaStablePoolPriceRateProviderSet)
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
func (it *BalancerV2MetaStablePoolPriceRateProviderSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolPriceRateProviderSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolPriceRateProviderSet represents a PriceRateProviderSet event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolPriceRateProviderSet struct {
	Token         common.Address
	Provider      common.Address
	CacheDuration *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterPriceRateProviderSet is a free log retrieval operation binding the contract event 0xca6c2c5b6b44b5f3f0c08f0e28e5b6deda1cb38c3fe1113e8031d926c1e8c6d0.
//
// Solidity: event PriceRateProviderSet(address indexed token, address indexed provider, uint256 cacheDuration)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterPriceRateProviderSet(opts *bind.FilterOpts, token []common.Address, provider []common.Address) (*BalancerV2MetaStablePoolPriceRateProviderSetIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "PriceRateProviderSet", tokenRule, providerRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolPriceRateProviderSetIterator{contract: _BalancerV2MetaStablePool.contract, event: "PriceRateProviderSet", logs: logs, sub: sub}, nil
}

// WatchPriceRateProviderSet is a free log subscription operation binding the contract event 0xca6c2c5b6b44b5f3f0c08f0e28e5b6deda1cb38c3fe1113e8031d926c1e8c6d0.
//
// Solidity: event PriceRateProviderSet(address indexed token, address indexed provider, uint256 cacheDuration)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchPriceRateProviderSet(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolPriceRateProviderSet, token []common.Address, provider []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "PriceRateProviderSet", tokenRule, providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolPriceRateProviderSet)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "PriceRateProviderSet", log); err != nil {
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

// ParsePriceRateProviderSet is a log parse operation binding the contract event 0xca6c2c5b6b44b5f3f0c08f0e28e5b6deda1cb38c3fe1113e8031d926c1e8c6d0.
//
// Solidity: event PriceRateProviderSet(address indexed token, address indexed provider, uint256 cacheDuration)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParsePriceRateProviderSet(log types.Log) (*BalancerV2MetaStablePoolPriceRateProviderSet, error) {
	event := new(BalancerV2MetaStablePoolPriceRateProviderSet)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "PriceRateProviderSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2MetaStablePoolSwapFeePercentageChangedIterator is returned from FilterSwapFeePercentageChanged and is used to iterate over the raw logs and unpacked data for SwapFeePercentageChanged events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolSwapFeePercentageChangedIterator struct {
	Event *BalancerV2MetaStablePoolSwapFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolSwapFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolSwapFeePercentageChanged)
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
		it.Event = new(BalancerV2MetaStablePoolSwapFeePercentageChanged)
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
func (it *BalancerV2MetaStablePoolSwapFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolSwapFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolSwapFeePercentageChanged represents a SwapFeePercentageChanged event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolSwapFeePercentageChanged struct {
	SwapFeePercentage *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapFeePercentageChanged is a free log retrieval operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterSwapFeePercentageChanged(opts *bind.FilterOpts) (*BalancerV2MetaStablePoolSwapFeePercentageChangedIterator, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolSwapFeePercentageChangedIterator{contract: _BalancerV2MetaStablePool.contract, event: "SwapFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeePercentageChanged is a free log subscription operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchSwapFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolSwapFeePercentageChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolSwapFeePercentageChanged)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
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
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParseSwapFeePercentageChanged(log types.Log) (*BalancerV2MetaStablePoolSwapFeePercentageChanged, error) {
	event := new(BalancerV2MetaStablePoolSwapFeePercentageChanged)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2MetaStablePoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolTransferIterator struct {
	Event *BalancerV2MetaStablePoolTransfer // Event containing the contract specifics and raw log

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
func (it *BalancerV2MetaStablePoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2MetaStablePoolTransfer)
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
		it.Event = new(BalancerV2MetaStablePoolTransfer)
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
func (it *BalancerV2MetaStablePoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2MetaStablePoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2MetaStablePoolTransfer represents a Transfer event raised by the BalancerV2MetaStablePool contract.
type BalancerV2MetaStablePoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*BalancerV2MetaStablePoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2MetaStablePool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2MetaStablePoolTransferIterator{contract: _BalancerV2MetaStablePool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *BalancerV2MetaStablePoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2MetaStablePool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2MetaStablePoolTransfer)
				if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_BalancerV2MetaStablePool *BalancerV2MetaStablePoolFilterer) ParseTransfer(log types.Log) (*BalancerV2MetaStablePoolTransfer, error) {
	event := new(BalancerV2MetaStablePoolTransfer)
	if err := _BalancerV2MetaStablePool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
