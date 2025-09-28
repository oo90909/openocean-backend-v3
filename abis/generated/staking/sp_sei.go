// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package staking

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

// SpSeiMetaData contains all meta data concerning the SpSei contract.
var SpSeiMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"ERC1967InvalidImplementation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ERC1967NonPayable\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UUPSUnauthorizedCallContext\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"slot\",\"type\":\"bytes32\"}],\"name\":\"UUPSUnsupportedProxiableUUID\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"Claimed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"unstakeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"bufferBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"InstantUnstaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"param\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ParamsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ProtocolFeesClaimed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"from\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"to\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"Redistributed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"Refreshed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"Reinvested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"inAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lstAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"stakeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"bufferBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentExchangeRatio\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"Staked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"tiers\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"tierFeeRatios\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"TiersSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string[]\",\"name\":\"unstakeValidators\",\"type\":\"string[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"UnstakeValidatorsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"unstakeAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentExchangeRatio\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"Unstaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"validator\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"targetAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ValidatorAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string[]\",\"name\":\"priorityList\",\"type\":\"string[]\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isInPriority\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ValidatorPrioritySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"validator\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ValidatorRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string[]\",\"name\":\"validators\",\"type\":\"string[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"targetAmounts\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"ValidatorTargetAmountSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"timestamp\",\"type\":\"uint256\"}],\"name\":\"Withdrawed\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"HOUR\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_FEE_RATIO\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_FILL_LIMIT\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_TIERS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_CLAIM_INTERVAL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_STAKE_AMOUNT\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_UNSTAKE_AMOUNT\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"NORMALIZE_FACTOR\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"RATIO_DENOM\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"UPGRADE_INTERFACE_VERSION\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"WITHDRAW_DAYS\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"accumulatedFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"accumulatedVolume\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"validator\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"targetAmount\",\"type\":\"uint256\"}],\"name\":\"addValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bufferBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bufferFeeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bufferRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claim\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimProtocolFees\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"claimableBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fillInterval\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getExchangeRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"withdrawAmount\",\"type\":\"uint256\"}],\"name\":\"getFeeWithBuffer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"getNormalizeAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTiers\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalSei\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_stakingStorage\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_orderQueue\",\"type\":\"address\"},{\"internalType\":\"string[]\",\"name\":\"_validators\",\"type\":\"string[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_targetAmounts\",\"type\":\"uint256[]\"}],\"name\":\"init\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"instantUnstake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastClaimTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastFillTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastRefreshTime\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"orderQueue\",\"outputs\":[{\"internalType\":\"contractIOrderQueue\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"from\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"to\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"redistribute\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"refreshInterval\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"validator\",\"type\":\"string\"}],\"name\":\"removeValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rewardStorage\",\"outputs\":[{\"internalType\":\"contractRewardStorage\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_bufferRatio\",\"type\":\"uint256\"}],\"name\":\"setBufferRatio\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_refreshInterval\",\"type\":\"uint256\"}],\"name\":\"setRefreshInterval\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_spreadFeeRate\",\"type\":\"uint256\"}],\"name\":\"setSpreadFeeRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256[]\",\"name\":\"_tiers\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_tierFeeRatios\",\"type\":\"uint256[]\"}],\"name\":\"setTiers\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_unstakeFeeRate\",\"type\":\"uint256\"}],\"name\":\"setUnstakeFeeRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string[]\",\"name\":\"_unstakeValidators\",\"type\":\"string[]\"}],\"name\":\"setUnstakeValidators\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string[]\",\"name\":\"_priorityList\",\"type\":\"string[]\"},{\"internalType\":\"bool\",\"name\":\"_isInPriority\",\"type\":\"bool\"}],\"name\":\"setValidatorPriority\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string[]\",\"name\":\"_validators\",\"type\":\"string[]\"},{\"internalType\":\"uint256[]\",\"name\":\"_targetAmount\",\"type\":\"uint256[]\"}],\"name\":\"setValidatorTargetAmount\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"spSei\",\"outputs\":[{\"internalType\":\"contractSpSei\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"spreadFeeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"isDonation\",\"type\":\"bool\"}],\"name\":\"stake\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"targetBufferBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unstake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unstakeFeeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// SpSeiABI is the input ABI used to generate the binding from.
// Deprecated: Use SpSeiMetaData.ABI instead.
var SpSeiABI = SpSeiMetaData.ABI

// SpSei is an auto generated Go binding around an Ethereum contract.
type SpSei struct {
	SpSeiCaller     // Read-only binding to the contract
	SpSeiTransactor // Write-only binding to the contract
	SpSeiFilterer   // Log filterer for contract events
}

// SpSeiCaller is an auto generated read-only Go binding around an Ethereum contract.
type SpSeiCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SpSeiTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SpSeiTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SpSeiFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SpSeiFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SpSeiSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SpSeiSession struct {
	Contract     *SpSei            // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SpSeiCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SpSeiCallerSession struct {
	Contract *SpSeiCaller  // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// SpSeiTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SpSeiTransactorSession struct {
	Contract     *SpSeiTransactor  // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// SpSeiRaw is an auto generated low-level Go binding around an Ethereum contract.
type SpSeiRaw struct {
	Contract *SpSei // Generic contract binding to access the raw methods on
}

// SpSeiCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SpSeiCallerRaw struct {
	Contract *SpSeiCaller // Generic read-only contract binding to access the raw methods on
}

// SpSeiTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SpSeiTransactorRaw struct {
	Contract *SpSeiTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSpSei creates a new instance of SpSei, bound to a specific deployed contract.
func NewSpSei(address common.Address, backend bind.ContractBackend) (*SpSei, error) {
	contract, err := bindSpSei(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SpSei{SpSeiCaller: SpSeiCaller{contract: contract}, SpSeiTransactor: SpSeiTransactor{contract: contract}, SpSeiFilterer: SpSeiFilterer{contract: contract}}, nil
}

// NewSpSeiCaller creates a new read-only instance of SpSei, bound to a specific deployed contract.
func NewSpSeiCaller(address common.Address, caller bind.ContractCaller) (*SpSeiCaller, error) {
	contract, err := bindSpSei(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SpSeiCaller{contract: contract}, nil
}

// NewSpSeiTransactor creates a new write-only instance of SpSei, bound to a specific deployed contract.
func NewSpSeiTransactor(address common.Address, transactor bind.ContractTransactor) (*SpSeiTransactor, error) {
	contract, err := bindSpSei(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SpSeiTransactor{contract: contract}, nil
}

// NewSpSeiFilterer creates a new log filterer instance of SpSei, bound to a specific deployed contract.
func NewSpSeiFilterer(address common.Address, filterer bind.ContractFilterer) (*SpSeiFilterer, error) {
	contract, err := bindSpSei(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SpSeiFilterer{contract: contract}, nil
}

// bindSpSei binds a generic wrapper to an already deployed contract.
func bindSpSei(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SpSeiMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SpSei *SpSeiRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SpSei.Contract.SpSeiCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SpSei *SpSeiRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.Contract.SpSeiTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SpSei *SpSeiRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SpSei.Contract.SpSeiTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SpSei *SpSeiCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SpSei.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SpSei *SpSeiTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SpSei *SpSeiTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SpSei.Contract.contract.Transact(opts, method, params...)
}

// HOUR is a free data retrieval call binding the contract method 0xa39dc9be.
//
// Solidity: function HOUR() view returns(uint256)
func (_SpSei *SpSeiCaller) HOUR(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "HOUR")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// HOUR is a free data retrieval call binding the contract method 0xa39dc9be.
//
// Solidity: function HOUR() view returns(uint256)
func (_SpSei *SpSeiSession) HOUR() (*big.Int, error) {
	return _SpSei.Contract.HOUR(&_SpSei.CallOpts)
}

// HOUR is a free data retrieval call binding the contract method 0xa39dc9be.
//
// Solidity: function HOUR() view returns(uint256)
func (_SpSei *SpSeiCallerSession) HOUR() (*big.Int, error) {
	return _SpSei.Contract.HOUR(&_SpSei.CallOpts)
}

// MAXFEERATIO is a free data retrieval call binding the contract method 0x29c69f4b.
//
// Solidity: function MAX_FEE_RATIO() view returns(uint256)
func (_SpSei *SpSeiCaller) MAXFEERATIO(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "MAX_FEE_RATIO")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXFEERATIO is a free data retrieval call binding the contract method 0x29c69f4b.
//
// Solidity: function MAX_FEE_RATIO() view returns(uint256)
func (_SpSei *SpSeiSession) MAXFEERATIO() (*big.Int, error) {
	return _SpSei.Contract.MAXFEERATIO(&_SpSei.CallOpts)
}

// MAXFEERATIO is a free data retrieval call binding the contract method 0x29c69f4b.
//
// Solidity: function MAX_FEE_RATIO() view returns(uint256)
func (_SpSei *SpSeiCallerSession) MAXFEERATIO() (*big.Int, error) {
	return _SpSei.Contract.MAXFEERATIO(&_SpSei.CallOpts)
}

// MAXFILLLIMIT is a free data retrieval call binding the contract method 0xc3c0f1ba.
//
// Solidity: function MAX_FILL_LIMIT() view returns(uint8)
func (_SpSei *SpSeiCaller) MAXFILLLIMIT(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "MAX_FILL_LIMIT")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// MAXFILLLIMIT is a free data retrieval call binding the contract method 0xc3c0f1ba.
//
// Solidity: function MAX_FILL_LIMIT() view returns(uint8)
func (_SpSei *SpSeiSession) MAXFILLLIMIT() (uint8, error) {
	return _SpSei.Contract.MAXFILLLIMIT(&_SpSei.CallOpts)
}

// MAXFILLLIMIT is a free data retrieval call binding the contract method 0xc3c0f1ba.
//
// Solidity: function MAX_FILL_LIMIT() view returns(uint8)
func (_SpSei *SpSeiCallerSession) MAXFILLLIMIT() (uint8, error) {
	return _SpSei.Contract.MAXFILLLIMIT(&_SpSei.CallOpts)
}

// MAXTIERS is a free data retrieval call binding the contract method 0x07c3d4af.
//
// Solidity: function MAX_TIERS() view returns(uint256)
func (_SpSei *SpSeiCaller) MAXTIERS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "MAX_TIERS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXTIERS is a free data retrieval call binding the contract method 0x07c3d4af.
//
// Solidity: function MAX_TIERS() view returns(uint256)
func (_SpSei *SpSeiSession) MAXTIERS() (*big.Int, error) {
	return _SpSei.Contract.MAXTIERS(&_SpSei.CallOpts)
}

// MAXTIERS is a free data retrieval call binding the contract method 0x07c3d4af.
//
// Solidity: function MAX_TIERS() view returns(uint256)
func (_SpSei *SpSeiCallerSession) MAXTIERS() (*big.Int, error) {
	return _SpSei.Contract.MAXTIERS(&_SpSei.CallOpts)
}

// MINCLAIMINTERVAL is a free data retrieval call binding the contract method 0xcd6606e2.
//
// Solidity: function MIN_CLAIM_INTERVAL() view returns(uint256)
func (_SpSei *SpSeiCaller) MINCLAIMINTERVAL(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "MIN_CLAIM_INTERVAL")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINCLAIMINTERVAL is a free data retrieval call binding the contract method 0xcd6606e2.
//
// Solidity: function MIN_CLAIM_INTERVAL() view returns(uint256)
func (_SpSei *SpSeiSession) MINCLAIMINTERVAL() (*big.Int, error) {
	return _SpSei.Contract.MINCLAIMINTERVAL(&_SpSei.CallOpts)
}

// MINCLAIMINTERVAL is a free data retrieval call binding the contract method 0xcd6606e2.
//
// Solidity: function MIN_CLAIM_INTERVAL() view returns(uint256)
func (_SpSei *SpSeiCallerSession) MINCLAIMINTERVAL() (*big.Int, error) {
	return _SpSei.Contract.MINCLAIMINTERVAL(&_SpSei.CallOpts)
}

// MINSTAKEAMOUNT is a free data retrieval call binding the contract method 0x27ed7188.
//
// Solidity: function MIN_STAKE_AMOUNT() view returns(uint256)
func (_SpSei *SpSeiCaller) MINSTAKEAMOUNT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "MIN_STAKE_AMOUNT")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINSTAKEAMOUNT is a free data retrieval call binding the contract method 0x27ed7188.
//
// Solidity: function MIN_STAKE_AMOUNT() view returns(uint256)
func (_SpSei *SpSeiSession) MINSTAKEAMOUNT() (*big.Int, error) {
	return _SpSei.Contract.MINSTAKEAMOUNT(&_SpSei.CallOpts)
}

// MINSTAKEAMOUNT is a free data retrieval call binding the contract method 0x27ed7188.
//
// Solidity: function MIN_STAKE_AMOUNT() view returns(uint256)
func (_SpSei *SpSeiCallerSession) MINSTAKEAMOUNT() (*big.Int, error) {
	return _SpSei.Contract.MINSTAKEAMOUNT(&_SpSei.CallOpts)
}

// MINUNSTAKEAMOUNT is a free data retrieval call binding the contract method 0xbc6738cb.
//
// Solidity: function MIN_UNSTAKE_AMOUNT() view returns(uint256)
func (_SpSei *SpSeiCaller) MINUNSTAKEAMOUNT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "MIN_UNSTAKE_AMOUNT")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINUNSTAKEAMOUNT is a free data retrieval call binding the contract method 0xbc6738cb.
//
// Solidity: function MIN_UNSTAKE_AMOUNT() view returns(uint256)
func (_SpSei *SpSeiSession) MINUNSTAKEAMOUNT() (*big.Int, error) {
	return _SpSei.Contract.MINUNSTAKEAMOUNT(&_SpSei.CallOpts)
}

// MINUNSTAKEAMOUNT is a free data retrieval call binding the contract method 0xbc6738cb.
//
// Solidity: function MIN_UNSTAKE_AMOUNT() view returns(uint256)
func (_SpSei *SpSeiCallerSession) MINUNSTAKEAMOUNT() (*big.Int, error) {
	return _SpSei.Contract.MINUNSTAKEAMOUNT(&_SpSei.CallOpts)
}

// NORMALIZEFACTOR is a free data retrieval call binding the contract method 0x545c2030.
//
// Solidity: function NORMALIZE_FACTOR() view returns(uint256)
func (_SpSei *SpSeiCaller) NORMALIZEFACTOR(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "NORMALIZE_FACTOR")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NORMALIZEFACTOR is a free data retrieval call binding the contract method 0x545c2030.
//
// Solidity: function NORMALIZE_FACTOR() view returns(uint256)
func (_SpSei *SpSeiSession) NORMALIZEFACTOR() (*big.Int, error) {
	return _SpSei.Contract.NORMALIZEFACTOR(&_SpSei.CallOpts)
}

// NORMALIZEFACTOR is a free data retrieval call binding the contract method 0x545c2030.
//
// Solidity: function NORMALIZE_FACTOR() view returns(uint256)
func (_SpSei *SpSeiCallerSession) NORMALIZEFACTOR() (*big.Int, error) {
	return _SpSei.Contract.NORMALIZEFACTOR(&_SpSei.CallOpts)
}

// RATIODENOM is a free data retrieval call binding the contract method 0x7c86be0d.
//
// Solidity: function RATIO_DENOM() view returns(uint256)
func (_SpSei *SpSeiCaller) RATIODENOM(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "RATIO_DENOM")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RATIODENOM is a free data retrieval call binding the contract method 0x7c86be0d.
//
// Solidity: function RATIO_DENOM() view returns(uint256)
func (_SpSei *SpSeiSession) RATIODENOM() (*big.Int, error) {
	return _SpSei.Contract.RATIODENOM(&_SpSei.CallOpts)
}

// RATIODENOM is a free data retrieval call binding the contract method 0x7c86be0d.
//
// Solidity: function RATIO_DENOM() view returns(uint256)
func (_SpSei *SpSeiCallerSession) RATIODENOM() (*big.Int, error) {
	return _SpSei.Contract.RATIODENOM(&_SpSei.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_SpSei *SpSeiCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_SpSei *SpSeiSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _SpSei.Contract.UPGRADEINTERFACEVERSION(&_SpSei.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_SpSei *SpSeiCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _SpSei.Contract.UPGRADEINTERFACEVERSION(&_SpSei.CallOpts)
}

// WITHDRAWDAYS is a free data retrieval call binding the contract method 0x371bf6ae.
//
// Solidity: function WITHDRAW_DAYS() view returns(uint256)
func (_SpSei *SpSeiCaller) WITHDRAWDAYS(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "WITHDRAW_DAYS")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WITHDRAWDAYS is a free data retrieval call binding the contract method 0x371bf6ae.
//
// Solidity: function WITHDRAW_DAYS() view returns(uint256)
func (_SpSei *SpSeiSession) WITHDRAWDAYS() (*big.Int, error) {
	return _SpSei.Contract.WITHDRAWDAYS(&_SpSei.CallOpts)
}

// WITHDRAWDAYS is a free data retrieval call binding the contract method 0x371bf6ae.
//
// Solidity: function WITHDRAW_DAYS() view returns(uint256)
func (_SpSei *SpSeiCallerSession) WITHDRAWDAYS() (*big.Int, error) {
	return _SpSei.Contract.WITHDRAWDAYS(&_SpSei.CallOpts)
}

// AccumulatedFee is a free data retrieval call binding the contract method 0xf8ce3164.
//
// Solidity: function accumulatedFee() view returns(uint256)
func (_SpSei *SpSeiCaller) AccumulatedFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "accumulatedFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccumulatedFee is a free data retrieval call binding the contract method 0xf8ce3164.
//
// Solidity: function accumulatedFee() view returns(uint256)
func (_SpSei *SpSeiSession) AccumulatedFee() (*big.Int, error) {
	return _SpSei.Contract.AccumulatedFee(&_SpSei.CallOpts)
}

// AccumulatedFee is a free data retrieval call binding the contract method 0xf8ce3164.
//
// Solidity: function accumulatedFee() view returns(uint256)
func (_SpSei *SpSeiCallerSession) AccumulatedFee() (*big.Int, error) {
	return _SpSei.Contract.AccumulatedFee(&_SpSei.CallOpts)
}

// AccumulatedVolume is a free data retrieval call binding the contract method 0x4fb5ea18.
//
// Solidity: function accumulatedVolume() view returns(uint256)
func (_SpSei *SpSeiCaller) AccumulatedVolume(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "accumulatedVolume")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AccumulatedVolume is a free data retrieval call binding the contract method 0x4fb5ea18.
//
// Solidity: function accumulatedVolume() view returns(uint256)
func (_SpSei *SpSeiSession) AccumulatedVolume() (*big.Int, error) {
	return _SpSei.Contract.AccumulatedVolume(&_SpSei.CallOpts)
}

// AccumulatedVolume is a free data retrieval call binding the contract method 0x4fb5ea18.
//
// Solidity: function accumulatedVolume() view returns(uint256)
func (_SpSei *SpSeiCallerSession) AccumulatedVolume() (*big.Int, error) {
	return _SpSei.Contract.AccumulatedVolume(&_SpSei.CallOpts)
}

// BufferBalance is a free data retrieval call binding the contract method 0x1298f13c.
//
// Solidity: function bufferBalance() view returns(uint256)
func (_SpSei *SpSeiCaller) BufferBalance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "bufferBalance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BufferBalance is a free data retrieval call binding the contract method 0x1298f13c.
//
// Solidity: function bufferBalance() view returns(uint256)
func (_SpSei *SpSeiSession) BufferBalance() (*big.Int, error) {
	return _SpSei.Contract.BufferBalance(&_SpSei.CallOpts)
}

// BufferBalance is a free data retrieval call binding the contract method 0x1298f13c.
//
// Solidity: function bufferBalance() view returns(uint256)
func (_SpSei *SpSeiCallerSession) BufferBalance() (*big.Int, error) {
	return _SpSei.Contract.BufferBalance(&_SpSei.CallOpts)
}

// BufferFeeRate is a free data retrieval call binding the contract method 0x504adcfb.
//
// Solidity: function bufferFeeRate() view returns(uint256)
func (_SpSei *SpSeiCaller) BufferFeeRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "bufferFeeRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BufferFeeRate is a free data retrieval call binding the contract method 0x504adcfb.
//
// Solidity: function bufferFeeRate() view returns(uint256)
func (_SpSei *SpSeiSession) BufferFeeRate() (*big.Int, error) {
	return _SpSei.Contract.BufferFeeRate(&_SpSei.CallOpts)
}

// BufferFeeRate is a free data retrieval call binding the contract method 0x504adcfb.
//
// Solidity: function bufferFeeRate() view returns(uint256)
func (_SpSei *SpSeiCallerSession) BufferFeeRate() (*big.Int, error) {
	return _SpSei.Contract.BufferFeeRate(&_SpSei.CallOpts)
}

// BufferRatio is a free data retrieval call binding the contract method 0xa37f6911.
//
// Solidity: function bufferRatio() view returns(uint256)
func (_SpSei *SpSeiCaller) BufferRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "bufferRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BufferRatio is a free data retrieval call binding the contract method 0xa37f6911.
//
// Solidity: function bufferRatio() view returns(uint256)
func (_SpSei *SpSeiSession) BufferRatio() (*big.Int, error) {
	return _SpSei.Contract.BufferRatio(&_SpSei.CallOpts)
}

// BufferRatio is a free data retrieval call binding the contract method 0xa37f6911.
//
// Solidity: function bufferRatio() view returns(uint256)
func (_SpSei *SpSeiCallerSession) BufferRatio() (*big.Int, error) {
	return _SpSei.Contract.BufferRatio(&_SpSei.CallOpts)
}

// ClaimableBalance is a free data retrieval call binding the contract method 0x60f3309b.
//
// Solidity: function claimableBalance(address ) view returns(uint256)
func (_SpSei *SpSeiCaller) ClaimableBalance(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "claimableBalance", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ClaimableBalance is a free data retrieval call binding the contract method 0x60f3309b.
//
// Solidity: function claimableBalance(address ) view returns(uint256)
func (_SpSei *SpSeiSession) ClaimableBalance(arg0 common.Address) (*big.Int, error) {
	return _SpSei.Contract.ClaimableBalance(&_SpSei.CallOpts, arg0)
}

// ClaimableBalance is a free data retrieval call binding the contract method 0x60f3309b.
//
// Solidity: function claimableBalance(address ) view returns(uint256)
func (_SpSei *SpSeiCallerSession) ClaimableBalance(arg0 common.Address) (*big.Int, error) {
	return _SpSei.Contract.ClaimableBalance(&_SpSei.CallOpts, arg0)
}

// FillInterval is a free data retrieval call binding the contract method 0x0c9eb8c5.
//
// Solidity: function fillInterval() view returns(uint256)
func (_SpSei *SpSeiCaller) FillInterval(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "fillInterval")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FillInterval is a free data retrieval call binding the contract method 0x0c9eb8c5.
//
// Solidity: function fillInterval() view returns(uint256)
func (_SpSei *SpSeiSession) FillInterval() (*big.Int, error) {
	return _SpSei.Contract.FillInterval(&_SpSei.CallOpts)
}

// FillInterval is a free data retrieval call binding the contract method 0x0c9eb8c5.
//
// Solidity: function fillInterval() view returns(uint256)
func (_SpSei *SpSeiCallerSession) FillInterval() (*big.Int, error) {
	return _SpSei.Contract.FillInterval(&_SpSei.CallOpts)
}

// GetExchangeRatio is a free data retrieval call binding the contract method 0xe1f156a3.
//
// Solidity: function getExchangeRatio() view returns(uint256)
func (_SpSei *SpSeiCaller) GetExchangeRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "getExchangeRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetExchangeRatio is a free data retrieval call binding the contract method 0xe1f156a3.
//
// Solidity: function getExchangeRatio() view returns(uint256)
func (_SpSei *SpSeiSession) GetExchangeRatio() (*big.Int, error) {
	return _SpSei.Contract.GetExchangeRatio(&_SpSei.CallOpts)
}

// GetExchangeRatio is a free data retrieval call binding the contract method 0xe1f156a3.
//
// Solidity: function getExchangeRatio() view returns(uint256)
func (_SpSei *SpSeiCallerSession) GetExchangeRatio() (*big.Int, error) {
	return _SpSei.Contract.GetExchangeRatio(&_SpSei.CallOpts)
}

// GetFeeWithBuffer is a free data retrieval call binding the contract method 0x6ba885d7.
//
// Solidity: function getFeeWithBuffer(uint256 withdrawAmount) view returns(bool, uint256)
func (_SpSei *SpSeiCaller) GetFeeWithBuffer(opts *bind.CallOpts, withdrawAmount *big.Int) (bool, *big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "getFeeWithBuffer", withdrawAmount)

	if err != nil {
		return *new(bool), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetFeeWithBuffer is a free data retrieval call binding the contract method 0x6ba885d7.
//
// Solidity: function getFeeWithBuffer(uint256 withdrawAmount) view returns(bool, uint256)
func (_SpSei *SpSeiSession) GetFeeWithBuffer(withdrawAmount *big.Int) (bool, *big.Int, error) {
	return _SpSei.Contract.GetFeeWithBuffer(&_SpSei.CallOpts, withdrawAmount)
}

// GetFeeWithBuffer is a free data retrieval call binding the contract method 0x6ba885d7.
//
// Solidity: function getFeeWithBuffer(uint256 withdrawAmount) view returns(bool, uint256)
func (_SpSei *SpSeiCallerSession) GetFeeWithBuffer(withdrawAmount *big.Int) (bool, *big.Int, error) {
	return _SpSei.Contract.GetFeeWithBuffer(&_SpSei.CallOpts, withdrawAmount)
}

// GetNormalizeAmount is a free data retrieval call binding the contract method 0xb425eada.
//
// Solidity: function getNormalizeAmount(uint256 amount) pure returns(uint256, uint256)
func (_SpSei *SpSeiCaller) GetNormalizeAmount(opts *bind.CallOpts, amount *big.Int) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "getNormalizeAmount", amount)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetNormalizeAmount is a free data retrieval call binding the contract method 0xb425eada.
//
// Solidity: function getNormalizeAmount(uint256 amount) pure returns(uint256, uint256)
func (_SpSei *SpSeiSession) GetNormalizeAmount(amount *big.Int) (*big.Int, *big.Int, error) {
	return _SpSei.Contract.GetNormalizeAmount(&_SpSei.CallOpts, amount)
}

// GetNormalizeAmount is a free data retrieval call binding the contract method 0xb425eada.
//
// Solidity: function getNormalizeAmount(uint256 amount) pure returns(uint256, uint256)
func (_SpSei *SpSeiCallerSession) GetNormalizeAmount(amount *big.Int) (*big.Int, *big.Int, error) {
	return _SpSei.Contract.GetNormalizeAmount(&_SpSei.CallOpts, amount)
}

// GetTiers is a free data retrieval call binding the contract method 0xde170570.
//
// Solidity: function getTiers() view returns(uint256[], uint256[])
func (_SpSei *SpSeiCaller) GetTiers(opts *bind.CallOpts) ([]*big.Int, []*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "getTiers")

	if err != nil {
		return *new([]*big.Int), *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	out1 := *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return out0, out1, err

}

// GetTiers is a free data retrieval call binding the contract method 0xde170570.
//
// Solidity: function getTiers() view returns(uint256[], uint256[])
func (_SpSei *SpSeiSession) GetTiers() ([]*big.Int, []*big.Int, error) {
	return _SpSei.Contract.GetTiers(&_SpSei.CallOpts)
}

// GetTiers is a free data retrieval call binding the contract method 0xde170570.
//
// Solidity: function getTiers() view returns(uint256[], uint256[])
func (_SpSei *SpSeiCallerSession) GetTiers() ([]*big.Int, []*big.Int, error) {
	return _SpSei.Contract.GetTiers(&_SpSei.CallOpts)
}

// GetTotalSei is a free data retrieval call binding the contract method 0x1afc9b7d.
//
// Solidity: function getTotalSei() view returns(uint256)
func (_SpSei *SpSeiCaller) GetTotalSei(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "getTotalSei")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalSei is a free data retrieval call binding the contract method 0x1afc9b7d.
//
// Solidity: function getTotalSei() view returns(uint256)
func (_SpSei *SpSeiSession) GetTotalSei() (*big.Int, error) {
	return _SpSei.Contract.GetTotalSei(&_SpSei.CallOpts)
}

// GetTotalSei is a free data retrieval call binding the contract method 0x1afc9b7d.
//
// Solidity: function getTotalSei() view returns(uint256)
func (_SpSei *SpSeiCallerSession) GetTotalSei() (*big.Int, error) {
	return _SpSei.Contract.GetTotalSei(&_SpSei.CallOpts)
}

// LastClaimTime is a free data retrieval call binding the contract method 0xc21bae0c.
//
// Solidity: function lastClaimTime() view returns(uint256)
func (_SpSei *SpSeiCaller) LastClaimTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "lastClaimTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastClaimTime is a free data retrieval call binding the contract method 0xc21bae0c.
//
// Solidity: function lastClaimTime() view returns(uint256)
func (_SpSei *SpSeiSession) LastClaimTime() (*big.Int, error) {
	return _SpSei.Contract.LastClaimTime(&_SpSei.CallOpts)
}

// LastClaimTime is a free data retrieval call binding the contract method 0xc21bae0c.
//
// Solidity: function lastClaimTime() view returns(uint256)
func (_SpSei *SpSeiCallerSession) LastClaimTime() (*big.Int, error) {
	return _SpSei.Contract.LastClaimTime(&_SpSei.CallOpts)
}

// LastFillTime is a free data retrieval call binding the contract method 0x0892622f.
//
// Solidity: function lastFillTime() view returns(uint256)
func (_SpSei *SpSeiCaller) LastFillTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "lastFillTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastFillTime is a free data retrieval call binding the contract method 0x0892622f.
//
// Solidity: function lastFillTime() view returns(uint256)
func (_SpSei *SpSeiSession) LastFillTime() (*big.Int, error) {
	return _SpSei.Contract.LastFillTime(&_SpSei.CallOpts)
}

// LastFillTime is a free data retrieval call binding the contract method 0x0892622f.
//
// Solidity: function lastFillTime() view returns(uint256)
func (_SpSei *SpSeiCallerSession) LastFillTime() (*big.Int, error) {
	return _SpSei.Contract.LastFillTime(&_SpSei.CallOpts)
}

// LastRefreshTime is a free data retrieval call binding the contract method 0x6d5f0c66.
//
// Solidity: function lastRefreshTime() view returns(uint256)
func (_SpSei *SpSeiCaller) LastRefreshTime(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "lastRefreshTime")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastRefreshTime is a free data retrieval call binding the contract method 0x6d5f0c66.
//
// Solidity: function lastRefreshTime() view returns(uint256)
func (_SpSei *SpSeiSession) LastRefreshTime() (*big.Int, error) {
	return _SpSei.Contract.LastRefreshTime(&_SpSei.CallOpts)
}

// LastRefreshTime is a free data retrieval call binding the contract method 0x6d5f0c66.
//
// Solidity: function lastRefreshTime() view returns(uint256)
func (_SpSei *SpSeiCallerSession) LastRefreshTime() (*big.Int, error) {
	return _SpSei.Contract.LastRefreshTime(&_SpSei.CallOpts)
}

// OrderQueue is a free data retrieval call binding the contract method 0xa4b64265.
//
// Solidity: function orderQueue() view returns(address)
func (_SpSei *SpSeiCaller) OrderQueue(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "orderQueue")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OrderQueue is a free data retrieval call binding the contract method 0xa4b64265.
//
// Solidity: function orderQueue() view returns(address)
func (_SpSei *SpSeiSession) OrderQueue() (common.Address, error) {
	return _SpSei.Contract.OrderQueue(&_SpSei.CallOpts)
}

// OrderQueue is a free data retrieval call binding the contract method 0xa4b64265.
//
// Solidity: function orderQueue() view returns(address)
func (_SpSei *SpSeiCallerSession) OrderQueue() (common.Address, error) {
	return _SpSei.Contract.OrderQueue(&_SpSei.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SpSei *SpSeiCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SpSei *SpSeiSession) Owner() (common.Address, error) {
	return _SpSei.Contract.Owner(&_SpSei.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SpSei *SpSeiCallerSession) Owner() (common.Address, error) {
	return _SpSei.Contract.Owner(&_SpSei.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SpSei *SpSeiCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SpSei *SpSeiSession) Paused() (bool, error) {
	return _SpSei.Contract.Paused(&_SpSei.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SpSei *SpSeiCallerSession) Paused() (bool, error) {
	return _SpSei.Contract.Paused(&_SpSei.CallOpts)
}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_SpSei *SpSeiCaller) ProtocolFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "protocolFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_SpSei *SpSeiSession) ProtocolFee() (*big.Int, error) {
	return _SpSei.Contract.ProtocolFee(&_SpSei.CallOpts)
}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint256)
func (_SpSei *SpSeiCallerSession) ProtocolFee() (*big.Int, error) {
	return _SpSei.Contract.ProtocolFee(&_SpSei.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_SpSei *SpSeiCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_SpSei *SpSeiSession) ProxiableUUID() ([32]byte, error) {
	return _SpSei.Contract.ProxiableUUID(&_SpSei.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_SpSei *SpSeiCallerSession) ProxiableUUID() ([32]byte, error) {
	return _SpSei.Contract.ProxiableUUID(&_SpSei.CallOpts)
}

// RefreshInterval is a free data retrieval call binding the contract method 0xdcfebe51.
//
// Solidity: function refreshInterval() view returns(uint256)
func (_SpSei *SpSeiCaller) RefreshInterval(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "refreshInterval")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RefreshInterval is a free data retrieval call binding the contract method 0xdcfebe51.
//
// Solidity: function refreshInterval() view returns(uint256)
func (_SpSei *SpSeiSession) RefreshInterval() (*big.Int, error) {
	return _SpSei.Contract.RefreshInterval(&_SpSei.CallOpts)
}

// RefreshInterval is a free data retrieval call binding the contract method 0xdcfebe51.
//
// Solidity: function refreshInterval() view returns(uint256)
func (_SpSei *SpSeiCallerSession) RefreshInterval() (*big.Int, error) {
	return _SpSei.Contract.RefreshInterval(&_SpSei.CallOpts)
}

// RewardStorage is a free data retrieval call binding the contract method 0xfde717f6.
//
// Solidity: function rewardStorage() view returns(address)
func (_SpSei *SpSeiCaller) RewardStorage(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "rewardStorage")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RewardStorage is a free data retrieval call binding the contract method 0xfde717f6.
//
// Solidity: function rewardStorage() view returns(address)
func (_SpSei *SpSeiSession) RewardStorage() (common.Address, error) {
	return _SpSei.Contract.RewardStorage(&_SpSei.CallOpts)
}

// RewardStorage is a free data retrieval call binding the contract method 0xfde717f6.
//
// Solidity: function rewardStorage() view returns(address)
func (_SpSei *SpSeiCallerSession) RewardStorage() (common.Address, error) {
	return _SpSei.Contract.RewardStorage(&_SpSei.CallOpts)
}

// SpSei is a free data retrieval call binding the contract method 0xc6554d39.
//
// Solidity: function spSei() view returns(address)
func (_SpSei *SpSeiCaller) SpSei(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "spSei")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SpSei is a free data retrieval call binding the contract method 0xc6554d39.
//
// Solidity: function spSei() view returns(address)
func (_SpSei *SpSeiSession) SpSei() (common.Address, error) {
	return _SpSei.Contract.SpSei(&_SpSei.CallOpts)
}

// SpSei is a free data retrieval call binding the contract method 0xc6554d39.
//
// Solidity: function spSei() view returns(address)
func (_SpSei *SpSeiCallerSession) SpSei() (common.Address, error) {
	return _SpSei.Contract.SpSei(&_SpSei.CallOpts)
}

// SpreadFeeRate is a free data retrieval call binding the contract method 0x448ed042.
//
// Solidity: function spreadFeeRate() view returns(uint256)
func (_SpSei *SpSeiCaller) SpreadFeeRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "spreadFeeRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SpreadFeeRate is a free data retrieval call binding the contract method 0x448ed042.
//
// Solidity: function spreadFeeRate() view returns(uint256)
func (_SpSei *SpSeiSession) SpreadFeeRate() (*big.Int, error) {
	return _SpSei.Contract.SpreadFeeRate(&_SpSei.CallOpts)
}

// SpreadFeeRate is a free data retrieval call binding the contract method 0x448ed042.
//
// Solidity: function spreadFeeRate() view returns(uint256)
func (_SpSei *SpSeiCallerSession) SpreadFeeRate() (*big.Int, error) {
	return _SpSei.Contract.SpreadFeeRate(&_SpSei.CallOpts)
}

// TargetBufferBalance is a free data retrieval call binding the contract method 0x3dbc9dc0.
//
// Solidity: function targetBufferBalance() view returns(uint256)
func (_SpSei *SpSeiCaller) TargetBufferBalance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "targetBufferBalance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TargetBufferBalance is a free data retrieval call binding the contract method 0x3dbc9dc0.
//
// Solidity: function targetBufferBalance() view returns(uint256)
func (_SpSei *SpSeiSession) TargetBufferBalance() (*big.Int, error) {
	return _SpSei.Contract.TargetBufferBalance(&_SpSei.CallOpts)
}

// TargetBufferBalance is a free data retrieval call binding the contract method 0x3dbc9dc0.
//
// Solidity: function targetBufferBalance() view returns(uint256)
func (_SpSei *SpSeiCallerSession) TargetBufferBalance() (*big.Int, error) {
	return _SpSei.Contract.TargetBufferBalance(&_SpSei.CallOpts)
}

// UnstakeFeeRate is a free data retrieval call binding the contract method 0x6ae28833.
//
// Solidity: function unstakeFeeRate() view returns(uint256)
func (_SpSei *SpSeiCaller) UnstakeFeeRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SpSei.contract.Call(opts, &out, "unstakeFeeRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// UnstakeFeeRate is a free data retrieval call binding the contract method 0x6ae28833.
//
// Solidity: function unstakeFeeRate() view returns(uint256)
func (_SpSei *SpSeiSession) UnstakeFeeRate() (*big.Int, error) {
	return _SpSei.Contract.UnstakeFeeRate(&_SpSei.CallOpts)
}

// UnstakeFeeRate is a free data retrieval call binding the contract method 0x6ae28833.
//
// Solidity: function unstakeFeeRate() view returns(uint256)
func (_SpSei *SpSeiCallerSession) UnstakeFeeRate() (*big.Int, error) {
	return _SpSei.Contract.UnstakeFeeRate(&_SpSei.CallOpts)
}

// AddValidator is a paid mutator transaction binding the contract method 0x156be05a.
//
// Solidity: function addValidator(string validator, uint256 targetAmount) returns()
func (_SpSei *SpSeiTransactor) AddValidator(opts *bind.TransactOpts, validator string, targetAmount *big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "addValidator", validator, targetAmount)
}

// AddValidator is a paid mutator transaction binding the contract method 0x156be05a.
//
// Solidity: function addValidator(string validator, uint256 targetAmount) returns()
func (_SpSei *SpSeiSession) AddValidator(validator string, targetAmount *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.AddValidator(&_SpSei.TransactOpts, validator, targetAmount)
}

// AddValidator is a paid mutator transaction binding the contract method 0x156be05a.
//
// Solidity: function addValidator(string validator, uint256 targetAmount) returns()
func (_SpSei *SpSeiTransactorSession) AddValidator(validator string, targetAmount *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.AddValidator(&_SpSei.TransactOpts, validator, targetAmount)
}

// Claim is a paid mutator transaction binding the contract method 0x4e71d92d.
//
// Solidity: function claim() returns()
func (_SpSei *SpSeiTransactor) Claim(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "claim")
}

// Claim is a paid mutator transaction binding the contract method 0x4e71d92d.
//
// Solidity: function claim() returns()
func (_SpSei *SpSeiSession) Claim() (*types.Transaction, error) {
	return _SpSei.Contract.Claim(&_SpSei.TransactOpts)
}

// Claim is a paid mutator transaction binding the contract method 0x4e71d92d.
//
// Solidity: function claim() returns()
func (_SpSei *SpSeiTransactorSession) Claim() (*types.Transaction, error) {
	return _SpSei.Contract.Claim(&_SpSei.TransactOpts)
}

// ClaimProtocolFees is a paid mutator transaction binding the contract method 0x4a7d0369.
//
// Solidity: function claimProtocolFees() returns()
func (_SpSei *SpSeiTransactor) ClaimProtocolFees(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "claimProtocolFees")
}

// ClaimProtocolFees is a paid mutator transaction binding the contract method 0x4a7d0369.
//
// Solidity: function claimProtocolFees() returns()
func (_SpSei *SpSeiSession) ClaimProtocolFees() (*types.Transaction, error) {
	return _SpSei.Contract.ClaimProtocolFees(&_SpSei.TransactOpts)
}

// ClaimProtocolFees is a paid mutator transaction binding the contract method 0x4a7d0369.
//
// Solidity: function claimProtocolFees() returns()
func (_SpSei *SpSeiTransactorSession) ClaimProtocolFees() (*types.Transaction, error) {
	return _SpSei.Contract.ClaimProtocolFees(&_SpSei.TransactOpts)
}

// Init is a paid mutator transaction binding the contract method 0x617847eb.
//
// Solidity: function init(address _stakingStorage, address _orderQueue, string[] _validators, uint256[] _targetAmounts) returns()
func (_SpSei *SpSeiTransactor) Init(opts *bind.TransactOpts, _stakingStorage common.Address, _orderQueue common.Address, _validators []string, _targetAmounts []*big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "init", _stakingStorage, _orderQueue, _validators, _targetAmounts)
}

// Init is a paid mutator transaction binding the contract method 0x617847eb.
//
// Solidity: function init(address _stakingStorage, address _orderQueue, string[] _validators, uint256[] _targetAmounts) returns()
func (_SpSei *SpSeiSession) Init(_stakingStorage common.Address, _orderQueue common.Address, _validators []string, _targetAmounts []*big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.Init(&_SpSei.TransactOpts, _stakingStorage, _orderQueue, _validators, _targetAmounts)
}

// Init is a paid mutator transaction binding the contract method 0x617847eb.
//
// Solidity: function init(address _stakingStorage, address _orderQueue, string[] _validators, uint256[] _targetAmounts) returns()
func (_SpSei *SpSeiTransactorSession) Init(_stakingStorage common.Address, _orderQueue common.Address, _validators []string, _targetAmounts []*big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.Init(&_SpSei.TransactOpts, _stakingStorage, _orderQueue, _validators, _targetAmounts)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_SpSei *SpSeiTransactor) Initialize(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "initialize")
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_SpSei *SpSeiSession) Initialize() (*types.Transaction, error) {
	return _SpSei.Contract.Initialize(&_SpSei.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0x8129fc1c.
//
// Solidity: function initialize() returns()
func (_SpSei *SpSeiTransactorSession) Initialize() (*types.Transaction, error) {
	return _SpSei.Contract.Initialize(&_SpSei.TransactOpts)
}

// InstantUnstake is a paid mutator transaction binding the contract method 0x7c0696e8.
//
// Solidity: function instantUnstake(uint256 amount) returns()
func (_SpSei *SpSeiTransactor) InstantUnstake(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "instantUnstake", amount)
}

// InstantUnstake is a paid mutator transaction binding the contract method 0x7c0696e8.
//
// Solidity: function instantUnstake(uint256 amount) returns()
func (_SpSei *SpSeiSession) InstantUnstake(amount *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.InstantUnstake(&_SpSei.TransactOpts, amount)
}

// InstantUnstake is a paid mutator transaction binding the contract method 0x7c0696e8.
//
// Solidity: function instantUnstake(uint256 amount) returns()
func (_SpSei *SpSeiTransactorSession) InstantUnstake(amount *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.InstantUnstake(&_SpSei.TransactOpts, amount)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SpSei *SpSeiTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SpSei *SpSeiSession) Pause() (*types.Transaction, error) {
	return _SpSei.Contract.Pause(&_SpSei.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SpSei *SpSeiTransactorSession) Pause() (*types.Transaction, error) {
	return _SpSei.Contract.Pause(&_SpSei.TransactOpts)
}

// Redistribute is a paid mutator transaction binding the contract method 0xa226b0f8.
//
// Solidity: function redistribute(string from, string to, uint256 amount) returns()
func (_SpSei *SpSeiTransactor) Redistribute(opts *bind.TransactOpts, from string, to string, amount *big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "redistribute", from, to, amount)
}

// Redistribute is a paid mutator transaction binding the contract method 0xa226b0f8.
//
// Solidity: function redistribute(string from, string to, uint256 amount) returns()
func (_SpSei *SpSeiSession) Redistribute(from string, to string, amount *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.Redistribute(&_SpSei.TransactOpts, from, to, amount)
}

// Redistribute is a paid mutator transaction binding the contract method 0xa226b0f8.
//
// Solidity: function redistribute(string from, string to, uint256 amount) returns()
func (_SpSei *SpSeiTransactorSession) Redistribute(from string, to string, amount *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.Redistribute(&_SpSei.TransactOpts, from, to, amount)
}

// RemoveValidator is a paid mutator transaction binding the contract method 0x3f52cb34.
//
// Solidity: function removeValidator(string validator) returns()
func (_SpSei *SpSeiTransactor) RemoveValidator(opts *bind.TransactOpts, validator string) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "removeValidator", validator)
}

// RemoveValidator is a paid mutator transaction binding the contract method 0x3f52cb34.
//
// Solidity: function removeValidator(string validator) returns()
func (_SpSei *SpSeiSession) RemoveValidator(validator string) (*types.Transaction, error) {
	return _SpSei.Contract.RemoveValidator(&_SpSei.TransactOpts, validator)
}

// RemoveValidator is a paid mutator transaction binding the contract method 0x3f52cb34.
//
// Solidity: function removeValidator(string validator) returns()
func (_SpSei *SpSeiTransactorSession) RemoveValidator(validator string) (*types.Transaction, error) {
	return _SpSei.Contract.RemoveValidator(&_SpSei.TransactOpts, validator)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SpSei *SpSeiTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SpSei *SpSeiSession) RenounceOwnership() (*types.Transaction, error) {
	return _SpSei.Contract.RenounceOwnership(&_SpSei.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SpSei *SpSeiTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _SpSei.Contract.RenounceOwnership(&_SpSei.TransactOpts)
}

// SetBufferRatio is a paid mutator transaction binding the contract method 0x35cd299e.
//
// Solidity: function setBufferRatio(uint256 _bufferRatio) returns()
func (_SpSei *SpSeiTransactor) SetBufferRatio(opts *bind.TransactOpts, _bufferRatio *big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "setBufferRatio", _bufferRatio)
}

// SetBufferRatio is a paid mutator transaction binding the contract method 0x35cd299e.
//
// Solidity: function setBufferRatio(uint256 _bufferRatio) returns()
func (_SpSei *SpSeiSession) SetBufferRatio(_bufferRatio *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetBufferRatio(&_SpSei.TransactOpts, _bufferRatio)
}

// SetBufferRatio is a paid mutator transaction binding the contract method 0x35cd299e.
//
// Solidity: function setBufferRatio(uint256 _bufferRatio) returns()
func (_SpSei *SpSeiTransactorSession) SetBufferRatio(_bufferRatio *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetBufferRatio(&_SpSei.TransactOpts, _bufferRatio)
}

// SetRefreshInterval is a paid mutator transaction binding the contract method 0xad4c0259.
//
// Solidity: function setRefreshInterval(uint256 _refreshInterval) returns()
func (_SpSei *SpSeiTransactor) SetRefreshInterval(opts *bind.TransactOpts, _refreshInterval *big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "setRefreshInterval", _refreshInterval)
}

// SetRefreshInterval is a paid mutator transaction binding the contract method 0xad4c0259.
//
// Solidity: function setRefreshInterval(uint256 _refreshInterval) returns()
func (_SpSei *SpSeiSession) SetRefreshInterval(_refreshInterval *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetRefreshInterval(&_SpSei.TransactOpts, _refreshInterval)
}

// SetRefreshInterval is a paid mutator transaction binding the contract method 0xad4c0259.
//
// Solidity: function setRefreshInterval(uint256 _refreshInterval) returns()
func (_SpSei *SpSeiTransactorSession) SetRefreshInterval(_refreshInterval *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetRefreshInterval(&_SpSei.TransactOpts, _refreshInterval)
}

// SetSpreadFeeRate is a paid mutator transaction binding the contract method 0xa4f82c73.
//
// Solidity: function setSpreadFeeRate(uint256 _spreadFeeRate) returns()
func (_SpSei *SpSeiTransactor) SetSpreadFeeRate(opts *bind.TransactOpts, _spreadFeeRate *big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "setSpreadFeeRate", _spreadFeeRate)
}

// SetSpreadFeeRate is a paid mutator transaction binding the contract method 0xa4f82c73.
//
// Solidity: function setSpreadFeeRate(uint256 _spreadFeeRate) returns()
func (_SpSei *SpSeiSession) SetSpreadFeeRate(_spreadFeeRate *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetSpreadFeeRate(&_SpSei.TransactOpts, _spreadFeeRate)
}

// SetSpreadFeeRate is a paid mutator transaction binding the contract method 0xa4f82c73.
//
// Solidity: function setSpreadFeeRate(uint256 _spreadFeeRate) returns()
func (_SpSei *SpSeiTransactorSession) SetSpreadFeeRate(_spreadFeeRate *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetSpreadFeeRate(&_SpSei.TransactOpts, _spreadFeeRate)
}

// SetTiers is a paid mutator transaction binding the contract method 0x1b8ebc3c.
//
// Solidity: function setTiers(uint256[] _tiers, uint256[] _tierFeeRatios) returns()
func (_SpSei *SpSeiTransactor) SetTiers(opts *bind.TransactOpts, _tiers []*big.Int, _tierFeeRatios []*big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "setTiers", _tiers, _tierFeeRatios)
}

// SetTiers is a paid mutator transaction binding the contract method 0x1b8ebc3c.
//
// Solidity: function setTiers(uint256[] _tiers, uint256[] _tierFeeRatios) returns()
func (_SpSei *SpSeiSession) SetTiers(_tiers []*big.Int, _tierFeeRatios []*big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetTiers(&_SpSei.TransactOpts, _tiers, _tierFeeRatios)
}

// SetTiers is a paid mutator transaction binding the contract method 0x1b8ebc3c.
//
// Solidity: function setTiers(uint256[] _tiers, uint256[] _tierFeeRatios) returns()
func (_SpSei *SpSeiTransactorSession) SetTiers(_tiers []*big.Int, _tierFeeRatios []*big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetTiers(&_SpSei.TransactOpts, _tiers, _tierFeeRatios)
}

// SetUnstakeFeeRate is a paid mutator transaction binding the contract method 0x774e27c3.
//
// Solidity: function setUnstakeFeeRate(uint256 _unstakeFeeRate) returns()
func (_SpSei *SpSeiTransactor) SetUnstakeFeeRate(opts *bind.TransactOpts, _unstakeFeeRate *big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "setUnstakeFeeRate", _unstakeFeeRate)
}

// SetUnstakeFeeRate is a paid mutator transaction binding the contract method 0x774e27c3.
//
// Solidity: function setUnstakeFeeRate(uint256 _unstakeFeeRate) returns()
func (_SpSei *SpSeiSession) SetUnstakeFeeRate(_unstakeFeeRate *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetUnstakeFeeRate(&_SpSei.TransactOpts, _unstakeFeeRate)
}

// SetUnstakeFeeRate is a paid mutator transaction binding the contract method 0x774e27c3.
//
// Solidity: function setUnstakeFeeRate(uint256 _unstakeFeeRate) returns()
func (_SpSei *SpSeiTransactorSession) SetUnstakeFeeRate(_unstakeFeeRate *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetUnstakeFeeRate(&_SpSei.TransactOpts, _unstakeFeeRate)
}

// SetUnstakeValidators is a paid mutator transaction binding the contract method 0xcb4202fe.
//
// Solidity: function setUnstakeValidators(string[] _unstakeValidators) returns()
func (_SpSei *SpSeiTransactor) SetUnstakeValidators(opts *bind.TransactOpts, _unstakeValidators []string) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "setUnstakeValidators", _unstakeValidators)
}

// SetUnstakeValidators is a paid mutator transaction binding the contract method 0xcb4202fe.
//
// Solidity: function setUnstakeValidators(string[] _unstakeValidators) returns()
func (_SpSei *SpSeiSession) SetUnstakeValidators(_unstakeValidators []string) (*types.Transaction, error) {
	return _SpSei.Contract.SetUnstakeValidators(&_SpSei.TransactOpts, _unstakeValidators)
}

// SetUnstakeValidators is a paid mutator transaction binding the contract method 0xcb4202fe.
//
// Solidity: function setUnstakeValidators(string[] _unstakeValidators) returns()
func (_SpSei *SpSeiTransactorSession) SetUnstakeValidators(_unstakeValidators []string) (*types.Transaction, error) {
	return _SpSei.Contract.SetUnstakeValidators(&_SpSei.TransactOpts, _unstakeValidators)
}

// SetValidatorPriority is a paid mutator transaction binding the contract method 0x708c12a5.
//
// Solidity: function setValidatorPriority(string[] _priorityList, bool _isInPriority) returns()
func (_SpSei *SpSeiTransactor) SetValidatorPriority(opts *bind.TransactOpts, _priorityList []string, _isInPriority bool) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "setValidatorPriority", _priorityList, _isInPriority)
}

// SetValidatorPriority is a paid mutator transaction binding the contract method 0x708c12a5.
//
// Solidity: function setValidatorPriority(string[] _priorityList, bool _isInPriority) returns()
func (_SpSei *SpSeiSession) SetValidatorPriority(_priorityList []string, _isInPriority bool) (*types.Transaction, error) {
	return _SpSei.Contract.SetValidatorPriority(&_SpSei.TransactOpts, _priorityList, _isInPriority)
}

// SetValidatorPriority is a paid mutator transaction binding the contract method 0x708c12a5.
//
// Solidity: function setValidatorPriority(string[] _priorityList, bool _isInPriority) returns()
func (_SpSei *SpSeiTransactorSession) SetValidatorPriority(_priorityList []string, _isInPriority bool) (*types.Transaction, error) {
	return _SpSei.Contract.SetValidatorPriority(&_SpSei.TransactOpts, _priorityList, _isInPriority)
}

// SetValidatorTargetAmount is a paid mutator transaction binding the contract method 0xe30963c9.
//
// Solidity: function setValidatorTargetAmount(string[] _validators, uint256[] _targetAmount) returns()
func (_SpSei *SpSeiTransactor) SetValidatorTargetAmount(opts *bind.TransactOpts, _validators []string, _targetAmount []*big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "setValidatorTargetAmount", _validators, _targetAmount)
}

// SetValidatorTargetAmount is a paid mutator transaction binding the contract method 0xe30963c9.
//
// Solidity: function setValidatorTargetAmount(string[] _validators, uint256[] _targetAmount) returns()
func (_SpSei *SpSeiSession) SetValidatorTargetAmount(_validators []string, _targetAmount []*big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetValidatorTargetAmount(&_SpSei.TransactOpts, _validators, _targetAmount)
}

// SetValidatorTargetAmount is a paid mutator transaction binding the contract method 0xe30963c9.
//
// Solidity: function setValidatorTargetAmount(string[] _validators, uint256[] _targetAmount) returns()
func (_SpSei *SpSeiTransactorSession) SetValidatorTargetAmount(_validators []string, _targetAmount []*big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.SetValidatorTargetAmount(&_SpSei.TransactOpts, _validators, _targetAmount)
}

// Stake is a paid mutator transaction binding the contract method 0x7fab9e46.
//
// Solidity: function stake(bool isDonation) payable returns()
func (_SpSei *SpSeiTransactor) Stake(opts *bind.TransactOpts, isDonation bool) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "stake", isDonation)
}

// Stake is a paid mutator transaction binding the contract method 0x7fab9e46.
//
// Solidity: function stake(bool isDonation) payable returns()
func (_SpSei *SpSeiSession) Stake(isDonation bool) (*types.Transaction, error) {
	return _SpSei.Contract.Stake(&_SpSei.TransactOpts, isDonation)
}

// Stake is a paid mutator transaction binding the contract method 0x7fab9e46.
//
// Solidity: function stake(bool isDonation) payable returns()
func (_SpSei *SpSeiTransactorSession) Stake(isDonation bool) (*types.Transaction, error) {
	return _SpSei.Contract.Stake(&_SpSei.TransactOpts, isDonation)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SpSei *SpSeiTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SpSei *SpSeiSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SpSei.Contract.TransferOwnership(&_SpSei.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SpSei *SpSeiTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SpSei.Contract.TransferOwnership(&_SpSei.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SpSei *SpSeiTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SpSei *SpSeiSession) Unpause() (*types.Transaction, error) {
	return _SpSei.Contract.Unpause(&_SpSei.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SpSei *SpSeiTransactorSession) Unpause() (*types.Transaction, error) {
	return _SpSei.Contract.Unpause(&_SpSei.TransactOpts)
}

// Unstake is a paid mutator transaction binding the contract method 0x2e17de78.
//
// Solidity: function unstake(uint256 amount) returns()
func (_SpSei *SpSeiTransactor) Unstake(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "unstake", amount)
}

// Unstake is a paid mutator transaction binding the contract method 0x2e17de78.
//
// Solidity: function unstake(uint256 amount) returns()
func (_SpSei *SpSeiSession) Unstake(amount *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.Unstake(&_SpSei.TransactOpts, amount)
}

// Unstake is a paid mutator transaction binding the contract method 0x2e17de78.
//
// Solidity: function unstake(uint256 amount) returns()
func (_SpSei *SpSeiTransactorSession) Unstake(amount *big.Int) (*types.Transaction, error) {
	return _SpSei.Contract.Unstake(&_SpSei.TransactOpts, amount)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_SpSei *SpSeiTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _SpSei.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_SpSei *SpSeiSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _SpSei.Contract.UpgradeToAndCall(&_SpSei.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_SpSei *SpSeiTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _SpSei.Contract.UpgradeToAndCall(&_SpSei.TransactOpts, newImplementation, data)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SpSei *SpSeiTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SpSei.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SpSei *SpSeiSession) Receive() (*types.Transaction, error) {
	return _SpSei.Contract.Receive(&_SpSei.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SpSei *SpSeiTransactorSession) Receive() (*types.Transaction, error) {
	return _SpSei.Contract.Receive(&_SpSei.TransactOpts)
}

// SpSeiClaimedIterator is returned from FilterClaimed and is used to iterate over the raw logs and unpacked data for Claimed events raised by the SpSei contract.
type SpSeiClaimedIterator struct {
	Event *SpSeiClaimed // Event containing the contract specifics and raw log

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
func (it *SpSeiClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiClaimed)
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
		it.Event = new(SpSeiClaimed)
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
func (it *SpSeiClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiClaimed represents a Claimed event raised by the SpSei contract.
type SpSeiClaimed struct {
	User      common.Address
	Amount    *big.Int
	Fee       *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterClaimed is a free log retrieval operation binding the contract event 0x9cdcf2f7714cca3508c7f0110b04a90a80a3a8dd0e35de99689db74d28c5383e.
//
// Solidity: event Claimed(address indexed user, uint256 amount, uint256 fee, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterClaimed(opts *bind.FilterOpts, user []common.Address) (*SpSeiClaimedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Claimed", userRule)
	if err != nil {
		return nil, err
	}
	return &SpSeiClaimedIterator{contract: _SpSei.contract, event: "Claimed", logs: logs, sub: sub}, nil
}

// WatchClaimed is a free log subscription operation binding the contract event 0x9cdcf2f7714cca3508c7f0110b04a90a80a3a8dd0e35de99689db74d28c5383e.
//
// Solidity: event Claimed(address indexed user, uint256 amount, uint256 fee, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchClaimed(opts *bind.WatchOpts, sink chan<- *SpSeiClaimed, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Claimed", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiClaimed)
				if err := _SpSei.contract.UnpackLog(event, "Claimed", log); err != nil {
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

// ParseClaimed is a log parse operation binding the contract event 0x9cdcf2f7714cca3508c7f0110b04a90a80a3a8dd0e35de99689db74d28c5383e.
//
// Solidity: event Claimed(address indexed user, uint256 amount, uint256 fee, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseClaimed(log types.Log) (*SpSeiClaimed, error) {
	event := new(SpSeiClaimed)
	if err := _SpSei.contract.UnpackLog(event, "Claimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the SpSei contract.
type SpSeiInitializedIterator struct {
	Event *SpSeiInitialized // Event containing the contract specifics and raw log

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
func (it *SpSeiInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiInitialized)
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
		it.Event = new(SpSeiInitialized)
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
func (it *SpSeiInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiInitialized represents a Initialized event raised by the SpSei contract.
type SpSeiInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_SpSei *SpSeiFilterer) FilterInitialized(opts *bind.FilterOpts) (*SpSeiInitializedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &SpSeiInitializedIterator{contract: _SpSei.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_SpSei *SpSeiFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *SpSeiInitialized) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiInitialized)
				if err := _SpSei.contract.UnpackLog(event, "Initialized", log); err != nil {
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

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_SpSei *SpSeiFilterer) ParseInitialized(log types.Log) (*SpSeiInitialized, error) {
	event := new(SpSeiInitialized)
	if err := _SpSei.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiInstantUnstakedIterator is returned from FilterInstantUnstaked and is used to iterate over the raw logs and unpacked data for InstantUnstaked events raised by the SpSei contract.
type SpSeiInstantUnstakedIterator struct {
	Event *SpSeiInstantUnstaked // Event containing the contract specifics and raw log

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
func (it *SpSeiInstantUnstakedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiInstantUnstaked)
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
		it.Event = new(SpSeiInstantUnstaked)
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
func (it *SpSeiInstantUnstakedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiInstantUnstakedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiInstantUnstaked represents a InstantUnstaked event raised by the SpSei contract.
type SpSeiInstantUnstaked struct {
	User          common.Address
	Amount        *big.Int
	UnstakeAmount *big.Int
	BufferBalance *big.Int
	Fee           *big.Int
	Timestamp     *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterInstantUnstaked is a free log retrieval operation binding the contract event 0xaabf6b8b0ff9cc2ebf84269b4b54c159afd61041501b5f9e21fad57abda46777.
//
// Solidity: event InstantUnstaked(address indexed user, uint256 amount, uint256 unstakeAmount, uint256 bufferBalance, uint256 fee, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterInstantUnstaked(opts *bind.FilterOpts, user []common.Address) (*SpSeiInstantUnstakedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "InstantUnstaked", userRule)
	if err != nil {
		return nil, err
	}
	return &SpSeiInstantUnstakedIterator{contract: _SpSei.contract, event: "InstantUnstaked", logs: logs, sub: sub}, nil
}

// WatchInstantUnstaked is a free log subscription operation binding the contract event 0xaabf6b8b0ff9cc2ebf84269b4b54c159afd61041501b5f9e21fad57abda46777.
//
// Solidity: event InstantUnstaked(address indexed user, uint256 amount, uint256 unstakeAmount, uint256 bufferBalance, uint256 fee, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchInstantUnstaked(opts *bind.WatchOpts, sink chan<- *SpSeiInstantUnstaked, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "InstantUnstaked", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiInstantUnstaked)
				if err := _SpSei.contract.UnpackLog(event, "InstantUnstaked", log); err != nil {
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

// ParseInstantUnstaked is a log parse operation binding the contract event 0xaabf6b8b0ff9cc2ebf84269b4b54c159afd61041501b5f9e21fad57abda46777.
//
// Solidity: event InstantUnstaked(address indexed user, uint256 amount, uint256 unstakeAmount, uint256 bufferBalance, uint256 fee, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseInstantUnstaked(log types.Log) (*SpSeiInstantUnstaked, error) {
	event := new(SpSeiInstantUnstaked)
	if err := _SpSei.contract.UnpackLog(event, "InstantUnstaked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the SpSei contract.
type SpSeiOwnershipTransferredIterator struct {
	Event *SpSeiOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *SpSeiOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiOwnershipTransferred)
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
		it.Event = new(SpSeiOwnershipTransferred)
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
func (it *SpSeiOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiOwnershipTransferred represents a OwnershipTransferred event raised by the SpSei contract.
type SpSeiOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SpSei *SpSeiFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*SpSeiOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SpSeiOwnershipTransferredIterator{contract: _SpSei.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SpSei *SpSeiFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *SpSeiOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiOwnershipTransferred)
				if err := _SpSei.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_SpSei *SpSeiFilterer) ParseOwnershipTransferred(log types.Log) (*SpSeiOwnershipTransferred, error) {
	event := new(SpSeiOwnershipTransferred)
	if err := _SpSei.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiParamsUpdatedIterator is returned from FilterParamsUpdated and is used to iterate over the raw logs and unpacked data for ParamsUpdated events raised by the SpSei contract.
type SpSeiParamsUpdatedIterator struct {
	Event *SpSeiParamsUpdated // Event containing the contract specifics and raw log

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
func (it *SpSeiParamsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiParamsUpdated)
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
		it.Event = new(SpSeiParamsUpdated)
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
func (it *SpSeiParamsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiParamsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiParamsUpdated represents a ParamsUpdated event raised by the SpSei contract.
type SpSeiParamsUpdated struct {
	Param     string
	Value     *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterParamsUpdated is a free log retrieval operation binding the contract event 0xc194909a05d344d541a4418f8a1afcb8c4a13f35e87d3faf2b4d1f736a2f00b6.
//
// Solidity: event ParamsUpdated(string param, uint256 value, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterParamsUpdated(opts *bind.FilterOpts) (*SpSeiParamsUpdatedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "ParamsUpdated")
	if err != nil {
		return nil, err
	}
	return &SpSeiParamsUpdatedIterator{contract: _SpSei.contract, event: "ParamsUpdated", logs: logs, sub: sub}, nil
}

// WatchParamsUpdated is a free log subscription operation binding the contract event 0xc194909a05d344d541a4418f8a1afcb8c4a13f35e87d3faf2b4d1f736a2f00b6.
//
// Solidity: event ParamsUpdated(string param, uint256 value, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchParamsUpdated(opts *bind.WatchOpts, sink chan<- *SpSeiParamsUpdated) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "ParamsUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiParamsUpdated)
				if err := _SpSei.contract.UnpackLog(event, "ParamsUpdated", log); err != nil {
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

// ParseParamsUpdated is a log parse operation binding the contract event 0xc194909a05d344d541a4418f8a1afcb8c4a13f35e87d3faf2b4d1f736a2f00b6.
//
// Solidity: event ParamsUpdated(string param, uint256 value, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseParamsUpdated(log types.Log) (*SpSeiParamsUpdated, error) {
	event := new(SpSeiParamsUpdated)
	if err := _SpSei.contract.UnpackLog(event, "ParamsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the SpSei contract.
type SpSeiPausedIterator struct {
	Event *SpSeiPaused // Event containing the contract specifics and raw log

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
func (it *SpSeiPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiPaused)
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
		it.Event = new(SpSeiPaused)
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
func (it *SpSeiPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiPaused represents a Paused event raised by the SpSei contract.
type SpSeiPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SpSei *SpSeiFilterer) FilterPaused(opts *bind.FilterOpts) (*SpSeiPausedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &SpSeiPausedIterator{contract: _SpSei.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SpSei *SpSeiFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *SpSeiPaused) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiPaused)
				if err := _SpSei.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_SpSei *SpSeiFilterer) ParsePaused(log types.Log) (*SpSeiPaused, error) {
	event := new(SpSeiPaused)
	if err := _SpSei.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiProtocolFeesClaimedIterator is returned from FilterProtocolFeesClaimed and is used to iterate over the raw logs and unpacked data for ProtocolFeesClaimed events raised by the SpSei contract.
type SpSeiProtocolFeesClaimedIterator struct {
	Event *SpSeiProtocolFeesClaimed // Event containing the contract specifics and raw log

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
func (it *SpSeiProtocolFeesClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiProtocolFeesClaimed)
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
		it.Event = new(SpSeiProtocolFeesClaimed)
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
func (it *SpSeiProtocolFeesClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiProtocolFeesClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiProtocolFeesClaimed represents a ProtocolFeesClaimed event raised by the SpSei contract.
type SpSeiProtocolFeesClaimed struct {
	Amount    *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeesClaimed is a free log retrieval operation binding the contract event 0xa183fe3fab3451e4394f6ec7bc6c71c823d891df2df809a3c0e87d104408fa25.
//
// Solidity: event ProtocolFeesClaimed(uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterProtocolFeesClaimed(opts *bind.FilterOpts) (*SpSeiProtocolFeesClaimedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "ProtocolFeesClaimed")
	if err != nil {
		return nil, err
	}
	return &SpSeiProtocolFeesClaimedIterator{contract: _SpSei.contract, event: "ProtocolFeesClaimed", logs: logs, sub: sub}, nil
}

// WatchProtocolFeesClaimed is a free log subscription operation binding the contract event 0xa183fe3fab3451e4394f6ec7bc6c71c823d891df2df809a3c0e87d104408fa25.
//
// Solidity: event ProtocolFeesClaimed(uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchProtocolFeesClaimed(opts *bind.WatchOpts, sink chan<- *SpSeiProtocolFeesClaimed) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "ProtocolFeesClaimed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiProtocolFeesClaimed)
				if err := _SpSei.contract.UnpackLog(event, "ProtocolFeesClaimed", log); err != nil {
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

// ParseProtocolFeesClaimed is a log parse operation binding the contract event 0xa183fe3fab3451e4394f6ec7bc6c71c823d891df2df809a3c0e87d104408fa25.
//
// Solidity: event ProtocolFeesClaimed(uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseProtocolFeesClaimed(log types.Log) (*SpSeiProtocolFeesClaimed, error) {
	event := new(SpSeiProtocolFeesClaimed)
	if err := _SpSei.contract.UnpackLog(event, "ProtocolFeesClaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiRedistributedIterator is returned from FilterRedistributed and is used to iterate over the raw logs and unpacked data for Redistributed events raised by the SpSei contract.
type SpSeiRedistributedIterator struct {
	Event *SpSeiRedistributed // Event containing the contract specifics and raw log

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
func (it *SpSeiRedistributedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiRedistributed)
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
		it.Event = new(SpSeiRedistributed)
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
func (it *SpSeiRedistributedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiRedistributedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiRedistributed represents a Redistributed event raised by the SpSei contract.
type SpSeiRedistributed struct {
	From      string
	To        string
	Amount    *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRedistributed is a free log retrieval operation binding the contract event 0x2ada4ee9ac5765ba568c5973da7dbedbbc1a149cf01864a1d9f577ba93308136.
//
// Solidity: event Redistributed(string from, string to, uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterRedistributed(opts *bind.FilterOpts) (*SpSeiRedistributedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Redistributed")
	if err != nil {
		return nil, err
	}
	return &SpSeiRedistributedIterator{contract: _SpSei.contract, event: "Redistributed", logs: logs, sub: sub}, nil
}

// WatchRedistributed is a free log subscription operation binding the contract event 0x2ada4ee9ac5765ba568c5973da7dbedbbc1a149cf01864a1d9f577ba93308136.
//
// Solidity: event Redistributed(string from, string to, uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchRedistributed(opts *bind.WatchOpts, sink chan<- *SpSeiRedistributed) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Redistributed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiRedistributed)
				if err := _SpSei.contract.UnpackLog(event, "Redistributed", log); err != nil {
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

// ParseRedistributed is a log parse operation binding the contract event 0x2ada4ee9ac5765ba568c5973da7dbedbbc1a149cf01864a1d9f577ba93308136.
//
// Solidity: event Redistributed(string from, string to, uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseRedistributed(log types.Log) (*SpSeiRedistributed, error) {
	event := new(SpSeiRedistributed)
	if err := _SpSei.contract.UnpackLog(event, "Redistributed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiRefreshedIterator is returned from FilterRefreshed and is used to iterate over the raw logs and unpacked data for Refreshed events raised by the SpSei contract.
type SpSeiRefreshedIterator struct {
	Event *SpSeiRefreshed // Event containing the contract specifics and raw log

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
func (it *SpSeiRefreshedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiRefreshed)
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
		it.Event = new(SpSeiRefreshed)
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
func (it *SpSeiRefreshedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiRefreshedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiRefreshed represents a Refreshed event raised by the SpSei contract.
type SpSeiRefreshed struct {
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRefreshed is a free log retrieval operation binding the contract event 0x2cfeea4f295d5c39c4838499d1635915f420852e4bc3ea07ced148e33b57f286.
//
// Solidity: event Refreshed(uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterRefreshed(opts *bind.FilterOpts) (*SpSeiRefreshedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Refreshed")
	if err != nil {
		return nil, err
	}
	return &SpSeiRefreshedIterator{contract: _SpSei.contract, event: "Refreshed", logs: logs, sub: sub}, nil
}

// WatchRefreshed is a free log subscription operation binding the contract event 0x2cfeea4f295d5c39c4838499d1635915f420852e4bc3ea07ced148e33b57f286.
//
// Solidity: event Refreshed(uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchRefreshed(opts *bind.WatchOpts, sink chan<- *SpSeiRefreshed) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Refreshed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiRefreshed)
				if err := _SpSei.contract.UnpackLog(event, "Refreshed", log); err != nil {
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

// ParseRefreshed is a log parse operation binding the contract event 0x2cfeea4f295d5c39c4838499d1635915f420852e4bc3ea07ced148e33b57f286.
//
// Solidity: event Refreshed(uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseRefreshed(log types.Log) (*SpSeiRefreshed, error) {
	event := new(SpSeiRefreshed)
	if err := _SpSei.contract.UnpackLog(event, "Refreshed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiReinvestedIterator is returned from FilterReinvested and is used to iterate over the raw logs and unpacked data for Reinvested events raised by the SpSei contract.
type SpSeiReinvestedIterator struct {
	Event *SpSeiReinvested // Event containing the contract specifics and raw log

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
func (it *SpSeiReinvestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiReinvested)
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
		it.Event = new(SpSeiReinvested)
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
func (it *SpSeiReinvestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiReinvestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiReinvested represents a Reinvested event raised by the SpSei contract.
type SpSeiReinvested struct {
	Amount    *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterReinvested is a free log retrieval operation binding the contract event 0x61d66d8767ff702762e19c18b3cf4a23e2eef70b62fde2720244871ba6d796c7.
//
// Solidity: event Reinvested(uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterReinvested(opts *bind.FilterOpts) (*SpSeiReinvestedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Reinvested")
	if err != nil {
		return nil, err
	}
	return &SpSeiReinvestedIterator{contract: _SpSei.contract, event: "Reinvested", logs: logs, sub: sub}, nil
}

// WatchReinvested is a free log subscription operation binding the contract event 0x61d66d8767ff702762e19c18b3cf4a23e2eef70b62fde2720244871ba6d796c7.
//
// Solidity: event Reinvested(uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchReinvested(opts *bind.WatchOpts, sink chan<- *SpSeiReinvested) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Reinvested")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiReinvested)
				if err := _SpSei.contract.UnpackLog(event, "Reinvested", log); err != nil {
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

// ParseReinvested is a log parse operation binding the contract event 0x61d66d8767ff702762e19c18b3cf4a23e2eef70b62fde2720244871ba6d796c7.
//
// Solidity: event Reinvested(uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseReinvested(log types.Log) (*SpSeiReinvested, error) {
	event := new(SpSeiReinvested)
	if err := _SpSei.contract.UnpackLog(event, "Reinvested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiStakedIterator is returned from FilterStaked and is used to iterate over the raw logs and unpacked data for Staked events raised by the SpSei contract.
type SpSeiStakedIterator struct {
	Event *SpSeiStaked // Event containing the contract specifics and raw log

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
func (it *SpSeiStakedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiStaked)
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
		it.Event = new(SpSeiStaked)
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
func (it *SpSeiStakedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiStakedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiStaked represents a Staked event raised by the SpSei contract.
type SpSeiStaked struct {
	User                 common.Address
	InAmount             *big.Int
	LstAmount            *big.Int
	StakeAmount          *big.Int
	BufferBalance        *big.Int
	CurrentExchangeRatio *big.Int
	Timestamp            *big.Int
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterStaked is a free log retrieval operation binding the contract event 0xc16be9a586414a157dd46b4d023aa9997a025dd1cbbaa67ac0c1b8273a5eaf55.
//
// Solidity: event Staked(address indexed user, uint256 inAmount, uint256 lstAmount, uint256 stakeAmount, uint256 bufferBalance, uint256 currentExchangeRatio, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterStaked(opts *bind.FilterOpts, user []common.Address) (*SpSeiStakedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Staked", userRule)
	if err != nil {
		return nil, err
	}
	return &SpSeiStakedIterator{contract: _SpSei.contract, event: "Staked", logs: logs, sub: sub}, nil
}

// WatchStaked is a free log subscription operation binding the contract event 0xc16be9a586414a157dd46b4d023aa9997a025dd1cbbaa67ac0c1b8273a5eaf55.
//
// Solidity: event Staked(address indexed user, uint256 inAmount, uint256 lstAmount, uint256 stakeAmount, uint256 bufferBalance, uint256 currentExchangeRatio, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchStaked(opts *bind.WatchOpts, sink chan<- *SpSeiStaked, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Staked", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiStaked)
				if err := _SpSei.contract.UnpackLog(event, "Staked", log); err != nil {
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

// ParseStaked is a log parse operation binding the contract event 0xc16be9a586414a157dd46b4d023aa9997a025dd1cbbaa67ac0c1b8273a5eaf55.
//
// Solidity: event Staked(address indexed user, uint256 inAmount, uint256 lstAmount, uint256 stakeAmount, uint256 bufferBalance, uint256 currentExchangeRatio, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseStaked(log types.Log) (*SpSeiStaked, error) {
	event := new(SpSeiStaked)
	if err := _SpSei.contract.UnpackLog(event, "Staked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiTiersSetIterator is returned from FilterTiersSet and is used to iterate over the raw logs and unpacked data for TiersSet events raised by the SpSei contract.
type SpSeiTiersSetIterator struct {
	Event *SpSeiTiersSet // Event containing the contract specifics and raw log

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
func (it *SpSeiTiersSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiTiersSet)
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
		it.Event = new(SpSeiTiersSet)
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
func (it *SpSeiTiersSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiTiersSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiTiersSet represents a TiersSet event raised by the SpSei contract.
type SpSeiTiersSet struct {
	Tiers         []*big.Int
	TierFeeRatios []*big.Int
	Timestamp     *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterTiersSet is a free log retrieval operation binding the contract event 0x18136faa580e170ea2de80374b9e4ebb0010f1f8d372246dfe30a4df3d2e0bf1.
//
// Solidity: event TiersSet(uint256[] tiers, uint256[] tierFeeRatios, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterTiersSet(opts *bind.FilterOpts) (*SpSeiTiersSetIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "TiersSet")
	if err != nil {
		return nil, err
	}
	return &SpSeiTiersSetIterator{contract: _SpSei.contract, event: "TiersSet", logs: logs, sub: sub}, nil
}

// WatchTiersSet is a free log subscription operation binding the contract event 0x18136faa580e170ea2de80374b9e4ebb0010f1f8d372246dfe30a4df3d2e0bf1.
//
// Solidity: event TiersSet(uint256[] tiers, uint256[] tierFeeRatios, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchTiersSet(opts *bind.WatchOpts, sink chan<- *SpSeiTiersSet) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "TiersSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiTiersSet)
				if err := _SpSei.contract.UnpackLog(event, "TiersSet", log); err != nil {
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

// ParseTiersSet is a log parse operation binding the contract event 0x18136faa580e170ea2de80374b9e4ebb0010f1f8d372246dfe30a4df3d2e0bf1.
//
// Solidity: event TiersSet(uint256[] tiers, uint256[] tierFeeRatios, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseTiersSet(log types.Log) (*SpSeiTiersSet, error) {
	event := new(SpSeiTiersSet)
	if err := _SpSei.contract.UnpackLog(event, "TiersSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the SpSei contract.
type SpSeiUnpausedIterator struct {
	Event *SpSeiUnpaused // Event containing the contract specifics and raw log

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
func (it *SpSeiUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiUnpaused)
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
		it.Event = new(SpSeiUnpaused)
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
func (it *SpSeiUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiUnpaused represents a Unpaused event raised by the SpSei contract.
type SpSeiUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SpSei *SpSeiFilterer) FilterUnpaused(opts *bind.FilterOpts) (*SpSeiUnpausedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &SpSeiUnpausedIterator{contract: _SpSei.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SpSei *SpSeiFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *SpSeiUnpaused) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiUnpaused)
				if err := _SpSei.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_SpSei *SpSeiFilterer) ParseUnpaused(log types.Log) (*SpSeiUnpaused, error) {
	event := new(SpSeiUnpaused)
	if err := _SpSei.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiUnstakeValidatorsSetIterator is returned from FilterUnstakeValidatorsSet and is used to iterate over the raw logs and unpacked data for UnstakeValidatorsSet events raised by the SpSei contract.
type SpSeiUnstakeValidatorsSetIterator struct {
	Event *SpSeiUnstakeValidatorsSet // Event containing the contract specifics and raw log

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
func (it *SpSeiUnstakeValidatorsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiUnstakeValidatorsSet)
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
		it.Event = new(SpSeiUnstakeValidatorsSet)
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
func (it *SpSeiUnstakeValidatorsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiUnstakeValidatorsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiUnstakeValidatorsSet represents a UnstakeValidatorsSet event raised by the SpSei contract.
type SpSeiUnstakeValidatorsSet struct {
	UnstakeValidators []string
	Timestamp         *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterUnstakeValidatorsSet is a free log retrieval operation binding the contract event 0xd751653b41e615bb0b2459b08f5cd8e0ace710db9ded60bc1304d7f61ecc8c8e.
//
// Solidity: event UnstakeValidatorsSet(string[] unstakeValidators, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterUnstakeValidatorsSet(opts *bind.FilterOpts) (*SpSeiUnstakeValidatorsSetIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "UnstakeValidatorsSet")
	if err != nil {
		return nil, err
	}
	return &SpSeiUnstakeValidatorsSetIterator{contract: _SpSei.contract, event: "UnstakeValidatorsSet", logs: logs, sub: sub}, nil
}

// WatchUnstakeValidatorsSet is a free log subscription operation binding the contract event 0xd751653b41e615bb0b2459b08f5cd8e0ace710db9ded60bc1304d7f61ecc8c8e.
//
// Solidity: event UnstakeValidatorsSet(string[] unstakeValidators, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchUnstakeValidatorsSet(opts *bind.WatchOpts, sink chan<- *SpSeiUnstakeValidatorsSet) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "UnstakeValidatorsSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiUnstakeValidatorsSet)
				if err := _SpSei.contract.UnpackLog(event, "UnstakeValidatorsSet", log); err != nil {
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

// ParseUnstakeValidatorsSet is a log parse operation binding the contract event 0xd751653b41e615bb0b2459b08f5cd8e0ace710db9ded60bc1304d7f61ecc8c8e.
//
// Solidity: event UnstakeValidatorsSet(string[] unstakeValidators, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseUnstakeValidatorsSet(log types.Log) (*SpSeiUnstakeValidatorsSet, error) {
	event := new(SpSeiUnstakeValidatorsSet)
	if err := _SpSei.contract.UnpackLog(event, "UnstakeValidatorsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiUnstakedIterator is returned from FilterUnstaked and is used to iterate over the raw logs and unpacked data for Unstaked events raised by the SpSei contract.
type SpSeiUnstakedIterator struct {
	Event *SpSeiUnstaked // Event containing the contract specifics and raw log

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
func (it *SpSeiUnstakedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiUnstaked)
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
		it.Event = new(SpSeiUnstaked)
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
func (it *SpSeiUnstakedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiUnstakedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiUnstaked represents a Unstaked event raised by the SpSei contract.
type SpSeiUnstaked struct {
	User                 common.Address
	Amount               *big.Int
	UnstakeAmount        *big.Int
	CurrentExchangeRatio *big.Int
	Timestamp            *big.Int
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterUnstaked is a free log retrieval operation binding the contract event 0xdcfd2b4017d03f7e541021db793b2f9b31e4acdee005f789e52853c390e3e962.
//
// Solidity: event Unstaked(address indexed user, uint256 amount, uint256 unstakeAmount, uint256 currentExchangeRatio, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterUnstaked(opts *bind.FilterOpts, user []common.Address) (*SpSeiUnstakedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Unstaked", userRule)
	if err != nil {
		return nil, err
	}
	return &SpSeiUnstakedIterator{contract: _SpSei.contract, event: "Unstaked", logs: logs, sub: sub}, nil
}

// WatchUnstaked is a free log subscription operation binding the contract event 0xdcfd2b4017d03f7e541021db793b2f9b31e4acdee005f789e52853c390e3e962.
//
// Solidity: event Unstaked(address indexed user, uint256 amount, uint256 unstakeAmount, uint256 currentExchangeRatio, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchUnstaked(opts *bind.WatchOpts, sink chan<- *SpSeiUnstaked, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Unstaked", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiUnstaked)
				if err := _SpSei.contract.UnpackLog(event, "Unstaked", log); err != nil {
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

// ParseUnstaked is a log parse operation binding the contract event 0xdcfd2b4017d03f7e541021db793b2f9b31e4acdee005f789e52853c390e3e962.
//
// Solidity: event Unstaked(address indexed user, uint256 amount, uint256 unstakeAmount, uint256 currentExchangeRatio, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseUnstaked(log types.Log) (*SpSeiUnstaked, error) {
	event := new(SpSeiUnstaked)
	if err := _SpSei.contract.UnpackLog(event, "Unstaked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the SpSei contract.
type SpSeiUpgradedIterator struct {
	Event *SpSeiUpgraded // Event containing the contract specifics and raw log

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
func (it *SpSeiUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiUpgraded)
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
		it.Event = new(SpSeiUpgraded)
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
func (it *SpSeiUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiUpgraded represents a Upgraded event raised by the SpSei contract.
type SpSeiUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_SpSei *SpSeiFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*SpSeiUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &SpSeiUpgradedIterator{contract: _SpSei.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_SpSei *SpSeiFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *SpSeiUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiUpgraded)
				if err := _SpSei.contract.UnpackLog(event, "Upgraded", log); err != nil {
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

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_SpSei *SpSeiFilterer) ParseUpgraded(log types.Log) (*SpSeiUpgraded, error) {
	event := new(SpSeiUpgraded)
	if err := _SpSei.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiValidatorAddedIterator is returned from FilterValidatorAdded and is used to iterate over the raw logs and unpacked data for ValidatorAdded events raised by the SpSei contract.
type SpSeiValidatorAddedIterator struct {
	Event *SpSeiValidatorAdded // Event containing the contract specifics and raw log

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
func (it *SpSeiValidatorAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiValidatorAdded)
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
		it.Event = new(SpSeiValidatorAdded)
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
func (it *SpSeiValidatorAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiValidatorAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiValidatorAdded represents a ValidatorAdded event raised by the SpSei contract.
type SpSeiValidatorAdded struct {
	Validator    string
	TargetAmount *big.Int
	Timestamp    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterValidatorAdded is a free log retrieval operation binding the contract event 0xd821982dda62ce3db9a315253d7be0e05252af13522413d6880d84365491a68b.
//
// Solidity: event ValidatorAdded(string validator, uint256 targetAmount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterValidatorAdded(opts *bind.FilterOpts) (*SpSeiValidatorAddedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "ValidatorAdded")
	if err != nil {
		return nil, err
	}
	return &SpSeiValidatorAddedIterator{contract: _SpSei.contract, event: "ValidatorAdded", logs: logs, sub: sub}, nil
}

// WatchValidatorAdded is a free log subscription operation binding the contract event 0xd821982dda62ce3db9a315253d7be0e05252af13522413d6880d84365491a68b.
//
// Solidity: event ValidatorAdded(string validator, uint256 targetAmount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchValidatorAdded(opts *bind.WatchOpts, sink chan<- *SpSeiValidatorAdded) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "ValidatorAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiValidatorAdded)
				if err := _SpSei.contract.UnpackLog(event, "ValidatorAdded", log); err != nil {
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

// ParseValidatorAdded is a log parse operation binding the contract event 0xd821982dda62ce3db9a315253d7be0e05252af13522413d6880d84365491a68b.
//
// Solidity: event ValidatorAdded(string validator, uint256 targetAmount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseValidatorAdded(log types.Log) (*SpSeiValidatorAdded, error) {
	event := new(SpSeiValidatorAdded)
	if err := _SpSei.contract.UnpackLog(event, "ValidatorAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiValidatorPrioritySetIterator is returned from FilterValidatorPrioritySet and is used to iterate over the raw logs and unpacked data for ValidatorPrioritySet events raised by the SpSei contract.
type SpSeiValidatorPrioritySetIterator struct {
	Event *SpSeiValidatorPrioritySet // Event containing the contract specifics and raw log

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
func (it *SpSeiValidatorPrioritySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiValidatorPrioritySet)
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
		it.Event = new(SpSeiValidatorPrioritySet)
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
func (it *SpSeiValidatorPrioritySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiValidatorPrioritySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiValidatorPrioritySet represents a ValidatorPrioritySet event raised by the SpSei contract.
type SpSeiValidatorPrioritySet struct {
	PriorityList []string
	IsInPriority bool
	Timestamp    *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterValidatorPrioritySet is a free log retrieval operation binding the contract event 0xcc62ec8622ba05b7d5a28f983b670f90e3271ccf38941ec69bfc4030ac37a9c7.
//
// Solidity: event ValidatorPrioritySet(string[] priorityList, bool isInPriority, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterValidatorPrioritySet(opts *bind.FilterOpts) (*SpSeiValidatorPrioritySetIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "ValidatorPrioritySet")
	if err != nil {
		return nil, err
	}
	return &SpSeiValidatorPrioritySetIterator{contract: _SpSei.contract, event: "ValidatorPrioritySet", logs: logs, sub: sub}, nil
}

// WatchValidatorPrioritySet is a free log subscription operation binding the contract event 0xcc62ec8622ba05b7d5a28f983b670f90e3271ccf38941ec69bfc4030ac37a9c7.
//
// Solidity: event ValidatorPrioritySet(string[] priorityList, bool isInPriority, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchValidatorPrioritySet(opts *bind.WatchOpts, sink chan<- *SpSeiValidatorPrioritySet) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "ValidatorPrioritySet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiValidatorPrioritySet)
				if err := _SpSei.contract.UnpackLog(event, "ValidatorPrioritySet", log); err != nil {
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

// ParseValidatorPrioritySet is a log parse operation binding the contract event 0xcc62ec8622ba05b7d5a28f983b670f90e3271ccf38941ec69bfc4030ac37a9c7.
//
// Solidity: event ValidatorPrioritySet(string[] priorityList, bool isInPriority, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseValidatorPrioritySet(log types.Log) (*SpSeiValidatorPrioritySet, error) {
	event := new(SpSeiValidatorPrioritySet)
	if err := _SpSei.contract.UnpackLog(event, "ValidatorPrioritySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiValidatorRemovedIterator is returned from FilterValidatorRemoved and is used to iterate over the raw logs and unpacked data for ValidatorRemoved events raised by the SpSei contract.
type SpSeiValidatorRemovedIterator struct {
	Event *SpSeiValidatorRemoved // Event containing the contract specifics and raw log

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
func (it *SpSeiValidatorRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiValidatorRemoved)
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
		it.Event = new(SpSeiValidatorRemoved)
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
func (it *SpSeiValidatorRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiValidatorRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiValidatorRemoved represents a ValidatorRemoved event raised by the SpSei contract.
type SpSeiValidatorRemoved struct {
	Validator string
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterValidatorRemoved is a free log retrieval operation binding the contract event 0x162b44184e6b5c95dfb83f541f52017151025d91613378f94997681063319580.
//
// Solidity: event ValidatorRemoved(string validator, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterValidatorRemoved(opts *bind.FilterOpts) (*SpSeiValidatorRemovedIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "ValidatorRemoved")
	if err != nil {
		return nil, err
	}
	return &SpSeiValidatorRemovedIterator{contract: _SpSei.contract, event: "ValidatorRemoved", logs: logs, sub: sub}, nil
}

// WatchValidatorRemoved is a free log subscription operation binding the contract event 0x162b44184e6b5c95dfb83f541f52017151025d91613378f94997681063319580.
//
// Solidity: event ValidatorRemoved(string validator, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchValidatorRemoved(opts *bind.WatchOpts, sink chan<- *SpSeiValidatorRemoved) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "ValidatorRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiValidatorRemoved)
				if err := _SpSei.contract.UnpackLog(event, "ValidatorRemoved", log); err != nil {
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

// ParseValidatorRemoved is a log parse operation binding the contract event 0x162b44184e6b5c95dfb83f541f52017151025d91613378f94997681063319580.
//
// Solidity: event ValidatorRemoved(string validator, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseValidatorRemoved(log types.Log) (*SpSeiValidatorRemoved, error) {
	event := new(SpSeiValidatorRemoved)
	if err := _SpSei.contract.UnpackLog(event, "ValidatorRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiValidatorTargetAmountSetIterator is returned from FilterValidatorTargetAmountSet and is used to iterate over the raw logs and unpacked data for ValidatorTargetAmountSet events raised by the SpSei contract.
type SpSeiValidatorTargetAmountSetIterator struct {
	Event *SpSeiValidatorTargetAmountSet // Event containing the contract specifics and raw log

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
func (it *SpSeiValidatorTargetAmountSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiValidatorTargetAmountSet)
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
		it.Event = new(SpSeiValidatorTargetAmountSet)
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
func (it *SpSeiValidatorTargetAmountSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiValidatorTargetAmountSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiValidatorTargetAmountSet represents a ValidatorTargetAmountSet event raised by the SpSei contract.
type SpSeiValidatorTargetAmountSet struct {
	Validators    []string
	TargetAmounts []*big.Int
	Timestamp     *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterValidatorTargetAmountSet is a free log retrieval operation binding the contract event 0x6dd3afe483c7cafca94f4c794c6f9f4573febb358baf8ac1f00db2a561146029.
//
// Solidity: event ValidatorTargetAmountSet(string[] validators, uint256[] targetAmounts, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterValidatorTargetAmountSet(opts *bind.FilterOpts) (*SpSeiValidatorTargetAmountSetIterator, error) {

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "ValidatorTargetAmountSet")
	if err != nil {
		return nil, err
	}
	return &SpSeiValidatorTargetAmountSetIterator{contract: _SpSei.contract, event: "ValidatorTargetAmountSet", logs: logs, sub: sub}, nil
}

// WatchValidatorTargetAmountSet is a free log subscription operation binding the contract event 0x6dd3afe483c7cafca94f4c794c6f9f4573febb358baf8ac1f00db2a561146029.
//
// Solidity: event ValidatorTargetAmountSet(string[] validators, uint256[] targetAmounts, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchValidatorTargetAmountSet(opts *bind.WatchOpts, sink chan<- *SpSeiValidatorTargetAmountSet) (event.Subscription, error) {

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "ValidatorTargetAmountSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiValidatorTargetAmountSet)
				if err := _SpSei.contract.UnpackLog(event, "ValidatorTargetAmountSet", log); err != nil {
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

// ParseValidatorTargetAmountSet is a log parse operation binding the contract event 0x6dd3afe483c7cafca94f4c794c6f9f4573febb358baf8ac1f00db2a561146029.
//
// Solidity: event ValidatorTargetAmountSet(string[] validators, uint256[] targetAmounts, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseValidatorTargetAmountSet(log types.Log) (*SpSeiValidatorTargetAmountSet, error) {
	event := new(SpSeiValidatorTargetAmountSet)
	if err := _SpSei.contract.UnpackLog(event, "ValidatorTargetAmountSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SpSeiWithdrawedIterator is returned from FilterWithdrawed and is used to iterate over the raw logs and unpacked data for Withdrawed events raised by the SpSei contract.
type SpSeiWithdrawedIterator struct {
	Event *SpSeiWithdrawed // Event containing the contract specifics and raw log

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
func (it *SpSeiWithdrawedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SpSeiWithdrawed)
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
		it.Event = new(SpSeiWithdrawed)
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
func (it *SpSeiWithdrawedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SpSeiWithdrawedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SpSeiWithdrawed represents a Withdrawed event raised by the SpSei contract.
type SpSeiWithdrawed struct {
	User      common.Address
	Amount    *big.Int
	Timestamp *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterWithdrawed is a free log retrieval operation binding the contract event 0x4cdcd27ae88503b2d4d3034a348b78aec00eca6369f48e5002ca3df8686b9b3e.
//
// Solidity: event Withdrawed(address indexed user, uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) FilterWithdrawed(opts *bind.FilterOpts, user []common.Address) (*SpSeiWithdrawedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.FilterLogs(opts, "Withdrawed", userRule)
	if err != nil {
		return nil, err
	}
	return &SpSeiWithdrawedIterator{contract: _SpSei.contract, event: "Withdrawed", logs: logs, sub: sub}, nil
}

// WatchWithdrawed is a free log subscription operation binding the contract event 0x4cdcd27ae88503b2d4d3034a348b78aec00eca6369f48e5002ca3df8686b9b3e.
//
// Solidity: event Withdrawed(address indexed user, uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) WatchWithdrawed(opts *bind.WatchOpts, sink chan<- *SpSeiWithdrawed, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _SpSei.contract.WatchLogs(opts, "Withdrawed", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SpSeiWithdrawed)
				if err := _SpSei.contract.UnpackLog(event, "Withdrawed", log); err != nil {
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

// ParseWithdrawed is a log parse operation binding the contract event 0x4cdcd27ae88503b2d4d3034a348b78aec00eca6369f48e5002ca3df8686b9b3e.
//
// Solidity: event Withdrawed(address indexed user, uint256 amount, uint256 timestamp)
func (_SpSei *SpSeiFilterer) ParseWithdrawed(log types.Log) (*SpSeiWithdrawed, error) {
	event := new(SpSeiWithdrawed)
	if err := _SpSei.contract.UnpackLog(event, "Withdrawed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
