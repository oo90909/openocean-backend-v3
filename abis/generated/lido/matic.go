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

// IStMATICRequestWithdraw is an auto generated low-level Go binding around an user-defined struct.
type IStMATICRequestWithdraw struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}

// LidoMaticMetaData contains all meta data concerning the LidoMatic contract.
var LidoMaticMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_id\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_amountClaimed\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amountBurned\",\"type\":\"uint256\"}],\"name\":\"ClaimTokensEvent\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"validatorShare\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"amountClaimed\",\"type\":\"uint256\"}],\"name\":\"ClaimTotalDelegatedEvent\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_amountDelegated\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_remainder\",\"type\":\"uint256\"}],\"name\":\"DelegateEvent\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"DistributeRewardsEvent\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_referral\",\"type\":\"address\"}],\"name\":\"RequestWithdrawEvent\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldDaoAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newDaoAddress\",\"type\":\"address\"}],\"name\":\"SetDaoAddress\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_delegationLowerBound\",\"type\":\"uint256\"}],\"name\":\"SetDelegationLowerBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"daoFee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"operatorsFee\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"insuranceFee\",\"type\":\"uint256\"}],\"name\":\"SetFees\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldFxStateRootTunnel\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newFxStateRootTunnel\",\"type\":\"address\"}],\"name\":\"SetFxStateRootTunnel\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_newInsuranceAddress\",\"type\":\"address\"}],\"name\":\"SetInsuranceAddress\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oldLidoNFT\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newLidoNFT\",\"type\":\"address\"}],\"name\":\"SetLidoNFT\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_newNodeOperatorRegistryAddress\",\"type\":\"address\"}],\"name\":\"SetNodeOperatorRegistryAddress\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"oldProtocolFee\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"newProtocolFee\",\"type\":\"uint8\"}],\"name\":\"SetProtocolFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"oldRewardDistributionLowerBound\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newRewardDistributionLowerBound\",\"type\":\"uint256\"}],\"name\":\"SetRewardDistributionLowerBound\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_referral\",\"type\":\"address\"}],\"name\":\"SubmitEvent\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"oldVersion\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"string\",\"name\":\"newVersion\",\"type\":\"string\"}],\"name\":\"Version\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"WithdrawTotalDelegatedEvent\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DAO\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSE_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"UNPAUSE_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"calculatePendingBufferedTokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"pendingBufferedTokens\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_tokenId\",\"type\":\"uint256\"}],\"name\":\"claimTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_index\",\"type\":\"uint256\"}],\"name\":\"claimTokensFromValidatorToContract\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amountInMatic\",\"type\":\"uint256\"}],\"name\":\"convertMaticToStMatic\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInStMatic\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalStMaticSupply\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalPooledMatic\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amountInStMatic\",\"type\":\"uint256\"}],\"name\":\"convertStMaticToMatic\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountInMatic\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalStMaticAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalPooledMatic\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dao\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"subtractedValue\",\"type\":\"uint256\"}],\"name\":\"decreaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"delegate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"delegationLowerBound\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"distributeRewards\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"entityFees\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"dao\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"operators\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"insurance\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fxStateRootTunnel\",\"outputs\":[{\"internalType\":\"contractIFxStateRootTunnel\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIValidatorShare\",\"name\":\"_validatorShare\",\"type\":\"address\"}],\"name\":\"getLiquidRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_tokenId\",\"type\":\"uint256\"}],\"name\":\"getMaticFromTokenId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_tokenId\",\"type\":\"uint256\"}],\"name\":\"getToken2WithdrawRequests\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount2WithdrawFromStMATIC\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"validatorNonce\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"requestEpoch\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"internalType\":\"structIStMATIC.RequestWithdraw[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalPooledMatic\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIValidatorShare\",\"name\":\"_validatorShare\",\"type\":\"address\"}],\"name\":\"getTotalStake\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalStakeAcrossAllValidators\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalWithdrawRequest\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amount2WithdrawFromStMATIC\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"validatorNonce\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"requestEpoch\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"internalType\":\"structIStMATIC.RequestWithdraw[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"addedValue\",\"type\":\"uint256\"}],\"name\":\"increaseAllowance\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_nodeOperatorRegistry\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_dao\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_insurance\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_stakeManager\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_poLidoNFT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_fxStateRootTunnel\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"insurance\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"lastWithdrawnValidatorId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nodeOperatorRegistry\",\"outputs\":[{\"internalType\":\"contractINodeOperatorRegistry\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"poLidoNFT\",\"outputs\":[{\"internalType\":\"contractIPoLidoNFT\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"protocolFee\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rebalanceDelegatedTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_referral\",\"type\":\"address\"}],\"name\":\"requestWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reservedFunds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rewardDistributionLowerBound\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newDAO\",\"type\":\"address\"}],\"name\":\"setDaoAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_delegationLowerBound\",\"type\":\"uint256\"}],\"name\":\"setDelegationLowerBound\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"_daoFee\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"_operatorsFee\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"_insuranceFee\",\"type\":\"uint8\"}],\"name\":\"setFees\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newFxStateRootTunnel\",\"type\":\"address\"}],\"name\":\"setFxStateRootTunnel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"setInsuranceAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_address\",\"type\":\"address\"}],\"name\":\"setNodeOperatorRegistryAddress\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newLidoNFT\",\"type\":\"address\"}],\"name\":\"setPoLidoNFT\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"_newProtocolFee\",\"type\":\"uint8\"}],\"name\":\"setProtocolFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_newRewardDistributionLowerBound\",\"type\":\"uint256\"}],\"name\":\"setRewardDistributionLowerBound\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_newVersion\",\"type\":\"string\"}],\"name\":\"setVersion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"stMaticWithdrawRequest\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount2WithdrawFromStMATIC\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"validatorNonce\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"requestEpoch\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeManager\",\"outputs\":[{\"internalType\":\"contractIStakeManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_referral\",\"type\":\"address\"}],\"name\":\"submit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"submitHandler\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"submitThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"token\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"token2WithdrawRequest\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount2WithdrawFromStMATIC\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"validatorNonce\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"requestEpoch\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"token2WithdrawRequests\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount2WithdrawFromStMATIC\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"validatorNonce\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"requestEpoch\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"validatorAddress\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalBuffered\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_validatorShare\",\"type\":\"address\"}],\"name\":\"withdrawTotalDelegated\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// LidoMaticABI is the input ABI used to generate the binding from.
// Deprecated: Use LidoMaticMetaData.ABI instead.
var LidoMaticABI = LidoMaticMetaData.ABI

// LidoMatic is an auto generated Go binding around an Ethereum contract.
type LidoMatic struct {
	LidoMaticCaller     // Read-only binding to the contract
	LidoMaticTransactor // Write-only binding to the contract
	LidoMaticFilterer   // Log filterer for contract events
}

// LidoMaticCaller is an auto generated read-only Go binding around an Ethereum contract.
type LidoMaticCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LidoMaticTransactor is an auto generated write-only Go binding around an Ethereum contract.
type LidoMaticTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LidoMaticFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type LidoMaticFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LidoMaticSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type LidoMaticSession struct {
	Contract     *LidoMatic        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LidoMaticCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type LidoMaticCallerSession struct {
	Contract *LidoMaticCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// LidoMaticTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type LidoMaticTransactorSession struct {
	Contract     *LidoMaticTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// LidoMaticRaw is an auto generated low-level Go binding around an Ethereum contract.
type LidoMaticRaw struct {
	Contract *LidoMatic // Generic contract binding to access the raw methods on
}

// LidoMaticCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type LidoMaticCallerRaw struct {
	Contract *LidoMaticCaller // Generic read-only contract binding to access the raw methods on
}

// LidoMaticTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type LidoMaticTransactorRaw struct {
	Contract *LidoMaticTransactor // Generic write-only contract binding to access the raw methods on
}

// NewLidoMatic creates a new instance of LidoMatic, bound to a specific deployed contract.
func NewLidoMatic(address common.Address, backend bind.ContractBackend) (*LidoMatic, error) {
	contract, err := bindLidoMatic(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &LidoMatic{LidoMaticCaller: LidoMaticCaller{contract: contract}, LidoMaticTransactor: LidoMaticTransactor{contract: contract}, LidoMaticFilterer: LidoMaticFilterer{contract: contract}}, nil
}

// NewLidoMaticCaller creates a new read-only instance of LidoMatic, bound to a specific deployed contract.
func NewLidoMaticCaller(address common.Address, caller bind.ContractCaller) (*LidoMaticCaller, error) {
	contract, err := bindLidoMatic(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &LidoMaticCaller{contract: contract}, nil
}

// NewLidoMaticTransactor creates a new write-only instance of LidoMatic, bound to a specific deployed contract.
func NewLidoMaticTransactor(address common.Address, transactor bind.ContractTransactor) (*LidoMaticTransactor, error) {
	contract, err := bindLidoMatic(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &LidoMaticTransactor{contract: contract}, nil
}

// NewLidoMaticFilterer creates a new log filterer instance of LidoMatic, bound to a specific deployed contract.
func NewLidoMaticFilterer(address common.Address, filterer bind.ContractFilterer) (*LidoMaticFilterer, error) {
	contract, err := bindLidoMatic(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &LidoMaticFilterer{contract: contract}, nil
}

// bindLidoMatic binds a generic wrapper to an already deployed contract.
func bindLidoMatic(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := LidoMaticMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LidoMatic *LidoMaticRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LidoMatic.Contract.LidoMaticCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LidoMatic *LidoMaticRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoMatic.Contract.LidoMaticTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LidoMatic *LidoMaticRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LidoMatic.Contract.LidoMaticTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LidoMatic *LidoMaticCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LidoMatic.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LidoMatic *LidoMaticTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoMatic.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LidoMatic *LidoMaticTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LidoMatic.Contract.contract.Transact(opts, method, params...)
}

// DAO is a free data retrieval call binding the contract method 0x98fabd3a.
//
// Solidity: function DAO() view returns(bytes32)
func (_LidoMatic *LidoMaticCaller) DAO(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "DAO")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DAO is a free data retrieval call binding the contract method 0x98fabd3a.
//
// Solidity: function DAO() view returns(bytes32)
func (_LidoMatic *LidoMaticSession) DAO() ([32]byte, error) {
	return _LidoMatic.Contract.DAO(&_LidoMatic.CallOpts)
}

// DAO is a free data retrieval call binding the contract method 0x98fabd3a.
//
// Solidity: function DAO() view returns(bytes32)
func (_LidoMatic *LidoMaticCallerSession) DAO() ([32]byte, error) {
	return _LidoMatic.Contract.DAO(&_LidoMatic.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _LidoMatic.Contract.DEFAULTADMINROLE(&_LidoMatic.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _LidoMatic.Contract.DEFAULTADMINROLE(&_LidoMatic.CallOpts)
}

// PAUSEROLE is a free data retrieval call binding the contract method 0x389ed267.
//
// Solidity: function PAUSE_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticCaller) PAUSEROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "PAUSE_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSEROLE is a free data retrieval call binding the contract method 0x389ed267.
//
// Solidity: function PAUSE_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticSession) PAUSEROLE() ([32]byte, error) {
	return _LidoMatic.Contract.PAUSEROLE(&_LidoMatic.CallOpts)
}

// PAUSEROLE is a free data retrieval call binding the contract method 0x389ed267.
//
// Solidity: function PAUSE_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticCallerSession) PAUSEROLE() ([32]byte, error) {
	return _LidoMatic.Contract.PAUSEROLE(&_LidoMatic.CallOpts)
}

// UNPAUSEROLE is a free data retrieval call binding the contract method 0x309756fb.
//
// Solidity: function UNPAUSE_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticCaller) UNPAUSEROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "UNPAUSE_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// UNPAUSEROLE is a free data retrieval call binding the contract method 0x309756fb.
//
// Solidity: function UNPAUSE_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticSession) UNPAUSEROLE() ([32]byte, error) {
	return _LidoMatic.Contract.UNPAUSEROLE(&_LidoMatic.CallOpts)
}

// UNPAUSEROLE is a free data retrieval call binding the contract method 0x309756fb.
//
// Solidity: function UNPAUSE_ROLE() view returns(bytes32)
func (_LidoMatic *LidoMaticCallerSession) UNPAUSEROLE() ([32]byte, error) {
	return _LidoMatic.Contract.UNPAUSEROLE(&_LidoMatic.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_LidoMatic *LidoMaticCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_LidoMatic *LidoMaticSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _LidoMatic.Contract.Allowance(&_LidoMatic.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _LidoMatic.Contract.Allowance(&_LidoMatic.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_LidoMatic *LidoMaticCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_LidoMatic *LidoMaticSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _LidoMatic.Contract.BalanceOf(&_LidoMatic.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _LidoMatic.Contract.BalanceOf(&_LidoMatic.CallOpts, account)
}

// CalculatePendingBufferedTokens is a free data retrieval call binding the contract method 0xafd290a7.
//
// Solidity: function calculatePendingBufferedTokens() view returns(uint256 pendingBufferedTokens)
func (_LidoMatic *LidoMaticCaller) CalculatePendingBufferedTokens(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "calculatePendingBufferedTokens")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CalculatePendingBufferedTokens is a free data retrieval call binding the contract method 0xafd290a7.
//
// Solidity: function calculatePendingBufferedTokens() view returns(uint256 pendingBufferedTokens)
func (_LidoMatic *LidoMaticSession) CalculatePendingBufferedTokens() (*big.Int, error) {
	return _LidoMatic.Contract.CalculatePendingBufferedTokens(&_LidoMatic.CallOpts)
}

// CalculatePendingBufferedTokens is a free data retrieval call binding the contract method 0xafd290a7.
//
// Solidity: function calculatePendingBufferedTokens() view returns(uint256 pendingBufferedTokens)
func (_LidoMatic *LidoMaticCallerSession) CalculatePendingBufferedTokens() (*big.Int, error) {
	return _LidoMatic.Contract.CalculatePendingBufferedTokens(&_LidoMatic.CallOpts)
}

// ConvertMaticToStMatic is a free data retrieval call binding the contract method 0x917a52f5.
//
// Solidity: function convertMaticToStMatic(uint256 _amountInMatic) view returns(uint256 amountInStMatic, uint256 totalStMaticSupply, uint256 totalPooledMatic)
func (_LidoMatic *LidoMaticCaller) ConvertMaticToStMatic(opts *bind.CallOpts, _amountInMatic *big.Int) (struct {
	AmountInStMatic    *big.Int
	TotalStMaticSupply *big.Int
	TotalPooledMatic   *big.Int
}, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "convertMaticToStMatic", _amountInMatic)

	outstruct := new(struct {
		AmountInStMatic    *big.Int
		TotalStMaticSupply *big.Int
		TotalPooledMatic   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountInStMatic = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.TotalStMaticSupply = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TotalPooledMatic = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// ConvertMaticToStMatic is a free data retrieval call binding the contract method 0x917a52f5.
//
// Solidity: function convertMaticToStMatic(uint256 _amountInMatic) view returns(uint256 amountInStMatic, uint256 totalStMaticSupply, uint256 totalPooledMatic)
func (_LidoMatic *LidoMaticSession) ConvertMaticToStMatic(_amountInMatic *big.Int) (struct {
	AmountInStMatic    *big.Int
	TotalStMaticSupply *big.Int
	TotalPooledMatic   *big.Int
}, error) {
	return _LidoMatic.Contract.ConvertMaticToStMatic(&_LidoMatic.CallOpts, _amountInMatic)
}

// ConvertMaticToStMatic is a free data retrieval call binding the contract method 0x917a52f5.
//
// Solidity: function convertMaticToStMatic(uint256 _amountInMatic) view returns(uint256 amountInStMatic, uint256 totalStMaticSupply, uint256 totalPooledMatic)
func (_LidoMatic *LidoMaticCallerSession) ConvertMaticToStMatic(_amountInMatic *big.Int) (struct {
	AmountInStMatic    *big.Int
	TotalStMaticSupply *big.Int
	TotalPooledMatic   *big.Int
}, error) {
	return _LidoMatic.Contract.ConvertMaticToStMatic(&_LidoMatic.CallOpts, _amountInMatic)
}

// ConvertStMaticToMatic is a free data retrieval call binding the contract method 0xd968447c.
//
// Solidity: function convertStMaticToMatic(uint256 _amountInStMatic) view returns(uint256 amountInMatic, uint256 totalStMaticAmount, uint256 totalPooledMatic)
func (_LidoMatic *LidoMaticCaller) ConvertStMaticToMatic(opts *bind.CallOpts, _amountInStMatic *big.Int) (struct {
	AmountInMatic      *big.Int
	TotalStMaticAmount *big.Int
	TotalPooledMatic   *big.Int
}, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "convertStMaticToMatic", _amountInStMatic)

	outstruct := new(struct {
		AmountInMatic      *big.Int
		TotalStMaticAmount *big.Int
		TotalPooledMatic   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountInMatic = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.TotalStMaticAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TotalPooledMatic = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// ConvertStMaticToMatic is a free data retrieval call binding the contract method 0xd968447c.
//
// Solidity: function convertStMaticToMatic(uint256 _amountInStMatic) view returns(uint256 amountInMatic, uint256 totalStMaticAmount, uint256 totalPooledMatic)
func (_LidoMatic *LidoMaticSession) ConvertStMaticToMatic(_amountInStMatic *big.Int) (struct {
	AmountInMatic      *big.Int
	TotalStMaticAmount *big.Int
	TotalPooledMatic   *big.Int
}, error) {
	return _LidoMatic.Contract.ConvertStMaticToMatic(&_LidoMatic.CallOpts, _amountInStMatic)
}

// ConvertStMaticToMatic is a free data retrieval call binding the contract method 0xd968447c.
//
// Solidity: function convertStMaticToMatic(uint256 _amountInStMatic) view returns(uint256 amountInMatic, uint256 totalStMaticAmount, uint256 totalPooledMatic)
func (_LidoMatic *LidoMaticCallerSession) ConvertStMaticToMatic(_amountInStMatic *big.Int) (struct {
	AmountInMatic      *big.Int
	TotalStMaticAmount *big.Int
	TotalPooledMatic   *big.Int
}, error) {
	return _LidoMatic.Contract.ConvertStMaticToMatic(&_LidoMatic.CallOpts, _amountInStMatic)
}

// Dao is a free data retrieval call binding the contract method 0x4162169f.
//
// Solidity: function dao() view returns(address)
func (_LidoMatic *LidoMaticCaller) Dao(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "dao")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Dao is a free data retrieval call binding the contract method 0x4162169f.
//
// Solidity: function dao() view returns(address)
func (_LidoMatic *LidoMaticSession) Dao() (common.Address, error) {
	return _LidoMatic.Contract.Dao(&_LidoMatic.CallOpts)
}

// Dao is a free data retrieval call binding the contract method 0x4162169f.
//
// Solidity: function dao() view returns(address)
func (_LidoMatic *LidoMaticCallerSession) Dao() (common.Address, error) {
	return _LidoMatic.Contract.Dao(&_LidoMatic.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_LidoMatic *LidoMaticCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_LidoMatic *LidoMaticSession) Decimals() (uint8, error) {
	return _LidoMatic.Contract.Decimals(&_LidoMatic.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_LidoMatic *LidoMaticCallerSession) Decimals() (uint8, error) {
	return _LidoMatic.Contract.Decimals(&_LidoMatic.CallOpts)
}

// DelegationLowerBound is a free data retrieval call binding the contract method 0x0d7abc33.
//
// Solidity: function delegationLowerBound() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) DelegationLowerBound(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "delegationLowerBound")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DelegationLowerBound is a free data retrieval call binding the contract method 0x0d7abc33.
//
// Solidity: function delegationLowerBound() view returns(uint256)
func (_LidoMatic *LidoMaticSession) DelegationLowerBound() (*big.Int, error) {
	return _LidoMatic.Contract.DelegationLowerBound(&_LidoMatic.CallOpts)
}

// DelegationLowerBound is a free data retrieval call binding the contract method 0x0d7abc33.
//
// Solidity: function delegationLowerBound() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) DelegationLowerBound() (*big.Int, error) {
	return _LidoMatic.Contract.DelegationLowerBound(&_LidoMatic.CallOpts)
}

// EntityFees is a free data retrieval call binding the contract method 0x964a7596.
//
// Solidity: function entityFees() view returns(uint8 dao, uint8 operators, uint8 insurance)
func (_LidoMatic *LidoMaticCaller) EntityFees(opts *bind.CallOpts) (struct {
	Dao       uint8
	Operators uint8
	Insurance uint8
}, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "entityFees")

	outstruct := new(struct {
		Dao       uint8
		Operators uint8
		Insurance uint8
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Dao = *abi.ConvertType(out[0], new(uint8)).(*uint8)
	outstruct.Operators = *abi.ConvertType(out[1], new(uint8)).(*uint8)
	outstruct.Insurance = *abi.ConvertType(out[2], new(uint8)).(*uint8)

	return *outstruct, err

}

// EntityFees is a free data retrieval call binding the contract method 0x964a7596.
//
// Solidity: function entityFees() view returns(uint8 dao, uint8 operators, uint8 insurance)
func (_LidoMatic *LidoMaticSession) EntityFees() (struct {
	Dao       uint8
	Operators uint8
	Insurance uint8
}, error) {
	return _LidoMatic.Contract.EntityFees(&_LidoMatic.CallOpts)
}

// EntityFees is a free data retrieval call binding the contract method 0x964a7596.
//
// Solidity: function entityFees() view returns(uint8 dao, uint8 operators, uint8 insurance)
func (_LidoMatic *LidoMaticCallerSession) EntityFees() (struct {
	Dao       uint8
	Operators uint8
	Insurance uint8
}, error) {
	return _LidoMatic.Contract.EntityFees(&_LidoMatic.CallOpts)
}

// FxStateRootTunnel is a free data retrieval call binding the contract method 0xe062b10b.
//
// Solidity: function fxStateRootTunnel() view returns(address)
func (_LidoMatic *LidoMaticCaller) FxStateRootTunnel(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "fxStateRootTunnel")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FxStateRootTunnel is a free data retrieval call binding the contract method 0xe062b10b.
//
// Solidity: function fxStateRootTunnel() view returns(address)
func (_LidoMatic *LidoMaticSession) FxStateRootTunnel() (common.Address, error) {
	return _LidoMatic.Contract.FxStateRootTunnel(&_LidoMatic.CallOpts)
}

// FxStateRootTunnel is a free data retrieval call binding the contract method 0xe062b10b.
//
// Solidity: function fxStateRootTunnel() view returns(address)
func (_LidoMatic *LidoMaticCallerSession) FxStateRootTunnel() (common.Address, error) {
	return _LidoMatic.Contract.FxStateRootTunnel(&_LidoMatic.CallOpts)
}

// GetLiquidRewards is a free data retrieval call binding the contract method 0x676e5550.
//
// Solidity: function getLiquidRewards(address _validatorShare) view returns(uint256)
func (_LidoMatic *LidoMaticCaller) GetLiquidRewards(opts *bind.CallOpts, _validatorShare common.Address) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "getLiquidRewards", _validatorShare)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetLiquidRewards is a free data retrieval call binding the contract method 0x676e5550.
//
// Solidity: function getLiquidRewards(address _validatorShare) view returns(uint256)
func (_LidoMatic *LidoMaticSession) GetLiquidRewards(_validatorShare common.Address) (*big.Int, error) {
	return _LidoMatic.Contract.GetLiquidRewards(&_LidoMatic.CallOpts, _validatorShare)
}

// GetLiquidRewards is a free data retrieval call binding the contract method 0x676e5550.
//
// Solidity: function getLiquidRewards(address _validatorShare) view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) GetLiquidRewards(_validatorShare common.Address) (*big.Int, error) {
	return _LidoMatic.Contract.GetLiquidRewards(&_LidoMatic.CallOpts, _validatorShare)
}

// GetMaticFromTokenId is a free data retrieval call binding the contract method 0x720bcf1d.
//
// Solidity: function getMaticFromTokenId(uint256 _tokenId) view returns(uint256)
func (_LidoMatic *LidoMaticCaller) GetMaticFromTokenId(opts *bind.CallOpts, _tokenId *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "getMaticFromTokenId", _tokenId)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetMaticFromTokenId is a free data retrieval call binding the contract method 0x720bcf1d.
//
// Solidity: function getMaticFromTokenId(uint256 _tokenId) view returns(uint256)
func (_LidoMatic *LidoMaticSession) GetMaticFromTokenId(_tokenId *big.Int) (*big.Int, error) {
	return _LidoMatic.Contract.GetMaticFromTokenId(&_LidoMatic.CallOpts, _tokenId)
}

// GetMaticFromTokenId is a free data retrieval call binding the contract method 0x720bcf1d.
//
// Solidity: function getMaticFromTokenId(uint256 _tokenId) view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) GetMaticFromTokenId(_tokenId *big.Int) (*big.Int, error) {
	return _LidoMatic.Contract.GetMaticFromTokenId(&_LidoMatic.CallOpts, _tokenId)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_LidoMatic *LidoMaticCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_LidoMatic *LidoMaticSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _LidoMatic.Contract.GetRoleAdmin(&_LidoMatic.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_LidoMatic *LidoMaticCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _LidoMatic.Contract.GetRoleAdmin(&_LidoMatic.CallOpts, role)
}

// GetToken2WithdrawRequests is a free data retrieval call binding the contract method 0x253d1735.
//
// Solidity: function getToken2WithdrawRequests(uint256 _tokenId) view returns((uint256,uint256,uint256,address)[])
func (_LidoMatic *LidoMaticCaller) GetToken2WithdrawRequests(opts *bind.CallOpts, _tokenId *big.Int) ([]IStMATICRequestWithdraw, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "getToken2WithdrawRequests", _tokenId)

	if err != nil {
		return *new([]IStMATICRequestWithdraw), err
	}

	out0 := *abi.ConvertType(out[0], new([]IStMATICRequestWithdraw)).(*[]IStMATICRequestWithdraw)

	return out0, err

}

// GetToken2WithdrawRequests is a free data retrieval call binding the contract method 0x253d1735.
//
// Solidity: function getToken2WithdrawRequests(uint256 _tokenId) view returns((uint256,uint256,uint256,address)[])
func (_LidoMatic *LidoMaticSession) GetToken2WithdrawRequests(_tokenId *big.Int) ([]IStMATICRequestWithdraw, error) {
	return _LidoMatic.Contract.GetToken2WithdrawRequests(&_LidoMatic.CallOpts, _tokenId)
}

// GetToken2WithdrawRequests is a free data retrieval call binding the contract method 0x253d1735.
//
// Solidity: function getToken2WithdrawRequests(uint256 _tokenId) view returns((uint256,uint256,uint256,address)[])
func (_LidoMatic *LidoMaticCallerSession) GetToken2WithdrawRequests(_tokenId *big.Int) ([]IStMATICRequestWithdraw, error) {
	return _LidoMatic.Contract.GetToken2WithdrawRequests(&_LidoMatic.CallOpts, _tokenId)
}

// GetTotalPooledMatic is a free data retrieval call binding the contract method 0xe00222a0.
//
// Solidity: function getTotalPooledMatic() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) GetTotalPooledMatic(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "getTotalPooledMatic")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalPooledMatic is a free data retrieval call binding the contract method 0xe00222a0.
//
// Solidity: function getTotalPooledMatic() view returns(uint256)
func (_LidoMatic *LidoMaticSession) GetTotalPooledMatic() (*big.Int, error) {
	return _LidoMatic.Contract.GetTotalPooledMatic(&_LidoMatic.CallOpts)
}

// GetTotalPooledMatic is a free data retrieval call binding the contract method 0xe00222a0.
//
// Solidity: function getTotalPooledMatic() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) GetTotalPooledMatic() (*big.Int, error) {
	return _LidoMatic.Contract.GetTotalPooledMatic(&_LidoMatic.CallOpts)
}

// GetTotalStake is a free data retrieval call binding the contract method 0x1e7ff8f6.
//
// Solidity: function getTotalStake(address _validatorShare) view returns(uint256, uint256)
func (_LidoMatic *LidoMaticCaller) GetTotalStake(opts *bind.CallOpts, _validatorShare common.Address) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "getTotalStake", _validatorShare)

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// GetTotalStake is a free data retrieval call binding the contract method 0x1e7ff8f6.
//
// Solidity: function getTotalStake(address _validatorShare) view returns(uint256, uint256)
func (_LidoMatic *LidoMaticSession) GetTotalStake(_validatorShare common.Address) (*big.Int, *big.Int, error) {
	return _LidoMatic.Contract.GetTotalStake(&_LidoMatic.CallOpts, _validatorShare)
}

// GetTotalStake is a free data retrieval call binding the contract method 0x1e7ff8f6.
//
// Solidity: function getTotalStake(address _validatorShare) view returns(uint256, uint256)
func (_LidoMatic *LidoMaticCallerSession) GetTotalStake(_validatorShare common.Address) (*big.Int, *big.Int, error) {
	return _LidoMatic.Contract.GetTotalStake(&_LidoMatic.CallOpts, _validatorShare)
}

// GetTotalStakeAcrossAllValidators is a free data retrieval call binding the contract method 0x7e978af8.
//
// Solidity: function getTotalStakeAcrossAllValidators() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) GetTotalStakeAcrossAllValidators(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "getTotalStakeAcrossAllValidators")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalStakeAcrossAllValidators is a free data retrieval call binding the contract method 0x7e978af8.
//
// Solidity: function getTotalStakeAcrossAllValidators() view returns(uint256)
func (_LidoMatic *LidoMaticSession) GetTotalStakeAcrossAllValidators() (*big.Int, error) {
	return _LidoMatic.Contract.GetTotalStakeAcrossAllValidators(&_LidoMatic.CallOpts)
}

// GetTotalStakeAcrossAllValidators is a free data retrieval call binding the contract method 0x7e978af8.
//
// Solidity: function getTotalStakeAcrossAllValidators() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) GetTotalStakeAcrossAllValidators() (*big.Int, error) {
	return _LidoMatic.Contract.GetTotalStakeAcrossAllValidators(&_LidoMatic.CallOpts)
}

// GetTotalWithdrawRequest is a free data retrieval call binding the contract method 0x916b9eba.
//
// Solidity: function getTotalWithdrawRequest() view returns((uint256,uint256,uint256,address)[])
func (_LidoMatic *LidoMaticCaller) GetTotalWithdrawRequest(opts *bind.CallOpts) ([]IStMATICRequestWithdraw, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "getTotalWithdrawRequest")

	if err != nil {
		return *new([]IStMATICRequestWithdraw), err
	}

	out0 := *abi.ConvertType(out[0], new([]IStMATICRequestWithdraw)).(*[]IStMATICRequestWithdraw)

	return out0, err

}

// GetTotalWithdrawRequest is a free data retrieval call binding the contract method 0x916b9eba.
//
// Solidity: function getTotalWithdrawRequest() view returns((uint256,uint256,uint256,address)[])
func (_LidoMatic *LidoMaticSession) GetTotalWithdrawRequest() ([]IStMATICRequestWithdraw, error) {
	return _LidoMatic.Contract.GetTotalWithdrawRequest(&_LidoMatic.CallOpts)
}

// GetTotalWithdrawRequest is a free data retrieval call binding the contract method 0x916b9eba.
//
// Solidity: function getTotalWithdrawRequest() view returns((uint256,uint256,uint256,address)[])
func (_LidoMatic *LidoMaticCallerSession) GetTotalWithdrawRequest() ([]IStMATICRequestWithdraw, error) {
	return _LidoMatic.Contract.GetTotalWithdrawRequest(&_LidoMatic.CallOpts)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_LidoMatic *LidoMaticCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_LidoMatic *LidoMaticSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _LidoMatic.Contract.HasRole(&_LidoMatic.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_LidoMatic *LidoMaticCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _LidoMatic.Contract.HasRole(&_LidoMatic.CallOpts, role, account)
}

// Insurance is a free data retrieval call binding the contract method 0x89cf3204.
//
// Solidity: function insurance() view returns(address)
func (_LidoMatic *LidoMaticCaller) Insurance(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "insurance")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Insurance is a free data retrieval call binding the contract method 0x89cf3204.
//
// Solidity: function insurance() view returns(address)
func (_LidoMatic *LidoMaticSession) Insurance() (common.Address, error) {
	return _LidoMatic.Contract.Insurance(&_LidoMatic.CallOpts)
}

// Insurance is a free data retrieval call binding the contract method 0x89cf3204.
//
// Solidity: function insurance() view returns(address)
func (_LidoMatic *LidoMaticCallerSession) Insurance() (common.Address, error) {
	return _LidoMatic.Contract.Insurance(&_LidoMatic.CallOpts)
}

// LastWithdrawnValidatorId is a free data retrieval call binding the contract method 0x71975a3e.
//
// Solidity: function lastWithdrawnValidatorId() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) LastWithdrawnValidatorId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "lastWithdrawnValidatorId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LastWithdrawnValidatorId is a free data retrieval call binding the contract method 0x71975a3e.
//
// Solidity: function lastWithdrawnValidatorId() view returns(uint256)
func (_LidoMatic *LidoMaticSession) LastWithdrawnValidatorId() (*big.Int, error) {
	return _LidoMatic.Contract.LastWithdrawnValidatorId(&_LidoMatic.CallOpts)
}

// LastWithdrawnValidatorId is a free data retrieval call binding the contract method 0x71975a3e.
//
// Solidity: function lastWithdrawnValidatorId() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) LastWithdrawnValidatorId() (*big.Int, error) {
	return _LidoMatic.Contract.LastWithdrawnValidatorId(&_LidoMatic.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_LidoMatic *LidoMaticCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_LidoMatic *LidoMaticSession) Name() (string, error) {
	return _LidoMatic.Contract.Name(&_LidoMatic.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_LidoMatic *LidoMaticCallerSession) Name() (string, error) {
	return _LidoMatic.Contract.Name(&_LidoMatic.CallOpts)
}

// NodeOperatorRegistry is a free data retrieval call binding the contract method 0xe8f8708f.
//
// Solidity: function nodeOperatorRegistry() view returns(address)
func (_LidoMatic *LidoMaticCaller) NodeOperatorRegistry(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "nodeOperatorRegistry")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NodeOperatorRegistry is a free data retrieval call binding the contract method 0xe8f8708f.
//
// Solidity: function nodeOperatorRegistry() view returns(address)
func (_LidoMatic *LidoMaticSession) NodeOperatorRegistry() (common.Address, error) {
	return _LidoMatic.Contract.NodeOperatorRegistry(&_LidoMatic.CallOpts)
}

// NodeOperatorRegistry is a free data retrieval call binding the contract method 0xe8f8708f.
//
// Solidity: function nodeOperatorRegistry() view returns(address)
func (_LidoMatic *LidoMaticCallerSession) NodeOperatorRegistry() (common.Address, error) {
	return _LidoMatic.Contract.NodeOperatorRegistry(&_LidoMatic.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_LidoMatic *LidoMaticCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_LidoMatic *LidoMaticSession) Paused() (bool, error) {
	return _LidoMatic.Contract.Paused(&_LidoMatic.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_LidoMatic *LidoMaticCallerSession) Paused() (bool, error) {
	return _LidoMatic.Contract.Paused(&_LidoMatic.CallOpts)
}

// PoLidoNFT is a free data retrieval call binding the contract method 0x7029c90e.
//
// Solidity: function poLidoNFT() view returns(address)
func (_LidoMatic *LidoMaticCaller) PoLidoNFT(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "poLidoNFT")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PoLidoNFT is a free data retrieval call binding the contract method 0x7029c90e.
//
// Solidity: function poLidoNFT() view returns(address)
func (_LidoMatic *LidoMaticSession) PoLidoNFT() (common.Address, error) {
	return _LidoMatic.Contract.PoLidoNFT(&_LidoMatic.CallOpts)
}

// PoLidoNFT is a free data retrieval call binding the contract method 0x7029c90e.
//
// Solidity: function poLidoNFT() view returns(address)
func (_LidoMatic *LidoMaticCallerSession) PoLidoNFT() (common.Address, error) {
	return _LidoMatic.Contract.PoLidoNFT(&_LidoMatic.CallOpts)
}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint8)
func (_LidoMatic *LidoMaticCaller) ProtocolFee(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "protocolFee")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint8)
func (_LidoMatic *LidoMaticSession) ProtocolFee() (uint8, error) {
	return _LidoMatic.Contract.ProtocolFee(&_LidoMatic.CallOpts)
}

// ProtocolFee is a free data retrieval call binding the contract method 0xb0e21e8a.
//
// Solidity: function protocolFee() view returns(uint8)
func (_LidoMatic *LidoMaticCallerSession) ProtocolFee() (uint8, error) {
	return _LidoMatic.Contract.ProtocolFee(&_LidoMatic.CallOpts)
}

// ReservedFunds is a free data retrieval call binding the contract method 0x509c5df6.
//
// Solidity: function reservedFunds() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) ReservedFunds(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "reservedFunds")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReservedFunds is a free data retrieval call binding the contract method 0x509c5df6.
//
// Solidity: function reservedFunds() view returns(uint256)
func (_LidoMatic *LidoMaticSession) ReservedFunds() (*big.Int, error) {
	return _LidoMatic.Contract.ReservedFunds(&_LidoMatic.CallOpts)
}

// ReservedFunds is a free data retrieval call binding the contract method 0x509c5df6.
//
// Solidity: function reservedFunds() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) ReservedFunds() (*big.Int, error) {
	return _LidoMatic.Contract.ReservedFunds(&_LidoMatic.CallOpts)
}

// RewardDistributionLowerBound is a free data retrieval call binding the contract method 0xa2452947.
//
// Solidity: function rewardDistributionLowerBound() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) RewardDistributionLowerBound(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "rewardDistributionLowerBound")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RewardDistributionLowerBound is a free data retrieval call binding the contract method 0xa2452947.
//
// Solidity: function rewardDistributionLowerBound() view returns(uint256)
func (_LidoMatic *LidoMaticSession) RewardDistributionLowerBound() (*big.Int, error) {
	return _LidoMatic.Contract.RewardDistributionLowerBound(&_LidoMatic.CallOpts)
}

// RewardDistributionLowerBound is a free data retrieval call binding the contract method 0xa2452947.
//
// Solidity: function rewardDistributionLowerBound() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) RewardDistributionLowerBound() (*big.Int, error) {
	return _LidoMatic.Contract.RewardDistributionLowerBound(&_LidoMatic.CallOpts)
}

// StMaticWithdrawRequest is a free data retrieval call binding the contract method 0xf1a13fce.
//
// Solidity: function stMaticWithdrawRequest(uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticCaller) StMaticWithdrawRequest(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "stMaticWithdrawRequest", arg0)

	outstruct := new(struct {
		Amount2WithdrawFromStMATIC *big.Int
		ValidatorNonce             *big.Int
		RequestEpoch               *big.Int
		ValidatorAddress           common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount2WithdrawFromStMATIC = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ValidatorNonce = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.RequestEpoch = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ValidatorAddress = *abi.ConvertType(out[3], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// StMaticWithdrawRequest is a free data retrieval call binding the contract method 0xf1a13fce.
//
// Solidity: function stMaticWithdrawRequest(uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticSession) StMaticWithdrawRequest(arg0 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	return _LidoMatic.Contract.StMaticWithdrawRequest(&_LidoMatic.CallOpts, arg0)
}

// StMaticWithdrawRequest is a free data retrieval call binding the contract method 0xf1a13fce.
//
// Solidity: function stMaticWithdrawRequest(uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticCallerSession) StMaticWithdrawRequest(arg0 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	return _LidoMatic.Contract.StMaticWithdrawRequest(&_LidoMatic.CallOpts, arg0)
}

// StakeManager is a free data retrieval call binding the contract method 0x7542ff95.
//
// Solidity: function stakeManager() view returns(address)
func (_LidoMatic *LidoMaticCaller) StakeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "stakeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeManager is a free data retrieval call binding the contract method 0x7542ff95.
//
// Solidity: function stakeManager() view returns(address)
func (_LidoMatic *LidoMaticSession) StakeManager() (common.Address, error) {
	return _LidoMatic.Contract.StakeManager(&_LidoMatic.CallOpts)
}

// StakeManager is a free data retrieval call binding the contract method 0x7542ff95.
//
// Solidity: function stakeManager() view returns(address)
func (_LidoMatic *LidoMaticCallerSession) StakeManager() (common.Address, error) {
	return _LidoMatic.Contract.StakeManager(&_LidoMatic.CallOpts)
}

// SubmitHandler is a free data retrieval call binding the contract method 0xe259faf7.
//
// Solidity: function submitHandler() view returns(bool)
func (_LidoMatic *LidoMaticCaller) SubmitHandler(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "submitHandler")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SubmitHandler is a free data retrieval call binding the contract method 0xe259faf7.
//
// Solidity: function submitHandler() view returns(bool)
func (_LidoMatic *LidoMaticSession) SubmitHandler() (bool, error) {
	return _LidoMatic.Contract.SubmitHandler(&_LidoMatic.CallOpts)
}

// SubmitHandler is a free data retrieval call binding the contract method 0xe259faf7.
//
// Solidity: function submitHandler() view returns(bool)
func (_LidoMatic *LidoMaticCallerSession) SubmitHandler() (bool, error) {
	return _LidoMatic.Contract.SubmitHandler(&_LidoMatic.CallOpts)
}

// SubmitThreshold is a free data retrieval call binding the contract method 0x893818a3.
//
// Solidity: function submitThreshold() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) SubmitThreshold(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "submitThreshold")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SubmitThreshold is a free data retrieval call binding the contract method 0x893818a3.
//
// Solidity: function submitThreshold() view returns(uint256)
func (_LidoMatic *LidoMaticSession) SubmitThreshold() (*big.Int, error) {
	return _LidoMatic.Contract.SubmitThreshold(&_LidoMatic.CallOpts)
}

// SubmitThreshold is a free data retrieval call binding the contract method 0x893818a3.
//
// Solidity: function submitThreshold() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) SubmitThreshold() (*big.Int, error) {
	return _LidoMatic.Contract.SubmitThreshold(&_LidoMatic.CallOpts)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_LidoMatic *LidoMaticCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_LidoMatic *LidoMaticSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _LidoMatic.Contract.SupportsInterface(&_LidoMatic.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_LidoMatic *LidoMaticCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _LidoMatic.Contract.SupportsInterface(&_LidoMatic.CallOpts, interfaceId)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_LidoMatic *LidoMaticCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_LidoMatic *LidoMaticSession) Symbol() (string, error) {
	return _LidoMatic.Contract.Symbol(&_LidoMatic.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_LidoMatic *LidoMaticCallerSession) Symbol() (string, error) {
	return _LidoMatic.Contract.Symbol(&_LidoMatic.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_LidoMatic *LidoMaticCaller) Token(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "token")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_LidoMatic *LidoMaticSession) Token() (common.Address, error) {
	return _LidoMatic.Contract.Token(&_LidoMatic.CallOpts)
}

// Token is a free data retrieval call binding the contract method 0xfc0c546a.
//
// Solidity: function token() view returns(address)
func (_LidoMatic *LidoMaticCallerSession) Token() (common.Address, error) {
	return _LidoMatic.Contract.Token(&_LidoMatic.CallOpts)
}

// Token2WithdrawRequest is a free data retrieval call binding the contract method 0xf08711fe.
//
// Solidity: function token2WithdrawRequest(uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticCaller) Token2WithdrawRequest(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "token2WithdrawRequest", arg0)

	outstruct := new(struct {
		Amount2WithdrawFromStMATIC *big.Int
		ValidatorNonce             *big.Int
		RequestEpoch               *big.Int
		ValidatorAddress           common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount2WithdrawFromStMATIC = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ValidatorNonce = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.RequestEpoch = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ValidatorAddress = *abi.ConvertType(out[3], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// Token2WithdrawRequest is a free data retrieval call binding the contract method 0xf08711fe.
//
// Solidity: function token2WithdrawRequest(uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticSession) Token2WithdrawRequest(arg0 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	return _LidoMatic.Contract.Token2WithdrawRequest(&_LidoMatic.CallOpts, arg0)
}

// Token2WithdrawRequest is a free data retrieval call binding the contract method 0xf08711fe.
//
// Solidity: function token2WithdrawRequest(uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticCallerSession) Token2WithdrawRequest(arg0 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	return _LidoMatic.Contract.Token2WithdrawRequest(&_LidoMatic.CallOpts, arg0)
}

// Token2WithdrawRequests is a free data retrieval call binding the contract method 0xc697d2c7.
//
// Solidity: function token2WithdrawRequests(uint256 , uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticCaller) Token2WithdrawRequests(opts *bind.CallOpts, arg0 *big.Int, arg1 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "token2WithdrawRequests", arg0, arg1)

	outstruct := new(struct {
		Amount2WithdrawFromStMATIC *big.Int
		ValidatorNonce             *big.Int
		RequestEpoch               *big.Int
		ValidatorAddress           common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Amount2WithdrawFromStMATIC = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.ValidatorNonce = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.RequestEpoch = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.ValidatorAddress = *abi.ConvertType(out[3], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// Token2WithdrawRequests is a free data retrieval call binding the contract method 0xc697d2c7.
//
// Solidity: function token2WithdrawRequests(uint256 , uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticSession) Token2WithdrawRequests(arg0 *big.Int, arg1 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	return _LidoMatic.Contract.Token2WithdrawRequests(&_LidoMatic.CallOpts, arg0, arg1)
}

// Token2WithdrawRequests is a free data retrieval call binding the contract method 0xc697d2c7.
//
// Solidity: function token2WithdrawRequests(uint256 , uint256 ) view returns(uint256 amount2WithdrawFromStMATIC, uint256 validatorNonce, uint256 requestEpoch, address validatorAddress)
func (_LidoMatic *LidoMaticCallerSession) Token2WithdrawRequests(arg0 *big.Int, arg1 *big.Int) (struct {
	Amount2WithdrawFromStMATIC *big.Int
	ValidatorNonce             *big.Int
	RequestEpoch               *big.Int
	ValidatorAddress           common.Address
}, error) {
	return _LidoMatic.Contract.Token2WithdrawRequests(&_LidoMatic.CallOpts, arg0, arg1)
}

// TotalBuffered is a free data retrieval call binding the contract method 0x52349b17.
//
// Solidity: function totalBuffered() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) TotalBuffered(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "totalBuffered")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalBuffered is a free data retrieval call binding the contract method 0x52349b17.
//
// Solidity: function totalBuffered() view returns(uint256)
func (_LidoMatic *LidoMaticSession) TotalBuffered() (*big.Int, error) {
	return _LidoMatic.Contract.TotalBuffered(&_LidoMatic.CallOpts)
}

// TotalBuffered is a free data retrieval call binding the contract method 0x52349b17.
//
// Solidity: function totalBuffered() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) TotalBuffered() (*big.Int, error) {
	return _LidoMatic.Contract.TotalBuffered(&_LidoMatic.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LidoMatic *LidoMaticCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LidoMatic *LidoMaticSession) TotalSupply() (*big.Int, error) {
	return _LidoMatic.Contract.TotalSupply(&_LidoMatic.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_LidoMatic *LidoMaticCallerSession) TotalSupply() (*big.Int, error) {
	return _LidoMatic.Contract.TotalSupply(&_LidoMatic.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_LidoMatic *LidoMaticCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _LidoMatic.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_LidoMatic *LidoMaticSession) Version() (string, error) {
	return _LidoMatic.Contract.Version(&_LidoMatic.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_LidoMatic *LidoMaticCallerSession) Version() (string, error) {
	return _LidoMatic.Contract.Version(&_LidoMatic.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.Approve(&_LidoMatic.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.Approve(&_LidoMatic.TransactOpts, spender, amount)
}

// ClaimTokens is a paid mutator transaction binding the contract method 0x46e04a2f.
//
// Solidity: function claimTokens(uint256 _tokenId) returns()
func (_LidoMatic *LidoMaticTransactor) ClaimTokens(opts *bind.TransactOpts, _tokenId *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "claimTokens", _tokenId)
}

// ClaimTokens is a paid mutator transaction binding the contract method 0x46e04a2f.
//
// Solidity: function claimTokens(uint256 _tokenId) returns()
func (_LidoMatic *LidoMaticSession) ClaimTokens(_tokenId *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.ClaimTokens(&_LidoMatic.TransactOpts, _tokenId)
}

// ClaimTokens is a paid mutator transaction binding the contract method 0x46e04a2f.
//
// Solidity: function claimTokens(uint256 _tokenId) returns()
func (_LidoMatic *LidoMaticTransactorSession) ClaimTokens(_tokenId *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.ClaimTokens(&_LidoMatic.TransactOpts, _tokenId)
}

// ClaimTokensFromValidatorToContract is a paid mutator transaction binding the contract method 0x4cfeb862.
//
// Solidity: function claimTokensFromValidatorToContract(uint256 _index) returns()
func (_LidoMatic *LidoMaticTransactor) ClaimTokensFromValidatorToContract(opts *bind.TransactOpts, _index *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "claimTokensFromValidatorToContract", _index)
}

// ClaimTokensFromValidatorToContract is a paid mutator transaction binding the contract method 0x4cfeb862.
//
// Solidity: function claimTokensFromValidatorToContract(uint256 _index) returns()
func (_LidoMatic *LidoMaticSession) ClaimTokensFromValidatorToContract(_index *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.ClaimTokensFromValidatorToContract(&_LidoMatic.TransactOpts, _index)
}

// ClaimTokensFromValidatorToContract is a paid mutator transaction binding the contract method 0x4cfeb862.
//
// Solidity: function claimTokensFromValidatorToContract(uint256 _index) returns()
func (_LidoMatic *LidoMaticTransactorSession) ClaimTokensFromValidatorToContract(_index *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.ClaimTokensFromValidatorToContract(&_LidoMatic.TransactOpts, _index)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_LidoMatic *LidoMaticTransactor) DecreaseAllowance(opts *bind.TransactOpts, spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "decreaseAllowance", spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_LidoMatic *LidoMaticSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.DecreaseAllowance(&_LidoMatic.TransactOpts, spender, subtractedValue)
}

// DecreaseAllowance is a paid mutator transaction binding the contract method 0xa457c2d7.
//
// Solidity: function decreaseAllowance(address spender, uint256 subtractedValue) returns(bool)
func (_LidoMatic *LidoMaticTransactorSession) DecreaseAllowance(spender common.Address, subtractedValue *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.DecreaseAllowance(&_LidoMatic.TransactOpts, spender, subtractedValue)
}

// Delegate is a paid mutator transaction binding the contract method 0xc89e4361.
//
// Solidity: function delegate() returns()
func (_LidoMatic *LidoMaticTransactor) Delegate(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "delegate")
}

// Delegate is a paid mutator transaction binding the contract method 0xc89e4361.
//
// Solidity: function delegate() returns()
func (_LidoMatic *LidoMaticSession) Delegate() (*types.Transaction, error) {
	return _LidoMatic.Contract.Delegate(&_LidoMatic.TransactOpts)
}

// Delegate is a paid mutator transaction binding the contract method 0xc89e4361.
//
// Solidity: function delegate() returns()
func (_LidoMatic *LidoMaticTransactorSession) Delegate() (*types.Transaction, error) {
	return _LidoMatic.Contract.Delegate(&_LidoMatic.TransactOpts)
}

// DistributeRewards is a paid mutator transaction binding the contract method 0x6f4a2cd0.
//
// Solidity: function distributeRewards() returns()
func (_LidoMatic *LidoMaticTransactor) DistributeRewards(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "distributeRewards")
}

// DistributeRewards is a paid mutator transaction binding the contract method 0x6f4a2cd0.
//
// Solidity: function distributeRewards() returns()
func (_LidoMatic *LidoMaticSession) DistributeRewards() (*types.Transaction, error) {
	return _LidoMatic.Contract.DistributeRewards(&_LidoMatic.TransactOpts)
}

// DistributeRewards is a paid mutator transaction binding the contract method 0x6f4a2cd0.
//
// Solidity: function distributeRewards() returns()
func (_LidoMatic *LidoMaticTransactorSession) DistributeRewards() (*types.Transaction, error) {
	return _LidoMatic.Contract.DistributeRewards(&_LidoMatic.TransactOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.GrantRole(&_LidoMatic.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.GrantRole(&_LidoMatic.TransactOpts, role, account)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_LidoMatic *LidoMaticTransactor) IncreaseAllowance(opts *bind.TransactOpts, spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "increaseAllowance", spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_LidoMatic *LidoMaticSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.IncreaseAllowance(&_LidoMatic.TransactOpts, spender, addedValue)
}

// IncreaseAllowance is a paid mutator transaction binding the contract method 0x39509351.
//
// Solidity: function increaseAllowance(address spender, uint256 addedValue) returns(bool)
func (_LidoMatic *LidoMaticTransactorSession) IncreaseAllowance(spender common.Address, addedValue *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.IncreaseAllowance(&_LidoMatic.TransactOpts, spender, addedValue)
}

// Initialize is a paid mutator transaction binding the contract method 0x35876476.
//
// Solidity: function initialize(address _nodeOperatorRegistry, address _token, address _dao, address _insurance, address _stakeManager, address _poLidoNFT, address _fxStateRootTunnel) returns()
func (_LidoMatic *LidoMaticTransactor) Initialize(opts *bind.TransactOpts, _nodeOperatorRegistry common.Address, _token common.Address, _dao common.Address, _insurance common.Address, _stakeManager common.Address, _poLidoNFT common.Address, _fxStateRootTunnel common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "initialize", _nodeOperatorRegistry, _token, _dao, _insurance, _stakeManager, _poLidoNFT, _fxStateRootTunnel)
}

// Initialize is a paid mutator transaction binding the contract method 0x35876476.
//
// Solidity: function initialize(address _nodeOperatorRegistry, address _token, address _dao, address _insurance, address _stakeManager, address _poLidoNFT, address _fxStateRootTunnel) returns()
func (_LidoMatic *LidoMaticSession) Initialize(_nodeOperatorRegistry common.Address, _token common.Address, _dao common.Address, _insurance common.Address, _stakeManager common.Address, _poLidoNFT common.Address, _fxStateRootTunnel common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.Initialize(&_LidoMatic.TransactOpts, _nodeOperatorRegistry, _token, _dao, _insurance, _stakeManager, _poLidoNFT, _fxStateRootTunnel)
}

// Initialize is a paid mutator transaction binding the contract method 0x35876476.
//
// Solidity: function initialize(address _nodeOperatorRegistry, address _token, address _dao, address _insurance, address _stakeManager, address _poLidoNFT, address _fxStateRootTunnel) returns()
func (_LidoMatic *LidoMaticTransactorSession) Initialize(_nodeOperatorRegistry common.Address, _token common.Address, _dao common.Address, _insurance common.Address, _stakeManager common.Address, _poLidoNFT common.Address, _fxStateRootTunnel common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.Initialize(&_LidoMatic.TransactOpts, _nodeOperatorRegistry, _token, _dao, _insurance, _stakeManager, _poLidoNFT, _fxStateRootTunnel)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_LidoMatic *LidoMaticTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_LidoMatic *LidoMaticSession) Pause() (*types.Transaction, error) {
	return _LidoMatic.Contract.Pause(&_LidoMatic.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_LidoMatic *LidoMaticTransactorSession) Pause() (*types.Transaction, error) {
	return _LidoMatic.Contract.Pause(&_LidoMatic.TransactOpts)
}

// RebalanceDelegatedTokens is a paid mutator transaction binding the contract method 0xd280f14f.
//
// Solidity: function rebalanceDelegatedTokens() returns()
func (_LidoMatic *LidoMaticTransactor) RebalanceDelegatedTokens(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "rebalanceDelegatedTokens")
}

// RebalanceDelegatedTokens is a paid mutator transaction binding the contract method 0xd280f14f.
//
// Solidity: function rebalanceDelegatedTokens() returns()
func (_LidoMatic *LidoMaticSession) RebalanceDelegatedTokens() (*types.Transaction, error) {
	return _LidoMatic.Contract.RebalanceDelegatedTokens(&_LidoMatic.TransactOpts)
}

// RebalanceDelegatedTokens is a paid mutator transaction binding the contract method 0xd280f14f.
//
// Solidity: function rebalanceDelegatedTokens() returns()
func (_LidoMatic *LidoMaticTransactorSession) RebalanceDelegatedTokens() (*types.Transaction, error) {
	return _LidoMatic.Contract.RebalanceDelegatedTokens(&_LidoMatic.TransactOpts)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "renounceRole", role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.RenounceRole(&_LidoMatic.TransactOpts, role, account)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticTransactorSession) RenounceRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.RenounceRole(&_LidoMatic.TransactOpts, role, account)
}

// RequestWithdraw is a paid mutator transaction binding the contract method 0xccc143b8.
//
// Solidity: function requestWithdraw(uint256 _amount, address _referral) returns(uint256)
func (_LidoMatic *LidoMaticTransactor) RequestWithdraw(opts *bind.TransactOpts, _amount *big.Int, _referral common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "requestWithdraw", _amount, _referral)
}

// RequestWithdraw is a paid mutator transaction binding the contract method 0xccc143b8.
//
// Solidity: function requestWithdraw(uint256 _amount, address _referral) returns(uint256)
func (_LidoMatic *LidoMaticSession) RequestWithdraw(_amount *big.Int, _referral common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.RequestWithdraw(&_LidoMatic.TransactOpts, _amount, _referral)
}

// RequestWithdraw is a paid mutator transaction binding the contract method 0xccc143b8.
//
// Solidity: function requestWithdraw(uint256 _amount, address _referral) returns(uint256)
func (_LidoMatic *LidoMaticTransactorSession) RequestWithdraw(_amount *big.Int, _referral common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.RequestWithdraw(&_LidoMatic.TransactOpts, _amount, _referral)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.RevokeRole(&_LidoMatic.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_LidoMatic *LidoMaticTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.RevokeRole(&_LidoMatic.TransactOpts, role, account)
}

// SetDaoAddress is a paid mutator transaction binding the contract method 0x9a3cac6a.
//
// Solidity: function setDaoAddress(address _newDAO) returns()
func (_LidoMatic *LidoMaticTransactor) SetDaoAddress(opts *bind.TransactOpts, _newDAO common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setDaoAddress", _newDAO)
}

// SetDaoAddress is a paid mutator transaction binding the contract method 0x9a3cac6a.
//
// Solidity: function setDaoAddress(address _newDAO) returns()
func (_LidoMatic *LidoMaticSession) SetDaoAddress(_newDAO common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetDaoAddress(&_LidoMatic.TransactOpts, _newDAO)
}

// SetDaoAddress is a paid mutator transaction binding the contract method 0x9a3cac6a.
//
// Solidity: function setDaoAddress(address _newDAO) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetDaoAddress(_newDAO common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetDaoAddress(&_LidoMatic.TransactOpts, _newDAO)
}

// SetDelegationLowerBound is a paid mutator transaction binding the contract method 0x7682c902.
//
// Solidity: function setDelegationLowerBound(uint256 _delegationLowerBound) returns()
func (_LidoMatic *LidoMaticTransactor) SetDelegationLowerBound(opts *bind.TransactOpts, _delegationLowerBound *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setDelegationLowerBound", _delegationLowerBound)
}

// SetDelegationLowerBound is a paid mutator transaction binding the contract method 0x7682c902.
//
// Solidity: function setDelegationLowerBound(uint256 _delegationLowerBound) returns()
func (_LidoMatic *LidoMaticSession) SetDelegationLowerBound(_delegationLowerBound *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetDelegationLowerBound(&_LidoMatic.TransactOpts, _delegationLowerBound)
}

// SetDelegationLowerBound is a paid mutator transaction binding the contract method 0x7682c902.
//
// Solidity: function setDelegationLowerBound(uint256 _delegationLowerBound) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetDelegationLowerBound(_delegationLowerBound *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetDelegationLowerBound(&_LidoMatic.TransactOpts, _delegationLowerBound)
}

// SetFees is a paid mutator transaction binding the contract method 0xf6794fdb.
//
// Solidity: function setFees(uint8 _daoFee, uint8 _operatorsFee, uint8 _insuranceFee) returns()
func (_LidoMatic *LidoMaticTransactor) SetFees(opts *bind.TransactOpts, _daoFee uint8, _operatorsFee uint8, _insuranceFee uint8) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setFees", _daoFee, _operatorsFee, _insuranceFee)
}

// SetFees is a paid mutator transaction binding the contract method 0xf6794fdb.
//
// Solidity: function setFees(uint8 _daoFee, uint8 _operatorsFee, uint8 _insuranceFee) returns()
func (_LidoMatic *LidoMaticSession) SetFees(_daoFee uint8, _operatorsFee uint8, _insuranceFee uint8) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetFees(&_LidoMatic.TransactOpts, _daoFee, _operatorsFee, _insuranceFee)
}

// SetFees is a paid mutator transaction binding the contract method 0xf6794fdb.
//
// Solidity: function setFees(uint8 _daoFee, uint8 _operatorsFee, uint8 _insuranceFee) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetFees(_daoFee uint8, _operatorsFee uint8, _insuranceFee uint8) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetFees(&_LidoMatic.TransactOpts, _daoFee, _operatorsFee, _insuranceFee)
}

// SetFxStateRootTunnel is a paid mutator transaction binding the contract method 0x70bf9fe9.
//
// Solidity: function setFxStateRootTunnel(address _newFxStateRootTunnel) returns()
func (_LidoMatic *LidoMaticTransactor) SetFxStateRootTunnel(opts *bind.TransactOpts, _newFxStateRootTunnel common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setFxStateRootTunnel", _newFxStateRootTunnel)
}

// SetFxStateRootTunnel is a paid mutator transaction binding the contract method 0x70bf9fe9.
//
// Solidity: function setFxStateRootTunnel(address _newFxStateRootTunnel) returns()
func (_LidoMatic *LidoMaticSession) SetFxStateRootTunnel(_newFxStateRootTunnel common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetFxStateRootTunnel(&_LidoMatic.TransactOpts, _newFxStateRootTunnel)
}

// SetFxStateRootTunnel is a paid mutator transaction binding the contract method 0x70bf9fe9.
//
// Solidity: function setFxStateRootTunnel(address _newFxStateRootTunnel) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetFxStateRootTunnel(_newFxStateRootTunnel common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetFxStateRootTunnel(&_LidoMatic.TransactOpts, _newFxStateRootTunnel)
}

// SetInsuranceAddress is a paid mutator transaction binding the contract method 0xbb208f55.
//
// Solidity: function setInsuranceAddress(address _address) returns()
func (_LidoMatic *LidoMaticTransactor) SetInsuranceAddress(opts *bind.TransactOpts, _address common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setInsuranceAddress", _address)
}

// SetInsuranceAddress is a paid mutator transaction binding the contract method 0xbb208f55.
//
// Solidity: function setInsuranceAddress(address _address) returns()
func (_LidoMatic *LidoMaticSession) SetInsuranceAddress(_address common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetInsuranceAddress(&_LidoMatic.TransactOpts, _address)
}

// SetInsuranceAddress is a paid mutator transaction binding the contract method 0xbb208f55.
//
// Solidity: function setInsuranceAddress(address _address) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetInsuranceAddress(_address common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetInsuranceAddress(&_LidoMatic.TransactOpts, _address)
}

// SetNodeOperatorRegistryAddress is a paid mutator transaction binding the contract method 0x0f2b2639.
//
// Solidity: function setNodeOperatorRegistryAddress(address _address) returns()
func (_LidoMatic *LidoMaticTransactor) SetNodeOperatorRegistryAddress(opts *bind.TransactOpts, _address common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setNodeOperatorRegistryAddress", _address)
}

// SetNodeOperatorRegistryAddress is a paid mutator transaction binding the contract method 0x0f2b2639.
//
// Solidity: function setNodeOperatorRegistryAddress(address _address) returns()
func (_LidoMatic *LidoMaticSession) SetNodeOperatorRegistryAddress(_address common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetNodeOperatorRegistryAddress(&_LidoMatic.TransactOpts, _address)
}

// SetNodeOperatorRegistryAddress is a paid mutator transaction binding the contract method 0x0f2b2639.
//
// Solidity: function setNodeOperatorRegistryAddress(address _address) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetNodeOperatorRegistryAddress(_address common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetNodeOperatorRegistryAddress(&_LidoMatic.TransactOpts, _address)
}

// SetPoLidoNFT is a paid mutator transaction binding the contract method 0x15539d3f.
//
// Solidity: function setPoLidoNFT(address _newLidoNFT) returns()
func (_LidoMatic *LidoMaticTransactor) SetPoLidoNFT(opts *bind.TransactOpts, _newLidoNFT common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setPoLidoNFT", _newLidoNFT)
}

// SetPoLidoNFT is a paid mutator transaction binding the contract method 0x15539d3f.
//
// Solidity: function setPoLidoNFT(address _newLidoNFT) returns()
func (_LidoMatic *LidoMaticSession) SetPoLidoNFT(_newLidoNFT common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetPoLidoNFT(&_LidoMatic.TransactOpts, _newLidoNFT)
}

// SetPoLidoNFT is a paid mutator transaction binding the contract method 0x15539d3f.
//
// Solidity: function setPoLidoNFT(address _newLidoNFT) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetPoLidoNFT(_newLidoNFT common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetPoLidoNFT(&_LidoMatic.TransactOpts, _newLidoNFT)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x4e91f811.
//
// Solidity: function setProtocolFee(uint8 _newProtocolFee) returns()
func (_LidoMatic *LidoMaticTransactor) SetProtocolFee(opts *bind.TransactOpts, _newProtocolFee uint8) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setProtocolFee", _newProtocolFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x4e91f811.
//
// Solidity: function setProtocolFee(uint8 _newProtocolFee) returns()
func (_LidoMatic *LidoMaticSession) SetProtocolFee(_newProtocolFee uint8) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetProtocolFee(&_LidoMatic.TransactOpts, _newProtocolFee)
}

// SetProtocolFee is a paid mutator transaction binding the contract method 0x4e91f811.
//
// Solidity: function setProtocolFee(uint8 _newProtocolFee) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetProtocolFee(_newProtocolFee uint8) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetProtocolFee(&_LidoMatic.TransactOpts, _newProtocolFee)
}

// SetRewardDistributionLowerBound is a paid mutator transaction binding the contract method 0x3b573c4a.
//
// Solidity: function setRewardDistributionLowerBound(uint256 _newRewardDistributionLowerBound) returns()
func (_LidoMatic *LidoMaticTransactor) SetRewardDistributionLowerBound(opts *bind.TransactOpts, _newRewardDistributionLowerBound *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setRewardDistributionLowerBound", _newRewardDistributionLowerBound)
}

// SetRewardDistributionLowerBound is a paid mutator transaction binding the contract method 0x3b573c4a.
//
// Solidity: function setRewardDistributionLowerBound(uint256 _newRewardDistributionLowerBound) returns()
func (_LidoMatic *LidoMaticSession) SetRewardDistributionLowerBound(_newRewardDistributionLowerBound *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetRewardDistributionLowerBound(&_LidoMatic.TransactOpts, _newRewardDistributionLowerBound)
}

// SetRewardDistributionLowerBound is a paid mutator transaction binding the contract method 0x3b573c4a.
//
// Solidity: function setRewardDistributionLowerBound(uint256 _newRewardDistributionLowerBound) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetRewardDistributionLowerBound(_newRewardDistributionLowerBound *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetRewardDistributionLowerBound(&_LidoMatic.TransactOpts, _newRewardDistributionLowerBound)
}

// SetVersion is a paid mutator transaction binding the contract method 0x788bc78c.
//
// Solidity: function setVersion(string _newVersion) returns()
func (_LidoMatic *LidoMaticTransactor) SetVersion(opts *bind.TransactOpts, _newVersion string) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "setVersion", _newVersion)
}

// SetVersion is a paid mutator transaction binding the contract method 0x788bc78c.
//
// Solidity: function setVersion(string _newVersion) returns()
func (_LidoMatic *LidoMaticSession) SetVersion(_newVersion string) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetVersion(&_LidoMatic.TransactOpts, _newVersion)
}

// SetVersion is a paid mutator transaction binding the contract method 0x788bc78c.
//
// Solidity: function setVersion(string _newVersion) returns()
func (_LidoMatic *LidoMaticTransactorSession) SetVersion(_newVersion string) (*types.Transaction, error) {
	return _LidoMatic.Contract.SetVersion(&_LidoMatic.TransactOpts, _newVersion)
}

// Submit is a paid mutator transaction binding the contract method 0xf532e86a.
//
// Solidity: function submit(uint256 _amount, address _referral) returns(uint256)
func (_LidoMatic *LidoMaticTransactor) Submit(opts *bind.TransactOpts, _amount *big.Int, _referral common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "submit", _amount, _referral)
}

// Submit is a paid mutator transaction binding the contract method 0xf532e86a.
//
// Solidity: function submit(uint256 _amount, address _referral) returns(uint256)
func (_LidoMatic *LidoMaticSession) Submit(_amount *big.Int, _referral common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.Submit(&_LidoMatic.TransactOpts, _amount, _referral)
}

// Submit is a paid mutator transaction binding the contract method 0xf532e86a.
//
// Solidity: function submit(uint256 _amount, address _referral) returns(uint256)
func (_LidoMatic *LidoMaticTransactorSession) Submit(_amount *big.Int, _referral common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.Submit(&_LidoMatic.TransactOpts, _amount, _referral)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.Transfer(&_LidoMatic.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.Transfer(&_LidoMatic.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.TransferFrom(&_LidoMatic.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_LidoMatic *LidoMaticTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _LidoMatic.Contract.TransferFrom(&_LidoMatic.TransactOpts, from, to, amount)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_LidoMatic *LidoMaticTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_LidoMatic *LidoMaticSession) Unpause() (*types.Transaction, error) {
	return _LidoMatic.Contract.Unpause(&_LidoMatic.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_LidoMatic *LidoMaticTransactorSession) Unpause() (*types.Transaction, error) {
	return _LidoMatic.Contract.Unpause(&_LidoMatic.TransactOpts)
}

// WithdrawTotalDelegated is a paid mutator transaction binding the contract method 0xc75e7832.
//
// Solidity: function withdrawTotalDelegated(address _validatorShare) returns()
func (_LidoMatic *LidoMaticTransactor) WithdrawTotalDelegated(opts *bind.TransactOpts, _validatorShare common.Address) (*types.Transaction, error) {
	return _LidoMatic.contract.Transact(opts, "withdrawTotalDelegated", _validatorShare)
}

// WithdrawTotalDelegated is a paid mutator transaction binding the contract method 0xc75e7832.
//
// Solidity: function withdrawTotalDelegated(address _validatorShare) returns()
func (_LidoMatic *LidoMaticSession) WithdrawTotalDelegated(_validatorShare common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.WithdrawTotalDelegated(&_LidoMatic.TransactOpts, _validatorShare)
}

// WithdrawTotalDelegated is a paid mutator transaction binding the contract method 0xc75e7832.
//
// Solidity: function withdrawTotalDelegated(address _validatorShare) returns()
func (_LidoMatic *LidoMaticTransactorSession) WithdrawTotalDelegated(_validatorShare common.Address) (*types.Transaction, error) {
	return _LidoMatic.Contract.WithdrawTotalDelegated(&_LidoMatic.TransactOpts, _validatorShare)
}

// LidoMaticApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the LidoMatic contract.
type LidoMaticApprovalIterator struct {
	Event *LidoMaticApproval // Event containing the contract specifics and raw log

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
func (it *LidoMaticApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticApproval)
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
		it.Event = new(LidoMaticApproval)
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
func (it *LidoMaticApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticApproval represents a Approval event raised by the LidoMatic contract.
type LidoMaticApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_LidoMatic *LidoMaticFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*LidoMaticApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticApprovalIterator{contract: _LidoMatic.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_LidoMatic *LidoMaticFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *LidoMaticApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticApproval)
				if err := _LidoMatic.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_LidoMatic *LidoMaticFilterer) ParseApproval(log types.Log) (*LidoMaticApproval, error) {
	event := new(LidoMaticApproval)
	if err := _LidoMatic.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticClaimTokensEventIterator is returned from FilterClaimTokensEvent and is used to iterate over the raw logs and unpacked data for ClaimTokensEvent events raised by the LidoMatic contract.
type LidoMaticClaimTokensEventIterator struct {
	Event *LidoMaticClaimTokensEvent // Event containing the contract specifics and raw log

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
func (it *LidoMaticClaimTokensEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticClaimTokensEvent)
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
		it.Event = new(LidoMaticClaimTokensEvent)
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
func (it *LidoMaticClaimTokensEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticClaimTokensEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticClaimTokensEvent represents a ClaimTokensEvent event raised by the LidoMatic contract.
type LidoMaticClaimTokensEvent struct {
	From          common.Address
	Id            *big.Int
	AmountClaimed *big.Int
	AmountBurned  *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterClaimTokensEvent is a free log retrieval operation binding the contract event 0xaca94a3466fab333b79851ab29b0715612740e4ae0d891ef8e9bd2a1bf5e24dd.
//
// Solidity: event ClaimTokensEvent(address indexed _from, uint256 indexed _id, uint256 indexed _amountClaimed, uint256 _amountBurned)
func (_LidoMatic *LidoMaticFilterer) FilterClaimTokensEvent(opts *bind.FilterOpts, _from []common.Address, _id []*big.Int, _amountClaimed []*big.Int) (*LidoMaticClaimTokensEventIterator, error) {

	var _fromRule []interface{}
	for _, _fromItem := range _from {
		_fromRule = append(_fromRule, _fromItem)
	}
	var _idRule []interface{}
	for _, _idItem := range _id {
		_idRule = append(_idRule, _idItem)
	}
	var _amountClaimedRule []interface{}
	for _, _amountClaimedItem := range _amountClaimed {
		_amountClaimedRule = append(_amountClaimedRule, _amountClaimedItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "ClaimTokensEvent", _fromRule, _idRule, _amountClaimedRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticClaimTokensEventIterator{contract: _LidoMatic.contract, event: "ClaimTokensEvent", logs: logs, sub: sub}, nil
}

// WatchClaimTokensEvent is a free log subscription operation binding the contract event 0xaca94a3466fab333b79851ab29b0715612740e4ae0d891ef8e9bd2a1bf5e24dd.
//
// Solidity: event ClaimTokensEvent(address indexed _from, uint256 indexed _id, uint256 indexed _amountClaimed, uint256 _amountBurned)
func (_LidoMatic *LidoMaticFilterer) WatchClaimTokensEvent(opts *bind.WatchOpts, sink chan<- *LidoMaticClaimTokensEvent, _from []common.Address, _id []*big.Int, _amountClaimed []*big.Int) (event.Subscription, error) {

	var _fromRule []interface{}
	for _, _fromItem := range _from {
		_fromRule = append(_fromRule, _fromItem)
	}
	var _idRule []interface{}
	for _, _idItem := range _id {
		_idRule = append(_idRule, _idItem)
	}
	var _amountClaimedRule []interface{}
	for _, _amountClaimedItem := range _amountClaimed {
		_amountClaimedRule = append(_amountClaimedRule, _amountClaimedItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "ClaimTokensEvent", _fromRule, _idRule, _amountClaimedRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticClaimTokensEvent)
				if err := _LidoMatic.contract.UnpackLog(event, "ClaimTokensEvent", log); err != nil {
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

// ParseClaimTokensEvent is a log parse operation binding the contract event 0xaca94a3466fab333b79851ab29b0715612740e4ae0d891ef8e9bd2a1bf5e24dd.
//
// Solidity: event ClaimTokensEvent(address indexed _from, uint256 indexed _id, uint256 indexed _amountClaimed, uint256 _amountBurned)
func (_LidoMatic *LidoMaticFilterer) ParseClaimTokensEvent(log types.Log) (*LidoMaticClaimTokensEvent, error) {
	event := new(LidoMaticClaimTokensEvent)
	if err := _LidoMatic.contract.UnpackLog(event, "ClaimTokensEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticClaimTotalDelegatedEventIterator is returned from FilterClaimTotalDelegatedEvent and is used to iterate over the raw logs and unpacked data for ClaimTotalDelegatedEvent events raised by the LidoMatic contract.
type LidoMaticClaimTotalDelegatedEventIterator struct {
	Event *LidoMaticClaimTotalDelegatedEvent // Event containing the contract specifics and raw log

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
func (it *LidoMaticClaimTotalDelegatedEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticClaimTotalDelegatedEvent)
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
		it.Event = new(LidoMaticClaimTotalDelegatedEvent)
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
func (it *LidoMaticClaimTotalDelegatedEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticClaimTotalDelegatedEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticClaimTotalDelegatedEvent represents a ClaimTotalDelegatedEvent event raised by the LidoMatic contract.
type LidoMaticClaimTotalDelegatedEvent struct {
	ValidatorShare common.Address
	AmountClaimed  *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterClaimTotalDelegatedEvent is a free log retrieval operation binding the contract event 0x4c42a3bec298a4d82d41b7a540d8ebc22d91ee8a61459bce23849ff470d31dea.
//
// Solidity: event ClaimTotalDelegatedEvent(address indexed validatorShare, uint256 indexed amountClaimed)
func (_LidoMatic *LidoMaticFilterer) FilterClaimTotalDelegatedEvent(opts *bind.FilterOpts, validatorShare []common.Address, amountClaimed []*big.Int) (*LidoMaticClaimTotalDelegatedEventIterator, error) {

	var validatorShareRule []interface{}
	for _, validatorShareItem := range validatorShare {
		validatorShareRule = append(validatorShareRule, validatorShareItem)
	}
	var amountClaimedRule []interface{}
	for _, amountClaimedItem := range amountClaimed {
		amountClaimedRule = append(amountClaimedRule, amountClaimedItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "ClaimTotalDelegatedEvent", validatorShareRule, amountClaimedRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticClaimTotalDelegatedEventIterator{contract: _LidoMatic.contract, event: "ClaimTotalDelegatedEvent", logs: logs, sub: sub}, nil
}

// WatchClaimTotalDelegatedEvent is a free log subscription operation binding the contract event 0x4c42a3bec298a4d82d41b7a540d8ebc22d91ee8a61459bce23849ff470d31dea.
//
// Solidity: event ClaimTotalDelegatedEvent(address indexed validatorShare, uint256 indexed amountClaimed)
func (_LidoMatic *LidoMaticFilterer) WatchClaimTotalDelegatedEvent(opts *bind.WatchOpts, sink chan<- *LidoMaticClaimTotalDelegatedEvent, validatorShare []common.Address, amountClaimed []*big.Int) (event.Subscription, error) {

	var validatorShareRule []interface{}
	for _, validatorShareItem := range validatorShare {
		validatorShareRule = append(validatorShareRule, validatorShareItem)
	}
	var amountClaimedRule []interface{}
	for _, amountClaimedItem := range amountClaimed {
		amountClaimedRule = append(amountClaimedRule, amountClaimedItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "ClaimTotalDelegatedEvent", validatorShareRule, amountClaimedRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticClaimTotalDelegatedEvent)
				if err := _LidoMatic.contract.UnpackLog(event, "ClaimTotalDelegatedEvent", log); err != nil {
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

// ParseClaimTotalDelegatedEvent is a log parse operation binding the contract event 0x4c42a3bec298a4d82d41b7a540d8ebc22d91ee8a61459bce23849ff470d31dea.
//
// Solidity: event ClaimTotalDelegatedEvent(address indexed validatorShare, uint256 indexed amountClaimed)
func (_LidoMatic *LidoMaticFilterer) ParseClaimTotalDelegatedEvent(log types.Log) (*LidoMaticClaimTotalDelegatedEvent, error) {
	event := new(LidoMaticClaimTotalDelegatedEvent)
	if err := _LidoMatic.contract.UnpackLog(event, "ClaimTotalDelegatedEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticDelegateEventIterator is returned from FilterDelegateEvent and is used to iterate over the raw logs and unpacked data for DelegateEvent events raised by the LidoMatic contract.
type LidoMaticDelegateEventIterator struct {
	Event *LidoMaticDelegateEvent // Event containing the contract specifics and raw log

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
func (it *LidoMaticDelegateEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticDelegateEvent)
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
		it.Event = new(LidoMaticDelegateEvent)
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
func (it *LidoMaticDelegateEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticDelegateEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticDelegateEvent represents a DelegateEvent event raised by the LidoMatic contract.
type LidoMaticDelegateEvent struct {
	AmountDelegated *big.Int
	Remainder       *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterDelegateEvent is a free log retrieval operation binding the contract event 0x421adba60af7a6b11679e2ac133b1bc91d3de91d56866ec19703d9d60cf950c8.
//
// Solidity: event DelegateEvent(uint256 indexed _amountDelegated, uint256 indexed _remainder)
func (_LidoMatic *LidoMaticFilterer) FilterDelegateEvent(opts *bind.FilterOpts, _amountDelegated []*big.Int, _remainder []*big.Int) (*LidoMaticDelegateEventIterator, error) {

	var _amountDelegatedRule []interface{}
	for _, _amountDelegatedItem := range _amountDelegated {
		_amountDelegatedRule = append(_amountDelegatedRule, _amountDelegatedItem)
	}
	var _remainderRule []interface{}
	for _, _remainderItem := range _remainder {
		_remainderRule = append(_remainderRule, _remainderItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "DelegateEvent", _amountDelegatedRule, _remainderRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticDelegateEventIterator{contract: _LidoMatic.contract, event: "DelegateEvent", logs: logs, sub: sub}, nil
}

// WatchDelegateEvent is a free log subscription operation binding the contract event 0x421adba60af7a6b11679e2ac133b1bc91d3de91d56866ec19703d9d60cf950c8.
//
// Solidity: event DelegateEvent(uint256 indexed _amountDelegated, uint256 indexed _remainder)
func (_LidoMatic *LidoMaticFilterer) WatchDelegateEvent(opts *bind.WatchOpts, sink chan<- *LidoMaticDelegateEvent, _amountDelegated []*big.Int, _remainder []*big.Int) (event.Subscription, error) {

	var _amountDelegatedRule []interface{}
	for _, _amountDelegatedItem := range _amountDelegated {
		_amountDelegatedRule = append(_amountDelegatedRule, _amountDelegatedItem)
	}
	var _remainderRule []interface{}
	for _, _remainderItem := range _remainder {
		_remainderRule = append(_remainderRule, _remainderItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "DelegateEvent", _amountDelegatedRule, _remainderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticDelegateEvent)
				if err := _LidoMatic.contract.UnpackLog(event, "DelegateEvent", log); err != nil {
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

// ParseDelegateEvent is a log parse operation binding the contract event 0x421adba60af7a6b11679e2ac133b1bc91d3de91d56866ec19703d9d60cf950c8.
//
// Solidity: event DelegateEvent(uint256 indexed _amountDelegated, uint256 indexed _remainder)
func (_LidoMatic *LidoMaticFilterer) ParseDelegateEvent(log types.Log) (*LidoMaticDelegateEvent, error) {
	event := new(LidoMaticDelegateEvent)
	if err := _LidoMatic.contract.UnpackLog(event, "DelegateEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticDistributeRewardsEventIterator is returned from FilterDistributeRewardsEvent and is used to iterate over the raw logs and unpacked data for DistributeRewardsEvent events raised by the LidoMatic contract.
type LidoMaticDistributeRewardsEventIterator struct {
	Event *LidoMaticDistributeRewardsEvent // Event containing the contract specifics and raw log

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
func (it *LidoMaticDistributeRewardsEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticDistributeRewardsEvent)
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
		it.Event = new(LidoMaticDistributeRewardsEvent)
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
func (it *LidoMaticDistributeRewardsEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticDistributeRewardsEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticDistributeRewardsEvent represents a DistributeRewardsEvent event raised by the LidoMatic contract.
type LidoMaticDistributeRewardsEvent struct {
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDistributeRewardsEvent is a free log retrieval operation binding the contract event 0x4e3c6a1e602996ae70905ac6165ed2434753246e3bfa52b6ca6852b40e2d4408.
//
// Solidity: event DistributeRewardsEvent(uint256 indexed _amount)
func (_LidoMatic *LidoMaticFilterer) FilterDistributeRewardsEvent(opts *bind.FilterOpts, _amount []*big.Int) (*LidoMaticDistributeRewardsEventIterator, error) {

	var _amountRule []interface{}
	for _, _amountItem := range _amount {
		_amountRule = append(_amountRule, _amountItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "DistributeRewardsEvent", _amountRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticDistributeRewardsEventIterator{contract: _LidoMatic.contract, event: "DistributeRewardsEvent", logs: logs, sub: sub}, nil
}

// WatchDistributeRewardsEvent is a free log subscription operation binding the contract event 0x4e3c6a1e602996ae70905ac6165ed2434753246e3bfa52b6ca6852b40e2d4408.
//
// Solidity: event DistributeRewardsEvent(uint256 indexed _amount)
func (_LidoMatic *LidoMaticFilterer) WatchDistributeRewardsEvent(opts *bind.WatchOpts, sink chan<- *LidoMaticDistributeRewardsEvent, _amount []*big.Int) (event.Subscription, error) {

	var _amountRule []interface{}
	for _, _amountItem := range _amount {
		_amountRule = append(_amountRule, _amountItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "DistributeRewardsEvent", _amountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticDistributeRewardsEvent)
				if err := _LidoMatic.contract.UnpackLog(event, "DistributeRewardsEvent", log); err != nil {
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

// ParseDistributeRewardsEvent is a log parse operation binding the contract event 0x4e3c6a1e602996ae70905ac6165ed2434753246e3bfa52b6ca6852b40e2d4408.
//
// Solidity: event DistributeRewardsEvent(uint256 indexed _amount)
func (_LidoMatic *LidoMaticFilterer) ParseDistributeRewardsEvent(log types.Log) (*LidoMaticDistributeRewardsEvent, error) {
	event := new(LidoMaticDistributeRewardsEvent)
	if err := _LidoMatic.contract.UnpackLog(event, "DistributeRewardsEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the LidoMatic contract.
type LidoMaticPausedIterator struct {
	Event *LidoMaticPaused // Event containing the contract specifics and raw log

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
func (it *LidoMaticPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticPaused)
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
		it.Event = new(LidoMaticPaused)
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
func (it *LidoMaticPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticPaused represents a Paused event raised by the LidoMatic contract.
type LidoMaticPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_LidoMatic *LidoMaticFilterer) FilterPaused(opts *bind.FilterOpts) (*LidoMaticPausedIterator, error) {

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &LidoMaticPausedIterator{contract: _LidoMatic.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_LidoMatic *LidoMaticFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *LidoMaticPaused) (event.Subscription, error) {

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticPaused)
				if err := _LidoMatic.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_LidoMatic *LidoMaticFilterer) ParsePaused(log types.Log) (*LidoMaticPaused, error) {
	event := new(LidoMaticPaused)
	if err := _LidoMatic.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticRequestWithdrawEventIterator is returned from FilterRequestWithdrawEvent and is used to iterate over the raw logs and unpacked data for RequestWithdrawEvent events raised by the LidoMatic contract.
type LidoMaticRequestWithdrawEventIterator struct {
	Event *LidoMaticRequestWithdrawEvent // Event containing the contract specifics and raw log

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
func (it *LidoMaticRequestWithdrawEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticRequestWithdrawEvent)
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
		it.Event = new(LidoMaticRequestWithdrawEvent)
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
func (it *LidoMaticRequestWithdrawEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticRequestWithdrawEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticRequestWithdrawEvent represents a RequestWithdrawEvent event raised by the LidoMatic contract.
type LidoMaticRequestWithdrawEvent struct {
	From     common.Address
	Amount   *big.Int
	Referral common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRequestWithdrawEvent is a free log retrieval operation binding the contract event 0x4318b22a7b774533f1c9cd7102530d96faffc18ef44a1ecb56abc9a55d49fd8b.
//
// Solidity: event RequestWithdrawEvent(address indexed _from, uint256 _amount, address indexed _referral)
func (_LidoMatic *LidoMaticFilterer) FilterRequestWithdrawEvent(opts *bind.FilterOpts, _from []common.Address, _referral []common.Address) (*LidoMaticRequestWithdrawEventIterator, error) {

	var _fromRule []interface{}
	for _, _fromItem := range _from {
		_fromRule = append(_fromRule, _fromItem)
	}

	var _referralRule []interface{}
	for _, _referralItem := range _referral {
		_referralRule = append(_referralRule, _referralItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "RequestWithdrawEvent", _fromRule, _referralRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticRequestWithdrawEventIterator{contract: _LidoMatic.contract, event: "RequestWithdrawEvent", logs: logs, sub: sub}, nil
}

// WatchRequestWithdrawEvent is a free log subscription operation binding the contract event 0x4318b22a7b774533f1c9cd7102530d96faffc18ef44a1ecb56abc9a55d49fd8b.
//
// Solidity: event RequestWithdrawEvent(address indexed _from, uint256 _amount, address indexed _referral)
func (_LidoMatic *LidoMaticFilterer) WatchRequestWithdrawEvent(opts *bind.WatchOpts, sink chan<- *LidoMaticRequestWithdrawEvent, _from []common.Address, _referral []common.Address) (event.Subscription, error) {

	var _fromRule []interface{}
	for _, _fromItem := range _from {
		_fromRule = append(_fromRule, _fromItem)
	}

	var _referralRule []interface{}
	for _, _referralItem := range _referral {
		_referralRule = append(_referralRule, _referralItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "RequestWithdrawEvent", _fromRule, _referralRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticRequestWithdrawEvent)
				if err := _LidoMatic.contract.UnpackLog(event, "RequestWithdrawEvent", log); err != nil {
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

// ParseRequestWithdrawEvent is a log parse operation binding the contract event 0x4318b22a7b774533f1c9cd7102530d96faffc18ef44a1ecb56abc9a55d49fd8b.
//
// Solidity: event RequestWithdrawEvent(address indexed _from, uint256 _amount, address indexed _referral)
func (_LidoMatic *LidoMaticFilterer) ParseRequestWithdrawEvent(log types.Log) (*LidoMaticRequestWithdrawEvent, error) {
	event := new(LidoMaticRequestWithdrawEvent)
	if err := _LidoMatic.contract.UnpackLog(event, "RequestWithdrawEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the LidoMatic contract.
type LidoMaticRoleAdminChangedIterator struct {
	Event *LidoMaticRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *LidoMaticRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticRoleAdminChanged)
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
		it.Event = new(LidoMaticRoleAdminChanged)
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
func (it *LidoMaticRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticRoleAdminChanged represents a RoleAdminChanged event raised by the LidoMatic contract.
type LidoMaticRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_LidoMatic *LidoMaticFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*LidoMaticRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticRoleAdminChangedIterator{contract: _LidoMatic.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_LidoMatic *LidoMaticFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *LidoMaticRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticRoleAdminChanged)
				if err := _LidoMatic.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_LidoMatic *LidoMaticFilterer) ParseRoleAdminChanged(log types.Log) (*LidoMaticRoleAdminChanged, error) {
	event := new(LidoMaticRoleAdminChanged)
	if err := _LidoMatic.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the LidoMatic contract.
type LidoMaticRoleGrantedIterator struct {
	Event *LidoMaticRoleGranted // Event containing the contract specifics and raw log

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
func (it *LidoMaticRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticRoleGranted)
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
		it.Event = new(LidoMaticRoleGranted)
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
func (it *LidoMaticRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticRoleGranted represents a RoleGranted event raised by the LidoMatic contract.
type LidoMaticRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_LidoMatic *LidoMaticFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*LidoMaticRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticRoleGrantedIterator{contract: _LidoMatic.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_LidoMatic *LidoMaticFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *LidoMaticRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticRoleGranted)
				if err := _LidoMatic.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_LidoMatic *LidoMaticFilterer) ParseRoleGranted(log types.Log) (*LidoMaticRoleGranted, error) {
	event := new(LidoMaticRoleGranted)
	if err := _LidoMatic.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the LidoMatic contract.
type LidoMaticRoleRevokedIterator struct {
	Event *LidoMaticRoleRevoked // Event containing the contract specifics and raw log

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
func (it *LidoMaticRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticRoleRevoked)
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
		it.Event = new(LidoMaticRoleRevoked)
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
func (it *LidoMaticRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticRoleRevoked represents a RoleRevoked event raised by the LidoMatic contract.
type LidoMaticRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_LidoMatic *LidoMaticFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*LidoMaticRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticRoleRevokedIterator{contract: _LidoMatic.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_LidoMatic *LidoMaticFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *LidoMaticRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticRoleRevoked)
				if err := _LidoMatic.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_LidoMatic *LidoMaticFilterer) ParseRoleRevoked(log types.Log) (*LidoMaticRoleRevoked, error) {
	event := new(LidoMaticRoleRevoked)
	if err := _LidoMatic.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetDaoAddressIterator is returned from FilterSetDaoAddress and is used to iterate over the raw logs and unpacked data for SetDaoAddress events raised by the LidoMatic contract.
type LidoMaticSetDaoAddressIterator struct {
	Event *LidoMaticSetDaoAddress // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetDaoAddressIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetDaoAddress)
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
		it.Event = new(LidoMaticSetDaoAddress)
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
func (it *LidoMaticSetDaoAddressIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetDaoAddressIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetDaoAddress represents a SetDaoAddress event raised by the LidoMatic contract.
type LidoMaticSetDaoAddress struct {
	OldDaoAddress common.Address
	NewDaoAddress common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSetDaoAddress is a free log retrieval operation binding the contract event 0x3b8dbc80bf27331221431f1c8b2c6fe358eadfdb3c3d7085e6a2521eeb775b07.
//
// Solidity: event SetDaoAddress(address oldDaoAddress, address newDaoAddress)
func (_LidoMatic *LidoMaticFilterer) FilterSetDaoAddress(opts *bind.FilterOpts) (*LidoMaticSetDaoAddressIterator, error) {

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetDaoAddress")
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetDaoAddressIterator{contract: _LidoMatic.contract, event: "SetDaoAddress", logs: logs, sub: sub}, nil
}

// WatchSetDaoAddress is a free log subscription operation binding the contract event 0x3b8dbc80bf27331221431f1c8b2c6fe358eadfdb3c3d7085e6a2521eeb775b07.
//
// Solidity: event SetDaoAddress(address oldDaoAddress, address newDaoAddress)
func (_LidoMatic *LidoMaticFilterer) WatchSetDaoAddress(opts *bind.WatchOpts, sink chan<- *LidoMaticSetDaoAddress) (event.Subscription, error) {

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetDaoAddress")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetDaoAddress)
				if err := _LidoMatic.contract.UnpackLog(event, "SetDaoAddress", log); err != nil {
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

// ParseSetDaoAddress is a log parse operation binding the contract event 0x3b8dbc80bf27331221431f1c8b2c6fe358eadfdb3c3d7085e6a2521eeb775b07.
//
// Solidity: event SetDaoAddress(address oldDaoAddress, address newDaoAddress)
func (_LidoMatic *LidoMaticFilterer) ParseSetDaoAddress(log types.Log) (*LidoMaticSetDaoAddress, error) {
	event := new(LidoMaticSetDaoAddress)
	if err := _LidoMatic.contract.UnpackLog(event, "SetDaoAddress", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetDelegationLowerBoundIterator is returned from FilterSetDelegationLowerBound and is used to iterate over the raw logs and unpacked data for SetDelegationLowerBound events raised by the LidoMatic contract.
type LidoMaticSetDelegationLowerBoundIterator struct {
	Event *LidoMaticSetDelegationLowerBound // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetDelegationLowerBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetDelegationLowerBound)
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
		it.Event = new(LidoMaticSetDelegationLowerBound)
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
func (it *LidoMaticSetDelegationLowerBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetDelegationLowerBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetDelegationLowerBound represents a SetDelegationLowerBound event raised by the LidoMatic contract.
type LidoMaticSetDelegationLowerBound struct {
	DelegationLowerBound *big.Int
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterSetDelegationLowerBound is a free log retrieval operation binding the contract event 0x1cabc2f7b706218bb8613769cd658789cd6f1860310413b841020a2c7b7a0e32.
//
// Solidity: event SetDelegationLowerBound(uint256 indexed _delegationLowerBound)
func (_LidoMatic *LidoMaticFilterer) FilterSetDelegationLowerBound(opts *bind.FilterOpts, _delegationLowerBound []*big.Int) (*LidoMaticSetDelegationLowerBoundIterator, error) {

	var _delegationLowerBoundRule []interface{}
	for _, _delegationLowerBoundItem := range _delegationLowerBound {
		_delegationLowerBoundRule = append(_delegationLowerBoundRule, _delegationLowerBoundItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetDelegationLowerBound", _delegationLowerBoundRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetDelegationLowerBoundIterator{contract: _LidoMatic.contract, event: "SetDelegationLowerBound", logs: logs, sub: sub}, nil
}

// WatchSetDelegationLowerBound is a free log subscription operation binding the contract event 0x1cabc2f7b706218bb8613769cd658789cd6f1860310413b841020a2c7b7a0e32.
//
// Solidity: event SetDelegationLowerBound(uint256 indexed _delegationLowerBound)
func (_LidoMatic *LidoMaticFilterer) WatchSetDelegationLowerBound(opts *bind.WatchOpts, sink chan<- *LidoMaticSetDelegationLowerBound, _delegationLowerBound []*big.Int) (event.Subscription, error) {

	var _delegationLowerBoundRule []interface{}
	for _, _delegationLowerBoundItem := range _delegationLowerBound {
		_delegationLowerBoundRule = append(_delegationLowerBoundRule, _delegationLowerBoundItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetDelegationLowerBound", _delegationLowerBoundRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetDelegationLowerBound)
				if err := _LidoMatic.contract.UnpackLog(event, "SetDelegationLowerBound", log); err != nil {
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

// ParseSetDelegationLowerBound is a log parse operation binding the contract event 0x1cabc2f7b706218bb8613769cd658789cd6f1860310413b841020a2c7b7a0e32.
//
// Solidity: event SetDelegationLowerBound(uint256 indexed _delegationLowerBound)
func (_LidoMatic *LidoMaticFilterer) ParseSetDelegationLowerBound(log types.Log) (*LidoMaticSetDelegationLowerBound, error) {
	event := new(LidoMaticSetDelegationLowerBound)
	if err := _LidoMatic.contract.UnpackLog(event, "SetDelegationLowerBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetFeesIterator is returned from FilterSetFees and is used to iterate over the raw logs and unpacked data for SetFees events raised by the LidoMatic contract.
type LidoMaticSetFeesIterator struct {
	Event *LidoMaticSetFees // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetFeesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetFees)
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
		it.Event = new(LidoMaticSetFees)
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
func (it *LidoMaticSetFeesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetFeesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetFees represents a SetFees event raised by the LidoMatic contract.
type LidoMaticSetFees struct {
	DaoFee       *big.Int
	OperatorsFee *big.Int
	InsuranceFee *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSetFees is a free log retrieval operation binding the contract event 0x37322890d66d781059d797be5e2f27dc160a34d8bc0a8e09116cb9a773ce88ef.
//
// Solidity: event SetFees(uint256 daoFee, uint256 operatorsFee, uint256 insuranceFee)
func (_LidoMatic *LidoMaticFilterer) FilterSetFees(opts *bind.FilterOpts) (*LidoMaticSetFeesIterator, error) {

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetFees")
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetFeesIterator{contract: _LidoMatic.contract, event: "SetFees", logs: logs, sub: sub}, nil
}

// WatchSetFees is a free log subscription operation binding the contract event 0x37322890d66d781059d797be5e2f27dc160a34d8bc0a8e09116cb9a773ce88ef.
//
// Solidity: event SetFees(uint256 daoFee, uint256 operatorsFee, uint256 insuranceFee)
func (_LidoMatic *LidoMaticFilterer) WatchSetFees(opts *bind.WatchOpts, sink chan<- *LidoMaticSetFees) (event.Subscription, error) {

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetFees")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetFees)
				if err := _LidoMatic.contract.UnpackLog(event, "SetFees", log); err != nil {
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

// ParseSetFees is a log parse operation binding the contract event 0x37322890d66d781059d797be5e2f27dc160a34d8bc0a8e09116cb9a773ce88ef.
//
// Solidity: event SetFees(uint256 daoFee, uint256 operatorsFee, uint256 insuranceFee)
func (_LidoMatic *LidoMaticFilterer) ParseSetFees(log types.Log) (*LidoMaticSetFees, error) {
	event := new(LidoMaticSetFees)
	if err := _LidoMatic.contract.UnpackLog(event, "SetFees", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetFxStateRootTunnelIterator is returned from FilterSetFxStateRootTunnel and is used to iterate over the raw logs and unpacked data for SetFxStateRootTunnel events raised by the LidoMatic contract.
type LidoMaticSetFxStateRootTunnelIterator struct {
	Event *LidoMaticSetFxStateRootTunnel // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetFxStateRootTunnelIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetFxStateRootTunnel)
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
		it.Event = new(LidoMaticSetFxStateRootTunnel)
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
func (it *LidoMaticSetFxStateRootTunnelIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetFxStateRootTunnelIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetFxStateRootTunnel represents a SetFxStateRootTunnel event raised by the LidoMatic contract.
type LidoMaticSetFxStateRootTunnel struct {
	OldFxStateRootTunnel common.Address
	NewFxStateRootTunnel common.Address
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterSetFxStateRootTunnel is a free log retrieval operation binding the contract event 0x8f8196a0718fc814ab20b90fdc8c2024046578345148e1b903b20667f693a6ba.
//
// Solidity: event SetFxStateRootTunnel(address oldFxStateRootTunnel, address newFxStateRootTunnel)
func (_LidoMatic *LidoMaticFilterer) FilterSetFxStateRootTunnel(opts *bind.FilterOpts) (*LidoMaticSetFxStateRootTunnelIterator, error) {

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetFxStateRootTunnel")
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetFxStateRootTunnelIterator{contract: _LidoMatic.contract, event: "SetFxStateRootTunnel", logs: logs, sub: sub}, nil
}

// WatchSetFxStateRootTunnel is a free log subscription operation binding the contract event 0x8f8196a0718fc814ab20b90fdc8c2024046578345148e1b903b20667f693a6ba.
//
// Solidity: event SetFxStateRootTunnel(address oldFxStateRootTunnel, address newFxStateRootTunnel)
func (_LidoMatic *LidoMaticFilterer) WatchSetFxStateRootTunnel(opts *bind.WatchOpts, sink chan<- *LidoMaticSetFxStateRootTunnel) (event.Subscription, error) {

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetFxStateRootTunnel")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetFxStateRootTunnel)
				if err := _LidoMatic.contract.UnpackLog(event, "SetFxStateRootTunnel", log); err != nil {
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

// ParseSetFxStateRootTunnel is a log parse operation binding the contract event 0x8f8196a0718fc814ab20b90fdc8c2024046578345148e1b903b20667f693a6ba.
//
// Solidity: event SetFxStateRootTunnel(address oldFxStateRootTunnel, address newFxStateRootTunnel)
func (_LidoMatic *LidoMaticFilterer) ParseSetFxStateRootTunnel(log types.Log) (*LidoMaticSetFxStateRootTunnel, error) {
	event := new(LidoMaticSetFxStateRootTunnel)
	if err := _LidoMatic.contract.UnpackLog(event, "SetFxStateRootTunnel", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetInsuranceAddressIterator is returned from FilterSetInsuranceAddress and is used to iterate over the raw logs and unpacked data for SetInsuranceAddress events raised by the LidoMatic contract.
type LidoMaticSetInsuranceAddressIterator struct {
	Event *LidoMaticSetInsuranceAddress // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetInsuranceAddressIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetInsuranceAddress)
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
		it.Event = new(LidoMaticSetInsuranceAddress)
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
func (it *LidoMaticSetInsuranceAddressIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetInsuranceAddressIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetInsuranceAddress represents a SetInsuranceAddress event raised by the LidoMatic contract.
type LidoMaticSetInsuranceAddress struct {
	NewInsuranceAddress common.Address
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterSetInsuranceAddress is a free log retrieval operation binding the contract event 0x4029fa39dede0b39dd254005137e18c9116d6b2620b2037632c09bf89404c6d7.
//
// Solidity: event SetInsuranceAddress(address indexed _newInsuranceAddress)
func (_LidoMatic *LidoMaticFilterer) FilterSetInsuranceAddress(opts *bind.FilterOpts, _newInsuranceAddress []common.Address) (*LidoMaticSetInsuranceAddressIterator, error) {

	var _newInsuranceAddressRule []interface{}
	for _, _newInsuranceAddressItem := range _newInsuranceAddress {
		_newInsuranceAddressRule = append(_newInsuranceAddressRule, _newInsuranceAddressItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetInsuranceAddress", _newInsuranceAddressRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetInsuranceAddressIterator{contract: _LidoMatic.contract, event: "SetInsuranceAddress", logs: logs, sub: sub}, nil
}

// WatchSetInsuranceAddress is a free log subscription operation binding the contract event 0x4029fa39dede0b39dd254005137e18c9116d6b2620b2037632c09bf89404c6d7.
//
// Solidity: event SetInsuranceAddress(address indexed _newInsuranceAddress)
func (_LidoMatic *LidoMaticFilterer) WatchSetInsuranceAddress(opts *bind.WatchOpts, sink chan<- *LidoMaticSetInsuranceAddress, _newInsuranceAddress []common.Address) (event.Subscription, error) {

	var _newInsuranceAddressRule []interface{}
	for _, _newInsuranceAddressItem := range _newInsuranceAddress {
		_newInsuranceAddressRule = append(_newInsuranceAddressRule, _newInsuranceAddressItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetInsuranceAddress", _newInsuranceAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetInsuranceAddress)
				if err := _LidoMatic.contract.UnpackLog(event, "SetInsuranceAddress", log); err != nil {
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

// ParseSetInsuranceAddress is a log parse operation binding the contract event 0x4029fa39dede0b39dd254005137e18c9116d6b2620b2037632c09bf89404c6d7.
//
// Solidity: event SetInsuranceAddress(address indexed _newInsuranceAddress)
func (_LidoMatic *LidoMaticFilterer) ParseSetInsuranceAddress(log types.Log) (*LidoMaticSetInsuranceAddress, error) {
	event := new(LidoMaticSetInsuranceAddress)
	if err := _LidoMatic.contract.UnpackLog(event, "SetInsuranceAddress", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetLidoNFTIterator is returned from FilterSetLidoNFT and is used to iterate over the raw logs and unpacked data for SetLidoNFT events raised by the LidoMatic contract.
type LidoMaticSetLidoNFTIterator struct {
	Event *LidoMaticSetLidoNFT // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetLidoNFTIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetLidoNFT)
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
		it.Event = new(LidoMaticSetLidoNFT)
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
func (it *LidoMaticSetLidoNFTIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetLidoNFTIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetLidoNFT represents a SetLidoNFT event raised by the LidoMatic contract.
type LidoMaticSetLidoNFT struct {
	OldLidoNFT common.Address
	NewLidoNFT common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSetLidoNFT is a free log retrieval operation binding the contract event 0x3879f4996438c287cec42ea09f698215be51d075ec446a9f5bc83c98ccc19101.
//
// Solidity: event SetLidoNFT(address oldLidoNFT, address newLidoNFT)
func (_LidoMatic *LidoMaticFilterer) FilterSetLidoNFT(opts *bind.FilterOpts) (*LidoMaticSetLidoNFTIterator, error) {

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetLidoNFT")
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetLidoNFTIterator{contract: _LidoMatic.contract, event: "SetLidoNFT", logs: logs, sub: sub}, nil
}

// WatchSetLidoNFT is a free log subscription operation binding the contract event 0x3879f4996438c287cec42ea09f698215be51d075ec446a9f5bc83c98ccc19101.
//
// Solidity: event SetLidoNFT(address oldLidoNFT, address newLidoNFT)
func (_LidoMatic *LidoMaticFilterer) WatchSetLidoNFT(opts *bind.WatchOpts, sink chan<- *LidoMaticSetLidoNFT) (event.Subscription, error) {

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetLidoNFT")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetLidoNFT)
				if err := _LidoMatic.contract.UnpackLog(event, "SetLidoNFT", log); err != nil {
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

// ParseSetLidoNFT is a log parse operation binding the contract event 0x3879f4996438c287cec42ea09f698215be51d075ec446a9f5bc83c98ccc19101.
//
// Solidity: event SetLidoNFT(address oldLidoNFT, address newLidoNFT)
func (_LidoMatic *LidoMaticFilterer) ParseSetLidoNFT(log types.Log) (*LidoMaticSetLidoNFT, error) {
	event := new(LidoMaticSetLidoNFT)
	if err := _LidoMatic.contract.UnpackLog(event, "SetLidoNFT", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetNodeOperatorRegistryAddressIterator is returned from FilterSetNodeOperatorRegistryAddress and is used to iterate over the raw logs and unpacked data for SetNodeOperatorRegistryAddress events raised by the LidoMatic contract.
type LidoMaticSetNodeOperatorRegistryAddressIterator struct {
	Event *LidoMaticSetNodeOperatorRegistryAddress // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetNodeOperatorRegistryAddressIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetNodeOperatorRegistryAddress)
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
		it.Event = new(LidoMaticSetNodeOperatorRegistryAddress)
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
func (it *LidoMaticSetNodeOperatorRegistryAddressIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetNodeOperatorRegistryAddressIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetNodeOperatorRegistryAddress represents a SetNodeOperatorRegistryAddress event raised by the LidoMatic contract.
type LidoMaticSetNodeOperatorRegistryAddress struct {
	NewNodeOperatorRegistryAddress common.Address
	Raw                            types.Log // Blockchain specific contextual infos
}

// FilterSetNodeOperatorRegistryAddress is a free log retrieval operation binding the contract event 0xb8e1a40638c48c0ebe9679e0b5b032f2066cf44139d775cc09c945b5df070c4e.
//
// Solidity: event SetNodeOperatorRegistryAddress(address indexed _newNodeOperatorRegistryAddress)
func (_LidoMatic *LidoMaticFilterer) FilterSetNodeOperatorRegistryAddress(opts *bind.FilterOpts, _newNodeOperatorRegistryAddress []common.Address) (*LidoMaticSetNodeOperatorRegistryAddressIterator, error) {

	var _newNodeOperatorRegistryAddressRule []interface{}
	for _, _newNodeOperatorRegistryAddressItem := range _newNodeOperatorRegistryAddress {
		_newNodeOperatorRegistryAddressRule = append(_newNodeOperatorRegistryAddressRule, _newNodeOperatorRegistryAddressItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetNodeOperatorRegistryAddress", _newNodeOperatorRegistryAddressRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetNodeOperatorRegistryAddressIterator{contract: _LidoMatic.contract, event: "SetNodeOperatorRegistryAddress", logs: logs, sub: sub}, nil
}

// WatchSetNodeOperatorRegistryAddress is a free log subscription operation binding the contract event 0xb8e1a40638c48c0ebe9679e0b5b032f2066cf44139d775cc09c945b5df070c4e.
//
// Solidity: event SetNodeOperatorRegistryAddress(address indexed _newNodeOperatorRegistryAddress)
func (_LidoMatic *LidoMaticFilterer) WatchSetNodeOperatorRegistryAddress(opts *bind.WatchOpts, sink chan<- *LidoMaticSetNodeOperatorRegistryAddress, _newNodeOperatorRegistryAddress []common.Address) (event.Subscription, error) {

	var _newNodeOperatorRegistryAddressRule []interface{}
	for _, _newNodeOperatorRegistryAddressItem := range _newNodeOperatorRegistryAddress {
		_newNodeOperatorRegistryAddressRule = append(_newNodeOperatorRegistryAddressRule, _newNodeOperatorRegistryAddressItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetNodeOperatorRegistryAddress", _newNodeOperatorRegistryAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetNodeOperatorRegistryAddress)
				if err := _LidoMatic.contract.UnpackLog(event, "SetNodeOperatorRegistryAddress", log); err != nil {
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

// ParseSetNodeOperatorRegistryAddress is a log parse operation binding the contract event 0xb8e1a40638c48c0ebe9679e0b5b032f2066cf44139d775cc09c945b5df070c4e.
//
// Solidity: event SetNodeOperatorRegistryAddress(address indexed _newNodeOperatorRegistryAddress)
func (_LidoMatic *LidoMaticFilterer) ParseSetNodeOperatorRegistryAddress(log types.Log) (*LidoMaticSetNodeOperatorRegistryAddress, error) {
	event := new(LidoMaticSetNodeOperatorRegistryAddress)
	if err := _LidoMatic.contract.UnpackLog(event, "SetNodeOperatorRegistryAddress", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetProtocolFeeIterator is returned from FilterSetProtocolFee and is used to iterate over the raw logs and unpacked data for SetProtocolFee events raised by the LidoMatic contract.
type LidoMaticSetProtocolFeeIterator struct {
	Event *LidoMaticSetProtocolFee // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetProtocolFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetProtocolFee)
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
		it.Event = new(LidoMaticSetProtocolFee)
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
func (it *LidoMaticSetProtocolFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetProtocolFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetProtocolFee represents a SetProtocolFee event raised by the LidoMatic contract.
type LidoMaticSetProtocolFee struct {
	OldProtocolFee uint8
	NewProtocolFee uint8
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSetProtocolFee is a free log retrieval operation binding the contract event 0x6b1719571aee7af62357ac4d4c98cc35155a52a5fcf0c09198874443c0fe430d.
//
// Solidity: event SetProtocolFee(uint8 oldProtocolFee, uint8 newProtocolFee)
func (_LidoMatic *LidoMaticFilterer) FilterSetProtocolFee(opts *bind.FilterOpts) (*LidoMaticSetProtocolFeeIterator, error) {

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetProtocolFee")
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetProtocolFeeIterator{contract: _LidoMatic.contract, event: "SetProtocolFee", logs: logs, sub: sub}, nil
}

// WatchSetProtocolFee is a free log subscription operation binding the contract event 0x6b1719571aee7af62357ac4d4c98cc35155a52a5fcf0c09198874443c0fe430d.
//
// Solidity: event SetProtocolFee(uint8 oldProtocolFee, uint8 newProtocolFee)
func (_LidoMatic *LidoMaticFilterer) WatchSetProtocolFee(opts *bind.WatchOpts, sink chan<- *LidoMaticSetProtocolFee) (event.Subscription, error) {

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetProtocolFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetProtocolFee)
				if err := _LidoMatic.contract.UnpackLog(event, "SetProtocolFee", log); err != nil {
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

// ParseSetProtocolFee is a log parse operation binding the contract event 0x6b1719571aee7af62357ac4d4c98cc35155a52a5fcf0c09198874443c0fe430d.
//
// Solidity: event SetProtocolFee(uint8 oldProtocolFee, uint8 newProtocolFee)
func (_LidoMatic *LidoMaticFilterer) ParseSetProtocolFee(log types.Log) (*LidoMaticSetProtocolFee, error) {
	event := new(LidoMaticSetProtocolFee)
	if err := _LidoMatic.contract.UnpackLog(event, "SetProtocolFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSetRewardDistributionLowerBoundIterator is returned from FilterSetRewardDistributionLowerBound and is used to iterate over the raw logs and unpacked data for SetRewardDistributionLowerBound events raised by the LidoMatic contract.
type LidoMaticSetRewardDistributionLowerBoundIterator struct {
	Event *LidoMaticSetRewardDistributionLowerBound // Event containing the contract specifics and raw log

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
func (it *LidoMaticSetRewardDistributionLowerBoundIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSetRewardDistributionLowerBound)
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
		it.Event = new(LidoMaticSetRewardDistributionLowerBound)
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
func (it *LidoMaticSetRewardDistributionLowerBoundIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSetRewardDistributionLowerBoundIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSetRewardDistributionLowerBound represents a SetRewardDistributionLowerBound event raised by the LidoMatic contract.
type LidoMaticSetRewardDistributionLowerBound struct {
	OldRewardDistributionLowerBound *big.Int
	NewRewardDistributionLowerBound *big.Int
	Raw                             types.Log // Blockchain specific contextual infos
}

// FilterSetRewardDistributionLowerBound is a free log retrieval operation binding the contract event 0xbf99ce7c5a72f4c7135bb72a36193d147a37a54bfcf63ec29505b5e6d5e2921d.
//
// Solidity: event SetRewardDistributionLowerBound(uint256 oldRewardDistributionLowerBound, uint256 newRewardDistributionLowerBound)
func (_LidoMatic *LidoMaticFilterer) FilterSetRewardDistributionLowerBound(opts *bind.FilterOpts) (*LidoMaticSetRewardDistributionLowerBoundIterator, error) {

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SetRewardDistributionLowerBound")
	if err != nil {
		return nil, err
	}
	return &LidoMaticSetRewardDistributionLowerBoundIterator{contract: _LidoMatic.contract, event: "SetRewardDistributionLowerBound", logs: logs, sub: sub}, nil
}

// WatchSetRewardDistributionLowerBound is a free log subscription operation binding the contract event 0xbf99ce7c5a72f4c7135bb72a36193d147a37a54bfcf63ec29505b5e6d5e2921d.
//
// Solidity: event SetRewardDistributionLowerBound(uint256 oldRewardDistributionLowerBound, uint256 newRewardDistributionLowerBound)
func (_LidoMatic *LidoMaticFilterer) WatchSetRewardDistributionLowerBound(opts *bind.WatchOpts, sink chan<- *LidoMaticSetRewardDistributionLowerBound) (event.Subscription, error) {

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SetRewardDistributionLowerBound")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSetRewardDistributionLowerBound)
				if err := _LidoMatic.contract.UnpackLog(event, "SetRewardDistributionLowerBound", log); err != nil {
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

// ParseSetRewardDistributionLowerBound is a log parse operation binding the contract event 0xbf99ce7c5a72f4c7135bb72a36193d147a37a54bfcf63ec29505b5e6d5e2921d.
//
// Solidity: event SetRewardDistributionLowerBound(uint256 oldRewardDistributionLowerBound, uint256 newRewardDistributionLowerBound)
func (_LidoMatic *LidoMaticFilterer) ParseSetRewardDistributionLowerBound(log types.Log) (*LidoMaticSetRewardDistributionLowerBound, error) {
	event := new(LidoMaticSetRewardDistributionLowerBound)
	if err := _LidoMatic.contract.UnpackLog(event, "SetRewardDistributionLowerBound", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticSubmitEventIterator is returned from FilterSubmitEvent and is used to iterate over the raw logs and unpacked data for SubmitEvent events raised by the LidoMatic contract.
type LidoMaticSubmitEventIterator struct {
	Event *LidoMaticSubmitEvent // Event containing the contract specifics and raw log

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
func (it *LidoMaticSubmitEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticSubmitEvent)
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
		it.Event = new(LidoMaticSubmitEvent)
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
func (it *LidoMaticSubmitEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticSubmitEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticSubmitEvent represents a SubmitEvent event raised by the LidoMatic contract.
type LidoMaticSubmitEvent struct {
	From     common.Address
	Amount   *big.Int
	Referral common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSubmitEvent is a free log retrieval operation binding the contract event 0x98d2bc018caf34c71a8f920d9d93d4ed62e9789506b74087b48570c17b28ed99.
//
// Solidity: event SubmitEvent(address indexed _from, uint256 _amount, address indexed _referral)
func (_LidoMatic *LidoMaticFilterer) FilterSubmitEvent(opts *bind.FilterOpts, _from []common.Address, _referral []common.Address) (*LidoMaticSubmitEventIterator, error) {

	var _fromRule []interface{}
	for _, _fromItem := range _from {
		_fromRule = append(_fromRule, _fromItem)
	}

	var _referralRule []interface{}
	for _, _referralItem := range _referral {
		_referralRule = append(_referralRule, _referralItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "SubmitEvent", _fromRule, _referralRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticSubmitEventIterator{contract: _LidoMatic.contract, event: "SubmitEvent", logs: logs, sub: sub}, nil
}

// WatchSubmitEvent is a free log subscription operation binding the contract event 0x98d2bc018caf34c71a8f920d9d93d4ed62e9789506b74087b48570c17b28ed99.
//
// Solidity: event SubmitEvent(address indexed _from, uint256 _amount, address indexed _referral)
func (_LidoMatic *LidoMaticFilterer) WatchSubmitEvent(opts *bind.WatchOpts, sink chan<- *LidoMaticSubmitEvent, _from []common.Address, _referral []common.Address) (event.Subscription, error) {

	var _fromRule []interface{}
	for _, _fromItem := range _from {
		_fromRule = append(_fromRule, _fromItem)
	}

	var _referralRule []interface{}
	for _, _referralItem := range _referral {
		_referralRule = append(_referralRule, _referralItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "SubmitEvent", _fromRule, _referralRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticSubmitEvent)
				if err := _LidoMatic.contract.UnpackLog(event, "SubmitEvent", log); err != nil {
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

// ParseSubmitEvent is a log parse operation binding the contract event 0x98d2bc018caf34c71a8f920d9d93d4ed62e9789506b74087b48570c17b28ed99.
//
// Solidity: event SubmitEvent(address indexed _from, uint256 _amount, address indexed _referral)
func (_LidoMatic *LidoMaticFilterer) ParseSubmitEvent(log types.Log) (*LidoMaticSubmitEvent, error) {
	event := new(LidoMaticSubmitEvent)
	if err := _LidoMatic.contract.UnpackLog(event, "SubmitEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the LidoMatic contract.
type LidoMaticTransferIterator struct {
	Event *LidoMaticTransfer // Event containing the contract specifics and raw log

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
func (it *LidoMaticTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticTransfer)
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
		it.Event = new(LidoMaticTransfer)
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
func (it *LidoMaticTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticTransfer represents a Transfer event raised by the LidoMatic contract.
type LidoMaticTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_LidoMatic *LidoMaticFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*LidoMaticTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticTransferIterator{contract: _LidoMatic.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_LidoMatic *LidoMaticFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *LidoMaticTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticTransfer)
				if err := _LidoMatic.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_LidoMatic *LidoMaticFilterer) ParseTransfer(log types.Log) (*LidoMaticTransfer, error) {
	event := new(LidoMaticTransfer)
	if err := _LidoMatic.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the LidoMatic contract.
type LidoMaticUnpausedIterator struct {
	Event *LidoMaticUnpaused // Event containing the contract specifics and raw log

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
func (it *LidoMaticUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticUnpaused)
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
		it.Event = new(LidoMaticUnpaused)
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
func (it *LidoMaticUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticUnpaused represents a Unpaused event raised by the LidoMatic contract.
type LidoMaticUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_LidoMatic *LidoMaticFilterer) FilterUnpaused(opts *bind.FilterOpts) (*LidoMaticUnpausedIterator, error) {

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &LidoMaticUnpausedIterator{contract: _LidoMatic.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_LidoMatic *LidoMaticFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *LidoMaticUnpaused) (event.Subscription, error) {

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticUnpaused)
				if err := _LidoMatic.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_LidoMatic *LidoMaticFilterer) ParseUnpaused(log types.Log) (*LidoMaticUnpaused, error) {
	event := new(LidoMaticUnpaused)
	if err := _LidoMatic.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticVersionIterator is returned from FilterVersion and is used to iterate over the raw logs and unpacked data for Version events raised by the LidoMatic contract.
type LidoMaticVersionIterator struct {
	Event *LidoMaticVersion // Event containing the contract specifics and raw log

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
func (it *LidoMaticVersionIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticVersion)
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
		it.Event = new(LidoMaticVersion)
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
func (it *LidoMaticVersionIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticVersionIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticVersion represents a Version event raised by the LidoMatic contract.
type LidoMaticVersion struct {
	OldVersion string
	NewVersion common.Hash
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterVersion is a free log retrieval operation binding the contract event 0xa22d531a51c0ad90c971d36d779910f19a3b85d5e5005072f84700bd68b6f0c5.
//
// Solidity: event Version(string oldVersion, string indexed newVersion)
func (_LidoMatic *LidoMaticFilterer) FilterVersion(opts *bind.FilterOpts, newVersion []string) (*LidoMaticVersionIterator, error) {

	var newVersionRule []interface{}
	for _, newVersionItem := range newVersion {
		newVersionRule = append(newVersionRule, newVersionItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "Version", newVersionRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticVersionIterator{contract: _LidoMatic.contract, event: "Version", logs: logs, sub: sub}, nil
}

// WatchVersion is a free log subscription operation binding the contract event 0xa22d531a51c0ad90c971d36d779910f19a3b85d5e5005072f84700bd68b6f0c5.
//
// Solidity: event Version(string oldVersion, string indexed newVersion)
func (_LidoMatic *LidoMaticFilterer) WatchVersion(opts *bind.WatchOpts, sink chan<- *LidoMaticVersion, newVersion []string) (event.Subscription, error) {

	var newVersionRule []interface{}
	for _, newVersionItem := range newVersion {
		newVersionRule = append(newVersionRule, newVersionItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "Version", newVersionRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticVersion)
				if err := _LidoMatic.contract.UnpackLog(event, "Version", log); err != nil {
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

// ParseVersion is a log parse operation binding the contract event 0xa22d531a51c0ad90c971d36d779910f19a3b85d5e5005072f84700bd68b6f0c5.
//
// Solidity: event Version(string oldVersion, string indexed newVersion)
func (_LidoMatic *LidoMaticFilterer) ParseVersion(log types.Log) (*LidoMaticVersion, error) {
	event := new(LidoMaticVersion)
	if err := _LidoMatic.contract.UnpackLog(event, "Version", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LidoMaticWithdrawTotalDelegatedEventIterator is returned from FilterWithdrawTotalDelegatedEvent and is used to iterate over the raw logs and unpacked data for WithdrawTotalDelegatedEvent events raised by the LidoMatic contract.
type LidoMaticWithdrawTotalDelegatedEventIterator struct {
	Event *LidoMaticWithdrawTotalDelegatedEvent // Event containing the contract specifics and raw log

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
func (it *LidoMaticWithdrawTotalDelegatedEventIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(LidoMaticWithdrawTotalDelegatedEvent)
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
		it.Event = new(LidoMaticWithdrawTotalDelegatedEvent)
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
func (it *LidoMaticWithdrawTotalDelegatedEventIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *LidoMaticWithdrawTotalDelegatedEventIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// LidoMaticWithdrawTotalDelegatedEvent represents a WithdrawTotalDelegatedEvent event raised by the LidoMatic contract.
type LidoMaticWithdrawTotalDelegatedEvent struct {
	From   common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterWithdrawTotalDelegatedEvent is a free log retrieval operation binding the contract event 0x65fcdf1cdc99352d178d6d953d52e01307cde7a592027b09c9e1d9ac8eb09ab7.
//
// Solidity: event WithdrawTotalDelegatedEvent(address indexed _from, uint256 indexed _amount)
func (_LidoMatic *LidoMaticFilterer) FilterWithdrawTotalDelegatedEvent(opts *bind.FilterOpts, _from []common.Address, _amount []*big.Int) (*LidoMaticWithdrawTotalDelegatedEventIterator, error) {

	var _fromRule []interface{}
	for _, _fromItem := range _from {
		_fromRule = append(_fromRule, _fromItem)
	}
	var _amountRule []interface{}
	for _, _amountItem := range _amount {
		_amountRule = append(_amountRule, _amountItem)
	}

	logs, sub, err := _LidoMatic.contract.FilterLogs(opts, "WithdrawTotalDelegatedEvent", _fromRule, _amountRule)
	if err != nil {
		return nil, err
	}
	return &LidoMaticWithdrawTotalDelegatedEventIterator{contract: _LidoMatic.contract, event: "WithdrawTotalDelegatedEvent", logs: logs, sub: sub}, nil
}

// WatchWithdrawTotalDelegatedEvent is a free log subscription operation binding the contract event 0x65fcdf1cdc99352d178d6d953d52e01307cde7a592027b09c9e1d9ac8eb09ab7.
//
// Solidity: event WithdrawTotalDelegatedEvent(address indexed _from, uint256 indexed _amount)
func (_LidoMatic *LidoMaticFilterer) WatchWithdrawTotalDelegatedEvent(opts *bind.WatchOpts, sink chan<- *LidoMaticWithdrawTotalDelegatedEvent, _from []common.Address, _amount []*big.Int) (event.Subscription, error) {

	var _fromRule []interface{}
	for _, _fromItem := range _from {
		_fromRule = append(_fromRule, _fromItem)
	}
	var _amountRule []interface{}
	for _, _amountItem := range _amount {
		_amountRule = append(_amountRule, _amountItem)
	}

	logs, sub, err := _LidoMatic.contract.WatchLogs(opts, "WithdrawTotalDelegatedEvent", _fromRule, _amountRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(LidoMaticWithdrawTotalDelegatedEvent)
				if err := _LidoMatic.contract.UnpackLog(event, "WithdrawTotalDelegatedEvent", log); err != nil {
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

// ParseWithdrawTotalDelegatedEvent is a log parse operation binding the contract event 0x65fcdf1cdc99352d178d6d953d52e01307cde7a592027b09c9e1d9ac8eb09ab7.
//
// Solidity: event WithdrawTotalDelegatedEvent(address indexed _from, uint256 indexed _amount)
func (_LidoMatic *LidoMaticFilterer) ParseWithdrawTotalDelegatedEvent(log types.Log) (*LidoMaticWithdrawTotalDelegatedEvent, error) {
	event := new(LidoMaticWithdrawTotalDelegatedEvent)
	if err := _LidoMatic.contract.UnpackLog(event, "WithdrawTotalDelegatedEvent", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
