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

// IXRedeemPolicyRedeemInfo is an auto generated low-level Go binding around an user-defined struct.
type IXRedeemPolicyRedeemInfo struct {
	CurrentSiloAmount      *big.Int
	XSiloAmountToBurn      *big.Int
	SiloAmountAfterVesting *big.Int
	EndTime                *big.Int
}

// XSiloMetaData contains all meta data concerning the XSilo contract.
var XSiloMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_initialOwner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_stream\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CancelGeneratesZeroShares\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DurationTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DurationTooLow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"ERC4626ExceededMaxDeposit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"ERC4626ExceededMaxMint\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"ERC4626ExceededMaxRedeem\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"ERC4626ExceededMaxWithdraw\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidDurationOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRatioOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxRatioOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoChange\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoSiloToRedeem\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotBeneficiary\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OwnableInvalidOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"OwnableUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RedeemIndexDoesNotExist\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"SafeERC20FailedOperation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SelfTransferNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StopAllRelatedPrograms\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TokenIsNotAContract\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VestingNotOver\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAssets\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroShares\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroTransfer\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"userAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"siloAmountRestored\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"xSiloMinted\",\"type\":\"uint256\"}],\"name\":\"CancelRedeem\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"Deposit\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"userAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"siloToRedeem\",\"type\":\"uint256\"}],\"name\":\"FinalizeRedeem\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractINotificationReceiver\",\"name\":\"newNotificationReceiver\",\"type\":\"address\"}],\"name\":\"NotificationReceiverUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"userAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"currentSiloAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"xSiloToBurn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"siloAmountAfterVesting\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"duration\",\"type\":\"uint256\"}],\"name\":\"StartRedeem\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIStream\",\"name\":\"newStream\",\"type\":\"address\"}],\"name\":\"StreamUpdate\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"minRedeemRatio\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"minRedeemDuration\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"maxRedeemDuration\",\"type\":\"uint256\"}],\"name\":\"UpdateRedeemSettings\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"Withdraw\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"MAX_REDEEM_DURATION_CAP\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_REDEEM_RATIO\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"acceptOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"asset\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_redeemIndex\",\"type\":\"uint256\"}],\"name\":\"cancelRedeem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"convertToAssets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"convertToShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"}],\"name\":\"deposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"redeemIndex\",\"type\":\"uint256\"}],\"name\":\"finalizeRedeem\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_xSiloAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_duration\",\"type\":\"uint256\"}],\"name\":\"getAmountByVestingDuration\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"siloAmountAfterVesting\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_xSiloAfterVesting\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_duration\",\"type\":\"uint256\"}],\"name\":\"getAmountInByVestingDuration\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"xSiloAmountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_redeemIndex\",\"type\":\"uint256\"}],\"name\":\"getUserRedeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"currentSiloAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"xSiloAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"siloAmountAfterVesting\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endTime\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"getUserRedeemsBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"redeemingSiloAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_userAddress\",\"type\":\"address\"}],\"name\":\"getUserRedeemsLength\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_xSiloAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_duration\",\"type\":\"uint256\"}],\"name\":\"getXAmountByVestingDuration\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"xSiloAfterVesting\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"maxDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"maxMint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"maxRedeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maxRedeemDuration\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"maxWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minRedeemDuration\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minRedeemRatio\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"notificationReceiver\",\"outputs\":[{\"internalType\":\"contractINotificationReceiver\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingLockedSilo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pendingOwner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"previewDeposit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"previewMint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_shares\",\"type\":\"uint256\"}],\"name\":\"previewRedeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_assets\",\"type\":\"uint256\"}],\"name\":\"previewWithdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_shares\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_xSiloAmountToBurn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_duration\",\"type\":\"uint256\"}],\"name\":\"redeemSilo\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"siloAmountAfterVesting\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractINotificationReceiver\",\"name\":\"_notificationReceiver\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_allProgramsStopped\",\"type\":\"bool\"}],\"name\":\"setNotificationReceiver\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIStream\",\"name\":\"_stream\",\"type\":\"address\"}],\"name\":\"setStream\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stream\",\"outputs\":[{\"internalType\":\"contractIStream\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalAssets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"total\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_minRedeemRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minRedeemDuration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_maxRedeemDuration\",\"type\":\"uint256\"}],\"name\":\"updateRedeemSettings\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"userRedeems\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"currentSiloAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"xSiloAmountToBurn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"siloAmountAfterVesting\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"endTime\",\"type\":\"uint256\"}],\"internalType\":\"structIXRedeemPolicy.RedeemInfo[]\",\"name\":\"\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_assets\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"}],\"name\":\"withdraw\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// XSiloABI is the input ABI used to generate the binding from.
// Deprecated: Use XSiloMetaData.ABI instead.
var XSiloABI = XSiloMetaData.ABI

// XSilo is an auto generated Go binding around an Ethereum contract.
type XSilo struct {
	XSiloCaller     // Read-only binding to the contract
	XSiloTransactor // Write-only binding to the contract
	XSiloFilterer   // Log filterer for contract events
}

// XSiloCaller is an auto generated read-only Go binding around an Ethereum contract.
type XSiloCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XSiloTransactor is an auto generated write-only Go binding around an Ethereum contract.
type XSiloTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XSiloFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type XSiloFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// XSiloSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type XSiloSession struct {
	Contract     *XSilo            // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// XSiloCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type XSiloCallerSession struct {
	Contract *XSiloCaller  // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// XSiloTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type XSiloTransactorSession struct {
	Contract     *XSiloTransactor  // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// XSiloRaw is an auto generated low-level Go binding around an Ethereum contract.
type XSiloRaw struct {
	Contract *XSilo // Generic contract binding to access the raw methods on
}

// XSiloCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type XSiloCallerRaw struct {
	Contract *XSiloCaller // Generic read-only contract binding to access the raw methods on
}

// XSiloTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type XSiloTransactorRaw struct {
	Contract *XSiloTransactor // Generic write-only contract binding to access the raw methods on
}

// NewXSilo creates a new instance of XSilo, bound to a specific deployed contract.
func NewXSilo(address common.Address, backend bind.ContractBackend) (*XSilo, error) {
	contract, err := bindXSilo(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &XSilo{XSiloCaller: XSiloCaller{contract: contract}, XSiloTransactor: XSiloTransactor{contract: contract}, XSiloFilterer: XSiloFilterer{contract: contract}}, nil
}

// NewXSiloCaller creates a new read-only instance of XSilo, bound to a specific deployed contract.
func NewXSiloCaller(address common.Address, caller bind.ContractCaller) (*XSiloCaller, error) {
	contract, err := bindXSilo(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &XSiloCaller{contract: contract}, nil
}

// NewXSiloTransactor creates a new write-only instance of XSilo, bound to a specific deployed contract.
func NewXSiloTransactor(address common.Address, transactor bind.ContractTransactor) (*XSiloTransactor, error) {
	contract, err := bindXSilo(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &XSiloTransactor{contract: contract}, nil
}

// NewXSiloFilterer creates a new log filterer instance of XSilo, bound to a specific deployed contract.
func NewXSiloFilterer(address common.Address, filterer bind.ContractFilterer) (*XSiloFilterer, error) {
	contract, err := bindXSilo(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &XSiloFilterer{contract: contract}, nil
}

// bindXSilo binds a generic wrapper to an already deployed contract.
func bindXSilo(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := XSiloMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_XSilo *XSiloRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _XSilo.Contract.XSiloCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_XSilo *XSiloRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XSilo.Contract.XSiloTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_XSilo *XSiloRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _XSilo.Contract.XSiloTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_XSilo *XSiloCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _XSilo.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_XSilo *XSiloTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XSilo.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_XSilo *XSiloTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _XSilo.Contract.contract.Transact(opts, method, params...)
}

// MAXREDEEMDURATIONCAP is a free data retrieval call binding the contract method 0xabace07d.
//
// Solidity: function MAX_REDEEM_DURATION_CAP() view returns(uint256)
func (_XSilo *XSiloCaller) MAXREDEEMDURATIONCAP(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "MAX_REDEEM_DURATION_CAP")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXREDEEMDURATIONCAP is a free data retrieval call binding the contract method 0xabace07d.
//
// Solidity: function MAX_REDEEM_DURATION_CAP() view returns(uint256)
func (_XSilo *XSiloSession) MAXREDEEMDURATIONCAP() (*big.Int, error) {
	return _XSilo.Contract.MAXREDEEMDURATIONCAP(&_XSilo.CallOpts)
}

// MAXREDEEMDURATIONCAP is a free data retrieval call binding the contract method 0xabace07d.
//
// Solidity: function MAX_REDEEM_DURATION_CAP() view returns(uint256)
func (_XSilo *XSiloCallerSession) MAXREDEEMDURATIONCAP() (*big.Int, error) {
	return _XSilo.Contract.MAXREDEEMDURATIONCAP(&_XSilo.CallOpts)
}

// MAXREDEEMRATIO is a free data retrieval call binding the contract method 0x692d1741.
//
// Solidity: function MAX_REDEEM_RATIO() view returns(uint256)
func (_XSilo *XSiloCaller) MAXREDEEMRATIO(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "MAX_REDEEM_RATIO")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXREDEEMRATIO is a free data retrieval call binding the contract method 0x692d1741.
//
// Solidity: function MAX_REDEEM_RATIO() view returns(uint256)
func (_XSilo *XSiloSession) MAXREDEEMRATIO() (*big.Int, error) {
	return _XSilo.Contract.MAXREDEEMRATIO(&_XSilo.CallOpts)
}

// MAXREDEEMRATIO is a free data retrieval call binding the contract method 0x692d1741.
//
// Solidity: function MAX_REDEEM_RATIO() view returns(uint256)
func (_XSilo *XSiloCallerSession) MAXREDEEMRATIO() (*big.Int, error) {
	return _XSilo.Contract.MAXREDEEMRATIO(&_XSilo.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_XSilo *XSiloCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_XSilo *XSiloSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _XSilo.Contract.Allowance(&_XSilo.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_XSilo *XSiloCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _XSilo.Contract.Allowance(&_XSilo.CallOpts, owner, spender)
}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_XSilo *XSiloCaller) Asset(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "asset")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_XSilo *XSiloSession) Asset() (common.Address, error) {
	return _XSilo.Contract.Asset(&_XSilo.CallOpts)
}

// Asset is a free data retrieval call binding the contract method 0x38d52e0f.
//
// Solidity: function asset() view returns(address)
func (_XSilo *XSiloCallerSession) Asset() (common.Address, error) {
	return _XSilo.Contract.Asset(&_XSilo.CallOpts)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_XSilo *XSiloCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_XSilo *XSiloSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _XSilo.Contract.BalanceOf(&_XSilo.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_XSilo *XSiloCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _XSilo.Contract.BalanceOf(&_XSilo.CallOpts, account)
}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_XSilo *XSiloCaller) ConvertToAssets(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "convertToAssets", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_XSilo *XSiloSession) ConvertToAssets(shares *big.Int) (*big.Int, error) {
	return _XSilo.Contract.ConvertToAssets(&_XSilo.CallOpts, shares)
}

// ConvertToAssets is a free data retrieval call binding the contract method 0x07a2d13a.
//
// Solidity: function convertToAssets(uint256 shares) view returns(uint256)
func (_XSilo *XSiloCallerSession) ConvertToAssets(shares *big.Int) (*big.Int, error) {
	return _XSilo.Contract.ConvertToAssets(&_XSilo.CallOpts, shares)
}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_XSilo *XSiloCaller) ConvertToShares(opts *bind.CallOpts, assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "convertToShares", assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_XSilo *XSiloSession) ConvertToShares(assets *big.Int) (*big.Int, error) {
	return _XSilo.Contract.ConvertToShares(&_XSilo.CallOpts, assets)
}

// ConvertToShares is a free data retrieval call binding the contract method 0xc6e6f592.
//
// Solidity: function convertToShares(uint256 assets) view returns(uint256)
func (_XSilo *XSiloCallerSession) ConvertToShares(assets *big.Int) (*big.Int, error) {
	return _XSilo.Contract.ConvertToShares(&_XSilo.CallOpts, assets)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_XSilo *XSiloCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_XSilo *XSiloSession) Decimals() (uint8, error) {
	return _XSilo.Contract.Decimals(&_XSilo.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_XSilo *XSiloCallerSession) Decimals() (uint8, error) {
	return _XSilo.Contract.Decimals(&_XSilo.CallOpts)
}

// GetAmountByVestingDuration is a free data retrieval call binding the contract method 0x99cd11ea.
//
// Solidity: function getAmountByVestingDuration(uint256 _xSiloAmount, uint256 _duration) view returns(uint256 siloAmountAfterVesting)
func (_XSilo *XSiloCaller) GetAmountByVestingDuration(opts *bind.CallOpts, _xSiloAmount *big.Int, _duration *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "getAmountByVestingDuration", _xSiloAmount, _duration)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountByVestingDuration is a free data retrieval call binding the contract method 0x99cd11ea.
//
// Solidity: function getAmountByVestingDuration(uint256 _xSiloAmount, uint256 _duration) view returns(uint256 siloAmountAfterVesting)
func (_XSilo *XSiloSession) GetAmountByVestingDuration(_xSiloAmount *big.Int, _duration *big.Int) (*big.Int, error) {
	return _XSilo.Contract.GetAmountByVestingDuration(&_XSilo.CallOpts, _xSiloAmount, _duration)
}

// GetAmountByVestingDuration is a free data retrieval call binding the contract method 0x99cd11ea.
//
// Solidity: function getAmountByVestingDuration(uint256 _xSiloAmount, uint256 _duration) view returns(uint256 siloAmountAfterVesting)
func (_XSilo *XSiloCallerSession) GetAmountByVestingDuration(_xSiloAmount *big.Int, _duration *big.Int) (*big.Int, error) {
	return _XSilo.Contract.GetAmountByVestingDuration(&_XSilo.CallOpts, _xSiloAmount, _duration)
}

// GetAmountInByVestingDuration is a free data retrieval call binding the contract method 0xb2292530.
//
// Solidity: function getAmountInByVestingDuration(uint256 _xSiloAfterVesting, uint256 _duration) view returns(uint256 xSiloAmountIn)
func (_XSilo *XSiloCaller) GetAmountInByVestingDuration(opts *bind.CallOpts, _xSiloAfterVesting *big.Int, _duration *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "getAmountInByVestingDuration", _xSiloAfterVesting, _duration)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAmountInByVestingDuration is a free data retrieval call binding the contract method 0xb2292530.
//
// Solidity: function getAmountInByVestingDuration(uint256 _xSiloAfterVesting, uint256 _duration) view returns(uint256 xSiloAmountIn)
func (_XSilo *XSiloSession) GetAmountInByVestingDuration(_xSiloAfterVesting *big.Int, _duration *big.Int) (*big.Int, error) {
	return _XSilo.Contract.GetAmountInByVestingDuration(&_XSilo.CallOpts, _xSiloAfterVesting, _duration)
}

// GetAmountInByVestingDuration is a free data retrieval call binding the contract method 0xb2292530.
//
// Solidity: function getAmountInByVestingDuration(uint256 _xSiloAfterVesting, uint256 _duration) view returns(uint256 xSiloAmountIn)
func (_XSilo *XSiloCallerSession) GetAmountInByVestingDuration(_xSiloAfterVesting *big.Int, _duration *big.Int) (*big.Int, error) {
	return _XSilo.Contract.GetAmountInByVestingDuration(&_XSilo.CallOpts, _xSiloAfterVesting, _duration)
}

// GetUserRedeem is a free data retrieval call binding the contract method 0xcc6c5423.
//
// Solidity: function getUserRedeem(address _userAddress, uint256 _redeemIndex) view returns(uint256 currentSiloAmount, uint256 xSiloAmount, uint256 siloAmountAfterVesting, uint256 endTime)
func (_XSilo *XSiloCaller) GetUserRedeem(opts *bind.CallOpts, _userAddress common.Address, _redeemIndex *big.Int) (struct {
	CurrentSiloAmount      *big.Int
	XSiloAmount            *big.Int
	SiloAmountAfterVesting *big.Int
	EndTime                *big.Int
}, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "getUserRedeem", _userAddress, _redeemIndex)

	outstruct := new(struct {
		CurrentSiloAmount      *big.Int
		XSiloAmount            *big.Int
		SiloAmountAfterVesting *big.Int
		EndTime                *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.CurrentSiloAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.XSiloAmount = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.SiloAmountAfterVesting = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.EndTime = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetUserRedeem is a free data retrieval call binding the contract method 0xcc6c5423.
//
// Solidity: function getUserRedeem(address _userAddress, uint256 _redeemIndex) view returns(uint256 currentSiloAmount, uint256 xSiloAmount, uint256 siloAmountAfterVesting, uint256 endTime)
func (_XSilo *XSiloSession) GetUserRedeem(_userAddress common.Address, _redeemIndex *big.Int) (struct {
	CurrentSiloAmount      *big.Int
	XSiloAmount            *big.Int
	SiloAmountAfterVesting *big.Int
	EndTime                *big.Int
}, error) {
	return _XSilo.Contract.GetUserRedeem(&_XSilo.CallOpts, _userAddress, _redeemIndex)
}

// GetUserRedeem is a free data retrieval call binding the contract method 0xcc6c5423.
//
// Solidity: function getUserRedeem(address _userAddress, uint256 _redeemIndex) view returns(uint256 currentSiloAmount, uint256 xSiloAmount, uint256 siloAmountAfterVesting, uint256 endTime)
func (_XSilo *XSiloCallerSession) GetUserRedeem(_userAddress common.Address, _redeemIndex *big.Int) (struct {
	CurrentSiloAmount      *big.Int
	XSiloAmount            *big.Int
	SiloAmountAfterVesting *big.Int
	EndTime                *big.Int
}, error) {
	return _XSilo.Contract.GetUserRedeem(&_XSilo.CallOpts, _userAddress, _redeemIndex)
}

// GetUserRedeemsBalance is a free data retrieval call binding the contract method 0x6b5ab9bf.
//
// Solidity: function getUserRedeemsBalance(address _userAddress) view returns(uint256 redeemingSiloAmount)
func (_XSilo *XSiloCaller) GetUserRedeemsBalance(opts *bind.CallOpts, _userAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "getUserRedeemsBalance", _userAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUserRedeemsBalance is a free data retrieval call binding the contract method 0x6b5ab9bf.
//
// Solidity: function getUserRedeemsBalance(address _userAddress) view returns(uint256 redeemingSiloAmount)
func (_XSilo *XSiloSession) GetUserRedeemsBalance(_userAddress common.Address) (*big.Int, error) {
	return _XSilo.Contract.GetUserRedeemsBalance(&_XSilo.CallOpts, _userAddress)
}

// GetUserRedeemsBalance is a free data retrieval call binding the contract method 0x6b5ab9bf.
//
// Solidity: function getUserRedeemsBalance(address _userAddress) view returns(uint256 redeemingSiloAmount)
func (_XSilo *XSiloCallerSession) GetUserRedeemsBalance(_userAddress common.Address) (*big.Int, error) {
	return _XSilo.Contract.GetUserRedeemsBalance(&_XSilo.CallOpts, _userAddress)
}

// GetUserRedeemsLength is a free data retrieval call binding the contract method 0xb90c2b52.
//
// Solidity: function getUserRedeemsLength(address _userAddress) view returns(uint256)
func (_XSilo *XSiloCaller) GetUserRedeemsLength(opts *bind.CallOpts, _userAddress common.Address) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "getUserRedeemsLength", _userAddress)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetUserRedeemsLength is a free data retrieval call binding the contract method 0xb90c2b52.
//
// Solidity: function getUserRedeemsLength(address _userAddress) view returns(uint256)
func (_XSilo *XSiloSession) GetUserRedeemsLength(_userAddress common.Address) (*big.Int, error) {
	return _XSilo.Contract.GetUserRedeemsLength(&_XSilo.CallOpts, _userAddress)
}

// GetUserRedeemsLength is a free data retrieval call binding the contract method 0xb90c2b52.
//
// Solidity: function getUserRedeemsLength(address _userAddress) view returns(uint256)
func (_XSilo *XSiloCallerSession) GetUserRedeemsLength(_userAddress common.Address) (*big.Int, error) {
	return _XSilo.Contract.GetUserRedeemsLength(&_XSilo.CallOpts, _userAddress)
}

// GetXAmountByVestingDuration is a free data retrieval call binding the contract method 0x55f5e5f5.
//
// Solidity: function getXAmountByVestingDuration(uint256 _xSiloAmount, uint256 _duration) view returns(uint256 xSiloAfterVesting)
func (_XSilo *XSiloCaller) GetXAmountByVestingDuration(opts *bind.CallOpts, _xSiloAmount *big.Int, _duration *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "getXAmountByVestingDuration", _xSiloAmount, _duration)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetXAmountByVestingDuration is a free data retrieval call binding the contract method 0x55f5e5f5.
//
// Solidity: function getXAmountByVestingDuration(uint256 _xSiloAmount, uint256 _duration) view returns(uint256 xSiloAfterVesting)
func (_XSilo *XSiloSession) GetXAmountByVestingDuration(_xSiloAmount *big.Int, _duration *big.Int) (*big.Int, error) {
	return _XSilo.Contract.GetXAmountByVestingDuration(&_XSilo.CallOpts, _xSiloAmount, _duration)
}

// GetXAmountByVestingDuration is a free data retrieval call binding the contract method 0x55f5e5f5.
//
// Solidity: function getXAmountByVestingDuration(uint256 _xSiloAmount, uint256 _duration) view returns(uint256 xSiloAfterVesting)
func (_XSilo *XSiloCallerSession) GetXAmountByVestingDuration(_xSiloAmount *big.Int, _duration *big.Int) (*big.Int, error) {
	return _XSilo.Contract.GetXAmountByVestingDuration(&_XSilo.CallOpts, _xSiloAmount, _duration)
}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_XSilo *XSiloCaller) MaxDeposit(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "maxDeposit", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_XSilo *XSiloSession) MaxDeposit(arg0 common.Address) (*big.Int, error) {
	return _XSilo.Contract.MaxDeposit(&_XSilo.CallOpts, arg0)
}

// MaxDeposit is a free data retrieval call binding the contract method 0x402d267d.
//
// Solidity: function maxDeposit(address ) view returns(uint256)
func (_XSilo *XSiloCallerSession) MaxDeposit(arg0 common.Address) (*big.Int, error) {
	return _XSilo.Contract.MaxDeposit(&_XSilo.CallOpts, arg0)
}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_XSilo *XSiloCaller) MaxMint(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "maxMint", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_XSilo *XSiloSession) MaxMint(arg0 common.Address) (*big.Int, error) {
	return _XSilo.Contract.MaxMint(&_XSilo.CallOpts, arg0)
}

// MaxMint is a free data retrieval call binding the contract method 0xc63d75b6.
//
// Solidity: function maxMint(address ) view returns(uint256)
func (_XSilo *XSiloCallerSession) MaxMint(arg0 common.Address) (*big.Int, error) {
	return _XSilo.Contract.MaxMint(&_XSilo.CallOpts, arg0)
}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address _owner) view returns(uint256 shares)
func (_XSilo *XSiloCaller) MaxRedeem(opts *bind.CallOpts, _owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "maxRedeem", _owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address _owner) view returns(uint256 shares)
func (_XSilo *XSiloSession) MaxRedeem(_owner common.Address) (*big.Int, error) {
	return _XSilo.Contract.MaxRedeem(&_XSilo.CallOpts, _owner)
}

// MaxRedeem is a free data retrieval call binding the contract method 0xd905777e.
//
// Solidity: function maxRedeem(address _owner) view returns(uint256 shares)
func (_XSilo *XSiloCallerSession) MaxRedeem(_owner common.Address) (*big.Int, error) {
	return _XSilo.Contract.MaxRedeem(&_XSilo.CallOpts, _owner)
}

// MaxRedeemDuration is a free data retrieval call binding the contract method 0xe9ed87f8.
//
// Solidity: function maxRedeemDuration() view returns(uint256)
func (_XSilo *XSiloCaller) MaxRedeemDuration(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "maxRedeemDuration")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxRedeemDuration is a free data retrieval call binding the contract method 0xe9ed87f8.
//
// Solidity: function maxRedeemDuration() view returns(uint256)
func (_XSilo *XSiloSession) MaxRedeemDuration() (*big.Int, error) {
	return _XSilo.Contract.MaxRedeemDuration(&_XSilo.CallOpts)
}

// MaxRedeemDuration is a free data retrieval call binding the contract method 0xe9ed87f8.
//
// Solidity: function maxRedeemDuration() view returns(uint256)
func (_XSilo *XSiloCallerSession) MaxRedeemDuration() (*big.Int, error) {
	return _XSilo.Contract.MaxRedeemDuration(&_XSilo.CallOpts)
}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address _owner) view returns(uint256 assets)
func (_XSilo *XSiloCaller) MaxWithdraw(opts *bind.CallOpts, _owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "maxWithdraw", _owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address _owner) view returns(uint256 assets)
func (_XSilo *XSiloSession) MaxWithdraw(_owner common.Address) (*big.Int, error) {
	return _XSilo.Contract.MaxWithdraw(&_XSilo.CallOpts, _owner)
}

// MaxWithdraw is a free data retrieval call binding the contract method 0xce96cb77.
//
// Solidity: function maxWithdraw(address _owner) view returns(uint256 assets)
func (_XSilo *XSiloCallerSession) MaxWithdraw(_owner common.Address) (*big.Int, error) {
	return _XSilo.Contract.MaxWithdraw(&_XSilo.CallOpts, _owner)
}

// MinRedeemDuration is a free data retrieval call binding the contract method 0xc4b10766.
//
// Solidity: function minRedeemDuration() view returns(uint256)
func (_XSilo *XSiloCaller) MinRedeemDuration(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "minRedeemDuration")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinRedeemDuration is a free data retrieval call binding the contract method 0xc4b10766.
//
// Solidity: function minRedeemDuration() view returns(uint256)
func (_XSilo *XSiloSession) MinRedeemDuration() (*big.Int, error) {
	return _XSilo.Contract.MinRedeemDuration(&_XSilo.CallOpts)
}

// MinRedeemDuration is a free data retrieval call binding the contract method 0xc4b10766.
//
// Solidity: function minRedeemDuration() view returns(uint256)
func (_XSilo *XSiloCallerSession) MinRedeemDuration() (*big.Int, error) {
	return _XSilo.Contract.MinRedeemDuration(&_XSilo.CallOpts)
}

// MinRedeemRatio is a free data retrieval call binding the contract method 0x1c352679.
//
// Solidity: function minRedeemRatio() view returns(uint256)
func (_XSilo *XSiloCaller) MinRedeemRatio(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "minRedeemRatio")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinRedeemRatio is a free data retrieval call binding the contract method 0x1c352679.
//
// Solidity: function minRedeemRatio() view returns(uint256)
func (_XSilo *XSiloSession) MinRedeemRatio() (*big.Int, error) {
	return _XSilo.Contract.MinRedeemRatio(&_XSilo.CallOpts)
}

// MinRedeemRatio is a free data retrieval call binding the contract method 0x1c352679.
//
// Solidity: function minRedeemRatio() view returns(uint256)
func (_XSilo *XSiloCallerSession) MinRedeemRatio() (*big.Int, error) {
	return _XSilo.Contract.MinRedeemRatio(&_XSilo.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_XSilo *XSiloCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_XSilo *XSiloSession) Name() (string, error) {
	return _XSilo.Contract.Name(&_XSilo.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_XSilo *XSiloCallerSession) Name() (string, error) {
	return _XSilo.Contract.Name(&_XSilo.CallOpts)
}

// NotificationReceiver is a free data retrieval call binding the contract method 0xa6b0d7d9.
//
// Solidity: function notificationReceiver() view returns(address)
func (_XSilo *XSiloCaller) NotificationReceiver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "notificationReceiver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NotificationReceiver is a free data retrieval call binding the contract method 0xa6b0d7d9.
//
// Solidity: function notificationReceiver() view returns(address)
func (_XSilo *XSiloSession) NotificationReceiver() (common.Address, error) {
	return _XSilo.Contract.NotificationReceiver(&_XSilo.CallOpts)
}

// NotificationReceiver is a free data retrieval call binding the contract method 0xa6b0d7d9.
//
// Solidity: function notificationReceiver() view returns(address)
func (_XSilo *XSiloCallerSession) NotificationReceiver() (common.Address, error) {
	return _XSilo.Contract.NotificationReceiver(&_XSilo.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_XSilo *XSiloCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_XSilo *XSiloSession) Owner() (common.Address, error) {
	return _XSilo.Contract.Owner(&_XSilo.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_XSilo *XSiloCallerSession) Owner() (common.Address, error) {
	return _XSilo.Contract.Owner(&_XSilo.CallOpts)
}

// PendingLockedSilo is a free data retrieval call binding the contract method 0xefe33f45.
//
// Solidity: function pendingLockedSilo() view returns(uint256)
func (_XSilo *XSiloCaller) PendingLockedSilo(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "pendingLockedSilo")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PendingLockedSilo is a free data retrieval call binding the contract method 0xefe33f45.
//
// Solidity: function pendingLockedSilo() view returns(uint256)
func (_XSilo *XSiloSession) PendingLockedSilo() (*big.Int, error) {
	return _XSilo.Contract.PendingLockedSilo(&_XSilo.CallOpts)
}

// PendingLockedSilo is a free data retrieval call binding the contract method 0xefe33f45.
//
// Solidity: function pendingLockedSilo() view returns(uint256)
func (_XSilo *XSiloCallerSession) PendingLockedSilo() (*big.Int, error) {
	return _XSilo.Contract.PendingLockedSilo(&_XSilo.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_XSilo *XSiloCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_XSilo *XSiloSession) PendingOwner() (common.Address, error) {
	return _XSilo.Contract.PendingOwner(&_XSilo.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_XSilo *XSiloCallerSession) PendingOwner() (common.Address, error) {
	return _XSilo.Contract.PendingOwner(&_XSilo.CallOpts)
}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_XSilo *XSiloCaller) PreviewDeposit(opts *bind.CallOpts, assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "previewDeposit", assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_XSilo *XSiloSession) PreviewDeposit(assets *big.Int) (*big.Int, error) {
	return _XSilo.Contract.PreviewDeposit(&_XSilo.CallOpts, assets)
}

// PreviewDeposit is a free data retrieval call binding the contract method 0xef8b30f7.
//
// Solidity: function previewDeposit(uint256 assets) view returns(uint256)
func (_XSilo *XSiloCallerSession) PreviewDeposit(assets *big.Int) (*big.Int, error) {
	return _XSilo.Contract.PreviewDeposit(&_XSilo.CallOpts, assets)
}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_XSilo *XSiloCaller) PreviewMint(opts *bind.CallOpts, shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "previewMint", shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_XSilo *XSiloSession) PreviewMint(shares *big.Int) (*big.Int, error) {
	return _XSilo.Contract.PreviewMint(&_XSilo.CallOpts, shares)
}

// PreviewMint is a free data retrieval call binding the contract method 0xb3d7f6b9.
//
// Solidity: function previewMint(uint256 shares) view returns(uint256)
func (_XSilo *XSiloCallerSession) PreviewMint(shares *big.Int) (*big.Int, error) {
	return _XSilo.Contract.PreviewMint(&_XSilo.CallOpts, shares)
}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 _shares) view returns(uint256 assets)
func (_XSilo *XSiloCaller) PreviewRedeem(opts *bind.CallOpts, _shares *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "previewRedeem", _shares)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 _shares) view returns(uint256 assets)
func (_XSilo *XSiloSession) PreviewRedeem(_shares *big.Int) (*big.Int, error) {
	return _XSilo.Contract.PreviewRedeem(&_XSilo.CallOpts, _shares)
}

// PreviewRedeem is a free data retrieval call binding the contract method 0x4cdad506.
//
// Solidity: function previewRedeem(uint256 _shares) view returns(uint256 assets)
func (_XSilo *XSiloCallerSession) PreviewRedeem(_shares *big.Int) (*big.Int, error) {
	return _XSilo.Contract.PreviewRedeem(&_XSilo.CallOpts, _shares)
}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 _assets) view returns(uint256 shares)
func (_XSilo *XSiloCaller) PreviewWithdraw(opts *bind.CallOpts, _assets *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "previewWithdraw", _assets)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 _assets) view returns(uint256 shares)
func (_XSilo *XSiloSession) PreviewWithdraw(_assets *big.Int) (*big.Int, error) {
	return _XSilo.Contract.PreviewWithdraw(&_XSilo.CallOpts, _assets)
}

// PreviewWithdraw is a free data retrieval call binding the contract method 0x0a28a477.
//
// Solidity: function previewWithdraw(uint256 _assets) view returns(uint256 shares)
func (_XSilo *XSiloCallerSession) PreviewWithdraw(_assets *big.Int) (*big.Int, error) {
	return _XSilo.Contract.PreviewWithdraw(&_XSilo.CallOpts, _assets)
}

// Stream is a free data retrieval call binding the contract method 0x6f2a6791.
//
// Solidity: function stream() view returns(address)
func (_XSilo *XSiloCaller) Stream(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "stream")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Stream is a free data retrieval call binding the contract method 0x6f2a6791.
//
// Solidity: function stream() view returns(address)
func (_XSilo *XSiloSession) Stream() (common.Address, error) {
	return _XSilo.Contract.Stream(&_XSilo.CallOpts)
}

// Stream is a free data retrieval call binding the contract method 0x6f2a6791.
//
// Solidity: function stream() view returns(address)
func (_XSilo *XSiloCallerSession) Stream() (common.Address, error) {
	return _XSilo.Contract.Stream(&_XSilo.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_XSilo *XSiloCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_XSilo *XSiloSession) Symbol() (string, error) {
	return _XSilo.Contract.Symbol(&_XSilo.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_XSilo *XSiloCallerSession) Symbol() (string, error) {
	return _XSilo.Contract.Symbol(&_XSilo.CallOpts)
}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256 total)
func (_XSilo *XSiloCaller) TotalAssets(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "totalAssets")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256 total)
func (_XSilo *XSiloSession) TotalAssets() (*big.Int, error) {
	return _XSilo.Contract.TotalAssets(&_XSilo.CallOpts)
}

// TotalAssets is a free data retrieval call binding the contract method 0x01e1d114.
//
// Solidity: function totalAssets() view returns(uint256 total)
func (_XSilo *XSiloCallerSession) TotalAssets() (*big.Int, error) {
	return _XSilo.Contract.TotalAssets(&_XSilo.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_XSilo *XSiloCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_XSilo *XSiloSession) TotalSupply() (*big.Int, error) {
	return _XSilo.Contract.TotalSupply(&_XSilo.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_XSilo *XSiloCallerSession) TotalSupply() (*big.Int, error) {
	return _XSilo.Contract.TotalSupply(&_XSilo.CallOpts)
}

// UserRedeems is a free data retrieval call binding the contract method 0x8d18e24b.
//
// Solidity: function userRedeems(address _user) view returns((uint256,uint256,uint256,uint256)[])
func (_XSilo *XSiloCaller) UserRedeems(opts *bind.CallOpts, _user common.Address) ([]IXRedeemPolicyRedeemInfo, error) {
	var out []interface{}
	err := _XSilo.contract.Call(opts, &out, "userRedeems", _user)

	if err != nil {
		return *new([]IXRedeemPolicyRedeemInfo), err
	}

	out0 := *abi.ConvertType(out[0], new([]IXRedeemPolicyRedeemInfo)).(*[]IXRedeemPolicyRedeemInfo)

	return out0, err

}

// UserRedeems is a free data retrieval call binding the contract method 0x8d18e24b.
//
// Solidity: function userRedeems(address _user) view returns((uint256,uint256,uint256,uint256)[])
func (_XSilo *XSiloSession) UserRedeems(_user common.Address) ([]IXRedeemPolicyRedeemInfo, error) {
	return _XSilo.Contract.UserRedeems(&_XSilo.CallOpts, _user)
}

// UserRedeems is a free data retrieval call binding the contract method 0x8d18e24b.
//
// Solidity: function userRedeems(address _user) view returns((uint256,uint256,uint256,uint256)[])
func (_XSilo *XSiloCallerSession) UserRedeems(_user common.Address) ([]IXRedeemPolicyRedeemInfo, error) {
	return _XSilo.Contract.UserRedeems(&_XSilo.CallOpts, _user)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_XSilo *XSiloTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_XSilo *XSiloSession) AcceptOwnership() (*types.Transaction, error) {
	return _XSilo.Contract.AcceptOwnership(&_XSilo.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_XSilo *XSiloTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _XSilo.Contract.AcceptOwnership(&_XSilo.TransactOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_XSilo *XSiloTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_XSilo *XSiloSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.Approve(&_XSilo.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_XSilo *XSiloTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.Approve(&_XSilo.TransactOpts, spender, value)
}

// CancelRedeem is a paid mutator transaction binding the contract method 0x539ffb77.
//
// Solidity: function cancelRedeem(uint256 _redeemIndex) returns()
func (_XSilo *XSiloTransactor) CancelRedeem(opts *bind.TransactOpts, _redeemIndex *big.Int) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "cancelRedeem", _redeemIndex)
}

// CancelRedeem is a paid mutator transaction binding the contract method 0x539ffb77.
//
// Solidity: function cancelRedeem(uint256 _redeemIndex) returns()
func (_XSilo *XSiloSession) CancelRedeem(_redeemIndex *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.CancelRedeem(&_XSilo.TransactOpts, _redeemIndex)
}

// CancelRedeem is a paid mutator transaction binding the contract method 0x539ffb77.
//
// Solidity: function cancelRedeem(uint256 _redeemIndex) returns()
func (_XSilo *XSiloTransactorSession) CancelRedeem(_redeemIndex *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.CancelRedeem(&_XSilo.TransactOpts, _redeemIndex)
}

// Deposit is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 _assets, address _receiver) returns(uint256 shares)
func (_XSilo *XSiloTransactor) Deposit(opts *bind.TransactOpts, _assets *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "deposit", _assets, _receiver)
}

// Deposit is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 _assets, address _receiver) returns(uint256 shares)
func (_XSilo *XSiloSession) Deposit(_assets *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.Deposit(&_XSilo.TransactOpts, _assets, _receiver)
}

// Deposit is a paid mutator transaction binding the contract method 0x6e553f65.
//
// Solidity: function deposit(uint256 _assets, address _receiver) returns(uint256 shares)
func (_XSilo *XSiloTransactorSession) Deposit(_assets *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.Deposit(&_XSilo.TransactOpts, _assets, _receiver)
}

// FinalizeRedeem is a paid mutator transaction binding the contract method 0xaff6cbf1.
//
// Solidity: function finalizeRedeem(uint256 redeemIndex) returns()
func (_XSilo *XSiloTransactor) FinalizeRedeem(opts *bind.TransactOpts, redeemIndex *big.Int) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "finalizeRedeem", redeemIndex)
}

// FinalizeRedeem is a paid mutator transaction binding the contract method 0xaff6cbf1.
//
// Solidity: function finalizeRedeem(uint256 redeemIndex) returns()
func (_XSilo *XSiloSession) FinalizeRedeem(redeemIndex *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.FinalizeRedeem(&_XSilo.TransactOpts, redeemIndex)
}

// FinalizeRedeem is a paid mutator transaction binding the contract method 0xaff6cbf1.
//
// Solidity: function finalizeRedeem(uint256 redeemIndex) returns()
func (_XSilo *XSiloTransactorSession) FinalizeRedeem(redeemIndex *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.FinalizeRedeem(&_XSilo.TransactOpts, redeemIndex)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 _shares, address _receiver) returns(uint256 assets)
func (_XSilo *XSiloTransactor) Mint(opts *bind.TransactOpts, _shares *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "mint", _shares, _receiver)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 _shares, address _receiver) returns(uint256 assets)
func (_XSilo *XSiloSession) Mint(_shares *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.Mint(&_XSilo.TransactOpts, _shares, _receiver)
}

// Mint is a paid mutator transaction binding the contract method 0x94bf804d.
//
// Solidity: function mint(uint256 _shares, address _receiver) returns(uint256 assets)
func (_XSilo *XSiloTransactorSession) Mint(_shares *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.Mint(&_XSilo.TransactOpts, _shares, _receiver)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 _shares, address _receiver, address _owner) returns(uint256 assets)
func (_XSilo *XSiloTransactor) Redeem(opts *bind.TransactOpts, _shares *big.Int, _receiver common.Address, _owner common.Address) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "redeem", _shares, _receiver, _owner)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 _shares, address _receiver, address _owner) returns(uint256 assets)
func (_XSilo *XSiloSession) Redeem(_shares *big.Int, _receiver common.Address, _owner common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.Redeem(&_XSilo.TransactOpts, _shares, _receiver, _owner)
}

// Redeem is a paid mutator transaction binding the contract method 0xba087652.
//
// Solidity: function redeem(uint256 _shares, address _receiver, address _owner) returns(uint256 assets)
func (_XSilo *XSiloTransactorSession) Redeem(_shares *big.Int, _receiver common.Address, _owner common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.Redeem(&_XSilo.TransactOpts, _shares, _receiver, _owner)
}

// RedeemSilo is a paid mutator transaction binding the contract method 0xa7393788.
//
// Solidity: function redeemSilo(uint256 _xSiloAmountToBurn, uint256 _duration) returns(uint256 siloAmountAfterVesting)
func (_XSilo *XSiloTransactor) RedeemSilo(opts *bind.TransactOpts, _xSiloAmountToBurn *big.Int, _duration *big.Int) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "redeemSilo", _xSiloAmountToBurn, _duration)
}

// RedeemSilo is a paid mutator transaction binding the contract method 0xa7393788.
//
// Solidity: function redeemSilo(uint256 _xSiloAmountToBurn, uint256 _duration) returns(uint256 siloAmountAfterVesting)
func (_XSilo *XSiloSession) RedeemSilo(_xSiloAmountToBurn *big.Int, _duration *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.RedeemSilo(&_XSilo.TransactOpts, _xSiloAmountToBurn, _duration)
}

// RedeemSilo is a paid mutator transaction binding the contract method 0xa7393788.
//
// Solidity: function redeemSilo(uint256 _xSiloAmountToBurn, uint256 _duration) returns(uint256 siloAmountAfterVesting)
func (_XSilo *XSiloTransactorSession) RedeemSilo(_xSiloAmountToBurn *big.Int, _duration *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.RedeemSilo(&_XSilo.TransactOpts, _xSiloAmountToBurn, _duration)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_XSilo *XSiloTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_XSilo *XSiloSession) RenounceOwnership() (*types.Transaction, error) {
	return _XSilo.Contract.RenounceOwnership(&_XSilo.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_XSilo *XSiloTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _XSilo.Contract.RenounceOwnership(&_XSilo.TransactOpts)
}

// SetNotificationReceiver is a paid mutator transaction binding the contract method 0x90e3d13a.
//
// Solidity: function setNotificationReceiver(address _notificationReceiver, bool _allProgramsStopped) returns()
func (_XSilo *XSiloTransactor) SetNotificationReceiver(opts *bind.TransactOpts, _notificationReceiver common.Address, _allProgramsStopped bool) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "setNotificationReceiver", _notificationReceiver, _allProgramsStopped)
}

// SetNotificationReceiver is a paid mutator transaction binding the contract method 0x90e3d13a.
//
// Solidity: function setNotificationReceiver(address _notificationReceiver, bool _allProgramsStopped) returns()
func (_XSilo *XSiloSession) SetNotificationReceiver(_notificationReceiver common.Address, _allProgramsStopped bool) (*types.Transaction, error) {
	return _XSilo.Contract.SetNotificationReceiver(&_XSilo.TransactOpts, _notificationReceiver, _allProgramsStopped)
}

// SetNotificationReceiver is a paid mutator transaction binding the contract method 0x90e3d13a.
//
// Solidity: function setNotificationReceiver(address _notificationReceiver, bool _allProgramsStopped) returns()
func (_XSilo *XSiloTransactorSession) SetNotificationReceiver(_notificationReceiver common.Address, _allProgramsStopped bool) (*types.Transaction, error) {
	return _XSilo.Contract.SetNotificationReceiver(&_XSilo.TransactOpts, _notificationReceiver, _allProgramsStopped)
}

// SetStream is a paid mutator transaction binding the contract method 0xe025494c.
//
// Solidity: function setStream(address _stream) returns()
func (_XSilo *XSiloTransactor) SetStream(opts *bind.TransactOpts, _stream common.Address) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "setStream", _stream)
}

// SetStream is a paid mutator transaction binding the contract method 0xe025494c.
//
// Solidity: function setStream(address _stream) returns()
func (_XSilo *XSiloSession) SetStream(_stream common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.SetStream(&_XSilo.TransactOpts, _stream)
}

// SetStream is a paid mutator transaction binding the contract method 0xe025494c.
//
// Solidity: function setStream(address _stream) returns()
func (_XSilo *XSiloTransactorSession) SetStream(_stream common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.SetStream(&_XSilo.TransactOpts, _stream)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _value) returns(bool)
func (_XSilo *XSiloTransactor) Transfer(opts *bind.TransactOpts, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "transfer", _to, _value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _value) returns(bool)
func (_XSilo *XSiloSession) Transfer(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.Transfer(&_XSilo.TransactOpts, _to, _value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address _to, uint256 _value) returns(bool)
func (_XSilo *XSiloTransactorSession) Transfer(_to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.Transfer(&_XSilo.TransactOpts, _to, _value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _value) returns(bool)
func (_XSilo *XSiloTransactor) TransferFrom(opts *bind.TransactOpts, _from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "transferFrom", _from, _to, _value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _value) returns(bool)
func (_XSilo *XSiloSession) TransferFrom(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.TransferFrom(&_XSilo.TransactOpts, _from, _to, _value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address _from, address _to, uint256 _value) returns(bool)
func (_XSilo *XSiloTransactorSession) TransferFrom(_from common.Address, _to common.Address, _value *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.TransferFrom(&_XSilo.TransactOpts, _from, _to, _value)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_XSilo *XSiloTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_XSilo *XSiloSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.TransferOwnership(&_XSilo.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_XSilo *XSiloTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.TransferOwnership(&_XSilo.TransactOpts, newOwner)
}

// UpdateRedeemSettings is a paid mutator transaction binding the contract method 0x355e3f47.
//
// Solidity: function updateRedeemSettings(uint256 _minRedeemRatio, uint256 _minRedeemDuration, uint256 _maxRedeemDuration) returns()
func (_XSilo *XSiloTransactor) UpdateRedeemSettings(opts *bind.TransactOpts, _minRedeemRatio *big.Int, _minRedeemDuration *big.Int, _maxRedeemDuration *big.Int) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "updateRedeemSettings", _minRedeemRatio, _minRedeemDuration, _maxRedeemDuration)
}

// UpdateRedeemSettings is a paid mutator transaction binding the contract method 0x355e3f47.
//
// Solidity: function updateRedeemSettings(uint256 _minRedeemRatio, uint256 _minRedeemDuration, uint256 _maxRedeemDuration) returns()
func (_XSilo *XSiloSession) UpdateRedeemSettings(_minRedeemRatio *big.Int, _minRedeemDuration *big.Int, _maxRedeemDuration *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.UpdateRedeemSettings(&_XSilo.TransactOpts, _minRedeemRatio, _minRedeemDuration, _maxRedeemDuration)
}

// UpdateRedeemSettings is a paid mutator transaction binding the contract method 0x355e3f47.
//
// Solidity: function updateRedeemSettings(uint256 _minRedeemRatio, uint256 _minRedeemDuration, uint256 _maxRedeemDuration) returns()
func (_XSilo *XSiloTransactorSession) UpdateRedeemSettings(_minRedeemRatio *big.Int, _minRedeemDuration *big.Int, _maxRedeemDuration *big.Int) (*types.Transaction, error) {
	return _XSilo.Contract.UpdateRedeemSettings(&_XSilo.TransactOpts, _minRedeemRatio, _minRedeemDuration, _maxRedeemDuration)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 _assets, address _receiver, address _owner) returns(uint256 shares)
func (_XSilo *XSiloTransactor) Withdraw(opts *bind.TransactOpts, _assets *big.Int, _receiver common.Address, _owner common.Address) (*types.Transaction, error) {
	return _XSilo.contract.Transact(opts, "withdraw", _assets, _receiver, _owner)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 _assets, address _receiver, address _owner) returns(uint256 shares)
func (_XSilo *XSiloSession) Withdraw(_assets *big.Int, _receiver common.Address, _owner common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.Withdraw(&_XSilo.TransactOpts, _assets, _receiver, _owner)
}

// Withdraw is a paid mutator transaction binding the contract method 0xb460af94.
//
// Solidity: function withdraw(uint256 _assets, address _receiver, address _owner) returns(uint256 shares)
func (_XSilo *XSiloTransactorSession) Withdraw(_assets *big.Int, _receiver common.Address, _owner common.Address) (*types.Transaction, error) {
	return _XSilo.Contract.Withdraw(&_XSilo.TransactOpts, _assets, _receiver, _owner)
}

// XSiloApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the XSilo contract.
type XSiloApprovalIterator struct {
	Event *XSiloApproval // Event containing the contract specifics and raw log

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
func (it *XSiloApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloApproval)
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
		it.Event = new(XSiloApproval)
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
func (it *XSiloApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloApproval represents a Approval event raised by the XSilo contract.
type XSiloApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_XSilo *XSiloFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*XSiloApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &XSiloApprovalIterator{contract: _XSilo.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_XSilo *XSiloFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *XSiloApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloApproval)
				if err := _XSilo.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_XSilo *XSiloFilterer) ParseApproval(log types.Log) (*XSiloApproval, error) {
	event := new(XSiloApproval)
	if err := _XSilo.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloCancelRedeemIterator is returned from FilterCancelRedeem and is used to iterate over the raw logs and unpacked data for CancelRedeem events raised by the XSilo contract.
type XSiloCancelRedeemIterator struct {
	Event *XSiloCancelRedeem // Event containing the contract specifics and raw log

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
func (it *XSiloCancelRedeemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloCancelRedeem)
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
		it.Event = new(XSiloCancelRedeem)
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
func (it *XSiloCancelRedeemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloCancelRedeemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloCancelRedeem represents a CancelRedeem event raised by the XSilo contract.
type XSiloCancelRedeem struct {
	UserAddress        common.Address
	SiloAmountRestored *big.Int
	XSiloMinted        *big.Int
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterCancelRedeem is a free log retrieval operation binding the contract event 0x24d0485fd6d140767f954cdbbd96c3e68366e93b31a6d2c3b1c1f3a09111aa1f.
//
// Solidity: event CancelRedeem(address indexed userAddress, uint256 siloAmountRestored, uint256 xSiloMinted)
func (_XSilo *XSiloFilterer) FilterCancelRedeem(opts *bind.FilterOpts, userAddress []common.Address) (*XSiloCancelRedeemIterator, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "CancelRedeem", userAddressRule)
	if err != nil {
		return nil, err
	}
	return &XSiloCancelRedeemIterator{contract: _XSilo.contract, event: "CancelRedeem", logs: logs, sub: sub}, nil
}

// WatchCancelRedeem is a free log subscription operation binding the contract event 0x24d0485fd6d140767f954cdbbd96c3e68366e93b31a6d2c3b1c1f3a09111aa1f.
//
// Solidity: event CancelRedeem(address indexed userAddress, uint256 siloAmountRestored, uint256 xSiloMinted)
func (_XSilo *XSiloFilterer) WatchCancelRedeem(opts *bind.WatchOpts, sink chan<- *XSiloCancelRedeem, userAddress []common.Address) (event.Subscription, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "CancelRedeem", userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloCancelRedeem)
				if err := _XSilo.contract.UnpackLog(event, "CancelRedeem", log); err != nil {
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

// ParseCancelRedeem is a log parse operation binding the contract event 0x24d0485fd6d140767f954cdbbd96c3e68366e93b31a6d2c3b1c1f3a09111aa1f.
//
// Solidity: event CancelRedeem(address indexed userAddress, uint256 siloAmountRestored, uint256 xSiloMinted)
func (_XSilo *XSiloFilterer) ParseCancelRedeem(log types.Log) (*XSiloCancelRedeem, error) {
	event := new(XSiloCancelRedeem)
	if err := _XSilo.contract.UnpackLog(event, "CancelRedeem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloDepositIterator is returned from FilterDeposit and is used to iterate over the raw logs and unpacked data for Deposit events raised by the XSilo contract.
type XSiloDepositIterator struct {
	Event *XSiloDeposit // Event containing the contract specifics and raw log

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
func (it *XSiloDepositIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloDeposit)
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
		it.Event = new(XSiloDeposit)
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
func (it *XSiloDepositIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloDepositIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloDeposit represents a Deposit event raised by the XSilo contract.
type XSiloDeposit struct {
	Sender common.Address
	Owner  common.Address
	Assets *big.Int
	Shares *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterDeposit is a free log retrieval operation binding the contract event 0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7.
//
// Solidity: event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares)
func (_XSilo *XSiloFilterer) FilterDeposit(opts *bind.FilterOpts, sender []common.Address, owner []common.Address) (*XSiloDepositIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "Deposit", senderRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return &XSiloDepositIterator{contract: _XSilo.contract, event: "Deposit", logs: logs, sub: sub}, nil
}

// WatchDeposit is a free log subscription operation binding the contract event 0xdcbc1c05240f31ff3ad067ef1ee35ce4997762752e3a095284754544f4c709d7.
//
// Solidity: event Deposit(address indexed sender, address indexed owner, uint256 assets, uint256 shares)
func (_XSilo *XSiloFilterer) WatchDeposit(opts *bind.WatchOpts, sink chan<- *XSiloDeposit, sender []common.Address, owner []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "Deposit", senderRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloDeposit)
				if err := _XSilo.contract.UnpackLog(event, "Deposit", log); err != nil {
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
func (_XSilo *XSiloFilterer) ParseDeposit(log types.Log) (*XSiloDeposit, error) {
	event := new(XSiloDeposit)
	if err := _XSilo.contract.UnpackLog(event, "Deposit", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloFinalizeRedeemIterator is returned from FilterFinalizeRedeem and is used to iterate over the raw logs and unpacked data for FinalizeRedeem events raised by the XSilo contract.
type XSiloFinalizeRedeemIterator struct {
	Event *XSiloFinalizeRedeem // Event containing the contract specifics and raw log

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
func (it *XSiloFinalizeRedeemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloFinalizeRedeem)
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
		it.Event = new(XSiloFinalizeRedeem)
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
func (it *XSiloFinalizeRedeemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloFinalizeRedeemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloFinalizeRedeem represents a FinalizeRedeem event raised by the XSilo contract.
type XSiloFinalizeRedeem struct {
	UserAddress  common.Address
	SiloToRedeem *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterFinalizeRedeem is a free log retrieval operation binding the contract event 0x5ce50e978d4886d210e9f361cdd880ccb58b3c003c56643bc849c6522f890b0c.
//
// Solidity: event FinalizeRedeem(address indexed userAddress, uint256 siloToRedeem)
func (_XSilo *XSiloFilterer) FilterFinalizeRedeem(opts *bind.FilterOpts, userAddress []common.Address) (*XSiloFinalizeRedeemIterator, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "FinalizeRedeem", userAddressRule)
	if err != nil {
		return nil, err
	}
	return &XSiloFinalizeRedeemIterator{contract: _XSilo.contract, event: "FinalizeRedeem", logs: logs, sub: sub}, nil
}

// WatchFinalizeRedeem is a free log subscription operation binding the contract event 0x5ce50e978d4886d210e9f361cdd880ccb58b3c003c56643bc849c6522f890b0c.
//
// Solidity: event FinalizeRedeem(address indexed userAddress, uint256 siloToRedeem)
func (_XSilo *XSiloFilterer) WatchFinalizeRedeem(opts *bind.WatchOpts, sink chan<- *XSiloFinalizeRedeem, userAddress []common.Address) (event.Subscription, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "FinalizeRedeem", userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloFinalizeRedeem)
				if err := _XSilo.contract.UnpackLog(event, "FinalizeRedeem", log); err != nil {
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

// ParseFinalizeRedeem is a log parse operation binding the contract event 0x5ce50e978d4886d210e9f361cdd880ccb58b3c003c56643bc849c6522f890b0c.
//
// Solidity: event FinalizeRedeem(address indexed userAddress, uint256 siloToRedeem)
func (_XSilo *XSiloFilterer) ParseFinalizeRedeem(log types.Log) (*XSiloFinalizeRedeem, error) {
	event := new(XSiloFinalizeRedeem)
	if err := _XSilo.contract.UnpackLog(event, "FinalizeRedeem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloNotificationReceiverUpdateIterator is returned from FilterNotificationReceiverUpdate and is used to iterate over the raw logs and unpacked data for NotificationReceiverUpdate events raised by the XSilo contract.
type XSiloNotificationReceiverUpdateIterator struct {
	Event *XSiloNotificationReceiverUpdate // Event containing the contract specifics and raw log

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
func (it *XSiloNotificationReceiverUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloNotificationReceiverUpdate)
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
		it.Event = new(XSiloNotificationReceiverUpdate)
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
func (it *XSiloNotificationReceiverUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloNotificationReceiverUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloNotificationReceiverUpdate represents a NotificationReceiverUpdate event raised by the XSilo contract.
type XSiloNotificationReceiverUpdate struct {
	NewNotificationReceiver common.Address
	Raw                     types.Log // Blockchain specific contextual infos
}

// FilterNotificationReceiverUpdate is a free log retrieval operation binding the contract event 0x8ac70028cbcdf11017e87b22003359f7577da04d0880c74ae3289a9029bef6a9.
//
// Solidity: event NotificationReceiverUpdate(address indexed newNotificationReceiver)
func (_XSilo *XSiloFilterer) FilterNotificationReceiverUpdate(opts *bind.FilterOpts, newNotificationReceiver []common.Address) (*XSiloNotificationReceiverUpdateIterator, error) {

	var newNotificationReceiverRule []interface{}
	for _, newNotificationReceiverItem := range newNotificationReceiver {
		newNotificationReceiverRule = append(newNotificationReceiverRule, newNotificationReceiverItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "NotificationReceiverUpdate", newNotificationReceiverRule)
	if err != nil {
		return nil, err
	}
	return &XSiloNotificationReceiverUpdateIterator{contract: _XSilo.contract, event: "NotificationReceiverUpdate", logs: logs, sub: sub}, nil
}

// WatchNotificationReceiverUpdate is a free log subscription operation binding the contract event 0x8ac70028cbcdf11017e87b22003359f7577da04d0880c74ae3289a9029bef6a9.
//
// Solidity: event NotificationReceiverUpdate(address indexed newNotificationReceiver)
func (_XSilo *XSiloFilterer) WatchNotificationReceiverUpdate(opts *bind.WatchOpts, sink chan<- *XSiloNotificationReceiverUpdate, newNotificationReceiver []common.Address) (event.Subscription, error) {

	var newNotificationReceiverRule []interface{}
	for _, newNotificationReceiverItem := range newNotificationReceiver {
		newNotificationReceiverRule = append(newNotificationReceiverRule, newNotificationReceiverItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "NotificationReceiverUpdate", newNotificationReceiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloNotificationReceiverUpdate)
				if err := _XSilo.contract.UnpackLog(event, "NotificationReceiverUpdate", log); err != nil {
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

// ParseNotificationReceiverUpdate is a log parse operation binding the contract event 0x8ac70028cbcdf11017e87b22003359f7577da04d0880c74ae3289a9029bef6a9.
//
// Solidity: event NotificationReceiverUpdate(address indexed newNotificationReceiver)
func (_XSilo *XSiloFilterer) ParseNotificationReceiverUpdate(log types.Log) (*XSiloNotificationReceiverUpdate, error) {
	event := new(XSiloNotificationReceiverUpdate)
	if err := _XSilo.contract.UnpackLog(event, "NotificationReceiverUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the XSilo contract.
type XSiloOwnershipTransferStartedIterator struct {
	Event *XSiloOwnershipTransferStarted // Event containing the contract specifics and raw log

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
func (it *XSiloOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloOwnershipTransferStarted)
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
		it.Event = new(XSiloOwnershipTransferStarted)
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
func (it *XSiloOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the XSilo contract.
type XSiloOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_XSilo *XSiloFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*XSiloOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &XSiloOwnershipTransferStartedIterator{contract: _XSilo.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_XSilo *XSiloFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *XSiloOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloOwnershipTransferStarted)
				if err := _XSilo.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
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

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_XSilo *XSiloFilterer) ParseOwnershipTransferStarted(log types.Log) (*XSiloOwnershipTransferStarted, error) {
	event := new(XSiloOwnershipTransferStarted)
	if err := _XSilo.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the XSilo contract.
type XSiloOwnershipTransferredIterator struct {
	Event *XSiloOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *XSiloOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloOwnershipTransferred)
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
		it.Event = new(XSiloOwnershipTransferred)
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
func (it *XSiloOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloOwnershipTransferred represents a OwnershipTransferred event raised by the XSilo contract.
type XSiloOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_XSilo *XSiloFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*XSiloOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &XSiloOwnershipTransferredIterator{contract: _XSilo.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_XSilo *XSiloFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *XSiloOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloOwnershipTransferred)
				if err := _XSilo.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_XSilo *XSiloFilterer) ParseOwnershipTransferred(log types.Log) (*XSiloOwnershipTransferred, error) {
	event := new(XSiloOwnershipTransferred)
	if err := _XSilo.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloStartRedeemIterator is returned from FilterStartRedeem and is used to iterate over the raw logs and unpacked data for StartRedeem events raised by the XSilo contract.
type XSiloStartRedeemIterator struct {
	Event *XSiloStartRedeem // Event containing the contract specifics and raw log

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
func (it *XSiloStartRedeemIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloStartRedeem)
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
		it.Event = new(XSiloStartRedeem)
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
func (it *XSiloStartRedeemIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloStartRedeemIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloStartRedeem represents a StartRedeem event raised by the XSilo contract.
type XSiloStartRedeem struct {
	UserAddress            common.Address
	CurrentSiloAmount      *big.Int
	XSiloToBurn            *big.Int
	SiloAmountAfterVesting *big.Int
	Duration               *big.Int
	Raw                    types.Log // Blockchain specific contextual infos
}

// FilterStartRedeem is a free log retrieval operation binding the contract event 0xf59d172032c72637fb0c7924e9a26fd6d4f91a7d62830fef457c4048c1ff1a34.
//
// Solidity: event StartRedeem(address indexed userAddress, uint256 currentSiloAmount, uint256 xSiloToBurn, uint256 siloAmountAfterVesting, uint256 duration)
func (_XSilo *XSiloFilterer) FilterStartRedeem(opts *bind.FilterOpts, userAddress []common.Address) (*XSiloStartRedeemIterator, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "StartRedeem", userAddressRule)
	if err != nil {
		return nil, err
	}
	return &XSiloStartRedeemIterator{contract: _XSilo.contract, event: "StartRedeem", logs: logs, sub: sub}, nil
}

// WatchStartRedeem is a free log subscription operation binding the contract event 0xf59d172032c72637fb0c7924e9a26fd6d4f91a7d62830fef457c4048c1ff1a34.
//
// Solidity: event StartRedeem(address indexed userAddress, uint256 currentSiloAmount, uint256 xSiloToBurn, uint256 siloAmountAfterVesting, uint256 duration)
func (_XSilo *XSiloFilterer) WatchStartRedeem(opts *bind.WatchOpts, sink chan<- *XSiloStartRedeem, userAddress []common.Address) (event.Subscription, error) {

	var userAddressRule []interface{}
	for _, userAddressItem := range userAddress {
		userAddressRule = append(userAddressRule, userAddressItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "StartRedeem", userAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloStartRedeem)
				if err := _XSilo.contract.UnpackLog(event, "StartRedeem", log); err != nil {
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

// ParseStartRedeem is a log parse operation binding the contract event 0xf59d172032c72637fb0c7924e9a26fd6d4f91a7d62830fef457c4048c1ff1a34.
//
// Solidity: event StartRedeem(address indexed userAddress, uint256 currentSiloAmount, uint256 xSiloToBurn, uint256 siloAmountAfterVesting, uint256 duration)
func (_XSilo *XSiloFilterer) ParseStartRedeem(log types.Log) (*XSiloStartRedeem, error) {
	event := new(XSiloStartRedeem)
	if err := _XSilo.contract.UnpackLog(event, "StartRedeem", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloStreamUpdateIterator is returned from FilterStreamUpdate and is used to iterate over the raw logs and unpacked data for StreamUpdate events raised by the XSilo contract.
type XSiloStreamUpdateIterator struct {
	Event *XSiloStreamUpdate // Event containing the contract specifics and raw log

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
func (it *XSiloStreamUpdateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloStreamUpdate)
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
		it.Event = new(XSiloStreamUpdate)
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
func (it *XSiloStreamUpdateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloStreamUpdateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloStreamUpdate represents a StreamUpdate event raised by the XSilo contract.
type XSiloStreamUpdate struct {
	NewStream common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStreamUpdate is a free log retrieval operation binding the contract event 0xcbbf50d43e4e05c7b7eaf15f2a0ea9205db1caef13cd177bc16e79a02f33a19f.
//
// Solidity: event StreamUpdate(address indexed newStream)
func (_XSilo *XSiloFilterer) FilterStreamUpdate(opts *bind.FilterOpts, newStream []common.Address) (*XSiloStreamUpdateIterator, error) {

	var newStreamRule []interface{}
	for _, newStreamItem := range newStream {
		newStreamRule = append(newStreamRule, newStreamItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "StreamUpdate", newStreamRule)
	if err != nil {
		return nil, err
	}
	return &XSiloStreamUpdateIterator{contract: _XSilo.contract, event: "StreamUpdate", logs: logs, sub: sub}, nil
}

// WatchStreamUpdate is a free log subscription operation binding the contract event 0xcbbf50d43e4e05c7b7eaf15f2a0ea9205db1caef13cd177bc16e79a02f33a19f.
//
// Solidity: event StreamUpdate(address indexed newStream)
func (_XSilo *XSiloFilterer) WatchStreamUpdate(opts *bind.WatchOpts, sink chan<- *XSiloStreamUpdate, newStream []common.Address) (event.Subscription, error) {

	var newStreamRule []interface{}
	for _, newStreamItem := range newStream {
		newStreamRule = append(newStreamRule, newStreamItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "StreamUpdate", newStreamRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloStreamUpdate)
				if err := _XSilo.contract.UnpackLog(event, "StreamUpdate", log); err != nil {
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

// ParseStreamUpdate is a log parse operation binding the contract event 0xcbbf50d43e4e05c7b7eaf15f2a0ea9205db1caef13cd177bc16e79a02f33a19f.
//
// Solidity: event StreamUpdate(address indexed newStream)
func (_XSilo *XSiloFilterer) ParseStreamUpdate(log types.Log) (*XSiloStreamUpdate, error) {
	event := new(XSiloStreamUpdate)
	if err := _XSilo.contract.UnpackLog(event, "StreamUpdate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the XSilo contract.
type XSiloTransferIterator struct {
	Event *XSiloTransfer // Event containing the contract specifics and raw log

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
func (it *XSiloTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloTransfer)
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
		it.Event = new(XSiloTransfer)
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
func (it *XSiloTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloTransfer represents a Transfer event raised by the XSilo contract.
type XSiloTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_XSilo *XSiloFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*XSiloTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &XSiloTransferIterator{contract: _XSilo.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_XSilo *XSiloFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *XSiloTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloTransfer)
				if err := _XSilo.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_XSilo *XSiloFilterer) ParseTransfer(log types.Log) (*XSiloTransfer, error) {
	event := new(XSiloTransfer)
	if err := _XSilo.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloUpdateRedeemSettingsIterator is returned from FilterUpdateRedeemSettings and is used to iterate over the raw logs and unpacked data for UpdateRedeemSettings events raised by the XSilo contract.
type XSiloUpdateRedeemSettingsIterator struct {
	Event *XSiloUpdateRedeemSettings // Event containing the contract specifics and raw log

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
func (it *XSiloUpdateRedeemSettingsIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloUpdateRedeemSettings)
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
		it.Event = new(XSiloUpdateRedeemSettings)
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
func (it *XSiloUpdateRedeemSettingsIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloUpdateRedeemSettingsIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloUpdateRedeemSettings represents a UpdateRedeemSettings event raised by the XSilo contract.
type XSiloUpdateRedeemSettings struct {
	MinRedeemRatio    *big.Int
	MinRedeemDuration *big.Int
	MaxRedeemDuration *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterUpdateRedeemSettings is a free log retrieval operation binding the contract event 0x42bf8a4fb36303c64b3ad5dbfca4ce353ac15f6d786b0cbdfa6de7a04e18040d.
//
// Solidity: event UpdateRedeemSettings(uint256 minRedeemRatio, uint256 minRedeemDuration, uint256 maxRedeemDuration)
func (_XSilo *XSiloFilterer) FilterUpdateRedeemSettings(opts *bind.FilterOpts) (*XSiloUpdateRedeemSettingsIterator, error) {

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "UpdateRedeemSettings")
	if err != nil {
		return nil, err
	}
	return &XSiloUpdateRedeemSettingsIterator{contract: _XSilo.contract, event: "UpdateRedeemSettings", logs: logs, sub: sub}, nil
}

// WatchUpdateRedeemSettings is a free log subscription operation binding the contract event 0x42bf8a4fb36303c64b3ad5dbfca4ce353ac15f6d786b0cbdfa6de7a04e18040d.
//
// Solidity: event UpdateRedeemSettings(uint256 minRedeemRatio, uint256 minRedeemDuration, uint256 maxRedeemDuration)
func (_XSilo *XSiloFilterer) WatchUpdateRedeemSettings(opts *bind.WatchOpts, sink chan<- *XSiloUpdateRedeemSettings) (event.Subscription, error) {

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "UpdateRedeemSettings")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloUpdateRedeemSettings)
				if err := _XSilo.contract.UnpackLog(event, "UpdateRedeemSettings", log); err != nil {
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

// ParseUpdateRedeemSettings is a log parse operation binding the contract event 0x42bf8a4fb36303c64b3ad5dbfca4ce353ac15f6d786b0cbdfa6de7a04e18040d.
//
// Solidity: event UpdateRedeemSettings(uint256 minRedeemRatio, uint256 minRedeemDuration, uint256 maxRedeemDuration)
func (_XSilo *XSiloFilterer) ParseUpdateRedeemSettings(log types.Log) (*XSiloUpdateRedeemSettings, error) {
	event := new(XSiloUpdateRedeemSettings)
	if err := _XSilo.contract.UnpackLog(event, "UpdateRedeemSettings", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// XSiloWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the XSilo contract.
type XSiloWithdrawIterator struct {
	Event *XSiloWithdraw // Event containing the contract specifics and raw log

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
func (it *XSiloWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(XSiloWithdraw)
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
		it.Event = new(XSiloWithdraw)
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
func (it *XSiloWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *XSiloWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// XSiloWithdraw represents a Withdraw event raised by the XSilo contract.
type XSiloWithdraw struct {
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
func (_XSilo *XSiloFilterer) FilterWithdraw(opts *bind.FilterOpts, sender []common.Address, receiver []common.Address, owner []common.Address) (*XSiloWithdrawIterator, error) {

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

	logs, sub, err := _XSilo.contract.FilterLogs(opts, "Withdraw", senderRule, receiverRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return &XSiloWithdrawIterator{contract: _XSilo.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xfbde797d201c681b91056529119e0b02407c7bb96a4a2c75c01fc9667232c8db.
//
// Solidity: event Withdraw(address indexed sender, address indexed receiver, address indexed owner, uint256 assets, uint256 shares)
func (_XSilo *XSiloFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *XSiloWithdraw, sender []common.Address, receiver []common.Address, owner []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _XSilo.contract.WatchLogs(opts, "Withdraw", senderRule, receiverRule, ownerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(XSiloWithdraw)
				if err := _XSilo.contract.UnpackLog(event, "Withdraw", log); err != nil {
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
func (_XSilo *XSiloFilterer) ParseWithdraw(log types.Log) (*XSiloWithdraw, error) {
	event := new(XSiloWithdraw)
	if err := _XSilo.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
