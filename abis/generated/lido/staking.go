// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package lido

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

// LidoStakingMetaData contains all meta data concerning the LidoStaking contract.
var LidoStakingMetaData = &bind.MetaData{
	ABI: "[{\"constant\":false,\"inputs\":[],\"name\":\"resume\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"name\":\"\",\"type\":\"string\"}],\"payable\":false,\"stateMutability\":\"pure\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"stop\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"hasInitialized\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_spender\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"STAKING_CONTROL_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_depositContract\",\"type\":\"address\"},{\"name\":\"_oracle\",\"type\":\"address\"},{\"name\":\"_operators\",\"type\":\"address\"},{\"name\":\"_treasury\",\"type\":\"address\"},{\"name\":\"_insuranceFund\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getInsuranceFund\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_ethAmount\",\"type\":\"uint256\"}],\"name\":\"getSharesByPooledEth\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"isStakingPaused\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_sender\",\"type\":\"address\"},{\"name\":\"_recipient\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getOperators\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_script\",\"type\":\"bytes\"}],\"name\":\"getEVMScriptExecutor\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_maxStakeLimit\",\"type\":\"uint256\"},{\"name\":\"_stakeLimitIncreasePerBlock\",\"type\":\"uint256\"}],\"name\":\"setStakingLimit\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"RESUME_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"name\":\"\",\"type\":\"uint8\"}],\"payable\":false,\"stateMutability\":\"pure\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getRecoveryVault\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"DEPOSIT_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"DEPOSIT_SIZE\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getTotalPooledEther\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"PAUSE_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_spender\",\"type\":\"address\"},{\"name\":\"_addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getTreasury\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"isStopped\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"MANAGE_WITHDRAWAL_KEY\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getBufferedEther\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"receiveELRewards\",\"outputs\":[],\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getELRewardsWithdrawalLimit\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"SIGNATURE_LENGTH\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getWithdrawalCredentials\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getCurrentStakeLimit\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_limitPoints\",\"type\":\"uint16\"}],\"name\":\"setELRewardsWithdrawalLimit\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_beaconValidators\",\"type\":\"uint256\"},{\"name\":\"_beaconBalance\",\"type\":\"uint256\"}],\"name\":\"handleOracleReport\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getStakeLimitFullInfo\",\"outputs\":[{\"name\":\"isStakingPaused\",\"type\":\"bool\"},{\"name\":\"isStakingLimitSet\",\"type\":\"bool\"},{\"name\":\"currentStakeLimit\",\"type\":\"uint256\"},{\"name\":\"maxStakeLimit\",\"type\":\"uint256\"},{\"name\":\"maxStakeLimitGrowthBlocks\",\"type\":\"uint256\"},{\"name\":\"prevStakeLimit\",\"type\":\"uint256\"},{\"name\":\"prevStakeBlockNumber\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"SET_EL_REWARDS_WITHDRAWAL_LIMIT_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getELRewardsVault\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"resumeStaking\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getFeeDistribution\",\"outputs\":[{\"name\":\"treasuryFeeBasisPoints\",\"type\":\"uint16\"},{\"name\":\"insuranceFeeBasisPoints\",\"type\":\"uint16\"},{\"name\":\"operatorsFeeBasisPoints\",\"type\":\"uint16\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_sharesAmount\",\"type\":\"uint256\"}],\"name\":\"getPooledEthByShares\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_executionLayerRewardsVault\",\"type\":\"address\"}],\"name\":\"setELRewardsVault\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"token\",\"type\":\"address\"}],\"name\":\"allowRecoverability\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"MANAGE_PROTOCOL_CONTRACTS_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"appId\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getOracle\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getInitializationBlock\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_treasuryFeeBasisPoints\",\"type\":\"uint16\"},{\"name\":\"_insuranceFeeBasisPoints\",\"type\":\"uint16\"},{\"name\":\"_operatorsFeeBasisPoints\",\"type\":\"uint16\"}],\"name\":\"setFeeDistribution\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_feeBasisPoints\",\"type\":\"uint16\"}],\"name\":\"setFee\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_recipient\",\"type\":\"address\"},{\"name\":\"_sharesAmount\",\"type\":\"uint256\"}],\"name\":\"transferShares\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_maxDeposits\",\"type\":\"uint256\"}],\"name\":\"depositBufferedEther\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"name\":\"\",\"type\":\"string\"}],\"payable\":false,\"stateMutability\":\"pure\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"MANAGE_FEE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_token\",\"type\":\"address\"}],\"name\":\"transferToVault\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_sender\",\"type\":\"address\"},{\"name\":\"_role\",\"type\":\"bytes32\"},{\"name\":\"_params\",\"type\":\"uint256[]\"}],\"name\":\"canPerform\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_referral\",\"type\":\"address\"}],\"name\":\"submit\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"WITHDRAWAL_CREDENTIALS_LENGTH\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_spender\",\"type\":\"address\"},{\"name\":\"_subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getEVMScriptRegistry\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"PUBKEY_LENGTH\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"SET_EL_REWARDS_VAULT_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_recipient\",\"type\":\"address\"},{\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getDepositContract\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getBeaconStat\",\"outputs\":[{\"name\":\"depositedValidators\",\"type\":\"uint256\"},{\"name\":\"beaconValidators\",\"type\":\"uint256\"},{\"name\":\"beaconBalance\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"removeStakingLimit\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"BURN_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getFee\",\"outputs\":[{\"name\":\"feeBasisPoints\",\"type\":\"uint16\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"kernel\",\"outputs\":[{\"name\":\"\",\"type\":\"address\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getTotalShares\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_owner\",\"type\":\"address\"},{\"name\":\"_spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"isPetrified\",\"outputs\":[{\"name\":\"\",\"type\":\"bool\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_oracle\",\"type\":\"address\"},{\"name\":\"_treasury\",\"type\":\"address\"},{\"name\":\"_insuranceFund\",\"type\":\"address\"}],\"name\":\"setProtocolContracts\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_withdrawalCredentials\",\"type\":\"bytes32\"}],\"name\":\"setWithdrawalCredentials\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"STAKING_PAUSE_ROLE\",\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"depositBufferedEther\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[{\"name\":\"_account\",\"type\":\"address\"},{\"name\":\"_sharesAmount\",\"type\":\"uint256\"}],\"name\":\"burnShares\",\"outputs\":[{\"name\":\"newTotalShares\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[{\"name\":\"_account\",\"type\":\"address\"}],\"name\":\"sharesOf\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"constant\":false,\"inputs\":[],\"name\":\"pauseStaking\",\"outputs\":[],\"payable\":false,\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"constant\":true,\"inputs\":[],\"name\":\"getTotalELRewardsCollected\",\"outputs\":[{\"name\":\"\",\"type\":\"uint256\"}],\"payable\":false,\"stateMutability\":\"view\",\"type\":\"function\"},{\"payable\":true,\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"executor\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"script\",\"type\":\"bytes\"},{\"indexed\":false,\"name\":\"input\",\"type\":\"bytes\"},{\"indexed\":false,\"name\":\"returnData\",\"type\":\"bytes\"}],\"name\":\"ScriptResult\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"vault\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RecoverToVault\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"sharesValue\",\"type\":\"uint256\"}],\"name\":\"TransferShares\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"preRebaseTokenAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"postRebaseTokenAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"sharesAmount\",\"type\":\"uint256\"}],\"name\":\"SharesBurnt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"Stopped\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"Resumed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"StakingPaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"StakingResumed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"maxStakeLimit\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"stakeLimitIncreasePerBlock\",\"type\":\"uint256\"}],\"name\":\"StakingLimitSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"StakingLimitRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"oracle\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"treasury\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"insuranceFund\",\"type\":\"address\"}],\"name\":\"ProtocolContactsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"feeBasisPoints\",\"type\":\"uint16\"}],\"name\":\"FeeSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"treasuryFeeBasisPoints\",\"type\":\"uint16\"},{\"indexed\":false,\"name\":\"insuranceFeeBasisPoints\",\"type\":\"uint16\"},{\"indexed\":false,\"name\":\"operatorsFeeBasisPoints\",\"type\":\"uint16\"}],\"name\":\"FeeDistributionSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"ELRewardsReceived\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"limitPoints\",\"type\":\"uint256\"}],\"name\":\"ELRewardsWithdrawalLimitSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"withdrawalCredentials\",\"type\":\"bytes32\"}],\"name\":\"WithdrawalCredentialsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"executionLayerRewardsVault\",\"type\":\"address\"}],\"name\":\"ELRewardsVaultSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"referral\",\"type\":\"address\"}],\"name\":\"Submitted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Unbuffered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"name\":\"sentFromBuffer\",\"type\":\"uint256\"},{\"indexed\":true,\"name\":\"pubkeyHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"name\":\"etherAmount\",\"type\":\"uint256\"}],\"name\":\"Withdrawal\",\"type\":\"event\"}]",
}

// LidoStakingABI is the input ABI used to generate the binding from.
// Deprecated: Use LidoStakingMetaData.ABI instead.
var LidoStakingABI = LidoStakingMetaData.ABI

// LidoStaking is an auto generated Go binding around an Ethereum contract.
type LidoStaking struct {
	LidoStakingCaller     // Read-only binding to the contract
	LidoStakingTransactor // Write-only binding to the contract
	LidoStakingFilterer   // Log filterer for contract events
}

// LidoStakingCaller is an auto generated read-only Go binding around an Ethereum contract.
type LidoStakingCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LidoStakingTransactor is an auto generated write-only Go binding around an Ethereum contract.
type LidoStakingTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LidoStakingFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type LidoStakingFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LidoStakingSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type LidoStakingSession struct {
	Contract     *LidoStaking             // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LidoStakingCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type LidoStakingCallerSession struct {
	Contract *LidoStakingCaller   // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// LidoStakingTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type LidoStakingTransactorSession struct {
	Contract     *LidoStakingTransactor   // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LidoStakingRaw is an auto generated low-level Go binding around an Ethereum contract.
type LidoStakingRaw struct {
	Contract *LidoStaking // Generic contract binding to access the raw methods on
}

// LidoStakingCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type LidoStakingCallerRaw struct {
	Contract *LidoStakingCaller // Generic read-only contract binding to access the raw methods on
}

// LidoStakingTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type LidoStakingTransactorRaw struct {
	Contract *LidoStakingTransactor // Generic write-only contract binding to access the raw methods on
}

// NewLidoStaking creates a new instance of LidoStaking, bound to a specific deployed contract.
func NewLidoStaking(address common.Address, backend bind.ContractBackend) (*LidoStaking, error) {
	contract, err := bindLidoStaking(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &LidoStaking{LidoStakingCaller: LidoStakingCaller{contract: contract}, LidoStakingTransactor: LidoStakingTransactor{contract: contract}, LidoStakingFilterer: LidoStakingFilterer{contract: contract}}, nil
}

// NewLidoStakingCaller creates a new read-only instance of LidoStaking, bound to a specific deployed contract.
func NewLidoStakingCaller(address common.Address, caller bind.ContractCaller) (*LidoStakingCaller, error) {
	contract, err := bindLidoStaking(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &LidoStakingCaller{contract: contract}, nil
}

// NewLidoStakingTransactor creates a new write-only instance of LidoStaking, bound to a specific deployed contract.
func NewLidoStakingTransactor(address common.Address, transactor bind.ContractTransactor) (*LidoStakingTransactor, error) {
	contract, err := bindLidoStaking(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &LidoStakingTransactor{contract: contract}, nil
}

// NewLidoStakingFilterer creates a new log filterer instance of LidoStaking, bound to a specific deployed contract.
func NewLidoStakingFilterer(address common.Address, filterer bind.ContractFilterer) (*LidoStakingFilterer, error) {
	contract, err := bindLidoStaking(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &LidoStakingFilterer{contract: contract}, nil
}

// bindLidoStaking binds a generic wrapper to an already deployed contract.
func bindLidoStaking(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := LidoStakingMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LidoStaking *LidoStakingRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LidoStaking.Contract.LidoStakingCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LidoStaking *LidoStakingRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.Contract.LidoStakingTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LidoStaking *LidoStakingRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LidoStaking.Contract.LidoStakingTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LidoStaking *LidoStakingCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LidoStaking.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LidoStaking *LidoStakingTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LidoStaking *LidoStakingTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LidoStaking.Contract.contract.Transact(opts, method, params...)
}

// BURNROLE is a free data retrieval call binding the contract method 0xb930908f.
//
// Solidity: function BURN_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) BURNROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "BURN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// BURNROLE is a free data retrieval call binding the contract method 0xb930908f.
//
// Solidity: function BURN_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) BURNROLE() ([32]byte, error) {
	return _LidoStaking.Contract.BURNROLE(&_LidoStaking.CallOpts)
}

// BURNROLE is a free data retrieval call binding the contract method 0xb930908f.
//
// Solidity: function BURN_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) BURNROLE() ([32]byte, error) {
	return _LidoStaking.Contract.BURNROLE(&_LidoStaking.CallOpts)
}

// DEPOSITROLE is a free data retrieval call binding the contract method 0x353efdcf.
//
// Solidity: function DEPOSIT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) DEPOSITROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "DEPOSIT_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEPOSITROLE is a free data retrieval call binding the contract method 0x353efdcf.
//
// Solidity: function DEPOSIT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) DEPOSITROLE() ([32]byte, error) {
	return _LidoStaking.Contract.DEPOSITROLE(&_LidoStaking.CallOpts)
}

// DEPOSITROLE is a free data retrieval call binding the contract method 0x353efdcf.
//
// Solidity: function DEPOSIT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) DEPOSITROLE() ([32]byte, error) {
	return _LidoStaking.Contract.DEPOSITROLE(&_LidoStaking.CallOpts)
}

// DEPOSITSIZE is a free data retrieval call binding the contract method 0x36bf3325.
//
// Solidity: function DEPOSIT_SIZE() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) DEPOSITSIZE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "DEPOSIT_SIZE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DEPOSITSIZE is a free data retrieval call binding the contract method 0x36bf3325.
//
// Solidity: function DEPOSIT_SIZE() view returns(uint256)
func (_LidoStaking *LidoStakingSession) DEPOSITSIZE() (*big.Int, error) {
	return _LidoStaking.Contract.DEPOSITSIZE(&_LidoStaking.CallOpts)
}

// DEPOSITSIZE is a free data retrieval call binding the contract method 0x36bf3325.
//
// Solidity: function DEPOSIT_SIZE() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) DEPOSITSIZE() (*big.Int, error) {
	return _LidoStaking.Contract.DEPOSITSIZE(&_LidoStaking.CallOpts)
}

// MANAGEFEE is a free data retrieval call binding the contract method 0x9aaa2d15.
//
// Solidity: function MANAGE_FEE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) MANAGEFEE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "MANAGE_FEE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MANAGEFEE is a free data retrieval call binding the contract method 0x9aaa2d15.
//
// Solidity: function MANAGE_FEE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) MANAGEFEE() ([32]byte, error) {
	return _LidoStaking.Contract.MANAGEFEE(&_LidoStaking.CallOpts)
}

// MANAGEFEE is a free data retrieval call binding the contract method 0x9aaa2d15.
//
// Solidity: function MANAGE_FEE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) MANAGEFEE() ([32]byte, error) {
	return _LidoStaking.Contract.MANAGEFEE(&_LidoStaking.CallOpts)
}

// MANAGEPROTOCOLCONTRACTSROLE is a free data retrieval call binding the contract method 0x7f6fdac7.
//
// Solidity: function MANAGE_PROTOCOL_CONTRACTS_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) MANAGEPROTOCOLCONTRACTSROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "MANAGE_PROTOCOL_CONTRACTS_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MANAGEPROTOCOLCONTRACTSROLE is a free data retrieval call binding the contract method 0x7f6fdac7.
//
// Solidity: function MANAGE_PROTOCOL_CONTRACTS_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) MANAGEPROTOCOLCONTRACTSROLE() ([32]byte, error) {
	return _LidoStaking.Contract.MANAGEPROTOCOLCONTRACTSROLE(&_LidoStaking.CallOpts)
}

// MANAGEPROTOCOLCONTRACTSROLE is a free data retrieval call binding the contract method 0x7f6fdac7.
//
// Solidity: function MANAGE_PROTOCOL_CONTRACTS_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) MANAGEPROTOCOLCONTRACTSROLE() ([32]byte, error) {
	return _LidoStaking.Contract.MANAGEPROTOCOLCONTRACTSROLE(&_LidoStaking.CallOpts)
}

// MANAGEWITHDRAWALKEY is a free data retrieval call binding the contract method 0x435721da.
//
// Solidity: function MANAGE_WITHDRAWAL_KEY() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) MANAGEWITHDRAWALKEY(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "MANAGE_WITHDRAWAL_KEY")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MANAGEWITHDRAWALKEY is a free data retrieval call binding the contract method 0x435721da.
//
// Solidity: function MANAGE_WITHDRAWAL_KEY() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) MANAGEWITHDRAWALKEY() ([32]byte, error) {
	return _LidoStaking.Contract.MANAGEWITHDRAWALKEY(&_LidoStaking.CallOpts)
}

// MANAGEWITHDRAWALKEY is a free data retrieval call binding the contract method 0x435721da.
//
// Solidity: function MANAGE_WITHDRAWAL_KEY() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) MANAGEWITHDRAWALKEY() ([32]byte, error) {
	return _LidoStaking.Contract.MANAGEWITHDRAWALKEY(&_LidoStaking.CallOpts)
}

// PAUSEROLE is a free data retrieval call binding the contract method 0x389ed267.
//
// Solidity: function PAUSE_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) PAUSEROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "PAUSE_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSEROLE is a free data retrieval call binding the contract method 0x389ed267.
//
// Solidity: function PAUSE_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) PAUSEROLE() ([32]byte, error) {
	return _LidoStaking.Contract.PAUSEROLE(&_LidoStaking.CallOpts)
}

// PAUSEROLE is a free data retrieval call binding the contract method 0x389ed267.
//
// Solidity: function PAUSE_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) PAUSEROLE() ([32]byte, error) {
	return _LidoStaking.Contract.PAUSEROLE(&_LidoStaking.CallOpts)
}

// PUBKEYLENGTH is a free data retrieval call binding the contract method 0xa4d55d1d.
//
// Solidity: function PUBKEY_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) PUBKEYLENGTH(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "PUBKEY_LENGTH")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PUBKEYLENGTH is a free data retrieval call binding the contract method 0xa4d55d1d.
//
// Solidity: function PUBKEY_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingSession) PUBKEYLENGTH() (*big.Int, error) {
	return _LidoStaking.Contract.PUBKEYLENGTH(&_LidoStaking.CallOpts)
}

// PUBKEYLENGTH is a free data retrieval call binding the contract method 0xa4d55d1d.
//
// Solidity: function PUBKEY_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) PUBKEYLENGTH() (*big.Int, error) {
	return _LidoStaking.Contract.PUBKEYLENGTH(&_LidoStaking.CallOpts)
}

// RESUMEROLE is a free data retrieval call binding the contract method 0x2de03aa1.
//
// Solidity: function RESUME_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) RESUMEROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "RESUME_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// RESUMEROLE is a free data retrieval call binding the contract method 0x2de03aa1.
//
// Solidity: function RESUME_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) RESUMEROLE() ([32]byte, error) {
	return _LidoStaking.Contract.RESUMEROLE(&_LidoStaking.CallOpts)
}

// RESUMEROLE is a free data retrieval call binding the contract method 0x2de03aa1.
//
// Solidity: function RESUME_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) RESUMEROLE() ([32]byte, error) {
	return _LidoStaking.Contract.RESUMEROLE(&_LidoStaking.CallOpts)
}

// SETELREWARDSVAULTROLE is a free data retrieval call binding the contract method 0xa6426f5f.
//
// Solidity: function SET_EL_REWARDS_VAULT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) SETELREWARDSVAULTROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "SET_EL_REWARDS_VAULT_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SETELREWARDSVAULTROLE is a free data retrieval call binding the contract method 0xa6426f5f.
//
// Solidity: function SET_EL_REWARDS_VAULT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) SETELREWARDSVAULTROLE() ([32]byte, error) {
	return _LidoStaking.Contract.SETELREWARDSVAULTROLE(&_LidoStaking.CallOpts)
}

// SETELREWARDSVAULTROLE is a free data retrieval call binding the contract method 0xa6426f5f.
//
// Solidity: function SET_EL_REWARDS_VAULT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) SETELREWARDSVAULTROLE() ([32]byte, error) {
	return _LidoStaking.Contract.SETELREWARDSVAULTROLE(&_LidoStaking.CallOpts)
}

// SETELREWARDSWITHDRAWALLIMITROLE is a free data retrieval call binding the contract method 0x6bb98ad3.
//
// Solidity: function SET_EL_REWARDS_WITHDRAWAL_LIMIT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) SETELREWARDSWITHDRAWALLIMITROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "SET_EL_REWARDS_WITHDRAWAL_LIMIT_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SETELREWARDSWITHDRAWALLIMITROLE is a free data retrieval call binding the contract method 0x6bb98ad3.
//
// Solidity: function SET_EL_REWARDS_WITHDRAWAL_LIMIT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) SETELREWARDSWITHDRAWALLIMITROLE() ([32]byte, error) {
	return _LidoStaking.Contract.SETELREWARDSWITHDRAWALLIMITROLE(&_LidoStaking.CallOpts)
}

// SETELREWARDSWITHDRAWALLIMITROLE is a free data retrieval call binding the contract method 0x6bb98ad3.
//
// Solidity: function SET_EL_REWARDS_WITHDRAWAL_LIMIT_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) SETELREWARDSWITHDRAWALLIMITROLE() ([32]byte, error) {
	return _LidoStaking.Contract.SETELREWARDSWITHDRAWALLIMITROLE(&_LidoStaking.CallOpts)
}

// SIGNATURELENGTH is a free data retrieval call binding the contract method 0x540bc5ea.
//
// Solidity: function SIGNATURE_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) SIGNATURELENGTH(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "SIGNATURE_LENGTH")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SIGNATURELENGTH is a free data retrieval call binding the contract method 0x540bc5ea.
//
// Solidity: function SIGNATURE_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingSession) SIGNATURELENGTH() (*big.Int, error) {
	return _LidoStaking.Contract.SIGNATURELENGTH(&_LidoStaking.CallOpts)
}

// SIGNATURELENGTH is a free data retrieval call binding the contract method 0x540bc5ea.
//
// Solidity: function SIGNATURE_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) SIGNATURELENGTH() (*big.Int, error) {
	return _LidoStaking.Contract.SIGNATURELENGTH(&_LidoStaking.CallOpts)
}

// STAKINGCONTROLROLE is a free data retrieval call binding the contract method 0x136dd43c.
//
// Solidity: function STAKING_CONTROL_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) STAKINGCONTROLROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "STAKING_CONTROL_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// STAKINGCONTROLROLE is a free data retrieval call binding the contract method 0x136dd43c.
//
// Solidity: function STAKING_CONTROL_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) STAKINGCONTROLROLE() ([32]byte, error) {
	return _LidoStaking.Contract.STAKINGCONTROLROLE(&_LidoStaking.CallOpts)
}

// STAKINGCONTROLROLE is a free data retrieval call binding the contract method 0x136dd43c.
//
// Solidity: function STAKING_CONTROL_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) STAKINGCONTROLROLE() ([32]byte, error) {
	return _LidoStaking.Contract.STAKINGCONTROLROLE(&_LidoStaking.CallOpts)
}

// STAKINGPAUSEROLE is a free data retrieval call binding the contract method 0xeb85262f.
//
// Solidity: function STAKING_PAUSE_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) STAKINGPAUSEROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "STAKING_PAUSE_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// STAKINGPAUSEROLE is a free data retrieval call binding the contract method 0xeb85262f.
//
// Solidity: function STAKING_PAUSE_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) STAKINGPAUSEROLE() ([32]byte, error) {
	return _LidoStaking.Contract.STAKINGPAUSEROLE(&_LidoStaking.CallOpts)
}

// STAKINGPAUSEROLE is a free data retrieval call binding the contract method 0xeb85262f.
//
// Solidity: function STAKING_PAUSE_ROLE() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) STAKINGPAUSEROLE() ([32]byte, error) {
	return _LidoStaking.Contract.STAKINGPAUSEROLE(&_LidoStaking.CallOpts)
}

// WITHDRAWALCREDENTIALSLENGTH is a free data retrieval call binding the contract method 0xa30448c0.
//
// Solidity: function WITHDRAWAL_CREDENTIALS_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) WITHDRAWALCREDENTIALSLENGTH(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "WITHDRAWAL_CREDENTIALS_LENGTH")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WITHDRAWALCREDENTIALSLENGTH is a free data retrieval call binding the contract method 0xa30448c0.
//
// Solidity: function WITHDRAWAL_CREDENTIALS_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingSession) WITHDRAWALCREDENTIALSLENGTH() (*big.Int, error) {
	return _LidoStaking.Contract.WITHDRAWALCREDENTIALSLENGTH(&_LidoStaking.CallOpts)
}

// WITHDRAWALCREDENTIALSLENGTH is a free data retrieval call binding the contract method 0xa30448c0.
//
// Solidity: function WITHDRAWAL_CREDENTIALS_LENGTH() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) WITHDRAWALCREDENTIALSLENGTH() (*big.Int, error) {
	return _LidoStaking.Contract.WITHDRAWALCREDENTIALSLENGTH(&_LidoStaking.CallOpts)
}

// AllowRecoverability is a free data retrieval call binding the contract method 0x7e7db6e1.
//
// Solidity: function allowRecoverability(address token) view returns(bool)
func (_LidoStaking *LidoStakingCaller) AllowRecoverability(opts *bind.CallOpts, token common.Address) (bool, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "allowRecoverability", token)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AllowRecoverability is a free data retrieval call binding the contract method 0x7e7db6e1.
//
// Solidity: function allowRecoverability(address token) view returns(bool)
func (_LidoStaking *LidoStakingSession) AllowRecoverability(token common.Address) (bool, error) {
	return _LidoStaking.Contract.AllowRecoverability(&_LidoStaking.CallOpts, token)
}

// AllowRecoverability is a free data retrieval call binding the contract method 0x7e7db6e1.
//
// Solidity: function allowRecoverability(address token) view returns(bool)
func (_LidoStaking *LidoStakingCallerSession) AllowRecoverability(token common.Address) (bool, error) {
	return _LidoStaking.Contract.AllowRecoverability(&_LidoStaking.CallOpts, token)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_LidoStaking *LidoStakingCaller) Allowance(opts *bind.CallOpts, _owner common.Address, _spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "allowance", _owner, _spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_LidoStaking *LidoStakingSession) Allowance(_owner common.Address, _spender common.Address) (*big.Int, error) {
	return _LidoStaking.Contract.Allowance(&_LidoStaking.CallOpts, _owner, _spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address _owner, address _spender) view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) Allowance(_owner common.Address, _spender common.Address) (*big.Int, error) {
	return _LidoStaking.Contract.Allowance(&_LidoStaking.CallOpts, _owner, _spender)
}

// AppId is a free data retrieval call binding the contract method 0x80afdea8.
//
// Solidity: function appId() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) AppId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "appId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// AppId is a free data retrieval call binding the contract method 0x80afdea8.
//
// Solidity: function appId() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) AppId() ([32]byte, error) {
	return _LidoStaking.Contract.AppId(&_LidoStaking.CallOpts)
}

// AppId is a free data retrieval call binding the contract method 0x80afdea8.
//
// Solidity: function appId() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) AppId() ([32]byte, error) {
	return _LidoStaking.Contract.AppId(&_LidoStaking.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _account) view returns(uint256)
func (_LidoStaking *LidoStakingCaller) BalanceOf(opts *bind.CallOpts, _account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "balanceOf", _account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _account) view returns(uint256)
func (_LidoStaking *LidoStakingSession) BalanceOf(_account common.Address) (*big.Int, error) {
	return _LidoStaking.Contract.BalanceOf(&_LidoStaking.CallOpts, _account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address _account) view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) BalanceOf(_account common.Address) (*big.Int, error) {
	return _LidoStaking.Contract.BalanceOf(&_LidoStaking.CallOpts, _account)
}

// CanPerform is a free data retrieval call binding the contract method 0xa1658fad.
//
// Solidity: function canPerform(address _sender, bytes32 _role, uint256[] _params) view returns(bool)
func (_LidoStaking *LidoStakingCaller) CanPerform(opts *bind.CallOpts, _sender common.Address, _role [32]byte, _params []*big.Int) (bool, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "canPerform", _sender, _role, _params)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanPerform is a free data retrieval call binding the contract method 0xa1658fad.
//
// Solidity: function canPerform(address _sender, bytes32 _role, uint256[] _params) view returns(bool)
func (_LidoStaking *LidoStakingSession) CanPerform(_sender common.Address, _role [32]byte, _params []*big.Int) (bool, error) {
	return _LidoStaking.Contract.CanPerform(&_LidoStaking.CallOpts, _sender, _role, _params)
}

// CanPerform is a free data retrieval call binding the contract method 0xa1658fad.
//
// Solidity: function canPerform(address _sender, bytes32 _role, uint256[] _params) view returns(bool)
func (_LidoStaking *LidoStakingCallerSession) CanPerform(_sender common.Address, _role [32]byte, _params []*big.Int) (bool, error) {
	return _LidoStaking.Contract.CanPerform(&_LidoStaking.CallOpts, _sender, _role, _params)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_LidoStaking *LidoStakingCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_LidoStaking *LidoStakingSession) Decimals() (uint8, error) {
	return _LidoStaking.Contract.Decimals(&_LidoStaking.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() pure returns(uint8)
func (_LidoStaking *LidoStakingCallerSession) Decimals() (uint8, error) {
	return _LidoStaking.Contract.Decimals(&_LidoStaking.CallOpts)
}

// GetBeaconStat is a free data retrieval call binding the contract method 0xae2e3538.
//
// Solidity: function getBeaconStat() view returns(uint256 depositedValidators, uint256 beaconValidators, uint256 beaconBalance)
func (_LidoStaking *LidoStakingCaller) GetBeaconStat(opts *bind.CallOpts) (struct {
	DepositedValidators *big.Int
	BeaconValidators    *big.Int
	BeaconBalance       *big.Int
}, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getBeaconStat")

	outstruct := new(struct {
		DepositedValidators *big.Int
		BeaconValidators    *big.Int
		BeaconBalance       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.DepositedValidators = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.BeaconValidators = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.BeaconBalance = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetBeaconStat is a free data retrieval call binding the contract method 0xae2e3538.
//
// Solidity: function getBeaconStat() view returns(uint256 depositedValidators, uint256 beaconValidators, uint256 beaconBalance)
func (_LidoStaking *LidoStakingSession) GetBeaconStat() (struct {
	DepositedValidators *big.Int
	BeaconValidators    *big.Int
	BeaconBalance       *big.Int
}, error) {
	return _LidoStaking.Contract.GetBeaconStat(&_LidoStaking.CallOpts)
}

// GetBeaconStat is a free data retrieval call binding the contract method 0xae2e3538.
//
// Solidity: function getBeaconStat() view returns(uint256 depositedValidators, uint256 beaconValidators, uint256 beaconBalance)
func (_LidoStaking *LidoStakingCallerSession) GetBeaconStat() (struct {
	DepositedValidators *big.Int
	BeaconValidators    *big.Int
	BeaconBalance       *big.Int
}, error) {
	return _LidoStaking.Contract.GetBeaconStat(&_LidoStaking.CallOpts)
}

// GetBufferedEther is a free data retrieval call binding the contract method 0x47b714e0.
//
// Solidity: function getBufferedEther() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetBufferedEther(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getBufferedEther")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBufferedEther is a free data retrieval call binding the contract method 0x47b714e0.
//
// Solidity: function getBufferedEther() view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetBufferedEther() (*big.Int, error) {
	return _LidoStaking.Contract.GetBufferedEther(&_LidoStaking.CallOpts)
}

// GetBufferedEther is a free data retrieval call binding the contract method 0x47b714e0.
//
// Solidity: function getBufferedEther() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetBufferedEther() (*big.Int, error) {
	return _LidoStaking.Contract.GetBufferedEther(&_LidoStaking.CallOpts)
}

// GetCurrentStakeLimit is a free data retrieval call binding the contract method 0x609c4c6c.
//
// Solidity: function getCurrentStakeLimit() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetCurrentStakeLimit(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getCurrentStakeLimit")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCurrentStakeLimit is a free data retrieval call binding the contract method 0x609c4c6c.
//
// Solidity: function getCurrentStakeLimit() view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetCurrentStakeLimit() (*big.Int, error) {
	return _LidoStaking.Contract.GetCurrentStakeLimit(&_LidoStaking.CallOpts)
}

// GetCurrentStakeLimit is a free data retrieval call binding the contract method 0x609c4c6c.
//
// Solidity: function getCurrentStakeLimit() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetCurrentStakeLimit() (*big.Int, error) {
	return _LidoStaking.Contract.GetCurrentStakeLimit(&_LidoStaking.CallOpts)
}

// GetDepositContract is a free data retrieval call binding the contract method 0xab94276a.
//
// Solidity: function getDepositContract() view returns(address)
func (_LidoStaking *LidoStakingCaller) GetDepositContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getDepositContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetDepositContract is a free data retrieval call binding the contract method 0xab94276a.
//
// Solidity: function getDepositContract() view returns(address)
func (_LidoStaking *LidoStakingSession) GetDepositContract() (common.Address, error) {
	return _LidoStaking.Contract.GetDepositContract(&_LidoStaking.CallOpts)
}

// GetDepositContract is a free data retrieval call binding the contract method 0xab94276a.
//
// Solidity: function getDepositContract() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetDepositContract() (common.Address, error) {
	return _LidoStaking.Contract.GetDepositContract(&_LidoStaking.CallOpts)
}

// GetELRewardsVault is a free data retrieval call binding the contract method 0x706aa30d.
//
// Solidity: function getELRewardsVault() view returns(address)
func (_LidoStaking *LidoStakingCaller) GetELRewardsVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getELRewardsVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetELRewardsVault is a free data retrieval call binding the contract method 0x706aa30d.
//
// Solidity: function getELRewardsVault() view returns(address)
func (_LidoStaking *LidoStakingSession) GetELRewardsVault() (common.Address, error) {
	return _LidoStaking.Contract.GetELRewardsVault(&_LidoStaking.CallOpts)
}

// GetELRewardsVault is a free data retrieval call binding the contract method 0x706aa30d.
//
// Solidity: function getELRewardsVault() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetELRewardsVault() (common.Address, error) {
	return _LidoStaking.Contract.GetELRewardsVault(&_LidoStaking.CallOpts)
}

// GetELRewardsWithdrawalLimit is a free data retrieval call binding the contract method 0x52b3af93.
//
// Solidity: function getELRewardsWithdrawalLimit() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetELRewardsWithdrawalLimit(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getELRewardsWithdrawalLimit")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetELRewardsWithdrawalLimit is a free data retrieval call binding the contract method 0x52b3af93.
//
// Solidity: function getELRewardsWithdrawalLimit() view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetELRewardsWithdrawalLimit() (*big.Int, error) {
	return _LidoStaking.Contract.GetELRewardsWithdrawalLimit(&_LidoStaking.CallOpts)
}

// GetELRewardsWithdrawalLimit is a free data retrieval call binding the contract method 0x52b3af93.
//
// Solidity: function getELRewardsWithdrawalLimit() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetELRewardsWithdrawalLimit() (*big.Int, error) {
	return _LidoStaking.Contract.GetELRewardsWithdrawalLimit(&_LidoStaking.CallOpts)
}

// GetEVMScriptExecutor is a free data retrieval call binding the contract method 0x2914b9bd.
//
// Solidity: function getEVMScriptExecutor(bytes _script) view returns(address)
func (_LidoStaking *LidoStakingCaller) GetEVMScriptExecutor(opts *bind.CallOpts, _script []byte) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getEVMScriptExecutor", _script)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetEVMScriptExecutor is a free data retrieval call binding the contract method 0x2914b9bd.
//
// Solidity: function getEVMScriptExecutor(bytes _script) view returns(address)
func (_LidoStaking *LidoStakingSession) GetEVMScriptExecutor(_script []byte) (common.Address, error) {
	return _LidoStaking.Contract.GetEVMScriptExecutor(&_LidoStaking.CallOpts, _script)
}

// GetEVMScriptExecutor is a free data retrieval call binding the contract method 0x2914b9bd.
//
// Solidity: function getEVMScriptExecutor(bytes _script) view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetEVMScriptExecutor(_script []byte) (common.Address, error) {
	return _LidoStaking.Contract.GetEVMScriptExecutor(&_LidoStaking.CallOpts, _script)
}

// GetEVMScriptRegistry is a free data retrieval call binding the contract method 0xa479e508.
//
// Solidity: function getEVMScriptRegistry() view returns(address)
func (_LidoStaking *LidoStakingCaller) GetEVMScriptRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getEVMScriptRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetEVMScriptRegistry is a free data retrieval call binding the contract method 0xa479e508.
//
// Solidity: function getEVMScriptRegistry() view returns(address)
func (_LidoStaking *LidoStakingSession) GetEVMScriptRegistry() (common.Address, error) {
	return _LidoStaking.Contract.GetEVMScriptRegistry(&_LidoStaking.CallOpts)
}

// GetEVMScriptRegistry is a free data retrieval call binding the contract method 0xa479e508.
//
// Solidity: function getEVMScriptRegistry() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetEVMScriptRegistry() (common.Address, error) {
	return _LidoStaking.Contract.GetEVMScriptRegistry(&_LidoStaking.CallOpts)
}

// GetFee is a free data retrieval call binding the contract method 0xced72f87.
//
// Solidity: function getFee() view returns(uint16 feeBasisPoints)
func (_LidoStaking *LidoStakingCaller) GetFee(opts *bind.CallOpts) (uint16, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getFee")

	if err != nil {
		return *new(uint16), err
	}

	out0 := *abi.ConvertType(out[0], new(uint16)).(*uint16)

	return out0, err

}

// GetFee is a free data retrieval call binding the contract method 0xced72f87.
//
// Solidity: function getFee() view returns(uint16 feeBasisPoints)
func (_LidoStaking *LidoStakingSession) GetFee() (uint16, error) {
	return _LidoStaking.Contract.GetFee(&_LidoStaking.CallOpts)
}

// GetFee is a free data retrieval call binding the contract method 0xced72f87.
//
// Solidity: function getFee() view returns(uint16 feeBasisPoints)
func (_LidoStaking *LidoStakingCallerSession) GetFee() (uint16, error) {
	return _LidoStaking.Contract.GetFee(&_LidoStaking.CallOpts)
}

// GetFeeDistribution is a free data retrieval call binding the contract method 0x752f77f1.
//
// Solidity: function getFeeDistribution() view returns(uint16 treasuryFeeBasisPoints, uint16 insuranceFeeBasisPoints, uint16 operatorsFeeBasisPoints)
func (_LidoStaking *LidoStakingCaller) GetFeeDistribution(opts *bind.CallOpts) (struct {
	TreasuryFeeBasisPoints  uint16
	InsuranceFeeBasisPoints uint16
	OperatorsFeeBasisPoints uint16
}, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getFeeDistribution")

	outstruct := new(struct {
		TreasuryFeeBasisPoints  uint16
		InsuranceFeeBasisPoints uint16
		OperatorsFeeBasisPoints uint16
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TreasuryFeeBasisPoints = *abi.ConvertType(out[0], new(uint16)).(*uint16)
	outstruct.InsuranceFeeBasisPoints = *abi.ConvertType(out[1], new(uint16)).(*uint16)
	outstruct.OperatorsFeeBasisPoints = *abi.ConvertType(out[2], new(uint16)).(*uint16)

	return *outstruct, err

}

// GetFeeDistribution is a free data retrieval call binding the contract method 0x752f77f1.
//
// Solidity: function getFeeDistribution() view returns(uint16 treasuryFeeBasisPoints, uint16 insuranceFeeBasisPoints, uint16 operatorsFeeBasisPoints)
func (_LidoStaking *LidoStakingSession) GetFeeDistribution() (struct {
	TreasuryFeeBasisPoints  uint16
	InsuranceFeeBasisPoints uint16
	OperatorsFeeBasisPoints uint16
}, error) {
	return _LidoStaking.Contract.GetFeeDistribution(&_LidoStaking.CallOpts)
}

// GetFeeDistribution is a free data retrieval call binding the contract method 0x752f77f1.
//
// Solidity: function getFeeDistribution() view returns(uint16 treasuryFeeBasisPoints, uint16 insuranceFeeBasisPoints, uint16 operatorsFeeBasisPoints)
func (_LidoStaking *LidoStakingCallerSession) GetFeeDistribution() (struct {
	TreasuryFeeBasisPoints  uint16
	InsuranceFeeBasisPoints uint16
	OperatorsFeeBasisPoints uint16
}, error) {
	return _LidoStaking.Contract.GetFeeDistribution(&_LidoStaking.CallOpts)
}

// GetInitializationBlock is a free data retrieval call binding the contract method 0x8b3dd749.
//
// Solidity: function getInitializationBlock() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetInitializationBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getInitializationBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetInitializationBlock is a free data retrieval call binding the contract method 0x8b3dd749.
//
// Solidity: function getInitializationBlock() view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetInitializationBlock() (*big.Int, error) {
	return _LidoStaking.Contract.GetInitializationBlock(&_LidoStaking.CallOpts)
}

// GetInitializationBlock is a free data retrieval call binding the contract method 0x8b3dd749.
//
// Solidity: function getInitializationBlock() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetInitializationBlock() (*big.Int, error) {
	return _LidoStaking.Contract.GetInitializationBlock(&_LidoStaking.CallOpts)
}

// GetInsuranceFund is a free data retrieval call binding the contract method 0x158626f7.
//
// Solidity: function getInsuranceFund() view returns(address)
func (_LidoStaking *LidoStakingCaller) GetInsuranceFund(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getInsuranceFund")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetInsuranceFund is a free data retrieval call binding the contract method 0x158626f7.
//
// Solidity: function getInsuranceFund() view returns(address)
func (_LidoStaking *LidoStakingSession) GetInsuranceFund() (common.Address, error) {
	return _LidoStaking.Contract.GetInsuranceFund(&_LidoStaking.CallOpts)
}

// GetInsuranceFund is a free data retrieval call binding the contract method 0x158626f7.
//
// Solidity: function getInsuranceFund() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetInsuranceFund() (common.Address, error) {
	return _LidoStaking.Contract.GetInsuranceFund(&_LidoStaking.CallOpts)
}

// GetOperators is a free data retrieval call binding the contract method 0x27a099d8.
//
// Solidity: function getOperators() view returns(address)
func (_LidoStaking *LidoStakingCaller) GetOperators(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getOperators")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOperators is a free data retrieval call binding the contract method 0x27a099d8.
//
// Solidity: function getOperators() view returns(address)
func (_LidoStaking *LidoStakingSession) GetOperators() (common.Address, error) {
	return _LidoStaking.Contract.GetOperators(&_LidoStaking.CallOpts)
}

// GetOperators is a free data retrieval call binding the contract method 0x27a099d8.
//
// Solidity: function getOperators() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetOperators() (common.Address, error) {
	return _LidoStaking.Contract.GetOperators(&_LidoStaking.CallOpts)
}

// GetOracle is a free data retrieval call binding the contract method 0x833b1fce.
//
// Solidity: function getOracle() view returns(address)
func (_LidoStaking *LidoStakingCaller) GetOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetOracle is a free data retrieval call binding the contract method 0x833b1fce.
//
// Solidity: function getOracle() view returns(address)
func (_LidoStaking *LidoStakingSession) GetOracle() (common.Address, error) {
	return _LidoStaking.Contract.GetOracle(&_LidoStaking.CallOpts)
}

// GetOracle is a free data retrieval call binding the contract method 0x833b1fce.
//
// Solidity: function getOracle() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetOracle() (common.Address, error) {
	return _LidoStaking.Contract.GetOracle(&_LidoStaking.CallOpts)
}

// GetPooledEthByShares is a free data retrieval call binding the contract method 0x7a28fb88.
//
// Solidity: function getPooledEthByShares(uint256 _sharesAmount) view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetPooledEthByShares(opts *bind.CallOpts, _sharesAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getPooledEthByShares", _sharesAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPooledEthByShares is a free data retrieval call binding the contract method 0x7a28fb88.
//
// Solidity: function getPooledEthByShares(uint256 _sharesAmount) view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetPooledEthByShares(_sharesAmount *big.Int) (*big.Int, error) {
	return _LidoStaking.Contract.GetPooledEthByShares(&_LidoStaking.CallOpts, _sharesAmount)
}

// GetPooledEthByShares is a free data retrieval call binding the contract method 0x7a28fb88.
//
// Solidity: function getPooledEthByShares(uint256 _sharesAmount) view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetPooledEthByShares(_sharesAmount *big.Int) (*big.Int, error) {
	return _LidoStaking.Contract.GetPooledEthByShares(&_LidoStaking.CallOpts, _sharesAmount)
}

// GetRecoveryVault is a free data retrieval call binding the contract method 0x32f0a3b5.
//
// Solidity: function getRecoveryVault() view returns(address)
func (_LidoStaking *LidoStakingCaller) GetRecoveryVault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getRecoveryVault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetRecoveryVault is a free data retrieval call binding the contract method 0x32f0a3b5.
//
// Solidity: function getRecoveryVault() view returns(address)
func (_LidoStaking *LidoStakingSession) GetRecoveryVault() (common.Address, error) {
	return _LidoStaking.Contract.GetRecoveryVault(&_LidoStaking.CallOpts)
}

// GetRecoveryVault is a free data retrieval call binding the contract method 0x32f0a3b5.
//
// Solidity: function getRecoveryVault() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetRecoveryVault() (common.Address, error) {
	return _LidoStaking.Contract.GetRecoveryVault(&_LidoStaking.CallOpts)
}

// GetSharesByPooledEth is a free data retrieval call binding the contract method 0x19208451.
//
// Solidity: function getSharesByPooledEth(uint256 _ethAmount) view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetSharesByPooledEth(opts *bind.CallOpts, _ethAmount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getSharesByPooledEth", _ethAmount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetSharesByPooledEth is a free data retrieval call binding the contract method 0x19208451.
//
// Solidity: function getSharesByPooledEth(uint256 _ethAmount) view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetSharesByPooledEth(_ethAmount *big.Int) (*big.Int, error) {
	return _LidoStaking.Contract.GetSharesByPooledEth(&_LidoStaking.CallOpts, _ethAmount)
}

// GetSharesByPooledEth is a free data retrieval call binding the contract method 0x19208451.
//
// Solidity: function getSharesByPooledEth(uint256 _ethAmount) view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetSharesByPooledEth(_ethAmount *big.Int) (*big.Int, error) {
	return _LidoStaking.Contract.GetSharesByPooledEth(&_LidoStaking.CallOpts, _ethAmount)
}

// GetStakeLimitFullInfo is a free data retrieval call binding the contract method 0x665b4b0b.
//
// Solidity: function getStakeLimitFullInfo() view returns(bool isStakingPaused, bool isStakingLimitSet, uint256 currentStakeLimit, uint256 maxStakeLimit, uint256 maxStakeLimitGrowthBlocks, uint256 prevStakeLimit, uint256 prevStakeBlockNumber)
func (_LidoStaking *LidoStakingCaller) GetStakeLimitFullInfo(opts *bind.CallOpts) (struct {
	IsStakingPaused           bool
	IsStakingLimitSet         bool
	CurrentStakeLimit         *big.Int
	MaxStakeLimit             *big.Int
	MaxStakeLimitGrowthBlocks *big.Int
	PrevStakeLimit            *big.Int
	PrevStakeBlockNumber      *big.Int
}, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getStakeLimitFullInfo")

	outstruct := new(struct {
		IsStakingPaused           bool
		IsStakingLimitSet         bool
		CurrentStakeLimit         *big.Int
		MaxStakeLimit             *big.Int
		MaxStakeLimitGrowthBlocks *big.Int
		PrevStakeLimit            *big.Int
		PrevStakeBlockNumber      *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.IsStakingPaused = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.IsStakingLimitSet = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.CurrentStakeLimit = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.MaxStakeLimit = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.MaxStakeLimitGrowthBlocks = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.PrevStakeLimit = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.PrevStakeBlockNumber = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetStakeLimitFullInfo is a free data retrieval call binding the contract method 0x665b4b0b.
//
// Solidity: function getStakeLimitFullInfo() view returns(bool isStakingPaused, bool isStakingLimitSet, uint256 currentStakeLimit, uint256 maxStakeLimit, uint256 maxStakeLimitGrowthBlocks, uint256 prevStakeLimit, uint256 prevStakeBlockNumber)
func (_LidoStaking *LidoStakingSession) GetStakeLimitFullInfo() (struct {
	IsStakingPaused           bool
	IsStakingLimitSet         bool
	CurrentStakeLimit         *big.Int
	MaxStakeLimit             *big.Int
	MaxStakeLimitGrowthBlocks *big.Int
	PrevStakeLimit            *big.Int
	PrevStakeBlockNumber      *big.Int
}, error) {
	return _LidoStaking.Contract.GetStakeLimitFullInfo(&_LidoStaking.CallOpts)
}

// GetStakeLimitFullInfo is a free data retrieval call binding the contract method 0x665b4b0b.
//
// Solidity: function getStakeLimitFullInfo() view returns(bool isStakingPaused, bool isStakingLimitSet, uint256 currentStakeLimit, uint256 maxStakeLimit, uint256 maxStakeLimitGrowthBlocks, uint256 prevStakeLimit, uint256 prevStakeBlockNumber)
func (_LidoStaking *LidoStakingCallerSession) GetStakeLimitFullInfo() (struct {
	IsStakingPaused           bool
	IsStakingLimitSet         bool
	CurrentStakeLimit         *big.Int
	MaxStakeLimit             *big.Int
	MaxStakeLimitGrowthBlocks *big.Int
	PrevStakeLimit            *big.Int
	PrevStakeBlockNumber      *big.Int
}, error) {
	return _LidoStaking.Contract.GetStakeLimitFullInfo(&_LidoStaking.CallOpts)
}

// GetTotalELRewardsCollected is a free data retrieval call binding the contract method 0xfa64ebac.
//
// Solidity: function getTotalELRewardsCollected() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetTotalELRewardsCollected(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getTotalELRewardsCollected")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalELRewardsCollected is a free data retrieval call binding the contract method 0xfa64ebac.
//
// Solidity: function getTotalELRewardsCollected() view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetTotalELRewardsCollected() (*big.Int, error) {
	return _LidoStaking.Contract.GetTotalELRewardsCollected(&_LidoStaking.CallOpts)
}

// GetTotalELRewardsCollected is a free data retrieval call binding the contract method 0xfa64ebac.
//
// Solidity: function getTotalELRewardsCollected() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetTotalELRewardsCollected() (*big.Int, error) {
	return _LidoStaking.Contract.GetTotalELRewardsCollected(&_LidoStaking.CallOpts)
}

// GetTotalPooledEther is a free data retrieval call binding the contract method 0x37cfdaca.
//
// Solidity: function getTotalPooledEther() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetTotalPooledEther(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getTotalPooledEther")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalPooledEther is a free data retrieval call binding the contract method 0x37cfdaca.
//
// Solidity: function getTotalPooledEther() view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetTotalPooledEther() (*big.Int, error) {
	return _LidoStaking.Contract.GetTotalPooledEther(&_LidoStaking.CallOpts)
}

// GetTotalPooledEther is a free data retrieval call binding the contract method 0x37cfdaca.
//
// Solidity: function getTotalPooledEther() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetTotalPooledEther() (*big.Int, error) {
	return _LidoStaking.Contract.GetTotalPooledEther(&_LidoStaking.CallOpts)
}

// GetTotalShares is a free data retrieval call binding the contract method 0xd5002f2e.
//
// Solidity: function getTotalShares() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) GetTotalShares(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getTotalShares")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalShares is a free data retrieval call binding the contract method 0xd5002f2e.
//
// Solidity: function getTotalShares() view returns(uint256)
func (_LidoStaking *LidoStakingSession) GetTotalShares() (*big.Int, error) {
	return _LidoStaking.Contract.GetTotalShares(&_LidoStaking.CallOpts)
}

// GetTotalShares is a free data retrieval call binding the contract method 0xd5002f2e.
//
// Solidity: function getTotalShares() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) GetTotalShares() (*big.Int, error) {
	return _LidoStaking.Contract.GetTotalShares(&_LidoStaking.CallOpts)
}

// GetTreasury is a free data retrieval call binding the contract method 0x3b19e84a.
//
// Solidity: function getTreasury() view returns(address)
func (_LidoStaking *LidoStakingCaller) GetTreasury(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getTreasury")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetTreasury is a free data retrieval call binding the contract method 0x3b19e84a.
//
// Solidity: function getTreasury() view returns(address)
func (_LidoStaking *LidoStakingSession) GetTreasury() (common.Address, error) {
	return _LidoStaking.Contract.GetTreasury(&_LidoStaking.CallOpts)
}

// GetTreasury is a free data retrieval call binding the contract method 0x3b19e84a.
//
// Solidity: function getTreasury() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) GetTreasury() (common.Address, error) {
	return _LidoStaking.Contract.GetTreasury(&_LidoStaking.CallOpts)
}

// GetWithdrawalCredentials is a free data retrieval call binding the contract method 0x56396715.
//
// Solidity: function getWithdrawalCredentials() view returns(bytes32)
func (_LidoStaking *LidoStakingCaller) GetWithdrawalCredentials(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "getWithdrawalCredentials")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetWithdrawalCredentials is a free data retrieval call binding the contract method 0x56396715.
//
// Solidity: function getWithdrawalCredentials() view returns(bytes32)
func (_LidoStaking *LidoStakingSession) GetWithdrawalCredentials() ([32]byte, error) {
	return _LidoStaking.Contract.GetWithdrawalCredentials(&_LidoStaking.CallOpts)
}

// GetWithdrawalCredentials is a free data retrieval call binding the contract method 0x56396715.
//
// Solidity: function getWithdrawalCredentials() view returns(bytes32)
func (_LidoStaking *LidoStakingCallerSession) GetWithdrawalCredentials() ([32]byte, error) {
	return _LidoStaking.Contract.GetWithdrawalCredentials(&_LidoStaking.CallOpts)
}

// HasInitialized is a free data retrieval call binding the contract method 0x0803fac0.
//
// Solidity: function hasInitialized() view returns(bool)
func (_LidoStaking *LidoStakingCaller) HasInitialized(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "hasInitialized")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasInitialized is a free data retrieval call binding the contract method 0x0803fac0.
//
// Solidity: function hasInitialized() view returns(bool)
func (_LidoStaking *LidoStakingSession) HasInitialized() (bool, error) {
	return _LidoStaking.Contract.HasInitialized(&_LidoStaking.CallOpts)
}

// HasInitialized is a free data retrieval call binding the contract method 0x0803fac0.
//
// Solidity: function hasInitialized() view returns(bool)
func (_LidoStaking *LidoStakingCallerSession) HasInitialized() (bool, error) {
	return _LidoStaking.Contract.HasInitialized(&_LidoStaking.CallOpts)
}

// IsPetrified is a free data retrieval call binding the contract method 0xde4796ed.
//
// Solidity: function isPetrified() view returns(bool)
func (_LidoStaking *LidoStakingCaller) IsPetrified(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "isPetrified")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPetrified is a free data retrieval call binding the contract method 0xde4796ed.
//
// Solidity: function isPetrified() view returns(bool)
func (_LidoStaking *LidoStakingSession) IsPetrified() (bool, error) {
	return _LidoStaking.Contract.IsPetrified(&_LidoStaking.CallOpts)
}

// IsPetrified is a free data retrieval call binding the contract method 0xde4796ed.
//
// Solidity: function isPetrified() view returns(bool)
func (_LidoStaking *LidoStakingCallerSession) IsPetrified() (bool, error) {
	return _LidoStaking.Contract.IsPetrified(&_LidoStaking.CallOpts)
}

// IsStakingPaused is a free data retrieval call binding the contract method 0x1ea7ca89.
//
// Solidity: function isStakingPaused() view returns(bool)
func (_LidoStaking *LidoStakingCaller) IsStakingPaused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "isStakingPaused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsStakingPaused is a free data retrieval call binding the contract method 0x1ea7ca89.
//
// Solidity: function isStakingPaused() view returns(bool)
func (_LidoStaking *LidoStakingSession) IsStakingPaused() (bool, error) {
	return _LidoStaking.Contract.IsStakingPaused(&_LidoStaking.CallOpts)
}

// IsStakingPaused is a free data retrieval call binding the contract method 0x1ea7ca89.
//
// Solidity: function isStakingPaused() view returns(bool)
func (_LidoStaking *LidoStakingCallerSession) IsStakingPaused() (bool, error) {
	return _LidoStaking.Contract.IsStakingPaused(&_LidoStaking.CallOpts)
}

// IsStopped is a free data retrieval call binding the contract method 0x3f683b6a.
//
// Solidity: function isStopped() view returns(bool)
func (_LidoStaking *LidoStakingCaller) IsStopped(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "isStopped")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsStopped is a free data retrieval call binding the contract method 0x3f683b6a.
//
// Solidity: function isStopped() view returns(bool)
func (_LidoStaking *LidoStakingSession) IsStopped() (bool, error) {
	return _LidoStaking.Contract.IsStopped(&_LidoStaking.CallOpts)
}

// IsStopped is a free data retrieval call binding the contract method 0x3f683b6a.
//
// Solidity: function isStopped() view returns(bool)
func (_LidoStaking *LidoStakingCallerSession) IsStopped() (bool, error) {
	return _LidoStaking.Contract.IsStopped(&_LidoStaking.CallOpts)
}

// Kernel is a free data retrieval call binding the contract method 0xd4aae0c4.
//
// Solidity: function kernel() view returns(address)
func (_LidoStaking *LidoStakingCaller) Kernel(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "kernel")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Kernel is a free data retrieval call binding the contract method 0xd4aae0c4.
//
// Solidity: function kernel() view returns(address)
func (_LidoStaking *LidoStakingSession) Kernel() (common.Address, error) {
	return _LidoStaking.Contract.Kernel(&_LidoStaking.CallOpts)
}

// Kernel is a free data retrieval call binding the contract method 0xd4aae0c4.
//
// Solidity: function kernel() view returns(address)
func (_LidoStaking *LidoStakingCallerSession) Kernel() (common.Address, error) {
	return _LidoStaking.Contract.Kernel(&_LidoStaking.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_LidoStaking *LidoStakingCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_LidoStaking *LidoStakingSession) Name() (string, error) {
	return _LidoStaking.Contract.Name(&_LidoStaking.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() pure returns(string)
func (_LidoStaking *LidoStakingCallerSession) Name() (string, error) {
	return _LidoStaking.Contract.Name(&_LidoStaking.CallOpts)
}

// SharesOf is a free data retrieval call binding the contract method 0xf5eb42dc.
//
// Solidity: function sharesOf(address _account) view returns(uint256)
func (_LidoStaking *LidoStakingCaller) SharesOf(opts *bind.CallOpts, _account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "sharesOf", _account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SharesOf is a free data retrieval call binding the contract method 0xf5eb42dc.
//
// Solidity: function sharesOf(address _account) view returns(uint256)
func (_LidoStaking *LidoStakingSession) SharesOf(_account common.Address) (*big.Int, error) {
	return _LidoStaking.Contract.SharesOf(&_LidoStaking.CallOpts, _account)
}

// SharesOf is a free data retrieval call binding the contract method 0xf5eb42dc.
//
// Solidity: function sharesOf(address _account) view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) SharesOf(_account common.Address) (*big.Int, error) {
	return _LidoStaking.Contract.SharesOf(&_LidoStaking.CallOpts, _account)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_LidoStaking *LidoStakingCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_LidoStaking *LidoStakingSession) Symbol() (string, error) {
	return _LidoStaking.Contract.Symbol(&_LidoStaking.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_LidoStaking *LidoStakingCallerSession) Symbol() (string, error) {
	return _LidoStaking.Contract.Symbol(&_LidoStaking.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LidoStaking *LidoStakingCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoStaking.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LidoStaking *LidoStakingSession) TotalSupply() (*big.Int, error) {
	return _LidoStaking.Contract.TotalSupply(&_LidoStaking.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LidoStaking *LidoStakingCallerSession) TotalSupply() (*big.Int, error) {
	return _LidoStaking.Contract.TotalSupply(&_LidoStaking.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingTransactor) Approve(opts *bind.TransactOpts, _spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "approve", _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.Approve(&_LidoStaking.TransactOpts, _spender, _amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address _spender, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingTransactorSession) Approve(_spender common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.Approve(&_LidoStaking.TransactOpts, _spender, _amount)
}

// BurnShares is a paid mutator transaction binding the contract method 0xee7a7c04.
//
// Solidity: function burnShares(address _account, uint256 _sharesAmount) returns(uint256 newTotalShares)
func (_LidoStaking *LidoStakingTransactor) BurnShares(opts *bind.TransactOpts, _account common.Address, _sharesAmount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "burnShares", _account, _sharesAmount)
}

// BurnShares is a paid mutator transaction binding the contract method 0xee7a7c04.
//
// Solidity: function burnShares(address _account, uint256 _sharesAmount) returns(uint256 newTotalShares)
func (_LidoStaking *LidoStakingSession) BurnShares(_account common.Address, _sharesAmount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.BurnShares(&_LidoStaking.TransactOpts, _account, _sharesAmount)
}

// BurnShares is a paid mutator transaction binding the contract method 0xee7a7c04.
//
// Solidity: function burnShares(address _account, uint256 _sharesAmount) returns(uint256 newTotalShares)
func (_LidoStaking *LidoStakingTransactorSession) BurnShares(_account common.Address, _sharesAmount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.BurnShares(&_LidoStaking.TransactOpts, _account, _sharesAmount)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_LidoStaking *LidoStakingTransactor) DecreaseAllowance(opts *bind.TransactOpts, _spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "decreaseAllowance", _spender, _subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_LidoStaking *LidoStakingSession) DecreaseAllowance(_spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.DecreaseAllowance(&_LidoStaking.TransactOpts, _spender, _subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address _spender, uint256 _subtractedValue) returns(bool)
func (_LidoStaking *LidoStakingTransactorSession) DecreaseAllowance(_spender common.Address, _subtractedValue *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.DecreaseAllowance(&_LidoStaking.TransactOpts, _spender, _subtractedValue)
}

// DepositBufferedEther is a paid mutator transaction binding the contract method 0x90adc83b.
//
// Solidity: function depositBufferedEther(uint256 _maxDeposits) returns()
func (_LidoStaking *LidoStakingTransactor) DepositBufferedEther(opts *bind.TransactOpts, _maxDeposits *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "depositBufferedEther", _maxDeposits)
}

// DepositBufferedEther is a paid mutator transaction binding the contract method 0x90adc83b.
//
// Solidity: function depositBufferedEther(uint256 _maxDeposits) returns()
func (_LidoStaking *LidoStakingSession) DepositBufferedEther(_maxDeposits *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.DepositBufferedEther(&_LidoStaking.TransactOpts, _maxDeposits)
}

// DepositBufferedEther is a paid mutator transaction binding the contract method 0x90adc83b.
//
// Solidity: function depositBufferedEther(uint256 _maxDeposits) returns()
func (_LidoStaking *LidoStakingTransactorSession) DepositBufferedEther(_maxDeposits *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.DepositBufferedEther(&_LidoStaking.TransactOpts, _maxDeposits)
}

// DepositBufferedEther0 is a paid mutator transaction binding the contract method 0xecc1dcfb.
//
// Solidity: function depositBufferedEther() returns()
func (_LidoStaking *LidoStakingTransactor) DepositBufferedEther0(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "depositBufferedEther0")
}

// DepositBufferedEther0 is a paid mutator transaction binding the contract method 0xecc1dcfb.
//
// Solidity: function depositBufferedEther() returns()
func (_LidoStaking *LidoStakingSession) DepositBufferedEther0() (*types.Transaction, error) {
	return _LidoStaking.Contract.DepositBufferedEther0(&_LidoStaking.TransactOpts)
}

// DepositBufferedEther0 is a paid mutator transaction binding the contract method 0xecc1dcfb.
//
// Solidity: function depositBufferedEther() returns()
func (_LidoStaking *LidoStakingTransactorSession) DepositBufferedEther0() (*types.Transaction, error) {
	return _LidoStaking.Contract.DepositBufferedEther0(&_LidoStaking.TransactOpts)
}

// HandleOracleReport is a paid mutator transaction binding the contract method 0x64f9991a.
//
// Solidity: function handleOracleReport(uint256 _beaconValidators, uint256 _beaconBalance) returns()
func (_LidoStaking *LidoStakingTransactor) HandleOracleReport(opts *bind.TransactOpts, _beaconValidators *big.Int, _beaconBalance *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "handleOracleReport", _beaconValidators, _beaconBalance)
}

// HandleOracleReport is a paid mutator transaction binding the contract method 0x64f9991a.
//
// Solidity: function handleOracleReport(uint256 _beaconValidators, uint256 _beaconBalance) returns()
func (_LidoStaking *LidoStakingSession) HandleOracleReport(_beaconValidators *big.Int, _beaconBalance *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.HandleOracleReport(&_LidoStaking.TransactOpts, _beaconValidators, _beaconBalance)
}

// HandleOracleReport is a paid mutator transaction binding the contract method 0x64f9991a.
//
// Solidity: function handleOracleReport(uint256 _beaconValidators, uint256 _beaconBalance) returns()
func (_LidoStaking *LidoStakingTransactorSession) HandleOracleReport(_beaconValidators *big.Int, _beaconBalance *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.HandleOracleReport(&_LidoStaking.TransactOpts, _beaconValidators, _beaconBalance)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_LidoStaking *LidoStakingTransactor) IncreaseAllowance(opts *bind.TransactOpts, _spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "increaseAllowance", _spender, _addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_LidoStaking *LidoStakingSession) IncreaseAllowance(_spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.IncreaseAllowance(&_LidoStaking.TransactOpts, _spender, _addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address _spender, uint256 _addedValue) returns(bool)
func (_LidoStaking *LidoStakingTransactorSession) IncreaseAllowance(_spender common.Address, _addedValue *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.IncreaseAllowance(&_LidoStaking.TransactOpts, _spender, _addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0x1459457a.
//
// Solidity: function initialize(address _depositContract, address _oracle, address _operators, address _treasury, address _insuranceFund) returns()
func (_LidoStaking *LidoStakingTransactor) Initialize(opts *bind.TransactOpts, _depositContract common.Address, _oracle common.Address, _operators common.Address, _treasury common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "initialize", _depositContract, _oracle, _operators, _treasury, _insuranceFund)
}

// Initialize is a paid mutator transaction binding the contract method 0x1459457a.
//
// Solidity: function initialize(address _depositContract, address _oracle, address _operators, address _treasury, address _insuranceFund) returns()
func (_LidoStaking *LidoStakingSession) Initialize(_depositContract common.Address, _oracle common.Address, _operators common.Address, _treasury common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.Initialize(&_LidoStaking.TransactOpts, _depositContract, _oracle, _operators, _treasury, _insuranceFund)
}

// Initialize is a paid mutator transaction binding the contract method 0x1459457a.
//
// Solidity: function initialize(address _depositContract, address _oracle, address _operators, address _treasury, address _insuranceFund) returns()
func (_LidoStaking *LidoStakingTransactorSession) Initialize(_depositContract common.Address, _oracle common.Address, _operators common.Address, _treasury common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.Initialize(&_LidoStaking.TransactOpts, _depositContract, _oracle, _operators, _treasury, _insuranceFund)
}

// PauseStaking is a paid mutator transaction binding the contract method 0xf999c506.
//
// Solidity: function pauseStaking() returns()
func (_LidoStaking *LidoStakingTransactor) PauseStaking(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "pauseStaking")
}

// PauseStaking is a paid mutator transaction binding the contract method 0xf999c506.
//
// Solidity: function pauseStaking() returns()
func (_LidoStaking *LidoStakingSession) PauseStaking() (*types.Transaction, error) {
	return _LidoStaking.Contract.PauseStaking(&_LidoStaking.TransactOpts)
}

// PauseStaking is a paid mutator transaction binding the contract method 0xf999c506.
//
// Solidity: function pauseStaking() returns()
func (_LidoStaking *LidoStakingTransactorSession) PauseStaking() (*types.Transaction, error) {
	return _LidoStaking.Contract.PauseStaking(&_LidoStaking.TransactOpts)
}

// ReceiveELRewards is a paid mutator transaction binding the contract method 0x4ad509b2.
//
// Solidity: function receiveELRewards() payable returns()
func (_LidoStaking *LidoStakingTransactor) ReceiveELRewards(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "receiveELRewards")
}

// ReceiveELRewards is a paid mutator transaction binding the contract method 0x4ad509b2.
//
// Solidity: function receiveELRewards() payable returns()
func (_LidoStaking *LidoStakingSession) ReceiveELRewards() (*types.Transaction, error) {
	return _LidoStaking.Contract.ReceiveELRewards(&_LidoStaking.TransactOpts)
}

// ReceiveELRewards is a paid mutator transaction binding the contract method 0x4ad509b2.
//
// Solidity: function receiveELRewards() payable returns()
func (_LidoStaking *LidoStakingTransactorSession) ReceiveELRewards() (*types.Transaction, error) {
	return _LidoStaking.Contract.ReceiveELRewards(&_LidoStaking.TransactOpts)
}

// RemoveStakingLimit is a paid mutator transaction binding the contract method 0xb3320d9a.
//
// Solidity: function removeStakingLimit() returns()
func (_LidoStaking *LidoStakingTransactor) RemoveStakingLimit(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "removeStakingLimit")
}

// RemoveStakingLimit is a paid mutator transaction binding the contract method 0xb3320d9a.
//
// Solidity: function removeStakingLimit() returns()
func (_LidoStaking *LidoStakingSession) RemoveStakingLimit() (*types.Transaction, error) {
	return _LidoStaking.Contract.RemoveStakingLimit(&_LidoStaking.TransactOpts)
}

// RemoveStakingLimit is a paid mutator transaction binding the contract method 0xb3320d9a.
//
// Solidity: function removeStakingLimit() returns()
func (_LidoStaking *LidoStakingTransactorSession) RemoveStakingLimit() (*types.Transaction, error) {
	return _LidoStaking.Contract.RemoveStakingLimit(&_LidoStaking.TransactOpts)
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_LidoStaking *LidoStakingTransactor) Resume(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "resume")
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_LidoStaking *LidoStakingSession) Resume() (*types.Transaction, error) {
	return _LidoStaking.Contract.Resume(&_LidoStaking.TransactOpts)
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_LidoStaking *LidoStakingTransactorSession) Resume() (*types.Transaction, error) {
	return _LidoStaking.Contract.Resume(&_LidoStaking.TransactOpts)
}

// ResumeStaking is a paid mutator transaction binding the contract method 0x7475f913.
//
// Solidity: function resumeStaking() returns()
func (_LidoStaking *LidoStakingTransactor) ResumeStaking(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "resumeStaking")
}

// ResumeStaking is a paid mutator transaction binding the contract method 0x7475f913.
//
// Solidity: function resumeStaking() returns()
func (_LidoStaking *LidoStakingSession) ResumeStaking() (*types.Transaction, error) {
	return _LidoStaking.Contract.ResumeStaking(&_LidoStaking.TransactOpts)
}

// ResumeStaking is a paid mutator transaction binding the contract method 0x7475f913.
//
// Solidity: function resumeStaking() returns()
func (_LidoStaking *LidoStakingTransactorSession) ResumeStaking() (*types.Transaction, error) {
	return _LidoStaking.Contract.ResumeStaking(&_LidoStaking.TransactOpts)
}

// SetELRewardsVault is a paid mutator transaction binding the contract method 0x7e4193c6.
//
// Solidity: function setELRewardsVault(address _executionLayerRewardsVault) returns()
func (_LidoStaking *LidoStakingTransactor) SetELRewardsVault(opts *bind.TransactOpts, _executionLayerRewardsVault common.Address) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "setELRewardsVault", _executionLayerRewardsVault)
}

// SetELRewardsVault is a paid mutator transaction binding the contract method 0x7e4193c6.
//
// Solidity: function setELRewardsVault(address _executionLayerRewardsVault) returns()
func (_LidoStaking *LidoStakingSession) SetELRewardsVault(_executionLayerRewardsVault common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetELRewardsVault(&_LidoStaking.TransactOpts, _executionLayerRewardsVault)
}

// SetELRewardsVault is a paid mutator transaction binding the contract method 0x7e4193c6.
//
// Solidity: function setELRewardsVault(address _executionLayerRewardsVault) returns()
func (_LidoStaking *LidoStakingTransactorSession) SetELRewardsVault(_executionLayerRewardsVault common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetELRewardsVault(&_LidoStaking.TransactOpts, _executionLayerRewardsVault)
}

// SetELRewardsWithdrawalLimit is a paid mutator transaction binding the contract method 0x63c2eb53.
//
// Solidity: function setELRewardsWithdrawalLimit(uint16 _limitPoints) returns()
func (_LidoStaking *LidoStakingTransactor) SetELRewardsWithdrawalLimit(opts *bind.TransactOpts, _limitPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "setELRewardsWithdrawalLimit", _limitPoints)
}

// SetELRewardsWithdrawalLimit is a paid mutator transaction binding the contract method 0x63c2eb53.
//
// Solidity: function setELRewardsWithdrawalLimit(uint16 _limitPoints) returns()
func (_LidoStaking *LidoStakingSession) SetELRewardsWithdrawalLimit(_limitPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetELRewardsWithdrawalLimit(&_LidoStaking.TransactOpts, _limitPoints)
}

// SetELRewardsWithdrawalLimit is a paid mutator transaction binding the contract method 0x63c2eb53.
//
// Solidity: function setELRewardsWithdrawalLimit(uint16 _limitPoints) returns()
func (_LidoStaking *LidoStakingTransactorSession) SetELRewardsWithdrawalLimit(_limitPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetELRewardsWithdrawalLimit(&_LidoStaking.TransactOpts, _limitPoints)
}

// SetFee is a paid mutator transaction binding the contract method 0x8e005553.
//
// Solidity: function setFee(uint16 _feeBasisPoints) returns()
func (_LidoStaking *LidoStakingTransactor) SetFee(opts *bind.TransactOpts, _feeBasisPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "setFee", _feeBasisPoints)
}

// SetFee is a paid mutator transaction binding the contract method 0x8e005553.
//
// Solidity: function setFee(uint16 _feeBasisPoints) returns()
func (_LidoStaking *LidoStakingSession) SetFee(_feeBasisPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetFee(&_LidoStaking.TransactOpts, _feeBasisPoints)
}

// SetFee is a paid mutator transaction binding the contract method 0x8e005553.
//
// Solidity: function setFee(uint16 _feeBasisPoints) returns()
func (_LidoStaking *LidoStakingTransactorSession) SetFee(_feeBasisPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetFee(&_LidoStaking.TransactOpts, _feeBasisPoints)
}

// SetFeeDistribution is a paid mutator transaction binding the contract method 0x8cef3612.
//
// Solidity: function setFeeDistribution(uint16 _treasuryFeeBasisPoints, uint16 _insuranceFeeBasisPoints, uint16 _operatorsFeeBasisPoints) returns()
func (_LidoStaking *LidoStakingTransactor) SetFeeDistribution(opts *bind.TransactOpts, _treasuryFeeBasisPoints uint16, _insuranceFeeBasisPoints uint16, _operatorsFeeBasisPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "setFeeDistribution", _treasuryFeeBasisPoints, _insuranceFeeBasisPoints, _operatorsFeeBasisPoints)
}

// SetFeeDistribution is a paid mutator transaction binding the contract method 0x8cef3612.
//
// Solidity: function setFeeDistribution(uint16 _treasuryFeeBasisPoints, uint16 _insuranceFeeBasisPoints, uint16 _operatorsFeeBasisPoints) returns()
func (_LidoStaking *LidoStakingSession) SetFeeDistribution(_treasuryFeeBasisPoints uint16, _insuranceFeeBasisPoints uint16, _operatorsFeeBasisPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetFeeDistribution(&_LidoStaking.TransactOpts, _treasuryFeeBasisPoints, _insuranceFeeBasisPoints, _operatorsFeeBasisPoints)
}

// SetFeeDistribution is a paid mutator transaction binding the contract method 0x8cef3612.
//
// Solidity: function setFeeDistribution(uint16 _treasuryFeeBasisPoints, uint16 _insuranceFeeBasisPoints, uint16 _operatorsFeeBasisPoints) returns()
func (_LidoStaking *LidoStakingTransactorSession) SetFeeDistribution(_treasuryFeeBasisPoints uint16, _insuranceFeeBasisPoints uint16, _operatorsFeeBasisPoints uint16) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetFeeDistribution(&_LidoStaking.TransactOpts, _treasuryFeeBasisPoints, _insuranceFeeBasisPoints, _operatorsFeeBasisPoints)
}

// SetProtocolContracts is a paid mutator transaction binding the contract method 0xe73f4529.
//
// Solidity: function setProtocolContracts(address _oracle, address _treasury, address _insuranceFund) returns()
func (_LidoStaking *LidoStakingTransactor) SetProtocolContracts(opts *bind.TransactOpts, _oracle common.Address, _treasury common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "setProtocolContracts", _oracle, _treasury, _insuranceFund)
}

// SetProtocolContracts is a paid mutator transaction binding the contract method 0xe73f4529.
//
// Solidity: function setProtocolContracts(address _oracle, address _treasury, address _insuranceFund) returns()
func (_LidoStaking *LidoStakingSession) SetProtocolContracts(_oracle common.Address, _treasury common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetProtocolContracts(&_LidoStaking.TransactOpts, _oracle, _treasury, _insuranceFund)
}

// SetProtocolContracts is a paid mutator transaction binding the contract method 0xe73f4529.
//
// Solidity: function setProtocolContracts(address _oracle, address _treasury, address _insuranceFund) returns()
func (_LidoStaking *LidoStakingTransactorSession) SetProtocolContracts(_oracle common.Address, _treasury common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetProtocolContracts(&_LidoStaking.TransactOpts, _oracle, _treasury, _insuranceFund)
}

// SetStakingLimit is a paid mutator transaction binding the contract method 0x2cb5f784.
//
// Solidity: function setStakingLimit(uint256 _maxStakeLimit, uint256 _stakeLimitIncreasePerBlock) returns()
func (_LidoStaking *LidoStakingTransactor) SetStakingLimit(opts *bind.TransactOpts, _maxStakeLimit *big.Int, _stakeLimitIncreasePerBlock *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "setStakingLimit", _maxStakeLimit, _stakeLimitIncreasePerBlock)
}

// SetStakingLimit is a paid mutator transaction binding the contract method 0x2cb5f784.
//
// Solidity: function setStakingLimit(uint256 _maxStakeLimit, uint256 _stakeLimitIncreasePerBlock) returns()
func (_LidoStaking *LidoStakingSession) SetStakingLimit(_maxStakeLimit *big.Int, _stakeLimitIncreasePerBlock *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetStakingLimit(&_LidoStaking.TransactOpts, _maxStakeLimit, _stakeLimitIncreasePerBlock)
}

// SetStakingLimit is a paid mutator transaction binding the contract method 0x2cb5f784.
//
// Solidity: function setStakingLimit(uint256 _maxStakeLimit, uint256 _stakeLimitIncreasePerBlock) returns()
func (_LidoStaking *LidoStakingTransactorSession) SetStakingLimit(_maxStakeLimit *big.Int, _stakeLimitIncreasePerBlock *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetStakingLimit(&_LidoStaking.TransactOpts, _maxStakeLimit, _stakeLimitIncreasePerBlock)
}

// SetWithdrawalCredentials is a paid mutator transaction binding the contract method 0xe97ee8cc.
//
// Solidity: function setWithdrawalCredentials(bytes32 _withdrawalCredentials) returns()
func (_LidoStaking *LidoStakingTransactor) SetWithdrawalCredentials(opts *bind.TransactOpts, _withdrawalCredentials [32]byte) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "setWithdrawalCredentials", _withdrawalCredentials)
}

// SetWithdrawalCredentials is a paid mutator transaction binding the contract method 0xe97ee8cc.
//
// Solidity: function setWithdrawalCredentials(bytes32 _withdrawalCredentials) returns()
func (_LidoStaking *LidoStakingSession) SetWithdrawalCredentials(_withdrawalCredentials [32]byte) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetWithdrawalCredentials(&_LidoStaking.TransactOpts, _withdrawalCredentials)
}

// SetWithdrawalCredentials is a paid mutator transaction binding the contract method 0xe97ee8cc.
//
// Solidity: function setWithdrawalCredentials(bytes32 _withdrawalCredentials) returns()
func (_LidoStaking *LidoStakingTransactorSession) SetWithdrawalCredentials(_withdrawalCredentials [32]byte) (*types.Transaction, error) {
	return _LidoStaking.Contract.SetWithdrawalCredentials(&_LidoStaking.TransactOpts, _withdrawalCredentials)
}

// Stop is a paid mutator transaction binding the contract method 0x07da68f5.
//
// Solidity: function stop() returns()
func (_LidoStaking *LidoStakingTransactor) Stop(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "stop")
}

// Stop is a paid mutator transaction binding the contract method 0x07da68f5.
//
// Solidity: function stop() returns()
func (_LidoStaking *LidoStakingSession) Stop() (*types.Transaction, error) {
	return _LidoStaking.Contract.Stop(&_LidoStaking.TransactOpts)
}

// Stop is a paid mutator transaction binding the contract method 0x07da68f5.
//
// Solidity: function stop() returns()
func (_LidoStaking *LidoStakingTransactorSession) Stop() (*types.Transaction, error) {
	return _LidoStaking.Contract.Stop(&_LidoStaking.TransactOpts)
}

// Submit is a paid mutator transaction binding the contract method 0xa1903eab.
//
// Solidity: function submit(address _referral) payable returns(uint256)
func (_LidoStaking *LidoStakingTransactor) Submit(opts *bind.TransactOpts, _referral common.Address) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "submit", _referral)
}

// Submit is a paid mutator transaction binding the contract method 0xa1903eab.
//
// Solidity: function submit(address _referral) payable returns(uint256)
func (_LidoStaking *LidoStakingSession) Submit(_referral common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.Submit(&_LidoStaking.TransactOpts, _referral)
}

// Submit is a paid mutator transaction binding the contract method 0xa1903eab.
//
// Solidity: function submit(address _referral) payable returns(uint256)
func (_LidoStaking *LidoStakingTransactorSession) Submit(_referral common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.Submit(&_LidoStaking.TransactOpts, _referral)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingTransactor) Transfer(opts *bind.TransactOpts, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "transfer", _recipient, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingSession) Transfer(_recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.Transfer(&_LidoStaking.TransactOpts, _recipient, _amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _recipient, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingTransactorSession) Transfer(_recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.Transfer(&_LidoStaking.TransactOpts, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingTransactor) TransferFrom(opts *bind.TransactOpts, _sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "transferFrom", _sender, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingSession) TransferFrom(_sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.TransferFrom(&_LidoStaking.TransactOpts, _sender, _recipient, _amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _sender, address _recipient, uint256 _amount) returns(bool)
func (_LidoStaking *LidoStakingTransactorSession) TransferFrom(_sender common.Address, _recipient common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.TransferFrom(&_LidoStaking.TransactOpts, _sender, _recipient, _amount)
}

// TransferShares is a paid mutator transaction binding the contract method 0x8fcb4e5b.
//
// Solidity: function transferShares(address _recipient, uint256 _sharesAmount) returns(uint256)
func (_LidoStaking *LidoStakingTransactor) TransferShares(opts *bind.TransactOpts, _recipient common.Address, _sharesAmount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "transferShares", _recipient, _sharesAmount)
}

// TransferShares is a paid mutator transaction binding the contract method 0x8fcb4e5b.
//
// Solidity: function transferShares(address _recipient, uint256 _sharesAmount) returns(uint256)
func (_LidoStaking *LidoStakingSession) TransferShares(_recipient common.Address, _sharesAmount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.TransferShares(&_LidoStaking.TransactOpts, _recipient, _sharesAmount)
}

// TransferShares is a paid mutator transaction binding the contract method 0x8fcb4e5b.
//
// Solidity: function transferShares(address _recipient, uint256 _sharesAmount) returns(uint256)
func (_LidoStaking *LidoStakingTransactorSession) TransferShares(_recipient common.Address, _sharesAmount *big.Int) (*types.Transaction, error) {
	return _LidoStaking.Contract.TransferShares(&_LidoStaking.TransactOpts, _recipient, _sharesAmount)
}

// TransferToVault is a paid mutator transaction binding the contract method 0x9d4941d8.
//
// Solidity: function transferToVault(address _token) returns()
func (_LidoStaking *LidoStakingTransactor) TransferToVault(opts *bind.TransactOpts, _token common.Address) (*types.Transaction, error) {
	return _LidoStaking.contract.Transact(opts, "transferToVault", _token)
}

// TransferToVault is a paid mutator transaction binding the contract method 0x9d4941d8.
//
// Solidity: function transferToVault(address _token) returns()
func (_LidoStaking *LidoStakingSession) TransferToVault(_token common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.TransferToVault(&_LidoStaking.TransactOpts, _token)
}

// TransferToVault is a paid mutator transaction binding the contract method 0x9d4941d8.
//
// Solidity: function transferToVault(address _token) returns()
func (_LidoStaking *LidoStakingTransactorSession) TransferToVault(_token common.Address) (*types.Transaction, error) {
	return _LidoStaking.Contract.TransferToVault(&_LidoStaking.TransactOpts, _token)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_LidoStaking *LidoStakingTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _LidoStaking.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_LidoStaking *LidoStakingSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _LidoStaking.Contract.Fallback(&_LidoStaking.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_LidoStaking *LidoStakingTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _LidoStaking.Contract.Fallback(&_LidoStaking.TransactOpts, calldata)
}

// LidoStakingApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the LidoStaking contract.
type LidoStakingApprovalIterator struct {
	Event *LidoStakingApproval // Event containing the contract specifics and raw log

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
func (it *LidoStakingApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingApproval)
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
		it.Event = new(LidoStakingApproval)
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
func (it *LidoStakingApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingApproval represents a Approval event raised by the LidoStaking contract.
type LidoStakingApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_LidoStaking *LidoStakingFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*LidoStakingApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &LidoStakingApprovalIterator{contract: _LidoStaking.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_LidoStaking *LidoStakingFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *LidoStakingApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingApproval)
				if err := _LidoStaking.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_LidoStaking *LidoStakingFilterer) ParseApproval(log types.Log) (*LidoStakingApproval, error) {
	event := new(LidoStakingApproval)
	if err := _LidoStaking.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingELRewardsReceivedIterator is returned from FilterELRewardsReceived and is used to iterate over the raw logs and unpacked data for ELRewardsReceived events raised by the LidoStaking contract.
type LidoStakingELRewardsReceivedIterator struct {
	Event *LidoStakingELRewardsReceived // Event containing the contract specifics and raw log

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
func (it *LidoStakingELRewardsReceivedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingELRewardsReceived)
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
		it.Event = new(LidoStakingELRewardsReceived)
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
func (it *LidoStakingELRewardsReceivedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingELRewardsReceivedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingELRewardsReceived represents a ELRewardsReceived event raised by the LidoStaking contract.
type LidoStakingELRewardsReceived struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterELRewardsReceived is a free log retrieval operation binding the contract event 0xd27f9b0c98bdee27044afa149eadcd2047d6399cb6613a45c5b87e6aca76e6b5.
//
// Solidity: event ELRewardsReceived(uint256 amount)
func (_LidoStaking *LidoStakingFilterer) FilterELRewardsReceived(opts *bind.FilterOpts) (*LidoStakingELRewardsReceivedIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "ELRewardsReceived")
	if err != nil {
		return nil, err
	}
	return &LidoStakingELRewardsReceivedIterator{contract: _LidoStaking.contract, event: "ELRewardsReceived", logs: logs, sub: sub}, nil
}

// WatchELRewardsReceived is a free log subscription operation binding the contract event 0xd27f9b0c98bdee27044afa149eadcd2047d6399cb6613a45c5b87e6aca76e6b5.
//
// Solidity: event ELRewardsReceived(uint256 amount)
func (_LidoStaking *LidoStakingFilterer) WatchELRewardsReceived(opts *bind.WatchOpts, sink chan<- *LidoStakingELRewardsReceived) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "ELRewardsReceived")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingELRewardsReceived)
				if err := _LidoStaking.contract.UnpackLog(event, "ELRewardsReceived", log); err != nil {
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

// ParseELRewardsReceived is a log parse operation binding the contract event 0xd27f9b0c98bdee27044afa149eadcd2047d6399cb6613a45c5b87e6aca76e6b5.
//
// Solidity: event ELRewardsReceived(uint256 amount)
func (_LidoStaking *LidoStakingFilterer) ParseELRewardsReceived(log types.Log) (*LidoStakingELRewardsReceived, error) {
	event := new(LidoStakingELRewardsReceived)
	if err := _LidoStaking.contract.UnpackLog(event, "ELRewardsReceived", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingELRewardsVaultSetIterator is returned from FilterELRewardsVaultSet and is used to iterate over the raw logs and unpacked data for ELRewardsVaultSet events raised by the LidoStaking contract.
type LidoStakingELRewardsVaultSetIterator struct {
	Event *LidoStakingELRewardsVaultSet // Event containing the contract specifics and raw log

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
func (it *LidoStakingELRewardsVaultSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingELRewardsVaultSet)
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
		it.Event = new(LidoStakingELRewardsVaultSet)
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
func (it *LidoStakingELRewardsVaultSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingELRewardsVaultSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingELRewardsVaultSet represents a ELRewardsVaultSet event raised by the LidoStaking contract.
type LidoStakingELRewardsVaultSet struct {
	ExecutionLayerRewardsVault common.Address
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterELRewardsVaultSet is a free log retrieval operation binding the contract event 0x8e2d01c4cfaa88fa4d772d37e4d068deda4342bf4ef6dc4b0cf3e868be5ebb40.
//
// Solidity: event ELRewardsVaultSet(address executionLayerRewardsVault)
func (_LidoStaking *LidoStakingFilterer) FilterELRewardsVaultSet(opts *bind.FilterOpts) (*LidoStakingELRewardsVaultSetIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "ELRewardsVaultSet")
	if err != nil {
		return nil, err
	}
	return &LidoStakingELRewardsVaultSetIterator{contract: _LidoStaking.contract, event: "ELRewardsVaultSet", logs: logs, sub: sub}, nil
}

// WatchELRewardsVaultSet is a free log subscription operation binding the contract event 0x8e2d01c4cfaa88fa4d772d37e4d068deda4342bf4ef6dc4b0cf3e868be5ebb40.
//
// Solidity: event ELRewardsVaultSet(address executionLayerRewardsVault)
func (_LidoStaking *LidoStakingFilterer) WatchELRewardsVaultSet(opts *bind.WatchOpts, sink chan<- *LidoStakingELRewardsVaultSet) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "ELRewardsVaultSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingELRewardsVaultSet)
				if err := _LidoStaking.contract.UnpackLog(event, "ELRewardsVaultSet", log); err != nil {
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

// ParseELRewardsVaultSet is a log parse operation binding the contract event 0x8e2d01c4cfaa88fa4d772d37e4d068deda4342bf4ef6dc4b0cf3e868be5ebb40.
//
// Solidity: event ELRewardsVaultSet(address executionLayerRewardsVault)
func (_LidoStaking *LidoStakingFilterer) ParseELRewardsVaultSet(log types.Log) (*LidoStakingELRewardsVaultSet, error) {
	event := new(LidoStakingELRewardsVaultSet)
	if err := _LidoStaking.contract.UnpackLog(event, "ELRewardsVaultSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingELRewardsWithdrawalLimitSetIterator is returned from FilterELRewardsWithdrawalLimitSet and is used to iterate over the raw logs and unpacked data for ELRewardsWithdrawalLimitSet events raised by the LidoStaking contract.
type LidoStakingELRewardsWithdrawalLimitSetIterator struct {
	Event *LidoStakingELRewardsWithdrawalLimitSet // Event containing the contract specifics and raw log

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
func (it *LidoStakingELRewardsWithdrawalLimitSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingELRewardsWithdrawalLimitSet)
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
		it.Event = new(LidoStakingELRewardsWithdrawalLimitSet)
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
func (it *LidoStakingELRewardsWithdrawalLimitSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingELRewardsWithdrawalLimitSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingELRewardsWithdrawalLimitSet represents a ELRewardsWithdrawalLimitSet event raised by the LidoStaking contract.
type LidoStakingELRewardsWithdrawalLimitSet struct {
	LimitPoints *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterELRewardsWithdrawalLimitSet is a free log retrieval operation binding the contract event 0x166eb213129ab51688433b859b5a206403ee174774a1430f8ffb83af316161f6.
//
// Solidity: event ELRewardsWithdrawalLimitSet(uint256 limitPoints)
func (_LidoStaking *LidoStakingFilterer) FilterELRewardsWithdrawalLimitSet(opts *bind.FilterOpts) (*LidoStakingELRewardsWithdrawalLimitSetIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "ELRewardsWithdrawalLimitSet")
	if err != nil {
		return nil, err
	}
	return &LidoStakingELRewardsWithdrawalLimitSetIterator{contract: _LidoStaking.contract, event: "ELRewardsWithdrawalLimitSet", logs: logs, sub: sub}, nil
}

// WatchELRewardsWithdrawalLimitSet is a free log subscription operation binding the contract event 0x166eb213129ab51688433b859b5a206403ee174774a1430f8ffb83af316161f6.
//
// Solidity: event ELRewardsWithdrawalLimitSet(uint256 limitPoints)
func (_LidoStaking *LidoStakingFilterer) WatchELRewardsWithdrawalLimitSet(opts *bind.WatchOpts, sink chan<- *LidoStakingELRewardsWithdrawalLimitSet) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "ELRewardsWithdrawalLimitSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingELRewardsWithdrawalLimitSet)
				if err := _LidoStaking.contract.UnpackLog(event, "ELRewardsWithdrawalLimitSet", log); err != nil {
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

// ParseELRewardsWithdrawalLimitSet is a log parse operation binding the contract event 0x166eb213129ab51688433b859b5a206403ee174774a1430f8ffb83af316161f6.
//
// Solidity: event ELRewardsWithdrawalLimitSet(uint256 limitPoints)
func (_LidoStaking *LidoStakingFilterer) ParseELRewardsWithdrawalLimitSet(log types.Log) (*LidoStakingELRewardsWithdrawalLimitSet, error) {
	event := new(LidoStakingELRewardsWithdrawalLimitSet)
	if err := _LidoStaking.contract.UnpackLog(event, "ELRewardsWithdrawalLimitSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingFeeDistributionSetIterator is returned from FilterFeeDistributionSet and is used to iterate over the raw logs and unpacked data for FeeDistributionSet events raised by the LidoStaking contract.
type LidoStakingFeeDistributionSetIterator struct {
	Event *LidoStakingFeeDistributionSet // Event containing the contract specifics and raw log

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
func (it *LidoStakingFeeDistributionSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingFeeDistributionSet)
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
		it.Event = new(LidoStakingFeeDistributionSet)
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
func (it *LidoStakingFeeDistributionSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingFeeDistributionSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingFeeDistributionSet represents a FeeDistributionSet event raised by the LidoStaking contract.
type LidoStakingFeeDistributionSet struct {
	TreasuryFeeBasisPoints  uint16
	InsuranceFeeBasisPoints uint16
	OperatorsFeeBasisPoints uint16
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterFeeDistributionSet is a free log retrieval operation binding the contract event 0x034529db1bba3830b8877e116871f19c5b96ef86c739f2a05668c860c8466898.
//
// Solidity: event FeeDistributionSet(uint16 treasuryFeeBasisPoints, uint16 insuranceFeeBasisPoints, uint16 operatorsFeeBasisPoints)
func (_LidoStaking *LidoStakingFilterer) FilterFeeDistributionSet(opts *bind.FilterOpts) (*LidoStakingFeeDistributionSetIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "FeeDistributionSet")
	if err != nil {
		return nil, err
	}
	return &LidoStakingFeeDistributionSetIterator{contract: _LidoStaking.contract, event: "FeeDistributionSet", logs: logs, sub: sub}, nil
}

// WatchFeeDistributionSet is a free log subscription operation binding the contract event 0x034529db1bba3830b8877e116871f19c5b96ef86c739f2a05668c860c8466898.
//
// Solidity: event FeeDistributionSet(uint16 treasuryFeeBasisPoints, uint16 insuranceFeeBasisPoints, uint16 operatorsFeeBasisPoints)
func (_LidoStaking *LidoStakingFilterer) WatchFeeDistributionSet(opts *bind.WatchOpts, sink chan<- *LidoStakingFeeDistributionSet) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "FeeDistributionSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingFeeDistributionSet)
				if err := _LidoStaking.contract.UnpackLog(event, "FeeDistributionSet", log); err != nil {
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

// ParseFeeDistributionSet is a log parse operation binding the contract event 0x034529db1bba3830b8877e116871f19c5b96ef86c739f2a05668c860c8466898.
//
// Solidity: event FeeDistributionSet(uint16 treasuryFeeBasisPoints, uint16 insuranceFeeBasisPoints, uint16 operatorsFeeBasisPoints)
func (_LidoStaking *LidoStakingFilterer) ParseFeeDistributionSet(log types.Log) (*LidoStakingFeeDistributionSet, error) {
	event := new(LidoStakingFeeDistributionSet)
	if err := _LidoStaking.contract.UnpackLog(event, "FeeDistributionSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingFeeSetIterator is returned from FilterFeeSet and is used to iterate over the raw logs and unpacked data for FeeSet events raised by the LidoStaking contract.
type LidoStakingFeeSetIterator struct {
	Event *LidoStakingFeeSet // Event containing the contract specifics and raw log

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
func (it *LidoStakingFeeSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingFeeSet)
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
		it.Event = new(LidoStakingFeeSet)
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
func (it *LidoStakingFeeSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingFeeSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingFeeSet represents a FeeSet event raised by the LidoStaking contract.
type LidoStakingFeeSet struct {
	FeeBasisPoints uint16
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterFeeSet is a free log retrieval operation binding the contract event 0xaab062e3faf62b6c9a0f8e62af66e0310e27127a8c871a67be7dd4d93de6da53.
//
// Solidity: event FeeSet(uint16 feeBasisPoints)
func (_LidoStaking *LidoStakingFilterer) FilterFeeSet(opts *bind.FilterOpts) (*LidoStakingFeeSetIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "FeeSet")
	if err != nil {
		return nil, err
	}
	return &LidoStakingFeeSetIterator{contract: _LidoStaking.contract, event: "FeeSet", logs: logs, sub: sub}, nil
}

// WatchFeeSet is a free log subscription operation binding the contract event 0xaab062e3faf62b6c9a0f8e62af66e0310e27127a8c871a67be7dd4d93de6da53.
//
// Solidity: event FeeSet(uint16 feeBasisPoints)
func (_LidoStaking *LidoStakingFilterer) WatchFeeSet(opts *bind.WatchOpts, sink chan<- *LidoStakingFeeSet) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "FeeSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingFeeSet)
				if err := _LidoStaking.contract.UnpackLog(event, "FeeSet", log); err != nil {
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

// ParseFeeSet is a log parse operation binding the contract event 0xaab062e3faf62b6c9a0f8e62af66e0310e27127a8c871a67be7dd4d93de6da53.
//
// Solidity: event FeeSet(uint16 feeBasisPoints)
func (_LidoStaking *LidoStakingFilterer) ParseFeeSet(log types.Log) (*LidoStakingFeeSet, error) {
	event := new(LidoStakingFeeSet)
	if err := _LidoStaking.contract.UnpackLog(event, "FeeSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingProtocolContactsSetIterator is returned from FilterProtocolContactsSet and is used to iterate over the raw logs and unpacked data for ProtocolContactsSet events raised by the LidoStaking contract.
type LidoStakingProtocolContactsSetIterator struct {
	Event *LidoStakingProtocolContactsSet // Event containing the contract specifics and raw log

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
func (it *LidoStakingProtocolContactsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingProtocolContactsSet)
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
		it.Event = new(LidoStakingProtocolContactsSet)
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
func (it *LidoStakingProtocolContactsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingProtocolContactsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingProtocolContactsSet represents a ProtocolContactsSet event raised by the LidoStaking contract.
type LidoStakingProtocolContactsSet struct {
	Oracle        common.Address
	Treasury      common.Address
	InsuranceFund common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterProtocolContactsSet is a free log retrieval operation binding the contract event 0x7df55cbe17c0cf85c9c23753c046f686eeb4c6b2ce13182943d215e92afc565a.
//
// Solidity: event ProtocolContactsSet(address oracle, address treasury, address insuranceFund)
func (_LidoStaking *LidoStakingFilterer) FilterProtocolContactsSet(opts *bind.FilterOpts) (*LidoStakingProtocolContactsSetIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "ProtocolContactsSet")
	if err != nil {
		return nil, err
	}
	return &LidoStakingProtocolContactsSetIterator{contract: _LidoStaking.contract, event: "ProtocolContactsSet", logs: logs, sub: sub}, nil
}

// WatchProtocolContactsSet is a free log subscription operation binding the contract event 0x7df55cbe17c0cf85c9c23753c046f686eeb4c6b2ce13182943d215e92afc565a.
//
// Solidity: event ProtocolContactsSet(address oracle, address treasury, address insuranceFund)
func (_LidoStaking *LidoStakingFilterer) WatchProtocolContactsSet(opts *bind.WatchOpts, sink chan<- *LidoStakingProtocolContactsSet) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "ProtocolContactsSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingProtocolContactsSet)
				if err := _LidoStaking.contract.UnpackLog(event, "ProtocolContactsSet", log); err != nil {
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

// ParseProtocolContactsSet is a log parse operation binding the contract event 0x7df55cbe17c0cf85c9c23753c046f686eeb4c6b2ce13182943d215e92afc565a.
//
// Solidity: event ProtocolContactsSet(address oracle, address treasury, address insuranceFund)
func (_LidoStaking *LidoStakingFilterer) ParseProtocolContactsSet(log types.Log) (*LidoStakingProtocolContactsSet, error) {
	event := new(LidoStakingProtocolContactsSet)
	if err := _LidoStaking.contract.UnpackLog(event, "ProtocolContactsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingRecoverToVaultIterator is returned from FilterRecoverToVault and is used to iterate over the raw logs and unpacked data for RecoverToVault events raised by the LidoStaking contract.
type LidoStakingRecoverToVaultIterator struct {
	Event *LidoStakingRecoverToVault // Event containing the contract specifics and raw log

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
func (it *LidoStakingRecoverToVaultIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingRecoverToVault)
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
		it.Event = new(LidoStakingRecoverToVault)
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
func (it *LidoStakingRecoverToVaultIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingRecoverToVaultIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingRecoverToVault represents a RecoverToVault event raised by the LidoStaking contract.
type LidoStakingRecoverToVault struct {
	Vault  common.Address
	Token  common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRecoverToVault is a free log retrieval operation binding the contract event 0x596caf56044b55fb8c4ca640089bbc2b63cae3e978b851f5745cbb7c5b288e02.
//
// Solidity: event RecoverToVault(address indexed vault, address indexed token, uint256 amount)
func (_LidoStaking *LidoStakingFilterer) FilterRecoverToVault(opts *bind.FilterOpts, vault []common.Address, token []common.Address) (*LidoStakingRecoverToVaultIterator, error) {

	var vaultRule []interface{}
	for _, vaultItem := range vault {
		vaultRule = append(vaultRule, vaultItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "RecoverToVault", vaultRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &LidoStakingRecoverToVaultIterator{contract: _LidoStaking.contract, event: "RecoverToVault", logs: logs, sub: sub}, nil
}

// WatchRecoverToVault is a free log subscription operation binding the contract event 0x596caf56044b55fb8c4ca640089bbc2b63cae3e978b851f5745cbb7c5b288e02.
//
// Solidity: event RecoverToVault(address indexed vault, address indexed token, uint256 amount)
func (_LidoStaking *LidoStakingFilterer) WatchRecoverToVault(opts *bind.WatchOpts, sink chan<- *LidoStakingRecoverToVault, vault []common.Address, token []common.Address) (event.Subscription, error) {

	var vaultRule []interface{}
	for _, vaultItem := range vault {
		vaultRule = append(vaultRule, vaultItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "RecoverToVault", vaultRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingRecoverToVault)
				if err := _LidoStaking.contract.UnpackLog(event, "RecoverToVault", log); err != nil {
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

// ParseRecoverToVault is a log parse operation binding the contract event 0x596caf56044b55fb8c4ca640089bbc2b63cae3e978b851f5745cbb7c5b288e02.
//
// Solidity: event RecoverToVault(address indexed vault, address indexed token, uint256 amount)
func (_LidoStaking *LidoStakingFilterer) ParseRecoverToVault(log types.Log) (*LidoStakingRecoverToVault, error) {
	event := new(LidoStakingRecoverToVault)
	if err := _LidoStaking.contract.UnpackLog(event, "RecoverToVault", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingResumedIterator is returned from FilterResumed and is used to iterate over the raw logs and unpacked data for Resumed events raised by the LidoStaking contract.
type LidoStakingResumedIterator struct {
	Event *LidoStakingResumed // Event containing the contract specifics and raw log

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
func (it *LidoStakingResumedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingResumed)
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
		it.Event = new(LidoStakingResumed)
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
func (it *LidoStakingResumedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingResumedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingResumed represents a Resumed event raised by the LidoStaking contract.
type LidoStakingResumed struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterResumed is a free log retrieval operation binding the contract event 0x62451d457bc659158be6e6247f56ec1df424a5c7597f71c20c2bc44e0965c8f9.
//
// Solidity: event Resumed()
func (_LidoStaking *LidoStakingFilterer) FilterResumed(opts *bind.FilterOpts) (*LidoStakingResumedIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "Resumed")
	if err != nil {
		return nil, err
	}
	return &LidoStakingResumedIterator{contract: _LidoStaking.contract, event: "Resumed", logs: logs, sub: sub}, nil
}

// WatchResumed is a free log subscription operation binding the contract event 0x62451d457bc659158be6e6247f56ec1df424a5c7597f71c20c2bc44e0965c8f9.
//
// Solidity: event Resumed()
func (_LidoStaking *LidoStakingFilterer) WatchResumed(opts *bind.WatchOpts, sink chan<- *LidoStakingResumed) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "Resumed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingResumed)
				if err := _LidoStaking.contract.UnpackLog(event, "Resumed", log); err != nil {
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

// ParseResumed is a log parse operation binding the contract event 0x62451d457bc659158be6e6247f56ec1df424a5c7597f71c20c2bc44e0965c8f9.
//
// Solidity: event Resumed()
func (_LidoStaking *LidoStakingFilterer) ParseResumed(log types.Log) (*LidoStakingResumed, error) {
	event := new(LidoStakingResumed)
	if err := _LidoStaking.contract.UnpackLog(event, "Resumed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingScriptResultIterator is returned from FilterScriptResult and is used to iterate over the raw logs and unpacked data for ScriptResult events raised by the LidoStaking contract.
type LidoStakingScriptResultIterator struct {
	Event *LidoStakingScriptResult // Event containing the contract specifics and raw log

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
func (it *LidoStakingScriptResultIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingScriptResult)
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
		it.Event = new(LidoStakingScriptResult)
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
func (it *LidoStakingScriptResultIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingScriptResultIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingScriptResult represents a ScriptResult event raised by the LidoStaking contract.
type LidoStakingScriptResult struct {
	Executor   common.Address
	Script     []byte
	Input      []byte
	ReturnData []byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterScriptResult is a free log retrieval operation binding the contract event 0x5229a5dba83a54ae8cb5b51bdd6de9474cacbe9dd332f5185f3a4f4f2e3f4ad9.
//
// Solidity: event ScriptResult(address indexed executor, bytes script, bytes input, bytes returnData)
func (_LidoStaking *LidoStakingFilterer) FilterScriptResult(opts *bind.FilterOpts, executor []common.Address) (*LidoStakingScriptResultIterator, error) {

	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "ScriptResult", executorRule)
	if err != nil {
		return nil, err
	}
	return &LidoStakingScriptResultIterator{contract: _LidoStaking.contract, event: "ScriptResult", logs: logs, sub: sub}, nil
}

// WatchScriptResult is a free log subscription operation binding the contract event 0x5229a5dba83a54ae8cb5b51bdd6de9474cacbe9dd332f5185f3a4f4f2e3f4ad9.
//
// Solidity: event ScriptResult(address indexed executor, bytes script, bytes input, bytes returnData)
func (_LidoStaking *LidoStakingFilterer) WatchScriptResult(opts *bind.WatchOpts, sink chan<- *LidoStakingScriptResult, executor []common.Address) (event.Subscription, error) {

	var executorRule []interface{}
	for _, executorItem := range executor {
		executorRule = append(executorRule, executorItem)
	}

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "ScriptResult", executorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingScriptResult)
				if err := _LidoStaking.contract.UnpackLog(event, "ScriptResult", log); err != nil {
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

// ParseScriptResult is a log parse operation binding the contract event 0x5229a5dba83a54ae8cb5b51bdd6de9474cacbe9dd332f5185f3a4f4f2e3f4ad9.
//
// Solidity: event ScriptResult(address indexed executor, bytes script, bytes input, bytes returnData)
func (_LidoStaking *LidoStakingFilterer) ParseScriptResult(log types.Log) (*LidoStakingScriptResult, error) {
	event := new(LidoStakingScriptResult)
	if err := _LidoStaking.contract.UnpackLog(event, "ScriptResult", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingSharesBurntIterator is returned from FilterSharesBurnt and is used to iterate over the raw logs and unpacked data for SharesBurnt events raised by the LidoStaking contract.
type LidoStakingSharesBurntIterator struct {
	Event *LidoStakingSharesBurnt // Event containing the contract specifics and raw log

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
func (it *LidoStakingSharesBurntIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingSharesBurnt)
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
		it.Event = new(LidoStakingSharesBurnt)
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
func (it *LidoStakingSharesBurntIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingSharesBurntIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingSharesBurnt represents a SharesBurnt event raised by the LidoStaking contract.
type LidoStakingSharesBurnt struct {
	Account               common.Address
	PreRebaseTokenAmount  *big.Int
	PostRebaseTokenAmount *big.Int
	SharesAmount          *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterSharesBurnt is a free log retrieval operation binding the contract event 0x8b2a1e1ad5e0578c3dd82494156e985dade827a87c573b5c1c7716a32162ad64.
//
// Solidity: event SharesBurnt(address indexed account, uint256 preRebaseTokenAmount, uint256 postRebaseTokenAmount, uint256 sharesAmount)
func (_LidoStaking *LidoStakingFilterer) FilterSharesBurnt(opts *bind.FilterOpts, account []common.Address) (*LidoStakingSharesBurntIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "SharesBurnt", accountRule)
	if err != nil {
		return nil, err
	}
	return &LidoStakingSharesBurntIterator{contract: _LidoStaking.contract, event: "SharesBurnt", logs: logs, sub: sub}, nil
}

// WatchSharesBurnt is a free log subscription operation binding the contract event 0x8b2a1e1ad5e0578c3dd82494156e985dade827a87c573b5c1c7716a32162ad64.
//
// Solidity: event SharesBurnt(address indexed account, uint256 preRebaseTokenAmount, uint256 postRebaseTokenAmount, uint256 sharesAmount)
func (_LidoStaking *LidoStakingFilterer) WatchSharesBurnt(opts *bind.WatchOpts, sink chan<- *LidoStakingSharesBurnt, account []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "SharesBurnt", accountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingSharesBurnt)
				if err := _LidoStaking.contract.UnpackLog(event, "SharesBurnt", log); err != nil {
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

// ParseSharesBurnt is a log parse operation binding the contract event 0x8b2a1e1ad5e0578c3dd82494156e985dade827a87c573b5c1c7716a32162ad64.
//
// Solidity: event SharesBurnt(address indexed account, uint256 preRebaseTokenAmount, uint256 postRebaseTokenAmount, uint256 sharesAmount)
func (_LidoStaking *LidoStakingFilterer) ParseSharesBurnt(log types.Log) (*LidoStakingSharesBurnt, error) {
	event := new(LidoStakingSharesBurnt)
	if err := _LidoStaking.contract.UnpackLog(event, "SharesBurnt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingStakingLimitRemovedIterator is returned from FilterStakingLimitRemoved and is used to iterate over the raw logs and unpacked data for StakingLimitRemoved events raised by the LidoStaking contract.
type LidoStakingStakingLimitRemovedIterator struct {
	Event *LidoStakingStakingLimitRemoved // Event containing the contract specifics and raw log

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
func (it *LidoStakingStakingLimitRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingStakingLimitRemoved)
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
		it.Event = new(LidoStakingStakingLimitRemoved)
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
func (it *LidoStakingStakingLimitRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingStakingLimitRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingStakingLimitRemoved represents a StakingLimitRemoved event raised by the LidoStaking contract.
type LidoStakingStakingLimitRemoved struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterStakingLimitRemoved is a free log retrieval operation binding the contract event 0x9b2a687c198898fcc32a33bbc610d478f177a73ab7352023e6cc1de5bf12a3df.
//
// Solidity: event StakingLimitRemoved()
func (_LidoStaking *LidoStakingFilterer) FilterStakingLimitRemoved(opts *bind.FilterOpts) (*LidoStakingStakingLimitRemovedIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "StakingLimitRemoved")
	if err != nil {
		return nil, err
	}
	return &LidoStakingStakingLimitRemovedIterator{contract: _LidoStaking.contract, event: "StakingLimitRemoved", logs: logs, sub: sub}, nil
}

// WatchStakingLimitRemoved is a free log subscription operation binding the contract event 0x9b2a687c198898fcc32a33bbc610d478f177a73ab7352023e6cc1de5bf12a3df.
//
// Solidity: event StakingLimitRemoved()
func (_LidoStaking *LidoStakingFilterer) WatchStakingLimitRemoved(opts *bind.WatchOpts, sink chan<- *LidoStakingStakingLimitRemoved) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "StakingLimitRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingStakingLimitRemoved)
				if err := _LidoStaking.contract.UnpackLog(event, "StakingLimitRemoved", log); err != nil {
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

// ParseStakingLimitRemoved is a log parse operation binding the contract event 0x9b2a687c198898fcc32a33bbc610d478f177a73ab7352023e6cc1de5bf12a3df.
//
// Solidity: event StakingLimitRemoved()
func (_LidoStaking *LidoStakingFilterer) ParseStakingLimitRemoved(log types.Log) (*LidoStakingStakingLimitRemoved, error) {
	event := new(LidoStakingStakingLimitRemoved)
	if err := _LidoStaking.contract.UnpackLog(event, "StakingLimitRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingStakingLimitSetIterator is returned from FilterStakingLimitSet and is used to iterate over the raw logs and unpacked data for StakingLimitSet events raised by the LidoStaking contract.
type LidoStakingStakingLimitSetIterator struct {
	Event *LidoStakingStakingLimitSet // Event containing the contract specifics and raw log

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
func (it *LidoStakingStakingLimitSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingStakingLimitSet)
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
		it.Event = new(LidoStakingStakingLimitSet)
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
func (it *LidoStakingStakingLimitSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingStakingLimitSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingStakingLimitSet represents a StakingLimitSet event raised by the LidoStaking contract.
type LidoStakingStakingLimitSet struct {
	MaxStakeLimit              *big.Int
	StakeLimitIncreasePerBlock *big.Int
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterStakingLimitSet is a free log retrieval operation binding the contract event 0xce9fddf6179affa1ea7bf36d80a6bf0284e0f3b91f4b2fa6eea2af923e7fac2d.
//
// Solidity: event StakingLimitSet(uint256 maxStakeLimit, uint256 stakeLimitIncreasePerBlock)
func (_LidoStaking *LidoStakingFilterer) FilterStakingLimitSet(opts *bind.FilterOpts) (*LidoStakingStakingLimitSetIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "StakingLimitSet")
	if err != nil {
		return nil, err
	}
	return &LidoStakingStakingLimitSetIterator{contract: _LidoStaking.contract, event: "StakingLimitSet", logs: logs, sub: sub}, nil
}

// WatchStakingLimitSet is a free log subscription operation binding the contract event 0xce9fddf6179affa1ea7bf36d80a6bf0284e0f3b91f4b2fa6eea2af923e7fac2d.
//
// Solidity: event StakingLimitSet(uint256 maxStakeLimit, uint256 stakeLimitIncreasePerBlock)
func (_LidoStaking *LidoStakingFilterer) WatchStakingLimitSet(opts *bind.WatchOpts, sink chan<- *LidoStakingStakingLimitSet) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "StakingLimitSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingStakingLimitSet)
				if err := _LidoStaking.contract.UnpackLog(event, "StakingLimitSet", log); err != nil {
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

// ParseStakingLimitSet is a log parse operation binding the contract event 0xce9fddf6179affa1ea7bf36d80a6bf0284e0f3b91f4b2fa6eea2af923e7fac2d.
//
// Solidity: event StakingLimitSet(uint256 maxStakeLimit, uint256 stakeLimitIncreasePerBlock)
func (_LidoStaking *LidoStakingFilterer) ParseStakingLimitSet(log types.Log) (*LidoStakingStakingLimitSet, error) {
	event := new(LidoStakingStakingLimitSet)
	if err := _LidoStaking.contract.UnpackLog(event, "StakingLimitSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingStakingPausedIterator is returned from FilterStakingPaused and is used to iterate over the raw logs and unpacked data for StakingPaused events raised by the LidoStaking contract.
type LidoStakingStakingPausedIterator struct {
	Event *LidoStakingStakingPaused // Event containing the contract specifics and raw log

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
func (it *LidoStakingStakingPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingStakingPaused)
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
		it.Event = new(LidoStakingStakingPaused)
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
func (it *LidoStakingStakingPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingStakingPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingStakingPaused represents a StakingPaused event raised by the LidoStaking contract.
type LidoStakingStakingPaused struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterStakingPaused is a free log retrieval operation binding the contract event 0x26d1807b479eaba249c1214b82e4b65bbb0cc73ee8a17901324b1ef1b5904e49.
//
// Solidity: event StakingPaused()
func (_LidoStaking *LidoStakingFilterer) FilterStakingPaused(opts *bind.FilterOpts) (*LidoStakingStakingPausedIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "StakingPaused")
	if err != nil {
		return nil, err
	}
	return &LidoStakingStakingPausedIterator{contract: _LidoStaking.contract, event: "StakingPaused", logs: logs, sub: sub}, nil
}

// WatchStakingPaused is a free log subscription operation binding the contract event 0x26d1807b479eaba249c1214b82e4b65bbb0cc73ee8a17901324b1ef1b5904e49.
//
// Solidity: event StakingPaused()
func (_LidoStaking *LidoStakingFilterer) WatchStakingPaused(opts *bind.WatchOpts, sink chan<- *LidoStakingStakingPaused) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "StakingPaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingStakingPaused)
				if err := _LidoStaking.contract.UnpackLog(event, "StakingPaused", log); err != nil {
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

// ParseStakingPaused is a log parse operation binding the contract event 0x26d1807b479eaba249c1214b82e4b65bbb0cc73ee8a17901324b1ef1b5904e49.
//
// Solidity: event StakingPaused()
func (_LidoStaking *LidoStakingFilterer) ParseStakingPaused(log types.Log) (*LidoStakingStakingPaused, error) {
	event := new(LidoStakingStakingPaused)
	if err := _LidoStaking.contract.UnpackLog(event, "StakingPaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingStakingResumedIterator is returned from FilterStakingResumed and is used to iterate over the raw logs and unpacked data for StakingResumed events raised by the LidoStaking contract.
type LidoStakingStakingResumedIterator struct {
	Event *LidoStakingStakingResumed // Event containing the contract specifics and raw log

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
func (it *LidoStakingStakingResumedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingStakingResumed)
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
		it.Event = new(LidoStakingStakingResumed)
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
func (it *LidoStakingStakingResumedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingStakingResumedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingStakingResumed represents a StakingResumed event raised by the LidoStaking contract.
type LidoStakingStakingResumed struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterStakingResumed is a free log retrieval operation binding the contract event 0xedaeeae9aed70c4545d3ab0065713261c9cee8d6cf5c8b07f52f0a65fd91efda.
//
// Solidity: event StakingResumed()
func (_LidoStaking *LidoStakingFilterer) FilterStakingResumed(opts *bind.FilterOpts) (*LidoStakingStakingResumedIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "StakingResumed")
	if err != nil {
		return nil, err
	}
	return &LidoStakingStakingResumedIterator{contract: _LidoStaking.contract, event: "StakingResumed", logs: logs, sub: sub}, nil
}

// WatchStakingResumed is a free log subscription operation binding the contract event 0xedaeeae9aed70c4545d3ab0065713261c9cee8d6cf5c8b07f52f0a65fd91efda.
//
// Solidity: event StakingResumed()
func (_LidoStaking *LidoStakingFilterer) WatchStakingResumed(opts *bind.WatchOpts, sink chan<- *LidoStakingStakingResumed) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "StakingResumed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingStakingResumed)
				if err := _LidoStaking.contract.UnpackLog(event, "StakingResumed", log); err != nil {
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

// ParseStakingResumed is a log parse operation binding the contract event 0xedaeeae9aed70c4545d3ab0065713261c9cee8d6cf5c8b07f52f0a65fd91efda.
//
// Solidity: event StakingResumed()
func (_LidoStaking *LidoStakingFilterer) ParseStakingResumed(log types.Log) (*LidoStakingStakingResumed, error) {
	event := new(LidoStakingStakingResumed)
	if err := _LidoStaking.contract.UnpackLog(event, "StakingResumed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingStoppedIterator is returned from FilterStopped and is used to iterate over the raw logs and unpacked data for Stopped events raised by the LidoStaking contract.
type LidoStakingStoppedIterator struct {
	Event *LidoStakingStopped // Event containing the contract specifics and raw log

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
func (it *LidoStakingStoppedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingStopped)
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
		it.Event = new(LidoStakingStopped)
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
func (it *LidoStakingStoppedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingStoppedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingStopped represents a Stopped event raised by the LidoStaking contract.
type LidoStakingStopped struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterStopped is a free log retrieval operation binding the contract event 0x7acc84e34091ae817647a4c49116f5cc07f319078ba80f8f5fde37ea7e25cbd6.
//
// Solidity: event Stopped()
func (_LidoStaking *LidoStakingFilterer) FilterStopped(opts *bind.FilterOpts) (*LidoStakingStoppedIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "Stopped")
	if err != nil {
		return nil, err
	}
	return &LidoStakingStoppedIterator{contract: _LidoStaking.contract, event: "Stopped", logs: logs, sub: sub}, nil
}

// WatchStopped is a free log subscription operation binding the contract event 0x7acc84e34091ae817647a4c49116f5cc07f319078ba80f8f5fde37ea7e25cbd6.
//
// Solidity: event Stopped()
func (_LidoStaking *LidoStakingFilterer) WatchStopped(opts *bind.WatchOpts, sink chan<- *LidoStakingStopped) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "Stopped")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingStopped)
				if err := _LidoStaking.contract.UnpackLog(event, "Stopped", log); err != nil {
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

// ParseStopped is a log parse operation binding the contract event 0x7acc84e34091ae817647a4c49116f5cc07f319078ba80f8f5fde37ea7e25cbd6.
//
// Solidity: event Stopped()
func (_LidoStaking *LidoStakingFilterer) ParseStopped(log types.Log) (*LidoStakingStopped, error) {
	event := new(LidoStakingStopped)
	if err := _LidoStaking.contract.UnpackLog(event, "Stopped", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingSubmittedIterator is returned from FilterSubmitted and is used to iterate over the raw logs and unpacked data for Submitted events raised by the LidoStaking contract.
type LidoStakingSubmittedIterator struct {
	Event *LidoStakingSubmitted // Event containing the contract specifics and raw log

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
func (it *LidoStakingSubmittedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingSubmitted)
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
		it.Event = new(LidoStakingSubmitted)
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
func (it *LidoStakingSubmittedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingSubmittedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingSubmitted represents a Submitted event raised by the LidoStaking contract.
type LidoStakingSubmitted struct {
	Sender   common.Address
	Amount   *big.Int
	Referral common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSubmitted is a free log retrieval operation binding the contract event 0x96a25c8ce0baabc1fdefd93e9ed25d8e092a3332f3aa9a41722b5697231d1d1a.
//
// Solidity: event Submitted(address indexed sender, uint256 amount, address referral)
func (_LidoStaking *LidoStakingFilterer) FilterSubmitted(opts *bind.FilterOpts, sender []common.Address) (*LidoStakingSubmittedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "Submitted", senderRule)
	if err != nil {
		return nil, err
	}
	return &LidoStakingSubmittedIterator{contract: _LidoStaking.contract, event: "Submitted", logs: logs, sub: sub}, nil
}

// WatchSubmitted is a free log subscription operation binding the contract event 0x96a25c8ce0baabc1fdefd93e9ed25d8e092a3332f3aa9a41722b5697231d1d1a.
//
// Solidity: event Submitted(address indexed sender, uint256 amount, address referral)
func (_LidoStaking *LidoStakingFilterer) WatchSubmitted(opts *bind.WatchOpts, sink chan<- *LidoStakingSubmitted, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "Submitted", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingSubmitted)
				if err := _LidoStaking.contract.UnpackLog(event, "Submitted", log); err != nil {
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

// ParseSubmitted is a log parse operation binding the contract event 0x96a25c8ce0baabc1fdefd93e9ed25d8e092a3332f3aa9a41722b5697231d1d1a.
//
// Solidity: event Submitted(address indexed sender, uint256 amount, address referral)
func (_LidoStaking *LidoStakingFilterer) ParseSubmitted(log types.Log) (*LidoStakingSubmitted, error) {
	event := new(LidoStakingSubmitted)
	if err := _LidoStaking.contract.UnpackLog(event, "Submitted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the LidoStaking contract.
type LidoStakingTransferIterator struct {
	Event *LidoStakingTransfer // Event containing the contract specifics and raw log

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
func (it *LidoStakingTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingTransfer)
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
		it.Event = new(LidoStakingTransfer)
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
func (it *LidoStakingTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingTransfer represents a Transfer event raised by the LidoStaking contract.
type LidoStakingTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_LidoStaking *LidoStakingFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*LidoStakingTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &LidoStakingTransferIterator{contract: _LidoStaking.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_LidoStaking *LidoStakingFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *LidoStakingTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingTransfer)
				if err := _LidoStaking.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_LidoStaking *LidoStakingFilterer) ParseTransfer(log types.Log) (*LidoStakingTransfer, error) {
	event := new(LidoStakingTransfer)
	if err := _LidoStaking.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingTransferSharesIterator is returned from FilterTransferShares and is used to iterate over the raw logs and unpacked data for TransferShares events raised by the LidoStaking contract.
type LidoStakingTransferSharesIterator struct {
	Event *LidoStakingTransferShares // Event containing the contract specifics and raw log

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
func (it *LidoStakingTransferSharesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingTransferShares)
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
		it.Event = new(LidoStakingTransferShares)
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
func (it *LidoStakingTransferSharesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingTransferSharesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingTransferShares represents a TransferShares event raised by the LidoStaking contract.
type LidoStakingTransferShares struct {
	From        common.Address
	To          common.Address
	SharesValue *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterTransferShares is a free log retrieval operation binding the contract event 0x9d9c909296d9c674451c0c24f02cb64981eb3b727f99865939192f880a755dcb.
//
// Solidity: event TransferShares(address indexed from, address indexed to, uint256 sharesValue)
func (_LidoStaking *LidoStakingFilterer) FilterTransferShares(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*LidoStakingTransferSharesIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "TransferShares", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &LidoStakingTransferSharesIterator{contract: _LidoStaking.contract, event: "TransferShares", logs: logs, sub: sub}, nil
}

// WatchTransferShares is a free log subscription operation binding the contract event 0x9d9c909296d9c674451c0c24f02cb64981eb3b727f99865939192f880a755dcb.
//
// Solidity: event TransferShares(address indexed from, address indexed to, uint256 sharesValue)
func (_LidoStaking *LidoStakingFilterer) WatchTransferShares(opts *bind.WatchOpts, sink chan<- *LidoStakingTransferShares, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "TransferShares", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingTransferShares)
				if err := _LidoStaking.contract.UnpackLog(event, "TransferShares", log); err != nil {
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

// ParseTransferShares is a log parse operation binding the contract event 0x9d9c909296d9c674451c0c24f02cb64981eb3b727f99865939192f880a755dcb.
//
// Solidity: event TransferShares(address indexed from, address indexed to, uint256 sharesValue)
func (_LidoStaking *LidoStakingFilterer) ParseTransferShares(log types.Log) (*LidoStakingTransferShares, error) {
	event := new(LidoStakingTransferShares)
	if err := _LidoStaking.contract.UnpackLog(event, "TransferShares", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingUnbufferedIterator is returned from FilterUnbuffered and is used to iterate over the raw logs and unpacked data for Unbuffered events raised by the LidoStaking contract.
type LidoStakingUnbufferedIterator struct {
	Event *LidoStakingUnbuffered // Event containing the contract specifics and raw log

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
func (it *LidoStakingUnbufferedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingUnbuffered)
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
		it.Event = new(LidoStakingUnbuffered)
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
func (it *LidoStakingUnbufferedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingUnbufferedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingUnbuffered represents a Unbuffered event raised by the LidoStaking contract.
type LidoStakingUnbuffered struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterUnbuffered is a free log retrieval operation binding the contract event 0x76a397bea5768d4fca97ef47792796e35f98dc81b16c1de84e28a818e1f97108.
//
// Solidity: event Unbuffered(uint256 amount)
func (_LidoStaking *LidoStakingFilterer) FilterUnbuffered(opts *bind.FilterOpts) (*LidoStakingUnbufferedIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "Unbuffered")
	if err != nil {
		return nil, err
	}
	return &LidoStakingUnbufferedIterator{contract: _LidoStaking.contract, event: "Unbuffered", logs: logs, sub: sub}, nil
}

// WatchUnbuffered is a free log subscription operation binding the contract event 0x76a397bea5768d4fca97ef47792796e35f98dc81b16c1de84e28a818e1f97108.
//
// Solidity: event Unbuffered(uint256 amount)
func (_LidoStaking *LidoStakingFilterer) WatchUnbuffered(opts *bind.WatchOpts, sink chan<- *LidoStakingUnbuffered) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "Unbuffered")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingUnbuffered)
				if err := _LidoStaking.contract.UnpackLog(event, "Unbuffered", log); err != nil {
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

// ParseUnbuffered is a log parse operation binding the contract event 0x76a397bea5768d4fca97ef47792796e35f98dc81b16c1de84e28a818e1f97108.
//
// Solidity: event Unbuffered(uint256 amount)
func (_LidoStaking *LidoStakingFilterer) ParseUnbuffered(log types.Log) (*LidoStakingUnbuffered, error) {
	event := new(LidoStakingUnbuffered)
	if err := _LidoStaking.contract.UnpackLog(event, "Unbuffered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingWithdrawalIterator is returned from FilterWithdrawal and is used to iterate over the raw logs and unpacked data for Withdrawal events raised by the LidoStaking contract.
type LidoStakingWithdrawalIterator struct {
	Event *LidoStakingWithdrawal // Event containing the contract specifics and raw log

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
func (it *LidoStakingWithdrawalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingWithdrawal)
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
		it.Event = new(LidoStakingWithdrawal)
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
func (it *LidoStakingWithdrawalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingWithdrawalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingWithdrawal represents a Withdrawal event raised by the LidoStaking contract.
type LidoStakingWithdrawal struct {
	Sender         common.Address
	TokenAmount    *big.Int
	SentFromBuffer *big.Int
	PubkeyHash     [32]byte
	EtherAmount    *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterWithdrawal is a free log retrieval operation binding the contract event 0xcf8f72073b13b07fe51690fd7c43414d1a0ef6f21c9896ba1814a08be9bdab3a.
//
// Solidity: event Withdrawal(address indexed sender, uint256 tokenAmount, uint256 sentFromBuffer, bytes32 indexed pubkeyHash, uint256 etherAmount)
func (_LidoStaking *LidoStakingFilterer) FilterWithdrawal(opts *bind.FilterOpts, sender []common.Address, pubkeyHash [][32]byte) (*LidoStakingWithdrawalIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var pubkeyHashRule []interface{}
	for _, pubkeyHashItem := range pubkeyHash {
		pubkeyHashRule = append(pubkeyHashRule, pubkeyHashItem)
	}

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "Withdrawal", senderRule, pubkeyHashRule)
	if err != nil {
		return nil, err
	}
	return &LidoStakingWithdrawalIterator{contract: _LidoStaking.contract, event: "Withdrawal", logs: logs, sub: sub}, nil
}

// WatchWithdrawal is a free log subscription operation binding the contract event 0xcf8f72073b13b07fe51690fd7c43414d1a0ef6f21c9896ba1814a08be9bdab3a.
//
// Solidity: event Withdrawal(address indexed sender, uint256 tokenAmount, uint256 sentFromBuffer, bytes32 indexed pubkeyHash, uint256 etherAmount)
func (_LidoStaking *LidoStakingFilterer) WatchWithdrawal(opts *bind.WatchOpts, sink chan<- *LidoStakingWithdrawal, sender []common.Address, pubkeyHash [][32]byte) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	var pubkeyHashRule []interface{}
	for _, pubkeyHashItem := range pubkeyHash {
		pubkeyHashRule = append(pubkeyHashRule, pubkeyHashItem)
	}

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "Withdrawal", senderRule, pubkeyHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingWithdrawal)
				if err := _LidoStaking.contract.UnpackLog(event, "Withdrawal", log); err != nil {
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

// ParseWithdrawal is a log parse operation binding the contract event 0xcf8f72073b13b07fe51690fd7c43414d1a0ef6f21c9896ba1814a08be9bdab3a.
//
// Solidity: event Withdrawal(address indexed sender, uint256 tokenAmount, uint256 sentFromBuffer, bytes32 indexed pubkeyHash, uint256 etherAmount)
func (_LidoStaking *LidoStakingFilterer) ParseWithdrawal(log types.Log) (*LidoStakingWithdrawal, error) {
	event := new(LidoStakingWithdrawal)
	if err := _LidoStaking.contract.UnpackLog(event, "Withdrawal", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoStakingWithdrawalCredentialsSetIterator is returned from FilterWithdrawalCredentialsSet and is used to iterate over the raw logs and unpacked data for WithdrawalCredentialsSet events raised by the LidoStaking contract.
type LidoStakingWithdrawalCredentialsSetIterator struct {
	Event *LidoStakingWithdrawalCredentialsSet // Event containing the contract specifics and raw log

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
func (it *LidoStakingWithdrawalCredentialsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoStakingWithdrawalCredentialsSet)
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
		it.Event = new(LidoStakingWithdrawalCredentialsSet)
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
func (it *LidoStakingWithdrawalCredentialsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoStakingWithdrawalCredentialsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoStakingWithdrawalCredentialsSet represents a WithdrawalCredentialsSet event raised by the LidoStaking contract.
type LidoStakingWithdrawalCredentialsSet struct {
	WithdrawalCredentials [32]byte
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterWithdrawalCredentialsSet is a free log retrieval operation binding the contract event 0x13eb80e900aa05a2696d50d5de33ef631c73493c4921da233b17335ff6b7b114.
//
// Solidity: event WithdrawalCredentialsSet(bytes32 withdrawalCredentials)
func (_LidoStaking *LidoStakingFilterer) FilterWithdrawalCredentialsSet(opts *bind.FilterOpts) (*LidoStakingWithdrawalCredentialsSetIterator, error) {

	logs, sub, err := _LidoStaking.contract.FilterLogs(opts, "WithdrawalCredentialsSet")
	if err != nil {
		return nil, err
	}
	return &LidoStakingWithdrawalCredentialsSetIterator{contract: _LidoStaking.contract, event: "WithdrawalCredentialsSet", logs: logs, sub: sub}, nil
}

// WatchWithdrawalCredentialsSet is a free log subscription operation binding the contract event 0x13eb80e900aa05a2696d50d5de33ef631c73493c4921da233b17335ff6b7b114.
//
// Solidity: event WithdrawalCredentialsSet(bytes32 withdrawalCredentials)
func (_LidoStaking *LidoStakingFilterer) WatchWithdrawalCredentialsSet(opts *bind.WatchOpts, sink chan<- *LidoStakingWithdrawalCredentialsSet) (event.Subscription, error) {

	logs, sub, err := _LidoStaking.contract.WatchLogs(opts, "WithdrawalCredentialsSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoStakingWithdrawalCredentialsSet)
				if err := _LidoStaking.contract.UnpackLog(event, "WithdrawalCredentialsSet", log); err != nil {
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

// ParseWithdrawalCredentialsSet is a log parse operation binding the contract event 0x13eb80e900aa05a2696d50d5de33ef631c73493c4921da233b17335ff6b7b114.
//
// Solidity: event WithdrawalCredentialsSet(bytes32 withdrawalCredentials)
func (_LidoStaking *LidoStakingFilterer) ParseWithdrawalCredentialsSet(log types.Log) (*LidoStakingWithdrawalCredentialsSet, error) {
	event := new(LidoStakingWithdrawalCredentialsSet)
	if err := _LidoStaking.contract.UnpackLog(event, "WithdrawalCredentialsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
