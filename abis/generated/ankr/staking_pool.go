// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package ankr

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

// AnkrStakingPoolMetaData contains all meta data concerning the AnkrStakingPool contract.
var AnkrStakingPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"Delegate_InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Delegation_AmountTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FlashUnstakeFeeCollected_ClaimFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FlashUnstakeFee_WrongValue\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Redelegate_EqualValidators\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Redelegate_WrongRelegateFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Swap_ExceedFlashPoolCapacity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Swap_Failed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Swap_InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Swap_MinAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Treasury_ZeroAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Undelegate_InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Validator_AlreadyExists\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Validator_NotDelegatedTo\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Validator_NotExists\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Validator_NotValidator\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Validator_ZeroAddress\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"prevValue\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newValue\",\"type\":\"address\"}],\"name\":\"BearingTokenChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"prevValue\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newValue\",\"type\":\"address\"}],\"name\":\"CertificateTokenChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rewards\",\"type\":\"uint256\"}],\"name\":\"DailyRewardsClaimed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Delegated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"prevValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"DistributeGasLimitChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"FlashFeeAmount\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"FlashPoolMinCapacityChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"FlashUnstakeFeeChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"claimerAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"FlashUnstakeFeeCollectedClaimed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiverAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"ImmediatelyDistributed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"ManualClaimExpected\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"id\",\"type\":\"uint256\"}],\"name\":\"ManualDistributeExpected\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"prevValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"MinimumStakeChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"prevValue\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"MinimumUnstakeChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldValue\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newValue\",\"type\":\"address\"}],\"name\":\"PartnersContractChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"ownerAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiverAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"PendingUnstake\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Received\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"validatorSrc\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"validatorDst\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Redelegated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"code\",\"type\":\"bytes32\"}],\"name\":\"ReferralCode\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiverAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"RewardsClaimed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"claimers\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"}],\"name\":\"RewardsDistributed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"isRebasing\",\"type\":\"bool\"}],\"name\":\"Staked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldValue\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newValue\",\"type\":\"address\"}],\"name\":\"StakingContractChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Undelegated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"UndelegatedWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"ownerAddress\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiverAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"bool\",\"name\":\"isRebasing\",\"type\":\"bool\"}],\"name\":\"Unstaked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"name\":\"ValidatorAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"name\":\"ValidatorRemoved\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"name\":\"addValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"validatorAddresses\",\"type\":\"address[]\"}],\"name\":\"addValidators\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimDailyRewards\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"claimFlashUnstakeFeeCollected\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiverAddress\",\"type\":\"address\"}],\"name\":\"claimManually\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"validator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"delegateVotePower\",\"type\":\"bool\"}],\"name\":\"delegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"distributePendingRewards\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getClaimableUndelegateRequests\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getDistributeGasLimit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFlashPoolCapacity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFlashPoolMinCapacity\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFlashUnstakeCollectedFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFlashUnstakeFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"}],\"name\":\"getForManualClaimOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getFreeBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinStake\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMinUnstake\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"}],\"name\":\"getPendingRequestsOf\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"}],\"name\":\"getPendingUnstakesOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"getRedelegationFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getStashedForManualClaims\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getSupportedValidators\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTokens\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalDelegated\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalPendingUnstakes\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIEarnConfig\",\"name\":\"earnConfig\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"distributeGasLimit\",\"type\":\"uint256\"},{\"internalType\":\"contractIStakingContract\",\"name\":\"stakingContract\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"isAbleToUnstake\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"}],\"name\":\"isMarkedForManualClaim\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"validators\",\"type\":\"address[]\"}],\"name\":\"migrationUndelegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"migrationWithdraw\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"partnersContract\",\"outputs\":[{\"internalType\":\"contractIPartners\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingUndelegated\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"validatorSrc\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"validatorDst\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"delegateVotePower\",\"type\":\"bool\"}],\"name\":\"redelegate\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"name\":\"removeValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newValue\",\"type\":\"address\"}],\"name\":\"setBearingToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newValue\",\"type\":\"address\"}],\"name\":\"setCertificateToken\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"setDistributeGasLimit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"setFlashPoolMinCapacity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"setFlashUnstakeFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"setMinimumStake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newValue\",\"type\":\"uint256\"}],\"name\":\"setMinimumUnstake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeBonds\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"code\",\"type\":\"bytes32\"}],\"name\":\"stakeBondsWithCode\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeCerts\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"code\",\"type\":\"bytes32\"}],\"name\":\"stakeCertsWithCode\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakingHub\",\"outputs\":[{\"internalType\":\"contractIStakeHub\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiverAddress\",\"type\":\"address\"}],\"name\":\"swap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"validator\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"undelegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unstakeBonds\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiverAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"unstakeBondsFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"unstakeCerts\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiverAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"unstakeCertsFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"validators\",\"type\":\"address[]\"}],\"name\":\"withdrawAndDistributePendingRewards\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"validators\",\"type\":\"address[]\"}],\"name\":\"withdrawUndelegated\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// AnkrStakingPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use AnkrStakingPoolMetaData.ABI instead.
var AnkrStakingPoolABI = AnkrStakingPoolMetaData.ABI

// AnkrStakingPool is an auto generated Go binding around an Ethereum contract.
type AnkrStakingPool struct {
	AnkrStakingPoolCaller     // Read-only binding to the contract
	AnkrStakingPoolTransactor // Write-only binding to the contract
	AnkrStakingPoolFilterer   // Log filterer for contract events
}

// AnkrStakingPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type AnkrStakingPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AnkrStakingPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AnkrStakingPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AnkrStakingPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AnkrStakingPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AnkrStakingPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AnkrStakingPoolSession struct {
	Contract     *AnkrStakingPool  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AnkrStakingPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AnkrStakingPoolCallerSession struct {
	Contract *AnkrStakingPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// AnkrStakingPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AnkrStakingPoolTransactorSession struct {
	Contract     *AnkrStakingPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// AnkrStakingPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type AnkrStakingPoolRaw struct {
	Contract *AnkrStakingPool // Generic contract binding to access the raw methods on
}

// AnkrStakingPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AnkrStakingPoolCallerRaw struct {
	Contract *AnkrStakingPoolCaller // Generic read-only contract binding to access the raw methods on
}

// AnkrStakingPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AnkrStakingPoolTransactorRaw struct {
	Contract *AnkrStakingPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAnkrStakingPool creates a new instance of AnkrStakingPool, bound to a specific deployed contract.
func NewAnkrStakingPool(address common.Address, backend bind.ContractBackend) (*AnkrStakingPool, error) {
	contract, err := bindAnkrStakingPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPool{AnkrStakingPoolCaller: AnkrStakingPoolCaller{contract: contract}, AnkrStakingPoolTransactor: AnkrStakingPoolTransactor{contract: contract}, AnkrStakingPoolFilterer: AnkrStakingPoolFilterer{contract: contract}}, nil
}

// NewAnkrStakingPoolCaller creates a new read-only instance of AnkrStakingPool, bound to a specific deployed contract.
func NewAnkrStakingPoolCaller(address common.Address, caller bind.ContractCaller) (*AnkrStakingPoolCaller, error) {
	contract, err := bindAnkrStakingPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolCaller{contract: contract}, nil
}

// NewAnkrStakingPoolTransactor creates a new write-only instance of AnkrStakingPool, bound to a specific deployed contract.
func NewAnkrStakingPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*AnkrStakingPoolTransactor, error) {
	contract, err := bindAnkrStakingPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolTransactor{contract: contract}, nil
}

// NewAnkrStakingPoolFilterer creates a new log filterer instance of AnkrStakingPool, bound to a specific deployed contract.
func NewAnkrStakingPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*AnkrStakingPoolFilterer, error) {
	contract, err := bindAnkrStakingPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolFilterer{contract: contract}, nil
}

// bindAnkrStakingPool binds a generic wrapper to an already deployed contract.
func bindAnkrStakingPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AnkrStakingPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AnkrStakingPool *AnkrStakingPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AnkrStakingPool.Contract.AnkrStakingPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AnkrStakingPool *AnkrStakingPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.AnkrStakingPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AnkrStakingPool *AnkrStakingPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.AnkrStakingPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AnkrStakingPool *AnkrStakingPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AnkrStakingPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AnkrStakingPool *AnkrStakingPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AnkrStakingPool *AnkrStakingPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.contract.Transact(opts, method, params...)
}

// GetClaimableUndelegateRequests is a free data retrieval call binding the contract method 0xe90350d1.
//
// Solidity: function getClaimableUndelegateRequests() view returns(address[], uint256[])
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetClaimableUndelegateRequests(opts *bind.CallOpts) ([]common.Address, []*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getClaimableUndelegateRequests")

	if err != nil {
		return *new([]common.Address), *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	out1 := *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return out0, out1, err

}

// GetClaimableUndelegateRequests is a free data retrieval call binding the contract method 0xe90350d1.
//
// Solidity: function getClaimableUndelegateRequests() view returns(address[], uint256[])
func (_AnkrStakingPool *AnkrStakingPoolSession) GetClaimableUndelegateRequests() ([]common.Address, []*big.Int, error) {
	return _AnkrStakingPool.Contract.GetClaimableUndelegateRequests(&_AnkrStakingPool.CallOpts)
}

// GetClaimableUndelegateRequests is a free data retrieval call binding the contract method 0xe90350d1.
//
// Solidity: function getClaimableUndelegateRequests() view returns(address[], uint256[])
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetClaimableUndelegateRequests() ([]common.Address, []*big.Int, error) {
	return _AnkrStakingPool.Contract.GetClaimableUndelegateRequests(&_AnkrStakingPool.CallOpts)
}

// GetDistributeGasLimit is a free data retrieval call binding the contract method 0xd0652e42.
//
// Solidity: function getDistributeGasLimit() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetDistributeGasLimit(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getDistributeGasLimit")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetDistributeGasLimit is a free data retrieval call binding the contract method 0xd0652e42.
//
// Solidity: function getDistributeGasLimit() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetDistributeGasLimit() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetDistributeGasLimit(&_AnkrStakingPool.CallOpts)
}

// GetDistributeGasLimit is a free data retrieval call binding the contract method 0xd0652e42.
//
// Solidity: function getDistributeGasLimit() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetDistributeGasLimit() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetDistributeGasLimit(&_AnkrStakingPool.CallOpts)
}

// GetFlashPoolCapacity is a free data retrieval call binding the contract method 0xd005dcbd.
//
// Solidity: function getFlashPoolCapacity() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetFlashPoolCapacity(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getFlashPoolCapacity")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFlashPoolCapacity is a free data retrieval call binding the contract method 0xd005dcbd.
//
// Solidity: function getFlashPoolCapacity() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetFlashPoolCapacity() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFlashPoolCapacity(&_AnkrStakingPool.CallOpts)
}

// GetFlashPoolCapacity is a free data retrieval call binding the contract method 0xd005dcbd.
//
// Solidity: function getFlashPoolCapacity() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetFlashPoolCapacity() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFlashPoolCapacity(&_AnkrStakingPool.CallOpts)
}

// GetFlashPoolMinCapacity is a free data retrieval call binding the contract method 0x54f6131d.
//
// Solidity: function getFlashPoolMinCapacity() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetFlashPoolMinCapacity(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getFlashPoolMinCapacity")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFlashPoolMinCapacity is a free data retrieval call binding the contract method 0x54f6131d.
//
// Solidity: function getFlashPoolMinCapacity() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetFlashPoolMinCapacity() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFlashPoolMinCapacity(&_AnkrStakingPool.CallOpts)
}

// GetFlashPoolMinCapacity is a free data retrieval call binding the contract method 0x54f6131d.
//
// Solidity: function getFlashPoolMinCapacity() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetFlashPoolMinCapacity() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFlashPoolMinCapacity(&_AnkrStakingPool.CallOpts)
}

// GetFlashUnstakeCollectedFee is a free data retrieval call binding the contract method 0x110f3d9b.
//
// Solidity: function getFlashUnstakeCollectedFee() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetFlashUnstakeCollectedFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getFlashUnstakeCollectedFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFlashUnstakeCollectedFee is a free data retrieval call binding the contract method 0x110f3d9b.
//
// Solidity: function getFlashUnstakeCollectedFee() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetFlashUnstakeCollectedFee() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFlashUnstakeCollectedFee(&_AnkrStakingPool.CallOpts)
}

// GetFlashUnstakeCollectedFee is a free data retrieval call binding the contract method 0x110f3d9b.
//
// Solidity: function getFlashUnstakeCollectedFee() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetFlashUnstakeCollectedFee() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFlashUnstakeCollectedFee(&_AnkrStakingPool.CallOpts)
}

// GetFlashUnstakeFee is a free data retrieval call binding the contract method 0xcf67fc46.
//
// Solidity: function getFlashUnstakeFee() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetFlashUnstakeFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getFlashUnstakeFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFlashUnstakeFee is a free data retrieval call binding the contract method 0xcf67fc46.
//
// Solidity: function getFlashUnstakeFee() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetFlashUnstakeFee() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFlashUnstakeFee(&_AnkrStakingPool.CallOpts)
}

// GetFlashUnstakeFee is a free data retrieval call binding the contract method 0xcf67fc46.
//
// Solidity: function getFlashUnstakeFee() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetFlashUnstakeFee() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFlashUnstakeFee(&_AnkrStakingPool.CallOpts)
}

// GetForManualClaimOf is a free data retrieval call binding the contract method 0xe97b4d16.
//
// Solidity: function getForManualClaimOf(address claimer) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetForManualClaimOf(opts *bind.CallOpts, claimer common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getForManualClaimOf", claimer)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetForManualClaimOf is a free data retrieval call binding the contract method 0xe97b4d16.
//
// Solidity: function getForManualClaimOf(address claimer) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetForManualClaimOf(claimer common.Address) (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetForManualClaimOf(&_AnkrStakingPool.CallOpts, claimer)
}

// GetForManualClaimOf is a free data retrieval call binding the contract method 0xe97b4d16.
//
// Solidity: function getForManualClaimOf(address claimer) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetForManualClaimOf(claimer common.Address) (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetForManualClaimOf(&_AnkrStakingPool.CallOpts, claimer)
}

// GetFreeBalance is a free data retrieval call binding the contract method 0xe93c4f15.
//
// Solidity: function getFreeBalance() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetFreeBalance(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getFreeBalance")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetFreeBalance is a free data retrieval call binding the contract method 0xe93c4f15.
//
// Solidity: function getFreeBalance() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetFreeBalance() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFreeBalance(&_AnkrStakingPool.CallOpts)
}

// GetFreeBalance is a free data retrieval call binding the contract method 0xe93c4f15.
//
// Solidity: function getFreeBalance() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetFreeBalance() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetFreeBalance(&_AnkrStakingPool.CallOpts)
}

// GetMinStake is a free data retrieval call binding the contract method 0x56a3b5fa.
//
// Solidity: function getMinStake() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetMinStake(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getMinStake")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMinStake is a free data retrieval call binding the contract method 0x56a3b5fa.
//
// Solidity: function getMinStake() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetMinStake() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetMinStake(&_AnkrStakingPool.CallOpts)
}

// GetMinStake is a free data retrieval call binding the contract method 0x56a3b5fa.
//
// Solidity: function getMinStake() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetMinStake() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetMinStake(&_AnkrStakingPool.CallOpts)
}

// GetMinUnstake is a free data retrieval call binding the contract method 0x034c4454.
//
// Solidity: function getMinUnstake() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetMinUnstake(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getMinUnstake")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMinUnstake is a free data retrieval call binding the contract method 0x034c4454.
//
// Solidity: function getMinUnstake() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetMinUnstake() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetMinUnstake(&_AnkrStakingPool.CallOpts)
}

// GetMinUnstake is a free data retrieval call binding the contract method 0x034c4454.
//
// Solidity: function getMinUnstake() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetMinUnstake() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetMinUnstake(&_AnkrStakingPool.CallOpts)
}

// GetPendingRequestsOf is a free data retrieval call binding the contract method 0x01ff923c.
//
// Solidity: function getPendingRequestsOf(address claimer) view returns(uint256[])
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetPendingRequestsOf(opts *bind.CallOpts, claimer common.Address) ([]*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getPendingRequestsOf", claimer)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetPendingRequestsOf is a free data retrieval call binding the contract method 0x01ff923c.
//
// Solidity: function getPendingRequestsOf(address claimer) view returns(uint256[])
func (_AnkrStakingPool *AnkrStakingPoolSession) GetPendingRequestsOf(claimer common.Address) ([]*big.Int, error) {
	return _AnkrStakingPool.Contract.GetPendingRequestsOf(&_AnkrStakingPool.CallOpts, claimer)
}

// GetPendingRequestsOf is a free data retrieval call binding the contract method 0x01ff923c.
//
// Solidity: function getPendingRequestsOf(address claimer) view returns(uint256[])
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetPendingRequestsOf(claimer common.Address) ([]*big.Int, error) {
	return _AnkrStakingPool.Contract.GetPendingRequestsOf(&_AnkrStakingPool.CallOpts, claimer)
}

// GetPendingUnstakesOf is a free data retrieval call binding the contract method 0x46faa33c.
//
// Solidity: function getPendingUnstakesOf(address claimer) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetPendingUnstakesOf(opts *bind.CallOpts, claimer common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getPendingUnstakesOf", claimer)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetPendingUnstakesOf is a free data retrieval call binding the contract method 0x46faa33c.
//
// Solidity: function getPendingUnstakesOf(address claimer) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetPendingUnstakesOf(claimer common.Address) (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetPendingUnstakesOf(&_AnkrStakingPool.CallOpts, claimer)
}

// GetPendingUnstakesOf is a free data retrieval call binding the contract method 0x46faa33c.
//
// Solidity: function getPendingUnstakesOf(address claimer) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetPendingUnstakesOf(claimer common.Address) (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetPendingUnstakesOf(&_AnkrStakingPool.CallOpts, claimer)
}

// GetRatio is a free data retrieval call binding the contract method 0xec1ebd7a.
//
// Solidity: function getRatio() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRatio is a free data retrieval call binding the contract method 0xec1ebd7a.
//
// Solidity: function getRatio() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetRatio() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetRatio(&_AnkrStakingPool.CallOpts)
}

// GetRatio is a free data retrieval call binding the contract method 0xec1ebd7a.
//
// Solidity: function getRatio() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetRatio() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetRatio(&_AnkrStakingPool.CallOpts)
}

// GetRedelegationFee is a free data retrieval call binding the contract method 0x71159c7d.
//
// Solidity: function getRedelegationFee(uint256 amount) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetRedelegationFee(opts *bind.CallOpts, amount *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getRedelegationFee", amount)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRedelegationFee is a free data retrieval call binding the contract method 0x71159c7d.
//
// Solidity: function getRedelegationFee(uint256 amount) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetRedelegationFee(amount *big.Int) (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetRedelegationFee(&_AnkrStakingPool.CallOpts, amount)
}

// GetRedelegationFee is a free data retrieval call binding the contract method 0x71159c7d.
//
// Solidity: function getRedelegationFee(uint256 amount) view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetRedelegationFee(amount *big.Int) (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetRedelegationFee(&_AnkrStakingPool.CallOpts, amount)
}

// GetStashedForManualClaims is a free data retrieval call binding the contract method 0x8c0bfdee.
//
// Solidity: function getStashedForManualClaims() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetStashedForManualClaims(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getStashedForManualClaims")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetStashedForManualClaims is a free data retrieval call binding the contract method 0x8c0bfdee.
//
// Solidity: function getStashedForManualClaims() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetStashedForManualClaims() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetStashedForManualClaims(&_AnkrStakingPool.CallOpts)
}

// GetStashedForManualClaims is a free data retrieval call binding the contract method 0x8c0bfdee.
//
// Solidity: function getStashedForManualClaims() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetStashedForManualClaims() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetStashedForManualClaims(&_AnkrStakingPool.CallOpts)
}

// GetSupportedValidators is a free data retrieval call binding the contract method 0xf49f8630.
//
// Solidity: function getSupportedValidators() view returns(address[])
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetSupportedValidators(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getSupportedValidators")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetSupportedValidators is a free data retrieval call binding the contract method 0xf49f8630.
//
// Solidity: function getSupportedValidators() view returns(address[])
func (_AnkrStakingPool *AnkrStakingPoolSession) GetSupportedValidators() ([]common.Address, error) {
	return _AnkrStakingPool.Contract.GetSupportedValidators(&_AnkrStakingPool.CallOpts)
}

// GetSupportedValidators is a free data retrieval call binding the contract method 0xf49f8630.
//
// Solidity: function getSupportedValidators() view returns(address[])
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetSupportedValidators() ([]common.Address, error) {
	return _AnkrStakingPool.Contract.GetSupportedValidators(&_AnkrStakingPool.CallOpts)
}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address, address)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetTokens(opts *bind.CallOpts) (common.Address, common.Address, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getTokens")

	if err != nil {
		return *new(common.Address), *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	out1 := *abi.ConvertType(out[1], new(common.Address)).(*common.Address)

	return out0, out1, err

}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address, address)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetTokens() (common.Address, common.Address, error) {
	return _AnkrStakingPool.Contract.GetTokens(&_AnkrStakingPool.CallOpts)
}

// GetTokens is a free data retrieval call binding the contract method 0xaa6ca808.
//
// Solidity: function getTokens() view returns(address, address)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetTokens() (common.Address, common.Address, error) {
	return _AnkrStakingPool.Contract.GetTokens(&_AnkrStakingPool.CallOpts)
}

// GetTotalDelegated is a free data retrieval call binding the contract method 0xf2976871.
//
// Solidity: function getTotalDelegated() view returns(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetTotalDelegated(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getTotalDelegated")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalDelegated is a free data retrieval call binding the contract method 0xf2976871.
//
// Solidity: function getTotalDelegated() view returns(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetTotalDelegated() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetTotalDelegated(&_AnkrStakingPool.CallOpts)
}

// GetTotalDelegated is a free data retrieval call binding the contract method 0xf2976871.
//
// Solidity: function getTotalDelegated() view returns(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetTotalDelegated() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetTotalDelegated(&_AnkrStakingPool.CallOpts)
}

// GetTotalPendingUnstakes is a free data retrieval call binding the contract method 0x126d5df6.
//
// Solidity: function getTotalPendingUnstakes() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) GetTotalPendingUnstakes(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "getTotalPendingUnstakes")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalPendingUnstakes is a free data retrieval call binding the contract method 0x126d5df6.
//
// Solidity: function getTotalPendingUnstakes() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) GetTotalPendingUnstakes() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetTotalPendingUnstakes(&_AnkrStakingPool.CallOpts)
}

// GetTotalPendingUnstakes is a free data retrieval call binding the contract method 0x126d5df6.
//
// Solidity: function getTotalPendingUnstakes() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) GetTotalPendingUnstakes() (*big.Int, error) {
	return _AnkrStakingPool.Contract.GetTotalPendingUnstakes(&_AnkrStakingPool.CallOpts)
}

// IsAbleToUnstake is a free data retrieval call binding the contract method 0xa1194f8e.
//
// Solidity: function isAbleToUnstake(uint256 amount) view returns(bool)
func (_AnkrStakingPool *AnkrStakingPoolCaller) IsAbleToUnstake(opts *bind.CallOpts, amount *big.Int) (bool, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "isAbleToUnstake", amount)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAbleToUnstake is a free data retrieval call binding the contract method 0xa1194f8e.
//
// Solidity: function isAbleToUnstake(uint256 amount) view returns(bool)
func (_AnkrStakingPool *AnkrStakingPoolSession) IsAbleToUnstake(amount *big.Int) (bool, error) {
	return _AnkrStakingPool.Contract.IsAbleToUnstake(&_AnkrStakingPool.CallOpts, amount)
}

// IsAbleToUnstake is a free data retrieval call binding the contract method 0xa1194f8e.
//
// Solidity: function isAbleToUnstake(uint256 amount) view returns(bool)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) IsAbleToUnstake(amount *big.Int) (bool, error) {
	return _AnkrStakingPool.Contract.IsAbleToUnstake(&_AnkrStakingPool.CallOpts, amount)
}

// IsMarkedForManualClaim is a free data retrieval call binding the contract method 0xcb1f951b.
//
// Solidity: function isMarkedForManualClaim(address claimer) view returns(bool)
func (_AnkrStakingPool *AnkrStakingPoolCaller) IsMarkedForManualClaim(opts *bind.CallOpts, claimer common.Address) (bool, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "isMarkedForManualClaim", claimer)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsMarkedForManualClaim is a free data retrieval call binding the contract method 0xcb1f951b.
//
// Solidity: function isMarkedForManualClaim(address claimer) view returns(bool)
func (_AnkrStakingPool *AnkrStakingPoolSession) IsMarkedForManualClaim(claimer common.Address) (bool, error) {
	return _AnkrStakingPool.Contract.IsMarkedForManualClaim(&_AnkrStakingPool.CallOpts, claimer)
}

// IsMarkedForManualClaim is a free data retrieval call binding the contract method 0xcb1f951b.
//
// Solidity: function isMarkedForManualClaim(address claimer) view returns(bool)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) IsMarkedForManualClaim(claimer common.Address) (bool, error) {
	return _AnkrStakingPool.Contract.IsMarkedForManualClaim(&_AnkrStakingPool.CallOpts, claimer)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolSession) Owner() (common.Address, error) {
	return _AnkrStakingPool.Contract.Owner(&_AnkrStakingPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) Owner() (common.Address, error) {
	return _AnkrStakingPool.Contract.Owner(&_AnkrStakingPool.CallOpts)
}

// PartnersContract is a free data retrieval call binding the contract method 0x3b9508d0.
//
// Solidity: function partnersContract() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolCaller) PartnersContract(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "partnersContract")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PartnersContract is a free data retrieval call binding the contract method 0x3b9508d0.
//
// Solidity: function partnersContract() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolSession) PartnersContract() (common.Address, error) {
	return _AnkrStakingPool.Contract.PartnersContract(&_AnkrStakingPool.CallOpts)
}

// PartnersContract is a free data retrieval call binding the contract method 0x3b9508d0.
//
// Solidity: function partnersContract() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) PartnersContract() (common.Address, error) {
	return _AnkrStakingPool.Contract.PartnersContract(&_AnkrStakingPool.CallOpts)
}

// PendingUndelegated is a free data retrieval call binding the contract method 0xf3217083.
//
// Solidity: function pendingUndelegated() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCaller) PendingUndelegated(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "pendingUndelegated")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingUndelegated is a free data retrieval call binding the contract method 0xf3217083.
//
// Solidity: function pendingUndelegated() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolSession) PendingUndelegated() (*big.Int, error) {
	return _AnkrStakingPool.Contract.PendingUndelegated(&_AnkrStakingPool.CallOpts)
}

// PendingUndelegated is a free data retrieval call binding the contract method 0xf3217083.
//
// Solidity: function pendingUndelegated() view returns(uint256)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) PendingUndelegated() (*big.Int, error) {
	return _AnkrStakingPool.Contract.PendingUndelegated(&_AnkrStakingPool.CallOpts)
}

// StakingHub is a free data retrieval call binding the contract method 0x4213ec0f.
//
// Solidity: function stakingHub() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolCaller) StakingHub(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AnkrStakingPool.contract.Call(opts, &out, "stakingHub")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakingHub is a free data retrieval call binding the contract method 0x4213ec0f.
//
// Solidity: function stakingHub() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolSession) StakingHub() (common.Address, error) {
	return _AnkrStakingPool.Contract.StakingHub(&_AnkrStakingPool.CallOpts)
}

// StakingHub is a free data retrieval call binding the contract method 0x4213ec0f.
//
// Solidity: function stakingHub() view returns(address)
func (_AnkrStakingPool *AnkrStakingPoolCallerSession) StakingHub() (common.Address, error) {
	return _AnkrStakingPool.Contract.StakingHub(&_AnkrStakingPool.CallOpts)
}

// AddValidator is a paid mutator transaction binding the contract method 0x4d238c8e.
//
// Solidity: function addValidator(address validatorAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) AddValidator(opts *bind.TransactOpts, validatorAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "addValidator", validatorAddress)
}

// AddValidator is a paid mutator transaction binding the contract method 0x4d238c8e.
//
// Solidity: function addValidator(address validatorAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) AddValidator(validatorAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.AddValidator(&_AnkrStakingPool.TransactOpts, validatorAddress)
}

// AddValidator is a paid mutator transaction binding the contract method 0x4d238c8e.
//
// Solidity: function addValidator(address validatorAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) AddValidator(validatorAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.AddValidator(&_AnkrStakingPool.TransactOpts, validatorAddress)
}

// AddValidators is a paid mutator transaction binding the contract method 0x70223952.
//
// Solidity: function addValidators(address[] validatorAddresses) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) AddValidators(opts *bind.TransactOpts, validatorAddresses []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "addValidators", validatorAddresses)
}

// AddValidators is a paid mutator transaction binding the contract method 0x70223952.
//
// Solidity: function addValidators(address[] validatorAddresses) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) AddValidators(validatorAddresses []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.AddValidators(&_AnkrStakingPool.TransactOpts, validatorAddresses)
}

// AddValidators is a paid mutator transaction binding the contract method 0x70223952.
//
// Solidity: function addValidators(address[] validatorAddresses) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) AddValidators(validatorAddresses []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.AddValidators(&_AnkrStakingPool.TransactOpts, validatorAddresses)
}

// ClaimDailyRewards is a paid mutator transaction binding the contract method 0x797ca149.
//
// Solidity: function claimDailyRewards() returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) ClaimDailyRewards(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "claimDailyRewards")
}

// ClaimDailyRewards is a paid mutator transaction binding the contract method 0x797ca149.
//
// Solidity: function claimDailyRewards() returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) ClaimDailyRewards() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.ClaimDailyRewards(&_AnkrStakingPool.TransactOpts)
}

// ClaimDailyRewards is a paid mutator transaction binding the contract method 0x797ca149.
//
// Solidity: function claimDailyRewards() returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) ClaimDailyRewards() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.ClaimDailyRewards(&_AnkrStakingPool.TransactOpts)
}

// ClaimFlashUnstakeFeeCollected is a paid mutator transaction binding the contract method 0xef40f98f.
//
// Solidity: function claimFlashUnstakeFeeCollected() returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) ClaimFlashUnstakeFeeCollected(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "claimFlashUnstakeFeeCollected")
}

// ClaimFlashUnstakeFeeCollected is a paid mutator transaction binding the contract method 0xef40f98f.
//
// Solidity: function claimFlashUnstakeFeeCollected() returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) ClaimFlashUnstakeFeeCollected() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.ClaimFlashUnstakeFeeCollected(&_AnkrStakingPool.TransactOpts)
}

// ClaimFlashUnstakeFeeCollected is a paid mutator transaction binding the contract method 0xef40f98f.
//
// Solidity: function claimFlashUnstakeFeeCollected() returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) ClaimFlashUnstakeFeeCollected() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.ClaimFlashUnstakeFeeCollected(&_AnkrStakingPool.TransactOpts)
}

// ClaimManually is a paid mutator transaction binding the contract method 0xe44148ec.
//
// Solidity: function claimManually(address receiverAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) ClaimManually(opts *bind.TransactOpts, receiverAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "claimManually", receiverAddress)
}

// ClaimManually is a paid mutator transaction binding the contract method 0xe44148ec.
//
// Solidity: function claimManually(address receiverAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) ClaimManually(receiverAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.ClaimManually(&_AnkrStakingPool.TransactOpts, receiverAddress)
}

// ClaimManually is a paid mutator transaction binding the contract method 0xe44148ec.
//
// Solidity: function claimManually(address receiverAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) ClaimManually(receiverAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.ClaimManually(&_AnkrStakingPool.TransactOpts, receiverAddress)
}

// Delegate is a paid mutator transaction binding the contract method 0x45308c10.
//
// Solidity: function delegate(address validator, uint256 amount, bool delegateVotePower) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) Delegate(opts *bind.TransactOpts, validator common.Address, amount *big.Int, delegateVotePower bool) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "delegate", validator, amount, delegateVotePower)
}

// Delegate is a paid mutator transaction binding the contract method 0x45308c10.
//
// Solidity: function delegate(address validator, uint256 amount, bool delegateVotePower) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) Delegate(validator common.Address, amount *big.Int, delegateVotePower bool) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Delegate(&_AnkrStakingPool.TransactOpts, validator, amount, delegateVotePower)
}

// Delegate is a paid mutator transaction binding the contract method 0x45308c10.
//
// Solidity: function delegate(address validator, uint256 amount, bool delegateVotePower) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) Delegate(validator common.Address, amount *big.Int, delegateVotePower bool) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Delegate(&_AnkrStakingPool.TransactOpts, validator, amount, delegateVotePower)
}

// DistributePendingRewards is a paid mutator transaction binding the contract method 0x6d186d7b.
//
// Solidity: function distributePendingRewards() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) DistributePendingRewards(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "distributePendingRewards")
}

// DistributePendingRewards is a paid mutator transaction binding the contract method 0x6d186d7b.
//
// Solidity: function distributePendingRewards() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) DistributePendingRewards() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.DistributePendingRewards(&_AnkrStakingPool.TransactOpts)
}

// DistributePendingRewards is a paid mutator transaction binding the contract method 0x6d186d7b.
//
// Solidity: function distributePendingRewards() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) DistributePendingRewards() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.DistributePendingRewards(&_AnkrStakingPool.TransactOpts)
}

// Initialize is a paid mutator transaction binding the contract method 0xc350a1b5.
//
// Solidity: function initialize(address earnConfig, uint256 distributeGasLimit, address stakingContract) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) Initialize(opts *bind.TransactOpts, earnConfig common.Address, distributeGasLimit *big.Int, stakingContract common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "initialize", earnConfig, distributeGasLimit, stakingContract)
}

// Initialize is a paid mutator transaction binding the contract method 0xc350a1b5.
//
// Solidity: function initialize(address earnConfig, uint256 distributeGasLimit, address stakingContract) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) Initialize(earnConfig common.Address, distributeGasLimit *big.Int, stakingContract common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Initialize(&_AnkrStakingPool.TransactOpts, earnConfig, distributeGasLimit, stakingContract)
}

// Initialize is a paid mutator transaction binding the contract method 0xc350a1b5.
//
// Solidity: function initialize(address earnConfig, uint256 distributeGasLimit, address stakingContract) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) Initialize(earnConfig common.Address, distributeGasLimit *big.Int, stakingContract common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Initialize(&_AnkrStakingPool.TransactOpts, earnConfig, distributeGasLimit, stakingContract)
}

// MigrationUndelegate is a paid mutator transaction binding the contract method 0x12d7ef5a.
//
// Solidity: function migrationUndelegate(address[] validators) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) MigrationUndelegate(opts *bind.TransactOpts, validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "migrationUndelegate", validators)
}

// MigrationUndelegate is a paid mutator transaction binding the contract method 0x12d7ef5a.
//
// Solidity: function migrationUndelegate(address[] validators) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) MigrationUndelegate(validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.MigrationUndelegate(&_AnkrStakingPool.TransactOpts, validators)
}

// MigrationUndelegate is a paid mutator transaction binding the contract method 0x12d7ef5a.
//
// Solidity: function migrationUndelegate(address[] validators) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) MigrationUndelegate(validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.MigrationUndelegate(&_AnkrStakingPool.TransactOpts, validators)
}

// MigrationWithdraw is a paid mutator transaction binding the contract method 0x49ce6d43.
//
// Solidity: function migrationWithdraw() returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) MigrationWithdraw(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "migrationWithdraw")
}

// MigrationWithdraw is a paid mutator transaction binding the contract method 0x49ce6d43.
//
// Solidity: function migrationWithdraw() returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) MigrationWithdraw() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.MigrationWithdraw(&_AnkrStakingPool.TransactOpts)
}

// MigrationWithdraw is a paid mutator transaction binding the contract method 0x49ce6d43.
//
// Solidity: function migrationWithdraw() returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) MigrationWithdraw() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.MigrationWithdraw(&_AnkrStakingPool.TransactOpts)
}

// Redelegate is a paid mutator transaction binding the contract method 0x59491871.
//
// Solidity: function redelegate(address validatorSrc, address validatorDst, uint256 amount, bool delegateVotePower) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) Redelegate(opts *bind.TransactOpts, validatorSrc common.Address, validatorDst common.Address, amount *big.Int, delegateVotePower bool) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "redelegate", validatorSrc, validatorDst, amount, delegateVotePower)
}

// Redelegate is a paid mutator transaction binding the contract method 0x59491871.
//
// Solidity: function redelegate(address validatorSrc, address validatorDst, uint256 amount, bool delegateVotePower) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) Redelegate(validatorSrc common.Address, validatorDst common.Address, amount *big.Int, delegateVotePower bool) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Redelegate(&_AnkrStakingPool.TransactOpts, validatorSrc, validatorDst, amount, delegateVotePower)
}

// Redelegate is a paid mutator transaction binding the contract method 0x59491871.
//
// Solidity: function redelegate(address validatorSrc, address validatorDst, uint256 amount, bool delegateVotePower) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) Redelegate(validatorSrc common.Address, validatorDst common.Address, amount *big.Int, delegateVotePower bool) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Redelegate(&_AnkrStakingPool.TransactOpts, validatorSrc, validatorDst, amount, delegateVotePower)
}

// RemoveValidator is a paid mutator transaction binding the contract method 0x40a141ff.
//
// Solidity: function removeValidator(address validatorAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) RemoveValidator(opts *bind.TransactOpts, validatorAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "removeValidator", validatorAddress)
}

// RemoveValidator is a paid mutator transaction binding the contract method 0x40a141ff.
//
// Solidity: function removeValidator(address validatorAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) RemoveValidator(validatorAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.RemoveValidator(&_AnkrStakingPool.TransactOpts, validatorAddress)
}

// RemoveValidator is a paid mutator transaction binding the contract method 0x40a141ff.
//
// Solidity: function removeValidator(address validatorAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) RemoveValidator(validatorAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.RemoveValidator(&_AnkrStakingPool.TransactOpts, validatorAddress)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.RenounceOwnership(&_AnkrStakingPool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.RenounceOwnership(&_AnkrStakingPool.TransactOpts)
}

// SetBearingToken is a paid mutator transaction binding the contract method 0xc56c838c.
//
// Solidity: function setBearingToken(address newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) SetBearingToken(opts *bind.TransactOpts, newValue common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "setBearingToken", newValue)
}

// SetBearingToken is a paid mutator transaction binding the contract method 0xc56c838c.
//
// Solidity: function setBearingToken(address newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) SetBearingToken(newValue common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetBearingToken(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetBearingToken is a paid mutator transaction binding the contract method 0xc56c838c.
//
// Solidity: function setBearingToken(address newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) SetBearingToken(newValue common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetBearingToken(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetCertificateToken is a paid mutator transaction binding the contract method 0xd05b01ae.
//
// Solidity: function setCertificateToken(address newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) SetCertificateToken(opts *bind.TransactOpts, newValue common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "setCertificateToken", newValue)
}

// SetCertificateToken is a paid mutator transaction binding the contract method 0xd05b01ae.
//
// Solidity: function setCertificateToken(address newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) SetCertificateToken(newValue common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetCertificateToken(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetCertificateToken is a paid mutator transaction binding the contract method 0xd05b01ae.
//
// Solidity: function setCertificateToken(address newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) SetCertificateToken(newValue common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetCertificateToken(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetDistributeGasLimit is a paid mutator transaction binding the contract method 0x042fc3a6.
//
// Solidity: function setDistributeGasLimit(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) SetDistributeGasLimit(opts *bind.TransactOpts, newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "setDistributeGasLimit", newValue)
}

// SetDistributeGasLimit is a paid mutator transaction binding the contract method 0x042fc3a6.
//
// Solidity: function setDistributeGasLimit(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) SetDistributeGasLimit(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetDistributeGasLimit(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetDistributeGasLimit is a paid mutator transaction binding the contract method 0x042fc3a6.
//
// Solidity: function setDistributeGasLimit(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) SetDistributeGasLimit(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetDistributeGasLimit(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetFlashPoolMinCapacity is a paid mutator transaction binding the contract method 0xf828acf1.
//
// Solidity: function setFlashPoolMinCapacity(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) SetFlashPoolMinCapacity(opts *bind.TransactOpts, newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "setFlashPoolMinCapacity", newValue)
}

// SetFlashPoolMinCapacity is a paid mutator transaction binding the contract method 0xf828acf1.
//
// Solidity: function setFlashPoolMinCapacity(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) SetFlashPoolMinCapacity(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetFlashPoolMinCapacity(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetFlashPoolMinCapacity is a paid mutator transaction binding the contract method 0xf828acf1.
//
// Solidity: function setFlashPoolMinCapacity(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) SetFlashPoolMinCapacity(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetFlashPoolMinCapacity(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetFlashUnstakeFee is a paid mutator transaction binding the contract method 0xc49ce64d.
//
// Solidity: function setFlashUnstakeFee(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) SetFlashUnstakeFee(opts *bind.TransactOpts, newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "setFlashUnstakeFee", newValue)
}

// SetFlashUnstakeFee is a paid mutator transaction binding the contract method 0xc49ce64d.
//
// Solidity: function setFlashUnstakeFee(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) SetFlashUnstakeFee(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetFlashUnstakeFee(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetFlashUnstakeFee is a paid mutator transaction binding the contract method 0xc49ce64d.
//
// Solidity: function setFlashUnstakeFee(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) SetFlashUnstakeFee(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetFlashUnstakeFee(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetMinimumStake is a paid mutator transaction binding the contract method 0x233e9903.
//
// Solidity: function setMinimumStake(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) SetMinimumStake(opts *bind.TransactOpts, newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "setMinimumStake", newValue)
}

// SetMinimumStake is a paid mutator transaction binding the contract method 0x233e9903.
//
// Solidity: function setMinimumStake(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) SetMinimumStake(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetMinimumStake(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetMinimumStake is a paid mutator transaction binding the contract method 0x233e9903.
//
// Solidity: function setMinimumStake(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) SetMinimumStake(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetMinimumStake(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetMinimumUnstake is a paid mutator transaction binding the contract method 0x21ce57cf.
//
// Solidity: function setMinimumUnstake(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) SetMinimumUnstake(opts *bind.TransactOpts, newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "setMinimumUnstake", newValue)
}

// SetMinimumUnstake is a paid mutator transaction binding the contract method 0x21ce57cf.
//
// Solidity: function setMinimumUnstake(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) SetMinimumUnstake(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetMinimumUnstake(&_AnkrStakingPool.TransactOpts, newValue)
}

// SetMinimumUnstake is a paid mutator transaction binding the contract method 0x21ce57cf.
//
// Solidity: function setMinimumUnstake(uint256 newValue) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) SetMinimumUnstake(newValue *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.SetMinimumUnstake(&_AnkrStakingPool.TransactOpts, newValue)
}

// StakeBonds is a paid mutator transaction binding the contract method 0xec05e674.
//
// Solidity: function stakeBonds() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) StakeBonds(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "stakeBonds")
}

// StakeBonds is a paid mutator transaction binding the contract method 0xec05e674.
//
// Solidity: function stakeBonds() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) StakeBonds() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.StakeBonds(&_AnkrStakingPool.TransactOpts)
}

// StakeBonds is a paid mutator transaction binding the contract method 0xec05e674.
//
// Solidity: function stakeBonds() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) StakeBonds() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.StakeBonds(&_AnkrStakingPool.TransactOpts)
}

// StakeBondsWithCode is a paid mutator transaction binding the contract method 0x8b10caeb.
//
// Solidity: function stakeBondsWithCode(bytes32 code) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) StakeBondsWithCode(opts *bind.TransactOpts, code [32]byte) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "stakeBondsWithCode", code)
}

// StakeBondsWithCode is a paid mutator transaction binding the contract method 0x8b10caeb.
//
// Solidity: function stakeBondsWithCode(bytes32 code) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) StakeBondsWithCode(code [32]byte) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.StakeBondsWithCode(&_AnkrStakingPool.TransactOpts, code)
}

// StakeBondsWithCode is a paid mutator transaction binding the contract method 0x8b10caeb.
//
// Solidity: function stakeBondsWithCode(bytes32 code) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) StakeBondsWithCode(code [32]byte) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.StakeBondsWithCode(&_AnkrStakingPool.TransactOpts, code)
}

// StakeCerts is a paid mutator transaction binding the contract method 0xac76d450.
//
// Solidity: function stakeCerts() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) StakeCerts(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "stakeCerts")
}

// StakeCerts is a paid mutator transaction binding the contract method 0xac76d450.
//
// Solidity: function stakeCerts() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) StakeCerts() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.StakeCerts(&_AnkrStakingPool.TransactOpts)
}

// StakeCerts is a paid mutator transaction binding the contract method 0xac76d450.
//
// Solidity: function stakeCerts() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) StakeCerts() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.StakeCerts(&_AnkrStakingPool.TransactOpts)
}

// StakeCertsWithCode is a paid mutator transaction binding the contract method 0xcea7cd86.
//
// Solidity: function stakeCertsWithCode(bytes32 code) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) StakeCertsWithCode(opts *bind.TransactOpts, code [32]byte) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "stakeCertsWithCode", code)
}

// StakeCertsWithCode is a paid mutator transaction binding the contract method 0xcea7cd86.
//
// Solidity: function stakeCertsWithCode(bytes32 code) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) StakeCertsWithCode(code [32]byte) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.StakeCertsWithCode(&_AnkrStakingPool.TransactOpts, code)
}

// StakeCertsWithCode is a paid mutator transaction binding the contract method 0xcea7cd86.
//
// Solidity: function stakeCertsWithCode(bytes32 code) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) StakeCertsWithCode(code [32]byte) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.StakeCertsWithCode(&_AnkrStakingPool.TransactOpts, code)
}

// Swap is a paid mutator transaction binding the contract method 0xd3986f08.
//
// Solidity: function swap(uint256 shares, address receiverAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) Swap(opts *bind.TransactOpts, shares *big.Int, receiverAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "swap", shares, receiverAddress)
}

// Swap is a paid mutator transaction binding the contract method 0xd3986f08.
//
// Solidity: function swap(uint256 shares, address receiverAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) Swap(shares *big.Int, receiverAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Swap(&_AnkrStakingPool.TransactOpts, shares, receiverAddress)
}

// Swap is a paid mutator transaction binding the contract method 0xd3986f08.
//
// Solidity: function swap(uint256 shares, address receiverAddress) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) Swap(shares *big.Int, receiverAddress common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Swap(&_AnkrStakingPool.TransactOpts, shares, receiverAddress)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.TransferOwnership(&_AnkrStakingPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.TransferOwnership(&_AnkrStakingPool.TransactOpts, newOwner)
}

// Undelegate is a paid mutator transaction binding the contract method 0x4d99dd16.
//
// Solidity: function undelegate(address validator, uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) Undelegate(opts *bind.TransactOpts, validator common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "undelegate", validator, amount)
}

// Undelegate is a paid mutator transaction binding the contract method 0x4d99dd16.
//
// Solidity: function undelegate(address validator, uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) Undelegate(validator common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Undelegate(&_AnkrStakingPool.TransactOpts, validator, amount)
}

// Undelegate is a paid mutator transaction binding the contract method 0x4d99dd16.
//
// Solidity: function undelegate(address validator, uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) Undelegate(validator common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Undelegate(&_AnkrStakingPool.TransactOpts, validator, amount)
}

// UnstakeBonds is a paid mutator transaction binding the contract method 0x81c180b7.
//
// Solidity: function unstakeBonds(uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) UnstakeBonds(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "unstakeBonds", amount)
}

// UnstakeBonds is a paid mutator transaction binding the contract method 0x81c180b7.
//
// Solidity: function unstakeBonds(uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) UnstakeBonds(amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.UnstakeBonds(&_AnkrStakingPool.TransactOpts, amount)
}

// UnstakeBonds is a paid mutator transaction binding the contract method 0x81c180b7.
//
// Solidity: function unstakeBonds(uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) UnstakeBonds(amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.UnstakeBonds(&_AnkrStakingPool.TransactOpts, amount)
}

// UnstakeBondsFor is a paid mutator transaction binding the contract method 0x5234bd5f.
//
// Solidity: function unstakeBondsFor(address receiverAddress, uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) UnstakeBondsFor(opts *bind.TransactOpts, receiverAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "unstakeBondsFor", receiverAddress, amount)
}

// UnstakeBondsFor is a paid mutator transaction binding the contract method 0x5234bd5f.
//
// Solidity: function unstakeBondsFor(address receiverAddress, uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) UnstakeBondsFor(receiverAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.UnstakeBondsFor(&_AnkrStakingPool.TransactOpts, receiverAddress, amount)
}

// UnstakeBondsFor is a paid mutator transaction binding the contract method 0x5234bd5f.
//
// Solidity: function unstakeBondsFor(address receiverAddress, uint256 amount) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) UnstakeBondsFor(receiverAddress common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.UnstakeBondsFor(&_AnkrStakingPool.TransactOpts, receiverAddress, amount)
}

// UnstakeCerts is a paid mutator transaction binding the contract method 0x0d904ce2.
//
// Solidity: function unstakeCerts(uint256 shares) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) UnstakeCerts(opts *bind.TransactOpts, shares *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "unstakeCerts", shares)
}

// UnstakeCerts is a paid mutator transaction binding the contract method 0x0d904ce2.
//
// Solidity: function unstakeCerts(uint256 shares) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) UnstakeCerts(shares *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.UnstakeCerts(&_AnkrStakingPool.TransactOpts, shares)
}

// UnstakeCerts is a paid mutator transaction binding the contract method 0x0d904ce2.
//
// Solidity: function unstakeCerts(uint256 shares) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) UnstakeCerts(shares *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.UnstakeCerts(&_AnkrStakingPool.TransactOpts, shares)
}

// UnstakeCertsFor is a paid mutator transaction binding the contract method 0x81782dff.
//
// Solidity: function unstakeCertsFor(address receiverAddress, uint256 shares) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) UnstakeCertsFor(opts *bind.TransactOpts, receiverAddress common.Address, shares *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "unstakeCertsFor", receiverAddress, shares)
}

// UnstakeCertsFor is a paid mutator transaction binding the contract method 0x81782dff.
//
// Solidity: function unstakeCertsFor(address receiverAddress, uint256 shares) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) UnstakeCertsFor(receiverAddress common.Address, shares *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.UnstakeCertsFor(&_AnkrStakingPool.TransactOpts, receiverAddress, shares)
}

// UnstakeCertsFor is a paid mutator transaction binding the contract method 0x81782dff.
//
// Solidity: function unstakeCertsFor(address receiverAddress, uint256 shares) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) UnstakeCertsFor(receiverAddress common.Address, shares *big.Int) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.UnstakeCertsFor(&_AnkrStakingPool.TransactOpts, receiverAddress, shares)
}

// WithdrawAndDistributePendingRewards is a paid mutator transaction binding the contract method 0x8f5ed7e3.
//
// Solidity: function withdrawAndDistributePendingRewards(address[] validators) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) WithdrawAndDistributePendingRewards(opts *bind.TransactOpts, validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "withdrawAndDistributePendingRewards", validators)
}

// WithdrawAndDistributePendingRewards is a paid mutator transaction binding the contract method 0x8f5ed7e3.
//
// Solidity: function withdrawAndDistributePendingRewards(address[] validators) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) WithdrawAndDistributePendingRewards(validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.WithdrawAndDistributePendingRewards(&_AnkrStakingPool.TransactOpts, validators)
}

// WithdrawAndDistributePendingRewards is a paid mutator transaction binding the contract method 0x8f5ed7e3.
//
// Solidity: function withdrawAndDistributePendingRewards(address[] validators) payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) WithdrawAndDistributePendingRewards(validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.WithdrawAndDistributePendingRewards(&_AnkrStakingPool.TransactOpts, validators)
}

// WithdrawUndelegated is a paid mutator transaction binding the contract method 0x39e62a6f.
//
// Solidity: function withdrawUndelegated(address[] validators) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) WithdrawUndelegated(opts *bind.TransactOpts, validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.Transact(opts, "withdrawUndelegated", validators)
}

// WithdrawUndelegated is a paid mutator transaction binding the contract method 0x39e62a6f.
//
// Solidity: function withdrawUndelegated(address[] validators) returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) WithdrawUndelegated(validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.WithdrawUndelegated(&_AnkrStakingPool.TransactOpts, validators)
}

// WithdrawUndelegated is a paid mutator transaction binding the contract method 0x39e62a6f.
//
// Solidity: function withdrawUndelegated(address[] validators) returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) WithdrawUndelegated(validators []common.Address) (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.WithdrawUndelegated(&_AnkrStakingPool.TransactOpts, validators)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AnkrStakingPool.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolSession) Receive() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Receive(&_AnkrStakingPool.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_AnkrStakingPool *AnkrStakingPoolTransactorSession) Receive() (*types.Transaction, error) {
	return _AnkrStakingPool.Contract.Receive(&_AnkrStakingPool.TransactOpts)
}

// AnkrStakingPoolBearingTokenChangedIterator is returned from FilterBearingTokenChanged and is used to iterate over the raw logs and unpacked data for BearingTokenChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolBearingTokenChangedIterator struct {
	Event *AnkrStakingPoolBearingTokenChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolBearingTokenChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolBearingTokenChanged)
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
		it.Event = new(AnkrStakingPoolBearingTokenChanged)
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
func (it *AnkrStakingPoolBearingTokenChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolBearingTokenChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolBearingTokenChanged represents a BearingTokenChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolBearingTokenChanged struct {
	PrevValue common.Address
	NewValue  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterBearingTokenChanged is a free log retrieval operation binding the contract event 0xbfd6f15b713a9c39626b80329f359df34f5b64863e24acd3869092794a1ee8f2.
//
// Solidity: event BearingTokenChanged(address prevValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterBearingTokenChanged(opts *bind.FilterOpts) (*AnkrStakingPoolBearingTokenChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "BearingTokenChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolBearingTokenChangedIterator{contract: _AnkrStakingPool.contract, event: "BearingTokenChanged", logs: logs, sub: sub}, nil
}

// WatchBearingTokenChanged is a free log subscription operation binding the contract event 0xbfd6f15b713a9c39626b80329f359df34f5b64863e24acd3869092794a1ee8f2.
//
// Solidity: event BearingTokenChanged(address prevValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchBearingTokenChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolBearingTokenChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "BearingTokenChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolBearingTokenChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "BearingTokenChanged", log); err != nil {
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

// ParseBearingTokenChanged is a log parse operation binding the contract event 0xbfd6f15b713a9c39626b80329f359df34f5b64863e24acd3869092794a1ee8f2.
//
// Solidity: event BearingTokenChanged(address prevValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseBearingTokenChanged(log types.Log) (*AnkrStakingPoolBearingTokenChanged, error) {
	event := new(AnkrStakingPoolBearingTokenChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "BearingTokenChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolCertificateTokenChangedIterator is returned from FilterCertificateTokenChanged and is used to iterate over the raw logs and unpacked data for CertificateTokenChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolCertificateTokenChangedIterator struct {
	Event *AnkrStakingPoolCertificateTokenChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolCertificateTokenChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolCertificateTokenChanged)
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
		it.Event = new(AnkrStakingPoolCertificateTokenChanged)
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
func (it *AnkrStakingPoolCertificateTokenChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolCertificateTokenChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolCertificateTokenChanged represents a CertificateTokenChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolCertificateTokenChanged struct {
	PrevValue common.Address
	NewValue  common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCertificateTokenChanged is a free log retrieval operation binding the contract event 0x63d8371ad7e38cfb2f86b20688da999f9750c68f15d078ac59c9a64c410b4432.
//
// Solidity: event CertificateTokenChanged(address prevValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterCertificateTokenChanged(opts *bind.FilterOpts) (*AnkrStakingPoolCertificateTokenChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "CertificateTokenChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolCertificateTokenChangedIterator{contract: _AnkrStakingPool.contract, event: "CertificateTokenChanged", logs: logs, sub: sub}, nil
}

// WatchCertificateTokenChanged is a free log subscription operation binding the contract event 0x63d8371ad7e38cfb2f86b20688da999f9750c68f15d078ac59c9a64c410b4432.
//
// Solidity: event CertificateTokenChanged(address prevValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchCertificateTokenChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolCertificateTokenChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "CertificateTokenChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolCertificateTokenChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "CertificateTokenChanged", log); err != nil {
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

// ParseCertificateTokenChanged is a log parse operation binding the contract event 0x63d8371ad7e38cfb2f86b20688da999f9750c68f15d078ac59c9a64c410b4432.
//
// Solidity: event CertificateTokenChanged(address prevValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseCertificateTokenChanged(log types.Log) (*AnkrStakingPoolCertificateTokenChanged, error) {
	event := new(AnkrStakingPoolCertificateTokenChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "CertificateTokenChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolDailyRewardsClaimedIterator is returned from FilterDailyRewardsClaimed and is used to iterate over the raw logs and unpacked data for DailyRewardsClaimed events raised by the AnkrStakingPool contract.
type AnkrStakingPoolDailyRewardsClaimedIterator struct {
	Event *AnkrStakingPoolDailyRewardsClaimed // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolDailyRewardsClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolDailyRewardsClaimed)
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
		it.Event = new(AnkrStakingPoolDailyRewardsClaimed)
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
func (it *AnkrStakingPoolDailyRewardsClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolDailyRewardsClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolDailyRewardsClaimed represents a DailyRewardsClaimed event raised by the AnkrStakingPool contract.
type AnkrStakingPoolDailyRewardsClaimed struct {
	Rewards *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterDailyRewardsClaimed is a free log retrieval operation binding the contract event 0xf026cd3784ffa70db34b3c5094d3140dbb19cc6bed1f78168b6816820348eaf7.
//
// Solidity: event DailyRewardsClaimed(uint256 rewards)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterDailyRewardsClaimed(opts *bind.FilterOpts) (*AnkrStakingPoolDailyRewardsClaimedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "DailyRewardsClaimed")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolDailyRewardsClaimedIterator{contract: _AnkrStakingPool.contract, event: "DailyRewardsClaimed", logs: logs, sub: sub}, nil
}

// WatchDailyRewardsClaimed is a free log subscription operation binding the contract event 0xf026cd3784ffa70db34b3c5094d3140dbb19cc6bed1f78168b6816820348eaf7.
//
// Solidity: event DailyRewardsClaimed(uint256 rewards)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchDailyRewardsClaimed(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolDailyRewardsClaimed) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "DailyRewardsClaimed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolDailyRewardsClaimed)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "DailyRewardsClaimed", log); err != nil {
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

// ParseDailyRewardsClaimed is a log parse operation binding the contract event 0xf026cd3784ffa70db34b3c5094d3140dbb19cc6bed1f78168b6816820348eaf7.
//
// Solidity: event DailyRewardsClaimed(uint256 rewards)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseDailyRewardsClaimed(log types.Log) (*AnkrStakingPoolDailyRewardsClaimed, error) {
	event := new(AnkrStakingPoolDailyRewardsClaimed)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "DailyRewardsClaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolDelegatedIterator is returned from FilterDelegated and is used to iterate over the raw logs and unpacked data for Delegated events raised by the AnkrStakingPool contract.
type AnkrStakingPoolDelegatedIterator struct {
	Event *AnkrStakingPoolDelegated // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolDelegatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolDelegated)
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
		it.Event = new(AnkrStakingPoolDelegated)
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
func (it *AnkrStakingPoolDelegatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolDelegatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolDelegated represents a Delegated event raised by the AnkrStakingPool contract.
type AnkrStakingPoolDelegated struct {
	ValidatorAddress common.Address
	Amount           *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterDelegated is a free log retrieval operation binding the contract event 0x83b3f5ce88736f0128f880f5cac19836da52ea5c5ca7704c7b38f3b06fffd7ab.
//
// Solidity: event Delegated(address indexed validatorAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterDelegated(opts *bind.FilterOpts, validatorAddress []common.Address) (*AnkrStakingPoolDelegatedIterator, error) {

	var validatorAddressRule []interface{}
	for _, validatorAddressItem := range validatorAddress {
		validatorAddressRule = append(validatorAddressRule, validatorAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "Delegated", validatorAddressRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolDelegatedIterator{contract: _AnkrStakingPool.contract, event: "Delegated", logs: logs, sub: sub}, nil
}

// WatchDelegated is a free log subscription operation binding the contract event 0x83b3f5ce88736f0128f880f5cac19836da52ea5c5ca7704c7b38f3b06fffd7ab.
//
// Solidity: event Delegated(address indexed validatorAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchDelegated(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolDelegated, validatorAddress []common.Address) (event.Subscription, error) {

	var validatorAddressRule []interface{}
	for _, validatorAddressItem := range validatorAddress {
		validatorAddressRule = append(validatorAddressRule, validatorAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "Delegated", validatorAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolDelegated)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "Delegated", log); err != nil {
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

// ParseDelegated is a log parse operation binding the contract event 0x83b3f5ce88736f0128f880f5cac19836da52ea5c5ca7704c7b38f3b06fffd7ab.
//
// Solidity: event Delegated(address indexed validatorAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseDelegated(log types.Log) (*AnkrStakingPoolDelegated, error) {
	event := new(AnkrStakingPoolDelegated)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "Delegated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolDistributeGasLimitChangedIterator is returned from FilterDistributeGasLimitChanged and is used to iterate over the raw logs and unpacked data for DistributeGasLimitChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolDistributeGasLimitChangedIterator struct {
	Event *AnkrStakingPoolDistributeGasLimitChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolDistributeGasLimitChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolDistributeGasLimitChanged)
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
		it.Event = new(AnkrStakingPoolDistributeGasLimitChanged)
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
func (it *AnkrStakingPoolDistributeGasLimitChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolDistributeGasLimitChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolDistributeGasLimitChanged represents a DistributeGasLimitChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolDistributeGasLimitChanged struct {
	PrevValue *big.Int
	NewValue  *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterDistributeGasLimitChanged is a free log retrieval operation binding the contract event 0x3bb2da990d30b0bc98e39d632b60814d66b3bae55947927dec7a75719de577de.
//
// Solidity: event DistributeGasLimitChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterDistributeGasLimitChanged(opts *bind.FilterOpts) (*AnkrStakingPoolDistributeGasLimitChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "DistributeGasLimitChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolDistributeGasLimitChangedIterator{contract: _AnkrStakingPool.contract, event: "DistributeGasLimitChanged", logs: logs, sub: sub}, nil
}

// WatchDistributeGasLimitChanged is a free log subscription operation binding the contract event 0x3bb2da990d30b0bc98e39d632b60814d66b3bae55947927dec7a75719de577de.
//
// Solidity: event DistributeGasLimitChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchDistributeGasLimitChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolDistributeGasLimitChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "DistributeGasLimitChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolDistributeGasLimitChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "DistributeGasLimitChanged", log); err != nil {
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

// ParseDistributeGasLimitChanged is a log parse operation binding the contract event 0x3bb2da990d30b0bc98e39d632b60814d66b3bae55947927dec7a75719de577de.
//
// Solidity: event DistributeGasLimitChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseDistributeGasLimitChanged(log types.Log) (*AnkrStakingPoolDistributeGasLimitChanged, error) {
	event := new(AnkrStakingPoolDistributeGasLimitChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "DistributeGasLimitChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolFlashFeeAmountIterator is returned from FilterFlashFeeAmount and is used to iterate over the raw logs and unpacked data for FlashFeeAmount events raised by the AnkrStakingPool contract.
type AnkrStakingPoolFlashFeeAmountIterator struct {
	Event *AnkrStakingPoolFlashFeeAmount // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolFlashFeeAmountIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolFlashFeeAmount)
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
		it.Event = new(AnkrStakingPoolFlashFeeAmount)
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
func (it *AnkrStakingPoolFlashFeeAmountIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolFlashFeeAmountIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolFlashFeeAmount represents a FlashFeeAmount event raised by the AnkrStakingPool contract.
type AnkrStakingPoolFlashFeeAmount struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFlashFeeAmount is a free log retrieval operation binding the contract event 0xacd92f520f092d3605b33e7afb7d0babfc291f290c07f2d52dddf4f12fdfb187.
//
// Solidity: event FlashFeeAmount(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterFlashFeeAmount(opts *bind.FilterOpts) (*AnkrStakingPoolFlashFeeAmountIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "FlashFeeAmount")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolFlashFeeAmountIterator{contract: _AnkrStakingPool.contract, event: "FlashFeeAmount", logs: logs, sub: sub}, nil
}

// WatchFlashFeeAmount is a free log subscription operation binding the contract event 0xacd92f520f092d3605b33e7afb7d0babfc291f290c07f2d52dddf4f12fdfb187.
//
// Solidity: event FlashFeeAmount(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchFlashFeeAmount(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolFlashFeeAmount) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "FlashFeeAmount")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolFlashFeeAmount)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "FlashFeeAmount", log); err != nil {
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

// ParseFlashFeeAmount is a log parse operation binding the contract event 0xacd92f520f092d3605b33e7afb7d0babfc291f290c07f2d52dddf4f12fdfb187.
//
// Solidity: event FlashFeeAmount(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseFlashFeeAmount(log types.Log) (*AnkrStakingPoolFlashFeeAmount, error) {
	event := new(AnkrStakingPoolFlashFeeAmount)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "FlashFeeAmount", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolFlashPoolMinCapacityChangedIterator is returned from FilterFlashPoolMinCapacityChanged and is used to iterate over the raw logs and unpacked data for FlashPoolMinCapacityChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolFlashPoolMinCapacityChangedIterator struct {
	Event *AnkrStakingPoolFlashPoolMinCapacityChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolFlashPoolMinCapacityChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolFlashPoolMinCapacityChanged)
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
		it.Event = new(AnkrStakingPoolFlashPoolMinCapacityChanged)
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
func (it *AnkrStakingPoolFlashPoolMinCapacityChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolFlashPoolMinCapacityChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolFlashPoolMinCapacityChanged represents a FlashPoolMinCapacityChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolFlashPoolMinCapacityChanged struct {
	OldValue *big.Int
	NewValue *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFlashPoolMinCapacityChanged is a free log retrieval operation binding the contract event 0xa4bceea8ec059495a95f1846eae1ccfa778f0b8e8ee0ba9f7fe59c2608ac8b76.
//
// Solidity: event FlashPoolMinCapacityChanged(uint256 oldValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterFlashPoolMinCapacityChanged(opts *bind.FilterOpts) (*AnkrStakingPoolFlashPoolMinCapacityChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "FlashPoolMinCapacityChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolFlashPoolMinCapacityChangedIterator{contract: _AnkrStakingPool.contract, event: "FlashPoolMinCapacityChanged", logs: logs, sub: sub}, nil
}

// WatchFlashPoolMinCapacityChanged is a free log subscription operation binding the contract event 0xa4bceea8ec059495a95f1846eae1ccfa778f0b8e8ee0ba9f7fe59c2608ac8b76.
//
// Solidity: event FlashPoolMinCapacityChanged(uint256 oldValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchFlashPoolMinCapacityChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolFlashPoolMinCapacityChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "FlashPoolMinCapacityChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolFlashPoolMinCapacityChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "FlashPoolMinCapacityChanged", log); err != nil {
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

// ParseFlashPoolMinCapacityChanged is a log parse operation binding the contract event 0xa4bceea8ec059495a95f1846eae1ccfa778f0b8e8ee0ba9f7fe59c2608ac8b76.
//
// Solidity: event FlashPoolMinCapacityChanged(uint256 oldValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseFlashPoolMinCapacityChanged(log types.Log) (*AnkrStakingPoolFlashPoolMinCapacityChanged, error) {
	event := new(AnkrStakingPoolFlashPoolMinCapacityChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "FlashPoolMinCapacityChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolFlashUnstakeFeeChangedIterator is returned from FilterFlashUnstakeFeeChanged and is used to iterate over the raw logs and unpacked data for FlashUnstakeFeeChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolFlashUnstakeFeeChangedIterator struct {
	Event *AnkrStakingPoolFlashUnstakeFeeChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolFlashUnstakeFeeChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolFlashUnstakeFeeChanged)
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
		it.Event = new(AnkrStakingPoolFlashUnstakeFeeChanged)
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
func (it *AnkrStakingPoolFlashUnstakeFeeChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolFlashUnstakeFeeChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolFlashUnstakeFeeChanged represents a FlashUnstakeFeeChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolFlashUnstakeFeeChanged struct {
	OldValue *big.Int
	NewValue *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFlashUnstakeFeeChanged is a free log retrieval operation binding the contract event 0xce0fac2e5503bec87665e56e4d7ddf259f07fd94e72c40bff2ea054dcf32edbd.
//
// Solidity: event FlashUnstakeFeeChanged(uint256 oldValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterFlashUnstakeFeeChanged(opts *bind.FilterOpts) (*AnkrStakingPoolFlashUnstakeFeeChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "FlashUnstakeFeeChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolFlashUnstakeFeeChangedIterator{contract: _AnkrStakingPool.contract, event: "FlashUnstakeFeeChanged", logs: logs, sub: sub}, nil
}

// WatchFlashUnstakeFeeChanged is a free log subscription operation binding the contract event 0xce0fac2e5503bec87665e56e4d7ddf259f07fd94e72c40bff2ea054dcf32edbd.
//
// Solidity: event FlashUnstakeFeeChanged(uint256 oldValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchFlashUnstakeFeeChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolFlashUnstakeFeeChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "FlashUnstakeFeeChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolFlashUnstakeFeeChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "FlashUnstakeFeeChanged", log); err != nil {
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

// ParseFlashUnstakeFeeChanged is a log parse operation binding the contract event 0xce0fac2e5503bec87665e56e4d7ddf259f07fd94e72c40bff2ea054dcf32edbd.
//
// Solidity: event FlashUnstakeFeeChanged(uint256 oldValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseFlashUnstakeFeeChanged(log types.Log) (*AnkrStakingPoolFlashUnstakeFeeChanged, error) {
	event := new(AnkrStakingPoolFlashUnstakeFeeChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "FlashUnstakeFeeChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolFlashUnstakeFeeCollectedClaimedIterator is returned from FilterFlashUnstakeFeeCollectedClaimed and is used to iterate over the raw logs and unpacked data for FlashUnstakeFeeCollectedClaimed events raised by the AnkrStakingPool contract.
type AnkrStakingPoolFlashUnstakeFeeCollectedClaimedIterator struct {
	Event *AnkrStakingPoolFlashUnstakeFeeCollectedClaimed // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolFlashUnstakeFeeCollectedClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolFlashUnstakeFeeCollectedClaimed)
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
		it.Event = new(AnkrStakingPoolFlashUnstakeFeeCollectedClaimed)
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
func (it *AnkrStakingPoolFlashUnstakeFeeCollectedClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolFlashUnstakeFeeCollectedClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolFlashUnstakeFeeCollectedClaimed represents a FlashUnstakeFeeCollectedClaimed event raised by the AnkrStakingPool contract.
type AnkrStakingPoolFlashUnstakeFeeCollectedClaimed struct {
	ClaimerAddress common.Address
	Amount         *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterFlashUnstakeFeeCollectedClaimed is a free log retrieval operation binding the contract event 0x615463d8e732f7fc3892fc44b47a796eafce78f5b7f488f9b2621bf9acb2d0d9.
//
// Solidity: event FlashUnstakeFeeCollectedClaimed(address indexed claimerAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterFlashUnstakeFeeCollectedClaimed(opts *bind.FilterOpts, claimerAddress []common.Address) (*AnkrStakingPoolFlashUnstakeFeeCollectedClaimedIterator, error) {

	var claimerAddressRule []interface{}
	for _, claimerAddressItem := range claimerAddress {
		claimerAddressRule = append(claimerAddressRule, claimerAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "FlashUnstakeFeeCollectedClaimed", claimerAddressRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolFlashUnstakeFeeCollectedClaimedIterator{contract: _AnkrStakingPool.contract, event: "FlashUnstakeFeeCollectedClaimed", logs: logs, sub: sub}, nil
}

// WatchFlashUnstakeFeeCollectedClaimed is a free log subscription operation binding the contract event 0x615463d8e732f7fc3892fc44b47a796eafce78f5b7f488f9b2621bf9acb2d0d9.
//
// Solidity: event FlashUnstakeFeeCollectedClaimed(address indexed claimerAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchFlashUnstakeFeeCollectedClaimed(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolFlashUnstakeFeeCollectedClaimed, claimerAddress []common.Address) (event.Subscription, error) {

	var claimerAddressRule []interface{}
	for _, claimerAddressItem := range claimerAddress {
		claimerAddressRule = append(claimerAddressRule, claimerAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "FlashUnstakeFeeCollectedClaimed", claimerAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolFlashUnstakeFeeCollectedClaimed)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "FlashUnstakeFeeCollectedClaimed", log); err != nil {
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

// ParseFlashUnstakeFeeCollectedClaimed is a log parse operation binding the contract event 0x615463d8e732f7fc3892fc44b47a796eafce78f5b7f488f9b2621bf9acb2d0d9.
//
// Solidity: event FlashUnstakeFeeCollectedClaimed(address indexed claimerAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseFlashUnstakeFeeCollectedClaimed(log types.Log) (*AnkrStakingPoolFlashUnstakeFeeCollectedClaimed, error) {
	event := new(AnkrStakingPoolFlashUnstakeFeeCollectedClaimed)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "FlashUnstakeFeeCollectedClaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolImmediatelyDistributedIterator is returned from FilterImmediatelyDistributed and is used to iterate over the raw logs and unpacked data for ImmediatelyDistributed events raised by the AnkrStakingPool contract.
type AnkrStakingPoolImmediatelyDistributedIterator struct {
	Event *AnkrStakingPoolImmediatelyDistributed // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolImmediatelyDistributedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolImmediatelyDistributed)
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
		it.Event = new(AnkrStakingPoolImmediatelyDistributed)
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
func (it *AnkrStakingPoolImmediatelyDistributedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolImmediatelyDistributedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolImmediatelyDistributed represents a ImmediatelyDistributed event raised by the AnkrStakingPool contract.
type AnkrStakingPoolImmediatelyDistributed struct {
	ReceiverAddress common.Address
	Amount          *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterImmediatelyDistributed is a free log retrieval operation binding the contract event 0x5910001d6ca4285091c4077cf57bcd244645b77d84a6658b65d31a34f2c9f2d4.
//
// Solidity: event ImmediatelyDistributed(address indexed receiverAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterImmediatelyDistributed(opts *bind.FilterOpts, receiverAddress []common.Address) (*AnkrStakingPoolImmediatelyDistributedIterator, error) {

	var receiverAddressRule []interface{}
	for _, receiverAddressItem := range receiverAddress {
		receiverAddressRule = append(receiverAddressRule, receiverAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "ImmediatelyDistributed", receiverAddressRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolImmediatelyDistributedIterator{contract: _AnkrStakingPool.contract, event: "ImmediatelyDistributed", logs: logs, sub: sub}, nil
}

// WatchImmediatelyDistributed is a free log subscription operation binding the contract event 0x5910001d6ca4285091c4077cf57bcd244645b77d84a6658b65d31a34f2c9f2d4.
//
// Solidity: event ImmediatelyDistributed(address indexed receiverAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchImmediatelyDistributed(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolImmediatelyDistributed, receiverAddress []common.Address) (event.Subscription, error) {

	var receiverAddressRule []interface{}
	for _, receiverAddressItem := range receiverAddress {
		receiverAddressRule = append(receiverAddressRule, receiverAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "ImmediatelyDistributed", receiverAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolImmediatelyDistributed)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "ImmediatelyDistributed", log); err != nil {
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

// ParseImmediatelyDistributed is a log parse operation binding the contract event 0x5910001d6ca4285091c4077cf57bcd244645b77d84a6658b65d31a34f2c9f2d4.
//
// Solidity: event ImmediatelyDistributed(address indexed receiverAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseImmediatelyDistributed(log types.Log) (*AnkrStakingPoolImmediatelyDistributed, error) {
	event := new(AnkrStakingPoolImmediatelyDistributed)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "ImmediatelyDistributed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the AnkrStakingPool contract.
type AnkrStakingPoolInitializedIterator struct {
	Event *AnkrStakingPoolInitialized // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolInitialized)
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
		it.Event = new(AnkrStakingPoolInitialized)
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
func (it *AnkrStakingPoolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolInitialized represents a Initialized event raised by the AnkrStakingPool contract.
type AnkrStakingPoolInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterInitialized(opts *bind.FilterOpts) (*AnkrStakingPoolInitializedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolInitializedIterator{contract: _AnkrStakingPool.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolInitialized) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolInitialized)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseInitialized(log types.Log) (*AnkrStakingPoolInitialized, error) {
	event := new(AnkrStakingPoolInitialized)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolManualClaimExpectedIterator is returned from FilterManualClaimExpected and is used to iterate over the raw logs and unpacked data for ManualClaimExpected events raised by the AnkrStakingPool contract.
type AnkrStakingPoolManualClaimExpectedIterator struct {
	Event *AnkrStakingPoolManualClaimExpected // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolManualClaimExpectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolManualClaimExpected)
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
		it.Event = new(AnkrStakingPoolManualClaimExpected)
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
func (it *AnkrStakingPoolManualClaimExpectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolManualClaimExpectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolManualClaimExpected represents a ManualClaimExpected event raised by the AnkrStakingPool contract.
type AnkrStakingPoolManualClaimExpected struct {
	Claimer common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterManualClaimExpected is a free log retrieval operation binding the contract event 0xd3a9686144ad9a6d4bfdad99cc4083c7de8e5a5a155fb9c2325a492d5bc83ba5.
//
// Solidity: event ManualClaimExpected(address indexed claimer, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterManualClaimExpected(opts *bind.FilterOpts, claimer []common.Address) (*AnkrStakingPoolManualClaimExpectedIterator, error) {

	var claimerRule []interface{}
	for _, claimerItem := range claimer {
		claimerRule = append(claimerRule, claimerItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "ManualClaimExpected", claimerRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolManualClaimExpectedIterator{contract: _AnkrStakingPool.contract, event: "ManualClaimExpected", logs: logs, sub: sub}, nil
}

// WatchManualClaimExpected is a free log subscription operation binding the contract event 0xd3a9686144ad9a6d4bfdad99cc4083c7de8e5a5a155fb9c2325a492d5bc83ba5.
//
// Solidity: event ManualClaimExpected(address indexed claimer, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchManualClaimExpected(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolManualClaimExpected, claimer []common.Address) (event.Subscription, error) {

	var claimerRule []interface{}
	for _, claimerItem := range claimer {
		claimerRule = append(claimerRule, claimerItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "ManualClaimExpected", claimerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolManualClaimExpected)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "ManualClaimExpected", log); err != nil {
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

// ParseManualClaimExpected is a log parse operation binding the contract event 0xd3a9686144ad9a6d4bfdad99cc4083c7de8e5a5a155fb9c2325a492d5bc83ba5.
//
// Solidity: event ManualClaimExpected(address indexed claimer, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseManualClaimExpected(log types.Log) (*AnkrStakingPoolManualClaimExpected, error) {
	event := new(AnkrStakingPoolManualClaimExpected)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "ManualClaimExpected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolManualDistributeExpectedIterator is returned from FilterManualDistributeExpected and is used to iterate over the raw logs and unpacked data for ManualDistributeExpected events raised by the AnkrStakingPool contract.
type AnkrStakingPoolManualDistributeExpectedIterator struct {
	Event *AnkrStakingPoolManualDistributeExpected // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolManualDistributeExpectedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolManualDistributeExpected)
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
		it.Event = new(AnkrStakingPoolManualDistributeExpected)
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
func (it *AnkrStakingPoolManualDistributeExpectedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolManualDistributeExpectedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolManualDistributeExpected represents a ManualDistributeExpected event raised by the AnkrStakingPool contract.
type AnkrStakingPoolManualDistributeExpected struct {
	Claimer common.Address
	Amount  *big.Int
	Id      *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterManualDistributeExpected is a free log retrieval operation binding the contract event 0xe04142925d8aaa4863d5e95106d786d713f00134c2556333bbf4533da582597c.
//
// Solidity: event ManualDistributeExpected(address indexed claimer, uint256 amount, uint256 indexed id)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterManualDistributeExpected(opts *bind.FilterOpts, claimer []common.Address, id []*big.Int) (*AnkrStakingPoolManualDistributeExpectedIterator, error) {

	var claimerRule []interface{}
	for _, claimerItem := range claimer {
		claimerRule = append(claimerRule, claimerItem)
	}

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "ManualDistributeExpected", claimerRule, idRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolManualDistributeExpectedIterator{contract: _AnkrStakingPool.contract, event: "ManualDistributeExpected", logs: logs, sub: sub}, nil
}

// WatchManualDistributeExpected is a free log subscription operation binding the contract event 0xe04142925d8aaa4863d5e95106d786d713f00134c2556333bbf4533da582597c.
//
// Solidity: event ManualDistributeExpected(address indexed claimer, uint256 amount, uint256 indexed id)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchManualDistributeExpected(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolManualDistributeExpected, claimer []common.Address, id []*big.Int) (event.Subscription, error) {

	var claimerRule []interface{}
	for _, claimerItem := range claimer {
		claimerRule = append(claimerRule, claimerItem)
	}

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "ManualDistributeExpected", claimerRule, idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolManualDistributeExpected)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "ManualDistributeExpected", log); err != nil {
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

// ParseManualDistributeExpected is a log parse operation binding the contract event 0xe04142925d8aaa4863d5e95106d786d713f00134c2556333bbf4533da582597c.
//
// Solidity: event ManualDistributeExpected(address indexed claimer, uint256 amount, uint256 indexed id)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseManualDistributeExpected(log types.Log) (*AnkrStakingPoolManualDistributeExpected, error) {
	event := new(AnkrStakingPoolManualDistributeExpected)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "ManualDistributeExpected", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolMinimumStakeChangedIterator is returned from FilterMinimumStakeChanged and is used to iterate over the raw logs and unpacked data for MinimumStakeChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolMinimumStakeChangedIterator struct {
	Event *AnkrStakingPoolMinimumStakeChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolMinimumStakeChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolMinimumStakeChanged)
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
		it.Event = new(AnkrStakingPoolMinimumStakeChanged)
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
func (it *AnkrStakingPoolMinimumStakeChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolMinimumStakeChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolMinimumStakeChanged represents a MinimumStakeChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolMinimumStakeChanged struct {
	PrevValue *big.Int
	NewValue  *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMinimumStakeChanged is a free log retrieval operation binding the contract event 0xdc4a0b2dc1fa27da98de2ac6f8fa373b4be405e1bf69fc3976597b6d56b79abc.
//
// Solidity: event MinimumStakeChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterMinimumStakeChanged(opts *bind.FilterOpts) (*AnkrStakingPoolMinimumStakeChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "MinimumStakeChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolMinimumStakeChangedIterator{contract: _AnkrStakingPool.contract, event: "MinimumStakeChanged", logs: logs, sub: sub}, nil
}

// WatchMinimumStakeChanged is a free log subscription operation binding the contract event 0xdc4a0b2dc1fa27da98de2ac6f8fa373b4be405e1bf69fc3976597b6d56b79abc.
//
// Solidity: event MinimumStakeChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchMinimumStakeChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolMinimumStakeChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "MinimumStakeChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolMinimumStakeChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "MinimumStakeChanged", log); err != nil {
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

// ParseMinimumStakeChanged is a log parse operation binding the contract event 0xdc4a0b2dc1fa27da98de2ac6f8fa373b4be405e1bf69fc3976597b6d56b79abc.
//
// Solidity: event MinimumStakeChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseMinimumStakeChanged(log types.Log) (*AnkrStakingPoolMinimumStakeChanged, error) {
	event := new(AnkrStakingPoolMinimumStakeChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "MinimumStakeChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolMinimumUnstakeChangedIterator is returned from FilterMinimumUnstakeChanged and is used to iterate over the raw logs and unpacked data for MinimumUnstakeChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolMinimumUnstakeChangedIterator struct {
	Event *AnkrStakingPoolMinimumUnstakeChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolMinimumUnstakeChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolMinimumUnstakeChanged)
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
		it.Event = new(AnkrStakingPoolMinimumUnstakeChanged)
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
func (it *AnkrStakingPoolMinimumUnstakeChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolMinimumUnstakeChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolMinimumUnstakeChanged represents a MinimumUnstakeChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolMinimumUnstakeChanged struct {
	PrevValue *big.Int
	NewValue  *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMinimumUnstakeChanged is a free log retrieval operation binding the contract event 0x976e4c5a2502181884199a44267e9ba339f2d071066e4f0ae97600ce4975935c.
//
// Solidity: event MinimumUnstakeChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterMinimumUnstakeChanged(opts *bind.FilterOpts) (*AnkrStakingPoolMinimumUnstakeChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "MinimumUnstakeChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolMinimumUnstakeChangedIterator{contract: _AnkrStakingPool.contract, event: "MinimumUnstakeChanged", logs: logs, sub: sub}, nil
}

// WatchMinimumUnstakeChanged is a free log subscription operation binding the contract event 0x976e4c5a2502181884199a44267e9ba339f2d071066e4f0ae97600ce4975935c.
//
// Solidity: event MinimumUnstakeChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchMinimumUnstakeChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolMinimumUnstakeChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "MinimumUnstakeChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolMinimumUnstakeChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "MinimumUnstakeChanged", log); err != nil {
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

// ParseMinimumUnstakeChanged is a log parse operation binding the contract event 0x976e4c5a2502181884199a44267e9ba339f2d071066e4f0ae97600ce4975935c.
//
// Solidity: event MinimumUnstakeChanged(uint256 prevValue, uint256 newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseMinimumUnstakeChanged(log types.Log) (*AnkrStakingPoolMinimumUnstakeChanged, error) {
	event := new(AnkrStakingPoolMinimumUnstakeChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "MinimumUnstakeChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the AnkrStakingPool contract.
type AnkrStakingPoolOwnershipTransferredIterator struct {
	Event *AnkrStakingPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolOwnershipTransferred)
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
		it.Event = new(AnkrStakingPoolOwnershipTransferred)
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
func (it *AnkrStakingPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolOwnershipTransferred represents a OwnershipTransferred event raised by the AnkrStakingPool contract.
type AnkrStakingPoolOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*AnkrStakingPoolOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolOwnershipTransferredIterator{contract: _AnkrStakingPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolOwnershipTransferred)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseOwnershipTransferred(log types.Log) (*AnkrStakingPoolOwnershipTransferred, error) {
	event := new(AnkrStakingPoolOwnershipTransferred)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolPartnersContractChangedIterator is returned from FilterPartnersContractChanged and is used to iterate over the raw logs and unpacked data for PartnersContractChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolPartnersContractChangedIterator struct {
	Event *AnkrStakingPoolPartnersContractChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolPartnersContractChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolPartnersContractChanged)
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
		it.Event = new(AnkrStakingPoolPartnersContractChanged)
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
func (it *AnkrStakingPoolPartnersContractChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolPartnersContractChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolPartnersContractChanged represents a PartnersContractChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolPartnersContractChanged struct {
	OldValue common.Address
	NewValue common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterPartnersContractChanged is a free log retrieval operation binding the contract event 0x5461284021e7856bd9ba4edd2910f1521ef28d122f87cefab93428ce7e3aff46.
//
// Solidity: event PartnersContractChanged(address oldValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterPartnersContractChanged(opts *bind.FilterOpts) (*AnkrStakingPoolPartnersContractChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "PartnersContractChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolPartnersContractChangedIterator{contract: _AnkrStakingPool.contract, event: "PartnersContractChanged", logs: logs, sub: sub}, nil
}

// WatchPartnersContractChanged is a free log subscription operation binding the contract event 0x5461284021e7856bd9ba4edd2910f1521ef28d122f87cefab93428ce7e3aff46.
//
// Solidity: event PartnersContractChanged(address oldValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchPartnersContractChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolPartnersContractChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "PartnersContractChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolPartnersContractChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "PartnersContractChanged", log); err != nil {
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

// ParsePartnersContractChanged is a log parse operation binding the contract event 0x5461284021e7856bd9ba4edd2910f1521ef28d122f87cefab93428ce7e3aff46.
//
// Solidity: event PartnersContractChanged(address oldValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParsePartnersContractChanged(log types.Log) (*AnkrStakingPoolPartnersContractChanged, error) {
	event := new(AnkrStakingPoolPartnersContractChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "PartnersContractChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolPendingUnstakeIterator is returned from FilterPendingUnstake and is used to iterate over the raw logs and unpacked data for PendingUnstake events raised by the AnkrStakingPool contract.
type AnkrStakingPoolPendingUnstakeIterator struct {
	Event *AnkrStakingPoolPendingUnstake // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolPendingUnstakeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolPendingUnstake)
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
		it.Event = new(AnkrStakingPoolPendingUnstake)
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
func (it *AnkrStakingPoolPendingUnstakeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolPendingUnstakeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolPendingUnstake represents a PendingUnstake event raised by the AnkrStakingPool contract.
type AnkrStakingPoolPendingUnstake struct {
	OwnerAddress    common.Address
	ReceiverAddress common.Address
	Amount          *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPendingUnstake is a free log retrieval operation binding the contract event 0x8bd920adc14654a74328c96f8873d60e6836c1e81079be3a620ec760602dcd8c.
//
// Solidity: event PendingUnstake(address indexed ownerAddress, address indexed receiverAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterPendingUnstake(opts *bind.FilterOpts, ownerAddress []common.Address, receiverAddress []common.Address) (*AnkrStakingPoolPendingUnstakeIterator, error) {

	var ownerAddressRule []interface{}
	for _, ownerAddressItem := range ownerAddress {
		ownerAddressRule = append(ownerAddressRule, ownerAddressItem)
	}
	var receiverAddressRule []interface{}
	for _, receiverAddressItem := range receiverAddress {
		receiverAddressRule = append(receiverAddressRule, receiverAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "PendingUnstake", ownerAddressRule, receiverAddressRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolPendingUnstakeIterator{contract: _AnkrStakingPool.contract, event: "PendingUnstake", logs: logs, sub: sub}, nil
}

// WatchPendingUnstake is a free log subscription operation binding the contract event 0x8bd920adc14654a74328c96f8873d60e6836c1e81079be3a620ec760602dcd8c.
//
// Solidity: event PendingUnstake(address indexed ownerAddress, address indexed receiverAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchPendingUnstake(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolPendingUnstake, ownerAddress []common.Address, receiverAddress []common.Address) (event.Subscription, error) {

	var ownerAddressRule []interface{}
	for _, ownerAddressItem := range ownerAddress {
		ownerAddressRule = append(ownerAddressRule, ownerAddressItem)
	}
	var receiverAddressRule []interface{}
	for _, receiverAddressItem := range receiverAddress {
		receiverAddressRule = append(receiverAddressRule, receiverAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "PendingUnstake", ownerAddressRule, receiverAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolPendingUnstake)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "PendingUnstake", log); err != nil {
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

// ParsePendingUnstake is a log parse operation binding the contract event 0x8bd920adc14654a74328c96f8873d60e6836c1e81079be3a620ec760602dcd8c.
//
// Solidity: event PendingUnstake(address indexed ownerAddress, address indexed receiverAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParsePendingUnstake(log types.Log) (*AnkrStakingPoolPendingUnstake, error) {
	event := new(AnkrStakingPoolPendingUnstake)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "PendingUnstake", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolReceivedIterator is returned from FilterReceived and is used to iterate over the raw logs and unpacked data for Received events raised by the AnkrStakingPool contract.
type AnkrStakingPoolReceivedIterator struct {
	Event *AnkrStakingPoolReceived // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolReceivedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolReceived)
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
		it.Event = new(AnkrStakingPoolReceived)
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
func (it *AnkrStakingPoolReceivedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolReceivedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolReceived represents a Received event raised by the AnkrStakingPool contract.
type AnkrStakingPoolReceived struct {
	From  common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterReceived is a free log retrieval operation binding the contract event 0x88a5966d370b9919b20f3e2c13ff65706f196a4e32cc2c12bf57088f88525874.
//
// Solidity: event Received(address indexed from, uint256 value)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterReceived(opts *bind.FilterOpts, from []common.Address) (*AnkrStakingPoolReceivedIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "Received", fromRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolReceivedIterator{contract: _AnkrStakingPool.contract, event: "Received", logs: logs, sub: sub}, nil
}

// WatchReceived is a free log subscription operation binding the contract event 0x88a5966d370b9919b20f3e2c13ff65706f196a4e32cc2c12bf57088f88525874.
//
// Solidity: event Received(address indexed from, uint256 value)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchReceived(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolReceived, from []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "Received", fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolReceived)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "Received", log); err != nil {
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

// ParseReceived is a log parse operation binding the contract event 0x88a5966d370b9919b20f3e2c13ff65706f196a4e32cc2c12bf57088f88525874.
//
// Solidity: event Received(address indexed from, uint256 value)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseReceived(log types.Log) (*AnkrStakingPoolReceived, error) {
	event := new(AnkrStakingPoolReceived)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "Received", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolRedelegatedIterator is returned from FilterRedelegated and is used to iterate over the raw logs and unpacked data for Redelegated events raised by the AnkrStakingPool contract.
type AnkrStakingPoolRedelegatedIterator struct {
	Event *AnkrStakingPoolRedelegated // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolRedelegatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolRedelegated)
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
		it.Event = new(AnkrStakingPoolRedelegated)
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
func (it *AnkrStakingPoolRedelegatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolRedelegatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolRedelegated represents a Redelegated event raised by the AnkrStakingPool contract.
type AnkrStakingPoolRedelegated struct {
	ValidatorSrc common.Address
	ValidatorDst common.Address
	Amount       *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRedelegated is a free log retrieval operation binding the contract event 0x78d93753d5a8009153a294711a82a3d1ba802938d66537c1b9142a053782d693.
//
// Solidity: event Redelegated(address indexed validatorSrc, address indexed validatorDst, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterRedelegated(opts *bind.FilterOpts, validatorSrc []common.Address, validatorDst []common.Address) (*AnkrStakingPoolRedelegatedIterator, error) {

	var validatorSrcRule []interface{}
	for _, validatorSrcItem := range validatorSrc {
		validatorSrcRule = append(validatorSrcRule, validatorSrcItem)
	}
	var validatorDstRule []interface{}
	for _, validatorDstItem := range validatorDst {
		validatorDstRule = append(validatorDstRule, validatorDstItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "Redelegated", validatorSrcRule, validatorDstRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolRedelegatedIterator{contract: _AnkrStakingPool.contract, event: "Redelegated", logs: logs, sub: sub}, nil
}

// WatchRedelegated is a free log subscription operation binding the contract event 0x78d93753d5a8009153a294711a82a3d1ba802938d66537c1b9142a053782d693.
//
// Solidity: event Redelegated(address indexed validatorSrc, address indexed validatorDst, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchRedelegated(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolRedelegated, validatorSrc []common.Address, validatorDst []common.Address) (event.Subscription, error) {

	var validatorSrcRule []interface{}
	for _, validatorSrcItem := range validatorSrc {
		validatorSrcRule = append(validatorSrcRule, validatorSrcItem)
	}
	var validatorDstRule []interface{}
	for _, validatorDstItem := range validatorDst {
		validatorDstRule = append(validatorDstRule, validatorDstItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "Redelegated", validatorSrcRule, validatorDstRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolRedelegated)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "Redelegated", log); err != nil {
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

// ParseRedelegated is a log parse operation binding the contract event 0x78d93753d5a8009153a294711a82a3d1ba802938d66537c1b9142a053782d693.
//
// Solidity: event Redelegated(address indexed validatorSrc, address indexed validatorDst, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseRedelegated(log types.Log) (*AnkrStakingPoolRedelegated, error) {
	event := new(AnkrStakingPoolRedelegated)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "Redelegated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolReferralCodeIterator is returned from FilterReferralCode and is used to iterate over the raw logs and unpacked data for ReferralCode events raised by the AnkrStakingPool contract.
type AnkrStakingPoolReferralCodeIterator struct {
	Event *AnkrStakingPoolReferralCode // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolReferralCodeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolReferralCode)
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
		it.Event = new(AnkrStakingPoolReferralCode)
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
func (it *AnkrStakingPoolReferralCodeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolReferralCodeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolReferralCode represents a ReferralCode event raised by the AnkrStakingPool contract.
type AnkrStakingPoolReferralCode struct {
	Code [32]byte
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterReferralCode is a free log retrieval operation binding the contract event 0x3c16de186f1ef5ecb8049424d69d8038355dfdd932e194e95067b0dadd052598.
//
// Solidity: event ReferralCode(bytes32 indexed code)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterReferralCode(opts *bind.FilterOpts, code [][32]byte) (*AnkrStakingPoolReferralCodeIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "ReferralCode", codeRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolReferralCodeIterator{contract: _AnkrStakingPool.contract, event: "ReferralCode", logs: logs, sub: sub}, nil
}

// WatchReferralCode is a free log subscription operation binding the contract event 0x3c16de186f1ef5ecb8049424d69d8038355dfdd932e194e95067b0dadd052598.
//
// Solidity: event ReferralCode(bytes32 indexed code)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchReferralCode(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolReferralCode, code [][32]byte) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "ReferralCode", codeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolReferralCode)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "ReferralCode", log); err != nil {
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

// ParseReferralCode is a log parse operation binding the contract event 0x3c16de186f1ef5ecb8049424d69d8038355dfdd932e194e95067b0dadd052598.
//
// Solidity: event ReferralCode(bytes32 indexed code)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseReferralCode(log types.Log) (*AnkrStakingPoolReferralCode, error) {
	event := new(AnkrStakingPoolReferralCode)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "ReferralCode", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolRewardsClaimedIterator is returned from FilterRewardsClaimed and is used to iterate over the raw logs and unpacked data for RewardsClaimed events raised by the AnkrStakingPool contract.
type AnkrStakingPoolRewardsClaimedIterator struct {
	Event *AnkrStakingPoolRewardsClaimed // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolRewardsClaimedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolRewardsClaimed)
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
		it.Event = new(AnkrStakingPoolRewardsClaimed)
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
func (it *AnkrStakingPoolRewardsClaimedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolRewardsClaimedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolRewardsClaimed represents a RewardsClaimed event raised by the AnkrStakingPool contract.
type AnkrStakingPoolRewardsClaimed struct {
	ReceiverAddress common.Address
	Claimer         common.Address
	Amount          *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterRewardsClaimed is a free log retrieval operation binding the contract event 0x9310ccfcb8de723f578a9e4282ea9f521f05ae40dc08f3068dfad528a65ee3c7.
//
// Solidity: event RewardsClaimed(address indexed receiverAddress, address claimer, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterRewardsClaimed(opts *bind.FilterOpts, receiverAddress []common.Address) (*AnkrStakingPoolRewardsClaimedIterator, error) {

	var receiverAddressRule []interface{}
	for _, receiverAddressItem := range receiverAddress {
		receiverAddressRule = append(receiverAddressRule, receiverAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "RewardsClaimed", receiverAddressRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolRewardsClaimedIterator{contract: _AnkrStakingPool.contract, event: "RewardsClaimed", logs: logs, sub: sub}, nil
}

// WatchRewardsClaimed is a free log subscription operation binding the contract event 0x9310ccfcb8de723f578a9e4282ea9f521f05ae40dc08f3068dfad528a65ee3c7.
//
// Solidity: event RewardsClaimed(address indexed receiverAddress, address claimer, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchRewardsClaimed(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolRewardsClaimed, receiverAddress []common.Address) (event.Subscription, error) {

	var receiverAddressRule []interface{}
	for _, receiverAddressItem := range receiverAddress {
		receiverAddressRule = append(receiverAddressRule, receiverAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "RewardsClaimed", receiverAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolRewardsClaimed)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "RewardsClaimed", log); err != nil {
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

// ParseRewardsClaimed is a log parse operation binding the contract event 0x9310ccfcb8de723f578a9e4282ea9f521f05ae40dc08f3068dfad528a65ee3c7.
//
// Solidity: event RewardsClaimed(address indexed receiverAddress, address claimer, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseRewardsClaimed(log types.Log) (*AnkrStakingPoolRewardsClaimed, error) {
	event := new(AnkrStakingPoolRewardsClaimed)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "RewardsClaimed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolRewardsDistributedIterator is returned from FilterRewardsDistributed and is used to iterate over the raw logs and unpacked data for RewardsDistributed events raised by the AnkrStakingPool contract.
type AnkrStakingPoolRewardsDistributedIterator struct {
	Event *AnkrStakingPoolRewardsDistributed // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolRewardsDistributedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolRewardsDistributed)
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
		it.Event = new(AnkrStakingPoolRewardsDistributed)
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
func (it *AnkrStakingPoolRewardsDistributedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolRewardsDistributedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolRewardsDistributed represents a RewardsDistributed event raised by the AnkrStakingPool contract.
type AnkrStakingPoolRewardsDistributed struct {
	Claimers []common.Address
	Amounts  []*big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRewardsDistributed is a free log retrieval operation binding the contract event 0xe69d325558610ba73c441901deb46d7f251108348dc5dc9447e8866774c12edc.
//
// Solidity: event RewardsDistributed(address[] claimers, uint256[] amounts)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterRewardsDistributed(opts *bind.FilterOpts) (*AnkrStakingPoolRewardsDistributedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "RewardsDistributed")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolRewardsDistributedIterator{contract: _AnkrStakingPool.contract, event: "RewardsDistributed", logs: logs, sub: sub}, nil
}

// WatchRewardsDistributed is a free log subscription operation binding the contract event 0xe69d325558610ba73c441901deb46d7f251108348dc5dc9447e8866774c12edc.
//
// Solidity: event RewardsDistributed(address[] claimers, uint256[] amounts)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchRewardsDistributed(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolRewardsDistributed) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "RewardsDistributed")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolRewardsDistributed)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "RewardsDistributed", log); err != nil {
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

// ParseRewardsDistributed is a log parse operation binding the contract event 0xe69d325558610ba73c441901deb46d7f251108348dc5dc9447e8866774c12edc.
//
// Solidity: event RewardsDistributed(address[] claimers, uint256[] amounts)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseRewardsDistributed(log types.Log) (*AnkrStakingPoolRewardsDistributed, error) {
	event := new(AnkrStakingPoolRewardsDistributed)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "RewardsDistributed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolStakedIterator is returned from FilterStaked and is used to iterate over the raw logs and unpacked data for Staked events raised by the AnkrStakingPool contract.
type AnkrStakingPoolStakedIterator struct {
	Event *AnkrStakingPoolStaked // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolStakedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolStaked)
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
		it.Event = new(AnkrStakingPoolStaked)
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
func (it *AnkrStakingPoolStakedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolStakedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolStaked represents a Staked event raised by the AnkrStakingPool contract.
type AnkrStakingPoolStaked struct {
	Staker     common.Address
	Amount     *big.Int
	Shares     *big.Int
	IsRebasing bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterStaked is a free log retrieval operation binding the contract event 0x3df45cb339f96ae4bdb793efcb6e22100dd0dc4fd739a4ee2033fe67ea35af96.
//
// Solidity: event Staked(address indexed staker, uint256 amount, uint256 shares, bool indexed isRebasing)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterStaked(opts *bind.FilterOpts, staker []common.Address, isRebasing []bool) (*AnkrStakingPoolStakedIterator, error) {

	var stakerRule []interface{}
	for _, stakerItem := range staker {
		stakerRule = append(stakerRule, stakerItem)
	}

	var isRebasingRule []interface{}
	for _, isRebasingItem := range isRebasing {
		isRebasingRule = append(isRebasingRule, isRebasingItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "Staked", stakerRule, isRebasingRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolStakedIterator{contract: _AnkrStakingPool.contract, event: "Staked", logs: logs, sub: sub}, nil
}

// WatchStaked is a free log subscription operation binding the contract event 0x3df45cb339f96ae4bdb793efcb6e22100dd0dc4fd739a4ee2033fe67ea35af96.
//
// Solidity: event Staked(address indexed staker, uint256 amount, uint256 shares, bool indexed isRebasing)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchStaked(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolStaked, staker []common.Address, isRebasing []bool) (event.Subscription, error) {

	var stakerRule []interface{}
	for _, stakerItem := range staker {
		stakerRule = append(stakerRule, stakerItem)
	}

	var isRebasingRule []interface{}
	for _, isRebasingItem := range isRebasing {
		isRebasingRule = append(isRebasingRule, isRebasingItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "Staked", stakerRule, isRebasingRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolStaked)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "Staked", log); err != nil {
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

// ParseStaked is a log parse operation binding the contract event 0x3df45cb339f96ae4bdb793efcb6e22100dd0dc4fd739a4ee2033fe67ea35af96.
//
// Solidity: event Staked(address indexed staker, uint256 amount, uint256 shares, bool indexed isRebasing)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseStaked(log types.Log) (*AnkrStakingPoolStaked, error) {
	event := new(AnkrStakingPoolStaked)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "Staked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolStakingContractChangedIterator is returned from FilterStakingContractChanged and is used to iterate over the raw logs and unpacked data for StakingContractChanged events raised by the AnkrStakingPool contract.
type AnkrStakingPoolStakingContractChangedIterator struct {
	Event *AnkrStakingPoolStakingContractChanged // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolStakingContractChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolStakingContractChanged)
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
		it.Event = new(AnkrStakingPoolStakingContractChanged)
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
func (it *AnkrStakingPoolStakingContractChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolStakingContractChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolStakingContractChanged represents a StakingContractChanged event raised by the AnkrStakingPool contract.
type AnkrStakingPoolStakingContractChanged struct {
	OldValue common.Address
	NewValue common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterStakingContractChanged is a free log retrieval operation binding the contract event 0x4502a0b31e425abf32e0aeda2ff2d41e7daf2be34bce1ff1749ca01f338cd399.
//
// Solidity: event StakingContractChanged(address oldValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterStakingContractChanged(opts *bind.FilterOpts) (*AnkrStakingPoolStakingContractChangedIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "StakingContractChanged")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolStakingContractChangedIterator{contract: _AnkrStakingPool.contract, event: "StakingContractChanged", logs: logs, sub: sub}, nil
}

// WatchStakingContractChanged is a free log subscription operation binding the contract event 0x4502a0b31e425abf32e0aeda2ff2d41e7daf2be34bce1ff1749ca01f338cd399.
//
// Solidity: event StakingContractChanged(address oldValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchStakingContractChanged(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolStakingContractChanged) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "StakingContractChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolStakingContractChanged)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "StakingContractChanged", log); err != nil {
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

// ParseStakingContractChanged is a log parse operation binding the contract event 0x4502a0b31e425abf32e0aeda2ff2d41e7daf2be34bce1ff1749ca01f338cd399.
//
// Solidity: event StakingContractChanged(address oldValue, address newValue)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseStakingContractChanged(log types.Log) (*AnkrStakingPoolStakingContractChanged, error) {
	event := new(AnkrStakingPoolStakingContractChanged)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "StakingContractChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolUndelegatedIterator is returned from FilterUndelegated and is used to iterate over the raw logs and unpacked data for Undelegated events raised by the AnkrStakingPool contract.
type AnkrStakingPoolUndelegatedIterator struct {
	Event *AnkrStakingPoolUndelegated // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolUndelegatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolUndelegated)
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
		it.Event = new(AnkrStakingPoolUndelegated)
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
func (it *AnkrStakingPoolUndelegatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolUndelegatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolUndelegated represents a Undelegated event raised by the AnkrStakingPool contract.
type AnkrStakingPoolUndelegated struct {
	ValidatorAddress common.Address
	Amount           *big.Int
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterUndelegated is a free log retrieval operation binding the contract event 0x4ae68879209bc4b489a38251122202a3653305e3d95a27baf7a5681410c90b38.
//
// Solidity: event Undelegated(address indexed validatorAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterUndelegated(opts *bind.FilterOpts, validatorAddress []common.Address) (*AnkrStakingPoolUndelegatedIterator, error) {

	var validatorAddressRule []interface{}
	for _, validatorAddressItem := range validatorAddress {
		validatorAddressRule = append(validatorAddressRule, validatorAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "Undelegated", validatorAddressRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolUndelegatedIterator{contract: _AnkrStakingPool.contract, event: "Undelegated", logs: logs, sub: sub}, nil
}

// WatchUndelegated is a free log subscription operation binding the contract event 0x4ae68879209bc4b489a38251122202a3653305e3d95a27baf7a5681410c90b38.
//
// Solidity: event Undelegated(address indexed validatorAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchUndelegated(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolUndelegated, validatorAddress []common.Address) (event.Subscription, error) {

	var validatorAddressRule []interface{}
	for _, validatorAddressItem := range validatorAddress {
		validatorAddressRule = append(validatorAddressRule, validatorAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "Undelegated", validatorAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolUndelegated)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "Undelegated", log); err != nil {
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

// ParseUndelegated is a log parse operation binding the contract event 0x4ae68879209bc4b489a38251122202a3653305e3d95a27baf7a5681410c90b38.
//
// Solidity: event Undelegated(address indexed validatorAddress, uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseUndelegated(log types.Log) (*AnkrStakingPoolUndelegated, error) {
	event := new(AnkrStakingPoolUndelegated)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "Undelegated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolUndelegatedWithdrawnIterator is returned from FilterUndelegatedWithdrawn and is used to iterate over the raw logs and unpacked data for UndelegatedWithdrawn events raised by the AnkrStakingPool contract.
type AnkrStakingPoolUndelegatedWithdrawnIterator struct {
	Event *AnkrStakingPoolUndelegatedWithdrawn // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolUndelegatedWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolUndelegatedWithdrawn)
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
		it.Event = new(AnkrStakingPoolUndelegatedWithdrawn)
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
func (it *AnkrStakingPoolUndelegatedWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolUndelegatedWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolUndelegatedWithdrawn represents a UndelegatedWithdrawn event raised by the AnkrStakingPool contract.
type AnkrStakingPoolUndelegatedWithdrawn struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterUndelegatedWithdrawn is a free log retrieval operation binding the contract event 0x4be03e7939ff95eed3ead9b5b22290fdae9286722f782e628265ec814ff8ab1d.
//
// Solidity: event UndelegatedWithdrawn(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterUndelegatedWithdrawn(opts *bind.FilterOpts) (*AnkrStakingPoolUndelegatedWithdrawnIterator, error) {

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "UndelegatedWithdrawn")
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolUndelegatedWithdrawnIterator{contract: _AnkrStakingPool.contract, event: "UndelegatedWithdrawn", logs: logs, sub: sub}, nil
}

// WatchUndelegatedWithdrawn is a free log subscription operation binding the contract event 0x4be03e7939ff95eed3ead9b5b22290fdae9286722f782e628265ec814ff8ab1d.
//
// Solidity: event UndelegatedWithdrawn(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchUndelegatedWithdrawn(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolUndelegatedWithdrawn) (event.Subscription, error) {

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "UndelegatedWithdrawn")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolUndelegatedWithdrawn)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "UndelegatedWithdrawn", log); err != nil {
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

// ParseUndelegatedWithdrawn is a log parse operation binding the contract event 0x4be03e7939ff95eed3ead9b5b22290fdae9286722f782e628265ec814ff8ab1d.
//
// Solidity: event UndelegatedWithdrawn(uint256 amount)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseUndelegatedWithdrawn(log types.Log) (*AnkrStakingPoolUndelegatedWithdrawn, error) {
	event := new(AnkrStakingPoolUndelegatedWithdrawn)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "UndelegatedWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolUnstakedIterator is returned from FilterUnstaked and is used to iterate over the raw logs and unpacked data for Unstaked events raised by the AnkrStakingPool contract.
type AnkrStakingPoolUnstakedIterator struct {
	Event *AnkrStakingPoolUnstaked // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolUnstakedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolUnstaked)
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
		it.Event = new(AnkrStakingPoolUnstaked)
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
func (it *AnkrStakingPoolUnstakedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolUnstakedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolUnstaked represents a Unstaked event raised by the AnkrStakingPool contract.
type AnkrStakingPoolUnstaked struct {
	OwnerAddress    common.Address
	ReceiverAddress common.Address
	Amount          *big.Int
	Shares          *big.Int
	IsRebasing      bool
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterUnstaked is a free log retrieval operation binding the contract event 0xad145f1b26afda04058ac140badd5b2ae9369e46bf2e2a519fcdb40b65289c4a.
//
// Solidity: event Unstaked(address indexed ownerAddress, address indexed receiverAddress, uint256 amount, uint256 shares, bool indexed isRebasing)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterUnstaked(opts *bind.FilterOpts, ownerAddress []common.Address, receiverAddress []common.Address, isRebasing []bool) (*AnkrStakingPoolUnstakedIterator, error) {

	var ownerAddressRule []interface{}
	for _, ownerAddressItem := range ownerAddress {
		ownerAddressRule = append(ownerAddressRule, ownerAddressItem)
	}
	var receiverAddressRule []interface{}
	for _, receiverAddressItem := range receiverAddress {
		receiverAddressRule = append(receiverAddressRule, receiverAddressItem)
	}

	var isRebasingRule []interface{}
	for _, isRebasingItem := range isRebasing {
		isRebasingRule = append(isRebasingRule, isRebasingItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "Unstaked", ownerAddressRule, receiverAddressRule, isRebasingRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolUnstakedIterator{contract: _AnkrStakingPool.contract, event: "Unstaked", logs: logs, sub: sub}, nil
}

// WatchUnstaked is a free log subscription operation binding the contract event 0xad145f1b26afda04058ac140badd5b2ae9369e46bf2e2a519fcdb40b65289c4a.
//
// Solidity: event Unstaked(address indexed ownerAddress, address indexed receiverAddress, uint256 amount, uint256 shares, bool indexed isRebasing)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchUnstaked(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolUnstaked, ownerAddress []common.Address, receiverAddress []common.Address, isRebasing []bool) (event.Subscription, error) {

	var ownerAddressRule []interface{}
	for _, ownerAddressItem := range ownerAddress {
		ownerAddressRule = append(ownerAddressRule, ownerAddressItem)
	}
	var receiverAddressRule []interface{}
	for _, receiverAddressItem := range receiverAddress {
		receiverAddressRule = append(receiverAddressRule, receiverAddressItem)
	}

	var isRebasingRule []interface{}
	for _, isRebasingItem := range isRebasing {
		isRebasingRule = append(isRebasingRule, isRebasingItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "Unstaked", ownerAddressRule, receiverAddressRule, isRebasingRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolUnstaked)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "Unstaked", log); err != nil {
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

// ParseUnstaked is a log parse operation binding the contract event 0xad145f1b26afda04058ac140badd5b2ae9369e46bf2e2a519fcdb40b65289c4a.
//
// Solidity: event Unstaked(address indexed ownerAddress, address indexed receiverAddress, uint256 amount, uint256 shares, bool indexed isRebasing)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseUnstaked(log types.Log) (*AnkrStakingPoolUnstaked, error) {
	event := new(AnkrStakingPoolUnstaked)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "Unstaked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolValidatorAddedIterator is returned from FilterValidatorAdded and is used to iterate over the raw logs and unpacked data for ValidatorAdded events raised by the AnkrStakingPool contract.
type AnkrStakingPoolValidatorAddedIterator struct {
	Event *AnkrStakingPoolValidatorAdded // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolValidatorAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolValidatorAdded)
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
		it.Event = new(AnkrStakingPoolValidatorAdded)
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
func (it *AnkrStakingPoolValidatorAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolValidatorAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolValidatorAdded represents a ValidatorAdded event raised by the AnkrStakingPool contract.
type AnkrStakingPoolValidatorAdded struct {
	ValidatorAddress common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterValidatorAdded is a free log retrieval operation binding the contract event 0xe366c1c0452ed8eec96861e9e54141ebff23c9ec89fe27b996b45f5ec3884987.
//
// Solidity: event ValidatorAdded(address indexed validatorAddress)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterValidatorAdded(opts *bind.FilterOpts, validatorAddress []common.Address) (*AnkrStakingPoolValidatorAddedIterator, error) {

	var validatorAddressRule []interface{}
	for _, validatorAddressItem := range validatorAddress {
		validatorAddressRule = append(validatorAddressRule, validatorAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "ValidatorAdded", validatorAddressRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolValidatorAddedIterator{contract: _AnkrStakingPool.contract, event: "ValidatorAdded", logs: logs, sub: sub}, nil
}

// WatchValidatorAdded is a free log subscription operation binding the contract event 0xe366c1c0452ed8eec96861e9e54141ebff23c9ec89fe27b996b45f5ec3884987.
//
// Solidity: event ValidatorAdded(address indexed validatorAddress)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchValidatorAdded(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolValidatorAdded, validatorAddress []common.Address) (event.Subscription, error) {

	var validatorAddressRule []interface{}
	for _, validatorAddressItem := range validatorAddress {
		validatorAddressRule = append(validatorAddressRule, validatorAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "ValidatorAdded", validatorAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolValidatorAdded)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "ValidatorAdded", log); err != nil {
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

// ParseValidatorAdded is a log parse operation binding the contract event 0xe366c1c0452ed8eec96861e9e54141ebff23c9ec89fe27b996b45f5ec3884987.
//
// Solidity: event ValidatorAdded(address indexed validatorAddress)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseValidatorAdded(log types.Log) (*AnkrStakingPoolValidatorAdded, error) {
	event := new(AnkrStakingPoolValidatorAdded)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "ValidatorAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AnkrStakingPoolValidatorRemovedIterator is returned from FilterValidatorRemoved and is used to iterate over the raw logs and unpacked data for ValidatorRemoved events raised by the AnkrStakingPool contract.
type AnkrStakingPoolValidatorRemovedIterator struct {
	Event *AnkrStakingPoolValidatorRemoved // Event containing the contract specifics and raw log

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
func (it *AnkrStakingPoolValidatorRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AnkrStakingPoolValidatorRemoved)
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
		it.Event = new(AnkrStakingPoolValidatorRemoved)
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
func (it *AnkrStakingPoolValidatorRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AnkrStakingPoolValidatorRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AnkrStakingPoolValidatorRemoved represents a ValidatorRemoved event raised by the AnkrStakingPool contract.
type AnkrStakingPoolValidatorRemoved struct {
	ValidatorAddress common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterValidatorRemoved is a free log retrieval operation binding the contract event 0xe1434e25d6611e0db941968fdc97811c982ac1602e951637d206f5fdda9dd8f1.
//
// Solidity: event ValidatorRemoved(address indexed validatorAddress)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) FilterValidatorRemoved(opts *bind.FilterOpts, validatorAddress []common.Address) (*AnkrStakingPoolValidatorRemovedIterator, error) {

	var validatorAddressRule []interface{}
	for _, validatorAddressItem := range validatorAddress {
		validatorAddressRule = append(validatorAddressRule, validatorAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.FilterLogs(opts, "ValidatorRemoved", validatorAddressRule)
	if err != nil {
		return nil, err
	}
	return &AnkrStakingPoolValidatorRemovedIterator{contract: _AnkrStakingPool.contract, event: "ValidatorRemoved", logs: logs, sub: sub}, nil
}

// WatchValidatorRemoved is a free log subscription operation binding the contract event 0xe1434e25d6611e0db941968fdc97811c982ac1602e951637d206f5fdda9dd8f1.
//
// Solidity: event ValidatorRemoved(address indexed validatorAddress)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) WatchValidatorRemoved(opts *bind.WatchOpts, sink chan<- *AnkrStakingPoolValidatorRemoved, validatorAddress []common.Address) (event.Subscription, error) {

	var validatorAddressRule []interface{}
	for _, validatorAddressItem := range validatorAddress {
		validatorAddressRule = append(validatorAddressRule, validatorAddressItem)
	}

	logs, sub, err := _AnkrStakingPool.contract.WatchLogs(opts, "ValidatorRemoved", validatorAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AnkrStakingPoolValidatorRemoved)
				if err := _AnkrStakingPool.contract.UnpackLog(event, "ValidatorRemoved", log); err != nil {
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

// ParseValidatorRemoved is a log parse operation binding the contract event 0xe1434e25d6611e0db941968fdc97811c982ac1602e951637d206f5fdda9dd8f1.
//
// Solidity: event ValidatorRemoved(address indexed validatorAddress)
func (_AnkrStakingPool *AnkrStakingPoolFilterer) ParseValidatorRemoved(log types.Log) (*AnkrStakingPoolValidatorRemoved, error) {
	event := new(AnkrStakingPoolValidatorRemoved)
	if err := _AnkrStakingPool.contract.UnpackLog(event, "ValidatorRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
