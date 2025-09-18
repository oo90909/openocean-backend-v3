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

// IMinterFeeData is an auto generated low-level Go binding around an user-defined struct.
type IMinterFeeData struct {
	MinMintFee    *big.Int
	Slope0        *big.Int
	Slope1        *big.Int
	MintKinkRatio *big.Int
	BurnKinkRatio *big.Int
	OptimalRatio  *big.Int
}

// CapTokenMetaData contains all meta data concerning the CapToken contract.
var CapTokenMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessDenied\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ECDSAInvalidSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"length\",\"type\":\"uint256\"}],\"name\":\"ECDSAInvalidSignatureLength\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"ECDSAInvalidSignatureS\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"ERC1967InvalidImplementation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ERC1967NonPayable\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"ERC2612ExpiredSignature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"signer\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"ERC2612InvalidSigner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"currentNonce\",\"type\":\"uint256\"}],\"name\":\"InvalidAccountNonce\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidBurnKinkRatio\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidMinMintFee\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidMintKinkRatio\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOptimalRatio\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UUPSUnauthorizedCallContext\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"slot\",\"type\":\"bytes32\"}],\"name\":\"UUPSUnsupportedProxiableUUID\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"EIP712DomainChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"minMintFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"slope0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"slope1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mintKinkRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"burnKinkRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"optimalRatio\",\"type\":\"uint256\"}],\"indexed\":false,\"internalType\":\"structIMinter.FeeData\",\"name\":\"feeData\",\"type\":\"tuple\"}],\"name\":\"SetFeeData\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"redeemFee\",\"type\":\"uint256\"}],\"name\":\"SetRedeemFee\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"whitelisted\",\"type\":\"bool\"}],\"name\":\"SetWhitelist\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"UPGRADE_INTERFACE_VERSION\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"addAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"assets\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"assetList\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"availableBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"}],\"name\":\"borrow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"claimableInterest\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"interest\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"currentUtilizationIndex\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"divestAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eip712Domain\",\"outputs\":[{\"internalType\":\"bytes1\",\"name\":\"fields\",\"type\":\"bytes1\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"version\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"verifyingContract\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"salt\",\"type\":\"bytes32\"},{\"internalType\":\"uint256[]\",\"name\":\"extensions\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"fractionalReserveVault\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"vaultAddress\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fractionalReserveVaults\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"vaultAddresses\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountIn\",\"type\":\"uint256\"}],\"name\":\"getBurnAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"getFeeData\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"minMintFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"slope0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"slope1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mintKinkRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"burnKinkRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"optimalRatio\",\"type\":\"uint256\"}],\"internalType\":\"structIMinter.FeeData\",\"name\":\"feeData\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountIn\",\"type\":\"uint256\"}],\"name\":\"getMintAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"fee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amountIn\",\"type\":\"uint256\"}],\"name\":\"getRedeemAmount\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"fees\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRedeemFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"redeemFee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"_name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"_symbol\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"_accessControl\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_feeAuction\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_oracle\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"_assets\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"_insuranceFund\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"insuranceFund\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"interestReceiver\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"_interestReceiver\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"investAll\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"loaned\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"loanedAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"pauseAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pauseProtocol\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"isPaused\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"realizeInterest\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"_minAmountsOut\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_deadline\",\"type\":\"uint256\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOut\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"removeAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_amount\",\"type\":\"uint256\"}],\"name\":\"repay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_receiver\",\"type\":\"address\"}],\"name\":\"rescueERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"reserve\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"reserveAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"minMintFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"slope0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"slope1\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mintKinkRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"burnKinkRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"optimalRatio\",\"type\":\"uint256\"}],\"internalType\":\"structIMinter.FeeData\",\"name\":\"_feeData\",\"type\":\"tuple\"}],\"name\":\"setFeeData\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_vault\",\"type\":\"address\"}],\"name\":\"setFractionalReserveVault\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_insuranceFund\",\"type\":\"address\"}],\"name\":\"setInsuranceFund\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_redeemFee\",\"type\":\"uint256\"}],\"name\":\"setRedeemFee\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_reserve\",\"type\":\"uint256\"}],\"name\":\"setReserve\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_whitelisted\",\"type\":\"bool\"}],\"name\":\"setWhitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"totalBorrows\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"totalBorrow\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"totalSupplies\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"_totalSupply\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"unpauseAsset\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpauseProtocol\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_asset\",\"type\":\"address\"}],\"name\":\"utilization\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"ratio\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_user\",\"type\":\"address\"}],\"name\":\"whitelisted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"isWhitelisted\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// CapTokenABI is the input ABI used to generate the binding from.
// Deprecated: Use CapTokenMetaData.ABI instead.
var CapTokenABI = CapTokenMetaData.ABI

// CapToken is an auto generated Go binding around an Ethereum contract.
type CapToken struct {
	CapTokenCaller     // Read-only binding to the contract
	CapTokenTransactor // Write-only binding to the contract
	CapTokenFilterer   // Log filterer for contract events
}

// CapTokenCaller is an auto generated read-only Go binding around an Ethereum contract.
type CapTokenCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CapTokenTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CapTokenTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CapTokenFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CapTokenFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CapTokenSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CapTokenSession struct {
	Contract     *CapToken         // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// CapTokenCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CapTokenCallerSession struct {
	Contract *CapTokenCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts   // Call options to use throughout this session
}

// CapTokenTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CapTokenTransactorSession struct {
	Contract     *CapTokenTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts   // Transaction auth options to use throughout this session
}

// CapTokenRaw is an auto generated low-level Go binding around an Ethereum contract.
type CapTokenRaw struct {
	Contract *CapToken // Generic contract binding to access the raw methods on
}

// CapTokenCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CapTokenCallerRaw struct {
	Contract *CapTokenCaller // Generic read-only contract binding to access the raw methods on
}

// CapTokenTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CapTokenTransactorRaw struct {
	Contract *CapTokenTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCapToken creates a new instance of CapToken, bound to a specific deployed contract.
func NewCapToken(address common.Address, backend bind.ContractBackend) (*CapToken, error) {
	contract, err := bindCapToken(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CapToken{CapTokenCaller: CapTokenCaller{contract: contract}, CapTokenTransactor: CapTokenTransactor{contract: contract}, CapTokenFilterer: CapTokenFilterer{contract: contract}}, nil
}

// NewCapTokenCaller creates a new read-only instance of CapToken, bound to a specific deployed contract.
func NewCapTokenCaller(address common.Address, caller bind.ContractCaller) (*CapTokenCaller, error) {
	contract, err := bindCapToken(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CapTokenCaller{contract: contract}, nil
}

// NewCapTokenTransactor creates a new write-only instance of CapToken, bound to a specific deployed contract.
func NewCapTokenTransactor(address common.Address, transactor bind.ContractTransactor) (*CapTokenTransactor, error) {
	contract, err := bindCapToken(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CapTokenTransactor{contract: contract}, nil
}

// NewCapTokenFilterer creates a new log filterer instance of CapToken, bound to a specific deployed contract.
func NewCapTokenFilterer(address common.Address, filterer bind.ContractFilterer) (*CapTokenFilterer, error) {
	contract, err := bindCapToken(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CapTokenFilterer{contract: contract}, nil
}

// bindCapToken binds a generic wrapper to an already deployed contract.
func bindCapToken(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CapTokenMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CapToken *CapTokenRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CapToken.Contract.CapTokenCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CapToken *CapTokenRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CapToken.Contract.CapTokenTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CapToken *CapTokenRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CapToken.Contract.CapTokenTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CapToken *CapTokenCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CapToken.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CapToken *CapTokenTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CapToken.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CapToken *CapTokenTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CapToken.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_CapToken *CapTokenCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_CapToken *CapTokenSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _CapToken.Contract.DOMAINSEPARATOR(&_CapToken.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_CapToken *CapTokenCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _CapToken.Contract.DOMAINSEPARATOR(&_CapToken.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_CapToken *CapTokenCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_CapToken *CapTokenSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _CapToken.Contract.UPGRADEINTERFACEVERSION(&_CapToken.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_CapToken *CapTokenCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _CapToken.Contract.UPGRADEINTERFACEVERSION(&_CapToken.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_CapToken *CapTokenCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_CapToken *CapTokenSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _CapToken.Contract.Allowance(&_CapToken.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256)
func (_CapToken *CapTokenCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _CapToken.Contract.Allowance(&_CapToken.CallOpts, owner, spender)
}

// Assets is a free data retrieval call binding the contract method 0x71a97305.
//
// Solidity: function assets() view returns(address[] assetList)
func (_CapToken *CapTokenCaller) Assets(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "assets")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// Assets is a free data retrieval call binding the contract method 0x71a97305.
//
// Solidity: function assets() view returns(address[] assetList)
func (_CapToken *CapTokenSession) Assets() ([]common.Address, error) {
	return _CapToken.Contract.Assets(&_CapToken.CallOpts)
}

// Assets is a free data retrieval call binding the contract method 0x71a97305.
//
// Solidity: function assets() view returns(address[] assetList)
func (_CapToken *CapTokenCallerSession) Assets() ([]common.Address, error) {
	return _CapToken.Contract.Assets(&_CapToken.CallOpts)
}

// AvailableBalance is a free data retrieval call binding the contract method 0xa0821be3.
//
// Solidity: function availableBalance(address _asset) view returns(uint256 amount)
func (_CapToken *CapTokenCaller) AvailableBalance(opts *bind.CallOpts, _asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "availableBalance", _asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AvailableBalance is a free data retrieval call binding the contract method 0xa0821be3.
//
// Solidity: function availableBalance(address _asset) view returns(uint256 amount)
func (_CapToken *CapTokenSession) AvailableBalance(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.AvailableBalance(&_CapToken.CallOpts, _asset)
}

// AvailableBalance is a free data retrieval call binding the contract method 0xa0821be3.
//
// Solidity: function availableBalance(address _asset) view returns(uint256 amount)
func (_CapToken *CapTokenCallerSession) AvailableBalance(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.AvailableBalance(&_CapToken.CallOpts, _asset)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_CapToken *CapTokenCaller) BalanceOf(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "balanceOf", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_CapToken *CapTokenSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _CapToken.Contract.BalanceOf(&_CapToken.CallOpts, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address account) view returns(uint256)
func (_CapToken *CapTokenCallerSession) BalanceOf(account common.Address) (*big.Int, error) {
	return _CapToken.Contract.BalanceOf(&_CapToken.CallOpts, account)
}

// ClaimableInterest is a free data retrieval call binding the contract method 0x4f24d20a.
//
// Solidity: function claimableInterest(address _asset) view returns(uint256 interest)
func (_CapToken *CapTokenCaller) ClaimableInterest(opts *bind.CallOpts, _asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "claimableInterest", _asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ClaimableInterest is a free data retrieval call binding the contract method 0x4f24d20a.
//
// Solidity: function claimableInterest(address _asset) view returns(uint256 interest)
func (_CapToken *CapTokenSession) ClaimableInterest(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.ClaimableInterest(&_CapToken.CallOpts, _asset)
}

// ClaimableInterest is a free data retrieval call binding the contract method 0x4f24d20a.
//
// Solidity: function claimableInterest(address _asset) view returns(uint256 interest)
func (_CapToken *CapTokenCallerSession) ClaimableInterest(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.ClaimableInterest(&_CapToken.CallOpts, _asset)
}

// CurrentUtilizationIndex is a free data retrieval call binding the contract method 0xfeee1756.
//
// Solidity: function currentUtilizationIndex(address _asset) view returns(uint256 index)
func (_CapToken *CapTokenCaller) CurrentUtilizationIndex(opts *bind.CallOpts, _asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "currentUtilizationIndex", _asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CurrentUtilizationIndex is a free data retrieval call binding the contract method 0xfeee1756.
//
// Solidity: function currentUtilizationIndex(address _asset) view returns(uint256 index)
func (_CapToken *CapTokenSession) CurrentUtilizationIndex(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.CurrentUtilizationIndex(&_CapToken.CallOpts, _asset)
}

// CurrentUtilizationIndex is a free data retrieval call binding the contract method 0xfeee1756.
//
// Solidity: function currentUtilizationIndex(address _asset) view returns(uint256 index)
func (_CapToken *CapTokenCallerSession) CurrentUtilizationIndex(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.CurrentUtilizationIndex(&_CapToken.CallOpts, _asset)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_CapToken *CapTokenCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_CapToken *CapTokenSession) Decimals() (uint8, error) {
	return _CapToken.Contract.Decimals(&_CapToken.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_CapToken *CapTokenCallerSession) Decimals() (uint8, error) {
	return _CapToken.Contract.Decimals(&_CapToken.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_CapToken *CapTokenCaller) Eip712Domain(opts *bind.CallOpts) (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "eip712Domain")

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
func (_CapToken *CapTokenSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _CapToken.Contract.Eip712Domain(&_CapToken.CallOpts)
}

// Eip712Domain is a free data retrieval call binding the contract method 0x84b0196e.
//
// Solidity: function eip712Domain() view returns(bytes1 fields, string name, string version, uint256 chainId, address verifyingContract, bytes32 salt, uint256[] extensions)
func (_CapToken *CapTokenCallerSession) Eip712Domain() (struct {
	Fields            [1]byte
	Name              string
	Version           string
	ChainId           *big.Int
	VerifyingContract common.Address
	Salt              [32]byte
	Extensions        []*big.Int
}, error) {
	return _CapToken.Contract.Eip712Domain(&_CapToken.CallOpts)
}

// FractionalReserveVault is a free data retrieval call binding the contract method 0x8bee2a8e.
//
// Solidity: function fractionalReserveVault(address _asset) view returns(address vaultAddress)
func (_CapToken *CapTokenCaller) FractionalReserveVault(opts *bind.CallOpts, _asset common.Address) (common.Address, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "fractionalReserveVault", _asset)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FractionalReserveVault is a free data retrieval call binding the contract method 0x8bee2a8e.
//
// Solidity: function fractionalReserveVault(address _asset) view returns(address vaultAddress)
func (_CapToken *CapTokenSession) FractionalReserveVault(_asset common.Address) (common.Address, error) {
	return _CapToken.Contract.FractionalReserveVault(&_CapToken.CallOpts, _asset)
}

// FractionalReserveVault is a free data retrieval call binding the contract method 0x8bee2a8e.
//
// Solidity: function fractionalReserveVault(address _asset) view returns(address vaultAddress)
func (_CapToken *CapTokenCallerSession) FractionalReserveVault(_asset common.Address) (common.Address, error) {
	return _CapToken.Contract.FractionalReserveVault(&_CapToken.CallOpts, _asset)
}

// FractionalReserveVaults is a free data retrieval call binding the contract method 0x908ab68c.
//
// Solidity: function fractionalReserveVaults() view returns(address[] vaultAddresses)
func (_CapToken *CapTokenCaller) FractionalReserveVaults(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "fractionalReserveVaults")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// FractionalReserveVaults is a free data retrieval call binding the contract method 0x908ab68c.
//
// Solidity: function fractionalReserveVaults() view returns(address[] vaultAddresses)
func (_CapToken *CapTokenSession) FractionalReserveVaults() ([]common.Address, error) {
	return _CapToken.Contract.FractionalReserveVaults(&_CapToken.CallOpts)
}

// FractionalReserveVaults is a free data retrieval call binding the contract method 0x908ab68c.
//
// Solidity: function fractionalReserveVaults() view returns(address[] vaultAddresses)
func (_CapToken *CapTokenCallerSession) FractionalReserveVaults() ([]common.Address, error) {
	return _CapToken.Contract.FractionalReserveVaults(&_CapToken.CallOpts)
}

// GetBurnAmount is a free data retrieval call binding the contract method 0xb7c4a6bf.
//
// Solidity: function getBurnAmount(address _asset, uint256 _amountIn) view returns(uint256 amountOut, uint256 fee)
func (_CapToken *CapTokenCaller) GetBurnAmount(opts *bind.CallOpts, _asset common.Address, _amountIn *big.Int) (struct {
	AmountOut *big.Int
	Fee       *big.Int
}, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "getBurnAmount", _asset, _amountIn)

	outstruct := new(struct {
		AmountOut *big.Int
		Fee       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountOut = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Fee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetBurnAmount is a free data retrieval call binding the contract method 0xb7c4a6bf.
//
// Solidity: function getBurnAmount(address _asset, uint256 _amountIn) view returns(uint256 amountOut, uint256 fee)
func (_CapToken *CapTokenSession) GetBurnAmount(_asset common.Address, _amountIn *big.Int) (struct {
	AmountOut *big.Int
	Fee       *big.Int
}, error) {
	return _CapToken.Contract.GetBurnAmount(&_CapToken.CallOpts, _asset, _amountIn)
}

// GetBurnAmount is a free data retrieval call binding the contract method 0xb7c4a6bf.
//
// Solidity: function getBurnAmount(address _asset, uint256 _amountIn) view returns(uint256 amountOut, uint256 fee)
func (_CapToken *CapTokenCallerSession) GetBurnAmount(_asset common.Address, _amountIn *big.Int) (struct {
	AmountOut *big.Int
	Fee       *big.Int
}, error) {
	return _CapToken.Contract.GetBurnAmount(&_CapToken.CallOpts, _asset, _amountIn)
}

// GetFeeData is a free data retrieval call binding the contract method 0x18dfd788.
//
// Solidity: function getFeeData(address _asset) view returns((uint256,uint256,uint256,uint256,uint256,uint256) feeData)
func (_CapToken *CapTokenCaller) GetFeeData(opts *bind.CallOpts, _asset common.Address) (IMinterFeeData, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "getFeeData", _asset)

	if err != nil {
		return *new(IMinterFeeData), err
	}

	out0 := *abi.ConvertType(out[0], new(IMinterFeeData)).(*IMinterFeeData)

	return out0, err

}

// GetFeeData is a free data retrieval call binding the contract method 0x18dfd788.
//
// Solidity: function getFeeData(address _asset) view returns((uint256,uint256,uint256,uint256,uint256,uint256) feeData)
func (_CapToken *CapTokenSession) GetFeeData(_asset common.Address) (IMinterFeeData, error) {
	return _CapToken.Contract.GetFeeData(&_CapToken.CallOpts, _asset)
}

// GetFeeData is a free data retrieval call binding the contract method 0x18dfd788.
//
// Solidity: function getFeeData(address _asset) view returns((uint256,uint256,uint256,uint256,uint256,uint256) feeData)
func (_CapToken *CapTokenCallerSession) GetFeeData(_asset common.Address) (IMinterFeeData, error) {
	return _CapToken.Contract.GetFeeData(&_CapToken.CallOpts, _asset)
}

// GetMintAmount is a free data retrieval call binding the contract method 0x195d0e28.
//
// Solidity: function getMintAmount(address _asset, uint256 _amountIn) view returns(uint256 amountOut, uint256 fee)
func (_CapToken *CapTokenCaller) GetMintAmount(opts *bind.CallOpts, _asset common.Address, _amountIn *big.Int) (struct {
	AmountOut *big.Int
	Fee       *big.Int
}, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "getMintAmount", _asset, _amountIn)

	outstruct := new(struct {
		AmountOut *big.Int
		Fee       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountOut = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Fee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetMintAmount is a free data retrieval call binding the contract method 0x195d0e28.
//
// Solidity: function getMintAmount(address _asset, uint256 _amountIn) view returns(uint256 amountOut, uint256 fee)
func (_CapToken *CapTokenSession) GetMintAmount(_asset common.Address, _amountIn *big.Int) (struct {
	AmountOut *big.Int
	Fee       *big.Int
}, error) {
	return _CapToken.Contract.GetMintAmount(&_CapToken.CallOpts, _asset, _amountIn)
}

// GetMintAmount is a free data retrieval call binding the contract method 0x195d0e28.
//
// Solidity: function getMintAmount(address _asset, uint256 _amountIn) view returns(uint256 amountOut, uint256 fee)
func (_CapToken *CapTokenCallerSession) GetMintAmount(_asset common.Address, _amountIn *big.Int) (struct {
	AmountOut *big.Int
	Fee       *big.Int
}, error) {
	return _CapToken.Contract.GetMintAmount(&_CapToken.CallOpts, _asset, _amountIn)
}

// GetRedeemAmount is a free data retrieval call binding the contract method 0x2c3ee88c.
//
// Solidity: function getRedeemAmount(uint256 _amountIn) view returns(uint256[] amountsOut, uint256[] fees)
func (_CapToken *CapTokenCaller) GetRedeemAmount(opts *bind.CallOpts, _amountIn *big.Int) (struct {
	AmountsOut []*big.Int
	Fees       []*big.Int
}, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "getRedeemAmount", _amountIn)

	outstruct := new(struct {
		AmountsOut []*big.Int
		Fees       []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountsOut = *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	outstruct.Fees = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetRedeemAmount is a free data retrieval call binding the contract method 0x2c3ee88c.
//
// Solidity: function getRedeemAmount(uint256 _amountIn) view returns(uint256[] amountsOut, uint256[] fees)
func (_CapToken *CapTokenSession) GetRedeemAmount(_amountIn *big.Int) (struct {
	AmountsOut []*big.Int
	Fees       []*big.Int
}, error) {
	return _CapToken.Contract.GetRedeemAmount(&_CapToken.CallOpts, _amountIn)
}

// GetRedeemAmount is a free data retrieval call binding the contract method 0x2c3ee88c.
//
// Solidity: function getRedeemAmount(uint256 _amountIn) view returns(uint256[] amountsOut, uint256[] fees)
func (_CapToken *CapTokenCallerSession) GetRedeemAmount(_amountIn *big.Int) (struct {
	AmountsOut []*big.Int
	Fees       []*big.Int
}, error) {
	return _CapToken.Contract.GetRedeemAmount(&_CapToken.CallOpts, _amountIn)
}

// GetRedeemFee is a free data retrieval call binding the contract method 0xc6d98f1a.
//
// Solidity: function getRedeemFee() view returns(uint256 redeemFee)
func (_CapToken *CapTokenCaller) GetRedeemFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "getRedeemFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRedeemFee is a free data retrieval call binding the contract method 0xc6d98f1a.
//
// Solidity: function getRedeemFee() view returns(uint256 redeemFee)
func (_CapToken *CapTokenSession) GetRedeemFee() (*big.Int, error) {
	return _CapToken.Contract.GetRedeemFee(&_CapToken.CallOpts)
}

// GetRedeemFee is a free data retrieval call binding the contract method 0xc6d98f1a.
//
// Solidity: function getRedeemFee() view returns(uint256 redeemFee)
func (_CapToken *CapTokenCallerSession) GetRedeemFee() (*big.Int, error) {
	return _CapToken.Contract.GetRedeemFee(&_CapToken.CallOpts)
}

// InsuranceFund is a free data retrieval call binding the contract method 0xb7902303.
//
// Solidity: function insuranceFund() view returns(address)
func (_CapToken *CapTokenCaller) InsuranceFund(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "insuranceFund")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// InsuranceFund is a free data retrieval call binding the contract method 0xb7902303.
//
// Solidity: function insuranceFund() view returns(address)
func (_CapToken *CapTokenSession) InsuranceFund() (common.Address, error) {
	return _CapToken.Contract.InsuranceFund(&_CapToken.CallOpts)
}

// InsuranceFund is a free data retrieval call binding the contract method 0xb7902303.
//
// Solidity: function insuranceFund() view returns(address)
func (_CapToken *CapTokenCallerSession) InsuranceFund() (common.Address, error) {
	return _CapToken.Contract.InsuranceFund(&_CapToken.CallOpts)
}

// InterestReceiver is a free data retrieval call binding the contract method 0xc77cf615.
//
// Solidity: function interestReceiver() view returns(address _interestReceiver)
func (_CapToken *CapTokenCaller) InterestReceiver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "interestReceiver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// InterestReceiver is a free data retrieval call binding the contract method 0xc77cf615.
//
// Solidity: function interestReceiver() view returns(address _interestReceiver)
func (_CapToken *CapTokenSession) InterestReceiver() (common.Address, error) {
	return _CapToken.Contract.InterestReceiver(&_CapToken.CallOpts)
}

// InterestReceiver is a free data retrieval call binding the contract method 0xc77cf615.
//
// Solidity: function interestReceiver() view returns(address _interestReceiver)
func (_CapToken *CapTokenCallerSession) InterestReceiver() (common.Address, error) {
	return _CapToken.Contract.InterestReceiver(&_CapToken.CallOpts)
}

// Loaned is a free data retrieval call binding the contract method 0xbaf11db8.
//
// Solidity: function loaned(address _asset) view returns(uint256 loanedAmount)
func (_CapToken *CapTokenCaller) Loaned(opts *bind.CallOpts, _asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "loaned", _asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Loaned is a free data retrieval call binding the contract method 0xbaf11db8.
//
// Solidity: function loaned(address _asset) view returns(uint256 loanedAmount)
func (_CapToken *CapTokenSession) Loaned(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.Loaned(&_CapToken.CallOpts, _asset)
}

// Loaned is a free data retrieval call binding the contract method 0xbaf11db8.
//
// Solidity: function loaned(address _asset) view returns(uint256 loanedAmount)
func (_CapToken *CapTokenCallerSession) Loaned(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.Loaned(&_CapToken.CallOpts, _asset)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_CapToken *CapTokenCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_CapToken *CapTokenSession) Name() (string, error) {
	return _CapToken.Contract.Name(&_CapToken.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_CapToken *CapTokenCallerSession) Name() (string, error) {
	return _CapToken.Contract.Name(&_CapToken.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_CapToken *CapTokenCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_CapToken *CapTokenSession) Nonces(owner common.Address) (*big.Int, error) {
	return _CapToken.Contract.Nonces(&_CapToken.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256)
func (_CapToken *CapTokenCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _CapToken.Contract.Nonces(&_CapToken.CallOpts, owner)
}

// Paused is a free data retrieval call binding the contract method 0x2e48152c.
//
// Solidity: function paused(address _asset) view returns(bool isPaused)
func (_CapToken *CapTokenCaller) Paused(opts *bind.CallOpts, _asset common.Address) (bool, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "paused", _asset)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x2e48152c.
//
// Solidity: function paused(address _asset) view returns(bool isPaused)
func (_CapToken *CapTokenSession) Paused(_asset common.Address) (bool, error) {
	return _CapToken.Contract.Paused(&_CapToken.CallOpts, _asset)
}

// Paused is a free data retrieval call binding the contract method 0x2e48152c.
//
// Solidity: function paused(address _asset) view returns(bool isPaused)
func (_CapToken *CapTokenCallerSession) Paused(_asset common.Address) (bool, error) {
	return _CapToken.Contract.Paused(&_CapToken.CallOpts, _asset)
}

// Paused0 is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_CapToken *CapTokenCaller) Paused0(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "paused0")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused0 is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_CapToken *CapTokenSession) Paused0() (bool, error) {
	return _CapToken.Contract.Paused0(&_CapToken.CallOpts)
}

// Paused0 is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_CapToken *CapTokenCallerSession) Paused0() (bool, error) {
	return _CapToken.Contract.Paused0(&_CapToken.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_CapToken *CapTokenCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_CapToken *CapTokenSession) ProxiableUUID() ([32]byte, error) {
	return _CapToken.Contract.ProxiableUUID(&_CapToken.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_CapToken *CapTokenCallerSession) ProxiableUUID() ([32]byte, error) {
	return _CapToken.Contract.ProxiableUUID(&_CapToken.CallOpts)
}

// Reserve is a free data retrieval call binding the contract method 0xe75179a4.
//
// Solidity: function reserve(address _asset) view returns(uint256 reserveAmount)
func (_CapToken *CapTokenCaller) Reserve(opts *bind.CallOpts, _asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "reserve", _asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Reserve is a free data retrieval call binding the contract method 0xe75179a4.
//
// Solidity: function reserve(address _asset) view returns(uint256 reserveAmount)
func (_CapToken *CapTokenSession) Reserve(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.Reserve(&_CapToken.CallOpts, _asset)
}

// Reserve is a free data retrieval call binding the contract method 0xe75179a4.
//
// Solidity: function reserve(address _asset) view returns(uint256 reserveAmount)
func (_CapToken *CapTokenCallerSession) Reserve(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.Reserve(&_CapToken.CallOpts, _asset)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_CapToken *CapTokenCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_CapToken *CapTokenSession) Symbol() (string, error) {
	return _CapToken.Contract.Symbol(&_CapToken.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() view returns(string)
func (_CapToken *CapTokenCallerSession) Symbol() (string, error) {
	return _CapToken.Contract.Symbol(&_CapToken.CallOpts)
}

// TotalBorrows is a free data retrieval call binding the contract method 0x8d730124.
//
// Solidity: function totalBorrows(address _asset) view returns(uint256 totalBorrow)
func (_CapToken *CapTokenCaller) TotalBorrows(opts *bind.CallOpts, _asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "totalBorrows", _asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalBorrows is a free data retrieval call binding the contract method 0x8d730124.
//
// Solidity: function totalBorrows(address _asset) view returns(uint256 totalBorrow)
func (_CapToken *CapTokenSession) TotalBorrows(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.TotalBorrows(&_CapToken.CallOpts, _asset)
}

// TotalBorrows is a free data retrieval call binding the contract method 0x8d730124.
//
// Solidity: function totalBorrows(address _asset) view returns(uint256 totalBorrow)
func (_CapToken *CapTokenCallerSession) TotalBorrows(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.TotalBorrows(&_CapToken.CallOpts, _asset)
}

// TotalSupplies is a free data retrieval call binding the contract method 0x9782e821.
//
// Solidity: function totalSupplies(address _asset) view returns(uint256 _totalSupply)
func (_CapToken *CapTokenCaller) TotalSupplies(opts *bind.CallOpts, _asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "totalSupplies", _asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupplies is a free data retrieval call binding the contract method 0x9782e821.
//
// Solidity: function totalSupplies(address _asset) view returns(uint256 _totalSupply)
func (_CapToken *CapTokenSession) TotalSupplies(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.TotalSupplies(&_CapToken.CallOpts, _asset)
}

// TotalSupplies is a free data retrieval call binding the contract method 0x9782e821.
//
// Solidity: function totalSupplies(address _asset) view returns(uint256 _totalSupply)
func (_CapToken *CapTokenCallerSession) TotalSupplies(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.TotalSupplies(&_CapToken.CallOpts, _asset)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_CapToken *CapTokenCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_CapToken *CapTokenSession) TotalSupply() (*big.Int, error) {
	return _CapToken.Contract.TotalSupply(&_CapToken.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256)
func (_CapToken *CapTokenCallerSession) TotalSupply() (*big.Int, error) {
	return _CapToken.Contract.TotalSupply(&_CapToken.CallOpts)
}

// Utilization is a free data retrieval call binding the contract method 0xbf20d9dc.
//
// Solidity: function utilization(address _asset) view returns(uint256 ratio)
func (_CapToken *CapTokenCaller) Utilization(opts *bind.CallOpts, _asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "utilization", _asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Utilization is a free data retrieval call binding the contract method 0xbf20d9dc.
//
// Solidity: function utilization(address _asset) view returns(uint256 ratio)
func (_CapToken *CapTokenSession) Utilization(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.Utilization(&_CapToken.CallOpts, _asset)
}

// Utilization is a free data retrieval call binding the contract method 0xbf20d9dc.
//
// Solidity: function utilization(address _asset) view returns(uint256 ratio)
func (_CapToken *CapTokenCallerSession) Utilization(_asset common.Address) (*big.Int, error) {
	return _CapToken.Contract.Utilization(&_CapToken.CallOpts, _asset)
}

// Whitelisted is a free data retrieval call binding the contract method 0xd936547e.
//
// Solidity: function whitelisted(address _user) view returns(bool isWhitelisted)
func (_CapToken *CapTokenCaller) Whitelisted(opts *bind.CallOpts, _user common.Address) (bool, error) {
	var out []interface{}
	err := _CapToken.contract.Call(opts, &out, "whitelisted", _user)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Whitelisted is a free data retrieval call binding the contract method 0xd936547e.
//
// Solidity: function whitelisted(address _user) view returns(bool isWhitelisted)
func (_CapToken *CapTokenSession) Whitelisted(_user common.Address) (bool, error) {
	return _CapToken.Contract.Whitelisted(&_CapToken.CallOpts, _user)
}

// Whitelisted is a free data retrieval call binding the contract method 0xd936547e.
//
// Solidity: function whitelisted(address _user) view returns(bool isWhitelisted)
func (_CapToken *CapTokenCallerSession) Whitelisted(_user common.Address) (bool, error) {
	return _CapToken.Contract.Whitelisted(&_CapToken.CallOpts, _user)
}

// AddAsset is a paid mutator transaction binding the contract method 0x298410e5.
//
// Solidity: function addAsset(address _asset) returns()
func (_CapToken *CapTokenTransactor) AddAsset(opts *bind.TransactOpts, _asset common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "addAsset", _asset)
}

// AddAsset is a paid mutator transaction binding the contract method 0x298410e5.
//
// Solidity: function addAsset(address _asset) returns()
func (_CapToken *CapTokenSession) AddAsset(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.AddAsset(&_CapToken.TransactOpts, _asset)
}

// AddAsset is a paid mutator transaction binding the contract method 0x298410e5.
//
// Solidity: function addAsset(address _asset) returns()
func (_CapToken *CapTokenTransactorSession) AddAsset(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.AddAsset(&_CapToken.TransactOpts, _asset)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_CapToken *CapTokenTransactor) Approve(opts *bind.TransactOpts, spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "approve", spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_CapToken *CapTokenSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Approve(&_CapToken.TransactOpts, spender, value)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 value) returns(bool)
func (_CapToken *CapTokenTransactorSession) Approve(spender common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Approve(&_CapToken.TransactOpts, spender, value)
}

// Borrow is a paid mutator transaction binding the contract method 0x6c665a55.
//
// Solidity: function borrow(address _asset, uint256 _amount, address _receiver) returns()
func (_CapToken *CapTokenTransactor) Borrow(opts *bind.TransactOpts, _asset common.Address, _amount *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "borrow", _asset, _amount, _receiver)
}

// Borrow is a paid mutator transaction binding the contract method 0x6c665a55.
//
// Solidity: function borrow(address _asset, uint256 _amount, address _receiver) returns()
func (_CapToken *CapTokenSession) Borrow(_asset common.Address, _amount *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.Borrow(&_CapToken.TransactOpts, _asset, _amount, _receiver)
}

// Borrow is a paid mutator transaction binding the contract method 0x6c665a55.
//
// Solidity: function borrow(address _asset, uint256 _amount, address _receiver) returns()
func (_CapToken *CapTokenTransactorSession) Borrow(_asset common.Address, _amount *big.Int, _receiver common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.Borrow(&_CapToken.TransactOpts, _asset, _amount, _receiver)
}

// Burn is a paid mutator transaction binding the contract method 0x56127987.
//
// Solidity: function burn(address _asset, uint256 _amountIn, uint256 _minAmountOut, address _receiver, uint256 _deadline) returns(uint256 amountOut)
func (_CapToken *CapTokenTransactor) Burn(opts *bind.TransactOpts, _asset common.Address, _amountIn *big.Int, _minAmountOut *big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "burn", _asset, _amountIn, _minAmountOut, _receiver, _deadline)
}

// Burn is a paid mutator transaction binding the contract method 0x56127987.
//
// Solidity: function burn(address _asset, uint256 _amountIn, uint256 _minAmountOut, address _receiver, uint256 _deadline) returns(uint256 amountOut)
func (_CapToken *CapTokenSession) Burn(_asset common.Address, _amountIn *big.Int, _minAmountOut *big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Burn(&_CapToken.TransactOpts, _asset, _amountIn, _minAmountOut, _receiver, _deadline)
}

// Burn is a paid mutator transaction binding the contract method 0x56127987.
//
// Solidity: function burn(address _asset, uint256 _amountIn, uint256 _minAmountOut, address _receiver, uint256 _deadline) returns(uint256 amountOut)
func (_CapToken *CapTokenTransactorSession) Burn(_asset common.Address, _amountIn *big.Int, _minAmountOut *big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Burn(&_CapToken.TransactOpts, _asset, _amountIn, _minAmountOut, _receiver, _deadline)
}

// DivestAll is a paid mutator transaction binding the contract method 0xadc5ce6e.
//
// Solidity: function divestAll(address _asset) returns()
func (_CapToken *CapTokenTransactor) DivestAll(opts *bind.TransactOpts, _asset common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "divestAll", _asset)
}

// DivestAll is a paid mutator transaction binding the contract method 0xadc5ce6e.
//
// Solidity: function divestAll(address _asset) returns()
func (_CapToken *CapTokenSession) DivestAll(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.DivestAll(&_CapToken.TransactOpts, _asset)
}

// DivestAll is a paid mutator transaction binding the contract method 0xadc5ce6e.
//
// Solidity: function divestAll(address _asset) returns()
func (_CapToken *CapTokenTransactorSession) DivestAll(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.DivestAll(&_CapToken.TransactOpts, _asset)
}

// Initialize is a paid mutator transaction binding the contract method 0x41d95126.
//
// Solidity: function initialize(string _name, string _symbol, address _accessControl, address _feeAuction, address _oracle, address[] _assets, address _insuranceFund) returns()
func (_CapToken *CapTokenTransactor) Initialize(opts *bind.TransactOpts, _name string, _symbol string, _accessControl common.Address, _feeAuction common.Address, _oracle common.Address, _assets []common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "initialize", _name, _symbol, _accessControl, _feeAuction, _oracle, _assets, _insuranceFund)
}

// Initialize is a paid mutator transaction binding the contract method 0x41d95126.
//
// Solidity: function initialize(string _name, string _symbol, address _accessControl, address _feeAuction, address _oracle, address[] _assets, address _insuranceFund) returns()
func (_CapToken *CapTokenSession) Initialize(_name string, _symbol string, _accessControl common.Address, _feeAuction common.Address, _oracle common.Address, _assets []common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.Initialize(&_CapToken.TransactOpts, _name, _symbol, _accessControl, _feeAuction, _oracle, _assets, _insuranceFund)
}

// Initialize is a paid mutator transaction binding the contract method 0x41d95126.
//
// Solidity: function initialize(string _name, string _symbol, address _accessControl, address _feeAuction, address _oracle, address[] _assets, address _insuranceFund) returns()
func (_CapToken *CapTokenTransactorSession) Initialize(_name string, _symbol string, _accessControl common.Address, _feeAuction common.Address, _oracle common.Address, _assets []common.Address, _insuranceFund common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.Initialize(&_CapToken.TransactOpts, _name, _symbol, _accessControl, _feeAuction, _oracle, _assets, _insuranceFund)
}

// InvestAll is a paid mutator transaction binding the contract method 0x753842db.
//
// Solidity: function investAll(address _asset) returns()
func (_CapToken *CapTokenTransactor) InvestAll(opts *bind.TransactOpts, _asset common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "investAll", _asset)
}

// InvestAll is a paid mutator transaction binding the contract method 0x753842db.
//
// Solidity: function investAll(address _asset) returns()
func (_CapToken *CapTokenSession) InvestAll(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.InvestAll(&_CapToken.TransactOpts, _asset)
}

// InvestAll is a paid mutator transaction binding the contract method 0x753842db.
//
// Solidity: function investAll(address _asset) returns()
func (_CapToken *CapTokenTransactorSession) InvestAll(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.InvestAll(&_CapToken.TransactOpts, _asset)
}

// Mint is a paid mutator transaction binding the contract method 0xa4450587.
//
// Solidity: function mint(address _asset, uint256 _amountIn, uint256 _minAmountOut, address _receiver, uint256 _deadline) returns(uint256 amountOut)
func (_CapToken *CapTokenTransactor) Mint(opts *bind.TransactOpts, _asset common.Address, _amountIn *big.Int, _minAmountOut *big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "mint", _asset, _amountIn, _minAmountOut, _receiver, _deadline)
}

// Mint is a paid mutator transaction binding the contract method 0xa4450587.
//
// Solidity: function mint(address _asset, uint256 _amountIn, uint256 _minAmountOut, address _receiver, uint256 _deadline) returns(uint256 amountOut)
func (_CapToken *CapTokenSession) Mint(_asset common.Address, _amountIn *big.Int, _minAmountOut *big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Mint(&_CapToken.TransactOpts, _asset, _amountIn, _minAmountOut, _receiver, _deadline)
}

// Mint is a paid mutator transaction binding the contract method 0xa4450587.
//
// Solidity: function mint(address _asset, uint256 _amountIn, uint256 _minAmountOut, address _receiver, uint256 _deadline) returns(uint256 amountOut)
func (_CapToken *CapTokenTransactorSession) Mint(_asset common.Address, _amountIn *big.Int, _minAmountOut *big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Mint(&_CapToken.TransactOpts, _asset, _amountIn, _minAmountOut, _receiver, _deadline)
}

// PauseAsset is a paid mutator transaction binding the contract method 0x3753b14a.
//
// Solidity: function pauseAsset(address _asset) returns()
func (_CapToken *CapTokenTransactor) PauseAsset(opts *bind.TransactOpts, _asset common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "pauseAsset", _asset)
}

// PauseAsset is a paid mutator transaction binding the contract method 0x3753b14a.
//
// Solidity: function pauseAsset(address _asset) returns()
func (_CapToken *CapTokenSession) PauseAsset(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.PauseAsset(&_CapToken.TransactOpts, _asset)
}

// PauseAsset is a paid mutator transaction binding the contract method 0x3753b14a.
//
// Solidity: function pauseAsset(address _asset) returns()
func (_CapToken *CapTokenTransactorSession) PauseAsset(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.PauseAsset(&_CapToken.TransactOpts, _asset)
}

// PauseProtocol is a paid mutator transaction binding the contract method 0xdbf62489.
//
// Solidity: function pauseProtocol() returns()
func (_CapToken *CapTokenTransactor) PauseProtocol(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "pauseProtocol")
}

// PauseProtocol is a paid mutator transaction binding the contract method 0xdbf62489.
//
// Solidity: function pauseProtocol() returns()
func (_CapToken *CapTokenSession) PauseProtocol() (*types.Transaction, error) {
	return _CapToken.Contract.PauseProtocol(&_CapToken.TransactOpts)
}

// PauseProtocol is a paid mutator transaction binding the contract method 0xdbf62489.
//
// Solidity: function pauseProtocol() returns()
func (_CapToken *CapTokenTransactorSession) PauseProtocol() (*types.Transaction, error) {
	return _CapToken.Contract.PauseProtocol(&_CapToken.TransactOpts)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_CapToken *CapTokenTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_CapToken *CapTokenSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _CapToken.Contract.Permit(&_CapToken.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_CapToken *CapTokenTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _CapToken.Contract.Permit(&_CapToken.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// RealizeInterest is a paid mutator transaction binding the contract method 0xdf6e7cc8.
//
// Solidity: function realizeInterest(address _asset) returns()
func (_CapToken *CapTokenTransactor) RealizeInterest(opts *bind.TransactOpts, _asset common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "realizeInterest", _asset)
}

// RealizeInterest is a paid mutator transaction binding the contract method 0xdf6e7cc8.
//
// Solidity: function realizeInterest(address _asset) returns()
func (_CapToken *CapTokenSession) RealizeInterest(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.RealizeInterest(&_CapToken.TransactOpts, _asset)
}

// RealizeInterest is a paid mutator transaction binding the contract method 0xdf6e7cc8.
//
// Solidity: function realizeInterest(address _asset) returns()
func (_CapToken *CapTokenTransactorSession) RealizeInterest(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.RealizeInterest(&_CapToken.TransactOpts, _asset)
}

// Redeem is a paid mutator transaction binding the contract method 0xcf23a0c6.
//
// Solidity: function redeem(uint256 _amountIn, uint256[] _minAmountsOut, address _receiver, uint256 _deadline) returns(uint256[] amountsOut)
func (_CapToken *CapTokenTransactor) Redeem(opts *bind.TransactOpts, _amountIn *big.Int, _minAmountsOut []*big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "redeem", _amountIn, _minAmountsOut, _receiver, _deadline)
}

// Redeem is a paid mutator transaction binding the contract method 0xcf23a0c6.
//
// Solidity: function redeem(uint256 _amountIn, uint256[] _minAmountsOut, address _receiver, uint256 _deadline) returns(uint256[] amountsOut)
func (_CapToken *CapTokenSession) Redeem(_amountIn *big.Int, _minAmountsOut []*big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Redeem(&_CapToken.TransactOpts, _amountIn, _minAmountsOut, _receiver, _deadline)
}

// Redeem is a paid mutator transaction binding the contract method 0xcf23a0c6.
//
// Solidity: function redeem(uint256 _amountIn, uint256[] _minAmountsOut, address _receiver, uint256 _deadline) returns(uint256[] amountsOut)
func (_CapToken *CapTokenTransactorSession) Redeem(_amountIn *big.Int, _minAmountsOut []*big.Int, _receiver common.Address, _deadline *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Redeem(&_CapToken.TransactOpts, _amountIn, _minAmountsOut, _receiver, _deadline)
}

// RemoveAsset is a paid mutator transaction binding the contract method 0x4a5e42b1.
//
// Solidity: function removeAsset(address _asset) returns()
func (_CapToken *CapTokenTransactor) RemoveAsset(opts *bind.TransactOpts, _asset common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "removeAsset", _asset)
}

// RemoveAsset is a paid mutator transaction binding the contract method 0x4a5e42b1.
//
// Solidity: function removeAsset(address _asset) returns()
func (_CapToken *CapTokenSession) RemoveAsset(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.RemoveAsset(&_CapToken.TransactOpts, _asset)
}

// RemoveAsset is a paid mutator transaction binding the contract method 0x4a5e42b1.
//
// Solidity: function removeAsset(address _asset) returns()
func (_CapToken *CapTokenTransactorSession) RemoveAsset(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.RemoveAsset(&_CapToken.TransactOpts, _asset)
}

// Repay is a paid mutator transaction binding the contract method 0x22867d78.
//
// Solidity: function repay(address _asset, uint256 _amount) returns()
func (_CapToken *CapTokenTransactor) Repay(opts *bind.TransactOpts, _asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "repay", _asset, _amount)
}

// Repay is a paid mutator transaction binding the contract method 0x22867d78.
//
// Solidity: function repay(address _asset, uint256 _amount) returns()
func (_CapToken *CapTokenSession) Repay(_asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Repay(&_CapToken.TransactOpts, _asset, _amount)
}

// Repay is a paid mutator transaction binding the contract method 0x22867d78.
//
// Solidity: function repay(address _asset, uint256 _amount) returns()
func (_CapToken *CapTokenTransactorSession) Repay(_asset common.Address, _amount *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Repay(&_CapToken.TransactOpts, _asset, _amount)
}

// RescueERC20 is a paid mutator transaction binding the contract method 0x5d799f87.
//
// Solidity: function rescueERC20(address _asset, address _receiver) returns()
func (_CapToken *CapTokenTransactor) RescueERC20(opts *bind.TransactOpts, _asset common.Address, _receiver common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "rescueERC20", _asset, _receiver)
}

// RescueERC20 is a paid mutator transaction binding the contract method 0x5d799f87.
//
// Solidity: function rescueERC20(address _asset, address _receiver) returns()
func (_CapToken *CapTokenSession) RescueERC20(_asset common.Address, _receiver common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.RescueERC20(&_CapToken.TransactOpts, _asset, _receiver)
}

// RescueERC20 is a paid mutator transaction binding the contract method 0x5d799f87.
//
// Solidity: function rescueERC20(address _asset, address _receiver) returns()
func (_CapToken *CapTokenTransactorSession) RescueERC20(_asset common.Address, _receiver common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.RescueERC20(&_CapToken.TransactOpts, _asset, _receiver)
}

// SetFeeData is a paid mutator transaction binding the contract method 0x012ea17c.
//
// Solidity: function setFeeData(address _asset, (uint256,uint256,uint256,uint256,uint256,uint256) _feeData) returns()
func (_CapToken *CapTokenTransactor) SetFeeData(opts *bind.TransactOpts, _asset common.Address, _feeData IMinterFeeData) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "setFeeData", _asset, _feeData)
}

// SetFeeData is a paid mutator transaction binding the contract method 0x012ea17c.
//
// Solidity: function setFeeData(address _asset, (uint256,uint256,uint256,uint256,uint256,uint256) _feeData) returns()
func (_CapToken *CapTokenSession) SetFeeData(_asset common.Address, _feeData IMinterFeeData) (*types.Transaction, error) {
	return _CapToken.Contract.SetFeeData(&_CapToken.TransactOpts, _asset, _feeData)
}

// SetFeeData is a paid mutator transaction binding the contract method 0x012ea17c.
//
// Solidity: function setFeeData(address _asset, (uint256,uint256,uint256,uint256,uint256,uint256) _feeData) returns()
func (_CapToken *CapTokenTransactorSession) SetFeeData(_asset common.Address, _feeData IMinterFeeData) (*types.Transaction, error) {
	return _CapToken.Contract.SetFeeData(&_CapToken.TransactOpts, _asset, _feeData)
}

// SetFractionalReserveVault is a paid mutator transaction binding the contract method 0x8a7595ad.
//
// Solidity: function setFractionalReserveVault(address _asset, address _vault) returns()
func (_CapToken *CapTokenTransactor) SetFractionalReserveVault(opts *bind.TransactOpts, _asset common.Address, _vault common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "setFractionalReserveVault", _asset, _vault)
}

// SetFractionalReserveVault is a paid mutator transaction binding the contract method 0x8a7595ad.
//
// Solidity: function setFractionalReserveVault(address _asset, address _vault) returns()
func (_CapToken *CapTokenSession) SetFractionalReserveVault(_asset common.Address, _vault common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.SetFractionalReserveVault(&_CapToken.TransactOpts, _asset, _vault)
}

// SetFractionalReserveVault is a paid mutator transaction binding the contract method 0x8a7595ad.
//
// Solidity: function setFractionalReserveVault(address _asset, address _vault) returns()
func (_CapToken *CapTokenTransactorSession) SetFractionalReserveVault(_asset common.Address, _vault common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.SetFractionalReserveVault(&_CapToken.TransactOpts, _asset, _vault)
}

// SetInsuranceFund is a paid mutator transaction binding the contract method 0xc3c05293.
//
// Solidity: function setInsuranceFund(address _insuranceFund) returns()
func (_CapToken *CapTokenTransactor) SetInsuranceFund(opts *bind.TransactOpts, _insuranceFund common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "setInsuranceFund", _insuranceFund)
}

// SetInsuranceFund is a paid mutator transaction binding the contract method 0xc3c05293.
//
// Solidity: function setInsuranceFund(address _insuranceFund) returns()
func (_CapToken *CapTokenSession) SetInsuranceFund(_insuranceFund common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.SetInsuranceFund(&_CapToken.TransactOpts, _insuranceFund)
}

// SetInsuranceFund is a paid mutator transaction binding the contract method 0xc3c05293.
//
// Solidity: function setInsuranceFund(address _insuranceFund) returns()
func (_CapToken *CapTokenTransactorSession) SetInsuranceFund(_insuranceFund common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.SetInsuranceFund(&_CapToken.TransactOpts, _insuranceFund)
}

// SetRedeemFee is a paid mutator transaction binding the contract method 0x5d841af5.
//
// Solidity: function setRedeemFee(uint256 _redeemFee) returns()
func (_CapToken *CapTokenTransactor) SetRedeemFee(opts *bind.TransactOpts, _redeemFee *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "setRedeemFee", _redeemFee)
}

// SetRedeemFee is a paid mutator transaction binding the contract method 0x5d841af5.
//
// Solidity: function setRedeemFee(uint256 _redeemFee) returns()
func (_CapToken *CapTokenSession) SetRedeemFee(_redeemFee *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.SetRedeemFee(&_CapToken.TransactOpts, _redeemFee)
}

// SetRedeemFee is a paid mutator transaction binding the contract method 0x5d841af5.
//
// Solidity: function setRedeemFee(uint256 _redeemFee) returns()
func (_CapToken *CapTokenTransactorSession) SetRedeemFee(_redeemFee *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.SetRedeemFee(&_CapToken.TransactOpts, _redeemFee)
}

// SetReserve is a paid mutator transaction binding the contract method 0x78250b63.
//
// Solidity: function setReserve(address _asset, uint256 _reserve) returns()
func (_CapToken *CapTokenTransactor) SetReserve(opts *bind.TransactOpts, _asset common.Address, _reserve *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "setReserve", _asset, _reserve)
}

// SetReserve is a paid mutator transaction binding the contract method 0x78250b63.
//
// Solidity: function setReserve(address _asset, uint256 _reserve) returns()
func (_CapToken *CapTokenSession) SetReserve(_asset common.Address, _reserve *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.SetReserve(&_CapToken.TransactOpts, _asset, _reserve)
}

// SetReserve is a paid mutator transaction binding the contract method 0x78250b63.
//
// Solidity: function setReserve(address _asset, uint256 _reserve) returns()
func (_CapToken *CapTokenTransactorSession) SetReserve(_asset common.Address, _reserve *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.SetReserve(&_CapToken.TransactOpts, _asset, _reserve)
}

// SetWhitelist is a paid mutator transaction binding the contract method 0x53d6fd59.
//
// Solidity: function setWhitelist(address _user, bool _whitelisted) returns()
func (_CapToken *CapTokenTransactor) SetWhitelist(opts *bind.TransactOpts, _user common.Address, _whitelisted bool) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "setWhitelist", _user, _whitelisted)
}

// SetWhitelist is a paid mutator transaction binding the contract method 0x53d6fd59.
//
// Solidity: function setWhitelist(address _user, bool _whitelisted) returns()
func (_CapToken *CapTokenSession) SetWhitelist(_user common.Address, _whitelisted bool) (*types.Transaction, error) {
	return _CapToken.Contract.SetWhitelist(&_CapToken.TransactOpts, _user, _whitelisted)
}

// SetWhitelist is a paid mutator transaction binding the contract method 0x53d6fd59.
//
// Solidity: function setWhitelist(address _user, bool _whitelisted) returns()
func (_CapToken *CapTokenTransactorSession) SetWhitelist(_user common.Address, _whitelisted bool) (*types.Transaction, error) {
	return _CapToken.Contract.SetWhitelist(&_CapToken.TransactOpts, _user, _whitelisted)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_CapToken *CapTokenTransactor) Transfer(opts *bind.TransactOpts, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "transfer", to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_CapToken *CapTokenSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Transfer(&_CapToken.TransactOpts, to, value)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 value) returns(bool)
func (_CapToken *CapTokenTransactorSession) Transfer(to common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.Transfer(&_CapToken.TransactOpts, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_CapToken *CapTokenTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "transferFrom", from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_CapToken *CapTokenSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.TransferFrom(&_CapToken.TransactOpts, from, to, value)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 value) returns(bool)
func (_CapToken *CapTokenTransactorSession) TransferFrom(from common.Address, to common.Address, value *big.Int) (*types.Transaction, error) {
	return _CapToken.Contract.TransferFrom(&_CapToken.TransactOpts, from, to, value)
}

// UnpauseAsset is a paid mutator transaction binding the contract method 0x9abacb41.
//
// Solidity: function unpauseAsset(address _asset) returns()
func (_CapToken *CapTokenTransactor) UnpauseAsset(opts *bind.TransactOpts, _asset common.Address) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "unpauseAsset", _asset)
}

// UnpauseAsset is a paid mutator transaction binding the contract method 0x9abacb41.
//
// Solidity: function unpauseAsset(address _asset) returns()
func (_CapToken *CapTokenSession) UnpauseAsset(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.UnpauseAsset(&_CapToken.TransactOpts, _asset)
}

// UnpauseAsset is a paid mutator transaction binding the contract method 0x9abacb41.
//
// Solidity: function unpauseAsset(address _asset) returns()
func (_CapToken *CapTokenTransactorSession) UnpauseAsset(_asset common.Address) (*types.Transaction, error) {
	return _CapToken.Contract.UnpauseAsset(&_CapToken.TransactOpts, _asset)
}

// UnpauseProtocol is a paid mutator transaction binding the contract method 0xf93b6be5.
//
// Solidity: function unpauseProtocol() returns()
func (_CapToken *CapTokenTransactor) UnpauseProtocol(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "unpauseProtocol")
}

// UnpauseProtocol is a paid mutator transaction binding the contract method 0xf93b6be5.
//
// Solidity: function unpauseProtocol() returns()
func (_CapToken *CapTokenSession) UnpauseProtocol() (*types.Transaction, error) {
	return _CapToken.Contract.UnpauseProtocol(&_CapToken.TransactOpts)
}

// UnpauseProtocol is a paid mutator transaction binding the contract method 0xf93b6be5.
//
// Solidity: function unpauseProtocol() returns()
func (_CapToken *CapTokenTransactorSession) UnpauseProtocol() (*types.Transaction, error) {
	return _CapToken.Contract.UnpauseProtocol(&_CapToken.TransactOpts)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_CapToken *CapTokenTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _CapToken.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_CapToken *CapTokenSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _CapToken.Contract.UpgradeToAndCall(&_CapToken.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_CapToken *CapTokenTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _CapToken.Contract.UpgradeToAndCall(&_CapToken.TransactOpts, newImplementation, data)
}

// CapTokenApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the CapToken contract.
type CapTokenApprovalIterator struct {
	Event *CapTokenApproval // Event containing the contract specifics and raw log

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
func (it *CapTokenApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenApproval)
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
		it.Event = new(CapTokenApproval)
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
func (it *CapTokenApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenApproval represents a Approval event raised by the CapToken contract.
type CapTokenApproval struct {
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_CapToken *CapTokenFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*CapTokenApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &CapTokenApprovalIterator{contract: _CapToken.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 value)
func (_CapToken *CapTokenFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *CapTokenApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenApproval)
				if err := _CapToken.contract.UnpackLog(event, "Approval", log); err != nil {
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
func (_CapToken *CapTokenFilterer) ParseApproval(log types.Log) (*CapTokenApproval, error) {
	event := new(CapTokenApproval)
	if err := _CapToken.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenEIP712DomainChangedIterator is returned from FilterEIP712DomainChanged and is used to iterate over the raw logs and unpacked data for EIP712DomainChanged events raised by the CapToken contract.
type CapTokenEIP712DomainChangedIterator struct {
	Event *CapTokenEIP712DomainChanged // Event containing the contract specifics and raw log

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
func (it *CapTokenEIP712DomainChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenEIP712DomainChanged)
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
		it.Event = new(CapTokenEIP712DomainChanged)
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
func (it *CapTokenEIP712DomainChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenEIP712DomainChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenEIP712DomainChanged represents a EIP712DomainChanged event raised by the CapToken contract.
type CapTokenEIP712DomainChanged struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEIP712DomainChanged is a free log retrieval operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_CapToken *CapTokenFilterer) FilterEIP712DomainChanged(opts *bind.FilterOpts) (*CapTokenEIP712DomainChangedIterator, error) {

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return &CapTokenEIP712DomainChangedIterator{contract: _CapToken.contract, event: "EIP712DomainChanged", logs: logs, sub: sub}, nil
}

// WatchEIP712DomainChanged is a free log subscription operation binding the contract event 0x0a6387c9ea3628b88a633bb4f3b151770f70085117a15f9bf3787cda53f13d31.
//
// Solidity: event EIP712DomainChanged()
func (_CapToken *CapTokenFilterer) WatchEIP712DomainChanged(opts *bind.WatchOpts, sink chan<- *CapTokenEIP712DomainChanged) (event.Subscription, error) {

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "EIP712DomainChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenEIP712DomainChanged)
				if err := _CapToken.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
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
func (_CapToken *CapTokenFilterer) ParseEIP712DomainChanged(log types.Log) (*CapTokenEIP712DomainChanged, error) {
	event := new(CapTokenEIP712DomainChanged)
	if err := _CapToken.contract.UnpackLog(event, "EIP712DomainChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the CapToken contract.
type CapTokenInitializedIterator struct {
	Event *CapTokenInitialized // Event containing the contract specifics and raw log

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
func (it *CapTokenInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenInitialized)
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
		it.Event = new(CapTokenInitialized)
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
func (it *CapTokenInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenInitialized represents a Initialized event raised by the CapToken contract.
type CapTokenInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_CapToken *CapTokenFilterer) FilterInitialized(opts *bind.FilterOpts) (*CapTokenInitializedIterator, error) {

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &CapTokenInitializedIterator{contract: _CapToken.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_CapToken *CapTokenFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *CapTokenInitialized) (event.Subscription, error) {

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenInitialized)
				if err := _CapToken.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_CapToken *CapTokenFilterer) ParseInitialized(log types.Log) (*CapTokenInitialized, error) {
	event := new(CapTokenInitialized)
	if err := _CapToken.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the CapToken contract.
type CapTokenPausedIterator struct {
	Event *CapTokenPaused // Event containing the contract specifics and raw log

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
func (it *CapTokenPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenPaused)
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
		it.Event = new(CapTokenPaused)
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
func (it *CapTokenPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenPaused represents a Paused event raised by the CapToken contract.
type CapTokenPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_CapToken *CapTokenFilterer) FilterPaused(opts *bind.FilterOpts) (*CapTokenPausedIterator, error) {

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &CapTokenPausedIterator{contract: _CapToken.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_CapToken *CapTokenFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *CapTokenPaused) (event.Subscription, error) {

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenPaused)
				if err := _CapToken.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_CapToken *CapTokenFilterer) ParsePaused(log types.Log) (*CapTokenPaused, error) {
	event := new(CapTokenPaused)
	if err := _CapToken.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenSetFeeDataIterator is returned from FilterSetFeeData and is used to iterate over the raw logs and unpacked data for SetFeeData events raised by the CapToken contract.
type CapTokenSetFeeDataIterator struct {
	Event *CapTokenSetFeeData // Event containing the contract specifics and raw log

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
func (it *CapTokenSetFeeDataIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenSetFeeData)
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
		it.Event = new(CapTokenSetFeeData)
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
func (it *CapTokenSetFeeDataIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenSetFeeDataIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenSetFeeData represents a SetFeeData event raised by the CapToken contract.
type CapTokenSetFeeData struct {
	Asset   common.Address
	FeeData IMinterFeeData
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterSetFeeData is a free log retrieval operation binding the contract event 0xb80d92aa6c2285ae4a8f342a6066af0fa35893e1853656935ec70c4fa2937d8f.
//
// Solidity: event SetFeeData(address asset, (uint256,uint256,uint256,uint256,uint256,uint256) feeData)
func (_CapToken *CapTokenFilterer) FilterSetFeeData(opts *bind.FilterOpts) (*CapTokenSetFeeDataIterator, error) {

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "SetFeeData")
	if err != nil {
		return nil, err
	}
	return &CapTokenSetFeeDataIterator{contract: _CapToken.contract, event: "SetFeeData", logs: logs, sub: sub}, nil
}

// WatchSetFeeData is a free log subscription operation binding the contract event 0xb80d92aa6c2285ae4a8f342a6066af0fa35893e1853656935ec70c4fa2937d8f.
//
// Solidity: event SetFeeData(address asset, (uint256,uint256,uint256,uint256,uint256,uint256) feeData)
func (_CapToken *CapTokenFilterer) WatchSetFeeData(opts *bind.WatchOpts, sink chan<- *CapTokenSetFeeData) (event.Subscription, error) {

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "SetFeeData")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenSetFeeData)
				if err := _CapToken.contract.UnpackLog(event, "SetFeeData", log); err != nil {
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

// ParseSetFeeData is a log parse operation binding the contract event 0xb80d92aa6c2285ae4a8f342a6066af0fa35893e1853656935ec70c4fa2937d8f.
//
// Solidity: event SetFeeData(address asset, (uint256,uint256,uint256,uint256,uint256,uint256) feeData)
func (_CapToken *CapTokenFilterer) ParseSetFeeData(log types.Log) (*CapTokenSetFeeData, error) {
	event := new(CapTokenSetFeeData)
	if err := _CapToken.contract.UnpackLog(event, "SetFeeData", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenSetRedeemFeeIterator is returned from FilterSetRedeemFee and is used to iterate over the raw logs and unpacked data for SetRedeemFee events raised by the CapToken contract.
type CapTokenSetRedeemFeeIterator struct {
	Event *CapTokenSetRedeemFee // Event containing the contract specifics and raw log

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
func (it *CapTokenSetRedeemFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenSetRedeemFee)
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
		it.Event = new(CapTokenSetRedeemFee)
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
func (it *CapTokenSetRedeemFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenSetRedeemFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenSetRedeemFee represents a SetRedeemFee event raised by the CapToken contract.
type CapTokenSetRedeemFee struct {
	RedeemFee *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterSetRedeemFee is a free log retrieval operation binding the contract event 0xc2045f7458ee2982ac24e8bc693c0924341b1d70475de942852d90e121fc7760.
//
// Solidity: event SetRedeemFee(uint256 redeemFee)
func (_CapToken *CapTokenFilterer) FilterSetRedeemFee(opts *bind.FilterOpts) (*CapTokenSetRedeemFeeIterator, error) {

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "SetRedeemFee")
	if err != nil {
		return nil, err
	}
	return &CapTokenSetRedeemFeeIterator{contract: _CapToken.contract, event: "SetRedeemFee", logs: logs, sub: sub}, nil
}

// WatchSetRedeemFee is a free log subscription operation binding the contract event 0xc2045f7458ee2982ac24e8bc693c0924341b1d70475de942852d90e121fc7760.
//
// Solidity: event SetRedeemFee(uint256 redeemFee)
func (_CapToken *CapTokenFilterer) WatchSetRedeemFee(opts *bind.WatchOpts, sink chan<- *CapTokenSetRedeemFee) (event.Subscription, error) {

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "SetRedeemFee")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenSetRedeemFee)
				if err := _CapToken.contract.UnpackLog(event, "SetRedeemFee", log); err != nil {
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

// ParseSetRedeemFee is a log parse operation binding the contract event 0xc2045f7458ee2982ac24e8bc693c0924341b1d70475de942852d90e121fc7760.
//
// Solidity: event SetRedeemFee(uint256 redeemFee)
func (_CapToken *CapTokenFilterer) ParseSetRedeemFee(log types.Log) (*CapTokenSetRedeemFee, error) {
	event := new(CapTokenSetRedeemFee)
	if err := _CapToken.contract.UnpackLog(event, "SetRedeemFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenSetWhitelistIterator is returned from FilterSetWhitelist and is used to iterate over the raw logs and unpacked data for SetWhitelist events raised by the CapToken contract.
type CapTokenSetWhitelistIterator struct {
	Event *CapTokenSetWhitelist // Event containing the contract specifics and raw log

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
func (it *CapTokenSetWhitelistIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenSetWhitelist)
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
		it.Event = new(CapTokenSetWhitelist)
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
func (it *CapTokenSetWhitelistIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenSetWhitelistIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenSetWhitelist represents a SetWhitelist event raised by the CapToken contract.
type CapTokenSetWhitelist struct {
	User        common.Address
	Whitelisted bool
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSetWhitelist is a free log retrieval operation binding the contract event 0xf6019ec0a78d156d249a1ec7579e2321f6ac7521d6e1d2eacf90ba4a184dcceb.
//
// Solidity: event SetWhitelist(address user, bool whitelisted)
func (_CapToken *CapTokenFilterer) FilterSetWhitelist(opts *bind.FilterOpts) (*CapTokenSetWhitelistIterator, error) {

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "SetWhitelist")
	if err != nil {
		return nil, err
	}
	return &CapTokenSetWhitelistIterator{contract: _CapToken.contract, event: "SetWhitelist", logs: logs, sub: sub}, nil
}

// WatchSetWhitelist is a free log subscription operation binding the contract event 0xf6019ec0a78d156d249a1ec7579e2321f6ac7521d6e1d2eacf90ba4a184dcceb.
//
// Solidity: event SetWhitelist(address user, bool whitelisted)
func (_CapToken *CapTokenFilterer) WatchSetWhitelist(opts *bind.WatchOpts, sink chan<- *CapTokenSetWhitelist) (event.Subscription, error) {

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "SetWhitelist")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenSetWhitelist)
				if err := _CapToken.contract.UnpackLog(event, "SetWhitelist", log); err != nil {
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

// ParseSetWhitelist is a log parse operation binding the contract event 0xf6019ec0a78d156d249a1ec7579e2321f6ac7521d6e1d2eacf90ba4a184dcceb.
//
// Solidity: event SetWhitelist(address user, bool whitelisted)
func (_CapToken *CapTokenFilterer) ParseSetWhitelist(log types.Log) (*CapTokenSetWhitelist, error) {
	event := new(CapTokenSetWhitelist)
	if err := _CapToken.contract.UnpackLog(event, "SetWhitelist", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the CapToken contract.
type CapTokenTransferIterator struct {
	Event *CapTokenTransfer // Event containing the contract specifics and raw log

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
func (it *CapTokenTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenTransfer)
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
		it.Event = new(CapTokenTransfer)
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
func (it *CapTokenTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenTransfer represents a Transfer event raised by the CapToken contract.
type CapTokenTransfer struct {
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_CapToken *CapTokenFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*CapTokenTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &CapTokenTransferIterator{contract: _CapToken.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 value)
func (_CapToken *CapTokenFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *CapTokenTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenTransfer)
				if err := _CapToken.contract.UnpackLog(event, "Transfer", log); err != nil {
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
func (_CapToken *CapTokenFilterer) ParseTransfer(log types.Log) (*CapTokenTransfer, error) {
	event := new(CapTokenTransfer)
	if err := _CapToken.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the CapToken contract.
type CapTokenUnpausedIterator struct {
	Event *CapTokenUnpaused // Event containing the contract specifics and raw log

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
func (it *CapTokenUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenUnpaused)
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
		it.Event = new(CapTokenUnpaused)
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
func (it *CapTokenUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenUnpaused represents a Unpaused event raised by the CapToken contract.
type CapTokenUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_CapToken *CapTokenFilterer) FilterUnpaused(opts *bind.FilterOpts) (*CapTokenUnpausedIterator, error) {

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &CapTokenUnpausedIterator{contract: _CapToken.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_CapToken *CapTokenFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *CapTokenUnpaused) (event.Subscription, error) {

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenUnpaused)
				if err := _CapToken.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_CapToken *CapTokenFilterer) ParseUnpaused(log types.Log) (*CapTokenUnpaused, error) {
	event := new(CapTokenUnpaused)
	if err := _CapToken.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CapTokenUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the CapToken contract.
type CapTokenUpgradedIterator struct {
	Event *CapTokenUpgraded // Event containing the contract specifics and raw log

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
func (it *CapTokenUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CapTokenUpgraded)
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
		it.Event = new(CapTokenUpgraded)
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
func (it *CapTokenUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CapTokenUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CapTokenUpgraded represents a Upgraded event raised by the CapToken contract.
type CapTokenUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_CapToken *CapTokenFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*CapTokenUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _CapToken.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &CapTokenUpgradedIterator{contract: _CapToken.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_CapToken *CapTokenFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *CapTokenUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _CapToken.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CapTokenUpgraded)
				if err := _CapToken.contract.UnpackLog(event, "Upgraded", log); err != nil {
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
func (_CapToken *CapTokenFilterer) ParseUpgraded(log types.Log) (*CapTokenUpgraded, error) {
	event := new(CapTokenUpgraded)
	if err := _CapToken.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
