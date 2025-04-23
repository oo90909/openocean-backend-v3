// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package aave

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

// IERC4626StataTokenSignatureParams is an auto generated low-level Go binding around an user-defined struct.
type IERC4626StataTokenSignatureParams struct {
	V uint8
	R [32]byte
	S [32]byte
}

// AaveStataV2MetaData contains all meta data concerning the AaveStataV2 contract.
var AaveStataV2MetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"getStataTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"stataToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"underlying\",\"type\":\"address\"}],\"name\":\"StataTokenCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"contractIPool\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIRewardsController\",\"name\":\"rewardsController\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"ERC2612ExpiredSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC2612InvalidSigner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"ERC4626ExceededMaxDeposit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"ERC4626ExceededMaxMint\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"ERC4626ExceededMaxRedeem\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"ERC4626ExceededMaxWithdraw\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EthTransferFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"currentNonce\",\"type\":\"uint256\"}],\"name\":\"InvalidAccountNonce\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"claimer\",\"type\":\"address\"}],\"name\":\"InvalidClaimer\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MathOverflowedMulDiv\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"OnlyPauseGuardian\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyRescueGuardian\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolAddressMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"RewardNotInitialized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StaticATokenInvalidZeroShares\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroIncentivesControllerIsForbidden\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"ERC20Rescued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"NativeTokensRescued\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"startIndex\",\"type\":\"uint256\"}],\"name\":\"RewardTokenRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"INCENTIVES_CONTROLLER\",\"outputs\":[{\"internalType\":\"contractIRewardsController\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"POOL\",\"outputs\":[{\"internalType\":\"contractIPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"POOL_ADDRESSES_PROVIDER\",\"outputs\":[{\"internalType\":\"contractIPoolAddressesProvider\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"RAY\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"aToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"asset\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"actor\",\"type\":\"address\"}],\"name\":\"canPause\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"rewards\",\"type\":\"address[]\"}],\"name\":\"claimRewards\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"onBehalfOf\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"rewards\",\"type\":\"address[]\"}],\"name\":\"claimRewardsOnBehalf\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"rewards\",\"type\":\"address[]\"}],\"name\":\"claimRewardsToSelf\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"collectAndUpdateRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"convertToAssets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"convertToShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"depositATokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"internalType\":\"structIERC4626StataToken.SignatureParams\",\"name\":\"sig\",\"type\":\"tuple\"},{\"internalType\":\"bool\",\"name\":\"depositToAave\",\"type\":\"bool\"}],\"name\":\"depositWithPermit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"emergencyEtherTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"erc20Token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"emergencyTokenTransfer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"getClaimableRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"getCurrentRewardsIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReferenceAsset\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"getTotalClaimableRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"getUnclaimedRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"aToken\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"staticATokenName\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"staticATokenSymbol\",\"type\":\"string\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"reward\",\"type\":\"address\"}],\"name\":\"isRegisteredRewardToken\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestAnswer\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"maxDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"maxMint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"maxRedeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"maxRescue\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"maxWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"previewDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"previewMint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"previewRedeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"previewWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"redeemATokens\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"refreshRewardTokens\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rewardTokens\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalAssets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"whoCanRescue\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// AaveStataV2ABI is the input ABI used to generate the binding from.
// Deprecated: Use AaveStataV2MetaData.ABI instead.
var AaveStataV2ABI = AaveStataV2MetaData.ABI

// AaveStataV2 is an auto generated Go binding around an Ethereum contract.
type AaveStataV2 struct {
	AaveStataV2Caller     // Read-only binding to the contract
	AaveStataV2Transactor // Write-only binding to the contract
	AaveStataV2Filterer   // Log filterer for contract events
}

// AaveStataV2Caller is an auto generated read-only Go binding around an Ethereum contract.
type AaveStataV2Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AaveStataV2Transactor is an auto generated write-only Go binding around an Ethereum contract.
type AaveStataV2Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AaveStataV2Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AaveStataV2Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AaveStataV2Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AaveStataV2Session struct {
	Contract     *AaveStataV2      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AaveStataV2CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AaveStataV2CallerSession struct {
	Contract *AaveStataV2Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// AaveStataV2TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AaveStataV2TransactorSession struct {
	Contract     *AaveStataV2Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// AaveStataV2Raw is an auto generated low-level Go binding around an Ethereum contract.
type AaveStataV2Raw struct {
	Contract *AaveStataV2 // Generic contract binding to access the raw methods on
}

// AaveStataV2CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AaveStataV2CallerRaw struct {
	Contract *AaveStataV2Caller // Generic read-only contract binding to access the raw methods on
}

// AaveStataV2TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AaveStataV2TransactorRaw struct {
	Contract *AaveStataV2Transactor // Generic write-only contract binding to access the raw methods on
}

// NewAaveStataV2 creates a new instance of AaveStataV2, bound to a specific deployed contract.
func NewAaveStataV2(address common.Address, backend bind.ContractBackend) (*AaveStataV2, error) {
	contract, err := bindAaveStataV2(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2{AaveStataV2Caller: AaveStataV2Caller{contract: contract}, AaveStataV2Transactor: AaveStataV2Transactor{contract: contract}, AaveStataV2Filterer: AaveStataV2Filterer{contract: contract}}, nil
}

// NewAaveStataV2Caller creates a new read-only instance of AaveStataV2, bound to a specific deployed contract.
func NewAaveStataV2Caller(address common.Address, caller bind.ContractCaller) (*AaveStataV2Caller, error) {
	contract, err := bindAaveStataV2(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2Caller{contract: contract}, nil
}

// NewAaveStataV2Transactor creates a new write-only instance of AaveStataV2, bound to a specific deployed contract.
func NewAaveStataV2Transactor(address common.Address, transactor bind.ContractTransactor) (*AaveStataV2Transactor, error) {
	contract, err := bindAaveStataV2(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2Transactor{contract: contract}, nil
}

// NewAaveStataV2Filterer creates a new log filterer instance of AaveStataV2, bound to a specific deployed contract.
func NewAaveStataV2Filterer(address common.Address, filterer bind.ContractFilterer) (*AaveStataV2Filterer, error) {
	contract, err := bindAaveStataV2(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2Filterer{contract: contract}, nil
}

// bindAaveStataV2 binds a generic wrapper to an already deployed contract.
func bindAaveStataV2(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AaveStataV2MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AaveStataV2 *AaveStataV2Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AaveStataV2.Contract.AaveStataV2Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AaveStataV2 *AaveStataV2Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AaveStataV2.Contract.AaveStataV2Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AaveStataV2 *AaveStataV2Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AaveStataV2.Contract.AaveStataV2Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AaveStataV2 *AaveStataV2CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AaveStataV2.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AaveStataV2 *AaveStataV2TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AaveStataV2.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AaveStataV2 *AaveStataV2TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AaveStataV2.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_AaveStataV2 *AaveStataV2Caller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_AaveStataV2 *AaveStataV2Session) DOMAINSEPARATOR() ([32]byte, error) {
	return _AaveStataV2.Contract.DOMAINSEPARATOR(&_AaveStataV2.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_AaveStataV2 *AaveStataV2CallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _AaveStataV2.Contract.DOMAINSEPARATOR(&_AaveStataV2.CallOpts)
}

// INCENTIVESCONTROLLER is a free data retrieval call binding the contract method 0x10d0ab22.
//
// Solidity: function INCENTIVES_CONTROLLER() view returns(address)
func (_AaveStataV2 *AaveStataV2Caller) INCENTIVESCONTROLLER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "INCENTIVES_CONTROLLER")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// INCENTIVESCONTROLLER is a free data retrieval call binding the contract method 0x10d0ab22.
//
// Solidity: function INCENTIVES_CONTROLLER() view returns(address)
func (_AaveStataV2 *AaveStataV2Session) INCENTIVESCONTROLLER() (common.Address, error) {
	return _AaveStataV2.Contract.INCENTIVESCONTROLLER(&_AaveStataV2.CallOpts)
}

// INCENTIVESCONTROLLER is a free data retrieval call binding the contract method 0x10d0ab22.
//
// Solidity: function INCENTIVES_CONTROLLER() view returns(address)
func (_AaveStataV2 *AaveStataV2CallerSession) INCENTIVESCONTROLLER() (common.Address, error) {
	return _AaveStataV2.Contract.INCENTIVESCONTROLLER(&_AaveStataV2.CallOpts)
}

// POOL is a free data retrieval call binding the contract method 0x7535d246.
//
// Solidity: function POOL() view returns(address)
func (_AaveStataV2 *AaveStataV2Caller) POOL(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "POOL")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// POOL is a free data retrieval call binding the contract method 0x7535d246.
//
// Solidity: function POOL() view returns(address)
func (_AaveStataV2 *AaveStataV2Session) POOL() (common.Address, error) {
	return _AaveStataV2.Contract.POOL(&_AaveStataV2.CallOpts)
}

// POOL is a free data retrieval call binding the contract method 0x7535d246.
//
// Solidity: function POOL() view returns(address)
func (_AaveStataV2 *AaveStataV2CallerSession) POOL() (common.Address, error) {
	return _AaveStataV2.Contract.POOL(&_AaveStataV2.CallOpts)
}

// POOLADDRESSESPROVIDER is a free data retrieval call binding the contract method 0x311cd5a4.
//
// Solidity: function POOL_ADDRESSES_PROVIDER() view returns(address)
func (_AaveStataV2 *AaveStataV2Caller) POOLADDRESSESPROVIDER(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "POOL_ADDRESSES_PROVIDER")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// POOLADDRESSESPROVIDER is a free data retrieval call binding the contract method 0x311cd5a4.
//
// Solidity: function POOL_ADDRESSES_PROVIDER() view returns(address)
func (_AaveStataV2 *AaveStataV2Session) POOLADDRESSESPROVIDER() (common.Address, error) {
	return _AaveStataV2.Contract.POOLADDRESSESPROVIDER(&_AaveStataV2.CallOpts)
}

// POOLADDRESSESPROVIDER is a free data retrieval call binding the contract method 0x311cd5a4.
//
// Solidity: function POOL_ADDRESSES_PROVIDER() view returns(address)
func (_AaveStataV2 *AaveStataV2CallerSession) POOLADDRESSESPROVIDER() (common.Address, error) {
	return _AaveStataV2.Contract.POOLADDRESSESPROVIDER(&_AaveStataV2.CallOpts)
}

// RAY is a free data retrieval call binding the contract method 0x552033c4.
//
// Solidity: function RAY() view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) RAY(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "RAY")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RAY is a free data retrieval call binding the contract method 0x552033c4.
//
// Solidity: function RAY() view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) RAY() (*big.Int, error) {
	return _AaveStataV2.Contract.RAY(&_AaveStataV2.CallOpts)
}

// RAY is a free data retrieval call binding the contract method 0x552033c4.
//
// Solidity: function RAY() view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) RAY() (*big.Int, error) {
	return _AaveStataV2.Contract.RAY(&_AaveStataV2.CallOpts)
}

// AToken is a free data retrieval call binding the contract method 0xa0c1f15e.
//
// Solidity: function aToken() view returns(address)
func (_AaveStataV2 *AaveStataV2Caller) AToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "aToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AToken is a free data retrieval call binding the contract method 0xa0c1f15e.
//
// Solidity: function aToken() view returns(address)
func (_AaveStataV2 *AaveStataV2Session) AToken() (common.Address, error) {
	return _AaveStataV2.Contract.AToken(&_AaveStataV2.CallOpts)
}

// AToken is a free data retrieval call binding the contract method 0xa0c1f15e.
//
// Solidity: function aToken() view returns(address)
func (_AaveStataV2 *AaveStataV2CallerSession) AToken() (common.Address, error) {
	return _AaveStataV2.Contract.AToken(&_AaveStataV2.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.Allowance(&_AaveStataV2.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.Allowance(&_AaveStataV2.CallOpts, owner, spender)
}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_AaveStataV2 *AaveStataV2Caller) Asset(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "asset")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_AaveStataV2 *AaveStataV2Session) Asset() (common.Address, error) {
	return _AaveStataV2.Contract.Asset(&_AaveStataV2.CallOpts)
}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_AaveStataV2 *AaveStataV2CallerSession) Asset() (common.Address, error) {
	return _AaveStataV2.Contract.Asset(&_AaveStataV2.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) BalanceOf(account common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.BalanceOf(&_AaveStataV2.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.BalanceOf(&_AaveStataV2.CallOpts, account)
}

// CanPause is a free data retrieval call binding the contract method 0x75b24ebe.
//
// Solidity: function canPause(address actor) view returns(bool)
func (_AaveStataV2 *AaveStataV2Caller) CanPause(opts *bind.CallOpts, actor common.Address) (bool, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "canPause", actor)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// CanPause is a free data retrieval call binding the contract method 0x75b24ebe.
//
// Solidity: function canPause(address actor) view returns(bool)
func (_AaveStataV2 *AaveStataV2Session) CanPause(actor common.Address) (bool, error) {
	return _AaveStataV2.Contract.CanPause(&_AaveStataV2.CallOpts, actor)
}

// CanPause is a free data retrieval call binding the contract method 0x75b24ebe.
//
// Solidity: function canPause(address actor) view returns(bool)
func (_AaveStataV2 *AaveStataV2CallerSession) CanPause(actor common.Address) (bool, error) {
	return _AaveStataV2.Contract.CanPause(&_AaveStataV2.CallOpts, actor)
}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) ConvertToAssets(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "convertToAssets", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) ConvertToAssets(shares *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.ConvertToAssets(&_AaveStataV2.CallOpts, shares)
}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) ConvertToAssets(shares *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.ConvertToAssets(&_AaveStataV2.CallOpts, shares)
}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) ConvertToShares(opts *bind.CallOpts, assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "convertToShares", assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) ConvertToShares(assets *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.ConvertToShares(&_AaveStataV2.CallOpts, assets)
}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) ConvertToShares(assets *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.ConvertToShares(&_AaveStataV2.CallOpts, assets)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AaveStataV2 *AaveStataV2Caller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AaveStataV2 *AaveStataV2Session) Decimals() (uint8, error) {
	return _AaveStataV2.Contract.Decimals(&_AaveStataV2.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AaveStataV2 *AaveStataV2CallerSession) Decimals() (uint8, error) {
	return _AaveStataV2.Contract.Decimals(&_AaveStataV2.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_AaveStataV2 *AaveStataV2Caller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "eip712Domain")

	outstruct := new(struct {
		Fields            [1]byte
		Name              string
		Version           string
		ChainId           *big.Int
		VerifyingContract common.Address
		Salt              [32]byte
		Extensions        []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Fields = *abi.ConvertType(out[0], new([1]byte)).(*[1]byte)
	outstruct.Name = *abi.ConvertType(out[1], new(string)).(*string)
	outstruct.Version = *abi.ConvertType(out[2], new(string)).(*string)
	outstruct.ChainId = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.VerifyingContract = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	outstruct.Salt = *abi.ConvertType(out[5], new([32]byte)).(*[32]byte)
	outstruct.Extensions = *abi.ConvertType(out[6], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_AaveStataV2 *AaveStataV2Session) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _AaveStataV2.Contract.Eip712Domain(&_AaveStataV2.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_AaveStataV2 *AaveStataV2CallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _AaveStataV2.Contract.Eip712Domain(&_AaveStataV2.CallOpts)
}

// GetClaimableRewards is a free data retrieval call binding the contract method 0xf56f4f0f.
//
// Solidity: function getClaimableRewards(address user, address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) GetClaimableRewards(opts *bind.CallOpts, user common.Address, reward common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "getClaimableRewards", user, reward)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetClaimableRewards is a free data retrieval call binding the contract method 0xf56f4f0f.
//
// Solidity: function getClaimableRewards(address user, address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) GetClaimableRewards(user common.Address, reward common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.GetClaimableRewards(&_AaveStataV2.CallOpts, user, reward)
}

// GetClaimableRewards is a free data retrieval call binding the contract method 0xf56f4f0f.
//
// Solidity: function getClaimableRewards(address user, address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) GetClaimableRewards(user common.Address, reward common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.GetClaimableRewards(&_AaveStataV2.CallOpts, user, reward)
}

// GetCurrentRewardsIndex is a free data retrieval call binding the contract method 0xde9cee98.
//
// Solidity: function getCurrentRewardsIndex(address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) GetCurrentRewardsIndex(opts *bind.CallOpts, reward common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "getCurrentRewardsIndex", reward)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetCurrentRewardsIndex is a free data retrieval call binding the contract method 0xde9cee98.
//
// Solidity: function getCurrentRewardsIndex(address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) GetCurrentRewardsIndex(reward common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.GetCurrentRewardsIndex(&_AaveStataV2.CallOpts, reward)
}

// GetCurrentRewardsIndex is a free data retrieval call binding the contract method 0xde9cee98.
//
// Solidity: function getCurrentRewardsIndex(address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) GetCurrentRewardsIndex(reward common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.GetCurrentRewardsIndex(&_AaveStataV2.CallOpts, reward)
}

// GetReferenceAsset is a free data retrieval call binding the contract method 0x68b836a7.
//
// Solidity: function getReferenceAsset() view returns(address)
func (_AaveStataV2 *AaveStataV2Caller) GetReferenceAsset(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "getReferenceAsset")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetReferenceAsset is a free data retrieval call binding the contract method 0x68b836a7.
//
// Solidity: function getReferenceAsset() view returns(address)
func (_AaveStataV2 *AaveStataV2Session) GetReferenceAsset() (common.Address, error) {
	return _AaveStataV2.Contract.GetReferenceAsset(&_AaveStataV2.CallOpts)
}

// GetReferenceAsset is a free data retrieval call binding the contract method 0x68b836a7.
//
// Solidity: function getReferenceAsset() view returns(address)
func (_AaveStataV2 *AaveStataV2CallerSession) GetReferenceAsset() (common.Address, error) {
	return _AaveStataV2.Contract.GetReferenceAsset(&_AaveStataV2.CallOpts)
}

// GetStataTokens is a free data retrieval call binding the contract method 0x52908017.
//
// Solidity: function getStataTokens() view returns(address[])
func (_AaveStataV2 *AaveStataV2Caller) GetStataTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "getStataTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetStataTokens is a free data retrieval call binding the contract method 0x52908017.
//
// Solidity: function getStataTokens() view returns(address[])
func (_AaveStataV2 *AaveStataV2Session) GetStataTokens() ([]common.Address, error) {
	return _AaveStataV2.Contract.GetStataTokens(&_AaveStataV2.CallOpts)
}

// GetStataTokens is a free data retrieval call binding the contract method 0x52908017.
//
// Solidity: function getStataTokens() view returns(address[])
func (_AaveStataV2 *AaveStataV2CallerSession) GetStataTokens() ([]common.Address, error) {
	return _AaveStataV2.Contract.GetStataTokens(&_AaveStataV2.CallOpts)
}

// GetTotalClaimableRewards is a free data retrieval call binding the contract method 0x60d8fdd8.
//
// Solidity: function getTotalClaimableRewards(address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) GetTotalClaimableRewards(opts *bind.CallOpts, reward common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "getTotalClaimableRewards", reward)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalClaimableRewards is a free data retrieval call binding the contract method 0x60d8fdd8.
//
// Solidity: function getTotalClaimableRewards(address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) GetTotalClaimableRewards(reward common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.GetTotalClaimableRewards(&_AaveStataV2.CallOpts, reward)
}

// GetTotalClaimableRewards is a free data retrieval call binding the contract method 0x60d8fdd8.
//
// Solidity: function getTotalClaimableRewards(address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) GetTotalClaimableRewards(reward common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.GetTotalClaimableRewards(&_AaveStataV2.CallOpts, reward)
}

// GetUnclaimedRewards is a free data retrieval call binding the contract method 0x86894b29.
//
// Solidity: function getUnclaimedRewards(address user, address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) GetUnclaimedRewards(opts *bind.CallOpts, user common.Address, reward common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "getUnclaimedRewards", user, reward)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUnclaimedRewards is a free data retrieval call binding the contract method 0x86894b29.
//
// Solidity: function getUnclaimedRewards(address user, address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) GetUnclaimedRewards(user common.Address, reward common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.GetUnclaimedRewards(&_AaveStataV2.CallOpts, user, reward)
}

// GetUnclaimedRewards is a free data retrieval call binding the contract method 0x86894b29.
//
// Solidity: function getUnclaimedRewards(address user, address reward) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) GetUnclaimedRewards(user common.Address, reward common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.GetUnclaimedRewards(&_AaveStataV2.CallOpts, user, reward)
}

// IsRegisteredRewardToken is a free data retrieval call binding the contract method 0x6fe0b5a5.
//
// Solidity: function isRegisteredRewardToken(address reward) view returns(bool)
func (_AaveStataV2 *AaveStataV2Caller) IsRegisteredRewardToken(opts *bind.CallOpts, reward common.Address) (bool, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "isRegisteredRewardToken", reward)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsRegisteredRewardToken is a free data retrieval call binding the contract method 0x6fe0b5a5.
//
// Solidity: function isRegisteredRewardToken(address reward) view returns(bool)
func (_AaveStataV2 *AaveStataV2Session) IsRegisteredRewardToken(reward common.Address) (bool, error) {
	return _AaveStataV2.Contract.IsRegisteredRewardToken(&_AaveStataV2.CallOpts, reward)
}

// IsRegisteredRewardToken is a free data retrieval call binding the contract method 0x6fe0b5a5.
//
// Solidity: function isRegisteredRewardToken(address reward) view returns(bool)
func (_AaveStataV2 *AaveStataV2CallerSession) IsRegisteredRewardToken(reward common.Address) (bool, error) {
	return _AaveStataV2.Contract.IsRegisteredRewardToken(&_AaveStataV2.CallOpts, reward)
}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_AaveStataV2 *AaveStataV2Caller) LatestAnswer(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "latestAnswer")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_AaveStataV2 *AaveStataV2Session) LatestAnswer() (*big.Int, error) {
	return _AaveStataV2.Contract.LatestAnswer(&_AaveStataV2.CallOpts)
}

// LatestAnswer is a free data retrieval call binding the contract method 0x50d25bcd.
//
// Solidity: function latestAnswer() view returns(int256)
func (_AaveStataV2 *AaveStataV2CallerSession) LatestAnswer() (*big.Int, error) {
	return _AaveStataV2.Contract.LatestAnswer(&_AaveStataV2.CallOpts)
}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) MaxDeposit(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "maxDeposit", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) MaxDeposit(arg0 common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxDeposit(&_AaveStataV2.CallOpts, arg0)
}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) MaxDeposit(arg0 common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxDeposit(&_AaveStataV2.CallOpts, arg0)
}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) MaxMint(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "maxMint", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) MaxMint(arg0 common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxMint(&_AaveStataV2.CallOpts, arg0)
}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) MaxMint(arg0 common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxMint(&_AaveStataV2.CallOpts, arg0)
}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) MaxRedeem(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "maxRedeem", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) MaxRedeem(owner common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxRedeem(&_AaveStataV2.CallOpts, owner)
}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) MaxRedeem(owner common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxRedeem(&_AaveStataV2.CallOpts, owner)
}

// MaxRescue is a free data retrieval call binding the contract method 0xd7408715.
//
// Solidity: function maxRescue(address asset) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) MaxRescue(opts *bind.CallOpts, asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "maxRescue", asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxRescue is a free data retrieval call binding the contract method 0xd7408715.
//
// Solidity: function maxRescue(address asset) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) MaxRescue(asset common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxRescue(&_AaveStataV2.CallOpts, asset)
}

// MaxRescue is a free data retrieval call binding the contract method 0xd7408715.
//
// Solidity: function maxRescue(address asset) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) MaxRescue(asset common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxRescue(&_AaveStataV2.CallOpts, asset)
}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) MaxWithdraw(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "maxWithdraw", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) MaxWithdraw(owner common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxWithdraw(&_AaveStataV2.CallOpts, owner)
}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) MaxWithdraw(owner common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.MaxWithdraw(&_AaveStataV2.CallOpts, owner)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AaveStataV2 *AaveStataV2Caller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AaveStataV2 *AaveStataV2Session) Name() (string, error) {
	return _AaveStataV2.Contract.Name(&_AaveStataV2.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AaveStataV2 *AaveStataV2CallerSession) Name() (string, error) {
	return _AaveStataV2.Contract.Name(&_AaveStataV2.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) Nonces(owner common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.Nonces(&_AaveStataV2.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _AaveStataV2.Contract.Nonces(&_AaveStataV2.CallOpts, owner)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AaveStataV2 *AaveStataV2Caller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AaveStataV2 *AaveStataV2Session) Paused() (bool, error) {
	return _AaveStataV2.Contract.Paused(&_AaveStataV2.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_AaveStataV2 *AaveStataV2CallerSession) Paused() (bool, error) {
	return _AaveStataV2.Contract.Paused(&_AaveStataV2.CallOpts)
}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) PreviewDeposit(opts *bind.CallOpts, assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "previewDeposit", assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) PreviewDeposit(assets *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.PreviewDeposit(&_AaveStataV2.CallOpts, assets)
}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) PreviewDeposit(assets *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.PreviewDeposit(&_AaveStataV2.CallOpts, assets)
}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) PreviewMint(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "previewMint", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) PreviewMint(shares *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.PreviewMint(&_AaveStataV2.CallOpts, shares)
}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) PreviewMint(shares *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.PreviewMint(&_AaveStataV2.CallOpts, shares)
}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) PreviewRedeem(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "previewRedeem", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) PreviewRedeem(shares *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.PreviewRedeem(&_AaveStataV2.CallOpts, shares)
}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 shares) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) PreviewRedeem(shares *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.PreviewRedeem(&_AaveStataV2.CallOpts, shares)
}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) PreviewWithdraw(opts *bind.CallOpts, assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "previewWithdraw", assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) PreviewWithdraw(assets *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.PreviewWithdraw(&_AaveStataV2.CallOpts, assets)
}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 assets) view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) PreviewWithdraw(assets *big.Int) (*big.Int, error) {
	return _AaveStataV2.Contract.PreviewWithdraw(&_AaveStataV2.CallOpts, assets)
}

// RewardTokens is a free data retrieval call binding the contract method 0xc2b18aa0.
//
// Solidity: function rewardTokens() view returns(address[])
func (_AaveStataV2 *AaveStataV2Caller) RewardTokens(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "rewardTokens")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// RewardTokens is a free data retrieval call binding the contract method 0xc2b18aa0.
//
// Solidity: function rewardTokens() view returns(address[])
func (_AaveStataV2 *AaveStataV2Session) RewardTokens() ([]common.Address, error) {
	return _AaveStataV2.Contract.RewardTokens(&_AaveStataV2.CallOpts)
}

// RewardTokens is a free data retrieval call binding the contract method 0xc2b18aa0.
//
// Solidity: function rewardTokens() view returns(address[])
func (_AaveStataV2 *AaveStataV2CallerSession) RewardTokens() ([]common.Address, error) {
	return _AaveStataV2.Contract.RewardTokens(&_AaveStataV2.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_AaveStataV2 *AaveStataV2Caller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_AaveStataV2 *AaveStataV2Session) Symbol() (string, error) {
	return _AaveStataV2.Contract.Symbol(&_AaveStataV2.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_AaveStataV2 *AaveStataV2CallerSession) Symbol() (string, error) {
	return _AaveStataV2.Contract.Symbol(&_AaveStataV2.CallOpts)
}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) TotalAssets(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "totalAssets")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) TotalAssets() (*big.Int, error) {
	return _AaveStataV2.Contract.TotalAssets(&_AaveStataV2.CallOpts)
}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) TotalAssets() (*big.Int, error) {
	return _AaveStataV2.Contract.TotalAssets(&_AaveStataV2.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_AaveStataV2 *AaveStataV2Caller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) TotalSupply() (*big.Int, error) {
	return _AaveStataV2.Contract.TotalSupply(&_AaveStataV2.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_AaveStataV2 *AaveStataV2CallerSession) TotalSupply() (*big.Int, error) {
	return _AaveStataV2.Contract.TotalSupply(&_AaveStataV2.CallOpts)
}

// WhoCanRescue is a free data retrieval call binding the contract method 0xa4757b0f.
//
// Solidity: function whoCanRescue() view returns(address)
func (_AaveStataV2 *AaveStataV2Caller) WhoCanRescue(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AaveStataV2.contract.Call(opts, &out, "whoCanRescue")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WhoCanRescue is a free data retrieval call binding the contract method 0xa4757b0f.
//
// Solidity: function whoCanRescue() view returns(address)
func (_AaveStataV2 *AaveStataV2Session) WhoCanRescue() (common.Address, error) {
	return _AaveStataV2.Contract.WhoCanRescue(&_AaveStataV2.CallOpts)
}

// WhoCanRescue is a free data retrieval call binding the contract method 0xa4757b0f.
//
// Solidity: function whoCanRescue() view returns(address)
func (_AaveStataV2 *AaveStataV2CallerSession) WhoCanRescue() (common.Address, error) {
	return _AaveStataV2.Contract.WhoCanRescue(&_AaveStataV2.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2Transactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2Session) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Approve(&_AaveStataV2.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2TransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Approve(&_AaveStataV2.TransactOpts, spender, value)
}

// ClaimRewards is a paid mutator transaction binding the contract method 0x2026ffa3.
//
// Solidity: function claimRewards(address receiver, address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2Transactor) ClaimRewards(opts *bind.TransactOpts, receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "claimRewards", receiver, rewards)
}

// ClaimRewards is a paid mutator transaction binding the contract method 0x2026ffa3.
//
// Solidity: function claimRewards(address receiver, address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2Session) ClaimRewards(receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.ClaimRewards(&_AaveStataV2.TransactOpts, receiver, rewards)
}

// ClaimRewards is a paid mutator transaction binding the contract method 0x2026ffa3.
//
// Solidity: function claimRewards(address receiver, address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) ClaimRewards(receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.ClaimRewards(&_AaveStataV2.TransactOpts, receiver, rewards)
}

// ClaimRewardsOnBehalf is a paid mutator transaction binding the contract method 0xee0fc6d3.
//
// Solidity: function claimRewardsOnBehalf(address onBehalfOf, address receiver, address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2Transactor) ClaimRewardsOnBehalf(opts *bind.TransactOpts, onBehalfOf common.Address, receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "claimRewardsOnBehalf", onBehalfOf, receiver, rewards)
}

// ClaimRewardsOnBehalf is a paid mutator transaction binding the contract method 0xee0fc6d3.
//
// Solidity: function claimRewardsOnBehalf(address onBehalfOf, address receiver, address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2Session) ClaimRewardsOnBehalf(onBehalfOf common.Address, receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.ClaimRewardsOnBehalf(&_AaveStataV2.TransactOpts, onBehalfOf, receiver, rewards)
}

// ClaimRewardsOnBehalf is a paid mutator transaction binding the contract method 0xee0fc6d3.
//
// Solidity: function claimRewardsOnBehalf(address onBehalfOf, address receiver, address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) ClaimRewardsOnBehalf(onBehalfOf common.Address, receiver common.Address, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.ClaimRewardsOnBehalf(&_AaveStataV2.TransactOpts, onBehalfOf, receiver, rewards)
}

// ClaimRewardsToSelf is a paid mutator transaction binding the contract method 0x8daaf5aa.
//
// Solidity: function claimRewardsToSelf(address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2Transactor) ClaimRewardsToSelf(opts *bind.TransactOpts, rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "claimRewardsToSelf", rewards)
}

// ClaimRewardsToSelf is a paid mutator transaction binding the contract method 0x8daaf5aa.
//
// Solidity: function claimRewardsToSelf(address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2Session) ClaimRewardsToSelf(rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.ClaimRewardsToSelf(&_AaveStataV2.TransactOpts, rewards)
}

// ClaimRewardsToSelf is a paid mutator transaction binding the contract method 0x8daaf5aa.
//
// Solidity: function claimRewardsToSelf(address[] rewards) returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) ClaimRewardsToSelf(rewards []common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.ClaimRewardsToSelf(&_AaveStataV2.TransactOpts, rewards)
}

// CollectAndUpdateRewards is a paid mutator transaction binding the contract method 0xbcd17848.
//
// Solidity: function collectAndUpdateRewards(address reward) returns(uint256)
func (_AaveStataV2 *AaveStataV2Transactor) CollectAndUpdateRewards(opts *bind.TransactOpts, reward common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "collectAndUpdateRewards", reward)
}

// CollectAndUpdateRewards is a paid mutator transaction binding the contract method 0xbcd17848.
//
// Solidity: function collectAndUpdateRewards(address reward) returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) CollectAndUpdateRewards(reward common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.CollectAndUpdateRewards(&_AaveStataV2.TransactOpts, reward)
}

// CollectAndUpdateRewards is a paid mutator transaction binding the contract method 0xbcd17848.
//
// Solidity: function collectAndUpdateRewards(address reward) returns(uint256)
func (_AaveStataV2 *AaveStataV2TransactorSession) CollectAndUpdateRewards(reward common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.CollectAndUpdateRewards(&_AaveStataV2.TransactOpts, reward)
}

// Deposit is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 assets, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2Transactor) Deposit(opts *bind.TransactOpts, assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "deposit", assets, receiver)
}

// Deposit is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 assets, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) Deposit(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Deposit(&_AaveStataV2.TransactOpts, assets, receiver)
}

// Deposit is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 assets, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2TransactorSession) Deposit(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Deposit(&_AaveStataV2.TransactOpts, assets, receiver)
}

// DepositATokens is a paid mutator transaction binding the contract method 0xe25ec349.
//
// Solidity: function depositATokens(uint256 assets, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2Transactor) DepositATokens(opts *bind.TransactOpts, assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "depositATokens", assets, receiver)
}

// DepositATokens is a paid mutator transaction binding the contract method 0xe25ec349.
//
// Solidity: function depositATokens(uint256 assets, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) DepositATokens(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.DepositATokens(&_AaveStataV2.TransactOpts, assets, receiver)
}

// DepositATokens is a paid mutator transaction binding the contract method 0xe25ec349.
//
// Solidity: function depositATokens(uint256 assets, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2TransactorSession) DepositATokens(assets *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.DepositATokens(&_AaveStataV2.TransactOpts, assets, receiver)
}

// DepositWithPermit is a paid mutator transaction binding the contract method 0xcabc777e.
//
// Solidity: function depositWithPermit(uint256 assets, address receiver, uint256 deadline, (uint8,bytes32,bytes32) sig, bool depositToAave) returns(uint256)
func (_AaveStataV2 *AaveStataV2Transactor) DepositWithPermit(opts *bind.TransactOpts, assets *big.Int, receiver common.Address, deadline *big.Int, sig IERC4626StataTokenSignatureParams, depositToAave bool) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "depositWithPermit", assets, receiver, deadline, sig, depositToAave)
}

// DepositWithPermit is a paid mutator transaction binding the contract method 0xcabc777e.
//
// Solidity: function depositWithPermit(uint256 assets, address receiver, uint256 deadline, (uint8,bytes32,bytes32) sig, bool depositToAave) returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) DepositWithPermit(assets *big.Int, receiver common.Address, deadline *big.Int, sig IERC4626StataTokenSignatureParams, depositToAave bool) (*types.Transaction, error) {
	return _AaveStataV2.Contract.DepositWithPermit(&_AaveStataV2.TransactOpts, assets, receiver, deadline, sig, depositToAave)
}

// DepositWithPermit is a paid mutator transaction binding the contract method 0xcabc777e.
//
// Solidity: function depositWithPermit(uint256 assets, address receiver, uint256 deadline, (uint8,bytes32,bytes32) sig, bool depositToAave) returns(uint256)
func (_AaveStataV2 *AaveStataV2TransactorSession) DepositWithPermit(assets *big.Int, receiver common.Address, deadline *big.Int, sig IERC4626StataTokenSignatureParams, depositToAave bool) (*types.Transaction, error) {
	return _AaveStataV2.Contract.DepositWithPermit(&_AaveStataV2.TransactOpts, assets, receiver, deadline, sig, depositToAave)
}

// EmergencyEtherTransfer is a paid mutator transaction binding the contract method 0xeed88b8d.
//
// Solidity: function emergencyEtherTransfer(address to, uint256 amount) returns()
func (_AaveStataV2 *AaveStataV2Transactor) EmergencyEtherTransfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "emergencyEtherTransfer", to, amount)
}

// EmergencyEtherTransfer is a paid mutator transaction binding the contract method 0xeed88b8d.
//
// Solidity: function emergencyEtherTransfer(address to, uint256 amount) returns()
func (_AaveStataV2 *AaveStataV2Session) EmergencyEtherTransfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.EmergencyEtherTransfer(&_AaveStataV2.TransactOpts, to, amount)
}

// EmergencyEtherTransfer is a paid mutator transaction binding the contract method 0xeed88b8d.
//
// Solidity: function emergencyEtherTransfer(address to, uint256 amount) returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) EmergencyEtherTransfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.EmergencyEtherTransfer(&_AaveStataV2.TransactOpts, to, amount)
}

// EmergencyTokenTransfer is a paid mutator transaction binding the contract method 0xa3d5b255.
//
// Solidity: function emergencyTokenTransfer(address erc20Token, address to, uint256 amount) returns()
func (_AaveStataV2 *AaveStataV2Transactor) EmergencyTokenTransfer(opts *bind.TransactOpts, erc20Token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "emergencyTokenTransfer", erc20Token, to, amount)
}

// EmergencyTokenTransfer is a paid mutator transaction binding the contract method 0xa3d5b255.
//
// Solidity: function emergencyTokenTransfer(address erc20Token, address to, uint256 amount) returns()
func (_AaveStataV2 *AaveStataV2Session) EmergencyTokenTransfer(erc20Token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.EmergencyTokenTransfer(&_AaveStataV2.TransactOpts, erc20Token, to, amount)
}

// EmergencyTokenTransfer is a paid mutator transaction binding the contract method 0xa3d5b255.
//
// Solidity: function emergencyTokenTransfer(address erc20Token, address to, uint256 amount) returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) EmergencyTokenTransfer(erc20Token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.EmergencyTokenTransfer(&_AaveStataV2.TransactOpts, erc20Token, to, amount)
}

// Initialize is a paid mutator transaction binding the contract method 0x90657147.
//
// Solidity: function initialize(address aToken, string staticATokenName, string staticATokenSymbol) returns()
func (_AaveStataV2 *AaveStataV2Transactor) Initialize(opts *bind.TransactOpts, aToken common.Address, staticATokenName string, staticATokenSymbol string) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "initialize", aToken, staticATokenName, staticATokenSymbol)
}

// Initialize is a paid mutator transaction binding the contract method 0x90657147.
//
// Solidity: function initialize(address aToken, string staticATokenName, string staticATokenSymbol) returns()
func (_AaveStataV2 *AaveStataV2Session) Initialize(aToken common.Address, staticATokenName string, staticATokenSymbol string) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Initialize(&_AaveStataV2.TransactOpts, aToken, staticATokenName, staticATokenSymbol)
}

// Initialize is a paid mutator transaction binding the contract method 0x90657147.
//
// Solidity: function initialize(address aToken, string staticATokenName, string staticATokenSymbol) returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) Initialize(aToken common.Address, staticATokenName string, staticATokenSymbol string) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Initialize(&_AaveStataV2.TransactOpts, aToken, staticATokenName, staticATokenSymbol)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 shares, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2Transactor) Mint(opts *bind.TransactOpts, shares *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "mint", shares, receiver)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 shares, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) Mint(shares *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Mint(&_AaveStataV2.TransactOpts, shares, receiver)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 shares, address receiver) returns(uint256)
func (_AaveStataV2 *AaveStataV2TransactorSession) Mint(shares *big.Int, receiver common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Mint(&_AaveStataV2.TransactOpts, shares, receiver)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AaveStataV2 *AaveStataV2Transactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AaveStataV2 *AaveStataV2Session) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Permit(&_AaveStataV2.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Permit(&_AaveStataV2.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2Transactor) Redeem(opts *bind.TransactOpts, shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "redeem", shares, receiver, owner)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) Redeem(shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Redeem(&_AaveStataV2.TransactOpts, shares, receiver, owner)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2TransactorSession) Redeem(shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Redeem(&_AaveStataV2.TransactOpts, shares, receiver, owner)
}

// RedeemATokens is a paid mutator transaction binding the contract method 0x090edf9a.
//
// Solidity: function redeemATokens(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2Transactor) RedeemATokens(opts *bind.TransactOpts, shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "redeemATokens", shares, receiver, owner)
}

// RedeemATokens is a paid mutator transaction binding the contract method 0x090edf9a.
//
// Solidity: function redeemATokens(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) RedeemATokens(shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.RedeemATokens(&_AaveStataV2.TransactOpts, shares, receiver, owner)
}

// RedeemATokens is a paid mutator transaction binding the contract method 0x090edf9a.
//
// Solidity: function redeemATokens(uint256 shares, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2TransactorSession) RedeemATokens(shares *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.RedeemATokens(&_AaveStataV2.TransactOpts, shares, receiver, owner)
}

// RefreshRewardTokens is a paid mutator transaction binding the contract method 0x2f813b0d.
//
// Solidity: function refreshRewardTokens() returns()
func (_AaveStataV2 *AaveStataV2Transactor) RefreshRewardTokens(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "refreshRewardTokens")
}

// RefreshRewardTokens is a paid mutator transaction binding the contract method 0x2f813b0d.
//
// Solidity: function refreshRewardTokens() returns()
func (_AaveStataV2 *AaveStataV2Session) RefreshRewardTokens() (*types.Transaction, error) {
	return _AaveStataV2.Contract.RefreshRewardTokens(&_AaveStataV2.TransactOpts)
}

// RefreshRewardTokens is a paid mutator transaction binding the contract method 0x2f813b0d.
//
// Solidity: function refreshRewardTokens() returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) RefreshRewardTokens() (*types.Transaction, error) {
	return _AaveStataV2.Contract.RefreshRewardTokens(&_AaveStataV2.TransactOpts)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_AaveStataV2 *AaveStataV2Transactor) SetPaused(opts *bind.TransactOpts, paused bool) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "setPaused", paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_AaveStataV2 *AaveStataV2Session) SetPaused(paused bool) (*types.Transaction, error) {
	return _AaveStataV2.Contract.SetPaused(&_AaveStataV2.TransactOpts, paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_AaveStataV2 *AaveStataV2TransactorSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _AaveStataV2.Contract.SetPaused(&_AaveStataV2.TransactOpts, paused)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2Transactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2Session) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Transfer(&_AaveStataV2.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2TransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Transfer(&_AaveStataV2.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2Transactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2Session) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.TransferFrom(&_AaveStataV2.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_AaveStataV2 *AaveStataV2TransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _AaveStataV2.Contract.TransferFrom(&_AaveStataV2.TransactOpts, from, to, value)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 assets, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2Transactor) Withdraw(opts *bind.TransactOpts, assets *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.contract.Transact(opts, "withdraw", assets, receiver, owner)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 assets, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2Session) Withdraw(assets *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Withdraw(&_AaveStataV2.TransactOpts, assets, receiver, owner)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 assets, address receiver, address owner) returns(uint256)
func (_AaveStataV2 *AaveStataV2TransactorSession) Withdraw(assets *big.Int, receiver common.Address, owner common.Address) (*types.Transaction, error) {
	return _AaveStataV2.Contract.Withdraw(&_AaveStataV2.TransactOpts, assets, receiver, owner)
}

// AaveStataV2ApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the AaveStataV2 contract.
type AaveStataV2ApprovalIterator struct {
	Event *AaveStataV2Approval // Event containing the contract specifics and raw log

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
func (it *AaveStataV2ApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2Approval)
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
		it.Event = new(AaveStataV2Approval)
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
func (it *AaveStataV2ApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2ApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2Approval represents a Approval event raised by the AaveStataV2 contract.
type AaveStataV2Approval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_AaveStataV2 *AaveStataV2Filterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*AaveStataV2ApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2ApprovalIterator{contract: _AaveStataV2.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_AaveStataV2 *AaveStataV2Filterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *AaveStataV2Approval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2Approval)
				if err := _AaveStataV2.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_AaveStataV2 *AaveStataV2Filterer) ParseApproval(log types.Log) (*AaveStataV2Approval, error) {
	event := new(AaveStataV2Approval)
	if err := _AaveStataV2.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2DepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the AaveStataV2 contract.
type AaveStataV2DepositIterator struct {
	Event *AaveStataV2Deposit // Event containing the contract specifics and raw log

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
func (it *AaveStataV2DepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2Deposit)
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
		it.Event = new(AaveStataV2Deposit)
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
func (it *AaveStataV2DepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2DepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2Deposit represents a Deposit event raised by the AaveStataV2 contract.
type AaveStataV2Deposit struct {
	Sender common.Address
	Owner  common.Address
	Assets *big.Int
	Shares *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7.
//
// Solidity: event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStataV2 *AaveStataV2Filterer) FilterDeposit(opts *bind.FilterOpts, sender []common.Address, owner []common.Address) (*AaveStataV2DepositIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "Deposit", senderRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2DepositIterator{contract: _AaveStataV2.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7.
//
// Solidity: event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStataV2 *AaveStataV2Filterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *AaveStataV2Deposit, sender []common.Address, owner []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "Deposit", senderRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2Deposit)
				if err := _AaveStataV2.contract.UnpackLog(event, "Deposit", log); err != nil {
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

// ParseDeposit is a log parse operation binding the contract event 0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7.
//
// Solidity: event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStataV2 *AaveStataV2Filterer) ParseDeposit(log types.Log) (*AaveStataV2Deposit, error) {
	event := new(AaveStataV2Deposit)
	if err := _AaveStataV2.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2EIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the AaveStataV2 contract.
type AaveStataV2EIP712DomainChangedIterator struct {
	Event *AaveStataV2EIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *AaveStataV2EIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2EIP712DomainChanged)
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
		it.Event = new(AaveStataV2EIP712DomainChanged)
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
func (it *AaveStataV2EIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2EIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2EIP712DomainChanged represents a EIP712DomainChanged event raised by the AaveStataV2 contract.
type AaveStataV2EIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_AaveStataV2 *AaveStataV2Filterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*AaveStataV2EIP712DomainChangedIterator, error) {

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &AaveStataV2EIP712DomainChangedIterator{contract: _AaveStataV2.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_AaveStataV2 *AaveStataV2Filterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *AaveStataV2EIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2EIP712DomainChanged)
				if err := _AaveStataV2.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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

// ParseEIP712DomainChanged is a log parse operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_AaveStataV2 *AaveStataV2Filterer) ParseEIP712DomainChanged(log types.Log) (*AaveStataV2EIP712DomainChanged, error) {
	event := new(AaveStataV2EIP712DomainChanged)
	if err := _AaveStataV2.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2ERC20RescuedIterator is returned from FilterERC20Rescued and is used to iterate over the raw logs and unpacked data for ERC20Rescued events raised by the AaveStataV2 contract.
type AaveStataV2ERC20RescuedIterator struct {
	Event *AaveStataV2ERC20Rescued // Event containing the contract specifics and raw log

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
func (it *AaveStataV2ERC20RescuedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2ERC20Rescued)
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
		it.Event = new(AaveStataV2ERC20Rescued)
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
func (it *AaveStataV2ERC20RescuedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2ERC20RescuedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2ERC20Rescued represents a ERC20Rescued event raised by the AaveStataV2 contract.
type AaveStataV2ERC20Rescued struct {
	Caller common.Address
	Token  common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterERC20Rescued is a free log retrieval operation binding the contract event 0xc7af665d489507e14ae25ac7ab0030fc7f570869610bdd32117ea56b60ae5c61.
//
// Solidity: event ERC20Rescued(address indexed caller, address indexed token, address indexed to, uint256 amount)
func (_AaveStataV2 *AaveStataV2Filterer) FilterERC20Rescued(opts *bind.FilterOpts, caller []common.Address, token []common.Address, to []common.Address) (*AaveStataV2ERC20RescuedIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "ERC20Rescued", callerRule, tokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2ERC20RescuedIterator{contract: _AaveStataV2.contract, event: "ERC20Rescued", logs: logs, sub: sub}, nil
}

// WatchERC20Rescued is a free log subscription operation binding the contract event 0xc7af665d489507e14ae25ac7ab0030fc7f570869610bdd32117ea56b60ae5c61.
//
// Solidity: event ERC20Rescued(address indexed caller, address indexed token, address indexed to, uint256 amount)
func (_AaveStataV2 *AaveStataV2Filterer) WatchERC20Rescued(opts *bind.WatchOpts, sink chan<- *AaveStataV2ERC20Rescued, caller []common.Address, token []common.Address, to []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "ERC20Rescued", callerRule, tokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2ERC20Rescued)
				if err := _AaveStataV2.contract.UnpackLog(event, "ERC20Rescued", log); err != nil {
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

// ParseERC20Rescued is a log parse operation binding the contract event 0xc7af665d489507e14ae25ac7ab0030fc7f570869610bdd32117ea56b60ae5c61.
//
// Solidity: event ERC20Rescued(address indexed caller, address indexed token, address indexed to, uint256 amount)
func (_AaveStataV2 *AaveStataV2Filterer) ParseERC20Rescued(log types.Log) (*AaveStataV2ERC20Rescued, error) {
	event := new(AaveStataV2ERC20Rescued)
	if err := _AaveStataV2.contract.UnpackLog(event, "ERC20Rescued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2InitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the AaveStataV2 contract.
type AaveStataV2InitializedIterator struct {
	Event *AaveStataV2Initialized // Event containing the contract specifics and raw log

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
func (it *AaveStataV2InitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2Initialized)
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
		it.Event = new(AaveStataV2Initialized)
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
func (it *AaveStataV2InitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2InitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2Initialized represents a Initialized event raised by the AaveStataV2 contract.
type AaveStataV2Initialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_AaveStataV2 *AaveStataV2Filterer) FilterInitialized(opts *bind.FilterOpts) (*AaveStataV2InitializedIterator, error) {

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &AaveStataV2InitializedIterator{contract: _AaveStataV2.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_AaveStataV2 *AaveStataV2Filterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *AaveStataV2Initialized) (event.Subscription, error) {

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2Initialized)
				if err := _AaveStataV2.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_AaveStataV2 *AaveStataV2Filterer) ParseInitialized(log types.Log) (*AaveStataV2Initialized, error) {
	event := new(AaveStataV2Initialized)
	if err := _AaveStataV2.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2NativeTokensRescuedIterator is returned from FilterNativeTokensRescued and is used to iterate over the raw logs and unpacked data for NativeTokensRescued events raised by the AaveStataV2 contract.
type AaveStataV2NativeTokensRescuedIterator struct {
	Event *AaveStataV2NativeTokensRescued // Event containing the contract specifics and raw log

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
func (it *AaveStataV2NativeTokensRescuedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2NativeTokensRescued)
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
		it.Event = new(AaveStataV2NativeTokensRescued)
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
func (it *AaveStataV2NativeTokensRescuedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2NativeTokensRescuedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2NativeTokensRescued represents a NativeTokensRescued event raised by the AaveStataV2 contract.
type AaveStataV2NativeTokensRescued struct {
	Caller common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterNativeTokensRescued is a free log retrieval operation binding the contract event 0xb7c602059992183c7b767c08204223afc99f1895fd175adf9ece23ce9f5bb8b7.
//
// Solidity: event NativeTokensRescued(address indexed caller, address indexed to, uint256 amount)
func (_AaveStataV2 *AaveStataV2Filterer) FilterNativeTokensRescued(opts *bind.FilterOpts, caller []common.Address, to []common.Address) (*AaveStataV2NativeTokensRescuedIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "NativeTokensRescued", callerRule, toRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2NativeTokensRescuedIterator{contract: _AaveStataV2.contract, event: "NativeTokensRescued", logs: logs, sub: sub}, nil
}

// WatchNativeTokensRescued is a free log subscription operation binding the contract event 0xb7c602059992183c7b767c08204223afc99f1895fd175adf9ece23ce9f5bb8b7.
//
// Solidity: event NativeTokensRescued(address indexed caller, address indexed to, uint256 amount)
func (_AaveStataV2 *AaveStataV2Filterer) WatchNativeTokensRescued(opts *bind.WatchOpts, sink chan<- *AaveStataV2NativeTokensRescued, caller []common.Address, to []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "NativeTokensRescued", callerRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2NativeTokensRescued)
				if err := _AaveStataV2.contract.UnpackLog(event, "NativeTokensRescued", log); err != nil {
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

// ParseNativeTokensRescued is a log parse operation binding the contract event 0xb7c602059992183c7b767c08204223afc99f1895fd175adf9ece23ce9f5bb8b7.
//
// Solidity: event NativeTokensRescued(address indexed caller, address indexed to, uint256 amount)
func (_AaveStataV2 *AaveStataV2Filterer) ParseNativeTokensRescued(log types.Log) (*AaveStataV2NativeTokensRescued, error) {
	event := new(AaveStataV2NativeTokensRescued)
	if err := _AaveStataV2.contract.UnpackLog(event, "NativeTokensRescued", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2PausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the AaveStataV2 contract.
type AaveStataV2PausedIterator struct {
	Event *AaveStataV2Paused // Event containing the contract specifics and raw log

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
func (it *AaveStataV2PausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2Paused)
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
		it.Event = new(AaveStataV2Paused)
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
func (it *AaveStataV2PausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2PausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2Paused represents a Paused event raised by the AaveStataV2 contract.
type AaveStataV2Paused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_AaveStataV2 *AaveStataV2Filterer) FilterPaused(opts *bind.FilterOpts) (*AaveStataV2PausedIterator, error) {

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &AaveStataV2PausedIterator{contract: _AaveStataV2.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_AaveStataV2 *AaveStataV2Filterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *AaveStataV2Paused) (event.Subscription, error) {

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2Paused)
				if err := _AaveStataV2.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_AaveStataV2 *AaveStataV2Filterer) ParsePaused(log types.Log) (*AaveStataV2Paused, error) {
	event := new(AaveStataV2Paused)
	if err := _AaveStataV2.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2RewardTokenRegisteredIterator is returned from FilterRewardTokenRegistered and is used to iterate over the raw logs and unpacked data for RewardTokenRegistered events raised by the AaveStataV2 contract.
type AaveStataV2RewardTokenRegisteredIterator struct {
	Event *AaveStataV2RewardTokenRegistered // Event containing the contract specifics and raw log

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
func (it *AaveStataV2RewardTokenRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2RewardTokenRegistered)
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
		it.Event = new(AaveStataV2RewardTokenRegistered)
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
func (it *AaveStataV2RewardTokenRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2RewardTokenRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2RewardTokenRegistered represents a RewardTokenRegistered event raised by the AaveStataV2 contract.
type AaveStataV2RewardTokenRegistered struct {
	Reward     common.Address
	StartIndex *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterRewardTokenRegistered is a free log retrieval operation binding the contract event 0xa8f4dd7e60441ca288d902a295362002a0255a46560b24825821b36716d6fe5b.
//
// Solidity: event RewardTokenRegistered(address indexed reward, uint256 startIndex)
func (_AaveStataV2 *AaveStataV2Filterer) FilterRewardTokenRegistered(opts *bind.FilterOpts, reward []common.Address) (*AaveStataV2RewardTokenRegisteredIterator, error) {

	var rewardRule []interface{}
	for _, rewardItem := range reward {
		rewardRule = append(rewardRule, rewardItem)
	}

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "RewardTokenRegistered", rewardRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2RewardTokenRegisteredIterator{contract: _AaveStataV2.contract, event: "RewardTokenRegistered", logs: logs, sub: sub}, nil
}

// WatchRewardTokenRegistered is a free log subscription operation binding the contract event 0xa8f4dd7e60441ca288d902a295362002a0255a46560b24825821b36716d6fe5b.
//
// Solidity: event RewardTokenRegistered(address indexed reward, uint256 startIndex)
func (_AaveStataV2 *AaveStataV2Filterer) WatchRewardTokenRegistered(opts *bind.WatchOpts, sink chan<- *AaveStataV2RewardTokenRegistered, reward []common.Address) (event.Subscription, error) {

	var rewardRule []interface{}
	for _, rewardItem := range reward {
		rewardRule = append(rewardRule, rewardItem)
	}

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "RewardTokenRegistered", rewardRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2RewardTokenRegistered)
				if err := _AaveStataV2.contract.UnpackLog(event, "RewardTokenRegistered", log); err != nil {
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

// ParseRewardTokenRegistered is a log parse operation binding the contract event 0xa8f4dd7e60441ca288d902a295362002a0255a46560b24825821b36716d6fe5b.
//
// Solidity: event RewardTokenRegistered(address indexed reward, uint256 startIndex)
func (_AaveStataV2 *AaveStataV2Filterer) ParseRewardTokenRegistered(log types.Log) (*AaveStataV2RewardTokenRegistered, error) {
	event := new(AaveStataV2RewardTokenRegistered)
	if err := _AaveStataV2.contract.UnpackLog(event, "RewardTokenRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2StataTokenCreatedIterator is returned from FilterStataTokenCreated and is used to iterate over the raw logs and unpacked data for StataTokenCreated events raised by the AaveStataV2 contract.
type AaveStataV2StataTokenCreatedIterator struct {
	Event *AaveStataV2StataTokenCreated // Event containing the contract specifics and raw log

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
func (it *AaveStataV2StataTokenCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2StataTokenCreated)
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
		it.Event = new(AaveStataV2StataTokenCreated)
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
func (it *AaveStataV2StataTokenCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2StataTokenCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2StataTokenCreated represents a StataTokenCreated event raised by the AaveStataV2 contract.
type AaveStataV2StataTokenCreated struct {
	StataToken common.Address
	Underlying common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterStataTokenCreated is a free log retrieval operation binding the contract event 0x0ec83a356b7b07b8821a1ba5b1ab1de63115803b74028994ea88aaa096ab5c43.
//
// Solidity: event StataTokenCreated(address indexed stataToken, address indexed underlying)
func (_AaveStataV2 *AaveStataV2Filterer) FilterStataTokenCreated(opts *bind.FilterOpts, stataToken []common.Address, underlying []common.Address) (*AaveStataV2StataTokenCreatedIterator, error) {

	var stataTokenRule []interface{}
	for _, stataTokenItem := range stataToken {
		stataTokenRule = append(stataTokenRule, stataTokenItem)
	}
	var underlyingRule []interface{}
	for _, underlyingItem := range underlying {
		underlyingRule = append(underlyingRule, underlyingItem)
	}

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "StataTokenCreated", stataTokenRule, underlyingRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2StataTokenCreatedIterator{contract: _AaveStataV2.contract, event: "StataTokenCreated", logs: logs, sub: sub}, nil
}

// WatchStataTokenCreated is a free log subscription operation binding the contract event 0x0ec83a356b7b07b8821a1ba5b1ab1de63115803b74028994ea88aaa096ab5c43.
//
// Solidity: event StataTokenCreated(address indexed stataToken, address indexed underlying)
func (_AaveStataV2 *AaveStataV2Filterer) WatchStataTokenCreated(opts *bind.WatchOpts, sink chan<- *AaveStataV2StataTokenCreated, stataToken []common.Address, underlying []common.Address) (event.Subscription, error) {

	var stataTokenRule []interface{}
	for _, stataTokenItem := range stataToken {
		stataTokenRule = append(stataTokenRule, stataTokenItem)
	}
	var underlyingRule []interface{}
	for _, underlyingItem := range underlying {
		underlyingRule = append(underlyingRule, underlyingItem)
	}

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "StataTokenCreated", stataTokenRule, underlyingRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2StataTokenCreated)
				if err := _AaveStataV2.contract.UnpackLog(event, "StataTokenCreated", log); err != nil {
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

// ParseStataTokenCreated is a log parse operation binding the contract event 0x0ec83a356b7b07b8821a1ba5b1ab1de63115803b74028994ea88aaa096ab5c43.
//
// Solidity: event StataTokenCreated(address indexed stataToken, address indexed underlying)
func (_AaveStataV2 *AaveStataV2Filterer) ParseStataTokenCreated(log types.Log) (*AaveStataV2StataTokenCreated, error) {
	event := new(AaveStataV2StataTokenCreated)
	if err := _AaveStataV2.contract.UnpackLog(event, "StataTokenCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2TransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the AaveStataV2 contract.
type AaveStataV2TransferIterator struct {
	Event *AaveStataV2Transfer // Event containing the contract specifics and raw log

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
func (it *AaveStataV2TransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2Transfer)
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
		it.Event = new(AaveStataV2Transfer)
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
func (it *AaveStataV2TransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2TransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2Transfer represents a Transfer event raised by the AaveStataV2 contract.
type AaveStataV2Transfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_AaveStataV2 *AaveStataV2Filterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*AaveStataV2TransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2TransferIterator{contract: _AaveStataV2.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_AaveStataV2 *AaveStataV2Filterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *AaveStataV2Transfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2Transfer)
				if err := _AaveStataV2.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_AaveStataV2 *AaveStataV2Filterer) ParseTransfer(log types.Log) (*AaveStataV2Transfer, error) {
	event := new(AaveStataV2Transfer)
	if err := _AaveStataV2.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2UnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the AaveStataV2 contract.
type AaveStataV2UnpausedIterator struct {
	Event *AaveStataV2Unpaused // Event containing the contract specifics and raw log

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
func (it *AaveStataV2UnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2Unpaused)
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
		it.Event = new(AaveStataV2Unpaused)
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
func (it *AaveStataV2UnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2UnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2Unpaused represents a Unpaused event raised by the AaveStataV2 contract.
type AaveStataV2Unpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_AaveStataV2 *AaveStataV2Filterer) FilterUnpaused(opts *bind.FilterOpts) (*AaveStataV2UnpausedIterator, error) {

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &AaveStataV2UnpausedIterator{contract: _AaveStataV2.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_AaveStataV2 *AaveStataV2Filterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *AaveStataV2Unpaused) (event.Subscription, error) {

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2Unpaused)
				if err := _AaveStataV2.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_AaveStataV2 *AaveStataV2Filterer) ParseUnpaused(log types.Log) (*AaveStataV2Unpaused, error) {
	event := new(AaveStataV2Unpaused)
	if err := _AaveStataV2.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AaveStataV2WithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the AaveStataV2 contract.
type AaveStataV2WithdrawIterator struct {
	Event *AaveStataV2Withdraw // Event containing the contract specifics and raw log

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
func (it *AaveStataV2WithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AaveStataV2Withdraw)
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
		it.Event = new(AaveStataV2Withdraw)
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
func (it *AaveStataV2WithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AaveStataV2WithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AaveStataV2Withdraw represents a Withdraw event raised by the AaveStataV2 contract.
type AaveStataV2Withdraw struct {
	Sender   common.Address
	Receiver common.Address
	Owner    common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStataV2 *AaveStataV2Filterer) FilterWithdraw(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address, owner []common.Address) (*AaveStataV2WithdrawIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _AaveStataV2.contract.FilterLogs(opts, "Withdraw", senderRule, receiverRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return &AaveStataV2WithdrawIterator{contract: _AaveStataV2.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStataV2 *AaveStataV2Filterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *AaveStataV2Withdraw, sender []common.Address, receiver []common.Address, owner []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _AaveStataV2.contract.WatchLogs(opts, "Withdraw", senderRule, receiverRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AaveStataV2Withdraw)
				if err := _AaveStataV2.contract.UnpackLog(event, "Withdraw", log); err != nil {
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

// ParseWithdraw is a log parse operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares)
func (_AaveStataV2 *AaveStataV2Filterer) ParseWithdraw(log types.Log) (*AaveStataV2Withdraw, error) {
	event := new(AaveStataV2Withdraw)
	if err := _AaveStataV2.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
