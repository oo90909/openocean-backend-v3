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

// ComposableStablePoolNewPoolParams is an auto generated low-level Go binding around an user-defined struct.
type ComposableStablePoolNewPoolParams struct {
	Vault                           common.Address
	ProtocolFeeProvider             common.Address
	Name                            string
	Symbol                          string
	Tokens                          []common.Address
	RateProviders                   []common.Address
	TokenRateCacheDurations         []*big.Int
	ExemptFromYieldProtocolFeeFlags []bool
	AmplificationParameter          *big.Int
	SwapFeePercentage               *big.Int
	PauseWindowDuration             *big.Int
	BufferPeriodDuration            *big.Int
	Owner                           common.Address
}

// BalancerV2ComposableStablePoolMetaData contains all meta data concerning the BalancerV2ComposableStablePool contract.
var BalancerV2ComposableStablePoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"components\":[{\"internalType\":\"contractIVault\",\"name\":\"vault\",\"type\":\"address\"},{\"internalType\":\"contractIProtocolFeePercentagesProvider\",\"name\":\"protocolFeeProvider\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"symbol\",\"type\":\"string\"},{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"contractIRateProvider[]\",\"name\":\"rateProviders\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"tokenRateCacheDurations\",\"type\":\"uint256[]\"},{\"internalType\":\"bool[]\",\"name\":\"exemptFromYieldProtocolFeeFlags\",\"type\":\"bool[]\"},{\"internalType\":\"uint256\",\"name\":\"amplificationParameter\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodDuration\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"internalType\":\"structComposableStablePool.NewPoolParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"endValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startTime\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"endTime\",\"type\":\"uint256\"}],\"name\":\"AmpUpdateStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentValue\",\"type\":\"uint256\"}],\"name\":\"AmpUpdateStopped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"PausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"feeType\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"protocolFeePercentage\",\"type\":\"uint256\"}],\"name\":\"ProtocolFeePercentageCacheUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"RecoveryModeStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"SwapFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenIndex\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"name\":\"TokenRateCacheUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"tokenIndex\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"contractIRateProvider\",\"name\":\"provider\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"cacheDuration\",\"type\":\"uint256\"}],\"name\":\"TokenRateProviderSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DELEGATE_PROTOCOL_SWAP_FEES_SENTINEL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"disableRecoveryMode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"enableRecoveryMode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"getActionId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getActualSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAmplificationParameter\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isUpdating\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"precision\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBptIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDomainSeparator\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getLastJoinExitData\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lastJoinExitAmplification\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lastPostJoinExitInvariant\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinimumBpt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"getNextNonce\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPausedState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"bufferPeriodEndTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPoolId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"feeType\",\"type\":\"uint256\"}],\"name\":\"getProtocolFeePercentageCache\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolFeesCollector\",\"outputs\":[{\"internalType\":\"contractIProtocolFeesCollector\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolSwapFeeDelegation\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRateProviders\",\"outputs\":[{\"internalType\":\"contractIRateProvider[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getScalingFactors\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSwapFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getTokenRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getTokenRateCache\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"oldRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"duration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expires\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"inRecoveryMode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"isTokenExemptFromYieldProtocolFee\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onExitPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"onJoinPool\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryExit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"poolId\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256[]\",\"name\":\"balances\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"lastChangeBlock\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"protocolSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"queryJoin\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"amountsIn\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"poolConfig\",\"type\":\"bytes\"}],\"name\":\"setAssetManagerPoolConfig\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"setSwapFeePercentage\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"duration\",\"type\":\"uint256\"}],\"name\":\"setTokenRateCacheDuration\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"rawEndValue\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endTime\",\"type\":\"uint256\"}],\"name\":\"startAmplificationParameterUpdate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stopAmplificationParameterUpdate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"updateProtocolFeePercentageCache\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"updateTokenRateCache\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// BalancerV2ComposableStablePoolABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV2ComposableStablePoolMetaData.ABI instead.
var BalancerV2ComposableStablePoolABI = BalancerV2ComposableStablePoolMetaData.ABI

// BalancerV2ComposableStablePool is an auto generated Go binding around an Ethereum contract.
type BalancerV2ComposableStablePool struct {
	BalancerV2ComposableStablePoolCaller     // Read-only binding to the contract
	BalancerV2ComposableStablePoolTransactor // Write-only binding to the contract
	BalancerV2ComposableStablePoolFilterer   // Log filterer for contract events
}

// BalancerV2ComposableStablePoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV2ComposableStablePoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2ComposableStablePoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV2ComposableStablePoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2ComposableStablePoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV2ComposableStablePoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV2ComposableStablePoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV2ComposableStablePoolSession struct {
	Contract     *BalancerV2ComposableStablePool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts                   // Call options to use throughout this session
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// BalancerV2ComposableStablePoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV2ComposableStablePoolCallerSession struct {
	Contract *BalancerV2ComposableStablePoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                         // Call options to use throughout this session
}

// BalancerV2ComposableStablePoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV2ComposableStablePoolTransactorSession struct {
	Contract     *BalancerV2ComposableStablePoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                         // Transaction auth options to use throughout this session
}

// BalancerV2ComposableStablePoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV2ComposableStablePoolRaw struct {
	Contract *BalancerV2ComposableStablePool // Generic contract binding to access the raw methods on
}

// BalancerV2ComposableStablePoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV2ComposableStablePoolCallerRaw struct {
	Contract *BalancerV2ComposableStablePoolCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV2ComposableStablePoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV2ComposableStablePoolTransactorRaw struct {
	Contract *BalancerV2ComposableStablePoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV2ComposableStablePool creates a new instance of BalancerV2ComposableStablePool, bound to a specific deployed contract.
func NewBalancerV2ComposableStablePool(address common.Address, backend bind.ContractBackend) (*BalancerV2ComposableStablePool, error) {
	contract, err := bindBalancerV2ComposableStablePool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePool{BalancerV2ComposableStablePoolCaller: BalancerV2ComposableStablePoolCaller{contract: contract}, BalancerV2ComposableStablePoolTransactor: BalancerV2ComposableStablePoolTransactor{contract: contract}, BalancerV2ComposableStablePoolFilterer: BalancerV2ComposableStablePoolFilterer{contract: contract}}, nil
}

// NewBalancerV2ComposableStablePoolCaller creates a new read-only instance of BalancerV2ComposableStablePool, bound to a specific deployed contract.
func NewBalancerV2ComposableStablePoolCaller(address common.Address, caller bind.ContractCaller) (*BalancerV2ComposableStablePoolCaller, error) {
	contract, err := bindBalancerV2ComposableStablePool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolCaller{contract: contract}, nil
}

// NewBalancerV2ComposableStablePoolTransactor creates a new write-only instance of BalancerV2ComposableStablePool, bound to a specific deployed contract.
func NewBalancerV2ComposableStablePoolTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV2ComposableStablePoolTransactor, error) {
	contract, err := bindBalancerV2ComposableStablePool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolTransactor{contract: contract}, nil
}

// NewBalancerV2ComposableStablePoolFilterer creates a new log filterer instance of BalancerV2ComposableStablePool, bound to a specific deployed contract.
func NewBalancerV2ComposableStablePoolFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV2ComposableStablePoolFilterer, error) {
	contract, err := bindBalancerV2ComposableStablePool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolFilterer{contract: contract}, nil
}

// bindBalancerV2ComposableStablePool binds a generic wrapper to an already deployed contract.
func bindBalancerV2ComposableStablePool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV2ComposableStablePoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2ComposableStablePool.Contract.BalancerV2ComposableStablePoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.BalancerV2ComposableStablePoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.BalancerV2ComposableStablePoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV2ComposableStablePool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.contract.Transact(opts, method, params...)
}

// DELEGATEPROTOCOLSWAPFEESSENTINEL is a free data retrieval call binding the contract method 0xddf4627b.
//
// Solidity: function DELEGATE_PROTOCOL_SWAP_FEES_SENTINEL() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) DELEGATEPROTOCOLSWAPFEESSENTINEL(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "DELEGATE_PROTOCOL_SWAP_FEES_SENTINEL")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DELEGATEPROTOCOLSWAPFEESSENTINEL is a free data retrieval call binding the contract method 0xddf4627b.
//
// Solidity: function DELEGATE_PROTOCOL_SWAP_FEES_SENTINEL() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) DELEGATEPROTOCOLSWAPFEESSENTINEL() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.DELEGATEPROTOCOLSWAPFEESSENTINEL(&_BalancerV2ComposableStablePool.CallOpts)
}

// DELEGATEPROTOCOLSWAPFEESSENTINEL is a free data retrieval call binding the contract method 0xddf4627b.
//
// Solidity: function DELEGATE_PROTOCOL_SWAP_FEES_SENTINEL() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) DELEGATEPROTOCOLSWAPFEESSENTINEL() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.DELEGATEPROTOCOLSWAPFEESSENTINEL(&_BalancerV2ComposableStablePool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2ComposableStablePool.Contract.DOMAINSEPARATOR(&_BalancerV2ComposableStablePool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _BalancerV2ComposableStablePool.Contract.DOMAINSEPARATOR(&_BalancerV2ComposableStablePool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.Allowance(&_BalancerV2ComposableStablePool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.Allowance(&_BalancerV2ComposableStablePool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.BalanceOf(&_BalancerV2ComposableStablePool.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.BalanceOf(&_BalancerV2ComposableStablePool.CallOpts, account)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Decimals() (uint8, error) {
	return _BalancerV2ComposableStablePool.Contract.Decimals(&_BalancerV2ComposableStablePool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) Decimals() (uint8, error) {
	return _BalancerV2ComposableStablePool.Contract.Decimals(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetActionId(opts *bind.CallOpts, selector [4]byte) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getActionId", selector)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2ComposableStablePool.Contract.GetActionId(&_BalancerV2ComposableStablePool.CallOpts, selector)
}

// GetActionId is a free data retrieval call binding the contract method 0x851c1bb3.
//
// Solidity: function getActionId(bytes4 selector) view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetActionId(selector [4]byte) ([32]byte, error) {
	return _BalancerV2ComposableStablePool.Contract.GetActionId(&_BalancerV2ComposableStablePool.CallOpts, selector)
}

// GetActualSupply is a free data retrieval call binding the contract method 0x876f303b.
//
// Solidity: function getActualSupply() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetActualSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getActualSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetActualSupply is a free data retrieval call binding the contract method 0x876f303b.
//
// Solidity: function getActualSupply() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetActualSupply() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetActualSupply(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetActualSupply is a free data retrieval call binding the contract method 0x876f303b.
//
// Solidity: function getActualSupply() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetActualSupply() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetActualSupply(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetAmplificationParameter is a free data retrieval call binding the contract method 0x6daccffa.
//
// Solidity: function getAmplificationParameter() view returns(uint256 value, bool isUpdating, uint256 precision)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetAmplificationParameter(opts *bind.CallOpts) (struct {
	Value      *big.Int
	IsUpdating bool
	Precision  *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getAmplificationParameter")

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
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetAmplificationParameter() (struct {
	Value      *big.Int
	IsUpdating bool
	Precision  *big.Int
}, error) {
	return _BalancerV2ComposableStablePool.Contract.GetAmplificationParameter(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetAmplificationParameter is a free data retrieval call binding the contract method 0x6daccffa.
//
// Solidity: function getAmplificationParameter() view returns(uint256 value, bool isUpdating, uint256 precision)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetAmplificationParameter() (struct {
	Value      *big.Int
	IsUpdating bool
	Precision  *big.Int
}, error) {
	return _BalancerV2ComposableStablePool.Contract.GetAmplificationParameter(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetAuthorizer(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetAuthorizer(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetBptIndex is a free data retrieval call binding the contract method 0x82687a56.
//
// Solidity: function getBptIndex() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetBptIndex(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getBptIndex")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBptIndex is a free data retrieval call binding the contract method 0x82687a56.
//
// Solidity: function getBptIndex() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetBptIndex() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetBptIndex(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetBptIndex is a free data retrieval call binding the contract method 0x82687a56.
//
// Solidity: function getBptIndex() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetBptIndex() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetBptIndex(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetDomainSeparator is a free data retrieval call binding the contract method 0xed24911d.
//
// Solidity: function getDomainSeparator() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetDomainSeparator(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getDomainSeparator")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetDomainSeparator is a free data retrieval call binding the contract method 0xed24911d.
//
// Solidity: function getDomainSeparator() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetDomainSeparator() ([32]byte, error) {
	return _BalancerV2ComposableStablePool.Contract.GetDomainSeparator(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetDomainSeparator is a free data retrieval call binding the contract method 0xed24911d.
//
// Solidity: function getDomainSeparator() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetDomainSeparator() ([32]byte, error) {
	return _BalancerV2ComposableStablePool.Contract.GetDomainSeparator(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetLastJoinExitData is a free data retrieval call binding the contract method 0x3c975d51.
//
// Solidity: function getLastJoinExitData() view returns(uint256 lastJoinExitAmplification, uint256 lastPostJoinExitInvariant)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetLastJoinExitData(opts *bind.CallOpts) (struct {
	LastJoinExitAmplification *big.Int
	LastPostJoinExitInvariant *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getLastJoinExitData")

	outstruct := new(struct {
		LastJoinExitAmplification *big.Int
		LastPostJoinExitInvariant *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LastJoinExitAmplification = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LastPostJoinExitInvariant = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetLastJoinExitData is a free data retrieval call binding the contract method 0x3c975d51.
//
// Solidity: function getLastJoinExitData() view returns(uint256 lastJoinExitAmplification, uint256 lastPostJoinExitInvariant)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetLastJoinExitData() (struct {
	LastJoinExitAmplification *big.Int
	LastPostJoinExitInvariant *big.Int
}, error) {
	return _BalancerV2ComposableStablePool.Contract.GetLastJoinExitData(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetLastJoinExitData is a free data retrieval call binding the contract method 0x3c975d51.
//
// Solidity: function getLastJoinExitData() view returns(uint256 lastJoinExitAmplification, uint256 lastPostJoinExitInvariant)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetLastJoinExitData() (struct {
	LastJoinExitAmplification *big.Int
	LastPostJoinExitInvariant *big.Int
}, error) {
	return _BalancerV2ComposableStablePool.Contract.GetLastJoinExitData(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetMinimumBpt is a free data retrieval call binding the contract method 0x04842d4c.
//
// Solidity: function getMinimumBpt() pure returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetMinimumBpt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getMinimumBpt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMinimumBpt is a free data retrieval call binding the contract method 0x04842d4c.
//
// Solidity: function getMinimumBpt() pure returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetMinimumBpt() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetMinimumBpt(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetMinimumBpt is a free data retrieval call binding the contract method 0x04842d4c.
//
// Solidity: function getMinimumBpt() pure returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetMinimumBpt() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetMinimumBpt(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetNextNonce is a free data retrieval call binding the contract method 0x90193b7c.
//
// Solidity: function getNextNonce(address account) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetNextNonce(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getNextNonce", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNextNonce is a free data retrieval call binding the contract method 0x90193b7c.
//
// Solidity: function getNextNonce(address account) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetNextNonce(account common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetNextNonce(&_BalancerV2ComposableStablePool.CallOpts, account)
}

// GetNextNonce is a free data retrieval call binding the contract method 0x90193b7c.
//
// Solidity: function getNextNonce(address account) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetNextNonce(account common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetNextNonce(&_BalancerV2ComposableStablePool.CallOpts, account)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetOwner() (common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetOwner(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetOwner is a free data retrieval call binding the contract method 0x893d20e8.
//
// Solidity: function getOwner() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetOwner() (common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetOwner(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetPausedState(opts *bind.CallOpts) (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getPausedState")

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
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2ComposableStablePool.Contract.GetPausedState(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetPausedState is a free data retrieval call binding the contract method 0x1c0de051.
//
// Solidity: function getPausedState() view returns(bool paused, uint256 pauseWindowEndTime, uint256 bufferPeriodEndTime)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetPausedState() (struct {
	Paused              bool
	PauseWindowEndTime  *big.Int
	BufferPeriodEndTime *big.Int
}, error) {
	return _BalancerV2ComposableStablePool.Contract.GetPausedState(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetPoolId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getPoolId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2ComposableStablePool.Contract.GetPoolId(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetPoolId is a free data retrieval call binding the contract method 0x38fff2d0.
//
// Solidity: function getPoolId() view returns(bytes32)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetPoolId() ([32]byte, error) {
	return _BalancerV2ComposableStablePool.Contract.GetPoolId(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetProtocolFeePercentageCache is a free data retrieval call binding the contract method 0x70464016.
//
// Solidity: function getProtocolFeePercentageCache(uint256 feeType) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetProtocolFeePercentageCache(opts *bind.CallOpts, feeType *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getProtocolFeePercentageCache", feeType)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetProtocolFeePercentageCache is a free data retrieval call binding the contract method 0x70464016.
//
// Solidity: function getProtocolFeePercentageCache(uint256 feeType) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetProtocolFeePercentageCache(feeType *big.Int) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetProtocolFeePercentageCache(&_BalancerV2ComposableStablePool.CallOpts, feeType)
}

// GetProtocolFeePercentageCache is a free data retrieval call binding the contract method 0x70464016.
//
// Solidity: function getProtocolFeePercentageCache(uint256 feeType) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetProtocolFeePercentageCache(feeType *big.Int) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetProtocolFeePercentageCache(&_BalancerV2ComposableStablePool.CallOpts, feeType)
}

// GetProtocolFeesCollector is a free data retrieval call binding the contract method 0xd2946c2b.
//
// Solidity: function getProtocolFeesCollector() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetProtocolFeesCollector(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getProtocolFeesCollector")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetProtocolFeesCollector is a free data retrieval call binding the contract method 0xd2946c2b.
//
// Solidity: function getProtocolFeesCollector() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetProtocolFeesCollector() (common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetProtocolFeesCollector(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetProtocolFeesCollector is a free data retrieval call binding the contract method 0xd2946c2b.
//
// Solidity: function getProtocolFeesCollector() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetProtocolFeesCollector() (common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetProtocolFeesCollector(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetProtocolSwapFeeDelegation is a free data retrieval call binding the contract method 0x15b0015b.
//
// Solidity: function getProtocolSwapFeeDelegation() view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetProtocolSwapFeeDelegation(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getProtocolSwapFeeDelegation")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetProtocolSwapFeeDelegation is a free data retrieval call binding the contract method 0x15b0015b.
//
// Solidity: function getProtocolSwapFeeDelegation() view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetProtocolSwapFeeDelegation() (bool, error) {
	return _BalancerV2ComposableStablePool.Contract.GetProtocolSwapFeeDelegation(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetProtocolSwapFeeDelegation is a free data retrieval call binding the contract method 0x15b0015b.
//
// Solidity: function getProtocolSwapFeeDelegation() view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetProtocolSwapFeeDelegation() (bool, error) {
	return _BalancerV2ComposableStablePool.Contract.GetProtocolSwapFeeDelegation(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetRate() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetRate(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetRate is a free data retrieval call binding the contract method 0x679aefce.
//
// Solidity: function getRate() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetRate() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetRate(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetRateProviders is a free data retrieval call binding the contract method 0x238a2d59.
//
// Solidity: function getRateProviders() view returns(address[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetRateProviders(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getRateProviders")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetRateProviders is a free data retrieval call binding the contract method 0x238a2d59.
//
// Solidity: function getRateProviders() view returns(address[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetRateProviders() ([]common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetRateProviders(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetRateProviders is a free data retrieval call binding the contract method 0x238a2d59.
//
// Solidity: function getRateProviders() view returns(address[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetRateProviders() ([]common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetRateProviders(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetScalingFactors(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getScalingFactors")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetScalingFactors() ([]*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetScalingFactors(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetScalingFactors is a free data retrieval call binding the contract method 0x1dd746ea.
//
// Solidity: function getScalingFactors() view returns(uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetScalingFactors() ([]*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetScalingFactors(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetSwapFeePercentage(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getSwapFeePercentage")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetSwapFeePercentage(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetSwapFeePercentage is a free data retrieval call binding the contract method 0x55c67628.
//
// Solidity: function getSwapFeePercentage() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetSwapFeePercentage() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetSwapFeePercentage(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetTokenRate is a free data retrieval call binding the contract method 0x54dea00a.
//
// Solidity: function getTokenRate(address token) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetTokenRate(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getTokenRate", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTokenRate is a free data retrieval call binding the contract method 0x54dea00a.
//
// Solidity: function getTokenRate(address token) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetTokenRate(token common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetTokenRate(&_BalancerV2ComposableStablePool.CallOpts, token)
}

// GetTokenRate is a free data retrieval call binding the contract method 0x54dea00a.
//
// Solidity: function getTokenRate(address token) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetTokenRate(token common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.GetTokenRate(&_BalancerV2ComposableStablePool.CallOpts, token)
}

// GetTokenRateCache is a free data retrieval call binding the contract method 0x7f1260d1.
//
// Solidity: function getTokenRateCache(address token) view returns(uint256 rate, uint256 oldRate, uint256 duration, uint256 expires)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetTokenRateCache(opts *bind.CallOpts, token common.Address) (struct {
	Rate     *big.Int
	OldRate  *big.Int
	Duration *big.Int
	Expires  *big.Int
}, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getTokenRateCache", token)

	outstruct := new(struct {
		Rate     *big.Int
		OldRate  *big.Int
		Duration *big.Int
		Expires  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Rate = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.OldRate = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Duration = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Expires = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetTokenRateCache is a free data retrieval call binding the contract method 0x7f1260d1.
//
// Solidity: function getTokenRateCache(address token) view returns(uint256 rate, uint256 oldRate, uint256 duration, uint256 expires)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetTokenRateCache(token common.Address) (struct {
	Rate     *big.Int
	OldRate  *big.Int
	Duration *big.Int
	Expires  *big.Int
}, error) {
	return _BalancerV2ComposableStablePool.Contract.GetTokenRateCache(&_BalancerV2ComposableStablePool.CallOpts, token)
}

// GetTokenRateCache is a free data retrieval call binding the contract method 0x7f1260d1.
//
// Solidity: function getTokenRateCache(address token) view returns(uint256 rate, uint256 oldRate, uint256 duration, uint256 expires)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetTokenRateCache(token common.Address) (struct {
	Rate     *big.Int
	OldRate  *big.Int
	Duration *big.Int
	Expires  *big.Int
}, error) {
	return _BalancerV2ComposableStablePool.Contract.GetTokenRateCache(&_BalancerV2ComposableStablePool.CallOpts, token)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) GetVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "getVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) GetVault() (common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetVault(&_BalancerV2ComposableStablePool.CallOpts)
}

// GetVault is a free data retrieval call binding the contract method 0x8d928af8.
//
// Solidity: function getVault() view returns(address)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) GetVault() (common.Address, error) {
	return _BalancerV2ComposableStablePool.Contract.GetVault(&_BalancerV2ComposableStablePool.CallOpts)
}

// InRecoveryMode is a free data retrieval call binding the contract method 0xb35056b8.
//
// Solidity: function inRecoveryMode() view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) InRecoveryMode(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "inRecoveryMode")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// InRecoveryMode is a free data retrieval call binding the contract method 0xb35056b8.
//
// Solidity: function inRecoveryMode() view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) InRecoveryMode() (bool, error) {
	return _BalancerV2ComposableStablePool.Contract.InRecoveryMode(&_BalancerV2ComposableStablePool.CallOpts)
}

// InRecoveryMode is a free data retrieval call binding the contract method 0xb35056b8.
//
// Solidity: function inRecoveryMode() view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) InRecoveryMode() (bool, error) {
	return _BalancerV2ComposableStablePool.Contract.InRecoveryMode(&_BalancerV2ComposableStablePool.CallOpts)
}

// IsTokenExemptFromYieldProtocolFee is a free data retrieval call binding the contract method 0xab7759f1.
//
// Solidity: function isTokenExemptFromYieldProtocolFee(address token) view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) IsTokenExemptFromYieldProtocolFee(opts *bind.CallOpts, token common.Address) (bool, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "isTokenExemptFromYieldProtocolFee", token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTokenExemptFromYieldProtocolFee is a free data retrieval call binding the contract method 0xab7759f1.
//
// Solidity: function isTokenExemptFromYieldProtocolFee(address token) view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) IsTokenExemptFromYieldProtocolFee(token common.Address) (bool, error) {
	return _BalancerV2ComposableStablePool.Contract.IsTokenExemptFromYieldProtocolFee(&_BalancerV2ComposableStablePool.CallOpts, token)
}

// IsTokenExemptFromYieldProtocolFee is a free data retrieval call binding the contract method 0xab7759f1.
//
// Solidity: function isTokenExemptFromYieldProtocolFee(address token) view returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) IsTokenExemptFromYieldProtocolFee(token common.Address) (bool, error) {
	return _BalancerV2ComposableStablePool.Contract.IsTokenExemptFromYieldProtocolFee(&_BalancerV2ComposableStablePool.CallOpts, token)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Name() (string, error) {
	return _BalancerV2ComposableStablePool.Contract.Name(&_BalancerV2ComposableStablePool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) Name() (string, error) {
	return _BalancerV2ComposableStablePool.Contract.Name(&_BalancerV2ComposableStablePool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.Nonces(&_BalancerV2ComposableStablePool.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.Nonces(&_BalancerV2ComposableStablePool.CallOpts, owner)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Symbol() (string, error) {
	return _BalancerV2ComposableStablePool.Contract.Symbol(&_BalancerV2ComposableStablePool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) Symbol() (string, error) {
	return _BalancerV2ComposableStablePool.Contract.Symbol(&_BalancerV2ComposableStablePool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV2ComposableStablePool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.TotalSupply(&_BalancerV2ComposableStablePool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolCallerSession) TotalSupply() (*big.Int, error) {
	return _BalancerV2ComposableStablePool.Contract.TotalSupply(&_BalancerV2ComposableStablePool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Approve(&_BalancerV2ComposableStablePool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Approve(&_BalancerV2ComposableStablePool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "decreaseAllowance", spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.DecreaseAllowance(&_BalancerV2ComposableStablePool.TransactOpts, spender, amount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) DecreaseAllowance(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.DecreaseAllowance(&_BalancerV2ComposableStablePool.TransactOpts, spender, amount)
}

// DisableRecoveryMode is a paid mutator transaction binding the contract method 0xb7b814fc.
//
// Solidity: function disableRecoveryMode() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) DisableRecoveryMode(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "disableRecoveryMode")
}

// DisableRecoveryMode is a paid mutator transaction binding the contract method 0xb7b814fc.
//
// Solidity: function disableRecoveryMode() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) DisableRecoveryMode() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.DisableRecoveryMode(&_BalancerV2ComposableStablePool.TransactOpts)
}

// DisableRecoveryMode is a paid mutator transaction binding the contract method 0xb7b814fc.
//
// Solidity: function disableRecoveryMode() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) DisableRecoveryMode() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.DisableRecoveryMode(&_BalancerV2ComposableStablePool.TransactOpts)
}

// EnableRecoveryMode is a paid mutator transaction binding the contract method 0x54a844ba.
//
// Solidity: function enableRecoveryMode() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) EnableRecoveryMode(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "enableRecoveryMode")
}

// EnableRecoveryMode is a paid mutator transaction binding the contract method 0x54a844ba.
//
// Solidity: function enableRecoveryMode() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) EnableRecoveryMode() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.EnableRecoveryMode(&_BalancerV2ComposableStablePool.TransactOpts)
}

// EnableRecoveryMode is a paid mutator transaction binding the contract method 0x54a844ba.
//
// Solidity: function enableRecoveryMode() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) EnableRecoveryMode() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.EnableRecoveryMode(&_BalancerV2ComposableStablePool.TransactOpts)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.IncreaseAllowance(&_BalancerV2ComposableStablePool.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.IncreaseAllowance(&_BalancerV2ComposableStablePool.TransactOpts, spender, addedValue)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) OnExitPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "onExitPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.OnExitPool(&_BalancerV2ComposableStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnExitPool is a paid mutator transaction binding the contract method 0x74f3b009.
//
// Solidity: function onExitPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) OnExitPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.OnExitPool(&_BalancerV2ComposableStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) OnJoinPool(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "onJoinPool", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.OnJoinPool(&_BalancerV2ComposableStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// OnJoinPool is a paid mutator transaction binding the contract method 0xd5c096c4.
//
// Solidity: function onJoinPool(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256[], uint256[])
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) OnJoinPool(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.OnJoinPool(&_BalancerV2ComposableStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Pause() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Pause(&_BalancerV2ComposableStablePool.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) Pause() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Pause(&_BalancerV2ComposableStablePool.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Permit(&_BalancerV2ComposableStablePool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Permit(&_BalancerV2ComposableStablePool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) QueryExit(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "queryExit", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.QueryExit(&_BalancerV2ComposableStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryExit is a paid mutator transaction binding the contract method 0x6028bfd4.
//
// Solidity: function queryExit(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptIn, uint256[] amountsOut)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) QueryExit(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.QueryExit(&_BalancerV2ComposableStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) QueryJoin(opts *bind.TransactOpts, poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "queryJoin", poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.QueryJoin(&_BalancerV2ComposableStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// QueryJoin is a paid mutator transaction binding the contract method 0x87ec6817.
//
// Solidity: function queryJoin(bytes32 poolId, address sender, address recipient, uint256[] balances, uint256 lastChangeBlock, uint256 protocolSwapFeePercentage, bytes userData) returns(uint256 bptOut, uint256[] amountsIn)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) QueryJoin(poolId [32]byte, sender common.Address, recipient common.Address, balances []*big.Int, lastChangeBlock *big.Int, protocolSwapFeePercentage *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.QueryJoin(&_BalancerV2ComposableStablePool.TransactOpts, poolId, sender, recipient, balances, lastChangeBlock, protocolSwapFeePercentage, userData)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) SetAssetManagerPoolConfig(opts *bind.TransactOpts, token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "setAssetManagerPoolConfig", token, poolConfig)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) SetAssetManagerPoolConfig(token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.SetAssetManagerPoolConfig(&_BalancerV2ComposableStablePool.TransactOpts, token, poolConfig)
}

// SetAssetManagerPoolConfig is a paid mutator transaction binding the contract method 0x50dd6ed9.
//
// Solidity: function setAssetManagerPoolConfig(address token, bytes poolConfig) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) SetAssetManagerPoolConfig(token common.Address, poolConfig []byte) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.SetAssetManagerPoolConfig(&_BalancerV2ComposableStablePool.TransactOpts, token, poolConfig)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) SetSwapFeePercentage(opts *bind.TransactOpts, swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "setSwapFeePercentage", swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.SetSwapFeePercentage(&_BalancerV2ComposableStablePool.TransactOpts, swapFeePercentage)
}

// SetSwapFeePercentage is a paid mutator transaction binding the contract method 0x38e9922e.
//
// Solidity: function setSwapFeePercentage(uint256 swapFeePercentage) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) SetSwapFeePercentage(swapFeePercentage *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.SetSwapFeePercentage(&_BalancerV2ComposableStablePool.TransactOpts, swapFeePercentage)
}

// SetTokenRateCacheDuration is a paid mutator transaction binding the contract method 0xf4b7964d.
//
// Solidity: function setTokenRateCacheDuration(address token, uint256 duration) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) SetTokenRateCacheDuration(opts *bind.TransactOpts, token common.Address, duration *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "setTokenRateCacheDuration", token, duration)
}

// SetTokenRateCacheDuration is a paid mutator transaction binding the contract method 0xf4b7964d.
//
// Solidity: function setTokenRateCacheDuration(address token, uint256 duration) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) SetTokenRateCacheDuration(token common.Address, duration *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.SetTokenRateCacheDuration(&_BalancerV2ComposableStablePool.TransactOpts, token, duration)
}

// SetTokenRateCacheDuration is a paid mutator transaction binding the contract method 0xf4b7964d.
//
// Solidity: function setTokenRateCacheDuration(address token, uint256 duration) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) SetTokenRateCacheDuration(token common.Address, duration *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.SetTokenRateCacheDuration(&_BalancerV2ComposableStablePool.TransactOpts, token, duration)
}

// StartAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0x2f1a0bc9.
//
// Solidity: function startAmplificationParameterUpdate(uint256 rawEndValue, uint256 endTime) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) StartAmplificationParameterUpdate(opts *bind.TransactOpts, rawEndValue *big.Int, endTime *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "startAmplificationParameterUpdate", rawEndValue, endTime)
}

// StartAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0x2f1a0bc9.
//
// Solidity: function startAmplificationParameterUpdate(uint256 rawEndValue, uint256 endTime) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) StartAmplificationParameterUpdate(rawEndValue *big.Int, endTime *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.StartAmplificationParameterUpdate(&_BalancerV2ComposableStablePool.TransactOpts, rawEndValue, endTime)
}

// StartAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0x2f1a0bc9.
//
// Solidity: function startAmplificationParameterUpdate(uint256 rawEndValue, uint256 endTime) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) StartAmplificationParameterUpdate(rawEndValue *big.Int, endTime *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.StartAmplificationParameterUpdate(&_BalancerV2ComposableStablePool.TransactOpts, rawEndValue, endTime)
}

// StopAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0xeb0f24d6.
//
// Solidity: function stopAmplificationParameterUpdate() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) StopAmplificationParameterUpdate(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "stopAmplificationParameterUpdate")
}

// StopAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0xeb0f24d6.
//
// Solidity: function stopAmplificationParameterUpdate() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) StopAmplificationParameterUpdate() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.StopAmplificationParameterUpdate(&_BalancerV2ComposableStablePool.TransactOpts)
}

// StopAmplificationParameterUpdate is a paid mutator transaction binding the contract method 0xeb0f24d6.
//
// Solidity: function stopAmplificationParameterUpdate() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) StopAmplificationParameterUpdate() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.StopAmplificationParameterUpdate(&_BalancerV2ComposableStablePool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) Transfer(opts *bind.TransactOpts, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "transfer", recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Transfer(&_BalancerV2ComposableStablePool.TransactOpts, recipient, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address recipient, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) Transfer(recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Transfer(&_BalancerV2ComposableStablePool.TransactOpts, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) TransferFrom(opts *bind.TransactOpts, sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "transferFrom", sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.TransferFrom(&_BalancerV2ComposableStablePool.TransactOpts, sender, recipient, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address sender, address recipient, uint256 amount) returns(bool)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) TransferFrom(sender common.Address, recipient common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.TransferFrom(&_BalancerV2ComposableStablePool.TransactOpts, sender, recipient, amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Unpause(&_BalancerV2ComposableStablePool.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) Unpause() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.Unpause(&_BalancerV2ComposableStablePool.TransactOpts)
}

// UpdateProtocolFeePercentageCache is a paid mutator transaction binding the contract method 0x0da0669c.
//
// Solidity: function updateProtocolFeePercentageCache() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) UpdateProtocolFeePercentageCache(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "updateProtocolFeePercentageCache")
}

// UpdateProtocolFeePercentageCache is a paid mutator transaction binding the contract method 0x0da0669c.
//
// Solidity: function updateProtocolFeePercentageCache() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) UpdateProtocolFeePercentageCache() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.UpdateProtocolFeePercentageCache(&_BalancerV2ComposableStablePool.TransactOpts)
}

// UpdateProtocolFeePercentageCache is a paid mutator transaction binding the contract method 0x0da0669c.
//
// Solidity: function updateProtocolFeePercentageCache() returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) UpdateProtocolFeePercentageCache() (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.UpdateProtocolFeePercentageCache(&_BalancerV2ComposableStablePool.TransactOpts)
}

// UpdateTokenRateCache is a paid mutator transaction binding the contract method 0x2df2c7c0.
//
// Solidity: function updateTokenRateCache(address token) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactor) UpdateTokenRateCache(opts *bind.TransactOpts, token common.Address) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.contract.Transact(opts, "updateTokenRateCache", token)
}

// UpdateTokenRateCache is a paid mutator transaction binding the contract method 0x2df2c7c0.
//
// Solidity: function updateTokenRateCache(address token) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolSession) UpdateTokenRateCache(token common.Address) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.UpdateTokenRateCache(&_BalancerV2ComposableStablePool.TransactOpts, token)
}

// UpdateTokenRateCache is a paid mutator transaction binding the contract method 0x2df2c7c0.
//
// Solidity: function updateTokenRateCache(address token) returns()
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolTransactorSession) UpdateTokenRateCache(token common.Address) (*types.Transaction, error) {
	return _BalancerV2ComposableStablePool.Contract.UpdateTokenRateCache(&_BalancerV2ComposableStablePool.TransactOpts, token)
}

// BalancerV2ComposableStablePoolAmpUpdateStartedIterator is returned from FilterAmpUpdateStarted and is used to iterate over the raw logs and unpacked data for AmpUpdateStarted events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolAmpUpdateStartedIterator struct {
	Event *BalancerV2ComposableStablePoolAmpUpdateStarted // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolAmpUpdateStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolAmpUpdateStarted)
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
		it.Event = new(BalancerV2ComposableStablePoolAmpUpdateStarted)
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
func (it *BalancerV2ComposableStablePoolAmpUpdateStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolAmpUpdateStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolAmpUpdateStarted represents a AmpUpdateStarted event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolAmpUpdateStarted struct {
	StartValue *big.Int
	EndValue   *big.Int
	StartTime  *big.Int
	EndTime    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAmpUpdateStarted is a free log retrieval operation binding the contract event 0x1835882ee7a34ac194f717a35e09bb1d24c82a3b9d854ab6c9749525b714cdf2.
//
// Solidity: event AmpUpdateStarted(uint256 startValue, uint256 endValue, uint256 startTime, uint256 endTime)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterAmpUpdateStarted(opts *bind.FilterOpts) (*BalancerV2ComposableStablePoolAmpUpdateStartedIterator, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "AmpUpdateStarted")
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolAmpUpdateStartedIterator{contract: _BalancerV2ComposableStablePool.contract, event: "AmpUpdateStarted", logs: logs, sub: sub}, nil
}

// WatchAmpUpdateStarted is a free log subscription operation binding the contract event 0x1835882ee7a34ac194f717a35e09bb1d24c82a3b9d854ab6c9749525b714cdf2.
//
// Solidity: event AmpUpdateStarted(uint256 startValue, uint256 endValue, uint256 startTime, uint256 endTime)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchAmpUpdateStarted(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolAmpUpdateStarted) (event.Subscription, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "AmpUpdateStarted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolAmpUpdateStarted)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "AmpUpdateStarted", log); err != nil {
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
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseAmpUpdateStarted(log types.Log) (*BalancerV2ComposableStablePoolAmpUpdateStarted, error) {
	event := new(BalancerV2ComposableStablePoolAmpUpdateStarted)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "AmpUpdateStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolAmpUpdateStoppedIterator is returned from FilterAmpUpdateStopped and is used to iterate over the raw logs and unpacked data for AmpUpdateStopped events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolAmpUpdateStoppedIterator struct {
	Event *BalancerV2ComposableStablePoolAmpUpdateStopped // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolAmpUpdateStoppedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolAmpUpdateStopped)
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
		it.Event = new(BalancerV2ComposableStablePoolAmpUpdateStopped)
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
func (it *BalancerV2ComposableStablePoolAmpUpdateStoppedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolAmpUpdateStoppedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolAmpUpdateStopped represents a AmpUpdateStopped event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolAmpUpdateStopped struct {
	CurrentValue *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAmpUpdateStopped is a free log retrieval operation binding the contract event 0xa0d01593e47e69d07e0ccd87bece09411e07dd1ed40ca8f2e7af2976542a0233.
//
// Solidity: event AmpUpdateStopped(uint256 currentValue)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterAmpUpdateStopped(opts *bind.FilterOpts) (*BalancerV2ComposableStablePoolAmpUpdateStoppedIterator, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "AmpUpdateStopped")
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolAmpUpdateStoppedIterator{contract: _BalancerV2ComposableStablePool.contract, event: "AmpUpdateStopped", logs: logs, sub: sub}, nil
}

// WatchAmpUpdateStopped is a free log subscription operation binding the contract event 0xa0d01593e47e69d07e0ccd87bece09411e07dd1ed40ca8f2e7af2976542a0233.
//
// Solidity: event AmpUpdateStopped(uint256 currentValue)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchAmpUpdateStopped(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolAmpUpdateStopped) (event.Subscription, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "AmpUpdateStopped")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolAmpUpdateStopped)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "AmpUpdateStopped", log); err != nil {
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
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseAmpUpdateStopped(log types.Log) (*BalancerV2ComposableStablePoolAmpUpdateStopped, error) {
	event := new(BalancerV2ComposableStablePoolAmpUpdateStopped)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "AmpUpdateStopped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolApprovalIterator struct {
	Event *BalancerV2ComposableStablePoolApproval // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolApproval)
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
		it.Event = new(BalancerV2ComposableStablePoolApproval)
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
func (it *BalancerV2ComposableStablePoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolApproval represents a Approval event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*BalancerV2ComposableStablePoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolApprovalIterator{contract: _BalancerV2ComposableStablePool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolApproval)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseApproval(log types.Log) (*BalancerV2ComposableStablePoolApproval, error) {
	event := new(BalancerV2ComposableStablePoolApproval)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolPausedStateChangedIterator is returned from FilterPausedStateChanged and is used to iterate over the raw logs and unpacked data for PausedStateChanged events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolPausedStateChangedIterator struct {
	Event *BalancerV2ComposableStablePoolPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolPausedStateChanged)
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
		it.Event = new(BalancerV2ComposableStablePoolPausedStateChanged)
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
func (it *BalancerV2ComposableStablePoolPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolPausedStateChanged represents a PausedStateChanged event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolPausedStateChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPausedStateChanged is a free log retrieval operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterPausedStateChanged(opts *bind.FilterOpts) (*BalancerV2ComposableStablePoolPausedStateChangedIterator, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolPausedStateChangedIterator{contract: _BalancerV2ComposableStablePool.contract, event: "PausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchPausedStateChanged is a free log subscription operation binding the contract event 0x9e3a5e37224532dea67b89face185703738a228a6e8a23dee546960180d3be64.
//
// Solidity: event PausedStateChanged(bool paused)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolPausedStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "PausedStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolPausedStateChanged)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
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
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParsePausedStateChanged(log types.Log) (*BalancerV2ComposableStablePoolPausedStateChanged, error) {
	event := new(BalancerV2ComposableStablePoolPausedStateChanged)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "PausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdatedIterator is returned from FilterProtocolFeePercentageCacheUpdated and is used to iterate over the raw logs and unpacked data for ProtocolFeePercentageCacheUpdated events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdatedIterator struct {
	Event *BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated)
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
		it.Event = new(BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated)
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
func (it *BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated represents a ProtocolFeePercentageCacheUpdated event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated struct {
	FeeType               *big.Int
	ProtocolFeePercentage *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeePercentageCacheUpdated is a free log retrieval operation binding the contract event 0x6bfb689528fa96ec1ad670ad6d6064be1ae96bfd5d2ee35c837fd0fe0c11959a.
//
// Solidity: event ProtocolFeePercentageCacheUpdated(uint256 indexed feeType, uint256 protocolFeePercentage)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterProtocolFeePercentageCacheUpdated(opts *bind.FilterOpts, feeType []*big.Int) (*BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdatedIterator, error) {

	var feeTypeRule []interface{}
	for _, feeTypeItem := range feeType {
		feeTypeRule = append(feeTypeRule, feeTypeItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "ProtocolFeePercentageCacheUpdated", feeTypeRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdatedIterator{contract: _BalancerV2ComposableStablePool.contract, event: "ProtocolFeePercentageCacheUpdated", logs: logs, sub: sub}, nil
}

// WatchProtocolFeePercentageCacheUpdated is a free log subscription operation binding the contract event 0x6bfb689528fa96ec1ad670ad6d6064be1ae96bfd5d2ee35c837fd0fe0c11959a.
//
// Solidity: event ProtocolFeePercentageCacheUpdated(uint256 indexed feeType, uint256 protocolFeePercentage)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchProtocolFeePercentageCacheUpdated(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated, feeType []*big.Int) (event.Subscription, error) {

	var feeTypeRule []interface{}
	for _, feeTypeItem := range feeType {
		feeTypeRule = append(feeTypeRule, feeTypeItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "ProtocolFeePercentageCacheUpdated", feeTypeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "ProtocolFeePercentageCacheUpdated", log); err != nil {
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

// ParseProtocolFeePercentageCacheUpdated is a log parse operation binding the contract event 0x6bfb689528fa96ec1ad670ad6d6064be1ae96bfd5d2ee35c837fd0fe0c11959a.
//
// Solidity: event ProtocolFeePercentageCacheUpdated(uint256 indexed feeType, uint256 protocolFeePercentage)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseProtocolFeePercentageCacheUpdated(log types.Log) (*BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated, error) {
	event := new(BalancerV2ComposableStablePoolProtocolFeePercentageCacheUpdated)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "ProtocolFeePercentageCacheUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolRecoveryModeStateChangedIterator is returned from FilterRecoveryModeStateChanged and is used to iterate over the raw logs and unpacked data for RecoveryModeStateChanged events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolRecoveryModeStateChangedIterator struct {
	Event *BalancerV2ComposableStablePoolRecoveryModeStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolRecoveryModeStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolRecoveryModeStateChanged)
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
		it.Event = new(BalancerV2ComposableStablePoolRecoveryModeStateChanged)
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
func (it *BalancerV2ComposableStablePoolRecoveryModeStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolRecoveryModeStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolRecoveryModeStateChanged represents a RecoveryModeStateChanged event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolRecoveryModeStateChanged struct {
	Enabled bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRecoveryModeStateChanged is a free log retrieval operation binding the contract event 0xeff3d4d215b42bf0960be9c6d5e05c22cba4df6627a3a523e2acee733b5854c8.
//
// Solidity: event RecoveryModeStateChanged(bool enabled)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterRecoveryModeStateChanged(opts *bind.FilterOpts) (*BalancerV2ComposableStablePoolRecoveryModeStateChangedIterator, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "RecoveryModeStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolRecoveryModeStateChangedIterator{contract: _BalancerV2ComposableStablePool.contract, event: "RecoveryModeStateChanged", logs: logs, sub: sub}, nil
}

// WatchRecoveryModeStateChanged is a free log subscription operation binding the contract event 0xeff3d4d215b42bf0960be9c6d5e05c22cba4df6627a3a523e2acee733b5854c8.
//
// Solidity: event RecoveryModeStateChanged(bool enabled)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchRecoveryModeStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolRecoveryModeStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "RecoveryModeStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolRecoveryModeStateChanged)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "RecoveryModeStateChanged", log); err != nil {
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

// ParseRecoveryModeStateChanged is a log parse operation binding the contract event 0xeff3d4d215b42bf0960be9c6d5e05c22cba4df6627a3a523e2acee733b5854c8.
//
// Solidity: event RecoveryModeStateChanged(bool enabled)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseRecoveryModeStateChanged(log types.Log) (*BalancerV2ComposableStablePoolRecoveryModeStateChanged, error) {
	event := new(BalancerV2ComposableStablePoolRecoveryModeStateChanged)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "RecoveryModeStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolSwapFeePercentageChangedIterator is returned from FilterSwapFeePercentageChanged and is used to iterate over the raw logs and unpacked data for SwapFeePercentageChanged events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolSwapFeePercentageChangedIterator struct {
	Event *BalancerV2ComposableStablePoolSwapFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolSwapFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolSwapFeePercentageChanged)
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
		it.Event = new(BalancerV2ComposableStablePoolSwapFeePercentageChanged)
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
func (it *BalancerV2ComposableStablePoolSwapFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolSwapFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolSwapFeePercentageChanged represents a SwapFeePercentageChanged event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolSwapFeePercentageChanged struct {
	SwapFeePercentage *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapFeePercentageChanged is a free log retrieval operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterSwapFeePercentageChanged(opts *bind.FilterOpts) (*BalancerV2ComposableStablePoolSwapFeePercentageChangedIterator, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolSwapFeePercentageChangedIterator{contract: _BalancerV2ComposableStablePool.contract, event: "SwapFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeePercentageChanged is a free log subscription operation binding the contract event 0xa9ba3ffe0b6c366b81232caab38605a0699ad5398d6cce76f91ee809e322dafc.
//
// Solidity: event SwapFeePercentageChanged(uint256 swapFeePercentage)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchSwapFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolSwapFeePercentageChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "SwapFeePercentageChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolSwapFeePercentageChanged)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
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
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseSwapFeePercentageChanged(log types.Log) (*BalancerV2ComposableStablePoolSwapFeePercentageChanged, error) {
	event := new(BalancerV2ComposableStablePoolSwapFeePercentageChanged)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolTokenRateCacheUpdatedIterator is returned from FilterTokenRateCacheUpdated and is used to iterate over the raw logs and unpacked data for TokenRateCacheUpdated events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolTokenRateCacheUpdatedIterator struct {
	Event *BalancerV2ComposableStablePoolTokenRateCacheUpdated // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolTokenRateCacheUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolTokenRateCacheUpdated)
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
		it.Event = new(BalancerV2ComposableStablePoolTokenRateCacheUpdated)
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
func (it *BalancerV2ComposableStablePoolTokenRateCacheUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolTokenRateCacheUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolTokenRateCacheUpdated represents a TokenRateCacheUpdated event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolTokenRateCacheUpdated struct {
	TokenIndex *big.Int
	Rate       *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterTokenRateCacheUpdated is a free log retrieval operation binding the contract event 0xb77a83204ca282e08dc3a65b0a1ca32ea4e6875c38ef0bf5bf75e52a67354fac.
//
// Solidity: event TokenRateCacheUpdated(uint256 indexed tokenIndex, uint256 rate)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterTokenRateCacheUpdated(opts *bind.FilterOpts, tokenIndex []*big.Int) (*BalancerV2ComposableStablePoolTokenRateCacheUpdatedIterator, error) {

	var tokenIndexRule []interface{}
	for _, tokenIndexItem := range tokenIndex {
		tokenIndexRule = append(tokenIndexRule, tokenIndexItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "TokenRateCacheUpdated", tokenIndexRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolTokenRateCacheUpdatedIterator{contract: _BalancerV2ComposableStablePool.contract, event: "TokenRateCacheUpdated", logs: logs, sub: sub}, nil
}

// WatchTokenRateCacheUpdated is a free log subscription operation binding the contract event 0xb77a83204ca282e08dc3a65b0a1ca32ea4e6875c38ef0bf5bf75e52a67354fac.
//
// Solidity: event TokenRateCacheUpdated(uint256 indexed tokenIndex, uint256 rate)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchTokenRateCacheUpdated(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolTokenRateCacheUpdated, tokenIndex []*big.Int) (event.Subscription, error) {

	var tokenIndexRule []interface{}
	for _, tokenIndexItem := range tokenIndex {
		tokenIndexRule = append(tokenIndexRule, tokenIndexItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "TokenRateCacheUpdated", tokenIndexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolTokenRateCacheUpdated)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "TokenRateCacheUpdated", log); err != nil {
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

// ParseTokenRateCacheUpdated is a log parse operation binding the contract event 0xb77a83204ca282e08dc3a65b0a1ca32ea4e6875c38ef0bf5bf75e52a67354fac.
//
// Solidity: event TokenRateCacheUpdated(uint256 indexed tokenIndex, uint256 rate)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseTokenRateCacheUpdated(log types.Log) (*BalancerV2ComposableStablePoolTokenRateCacheUpdated, error) {
	event := new(BalancerV2ComposableStablePoolTokenRateCacheUpdated)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "TokenRateCacheUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolTokenRateProviderSetIterator is returned from FilterTokenRateProviderSet and is used to iterate over the raw logs and unpacked data for TokenRateProviderSet events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolTokenRateProviderSetIterator struct {
	Event *BalancerV2ComposableStablePoolTokenRateProviderSet // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolTokenRateProviderSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolTokenRateProviderSet)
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
		it.Event = new(BalancerV2ComposableStablePoolTokenRateProviderSet)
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
func (it *BalancerV2ComposableStablePoolTokenRateProviderSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolTokenRateProviderSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolTokenRateProviderSet represents a TokenRateProviderSet event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolTokenRateProviderSet struct {
	TokenIndex    *big.Int
	Provider      common.Address
	CacheDuration *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterTokenRateProviderSet is a free log retrieval operation binding the contract event 0xdd6d1c9badb346de6925b358a472c937b41698d2632696759e43fd6527feeec4.
//
// Solidity: event TokenRateProviderSet(uint256 indexed tokenIndex, address indexed provider, uint256 cacheDuration)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterTokenRateProviderSet(opts *bind.FilterOpts, tokenIndex []*big.Int, provider []common.Address) (*BalancerV2ComposableStablePoolTokenRateProviderSetIterator, error) {

	var tokenIndexRule []interface{}
	for _, tokenIndexItem := range tokenIndex {
		tokenIndexRule = append(tokenIndexRule, tokenIndexItem)
	}
	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "TokenRateProviderSet", tokenIndexRule, providerRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolTokenRateProviderSetIterator{contract: _BalancerV2ComposableStablePool.contract, event: "TokenRateProviderSet", logs: logs, sub: sub}, nil
}

// WatchTokenRateProviderSet is a free log subscription operation binding the contract event 0xdd6d1c9badb346de6925b358a472c937b41698d2632696759e43fd6527feeec4.
//
// Solidity: event TokenRateProviderSet(uint256 indexed tokenIndex, address indexed provider, uint256 cacheDuration)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchTokenRateProviderSet(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolTokenRateProviderSet, tokenIndex []*big.Int, provider []common.Address) (event.Subscription, error) {

	var tokenIndexRule []interface{}
	for _, tokenIndexItem := range tokenIndex {
		tokenIndexRule = append(tokenIndexRule, tokenIndexItem)
	}
	var providerRule []interface{}
	for _, providerItem := range provider {
		providerRule = append(providerRule, providerItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "TokenRateProviderSet", tokenIndexRule, providerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolTokenRateProviderSet)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "TokenRateProviderSet", log); err != nil {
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

// ParseTokenRateProviderSet is a log parse operation binding the contract event 0xdd6d1c9badb346de6925b358a472c937b41698d2632696759e43fd6527feeec4.
//
// Solidity: event TokenRateProviderSet(uint256 indexed tokenIndex, address indexed provider, uint256 cacheDuration)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseTokenRateProviderSet(log types.Log) (*BalancerV2ComposableStablePoolTokenRateProviderSet, error) {
	event := new(BalancerV2ComposableStablePoolTokenRateProviderSet)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "TokenRateProviderSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV2ComposableStablePoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolTransferIterator struct {
	Event *BalancerV2ComposableStablePoolTransfer // Event containing the contract specifics and raw log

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
func (it *BalancerV2ComposableStablePoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV2ComposableStablePoolTransfer)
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
		it.Event = new(BalancerV2ComposableStablePoolTransfer)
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
func (it *BalancerV2ComposableStablePoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV2ComposableStablePoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV2ComposableStablePoolTransfer represents a Transfer event raised by the BalancerV2ComposableStablePool contract.
type BalancerV2ComposableStablePoolTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*BalancerV2ComposableStablePoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV2ComposableStablePoolTransferIterator{contract: _BalancerV2ComposableStablePool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *BalancerV2ComposableStablePoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV2ComposableStablePool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV2ComposableStablePoolTransfer)
				if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_BalancerV2ComposableStablePool *BalancerV2ComposableStablePoolFilterer) ParseTransfer(log types.Log) (*BalancerV2ComposableStablePoolTransfer, error) {
	event := new(BalancerV2ComposableStablePoolTransfer)
	if err := _BalancerV2ComposableStablePool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
