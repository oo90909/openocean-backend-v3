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

// HoneyFactoryMetaData contains all meta data concerning the HoneyFactory contract.
var HoneyFactoryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountOutOfRange\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"AssetIsBadCollateral\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"AssetIsNotBadCollateral\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"AssetNotRegistered\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CapCanCauseDenialOfService\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"ERC1967InvalidImplementation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ERC1967NonPayable\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EnforcedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExceedGlobalCap\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExceedRelativeCap\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ExpectedPause\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"}],\"name\":\"InsufficientAssets\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"InsufficientRecapitalizeAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LiquidationDisabled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LiquidationWithReferenceCollateral\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"expectedOwner\",\"type\":\"address\"}],\"name\":\"MismatchedOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotFactory\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"NotPegged\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"name\":\"OverOneHundredPercentRate\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"RecapitalizeNotNeeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UUPSUnauthorizedCallContext\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"slot\",\"type\":\"bytes32\"}],\"name\":\"UUPSUnsupportedProxiableUUID\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"expectedCaller\",\"type\":\"address\"}],\"name\":\"UnauthorizedCaller\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"name\":\"UnderNinetyEightPercentRate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnexpectedBasketModeStatus\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"VaultAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VaultPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"ZeroWeight\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"forced\",\"type\":\"bool\"}],\"name\":\"BasketModeForced\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBadCollateral\",\"type\":\"bool\"}],\"name\":\"CollateralAssetStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"name\":\"CollectedFeeWithdrawn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"lower\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"upper\",\"type\":\"uint256\"}],\"name\":\"DepegOffsetsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"feeReceiver\",\"type\":\"address\"}],\"name\":\"FeeReceiverSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"globalCap\",\"type\":\"uint256\"}],\"name\":\"GlobalCapSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assetAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"mintAmount\",\"type\":\"uint256\"}],\"name\":\"HoneyMinted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"assetAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"redeemAmount\",\"type\":\"uint256\"}],\"name\":\"HoneyRedeemed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"badAsset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"goodAsset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"Liquidated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"name\":\"LiquidationRateSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"LiquidationStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"maxFeedDelay\",\"type\":\"uint256\"}],\"name\":\"MaxFeedDelaySet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"minShareAmount\",\"type\":\"uint256\"}],\"name\":\"MinSharesToRecapitalizeSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"name\":\"MintRateSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"name\":\"POLFeeCollectorFeeRateSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"polFeeCollector\",\"type\":\"address\"}],\"name\":\"POLFeeCollectorSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"id\",\"type\":\"bytes32\"}],\"name\":\"PriceFeedChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"oracle\",\"type\":\"address\"}],\"name\":\"PriceOracleSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"}],\"name\":\"RecapitalizeBalanceThresholdSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"Recapitalized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"name\":\"RedeemRateSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"old\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"ReferenceCollateralSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"relativeCap\",\"type\":\"uint256\"}],\"name\":\"RelativeCapSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"vault\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"VaultCreated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MANAGER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"PAUSER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"UPGRADE_INTERFACE_VERSION\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"beacon\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"collectedFees\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"collectedFee\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"createVault\",\"outputs\":[{\"internalType\":\"contractERC4626\",\"name\":\"vault\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeReceiver\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"forcedBasketMode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getWeights\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"w\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"globalCap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"honey\",\"outputs\":[{\"internalType\":\"contractHoney\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_governance\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_honey\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_polFeeCollector\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_feeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_priceOracle\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"isBadCollateralAsset\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"badCollateral\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"isMint\",\"type\":\"bool\"}],\"name\":\"isBasketModeEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"basketMode\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"isPegged\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"badCollateral\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"goodCollateral\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"goodAmount\",\"type\":\"uint256\"}],\"name\":\"liquidate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"badAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"liquidationEnabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minSharesToRecapitalize\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"expectBasketMode\",\"type\":\"bool\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"honeyToMint\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"mintRates\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"numRegisteredAssets\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"pauseVault\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"polFeeCollector\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"polFeeCollectorFeeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceFeedMaxDelay\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"priceOracle\",\"outputs\":[{\"internalType\":\"contractIPriceOracle\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"recapitalize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"recapitalizeBalanceThreshold\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"targetBalance\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"honeyAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"expectBasketMode\",\"type\":\"bool\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"redeemed\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"redeemRates\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"referenceCollateral\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"registeredAssets\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"relativeCap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_isBadCollateral\",\"type\":\"bool\"}],\"name\":\"setCollateralAssetStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lowerOffset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"upperOffset\",\"type\":\"uint256\"}],\"name\":\"setDepegOffsets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_feeReceiver\",\"type\":\"address\"}],\"name\":\"setFeeReceiver\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"forced\",\"type\":\"bool\"}],\"name\":\"setForcedBasketMode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"setGlobalCap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"setLiquidationEnabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"extraRate\",\"type\":\"uint256\"}],\"name\":\"setLiquidationRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"maxTolerance\",\"type\":\"uint256\"}],\"name\":\"setMaxFeedDelay\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"minSharesAmount\",\"type\":\"uint256\"}],\"name\":\"setMinSharesToRecapitalize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"mintRate\",\"type\":\"uint256\"}],\"name\":\"setMintRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_polFeeCollector\",\"type\":\"address\"}],\"name\":\"setPOLFeeCollector\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"_polFeeCollectorFeeRate\",\"type\":\"uint256\"}],\"name\":\"setPOLFeeCollectorFeeRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"priceOracle_\",\"type\":\"address\"}],\"name\":\"setPriceOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"}],\"name\":\"setRecapitalizeBalanceThreshold\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"redeemRate\",\"type\":\"uint256\"}],\"name\":\"setRedeemRate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"setReferenceCollateral\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"setRelativeCap\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"interfaceId\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unpause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"unpauseVault\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"name\":\"vaults\",\"outputs\":[{\"internalType\":\"contractCollateralVault\",\"name\":\"vault\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"withdrawAllFees\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"withdrawFee\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"assets\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// HoneyFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use HoneyFactoryMetaData.ABI instead.
var HoneyFactoryABI = HoneyFactoryMetaData.ABI

// HoneyFactory is an auto generated Go binding around an Ethereum contract.
type HoneyFactory struct {
	HoneyFactoryCaller     // Read-only binding to the contract
	HoneyFactoryTransactor // Write-only binding to the contract
	HoneyFactoryFilterer   // Log filterer for contract events
}

// HoneyFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type HoneyFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// HoneyFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type HoneyFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// HoneyFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type HoneyFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// HoneyFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type HoneyFactorySession struct {
	Contract     *HoneyFactory     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// HoneyFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type HoneyFactoryCallerSession struct {
	Contract *HoneyFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// HoneyFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type HoneyFactoryTransactorSession struct {
	Contract     *HoneyFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// HoneyFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type HoneyFactoryRaw struct {
	Contract *HoneyFactory // Generic contract binding to access the raw methods on
}

// HoneyFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type HoneyFactoryCallerRaw struct {
	Contract *HoneyFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// HoneyFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type HoneyFactoryTransactorRaw struct {
	Contract *HoneyFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewHoneyFactory creates a new instance of HoneyFactory, bound to a specific deployed contract.
func NewHoneyFactory(address common.Address, backend bind.ContractBackend) (*HoneyFactory, error) {
	contract, err := bindHoneyFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &HoneyFactory{HoneyFactoryCaller: HoneyFactoryCaller{contract: contract}, HoneyFactoryTransactor: HoneyFactoryTransactor{contract: contract}, HoneyFactoryFilterer: HoneyFactoryFilterer{contract: contract}}, nil
}

// NewHoneyFactoryCaller creates a new read-only instance of HoneyFactory, bound to a specific deployed contract.
func NewHoneyFactoryCaller(address common.Address, caller bind.ContractCaller) (*HoneyFactoryCaller, error) {
	contract, err := bindHoneyFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryCaller{contract: contract}, nil
}

// NewHoneyFactoryTransactor creates a new write-only instance of HoneyFactory, bound to a specific deployed contract.
func NewHoneyFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*HoneyFactoryTransactor, error) {
	contract, err := bindHoneyFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryTransactor{contract: contract}, nil
}

// NewHoneyFactoryFilterer creates a new log filterer instance of HoneyFactory, bound to a specific deployed contract.
func NewHoneyFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*HoneyFactoryFilterer, error) {
	contract, err := bindHoneyFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryFilterer{contract: contract}, nil
}

// bindHoneyFactory binds a generic wrapper to an already deployed contract.
func bindHoneyFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := HoneyFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_HoneyFactory *HoneyFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _HoneyFactory.Contract.HoneyFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_HoneyFactory *HoneyFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _HoneyFactory.Contract.HoneyFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_HoneyFactory *HoneyFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _HoneyFactory.Contract.HoneyFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_HoneyFactory *HoneyFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _HoneyFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_HoneyFactory *HoneyFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _HoneyFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_HoneyFactory *HoneyFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _HoneyFactory.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactorySession) DEFAULTADMINROLE() ([32]byte, error) {
	return _HoneyFactory.Contract.DEFAULTADMINROLE(&_HoneyFactory.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _HoneyFactory.Contract.DEFAULTADMINROLE(&_HoneyFactory.CallOpts)
}

// MANAGERROLE is a free data retrieval call binding the contract method 0xec87621c.
//
// Solidity: function MANAGER_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCaller) MANAGERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "MANAGER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MANAGERROLE is a free data retrieval call binding the contract method 0xec87621c.
//
// Solidity: function MANAGER_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactorySession) MANAGERROLE() ([32]byte, error) {
	return _HoneyFactory.Contract.MANAGERROLE(&_HoneyFactory.CallOpts)
}

// MANAGERROLE is a free data retrieval call binding the contract method 0xec87621c.
//
// Solidity: function MANAGER_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCallerSession) MANAGERROLE() ([32]byte, error) {
	return _HoneyFactory.Contract.MANAGERROLE(&_HoneyFactory.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCaller) PAUSERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "PAUSER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactorySession) PAUSERROLE() ([32]byte, error) {
	return _HoneyFactory.Contract.PAUSERROLE(&_HoneyFactory.CallOpts)
}

// PAUSERROLE is a free data retrieval call binding the contract method 0xe63ab1e9.
//
// Solidity: function PAUSER_ROLE() view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCallerSession) PAUSERROLE() ([32]byte, error) {
	return _HoneyFactory.Contract.PAUSERROLE(&_HoneyFactory.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_HoneyFactory *HoneyFactoryCaller) UPGRADEINTERFACEVERSION(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "UPGRADE_INTERFACE_VERSION")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_HoneyFactory *HoneyFactorySession) UPGRADEINTERFACEVERSION() (string, error) {
	return _HoneyFactory.Contract.UPGRADEINTERFACEVERSION(&_HoneyFactory.CallOpts)
}

// UPGRADEINTERFACEVERSION is a free data retrieval call binding the contract method 0xad3cb1cc.
//
// Solidity: function UPGRADE_INTERFACE_VERSION() view returns(string)
func (_HoneyFactory *HoneyFactoryCallerSession) UPGRADEINTERFACEVERSION() (string, error) {
	return _HoneyFactory.Contract.UPGRADEINTERFACEVERSION(&_HoneyFactory.CallOpts)
}

// Beacon is a free data retrieval call binding the contract method 0x59659e90.
//
// Solidity: function beacon() view returns(address)
func (_HoneyFactory *HoneyFactoryCaller) Beacon(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "beacon")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Beacon is a free data retrieval call binding the contract method 0x59659e90.
//
// Solidity: function beacon() view returns(address)
func (_HoneyFactory *HoneyFactorySession) Beacon() (common.Address, error) {
	return _HoneyFactory.Contract.Beacon(&_HoneyFactory.CallOpts)
}

// Beacon is a free data retrieval call binding the contract method 0x59659e90.
//
// Solidity: function beacon() view returns(address)
func (_HoneyFactory *HoneyFactoryCallerSession) Beacon() (common.Address, error) {
	return _HoneyFactory.Contract.Beacon(&_HoneyFactory.CallOpts)
}

// CollectedFees is a free data retrieval call binding the contract method 0x4c97f766.
//
// Solidity: function collectedFees(address receiver, address asset) view returns(uint256 collectedFee)
func (_HoneyFactory *HoneyFactoryCaller) CollectedFees(opts *bind.CallOpts, receiver common.Address, asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "collectedFees", receiver, asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// CollectedFees is a free data retrieval call binding the contract method 0x4c97f766.
//
// Solidity: function collectedFees(address receiver, address asset) view returns(uint256 collectedFee)
func (_HoneyFactory *HoneyFactorySession) CollectedFees(receiver common.Address, asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.CollectedFees(&_HoneyFactory.CallOpts, receiver, asset)
}

// CollectedFees is a free data retrieval call binding the contract method 0x4c97f766.
//
// Solidity: function collectedFees(address receiver, address asset) view returns(uint256 collectedFee)
func (_HoneyFactory *HoneyFactoryCallerSession) CollectedFees(receiver common.Address, asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.CollectedFees(&_HoneyFactory.CallOpts, receiver, asset)
}

// FeeReceiver is a free data retrieval call binding the contract method 0xb3f00674.
//
// Solidity: function feeReceiver() view returns(address)
func (_HoneyFactory *HoneyFactoryCaller) FeeReceiver(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "feeReceiver")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeReceiver is a free data retrieval call binding the contract method 0xb3f00674.
//
// Solidity: function feeReceiver() view returns(address)
func (_HoneyFactory *HoneyFactorySession) FeeReceiver() (common.Address, error) {
	return _HoneyFactory.Contract.FeeReceiver(&_HoneyFactory.CallOpts)
}

// FeeReceiver is a free data retrieval call binding the contract method 0xb3f00674.
//
// Solidity: function feeReceiver() view returns(address)
func (_HoneyFactory *HoneyFactoryCallerSession) FeeReceiver() (common.Address, error) {
	return _HoneyFactory.Contract.FeeReceiver(&_HoneyFactory.CallOpts)
}

// ForcedBasketMode is a free data retrieval call binding the contract method 0x7b34b5d8.
//
// Solidity: function forcedBasketMode() view returns(bool)
func (_HoneyFactory *HoneyFactoryCaller) ForcedBasketMode(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "forcedBasketMode")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ForcedBasketMode is a free data retrieval call binding the contract method 0x7b34b5d8.
//
// Solidity: function forcedBasketMode() view returns(bool)
func (_HoneyFactory *HoneyFactorySession) ForcedBasketMode() (bool, error) {
	return _HoneyFactory.Contract.ForcedBasketMode(&_HoneyFactory.CallOpts)
}

// ForcedBasketMode is a free data retrieval call binding the contract method 0x7b34b5d8.
//
// Solidity: function forcedBasketMode() view returns(bool)
func (_HoneyFactory *HoneyFactoryCallerSession) ForcedBasketMode() (bool, error) {
	return _HoneyFactory.Contract.ForcedBasketMode(&_HoneyFactory.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_HoneyFactory *HoneyFactorySession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _HoneyFactory.Contract.GetRoleAdmin(&_HoneyFactory.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _HoneyFactory.Contract.GetRoleAdmin(&_HoneyFactory.CallOpts, role)
}

// GetWeights is a free data retrieval call binding the contract method 0x22acb867.
//
// Solidity: function getWeights() view returns(uint256[] w)
func (_HoneyFactory *HoneyFactoryCaller) GetWeights(opts *bind.CallOpts) ([]*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "getWeights")

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetWeights is a free data retrieval call binding the contract method 0x22acb867.
//
// Solidity: function getWeights() view returns(uint256[] w)
func (_HoneyFactory *HoneyFactorySession) GetWeights() ([]*big.Int, error) {
	return _HoneyFactory.Contract.GetWeights(&_HoneyFactory.CallOpts)
}

// GetWeights is a free data retrieval call binding the contract method 0x22acb867.
//
// Solidity: function getWeights() view returns(uint256[] w)
func (_HoneyFactory *HoneyFactoryCallerSession) GetWeights() ([]*big.Int, error) {
	return _HoneyFactory.Contract.GetWeights(&_HoneyFactory.CallOpts)
}

// GlobalCap is a free data retrieval call binding the contract method 0x99a2af75.
//
// Solidity: function globalCap() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCaller) GlobalCap(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "globalCap")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GlobalCap is a free data retrieval call binding the contract method 0x99a2af75.
//
// Solidity: function globalCap() view returns(uint256)
func (_HoneyFactory *HoneyFactorySession) GlobalCap() (*big.Int, error) {
	return _HoneyFactory.Contract.GlobalCap(&_HoneyFactory.CallOpts)
}

// GlobalCap is a free data retrieval call binding the contract method 0x99a2af75.
//
// Solidity: function globalCap() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCallerSession) GlobalCap() (*big.Int, error) {
	return _HoneyFactory.Contract.GlobalCap(&_HoneyFactory.CallOpts)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_HoneyFactory *HoneyFactoryCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_HoneyFactory *HoneyFactorySession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _HoneyFactory.Contract.HasRole(&_HoneyFactory.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_HoneyFactory *HoneyFactoryCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _HoneyFactory.Contract.HasRole(&_HoneyFactory.CallOpts, role, account)
}

// Honey is a free data retrieval call binding the contract method 0x36b2c4b2.
//
// Solidity: function honey() view returns(address)
func (_HoneyFactory *HoneyFactoryCaller) Honey(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "honey")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Honey is a free data retrieval call binding the contract method 0x36b2c4b2.
//
// Solidity: function honey() view returns(address)
func (_HoneyFactory *HoneyFactorySession) Honey() (common.Address, error) {
	return _HoneyFactory.Contract.Honey(&_HoneyFactory.CallOpts)
}

// Honey is a free data retrieval call binding the contract method 0x36b2c4b2.
//
// Solidity: function honey() view returns(address)
func (_HoneyFactory *HoneyFactoryCallerSession) Honey() (common.Address, error) {
	return _HoneyFactory.Contract.Honey(&_HoneyFactory.CallOpts)
}

// IsBadCollateralAsset is a free data retrieval call binding the contract method 0x1e17e57c.
//
// Solidity: function isBadCollateralAsset(address asset) view returns(bool badCollateral)
func (_HoneyFactory *HoneyFactoryCaller) IsBadCollateralAsset(opts *bind.CallOpts, asset common.Address) (bool, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "isBadCollateralAsset", asset)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsBadCollateralAsset is a free data retrieval call binding the contract method 0x1e17e57c.
//
// Solidity: function isBadCollateralAsset(address asset) view returns(bool badCollateral)
func (_HoneyFactory *HoneyFactorySession) IsBadCollateralAsset(asset common.Address) (bool, error) {
	return _HoneyFactory.Contract.IsBadCollateralAsset(&_HoneyFactory.CallOpts, asset)
}

// IsBadCollateralAsset is a free data retrieval call binding the contract method 0x1e17e57c.
//
// Solidity: function isBadCollateralAsset(address asset) view returns(bool badCollateral)
func (_HoneyFactory *HoneyFactoryCallerSession) IsBadCollateralAsset(asset common.Address) (bool, error) {
	return _HoneyFactory.Contract.IsBadCollateralAsset(&_HoneyFactory.CallOpts, asset)
}

// IsBasketModeEnabled is a free data retrieval call binding the contract method 0xde4bc640.
//
// Solidity: function isBasketModeEnabled(bool isMint) view returns(bool basketMode)
func (_HoneyFactory *HoneyFactoryCaller) IsBasketModeEnabled(opts *bind.CallOpts, isMint bool) (bool, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "isBasketModeEnabled", isMint)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsBasketModeEnabled is a free data retrieval call binding the contract method 0xde4bc640.
//
// Solidity: function isBasketModeEnabled(bool isMint) view returns(bool basketMode)
func (_HoneyFactory *HoneyFactorySession) IsBasketModeEnabled(isMint bool) (bool, error) {
	return _HoneyFactory.Contract.IsBasketModeEnabled(&_HoneyFactory.CallOpts, isMint)
}

// IsBasketModeEnabled is a free data retrieval call binding the contract method 0xde4bc640.
//
// Solidity: function isBasketModeEnabled(bool isMint) view returns(bool basketMode)
func (_HoneyFactory *HoneyFactoryCallerSession) IsBasketModeEnabled(isMint bool) (bool, error) {
	return _HoneyFactory.Contract.IsBasketModeEnabled(&_HoneyFactory.CallOpts, isMint)
}

// IsPegged is a free data retrieval call binding the contract method 0xbc7c2902.
//
// Solidity: function isPegged(address asset) view returns(bool)
func (_HoneyFactory *HoneyFactoryCaller) IsPegged(opts *bind.CallOpts, asset common.Address) (bool, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "isPegged", asset)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPegged is a free data retrieval call binding the contract method 0xbc7c2902.
//
// Solidity: function isPegged(address asset) view returns(bool)
func (_HoneyFactory *HoneyFactorySession) IsPegged(asset common.Address) (bool, error) {
	return _HoneyFactory.Contract.IsPegged(&_HoneyFactory.CallOpts, asset)
}

// IsPegged is a free data retrieval call binding the contract method 0xbc7c2902.
//
// Solidity: function isPegged(address asset) view returns(bool)
func (_HoneyFactory *HoneyFactoryCallerSession) IsPegged(asset common.Address) (bool, error) {
	return _HoneyFactory.Contract.IsPegged(&_HoneyFactory.CallOpts, asset)
}

// LiquidationEnabled is a free data retrieval call binding the contract method 0xae574a90.
//
// Solidity: function liquidationEnabled() view returns(bool)
func (_HoneyFactory *HoneyFactoryCaller) LiquidationEnabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "liquidationEnabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// LiquidationEnabled is a free data retrieval call binding the contract method 0xae574a90.
//
// Solidity: function liquidationEnabled() view returns(bool)
func (_HoneyFactory *HoneyFactorySession) LiquidationEnabled() (bool, error) {
	return _HoneyFactory.Contract.LiquidationEnabled(&_HoneyFactory.CallOpts)
}

// LiquidationEnabled is a free data retrieval call binding the contract method 0xae574a90.
//
// Solidity: function liquidationEnabled() view returns(bool)
func (_HoneyFactory *HoneyFactoryCallerSession) LiquidationEnabled() (bool, error) {
	return _HoneyFactory.Contract.LiquidationEnabled(&_HoneyFactory.CallOpts)
}

// MinSharesToRecapitalize is a free data retrieval call binding the contract method 0x55c7aaff.
//
// Solidity: function minSharesToRecapitalize() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCaller) MinSharesToRecapitalize(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "minSharesToRecapitalize")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinSharesToRecapitalize is a free data retrieval call binding the contract method 0x55c7aaff.
//
// Solidity: function minSharesToRecapitalize() view returns(uint256)
func (_HoneyFactory *HoneyFactorySession) MinSharesToRecapitalize() (*big.Int, error) {
	return _HoneyFactory.Contract.MinSharesToRecapitalize(&_HoneyFactory.CallOpts)
}

// MinSharesToRecapitalize is a free data retrieval call binding the contract method 0x55c7aaff.
//
// Solidity: function minSharesToRecapitalize() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCallerSession) MinSharesToRecapitalize() (*big.Int, error) {
	return _HoneyFactory.Contract.MinSharesToRecapitalize(&_HoneyFactory.CallOpts)
}

// MintRates is a free data retrieval call binding the contract method 0xad1567c7.
//
// Solidity: function mintRates(address asset) view returns(uint256 rate)
func (_HoneyFactory *HoneyFactoryCaller) MintRates(opts *bind.CallOpts, asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "mintRates", asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MintRates is a free data retrieval call binding the contract method 0xad1567c7.
//
// Solidity: function mintRates(address asset) view returns(uint256 rate)
func (_HoneyFactory *HoneyFactorySession) MintRates(asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.MintRates(&_HoneyFactory.CallOpts, asset)
}

// MintRates is a free data retrieval call binding the contract method 0xad1567c7.
//
// Solidity: function mintRates(address asset) view returns(uint256 rate)
func (_HoneyFactory *HoneyFactoryCallerSession) MintRates(asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.MintRates(&_HoneyFactory.CallOpts, asset)
}

// NumRegisteredAssets is a free data retrieval call binding the contract method 0xbb85d15b.
//
// Solidity: function numRegisteredAssets() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCaller) NumRegisteredAssets(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "numRegisteredAssets")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NumRegisteredAssets is a free data retrieval call binding the contract method 0xbb85d15b.
//
// Solidity: function numRegisteredAssets() view returns(uint256)
func (_HoneyFactory *HoneyFactorySession) NumRegisteredAssets() (*big.Int, error) {
	return _HoneyFactory.Contract.NumRegisteredAssets(&_HoneyFactory.CallOpts)
}

// NumRegisteredAssets is a free data retrieval call binding the contract method 0xbb85d15b.
//
// Solidity: function numRegisteredAssets() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCallerSession) NumRegisteredAssets() (*big.Int, error) {
	return _HoneyFactory.Contract.NumRegisteredAssets(&_HoneyFactory.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_HoneyFactory *HoneyFactoryCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_HoneyFactory *HoneyFactorySession) Paused() (bool, error) {
	return _HoneyFactory.Contract.Paused(&_HoneyFactory.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_HoneyFactory *HoneyFactoryCallerSession) Paused() (bool, error) {
	return _HoneyFactory.Contract.Paused(&_HoneyFactory.CallOpts)
}

// PolFeeCollector is a free data retrieval call binding the contract method 0x1e704c63.
//
// Solidity: function polFeeCollector() view returns(address)
func (_HoneyFactory *HoneyFactoryCaller) PolFeeCollector(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "polFeeCollector")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PolFeeCollector is a free data retrieval call binding the contract method 0x1e704c63.
//
// Solidity: function polFeeCollector() view returns(address)
func (_HoneyFactory *HoneyFactorySession) PolFeeCollector() (common.Address, error) {
	return _HoneyFactory.Contract.PolFeeCollector(&_HoneyFactory.CallOpts)
}

// PolFeeCollector is a free data retrieval call binding the contract method 0x1e704c63.
//
// Solidity: function polFeeCollector() view returns(address)
func (_HoneyFactory *HoneyFactoryCallerSession) PolFeeCollector() (common.Address, error) {
	return _HoneyFactory.Contract.PolFeeCollector(&_HoneyFactory.CallOpts)
}

// PolFeeCollectorFeeRate is a free data retrieval call binding the contract method 0x9ee61d56.
//
// Solidity: function polFeeCollectorFeeRate() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCaller) PolFeeCollectorFeeRate(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "polFeeCollectorFeeRate")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PolFeeCollectorFeeRate is a free data retrieval call binding the contract method 0x9ee61d56.
//
// Solidity: function polFeeCollectorFeeRate() view returns(uint256)
func (_HoneyFactory *HoneyFactorySession) PolFeeCollectorFeeRate() (*big.Int, error) {
	return _HoneyFactory.Contract.PolFeeCollectorFeeRate(&_HoneyFactory.CallOpts)
}

// PolFeeCollectorFeeRate is a free data retrieval call binding the contract method 0x9ee61d56.
//
// Solidity: function polFeeCollectorFeeRate() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCallerSession) PolFeeCollectorFeeRate() (*big.Int, error) {
	return _HoneyFactory.Contract.PolFeeCollectorFeeRate(&_HoneyFactory.CallOpts)
}

// PriceFeedMaxDelay is a free data retrieval call binding the contract method 0xebaa6545.
//
// Solidity: function priceFeedMaxDelay() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCaller) PriceFeedMaxDelay(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "priceFeedMaxDelay")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PriceFeedMaxDelay is a free data retrieval call binding the contract method 0xebaa6545.
//
// Solidity: function priceFeedMaxDelay() view returns(uint256)
func (_HoneyFactory *HoneyFactorySession) PriceFeedMaxDelay() (*big.Int, error) {
	return _HoneyFactory.Contract.PriceFeedMaxDelay(&_HoneyFactory.CallOpts)
}

// PriceFeedMaxDelay is a free data retrieval call binding the contract method 0xebaa6545.
//
// Solidity: function priceFeedMaxDelay() view returns(uint256)
func (_HoneyFactory *HoneyFactoryCallerSession) PriceFeedMaxDelay() (*big.Int, error) {
	return _HoneyFactory.Contract.PriceFeedMaxDelay(&_HoneyFactory.CallOpts)
}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_HoneyFactory *HoneyFactoryCaller) PriceOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "priceOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_HoneyFactory *HoneyFactorySession) PriceOracle() (common.Address, error) {
	return _HoneyFactory.Contract.PriceOracle(&_HoneyFactory.CallOpts)
}

// PriceOracle is a free data retrieval call binding the contract method 0x2630c12f.
//
// Solidity: function priceOracle() view returns(address)
func (_HoneyFactory *HoneyFactoryCallerSession) PriceOracle() (common.Address, error) {
	return _HoneyFactory.Contract.PriceOracle(&_HoneyFactory.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_HoneyFactory *HoneyFactorySession) ProxiableUUID() ([32]byte, error) {
	return _HoneyFactory.Contract.ProxiableUUID(&_HoneyFactory.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_HoneyFactory *HoneyFactoryCallerSession) ProxiableUUID() ([32]byte, error) {
	return _HoneyFactory.Contract.ProxiableUUID(&_HoneyFactory.CallOpts)
}

// RecapitalizeBalanceThreshold is a free data retrieval call binding the contract method 0x93df0018.
//
// Solidity: function recapitalizeBalanceThreshold(address asset) view returns(uint256 targetBalance)
func (_HoneyFactory *HoneyFactoryCaller) RecapitalizeBalanceThreshold(opts *bind.CallOpts, asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "recapitalizeBalanceThreshold", asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RecapitalizeBalanceThreshold is a free data retrieval call binding the contract method 0x93df0018.
//
// Solidity: function recapitalizeBalanceThreshold(address asset) view returns(uint256 targetBalance)
func (_HoneyFactory *HoneyFactorySession) RecapitalizeBalanceThreshold(asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.RecapitalizeBalanceThreshold(&_HoneyFactory.CallOpts, asset)
}

// RecapitalizeBalanceThreshold is a free data retrieval call binding the contract method 0x93df0018.
//
// Solidity: function recapitalizeBalanceThreshold(address asset) view returns(uint256 targetBalance)
func (_HoneyFactory *HoneyFactoryCallerSession) RecapitalizeBalanceThreshold(asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.RecapitalizeBalanceThreshold(&_HoneyFactory.CallOpts, asset)
}

// RedeemRates is a free data retrieval call binding the contract method 0x2cfb0e10.
//
// Solidity: function redeemRates(address asset) view returns(uint256 rate)
func (_HoneyFactory *HoneyFactoryCaller) RedeemRates(opts *bind.CallOpts, asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "redeemRates", asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RedeemRates is a free data retrieval call binding the contract method 0x2cfb0e10.
//
// Solidity: function redeemRates(address asset) view returns(uint256 rate)
func (_HoneyFactory *HoneyFactorySession) RedeemRates(asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.RedeemRates(&_HoneyFactory.CallOpts, asset)
}

// RedeemRates is a free data retrieval call binding the contract method 0x2cfb0e10.
//
// Solidity: function redeemRates(address asset) view returns(uint256 rate)
func (_HoneyFactory *HoneyFactoryCallerSession) RedeemRates(asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.RedeemRates(&_HoneyFactory.CallOpts, asset)
}

// ReferenceCollateral is a free data retrieval call binding the contract method 0xf68f0c69.
//
// Solidity: function referenceCollateral() view returns(address)
func (_HoneyFactory *HoneyFactoryCaller) ReferenceCollateral(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "referenceCollateral")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ReferenceCollateral is a free data retrieval call binding the contract method 0xf68f0c69.
//
// Solidity: function referenceCollateral() view returns(address)
func (_HoneyFactory *HoneyFactorySession) ReferenceCollateral() (common.Address, error) {
	return _HoneyFactory.Contract.ReferenceCollateral(&_HoneyFactory.CallOpts)
}

// ReferenceCollateral is a free data retrieval call binding the contract method 0xf68f0c69.
//
// Solidity: function referenceCollateral() view returns(address)
func (_HoneyFactory *HoneyFactoryCallerSession) ReferenceCollateral() (common.Address, error) {
	return _HoneyFactory.Contract.ReferenceCollateral(&_HoneyFactory.CallOpts)
}

// RegisteredAssets is a free data retrieval call binding the contract method 0xa083bd3c.
//
// Solidity: function registeredAssets(uint256 ) view returns(address)
func (_HoneyFactory *HoneyFactoryCaller) RegisteredAssets(opts *bind.CallOpts, arg0 *big.Int) (common.Address, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "registeredAssets", arg0)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RegisteredAssets is a free data retrieval call binding the contract method 0xa083bd3c.
//
// Solidity: function registeredAssets(uint256 ) view returns(address)
func (_HoneyFactory *HoneyFactorySession) RegisteredAssets(arg0 *big.Int) (common.Address, error) {
	return _HoneyFactory.Contract.RegisteredAssets(&_HoneyFactory.CallOpts, arg0)
}

// RegisteredAssets is a free data retrieval call binding the contract method 0xa083bd3c.
//
// Solidity: function registeredAssets(uint256 ) view returns(address)
func (_HoneyFactory *HoneyFactoryCallerSession) RegisteredAssets(arg0 *big.Int) (common.Address, error) {
	return _HoneyFactory.Contract.RegisteredAssets(&_HoneyFactory.CallOpts, arg0)
}

// RelativeCap is a free data retrieval call binding the contract method 0xbdb912f3.
//
// Solidity: function relativeCap(address asset) view returns(uint256 limit)
func (_HoneyFactory *HoneyFactoryCaller) RelativeCap(opts *bind.CallOpts, asset common.Address) (*big.Int, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "relativeCap", asset)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RelativeCap is a free data retrieval call binding the contract method 0xbdb912f3.
//
// Solidity: function relativeCap(address asset) view returns(uint256 limit)
func (_HoneyFactory *HoneyFactorySession) RelativeCap(asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.RelativeCap(&_HoneyFactory.CallOpts, asset)
}

// RelativeCap is a free data retrieval call binding the contract method 0xbdb912f3.
//
// Solidity: function relativeCap(address asset) view returns(uint256 limit)
func (_HoneyFactory *HoneyFactoryCallerSession) RelativeCap(asset common.Address) (*big.Int, error) {
	return _HoneyFactory.Contract.RelativeCap(&_HoneyFactory.CallOpts, asset)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_HoneyFactory *HoneyFactoryCaller) SupportsInterface(opts *bind.CallOpts, interfaceId [4]byte) (bool, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "supportsInterface", interfaceId)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_HoneyFactory *HoneyFactorySession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _HoneyFactory.Contract.SupportsInterface(&_HoneyFactory.CallOpts, interfaceId)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 interfaceId) view returns(bool)
func (_HoneyFactory *HoneyFactoryCallerSession) SupportsInterface(interfaceId [4]byte) (bool, error) {
	return _HoneyFactory.Contract.SupportsInterface(&_HoneyFactory.CallOpts, interfaceId)
}

// Vaults is a free data retrieval call binding the contract method 0xa622ee7c.
//
// Solidity: function vaults(address asset) view returns(address vault)
func (_HoneyFactory *HoneyFactoryCaller) Vaults(opts *bind.CallOpts, asset common.Address) (common.Address, error) {
	var out []interface{}
	err := _HoneyFactory.contract.Call(opts, &out, "vaults", asset)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vaults is a free data retrieval call binding the contract method 0xa622ee7c.
//
// Solidity: function vaults(address asset) view returns(address vault)
func (_HoneyFactory *HoneyFactorySession) Vaults(asset common.Address) (common.Address, error) {
	return _HoneyFactory.Contract.Vaults(&_HoneyFactory.CallOpts, asset)
}

// Vaults is a free data retrieval call binding the contract method 0xa622ee7c.
//
// Solidity: function vaults(address asset) view returns(address vault)
func (_HoneyFactory *HoneyFactoryCallerSession) Vaults(asset common.Address) (common.Address, error) {
	return _HoneyFactory.Contract.Vaults(&_HoneyFactory.CallOpts, asset)
}

// CreateVault is a paid mutator transaction binding the contract method 0xb4bd6f46.
//
// Solidity: function createVault(address asset) returns(address vault)
func (_HoneyFactory *HoneyFactoryTransactor) CreateVault(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "createVault", asset)
}

// CreateVault is a paid mutator transaction binding the contract method 0xb4bd6f46.
//
// Solidity: function createVault(address asset) returns(address vault)
func (_HoneyFactory *HoneyFactorySession) CreateVault(asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.CreateVault(&_HoneyFactory.TransactOpts, asset)
}

// CreateVault is a paid mutator transaction binding the contract method 0xb4bd6f46.
//
// Solidity: function createVault(address asset) returns(address vault)
func (_HoneyFactory *HoneyFactoryTransactorSession) CreateVault(asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.CreateVault(&_HoneyFactory.TransactOpts, asset)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_HoneyFactory *HoneyFactoryTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_HoneyFactory *HoneyFactorySession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.GrantRole(&_HoneyFactory.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.GrantRole(&_HoneyFactory.TransactOpts, role, account)
}

// Initialize is a paid mutator transaction binding the contract method 0x1459457a.
//
// Solidity: function initialize(address _governance, address _honey, address _polFeeCollector, address _feeReceiver, address _priceOracle) returns()
func (_HoneyFactory *HoneyFactoryTransactor) Initialize(opts *bind.TransactOpts, _governance common.Address, _honey common.Address, _polFeeCollector common.Address, _feeReceiver common.Address, _priceOracle common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "initialize", _governance, _honey, _polFeeCollector, _feeReceiver, _priceOracle)
}

// Initialize is a paid mutator transaction binding the contract method 0x1459457a.
//
// Solidity: function initialize(address _governance, address _honey, address _polFeeCollector, address _feeReceiver, address _priceOracle) returns()
func (_HoneyFactory *HoneyFactorySession) Initialize(_governance common.Address, _honey common.Address, _polFeeCollector common.Address, _feeReceiver common.Address, _priceOracle common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Initialize(&_HoneyFactory.TransactOpts, _governance, _honey, _polFeeCollector, _feeReceiver, _priceOracle)
}

// Initialize is a paid mutator transaction binding the contract method 0x1459457a.
//
// Solidity: function initialize(address _governance, address _honey, address _polFeeCollector, address _feeReceiver, address _priceOracle) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) Initialize(_governance common.Address, _honey common.Address, _polFeeCollector common.Address, _feeReceiver common.Address, _priceOracle common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Initialize(&_HoneyFactory.TransactOpts, _governance, _honey, _polFeeCollector, _feeReceiver, _priceOracle)
}

// Liquidate is a paid mutator transaction binding the contract method 0x26c01303.
//
// Solidity: function liquidate(address badCollateral, address goodCollateral, uint256 goodAmount) returns(uint256 badAmount)
func (_HoneyFactory *HoneyFactoryTransactor) Liquidate(opts *bind.TransactOpts, badCollateral common.Address, goodCollateral common.Address, goodAmount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "liquidate", badCollateral, goodCollateral, goodAmount)
}

// Liquidate is a paid mutator transaction binding the contract method 0x26c01303.
//
// Solidity: function liquidate(address badCollateral, address goodCollateral, uint256 goodAmount) returns(uint256 badAmount)
func (_HoneyFactory *HoneyFactorySession) Liquidate(badCollateral common.Address, goodCollateral common.Address, goodAmount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Liquidate(&_HoneyFactory.TransactOpts, badCollateral, goodCollateral, goodAmount)
}

// Liquidate is a paid mutator transaction binding the contract method 0x26c01303.
//
// Solidity: function liquidate(address badCollateral, address goodCollateral, uint256 goodAmount) returns(uint256 badAmount)
func (_HoneyFactory *HoneyFactoryTransactorSession) Liquidate(badCollateral common.Address, goodCollateral common.Address, goodAmount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Liquidate(&_HoneyFactory.TransactOpts, badCollateral, goodCollateral, goodAmount)
}

// Mint is a paid mutator transaction binding the contract method 0x328ebaf7.
//
// Solidity: function mint(address asset, uint256 amount, address receiver, bool expectBasketMode) returns(uint256 honeyToMint)
func (_HoneyFactory *HoneyFactoryTransactor) Mint(opts *bind.TransactOpts, asset common.Address, amount *big.Int, receiver common.Address, expectBasketMode bool) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "mint", asset, amount, receiver, expectBasketMode)
}

// Mint is a paid mutator transaction binding the contract method 0x328ebaf7.
//
// Solidity: function mint(address asset, uint256 amount, address receiver, bool expectBasketMode) returns(uint256 honeyToMint)
func (_HoneyFactory *HoneyFactorySession) Mint(asset common.Address, amount *big.Int, receiver common.Address, expectBasketMode bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Mint(&_HoneyFactory.TransactOpts, asset, amount, receiver, expectBasketMode)
}

// Mint is a paid mutator transaction binding the contract method 0x328ebaf7.
//
// Solidity: function mint(address asset, uint256 amount, address receiver, bool expectBasketMode) returns(uint256 honeyToMint)
func (_HoneyFactory *HoneyFactoryTransactorSession) Mint(asset common.Address, amount *big.Int, receiver common.Address, expectBasketMode bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Mint(&_HoneyFactory.TransactOpts, asset, amount, receiver, expectBasketMode)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_HoneyFactory *HoneyFactoryTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_HoneyFactory *HoneyFactorySession) Pause() (*types.Transaction, error) {
	return _HoneyFactory.Contract.Pause(&_HoneyFactory.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) Pause() (*types.Transaction, error) {
	return _HoneyFactory.Contract.Pause(&_HoneyFactory.TransactOpts)
}

// PauseVault is a paid mutator transaction binding the contract method 0xc0bd6f9e.
//
// Solidity: function pauseVault(address asset) returns()
func (_HoneyFactory *HoneyFactoryTransactor) PauseVault(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "pauseVault", asset)
}

// PauseVault is a paid mutator transaction binding the contract method 0xc0bd6f9e.
//
// Solidity: function pauseVault(address asset) returns()
func (_HoneyFactory *HoneyFactorySession) PauseVault(asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.PauseVault(&_HoneyFactory.TransactOpts, asset)
}

// PauseVault is a paid mutator transaction binding the contract method 0xc0bd6f9e.
//
// Solidity: function pauseVault(address asset) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) PauseVault(asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.PauseVault(&_HoneyFactory.TransactOpts, asset)
}

// Recapitalize is a paid mutator transaction binding the contract method 0xe0cda5da.
//
// Solidity: function recapitalize(address asset, uint256 amount) returns()
func (_HoneyFactory *HoneyFactoryTransactor) Recapitalize(opts *bind.TransactOpts, asset common.Address, amount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "recapitalize", asset, amount)
}

// Recapitalize is a paid mutator transaction binding the contract method 0xe0cda5da.
//
// Solidity: function recapitalize(address asset, uint256 amount) returns()
func (_HoneyFactory *HoneyFactorySession) Recapitalize(asset common.Address, amount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Recapitalize(&_HoneyFactory.TransactOpts, asset, amount)
}

// Recapitalize is a paid mutator transaction binding the contract method 0xe0cda5da.
//
// Solidity: function recapitalize(address asset, uint256 amount) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) Recapitalize(asset common.Address, amount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Recapitalize(&_HoneyFactory.TransactOpts, asset, amount)
}

// Redeem is a paid mutator transaction binding the contract method 0xed596315.
//
// Solidity: function redeem(address asset, uint256 honeyAmount, address receiver, bool expectBasketMode) returns(uint256[] redeemed)
func (_HoneyFactory *HoneyFactoryTransactor) Redeem(opts *bind.TransactOpts, asset common.Address, honeyAmount *big.Int, receiver common.Address, expectBasketMode bool) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "redeem", asset, honeyAmount, receiver, expectBasketMode)
}

// Redeem is a paid mutator transaction binding the contract method 0xed596315.
//
// Solidity: function redeem(address asset, uint256 honeyAmount, address receiver, bool expectBasketMode) returns(uint256[] redeemed)
func (_HoneyFactory *HoneyFactorySession) Redeem(asset common.Address, honeyAmount *big.Int, receiver common.Address, expectBasketMode bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Redeem(&_HoneyFactory.TransactOpts, asset, honeyAmount, receiver, expectBasketMode)
}

// Redeem is a paid mutator transaction binding the contract method 0xed596315.
//
// Solidity: function redeem(address asset, uint256 honeyAmount, address receiver, bool expectBasketMode) returns(uint256[] redeemed)
func (_HoneyFactory *HoneyFactoryTransactorSession) Redeem(asset common.Address, honeyAmount *big.Int, receiver common.Address, expectBasketMode bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.Redeem(&_HoneyFactory.TransactOpts, asset, honeyAmount, receiver, expectBasketMode)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_HoneyFactory *HoneyFactoryTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_HoneyFactory *HoneyFactorySession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.RenounceRole(&_HoneyFactory.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.RenounceRole(&_HoneyFactory.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_HoneyFactory *HoneyFactoryTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_HoneyFactory *HoneyFactorySession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.RevokeRole(&_HoneyFactory.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.RevokeRole(&_HoneyFactory.TransactOpts, role, account)
}

// SetCollateralAssetStatus is a paid mutator transaction binding the contract method 0xc1a7b2af.
//
// Solidity: function setCollateralAssetStatus(address asset, bool _isBadCollateral) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetCollateralAssetStatus(opts *bind.TransactOpts, asset common.Address, _isBadCollateral bool) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setCollateralAssetStatus", asset, _isBadCollateral)
}

// SetCollateralAssetStatus is a paid mutator transaction binding the contract method 0xc1a7b2af.
//
// Solidity: function setCollateralAssetStatus(address asset, bool _isBadCollateral) returns()
func (_HoneyFactory *HoneyFactorySession) SetCollateralAssetStatus(asset common.Address, _isBadCollateral bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetCollateralAssetStatus(&_HoneyFactory.TransactOpts, asset, _isBadCollateral)
}

// SetCollateralAssetStatus is a paid mutator transaction binding the contract method 0xc1a7b2af.
//
// Solidity: function setCollateralAssetStatus(address asset, bool _isBadCollateral) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetCollateralAssetStatus(asset common.Address, _isBadCollateral bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetCollateralAssetStatus(&_HoneyFactory.TransactOpts, asset, _isBadCollateral)
}

// SetDepegOffsets is a paid mutator transaction binding the contract method 0x00271801.
//
// Solidity: function setDepegOffsets(address asset, uint256 lowerOffset, uint256 upperOffset) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetDepegOffsets(opts *bind.TransactOpts, asset common.Address, lowerOffset *big.Int, upperOffset *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setDepegOffsets", asset, lowerOffset, upperOffset)
}

// SetDepegOffsets is a paid mutator transaction binding the contract method 0x00271801.
//
// Solidity: function setDepegOffsets(address asset, uint256 lowerOffset, uint256 upperOffset) returns()
func (_HoneyFactory *HoneyFactorySession) SetDepegOffsets(asset common.Address, lowerOffset *big.Int, upperOffset *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetDepegOffsets(&_HoneyFactory.TransactOpts, asset, lowerOffset, upperOffset)
}

// SetDepegOffsets is a paid mutator transaction binding the contract method 0x00271801.
//
// Solidity: function setDepegOffsets(address asset, uint256 lowerOffset, uint256 upperOffset) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetDepegOffsets(asset common.Address, lowerOffset *big.Int, upperOffset *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetDepegOffsets(&_HoneyFactory.TransactOpts, asset, lowerOffset, upperOffset)
}

// SetFeeReceiver is a paid mutator transaction binding the contract method 0xefdcd974.
//
// Solidity: function setFeeReceiver(address _feeReceiver) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetFeeReceiver(opts *bind.TransactOpts, _feeReceiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setFeeReceiver", _feeReceiver)
}

// SetFeeReceiver is a paid mutator transaction binding the contract method 0xefdcd974.
//
// Solidity: function setFeeReceiver(address _feeReceiver) returns()
func (_HoneyFactory *HoneyFactorySession) SetFeeReceiver(_feeReceiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetFeeReceiver(&_HoneyFactory.TransactOpts, _feeReceiver)
}

// SetFeeReceiver is a paid mutator transaction binding the contract method 0xefdcd974.
//
// Solidity: function setFeeReceiver(address _feeReceiver) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetFeeReceiver(_feeReceiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetFeeReceiver(&_HoneyFactory.TransactOpts, _feeReceiver)
}

// SetForcedBasketMode is a paid mutator transaction binding the contract method 0x6fe7f983.
//
// Solidity: function setForcedBasketMode(bool forced) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetForcedBasketMode(opts *bind.TransactOpts, forced bool) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setForcedBasketMode", forced)
}

// SetForcedBasketMode is a paid mutator transaction binding the contract method 0x6fe7f983.
//
// Solidity: function setForcedBasketMode(bool forced) returns()
func (_HoneyFactory *HoneyFactorySession) SetForcedBasketMode(forced bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetForcedBasketMode(&_HoneyFactory.TransactOpts, forced)
}

// SetForcedBasketMode is a paid mutator transaction binding the contract method 0x6fe7f983.
//
// Solidity: function setForcedBasketMode(bool forced) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetForcedBasketMode(forced bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetForcedBasketMode(&_HoneyFactory.TransactOpts, forced)
}

// SetGlobalCap is a paid mutator transaction binding the contract method 0xa71f6f5f.
//
// Solidity: function setGlobalCap(uint256 limit) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetGlobalCap(opts *bind.TransactOpts, limit *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setGlobalCap", limit)
}

// SetGlobalCap is a paid mutator transaction binding the contract method 0xa71f6f5f.
//
// Solidity: function setGlobalCap(uint256 limit) returns()
func (_HoneyFactory *HoneyFactorySession) SetGlobalCap(limit *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetGlobalCap(&_HoneyFactory.TransactOpts, limit)
}

// SetGlobalCap is a paid mutator transaction binding the contract method 0xa71f6f5f.
//
// Solidity: function setGlobalCap(uint256 limit) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetGlobalCap(limit *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetGlobalCap(&_HoneyFactory.TransactOpts, limit)
}

// SetLiquidationEnabled is a paid mutator transaction binding the contract method 0x5f0ccdc2.
//
// Solidity: function setLiquidationEnabled(bool enabled) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetLiquidationEnabled(opts *bind.TransactOpts, enabled bool) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setLiquidationEnabled", enabled)
}

// SetLiquidationEnabled is a paid mutator transaction binding the contract method 0x5f0ccdc2.
//
// Solidity: function setLiquidationEnabled(bool enabled) returns()
func (_HoneyFactory *HoneyFactorySession) SetLiquidationEnabled(enabled bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetLiquidationEnabled(&_HoneyFactory.TransactOpts, enabled)
}

// SetLiquidationEnabled is a paid mutator transaction binding the contract method 0x5f0ccdc2.
//
// Solidity: function setLiquidationEnabled(bool enabled) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetLiquidationEnabled(enabled bool) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetLiquidationEnabled(&_HoneyFactory.TransactOpts, enabled)
}

// SetLiquidationRate is a paid mutator transaction binding the contract method 0xa3bc2385.
//
// Solidity: function setLiquidationRate(address asset, uint256 extraRate) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetLiquidationRate(opts *bind.TransactOpts, asset common.Address, extraRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setLiquidationRate", asset, extraRate)
}

// SetLiquidationRate is a paid mutator transaction binding the contract method 0xa3bc2385.
//
// Solidity: function setLiquidationRate(address asset, uint256 extraRate) returns()
func (_HoneyFactory *HoneyFactorySession) SetLiquidationRate(asset common.Address, extraRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetLiquidationRate(&_HoneyFactory.TransactOpts, asset, extraRate)
}

// SetLiquidationRate is a paid mutator transaction binding the contract method 0xa3bc2385.
//
// Solidity: function setLiquidationRate(address asset, uint256 extraRate) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetLiquidationRate(asset common.Address, extraRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetLiquidationRate(&_HoneyFactory.TransactOpts, asset, extraRate)
}

// SetMaxFeedDelay is a paid mutator transaction binding the contract method 0xab6636ec.
//
// Solidity: function setMaxFeedDelay(uint256 maxTolerance) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetMaxFeedDelay(opts *bind.TransactOpts, maxTolerance *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setMaxFeedDelay", maxTolerance)
}

// SetMaxFeedDelay is a paid mutator transaction binding the contract method 0xab6636ec.
//
// Solidity: function setMaxFeedDelay(uint256 maxTolerance) returns()
func (_HoneyFactory *HoneyFactorySession) SetMaxFeedDelay(maxTolerance *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetMaxFeedDelay(&_HoneyFactory.TransactOpts, maxTolerance)
}

// SetMaxFeedDelay is a paid mutator transaction binding the contract method 0xab6636ec.
//
// Solidity: function setMaxFeedDelay(uint256 maxTolerance) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetMaxFeedDelay(maxTolerance *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetMaxFeedDelay(&_HoneyFactory.TransactOpts, maxTolerance)
}

// SetMinSharesToRecapitalize is a paid mutator transaction binding the contract method 0xaba1f541.
//
// Solidity: function setMinSharesToRecapitalize(uint256 minSharesAmount) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetMinSharesToRecapitalize(opts *bind.TransactOpts, minSharesAmount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setMinSharesToRecapitalize", minSharesAmount)
}

// SetMinSharesToRecapitalize is a paid mutator transaction binding the contract method 0xaba1f541.
//
// Solidity: function setMinSharesToRecapitalize(uint256 minSharesAmount) returns()
func (_HoneyFactory *HoneyFactorySession) SetMinSharesToRecapitalize(minSharesAmount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetMinSharesToRecapitalize(&_HoneyFactory.TransactOpts, minSharesAmount)
}

// SetMinSharesToRecapitalize is a paid mutator transaction binding the contract method 0xaba1f541.
//
// Solidity: function setMinSharesToRecapitalize(uint256 minSharesAmount) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetMinSharesToRecapitalize(minSharesAmount *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetMinSharesToRecapitalize(&_HoneyFactory.TransactOpts, minSharesAmount)
}

// SetMintRate is a paid mutator transaction binding the contract method 0xf91d65af.
//
// Solidity: function setMintRate(address asset, uint256 mintRate) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetMintRate(opts *bind.TransactOpts, asset common.Address, mintRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setMintRate", asset, mintRate)
}

// SetMintRate is a paid mutator transaction binding the contract method 0xf91d65af.
//
// Solidity: function setMintRate(address asset, uint256 mintRate) returns()
func (_HoneyFactory *HoneyFactorySession) SetMintRate(asset common.Address, mintRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetMintRate(&_HoneyFactory.TransactOpts, asset, mintRate)
}

// SetMintRate is a paid mutator transaction binding the contract method 0xf91d65af.
//
// Solidity: function setMintRate(address asset, uint256 mintRate) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetMintRate(asset common.Address, mintRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetMintRate(&_HoneyFactory.TransactOpts, asset, mintRate)
}

// SetPOLFeeCollector is a paid mutator transaction binding the contract method 0xf0f15132.
//
// Solidity: function setPOLFeeCollector(address _polFeeCollector) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetPOLFeeCollector(opts *bind.TransactOpts, _polFeeCollector common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setPOLFeeCollector", _polFeeCollector)
}

// SetPOLFeeCollector is a paid mutator transaction binding the contract method 0xf0f15132.
//
// Solidity: function setPOLFeeCollector(address _polFeeCollector) returns()
func (_HoneyFactory *HoneyFactorySession) SetPOLFeeCollector(_polFeeCollector common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetPOLFeeCollector(&_HoneyFactory.TransactOpts, _polFeeCollector)
}

// SetPOLFeeCollector is a paid mutator transaction binding the contract method 0xf0f15132.
//
// Solidity: function setPOLFeeCollector(address _polFeeCollector) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetPOLFeeCollector(_polFeeCollector common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetPOLFeeCollector(&_HoneyFactory.TransactOpts, _polFeeCollector)
}

// SetPOLFeeCollectorFeeRate is a paid mutator transaction binding the contract method 0x503b9e59.
//
// Solidity: function setPOLFeeCollectorFeeRate(uint256 _polFeeCollectorFeeRate) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetPOLFeeCollectorFeeRate(opts *bind.TransactOpts, _polFeeCollectorFeeRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setPOLFeeCollectorFeeRate", _polFeeCollectorFeeRate)
}

// SetPOLFeeCollectorFeeRate is a paid mutator transaction binding the contract method 0x503b9e59.
//
// Solidity: function setPOLFeeCollectorFeeRate(uint256 _polFeeCollectorFeeRate) returns()
func (_HoneyFactory *HoneyFactorySession) SetPOLFeeCollectorFeeRate(_polFeeCollectorFeeRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetPOLFeeCollectorFeeRate(&_HoneyFactory.TransactOpts, _polFeeCollectorFeeRate)
}

// SetPOLFeeCollectorFeeRate is a paid mutator transaction binding the contract method 0x503b9e59.
//
// Solidity: function setPOLFeeCollectorFeeRate(uint256 _polFeeCollectorFeeRate) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetPOLFeeCollectorFeeRate(_polFeeCollectorFeeRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetPOLFeeCollectorFeeRate(&_HoneyFactory.TransactOpts, _polFeeCollectorFeeRate)
}

// SetPriceOracle is a paid mutator transaction binding the contract method 0x530e784f.
//
// Solidity: function setPriceOracle(address priceOracle_) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetPriceOracle(opts *bind.TransactOpts, priceOracle_ common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setPriceOracle", priceOracle_)
}

// SetPriceOracle is a paid mutator transaction binding the contract method 0x530e784f.
//
// Solidity: function setPriceOracle(address priceOracle_) returns()
func (_HoneyFactory *HoneyFactorySession) SetPriceOracle(priceOracle_ common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetPriceOracle(&_HoneyFactory.TransactOpts, priceOracle_)
}

// SetPriceOracle is a paid mutator transaction binding the contract method 0x530e784f.
//
// Solidity: function setPriceOracle(address priceOracle_) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetPriceOracle(priceOracle_ common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetPriceOracle(&_HoneyFactory.TransactOpts, priceOracle_)
}

// SetRecapitalizeBalanceThreshold is a paid mutator transaction binding the contract method 0x0aa4f4cd.
//
// Solidity: function setRecapitalizeBalanceThreshold(address asset, uint256 target) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetRecapitalizeBalanceThreshold(opts *bind.TransactOpts, asset common.Address, target *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setRecapitalizeBalanceThreshold", asset, target)
}

// SetRecapitalizeBalanceThreshold is a paid mutator transaction binding the contract method 0x0aa4f4cd.
//
// Solidity: function setRecapitalizeBalanceThreshold(address asset, uint256 target) returns()
func (_HoneyFactory *HoneyFactorySession) SetRecapitalizeBalanceThreshold(asset common.Address, target *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetRecapitalizeBalanceThreshold(&_HoneyFactory.TransactOpts, asset, target)
}

// SetRecapitalizeBalanceThreshold is a paid mutator transaction binding the contract method 0x0aa4f4cd.
//
// Solidity: function setRecapitalizeBalanceThreshold(address asset, uint256 target) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetRecapitalizeBalanceThreshold(asset common.Address, target *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetRecapitalizeBalanceThreshold(&_HoneyFactory.TransactOpts, asset, target)
}

// SetRedeemRate is a paid mutator transaction binding the contract method 0xabab398a.
//
// Solidity: function setRedeemRate(address asset, uint256 redeemRate) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetRedeemRate(opts *bind.TransactOpts, asset common.Address, redeemRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setRedeemRate", asset, redeemRate)
}

// SetRedeemRate is a paid mutator transaction binding the contract method 0xabab398a.
//
// Solidity: function setRedeemRate(address asset, uint256 redeemRate) returns()
func (_HoneyFactory *HoneyFactorySession) SetRedeemRate(asset common.Address, redeemRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetRedeemRate(&_HoneyFactory.TransactOpts, asset, redeemRate)
}

// SetRedeemRate is a paid mutator transaction binding the contract method 0xabab398a.
//
// Solidity: function setRedeemRate(address asset, uint256 redeemRate) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetRedeemRate(asset common.Address, redeemRate *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetRedeemRate(&_HoneyFactory.TransactOpts, asset, redeemRate)
}

// SetReferenceCollateral is a paid mutator transaction binding the contract method 0x4af471be.
//
// Solidity: function setReferenceCollateral(address asset) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetReferenceCollateral(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setReferenceCollateral", asset)
}

// SetReferenceCollateral is a paid mutator transaction binding the contract method 0x4af471be.
//
// Solidity: function setReferenceCollateral(address asset) returns()
func (_HoneyFactory *HoneyFactorySession) SetReferenceCollateral(asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetReferenceCollateral(&_HoneyFactory.TransactOpts, asset)
}

// SetReferenceCollateral is a paid mutator transaction binding the contract method 0x4af471be.
//
// Solidity: function setReferenceCollateral(address asset) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetReferenceCollateral(asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetReferenceCollateral(&_HoneyFactory.TransactOpts, asset)
}

// SetRelativeCap is a paid mutator transaction binding the contract method 0xe2a02536.
//
// Solidity: function setRelativeCap(address asset, uint256 limit) returns()
func (_HoneyFactory *HoneyFactoryTransactor) SetRelativeCap(opts *bind.TransactOpts, asset common.Address, limit *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "setRelativeCap", asset, limit)
}

// SetRelativeCap is a paid mutator transaction binding the contract method 0xe2a02536.
//
// Solidity: function setRelativeCap(address asset, uint256 limit) returns()
func (_HoneyFactory *HoneyFactorySession) SetRelativeCap(asset common.Address, limit *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetRelativeCap(&_HoneyFactory.TransactOpts, asset, limit)
}

// SetRelativeCap is a paid mutator transaction binding the contract method 0xe2a02536.
//
// Solidity: function setRelativeCap(address asset, uint256 limit) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) SetRelativeCap(asset common.Address, limit *big.Int) (*types.Transaction, error) {
	return _HoneyFactory.Contract.SetRelativeCap(&_HoneyFactory.TransactOpts, asset, limit)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_HoneyFactory *HoneyFactoryTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_HoneyFactory *HoneyFactorySession) Unpause() (*types.Transaction, error) {
	return _HoneyFactory.Contract.Unpause(&_HoneyFactory.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) Unpause() (*types.Transaction, error) {
	return _HoneyFactory.Contract.Unpause(&_HoneyFactory.TransactOpts)
}

// UnpauseVault is a paid mutator transaction binding the contract method 0x2efbab2c.
//
// Solidity: function unpauseVault(address asset) returns()
func (_HoneyFactory *HoneyFactoryTransactor) UnpauseVault(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "unpauseVault", asset)
}

// UnpauseVault is a paid mutator transaction binding the contract method 0x2efbab2c.
//
// Solidity: function unpauseVault(address asset) returns()
func (_HoneyFactory *HoneyFactorySession) UnpauseVault(asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.UnpauseVault(&_HoneyFactory.TransactOpts, asset)
}

// UnpauseVault is a paid mutator transaction binding the contract method 0x2efbab2c.
//
// Solidity: function unpauseVault(address asset) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) UnpauseVault(asset common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.UnpauseVault(&_HoneyFactory.TransactOpts, asset)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_HoneyFactory *HoneyFactoryTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_HoneyFactory *HoneyFactorySession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _HoneyFactory.Contract.UpgradeToAndCall(&_HoneyFactory.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _HoneyFactory.Contract.UpgradeToAndCall(&_HoneyFactory.TransactOpts, newImplementation, data)
}

// WithdrawAllFees is a paid mutator transaction binding the contract method 0x4c179042.
//
// Solidity: function withdrawAllFees(address receiver) returns()
func (_HoneyFactory *HoneyFactoryTransactor) WithdrawAllFees(opts *bind.TransactOpts, receiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "withdrawAllFees", receiver)
}

// WithdrawAllFees is a paid mutator transaction binding the contract method 0x4c179042.
//
// Solidity: function withdrawAllFees(address receiver) returns()
func (_HoneyFactory *HoneyFactorySession) WithdrawAllFees(receiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.WithdrawAllFees(&_HoneyFactory.TransactOpts, receiver)
}

// WithdrawAllFees is a paid mutator transaction binding the contract method 0x4c179042.
//
// Solidity: function withdrawAllFees(address receiver) returns()
func (_HoneyFactory *HoneyFactoryTransactorSession) WithdrawAllFees(receiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.WithdrawAllFees(&_HoneyFactory.TransactOpts, receiver)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xc879c6d8.
//
// Solidity: function withdrawFee(address asset, address receiver) returns(uint256 assets)
func (_HoneyFactory *HoneyFactoryTransactor) WithdrawFee(opts *bind.TransactOpts, asset common.Address, receiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.contract.Transact(opts, "withdrawFee", asset, receiver)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xc879c6d8.
//
// Solidity: function withdrawFee(address asset, address receiver) returns(uint256 assets)
func (_HoneyFactory *HoneyFactorySession) WithdrawFee(asset common.Address, receiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.WithdrawFee(&_HoneyFactory.TransactOpts, asset, receiver)
}

// WithdrawFee is a paid mutator transaction binding the contract method 0xc879c6d8.
//
// Solidity: function withdrawFee(address asset, address receiver) returns(uint256 assets)
func (_HoneyFactory *HoneyFactoryTransactorSession) WithdrawFee(asset common.Address, receiver common.Address) (*types.Transaction, error) {
	return _HoneyFactory.Contract.WithdrawFee(&_HoneyFactory.TransactOpts, asset, receiver)
}

// HoneyFactoryBasketModeForcedIterator is returned from FilterBasketModeForced and is used to iterate over the raw logs and unpacked data for BasketModeForced events raised by the HoneyFactory contract.
type HoneyFactoryBasketModeForcedIterator struct {
	Event *HoneyFactoryBasketModeForced // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryBasketModeForcedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryBasketModeForced)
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
		it.Event = new(HoneyFactoryBasketModeForced)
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
func (it *HoneyFactoryBasketModeForcedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryBasketModeForcedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryBasketModeForced represents a BasketModeForced event raised by the HoneyFactory contract.
type HoneyFactoryBasketModeForced struct {
	Forced bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBasketModeForced is a free log retrieval operation binding the contract event 0x6878ba22919d474f18a1cf56ab9f49ca783696ab22be08ae3b69494c432ec2cc.
//
// Solidity: event BasketModeForced(bool forced)
func (_HoneyFactory *HoneyFactoryFilterer) FilterBasketModeForced(opts *bind.FilterOpts) (*HoneyFactoryBasketModeForcedIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "BasketModeForced")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryBasketModeForcedIterator{contract: _HoneyFactory.contract, event: "BasketModeForced", logs: logs, sub: sub}, nil
}

// WatchBasketModeForced is a free log subscription operation binding the contract event 0x6878ba22919d474f18a1cf56ab9f49ca783696ab22be08ae3b69494c432ec2cc.
//
// Solidity: event BasketModeForced(bool forced)
func (_HoneyFactory *HoneyFactoryFilterer) WatchBasketModeForced(opts *bind.WatchOpts, sink chan<- *HoneyFactoryBasketModeForced) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "BasketModeForced")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryBasketModeForced)
				if err := _HoneyFactory.contract.UnpackLog(event, "BasketModeForced", log); err != nil {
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

// ParseBasketModeForced is a log parse operation binding the contract event 0x6878ba22919d474f18a1cf56ab9f49ca783696ab22be08ae3b69494c432ec2cc.
//
// Solidity: event BasketModeForced(bool forced)
func (_HoneyFactory *HoneyFactoryFilterer) ParseBasketModeForced(log types.Log) (*HoneyFactoryBasketModeForced, error) {
	event := new(HoneyFactoryBasketModeForced)
	if err := _HoneyFactory.contract.UnpackLog(event, "BasketModeForced", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryCollateralAssetStatusSetIterator is returned from FilterCollateralAssetStatusSet and is used to iterate over the raw logs and unpacked data for CollateralAssetStatusSet events raised by the HoneyFactory contract.
type HoneyFactoryCollateralAssetStatusSetIterator struct {
	Event *HoneyFactoryCollateralAssetStatusSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryCollateralAssetStatusSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryCollateralAssetStatusSet)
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
		it.Event = new(HoneyFactoryCollateralAssetStatusSet)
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
func (it *HoneyFactoryCollateralAssetStatusSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryCollateralAssetStatusSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryCollateralAssetStatusSet represents a CollateralAssetStatusSet event raised by the HoneyFactory contract.
type HoneyFactoryCollateralAssetStatusSet struct {
	Asset           common.Address
	IsBadCollateral bool
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterCollateralAssetStatusSet is a free log retrieval operation binding the contract event 0xd2f5128538548a810c4735697cdd8ea509b0d233102362e242063283126400b8.
//
// Solidity: event CollateralAssetStatusSet(address indexed asset, bool isBadCollateral)
func (_HoneyFactory *HoneyFactoryFilterer) FilterCollateralAssetStatusSet(opts *bind.FilterOpts, asset []common.Address) (*HoneyFactoryCollateralAssetStatusSetIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "CollateralAssetStatusSet", assetRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryCollateralAssetStatusSetIterator{contract: _HoneyFactory.contract, event: "CollateralAssetStatusSet", logs: logs, sub: sub}, nil
}

// WatchCollateralAssetStatusSet is a free log subscription operation binding the contract event 0xd2f5128538548a810c4735697cdd8ea509b0d233102362e242063283126400b8.
//
// Solidity: event CollateralAssetStatusSet(address indexed asset, bool isBadCollateral)
func (_HoneyFactory *HoneyFactoryFilterer) WatchCollateralAssetStatusSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryCollateralAssetStatusSet, asset []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "CollateralAssetStatusSet", assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryCollateralAssetStatusSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "CollateralAssetStatusSet", log); err != nil {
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

// ParseCollateralAssetStatusSet is a log parse operation binding the contract event 0xd2f5128538548a810c4735697cdd8ea509b0d233102362e242063283126400b8.
//
// Solidity: event CollateralAssetStatusSet(address indexed asset, bool isBadCollateral)
func (_HoneyFactory *HoneyFactoryFilterer) ParseCollateralAssetStatusSet(log types.Log) (*HoneyFactoryCollateralAssetStatusSet, error) {
	event := new(HoneyFactoryCollateralAssetStatusSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "CollateralAssetStatusSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryCollectedFeeWithdrawnIterator is returned from FilterCollectedFeeWithdrawn and is used to iterate over the raw logs and unpacked data for CollectedFeeWithdrawn events raised by the HoneyFactory contract.
type HoneyFactoryCollectedFeeWithdrawnIterator struct {
	Event *HoneyFactoryCollectedFeeWithdrawn // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryCollectedFeeWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryCollectedFeeWithdrawn)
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
		it.Event = new(HoneyFactoryCollectedFeeWithdrawn)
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
func (it *HoneyFactoryCollectedFeeWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryCollectedFeeWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryCollectedFeeWithdrawn represents a CollectedFeeWithdrawn event raised by the HoneyFactory contract.
type HoneyFactoryCollectedFeeWithdrawn struct {
	Asset    common.Address
	Receiver common.Address
	Shares   *big.Int
	Assets   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCollectedFeeWithdrawn is a free log retrieval operation binding the contract event 0xd7df942c87bc524ccb17249639699aa79ede0bfadd2bea503ce279f993479150.
//
// Solidity: event CollectedFeeWithdrawn(address indexed asset, address indexed receiver, uint256 shares, uint256 assets)
func (_HoneyFactory *HoneyFactoryFilterer) FilterCollectedFeeWithdrawn(opts *bind.FilterOpts, asset []common.Address, receiver []common.Address) (*HoneyFactoryCollectedFeeWithdrawnIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "CollectedFeeWithdrawn", assetRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryCollectedFeeWithdrawnIterator{contract: _HoneyFactory.contract, event: "CollectedFeeWithdrawn", logs: logs, sub: sub}, nil
}

// WatchCollectedFeeWithdrawn is a free log subscription operation binding the contract event 0xd7df942c87bc524ccb17249639699aa79ede0bfadd2bea503ce279f993479150.
//
// Solidity: event CollectedFeeWithdrawn(address indexed asset, address indexed receiver, uint256 shares, uint256 assets)
func (_HoneyFactory *HoneyFactoryFilterer) WatchCollectedFeeWithdrawn(opts *bind.WatchOpts, sink chan<- *HoneyFactoryCollectedFeeWithdrawn, asset []common.Address, receiver []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "CollectedFeeWithdrawn", assetRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryCollectedFeeWithdrawn)
				if err := _HoneyFactory.contract.UnpackLog(event, "CollectedFeeWithdrawn", log); err != nil {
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

// ParseCollectedFeeWithdrawn is a log parse operation binding the contract event 0xd7df942c87bc524ccb17249639699aa79ede0bfadd2bea503ce279f993479150.
//
// Solidity: event CollectedFeeWithdrawn(address indexed asset, address indexed receiver, uint256 shares, uint256 assets)
func (_HoneyFactory *HoneyFactoryFilterer) ParseCollectedFeeWithdrawn(log types.Log) (*HoneyFactoryCollectedFeeWithdrawn, error) {
	event := new(HoneyFactoryCollectedFeeWithdrawn)
	if err := _HoneyFactory.contract.UnpackLog(event, "CollectedFeeWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryDepegOffsetsSetIterator is returned from FilterDepegOffsetsSet and is used to iterate over the raw logs and unpacked data for DepegOffsetsSet events raised by the HoneyFactory contract.
type HoneyFactoryDepegOffsetsSetIterator struct {
	Event *HoneyFactoryDepegOffsetsSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryDepegOffsetsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryDepegOffsetsSet)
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
		it.Event = new(HoneyFactoryDepegOffsetsSet)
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
func (it *HoneyFactoryDepegOffsetsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryDepegOffsetsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryDepegOffsetsSet represents a DepegOffsetsSet event raised by the HoneyFactory contract.
type HoneyFactoryDepegOffsetsSet struct {
	Asset common.Address
	Lower *big.Int
	Upper *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterDepegOffsetsSet is a free log retrieval operation binding the contract event 0xb360fe75f417722278b8ed353f0abcd3c5a6776faaa82a07b12047fa2ef3926e.
//
// Solidity: event DepegOffsetsSet(address asset, uint256 lower, uint256 upper)
func (_HoneyFactory *HoneyFactoryFilterer) FilterDepegOffsetsSet(opts *bind.FilterOpts) (*HoneyFactoryDepegOffsetsSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "DepegOffsetsSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryDepegOffsetsSetIterator{contract: _HoneyFactory.contract, event: "DepegOffsetsSet", logs: logs, sub: sub}, nil
}

// WatchDepegOffsetsSet is a free log subscription operation binding the contract event 0xb360fe75f417722278b8ed353f0abcd3c5a6776faaa82a07b12047fa2ef3926e.
//
// Solidity: event DepegOffsetsSet(address asset, uint256 lower, uint256 upper)
func (_HoneyFactory *HoneyFactoryFilterer) WatchDepegOffsetsSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryDepegOffsetsSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "DepegOffsetsSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryDepegOffsetsSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "DepegOffsetsSet", log); err != nil {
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

// ParseDepegOffsetsSet is a log parse operation binding the contract event 0xb360fe75f417722278b8ed353f0abcd3c5a6776faaa82a07b12047fa2ef3926e.
//
// Solidity: event DepegOffsetsSet(address asset, uint256 lower, uint256 upper)
func (_HoneyFactory *HoneyFactoryFilterer) ParseDepegOffsetsSet(log types.Log) (*HoneyFactoryDepegOffsetsSet, error) {
	event := new(HoneyFactoryDepegOffsetsSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "DepegOffsetsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryFeeReceiverSetIterator is returned from FilterFeeReceiverSet and is used to iterate over the raw logs and unpacked data for FeeReceiverSet events raised by the HoneyFactory contract.
type HoneyFactoryFeeReceiverSetIterator struct {
	Event *HoneyFactoryFeeReceiverSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryFeeReceiverSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryFeeReceiverSet)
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
		it.Event = new(HoneyFactoryFeeReceiverSet)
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
func (it *HoneyFactoryFeeReceiverSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryFeeReceiverSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryFeeReceiverSet represents a FeeReceiverSet event raised by the HoneyFactory contract.
type HoneyFactoryFeeReceiverSet struct {
	FeeReceiver common.Address
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFeeReceiverSet is a free log retrieval operation binding the contract event 0xbdf37c276f641820b141429d245add2552b4118c0866e5a78638e3de5ef18d9d.
//
// Solidity: event FeeReceiverSet(address indexed feeReceiver)
func (_HoneyFactory *HoneyFactoryFilterer) FilterFeeReceiverSet(opts *bind.FilterOpts, feeReceiver []common.Address) (*HoneyFactoryFeeReceiverSetIterator, error) {

	var feeReceiverRule []interface{}
	for _, feeReceiverItem := range feeReceiver {
		feeReceiverRule = append(feeReceiverRule, feeReceiverItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "FeeReceiverSet", feeReceiverRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryFeeReceiverSetIterator{contract: _HoneyFactory.contract, event: "FeeReceiverSet", logs: logs, sub: sub}, nil
}

// WatchFeeReceiverSet is a free log subscription operation binding the contract event 0xbdf37c276f641820b141429d245add2552b4118c0866e5a78638e3de5ef18d9d.
//
// Solidity: event FeeReceiverSet(address indexed feeReceiver)
func (_HoneyFactory *HoneyFactoryFilterer) WatchFeeReceiverSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryFeeReceiverSet, feeReceiver []common.Address) (event.Subscription, error) {

	var feeReceiverRule []interface{}
	for _, feeReceiverItem := range feeReceiver {
		feeReceiverRule = append(feeReceiverRule, feeReceiverItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "FeeReceiverSet", feeReceiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryFeeReceiverSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "FeeReceiverSet", log); err != nil {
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

// ParseFeeReceiverSet is a log parse operation binding the contract event 0xbdf37c276f641820b141429d245add2552b4118c0866e5a78638e3de5ef18d9d.
//
// Solidity: event FeeReceiverSet(address indexed feeReceiver)
func (_HoneyFactory *HoneyFactoryFilterer) ParseFeeReceiverSet(log types.Log) (*HoneyFactoryFeeReceiverSet, error) {
	event := new(HoneyFactoryFeeReceiverSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "FeeReceiverSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryGlobalCapSetIterator is returned from FilterGlobalCapSet and is used to iterate over the raw logs and unpacked data for GlobalCapSet events raised by the HoneyFactory contract.
type HoneyFactoryGlobalCapSetIterator struct {
	Event *HoneyFactoryGlobalCapSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryGlobalCapSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryGlobalCapSet)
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
		it.Event = new(HoneyFactoryGlobalCapSet)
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
func (it *HoneyFactoryGlobalCapSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryGlobalCapSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryGlobalCapSet represents a GlobalCapSet event raised by the HoneyFactory contract.
type HoneyFactoryGlobalCapSet struct {
	GlobalCap *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterGlobalCapSet is a free log retrieval operation binding the contract event 0xc11aa203f3c2e8b31d562bf3a9147fd82d486434a853f17239394afb0bd6bea3.
//
// Solidity: event GlobalCapSet(uint256 globalCap)
func (_HoneyFactory *HoneyFactoryFilterer) FilterGlobalCapSet(opts *bind.FilterOpts) (*HoneyFactoryGlobalCapSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "GlobalCapSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryGlobalCapSetIterator{contract: _HoneyFactory.contract, event: "GlobalCapSet", logs: logs, sub: sub}, nil
}

// WatchGlobalCapSet is a free log subscription operation binding the contract event 0xc11aa203f3c2e8b31d562bf3a9147fd82d486434a853f17239394afb0bd6bea3.
//
// Solidity: event GlobalCapSet(uint256 globalCap)
func (_HoneyFactory *HoneyFactoryFilterer) WatchGlobalCapSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryGlobalCapSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "GlobalCapSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryGlobalCapSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "GlobalCapSet", log); err != nil {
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

// ParseGlobalCapSet is a log parse operation binding the contract event 0xc11aa203f3c2e8b31d562bf3a9147fd82d486434a853f17239394afb0bd6bea3.
//
// Solidity: event GlobalCapSet(uint256 globalCap)
func (_HoneyFactory *HoneyFactoryFilterer) ParseGlobalCapSet(log types.Log) (*HoneyFactoryGlobalCapSet, error) {
	event := new(HoneyFactoryGlobalCapSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "GlobalCapSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryHoneyMintedIterator is returned from FilterHoneyMinted and is used to iterate over the raw logs and unpacked data for HoneyMinted events raised by the HoneyFactory contract.
type HoneyFactoryHoneyMintedIterator struct {
	Event *HoneyFactoryHoneyMinted // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryHoneyMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryHoneyMinted)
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
		it.Event = new(HoneyFactoryHoneyMinted)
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
func (it *HoneyFactoryHoneyMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryHoneyMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryHoneyMinted represents a HoneyMinted event raised by the HoneyFactory contract.
type HoneyFactoryHoneyMinted struct {
	From        common.Address
	To          common.Address
	Asset       common.Address
	AssetAmount *big.Int
	MintAmount  *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterHoneyMinted is a free log retrieval operation binding the contract event 0x5bf1ae7c4c81d8f51bd6f74471f2622d4952dfeca98ba4f9f0da428b2f84edf5.
//
// Solidity: event HoneyMinted(address indexed from, address indexed to, address indexed asset, uint256 assetAmount, uint256 mintAmount)
func (_HoneyFactory *HoneyFactoryFilterer) FilterHoneyMinted(opts *bind.FilterOpts, from []common.Address, to []common.Address, asset []common.Address) (*HoneyFactoryHoneyMintedIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "HoneyMinted", fromRule, toRule, assetRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryHoneyMintedIterator{contract: _HoneyFactory.contract, event: "HoneyMinted", logs: logs, sub: sub}, nil
}

// WatchHoneyMinted is a free log subscription operation binding the contract event 0x5bf1ae7c4c81d8f51bd6f74471f2622d4952dfeca98ba4f9f0da428b2f84edf5.
//
// Solidity: event HoneyMinted(address indexed from, address indexed to, address indexed asset, uint256 assetAmount, uint256 mintAmount)
func (_HoneyFactory *HoneyFactoryFilterer) WatchHoneyMinted(opts *bind.WatchOpts, sink chan<- *HoneyFactoryHoneyMinted, from []common.Address, to []common.Address, asset []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "HoneyMinted", fromRule, toRule, assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryHoneyMinted)
				if err := _HoneyFactory.contract.UnpackLog(event, "HoneyMinted", log); err != nil {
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

// ParseHoneyMinted is a log parse operation binding the contract event 0x5bf1ae7c4c81d8f51bd6f74471f2622d4952dfeca98ba4f9f0da428b2f84edf5.
//
// Solidity: event HoneyMinted(address indexed from, address indexed to, address indexed asset, uint256 assetAmount, uint256 mintAmount)
func (_HoneyFactory *HoneyFactoryFilterer) ParseHoneyMinted(log types.Log) (*HoneyFactoryHoneyMinted, error) {
	event := new(HoneyFactoryHoneyMinted)
	if err := _HoneyFactory.contract.UnpackLog(event, "HoneyMinted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryHoneyRedeemedIterator is returned from FilterHoneyRedeemed and is used to iterate over the raw logs and unpacked data for HoneyRedeemed events raised by the HoneyFactory contract.
type HoneyFactoryHoneyRedeemedIterator struct {
	Event *HoneyFactoryHoneyRedeemed // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryHoneyRedeemedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryHoneyRedeemed)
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
		it.Event = new(HoneyFactoryHoneyRedeemed)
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
func (it *HoneyFactoryHoneyRedeemedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryHoneyRedeemedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryHoneyRedeemed represents a HoneyRedeemed event raised by the HoneyFactory contract.
type HoneyFactoryHoneyRedeemed struct {
	From         common.Address
	To           common.Address
	Asset        common.Address
	AssetAmount  *big.Int
	RedeemAmount *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterHoneyRedeemed is a free log retrieval operation binding the contract event 0x86a824fd3cfb472a44138f5f76db0a4642f87a88cee775c39d3f865f4c03bdaa.
//
// Solidity: event HoneyRedeemed(address indexed from, address indexed to, address indexed asset, uint256 assetAmount, uint256 redeemAmount)
func (_HoneyFactory *HoneyFactoryFilterer) FilterHoneyRedeemed(opts *bind.FilterOpts, from []common.Address, to []common.Address, asset []common.Address) (*HoneyFactoryHoneyRedeemedIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "HoneyRedeemed", fromRule, toRule, assetRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryHoneyRedeemedIterator{contract: _HoneyFactory.contract, event: "HoneyRedeemed", logs: logs, sub: sub}, nil
}

// WatchHoneyRedeemed is a free log subscription operation binding the contract event 0x86a824fd3cfb472a44138f5f76db0a4642f87a88cee775c39d3f865f4c03bdaa.
//
// Solidity: event HoneyRedeemed(address indexed from, address indexed to, address indexed asset, uint256 assetAmount, uint256 redeemAmount)
func (_HoneyFactory *HoneyFactoryFilterer) WatchHoneyRedeemed(opts *bind.WatchOpts, sink chan<- *HoneyFactoryHoneyRedeemed, from []common.Address, to []common.Address, asset []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "HoneyRedeemed", fromRule, toRule, assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryHoneyRedeemed)
				if err := _HoneyFactory.contract.UnpackLog(event, "HoneyRedeemed", log); err != nil {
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

// ParseHoneyRedeemed is a log parse operation binding the contract event 0x86a824fd3cfb472a44138f5f76db0a4642f87a88cee775c39d3f865f4c03bdaa.
//
// Solidity: event HoneyRedeemed(address indexed from, address indexed to, address indexed asset, uint256 assetAmount, uint256 redeemAmount)
func (_HoneyFactory *HoneyFactoryFilterer) ParseHoneyRedeemed(log types.Log) (*HoneyFactoryHoneyRedeemed, error) {
	event := new(HoneyFactoryHoneyRedeemed)
	if err := _HoneyFactory.contract.UnpackLog(event, "HoneyRedeemed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the HoneyFactory contract.
type HoneyFactoryInitializedIterator struct {
	Event *HoneyFactoryInitialized // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryInitialized)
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
		it.Event = new(HoneyFactoryInitialized)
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
func (it *HoneyFactoryInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryInitialized represents a Initialized event raised by the HoneyFactory contract.
type HoneyFactoryInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_HoneyFactory *HoneyFactoryFilterer) FilterInitialized(opts *bind.FilterOpts) (*HoneyFactoryInitializedIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryInitializedIterator{contract: _HoneyFactory.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_HoneyFactory *HoneyFactoryFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *HoneyFactoryInitialized) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryInitialized)
				if err := _HoneyFactory.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_HoneyFactory *HoneyFactoryFilterer) ParseInitialized(log types.Log) (*HoneyFactoryInitialized, error) {
	event := new(HoneyFactoryInitialized)
	if err := _HoneyFactory.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryLiquidatedIterator is returned from FilterLiquidated and is used to iterate over the raw logs and unpacked data for Liquidated events raised by the HoneyFactory contract.
type HoneyFactoryLiquidatedIterator struct {
	Event *HoneyFactoryLiquidated // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryLiquidatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryLiquidated)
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
		it.Event = new(HoneyFactoryLiquidated)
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
func (it *HoneyFactoryLiquidatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryLiquidatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryLiquidated represents a Liquidated event raised by the HoneyFactory contract.
type HoneyFactoryLiquidated struct {
	BadAsset  common.Address
	GoodAsset common.Address
	Amount    *big.Int
	Sender    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterLiquidated is a free log retrieval operation binding the contract event 0xbf8c93ffab42c7a8745e30d00eef080c6704962d26f0b42a0e9d9589b7417af1.
//
// Solidity: event Liquidated(address badAsset, address goodAsset, uint256 amount, address sender)
func (_HoneyFactory *HoneyFactoryFilterer) FilterLiquidated(opts *bind.FilterOpts) (*HoneyFactoryLiquidatedIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "Liquidated")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryLiquidatedIterator{contract: _HoneyFactory.contract, event: "Liquidated", logs: logs, sub: sub}, nil
}

// WatchLiquidated is a free log subscription operation binding the contract event 0xbf8c93ffab42c7a8745e30d00eef080c6704962d26f0b42a0e9d9589b7417af1.
//
// Solidity: event Liquidated(address badAsset, address goodAsset, uint256 amount, address sender)
func (_HoneyFactory *HoneyFactoryFilterer) WatchLiquidated(opts *bind.WatchOpts, sink chan<- *HoneyFactoryLiquidated) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "Liquidated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryLiquidated)
				if err := _HoneyFactory.contract.UnpackLog(event, "Liquidated", log); err != nil {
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

// ParseLiquidated is a log parse operation binding the contract event 0xbf8c93ffab42c7a8745e30d00eef080c6704962d26f0b42a0e9d9589b7417af1.
//
// Solidity: event Liquidated(address badAsset, address goodAsset, uint256 amount, address sender)
func (_HoneyFactory *HoneyFactoryFilterer) ParseLiquidated(log types.Log) (*HoneyFactoryLiquidated, error) {
	event := new(HoneyFactoryLiquidated)
	if err := _HoneyFactory.contract.UnpackLog(event, "Liquidated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryLiquidationRateSetIterator is returned from FilterLiquidationRateSet and is used to iterate over the raw logs and unpacked data for LiquidationRateSet events raised by the HoneyFactory contract.
type HoneyFactoryLiquidationRateSetIterator struct {
	Event *HoneyFactoryLiquidationRateSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryLiquidationRateSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryLiquidationRateSet)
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
		it.Event = new(HoneyFactoryLiquidationRateSet)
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
func (it *HoneyFactoryLiquidationRateSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryLiquidationRateSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryLiquidationRateSet represents a LiquidationRateSet event raised by the HoneyFactory contract.
type HoneyFactoryLiquidationRateSet struct {
	Asset common.Address
	Rate  *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterLiquidationRateSet is a free log retrieval operation binding the contract event 0xd4c474e9a2bd23d03ea76706eac0368ed31c4fc6c606a2b300c3a031be9ca796.
//
// Solidity: event LiquidationRateSet(address asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) FilterLiquidationRateSet(opts *bind.FilterOpts) (*HoneyFactoryLiquidationRateSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "LiquidationRateSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryLiquidationRateSetIterator{contract: _HoneyFactory.contract, event: "LiquidationRateSet", logs: logs, sub: sub}, nil
}

// WatchLiquidationRateSet is a free log subscription operation binding the contract event 0xd4c474e9a2bd23d03ea76706eac0368ed31c4fc6c606a2b300c3a031be9ca796.
//
// Solidity: event LiquidationRateSet(address asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) WatchLiquidationRateSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryLiquidationRateSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "LiquidationRateSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryLiquidationRateSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "LiquidationRateSet", log); err != nil {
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

// ParseLiquidationRateSet is a log parse operation binding the contract event 0xd4c474e9a2bd23d03ea76706eac0368ed31c4fc6c606a2b300c3a031be9ca796.
//
// Solidity: event LiquidationRateSet(address asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) ParseLiquidationRateSet(log types.Log) (*HoneyFactoryLiquidationRateSet, error) {
	event := new(HoneyFactoryLiquidationRateSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "LiquidationRateSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryLiquidationStatusSetIterator is returned from FilterLiquidationStatusSet and is used to iterate over the raw logs and unpacked data for LiquidationStatusSet events raised by the HoneyFactory contract.
type HoneyFactoryLiquidationStatusSetIterator struct {
	Event *HoneyFactoryLiquidationStatusSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryLiquidationStatusSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryLiquidationStatusSet)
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
		it.Event = new(HoneyFactoryLiquidationStatusSet)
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
func (it *HoneyFactoryLiquidationStatusSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryLiquidationStatusSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryLiquidationStatusSet represents a LiquidationStatusSet event raised by the HoneyFactory contract.
type HoneyFactoryLiquidationStatusSet struct {
	Enabled bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterLiquidationStatusSet is a free log retrieval operation binding the contract event 0xc8332d2a93ce8abef42d90f9a25582b80404fddf4ead3d8252bc63606fc33c6b.
//
// Solidity: event LiquidationStatusSet(bool enabled)
func (_HoneyFactory *HoneyFactoryFilterer) FilterLiquidationStatusSet(opts *bind.FilterOpts) (*HoneyFactoryLiquidationStatusSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "LiquidationStatusSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryLiquidationStatusSetIterator{contract: _HoneyFactory.contract, event: "LiquidationStatusSet", logs: logs, sub: sub}, nil
}

// WatchLiquidationStatusSet is a free log subscription operation binding the contract event 0xc8332d2a93ce8abef42d90f9a25582b80404fddf4ead3d8252bc63606fc33c6b.
//
// Solidity: event LiquidationStatusSet(bool enabled)
func (_HoneyFactory *HoneyFactoryFilterer) WatchLiquidationStatusSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryLiquidationStatusSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "LiquidationStatusSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryLiquidationStatusSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "LiquidationStatusSet", log); err != nil {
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

// ParseLiquidationStatusSet is a log parse operation binding the contract event 0xc8332d2a93ce8abef42d90f9a25582b80404fddf4ead3d8252bc63606fc33c6b.
//
// Solidity: event LiquidationStatusSet(bool enabled)
func (_HoneyFactory *HoneyFactoryFilterer) ParseLiquidationStatusSet(log types.Log) (*HoneyFactoryLiquidationStatusSet, error) {
	event := new(HoneyFactoryLiquidationStatusSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "LiquidationStatusSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryMaxFeedDelaySetIterator is returned from FilterMaxFeedDelaySet and is used to iterate over the raw logs and unpacked data for MaxFeedDelaySet events raised by the HoneyFactory contract.
type HoneyFactoryMaxFeedDelaySetIterator struct {
	Event *HoneyFactoryMaxFeedDelaySet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryMaxFeedDelaySetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryMaxFeedDelaySet)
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
		it.Event = new(HoneyFactoryMaxFeedDelaySet)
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
func (it *HoneyFactoryMaxFeedDelaySetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryMaxFeedDelaySetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryMaxFeedDelaySet represents a MaxFeedDelaySet event raised by the HoneyFactory contract.
type HoneyFactoryMaxFeedDelaySet struct {
	MaxFeedDelay *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterMaxFeedDelaySet is a free log retrieval operation binding the contract event 0x8709833a517536698a10ba6401c14e6097aec681a3c756b82ee835e91f16bd13.
//
// Solidity: event MaxFeedDelaySet(uint256 maxFeedDelay)
func (_HoneyFactory *HoneyFactoryFilterer) FilterMaxFeedDelaySet(opts *bind.FilterOpts) (*HoneyFactoryMaxFeedDelaySetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "MaxFeedDelaySet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryMaxFeedDelaySetIterator{contract: _HoneyFactory.contract, event: "MaxFeedDelaySet", logs: logs, sub: sub}, nil
}

// WatchMaxFeedDelaySet is a free log subscription operation binding the contract event 0x8709833a517536698a10ba6401c14e6097aec681a3c756b82ee835e91f16bd13.
//
// Solidity: event MaxFeedDelaySet(uint256 maxFeedDelay)
func (_HoneyFactory *HoneyFactoryFilterer) WatchMaxFeedDelaySet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryMaxFeedDelaySet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "MaxFeedDelaySet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryMaxFeedDelaySet)
				if err := _HoneyFactory.contract.UnpackLog(event, "MaxFeedDelaySet", log); err != nil {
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

// ParseMaxFeedDelaySet is a log parse operation binding the contract event 0x8709833a517536698a10ba6401c14e6097aec681a3c756b82ee835e91f16bd13.
//
// Solidity: event MaxFeedDelaySet(uint256 maxFeedDelay)
func (_HoneyFactory *HoneyFactoryFilterer) ParseMaxFeedDelaySet(log types.Log) (*HoneyFactoryMaxFeedDelaySet, error) {
	event := new(HoneyFactoryMaxFeedDelaySet)
	if err := _HoneyFactory.contract.UnpackLog(event, "MaxFeedDelaySet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryMinSharesToRecapitalizeSetIterator is returned from FilterMinSharesToRecapitalizeSet and is used to iterate over the raw logs and unpacked data for MinSharesToRecapitalizeSet events raised by the HoneyFactory contract.
type HoneyFactoryMinSharesToRecapitalizeSetIterator struct {
	Event *HoneyFactoryMinSharesToRecapitalizeSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryMinSharesToRecapitalizeSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryMinSharesToRecapitalizeSet)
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
		it.Event = new(HoneyFactoryMinSharesToRecapitalizeSet)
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
func (it *HoneyFactoryMinSharesToRecapitalizeSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryMinSharesToRecapitalizeSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryMinSharesToRecapitalizeSet represents a MinSharesToRecapitalizeSet event raised by the HoneyFactory contract.
type HoneyFactoryMinSharesToRecapitalizeSet struct {
	MinShareAmount *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterMinSharesToRecapitalizeSet is a free log retrieval operation binding the contract event 0x8059a180b8ab782dfd848148b9824ec038f2b14545fa4f7d345afb4366b15bd7.
//
// Solidity: event MinSharesToRecapitalizeSet(uint256 minShareAmount)
func (_HoneyFactory *HoneyFactoryFilterer) FilterMinSharesToRecapitalizeSet(opts *bind.FilterOpts) (*HoneyFactoryMinSharesToRecapitalizeSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "MinSharesToRecapitalizeSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryMinSharesToRecapitalizeSetIterator{contract: _HoneyFactory.contract, event: "MinSharesToRecapitalizeSet", logs: logs, sub: sub}, nil
}

// WatchMinSharesToRecapitalizeSet is a free log subscription operation binding the contract event 0x8059a180b8ab782dfd848148b9824ec038f2b14545fa4f7d345afb4366b15bd7.
//
// Solidity: event MinSharesToRecapitalizeSet(uint256 minShareAmount)
func (_HoneyFactory *HoneyFactoryFilterer) WatchMinSharesToRecapitalizeSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryMinSharesToRecapitalizeSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "MinSharesToRecapitalizeSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryMinSharesToRecapitalizeSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "MinSharesToRecapitalizeSet", log); err != nil {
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

// ParseMinSharesToRecapitalizeSet is a log parse operation binding the contract event 0x8059a180b8ab782dfd848148b9824ec038f2b14545fa4f7d345afb4366b15bd7.
//
// Solidity: event MinSharesToRecapitalizeSet(uint256 minShareAmount)
func (_HoneyFactory *HoneyFactoryFilterer) ParseMinSharesToRecapitalizeSet(log types.Log) (*HoneyFactoryMinSharesToRecapitalizeSet, error) {
	event := new(HoneyFactoryMinSharesToRecapitalizeSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "MinSharesToRecapitalizeSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryMintRateSetIterator is returned from FilterMintRateSet and is used to iterate over the raw logs and unpacked data for MintRateSet events raised by the HoneyFactory contract.
type HoneyFactoryMintRateSetIterator struct {
	Event *HoneyFactoryMintRateSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryMintRateSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryMintRateSet)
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
		it.Event = new(HoneyFactoryMintRateSet)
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
func (it *HoneyFactoryMintRateSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryMintRateSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryMintRateSet represents a MintRateSet event raised by the HoneyFactory contract.
type HoneyFactoryMintRateSet struct {
	Asset common.Address
	Rate  *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterMintRateSet is a free log retrieval operation binding the contract event 0x2efe6880df7ccb94a2aa093e54fd1f13f69ac2d50436d6a558a7c639697d1ea3.
//
// Solidity: event MintRateSet(address indexed asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) FilterMintRateSet(opts *bind.FilterOpts, asset []common.Address) (*HoneyFactoryMintRateSetIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "MintRateSet", assetRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryMintRateSetIterator{contract: _HoneyFactory.contract, event: "MintRateSet", logs: logs, sub: sub}, nil
}

// WatchMintRateSet is a free log subscription operation binding the contract event 0x2efe6880df7ccb94a2aa093e54fd1f13f69ac2d50436d6a558a7c639697d1ea3.
//
// Solidity: event MintRateSet(address indexed asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) WatchMintRateSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryMintRateSet, asset []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "MintRateSet", assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryMintRateSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "MintRateSet", log); err != nil {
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

// ParseMintRateSet is a log parse operation binding the contract event 0x2efe6880df7ccb94a2aa093e54fd1f13f69ac2d50436d6a558a7c639697d1ea3.
//
// Solidity: event MintRateSet(address indexed asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) ParseMintRateSet(log types.Log) (*HoneyFactoryMintRateSet, error) {
	event := new(HoneyFactoryMintRateSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "MintRateSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryPOLFeeCollectorFeeRateSetIterator is returned from FilterPOLFeeCollectorFeeRateSet and is used to iterate over the raw logs and unpacked data for POLFeeCollectorFeeRateSet events raised by the HoneyFactory contract.
type HoneyFactoryPOLFeeCollectorFeeRateSetIterator struct {
	Event *HoneyFactoryPOLFeeCollectorFeeRateSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryPOLFeeCollectorFeeRateSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryPOLFeeCollectorFeeRateSet)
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
		it.Event = new(HoneyFactoryPOLFeeCollectorFeeRateSet)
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
func (it *HoneyFactoryPOLFeeCollectorFeeRateSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryPOLFeeCollectorFeeRateSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryPOLFeeCollectorFeeRateSet represents a POLFeeCollectorFeeRateSet event raised by the HoneyFactory contract.
type HoneyFactoryPOLFeeCollectorFeeRateSet struct {
	Rate *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterPOLFeeCollectorFeeRateSet is a free log retrieval operation binding the contract event 0xcc74da27ce2b4310d9585b17dba33f9102c597a23fcc53e11f22587eb44054ab.
//
// Solidity: event POLFeeCollectorFeeRateSet(uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) FilterPOLFeeCollectorFeeRateSet(opts *bind.FilterOpts) (*HoneyFactoryPOLFeeCollectorFeeRateSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "POLFeeCollectorFeeRateSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryPOLFeeCollectorFeeRateSetIterator{contract: _HoneyFactory.contract, event: "POLFeeCollectorFeeRateSet", logs: logs, sub: sub}, nil
}

// WatchPOLFeeCollectorFeeRateSet is a free log subscription operation binding the contract event 0xcc74da27ce2b4310d9585b17dba33f9102c597a23fcc53e11f22587eb44054ab.
//
// Solidity: event POLFeeCollectorFeeRateSet(uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) WatchPOLFeeCollectorFeeRateSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryPOLFeeCollectorFeeRateSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "POLFeeCollectorFeeRateSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryPOLFeeCollectorFeeRateSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "POLFeeCollectorFeeRateSet", log); err != nil {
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

// ParsePOLFeeCollectorFeeRateSet is a log parse operation binding the contract event 0xcc74da27ce2b4310d9585b17dba33f9102c597a23fcc53e11f22587eb44054ab.
//
// Solidity: event POLFeeCollectorFeeRateSet(uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) ParsePOLFeeCollectorFeeRateSet(log types.Log) (*HoneyFactoryPOLFeeCollectorFeeRateSet, error) {
	event := new(HoneyFactoryPOLFeeCollectorFeeRateSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "POLFeeCollectorFeeRateSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryPOLFeeCollectorSetIterator is returned from FilterPOLFeeCollectorSet and is used to iterate over the raw logs and unpacked data for POLFeeCollectorSet events raised by the HoneyFactory contract.
type HoneyFactoryPOLFeeCollectorSetIterator struct {
	Event *HoneyFactoryPOLFeeCollectorSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryPOLFeeCollectorSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryPOLFeeCollectorSet)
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
		it.Event = new(HoneyFactoryPOLFeeCollectorSet)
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
func (it *HoneyFactoryPOLFeeCollectorSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryPOLFeeCollectorSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryPOLFeeCollectorSet represents a POLFeeCollectorSet event raised by the HoneyFactory contract.
type HoneyFactoryPOLFeeCollectorSet struct {
	PolFeeCollector common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterPOLFeeCollectorSet is a free log retrieval operation binding the contract event 0xba4a603fbc52c5350922457bcd71f2287f1a67c8eabd5ec9a01f1dbd7ace4a7c.
//
// Solidity: event POLFeeCollectorSet(address indexed polFeeCollector)
func (_HoneyFactory *HoneyFactoryFilterer) FilterPOLFeeCollectorSet(opts *bind.FilterOpts, polFeeCollector []common.Address) (*HoneyFactoryPOLFeeCollectorSetIterator, error) {

	var polFeeCollectorRule []interface{}
	for _, polFeeCollectorItem := range polFeeCollector {
		polFeeCollectorRule = append(polFeeCollectorRule, polFeeCollectorItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "POLFeeCollectorSet", polFeeCollectorRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryPOLFeeCollectorSetIterator{contract: _HoneyFactory.contract, event: "POLFeeCollectorSet", logs: logs, sub: sub}, nil
}

// WatchPOLFeeCollectorSet is a free log subscription operation binding the contract event 0xba4a603fbc52c5350922457bcd71f2287f1a67c8eabd5ec9a01f1dbd7ace4a7c.
//
// Solidity: event POLFeeCollectorSet(address indexed polFeeCollector)
func (_HoneyFactory *HoneyFactoryFilterer) WatchPOLFeeCollectorSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryPOLFeeCollectorSet, polFeeCollector []common.Address) (event.Subscription, error) {

	var polFeeCollectorRule []interface{}
	for _, polFeeCollectorItem := range polFeeCollector {
		polFeeCollectorRule = append(polFeeCollectorRule, polFeeCollectorItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "POLFeeCollectorSet", polFeeCollectorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryPOLFeeCollectorSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "POLFeeCollectorSet", log); err != nil {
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

// ParsePOLFeeCollectorSet is a log parse operation binding the contract event 0xba4a603fbc52c5350922457bcd71f2287f1a67c8eabd5ec9a01f1dbd7ace4a7c.
//
// Solidity: event POLFeeCollectorSet(address indexed polFeeCollector)
func (_HoneyFactory *HoneyFactoryFilterer) ParsePOLFeeCollectorSet(log types.Log) (*HoneyFactoryPOLFeeCollectorSet, error) {
	event := new(HoneyFactoryPOLFeeCollectorSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "POLFeeCollectorSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the HoneyFactory contract.
type HoneyFactoryPausedIterator struct {
	Event *HoneyFactoryPaused // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryPaused)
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
		it.Event = new(HoneyFactoryPaused)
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
func (it *HoneyFactoryPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryPaused represents a Paused event raised by the HoneyFactory contract.
type HoneyFactoryPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_HoneyFactory *HoneyFactoryFilterer) FilterPaused(opts *bind.FilterOpts) (*HoneyFactoryPausedIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryPausedIterator{contract: _HoneyFactory.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_HoneyFactory *HoneyFactoryFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *HoneyFactoryPaused) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryPaused)
				if err := _HoneyFactory.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_HoneyFactory *HoneyFactoryFilterer) ParsePaused(log types.Log) (*HoneyFactoryPaused, error) {
	event := new(HoneyFactoryPaused)
	if err := _HoneyFactory.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryPriceFeedChangedIterator is returned from FilterPriceFeedChanged and is used to iterate over the raw logs and unpacked data for PriceFeedChanged events raised by the HoneyFactory contract.
type HoneyFactoryPriceFeedChangedIterator struct {
	Event *HoneyFactoryPriceFeedChanged // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryPriceFeedChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryPriceFeedChanged)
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
		it.Event = new(HoneyFactoryPriceFeedChanged)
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
func (it *HoneyFactoryPriceFeedChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryPriceFeedChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryPriceFeedChanged represents a PriceFeedChanged event raised by the HoneyFactory contract.
type HoneyFactoryPriceFeedChanged struct {
	Asset common.Address
	Id    [32]byte
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterPriceFeedChanged is a free log retrieval operation binding the contract event 0x7e3c2d246cbe7b2f3dad3ac4b00123f59b6e0f3938c9b8eec598a6cf08e8bbda.
//
// Solidity: event PriceFeedChanged(address indexed asset, bytes32 id)
func (_HoneyFactory *HoneyFactoryFilterer) FilterPriceFeedChanged(opts *bind.FilterOpts, asset []common.Address) (*HoneyFactoryPriceFeedChangedIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "PriceFeedChanged", assetRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryPriceFeedChangedIterator{contract: _HoneyFactory.contract, event: "PriceFeedChanged", logs: logs, sub: sub}, nil
}

// WatchPriceFeedChanged is a free log subscription operation binding the contract event 0x7e3c2d246cbe7b2f3dad3ac4b00123f59b6e0f3938c9b8eec598a6cf08e8bbda.
//
// Solidity: event PriceFeedChanged(address indexed asset, bytes32 id)
func (_HoneyFactory *HoneyFactoryFilterer) WatchPriceFeedChanged(opts *bind.WatchOpts, sink chan<- *HoneyFactoryPriceFeedChanged, asset []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "PriceFeedChanged", assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryPriceFeedChanged)
				if err := _HoneyFactory.contract.UnpackLog(event, "PriceFeedChanged", log); err != nil {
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

// ParsePriceFeedChanged is a log parse operation binding the contract event 0x7e3c2d246cbe7b2f3dad3ac4b00123f59b6e0f3938c9b8eec598a6cf08e8bbda.
//
// Solidity: event PriceFeedChanged(address indexed asset, bytes32 id)
func (_HoneyFactory *HoneyFactoryFilterer) ParsePriceFeedChanged(log types.Log) (*HoneyFactoryPriceFeedChanged, error) {
	event := new(HoneyFactoryPriceFeedChanged)
	if err := _HoneyFactory.contract.UnpackLog(event, "PriceFeedChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryPriceOracleSetIterator is returned from FilterPriceOracleSet and is used to iterate over the raw logs and unpacked data for PriceOracleSet events raised by the HoneyFactory contract.
type HoneyFactoryPriceOracleSetIterator struct {
	Event *HoneyFactoryPriceOracleSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryPriceOracleSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryPriceOracleSet)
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
		it.Event = new(HoneyFactoryPriceOracleSet)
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
func (it *HoneyFactoryPriceOracleSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryPriceOracleSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryPriceOracleSet represents a PriceOracleSet event raised by the HoneyFactory contract.
type HoneyFactoryPriceOracleSet struct {
	Oracle common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPriceOracleSet is a free log retrieval operation binding the contract event 0x6536690106168bdf4ba72c128a053d817999b1db90cae23f139b293bf862cb75.
//
// Solidity: event PriceOracleSet(address oracle)
func (_HoneyFactory *HoneyFactoryFilterer) FilterPriceOracleSet(opts *bind.FilterOpts) (*HoneyFactoryPriceOracleSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "PriceOracleSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryPriceOracleSetIterator{contract: _HoneyFactory.contract, event: "PriceOracleSet", logs: logs, sub: sub}, nil
}

// WatchPriceOracleSet is a free log subscription operation binding the contract event 0x6536690106168bdf4ba72c128a053d817999b1db90cae23f139b293bf862cb75.
//
// Solidity: event PriceOracleSet(address oracle)
func (_HoneyFactory *HoneyFactoryFilterer) WatchPriceOracleSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryPriceOracleSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "PriceOracleSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryPriceOracleSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "PriceOracleSet", log); err != nil {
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

// ParsePriceOracleSet is a log parse operation binding the contract event 0x6536690106168bdf4ba72c128a053d817999b1db90cae23f139b293bf862cb75.
//
// Solidity: event PriceOracleSet(address oracle)
func (_HoneyFactory *HoneyFactoryFilterer) ParsePriceOracleSet(log types.Log) (*HoneyFactoryPriceOracleSet, error) {
	event := new(HoneyFactoryPriceOracleSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "PriceOracleSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryRecapitalizeBalanceThresholdSetIterator is returned from FilterRecapitalizeBalanceThresholdSet and is used to iterate over the raw logs and unpacked data for RecapitalizeBalanceThresholdSet events raised by the HoneyFactory contract.
type HoneyFactoryRecapitalizeBalanceThresholdSetIterator struct {
	Event *HoneyFactoryRecapitalizeBalanceThresholdSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryRecapitalizeBalanceThresholdSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryRecapitalizeBalanceThresholdSet)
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
		it.Event = new(HoneyFactoryRecapitalizeBalanceThresholdSet)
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
func (it *HoneyFactoryRecapitalizeBalanceThresholdSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryRecapitalizeBalanceThresholdSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryRecapitalizeBalanceThresholdSet represents a RecapitalizeBalanceThresholdSet event raised by the HoneyFactory contract.
type HoneyFactoryRecapitalizeBalanceThresholdSet struct {
	Asset  common.Address
	Target *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRecapitalizeBalanceThresholdSet is a free log retrieval operation binding the contract event 0x4ace5cf0f475b119f5f67f29290bd198e42143b7934b17986fc5c06d00beae7a.
//
// Solidity: event RecapitalizeBalanceThresholdSet(address asset, uint256 target)
func (_HoneyFactory *HoneyFactoryFilterer) FilterRecapitalizeBalanceThresholdSet(opts *bind.FilterOpts) (*HoneyFactoryRecapitalizeBalanceThresholdSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "RecapitalizeBalanceThresholdSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryRecapitalizeBalanceThresholdSetIterator{contract: _HoneyFactory.contract, event: "RecapitalizeBalanceThresholdSet", logs: logs, sub: sub}, nil
}

// WatchRecapitalizeBalanceThresholdSet is a free log subscription operation binding the contract event 0x4ace5cf0f475b119f5f67f29290bd198e42143b7934b17986fc5c06d00beae7a.
//
// Solidity: event RecapitalizeBalanceThresholdSet(address asset, uint256 target)
func (_HoneyFactory *HoneyFactoryFilterer) WatchRecapitalizeBalanceThresholdSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryRecapitalizeBalanceThresholdSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "RecapitalizeBalanceThresholdSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryRecapitalizeBalanceThresholdSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "RecapitalizeBalanceThresholdSet", log); err != nil {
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

// ParseRecapitalizeBalanceThresholdSet is a log parse operation binding the contract event 0x4ace5cf0f475b119f5f67f29290bd198e42143b7934b17986fc5c06d00beae7a.
//
// Solidity: event RecapitalizeBalanceThresholdSet(address asset, uint256 target)
func (_HoneyFactory *HoneyFactoryFilterer) ParseRecapitalizeBalanceThresholdSet(log types.Log) (*HoneyFactoryRecapitalizeBalanceThresholdSet, error) {
	event := new(HoneyFactoryRecapitalizeBalanceThresholdSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "RecapitalizeBalanceThresholdSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryRecapitalizedIterator is returned from FilterRecapitalized and is used to iterate over the raw logs and unpacked data for Recapitalized events raised by the HoneyFactory contract.
type HoneyFactoryRecapitalizedIterator struct {
	Event *HoneyFactoryRecapitalized // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryRecapitalizedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryRecapitalized)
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
		it.Event = new(HoneyFactoryRecapitalized)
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
func (it *HoneyFactoryRecapitalizedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryRecapitalizedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryRecapitalized represents a Recapitalized event raised by the HoneyFactory contract.
type HoneyFactoryRecapitalized struct {
	Asset  common.Address
	Amount *big.Int
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterRecapitalized is a free log retrieval operation binding the contract event 0x1bb1edfe5e334d503d0dce0cd3185491ce674afad9ecfe52601c10c8c7c08d28.
//
// Solidity: event Recapitalized(address asset, uint256 amount, address sender)
func (_HoneyFactory *HoneyFactoryFilterer) FilterRecapitalized(opts *bind.FilterOpts) (*HoneyFactoryRecapitalizedIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "Recapitalized")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryRecapitalizedIterator{contract: _HoneyFactory.contract, event: "Recapitalized", logs: logs, sub: sub}, nil
}

// WatchRecapitalized is a free log subscription operation binding the contract event 0x1bb1edfe5e334d503d0dce0cd3185491ce674afad9ecfe52601c10c8c7c08d28.
//
// Solidity: event Recapitalized(address asset, uint256 amount, address sender)
func (_HoneyFactory *HoneyFactoryFilterer) WatchRecapitalized(opts *bind.WatchOpts, sink chan<- *HoneyFactoryRecapitalized) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "Recapitalized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryRecapitalized)
				if err := _HoneyFactory.contract.UnpackLog(event, "Recapitalized", log); err != nil {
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

// ParseRecapitalized is a log parse operation binding the contract event 0x1bb1edfe5e334d503d0dce0cd3185491ce674afad9ecfe52601c10c8c7c08d28.
//
// Solidity: event Recapitalized(address asset, uint256 amount, address sender)
func (_HoneyFactory *HoneyFactoryFilterer) ParseRecapitalized(log types.Log) (*HoneyFactoryRecapitalized, error) {
	event := new(HoneyFactoryRecapitalized)
	if err := _HoneyFactory.contract.UnpackLog(event, "Recapitalized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryRedeemRateSetIterator is returned from FilterRedeemRateSet and is used to iterate over the raw logs and unpacked data for RedeemRateSet events raised by the HoneyFactory contract.
type HoneyFactoryRedeemRateSetIterator struct {
	Event *HoneyFactoryRedeemRateSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryRedeemRateSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryRedeemRateSet)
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
		it.Event = new(HoneyFactoryRedeemRateSet)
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
func (it *HoneyFactoryRedeemRateSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryRedeemRateSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryRedeemRateSet represents a RedeemRateSet event raised by the HoneyFactory contract.
type HoneyFactoryRedeemRateSet struct {
	Asset common.Address
	Rate  *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterRedeemRateSet is a free log retrieval operation binding the contract event 0x9ca91ac1ea5ea1d9cbec9ef13e20f58608deb72b1ec4c959e9deef3b844ef113.
//
// Solidity: event RedeemRateSet(address indexed asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) FilterRedeemRateSet(opts *bind.FilterOpts, asset []common.Address) (*HoneyFactoryRedeemRateSetIterator, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "RedeemRateSet", assetRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryRedeemRateSetIterator{contract: _HoneyFactory.contract, event: "RedeemRateSet", logs: logs, sub: sub}, nil
}

// WatchRedeemRateSet is a free log subscription operation binding the contract event 0x9ca91ac1ea5ea1d9cbec9ef13e20f58608deb72b1ec4c959e9deef3b844ef113.
//
// Solidity: event RedeemRateSet(address indexed asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) WatchRedeemRateSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryRedeemRateSet, asset []common.Address) (event.Subscription, error) {

	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "RedeemRateSet", assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryRedeemRateSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "RedeemRateSet", log); err != nil {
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

// ParseRedeemRateSet is a log parse operation binding the contract event 0x9ca91ac1ea5ea1d9cbec9ef13e20f58608deb72b1ec4c959e9deef3b844ef113.
//
// Solidity: event RedeemRateSet(address indexed asset, uint256 rate)
func (_HoneyFactory *HoneyFactoryFilterer) ParseRedeemRateSet(log types.Log) (*HoneyFactoryRedeemRateSet, error) {
	event := new(HoneyFactoryRedeemRateSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "RedeemRateSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryReferenceCollateralSetIterator is returned from FilterReferenceCollateralSet and is used to iterate over the raw logs and unpacked data for ReferenceCollateralSet events raised by the HoneyFactory contract.
type HoneyFactoryReferenceCollateralSetIterator struct {
	Event *HoneyFactoryReferenceCollateralSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryReferenceCollateralSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryReferenceCollateralSet)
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
		it.Event = new(HoneyFactoryReferenceCollateralSet)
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
func (it *HoneyFactoryReferenceCollateralSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryReferenceCollateralSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryReferenceCollateralSet represents a ReferenceCollateralSet event raised by the HoneyFactory contract.
type HoneyFactoryReferenceCollateralSet struct {
	Old   common.Address
	Asset common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterReferenceCollateralSet is a free log retrieval operation binding the contract event 0x2815e73179b9e71c24920f952681b17cd56ed8c3970196d013d9fb781fd0ff66.
//
// Solidity: event ReferenceCollateralSet(address old, address asset)
func (_HoneyFactory *HoneyFactoryFilterer) FilterReferenceCollateralSet(opts *bind.FilterOpts) (*HoneyFactoryReferenceCollateralSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "ReferenceCollateralSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryReferenceCollateralSetIterator{contract: _HoneyFactory.contract, event: "ReferenceCollateralSet", logs: logs, sub: sub}, nil
}

// WatchReferenceCollateralSet is a free log subscription operation binding the contract event 0x2815e73179b9e71c24920f952681b17cd56ed8c3970196d013d9fb781fd0ff66.
//
// Solidity: event ReferenceCollateralSet(address old, address asset)
func (_HoneyFactory *HoneyFactoryFilterer) WatchReferenceCollateralSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryReferenceCollateralSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "ReferenceCollateralSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryReferenceCollateralSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "ReferenceCollateralSet", log); err != nil {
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

// ParseReferenceCollateralSet is a log parse operation binding the contract event 0x2815e73179b9e71c24920f952681b17cd56ed8c3970196d013d9fb781fd0ff66.
//
// Solidity: event ReferenceCollateralSet(address old, address asset)
func (_HoneyFactory *HoneyFactoryFilterer) ParseReferenceCollateralSet(log types.Log) (*HoneyFactoryReferenceCollateralSet, error) {
	event := new(HoneyFactoryReferenceCollateralSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "ReferenceCollateralSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryRelativeCapSetIterator is returned from FilterRelativeCapSet and is used to iterate over the raw logs and unpacked data for RelativeCapSet events raised by the HoneyFactory contract.
type HoneyFactoryRelativeCapSetIterator struct {
	Event *HoneyFactoryRelativeCapSet // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryRelativeCapSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryRelativeCapSet)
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
		it.Event = new(HoneyFactoryRelativeCapSet)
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
func (it *HoneyFactoryRelativeCapSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryRelativeCapSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryRelativeCapSet represents a RelativeCapSet event raised by the HoneyFactory contract.
type HoneyFactoryRelativeCapSet struct {
	Asset       common.Address
	RelativeCap *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRelativeCapSet is a free log retrieval operation binding the contract event 0x2e04b29851c22c48f29b5bbcd5092f95d0907b7700d4aaa2341f95fc931e7870.
//
// Solidity: event RelativeCapSet(address asset, uint256 relativeCap)
func (_HoneyFactory *HoneyFactoryFilterer) FilterRelativeCapSet(opts *bind.FilterOpts) (*HoneyFactoryRelativeCapSetIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "RelativeCapSet")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryRelativeCapSetIterator{contract: _HoneyFactory.contract, event: "RelativeCapSet", logs: logs, sub: sub}, nil
}

// WatchRelativeCapSet is a free log subscription operation binding the contract event 0x2e04b29851c22c48f29b5bbcd5092f95d0907b7700d4aaa2341f95fc931e7870.
//
// Solidity: event RelativeCapSet(address asset, uint256 relativeCap)
func (_HoneyFactory *HoneyFactoryFilterer) WatchRelativeCapSet(opts *bind.WatchOpts, sink chan<- *HoneyFactoryRelativeCapSet) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "RelativeCapSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryRelativeCapSet)
				if err := _HoneyFactory.contract.UnpackLog(event, "RelativeCapSet", log); err != nil {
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

// ParseRelativeCapSet is a log parse operation binding the contract event 0x2e04b29851c22c48f29b5bbcd5092f95d0907b7700d4aaa2341f95fc931e7870.
//
// Solidity: event RelativeCapSet(address asset, uint256 relativeCap)
func (_HoneyFactory *HoneyFactoryFilterer) ParseRelativeCapSet(log types.Log) (*HoneyFactoryRelativeCapSet, error) {
	event := new(HoneyFactoryRelativeCapSet)
	if err := _HoneyFactory.contract.UnpackLog(event, "RelativeCapSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the HoneyFactory contract.
type HoneyFactoryRoleAdminChangedIterator struct {
	Event *HoneyFactoryRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryRoleAdminChanged)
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
		it.Event = new(HoneyFactoryRoleAdminChanged)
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
func (it *HoneyFactoryRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryRoleAdminChanged represents a RoleAdminChanged event raised by the HoneyFactory contract.
type HoneyFactoryRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_HoneyFactory *HoneyFactoryFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*HoneyFactoryRoleAdminChangedIterator, error) {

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

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryRoleAdminChangedIterator{contract: _HoneyFactory.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_HoneyFactory *HoneyFactoryFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *HoneyFactoryRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryRoleAdminChanged)
				if err := _HoneyFactory.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_HoneyFactory *HoneyFactoryFilterer) ParseRoleAdminChanged(log types.Log) (*HoneyFactoryRoleAdminChanged, error) {
	event := new(HoneyFactoryRoleAdminChanged)
	if err := _HoneyFactory.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the HoneyFactory contract.
type HoneyFactoryRoleGrantedIterator struct {
	Event *HoneyFactoryRoleGranted // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryRoleGranted)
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
		it.Event = new(HoneyFactoryRoleGranted)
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
func (it *HoneyFactoryRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryRoleGranted represents a RoleGranted event raised by the HoneyFactory contract.
type HoneyFactoryRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_HoneyFactory *HoneyFactoryFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*HoneyFactoryRoleGrantedIterator, error) {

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

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryRoleGrantedIterator{contract: _HoneyFactory.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_HoneyFactory *HoneyFactoryFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *HoneyFactoryRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryRoleGranted)
				if err := _HoneyFactory.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_HoneyFactory *HoneyFactoryFilterer) ParseRoleGranted(log types.Log) (*HoneyFactoryRoleGranted, error) {
	event := new(HoneyFactoryRoleGranted)
	if err := _HoneyFactory.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the HoneyFactory contract.
type HoneyFactoryRoleRevokedIterator struct {
	Event *HoneyFactoryRoleRevoked // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryRoleRevoked)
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
		it.Event = new(HoneyFactoryRoleRevoked)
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
func (it *HoneyFactoryRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryRoleRevoked represents a RoleRevoked event raised by the HoneyFactory contract.
type HoneyFactoryRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_HoneyFactory *HoneyFactoryFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*HoneyFactoryRoleRevokedIterator, error) {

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

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryRoleRevokedIterator{contract: _HoneyFactory.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_HoneyFactory *HoneyFactoryFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *HoneyFactoryRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryRoleRevoked)
				if err := _HoneyFactory.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_HoneyFactory *HoneyFactoryFilterer) ParseRoleRevoked(log types.Log) (*HoneyFactoryRoleRevoked, error) {
	event := new(HoneyFactoryRoleRevoked)
	if err := _HoneyFactory.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the HoneyFactory contract.
type HoneyFactoryUnpausedIterator struct {
	Event *HoneyFactoryUnpaused // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryUnpaused)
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
		it.Event = new(HoneyFactoryUnpaused)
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
func (it *HoneyFactoryUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryUnpaused represents a Unpaused event raised by the HoneyFactory contract.
type HoneyFactoryUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_HoneyFactory *HoneyFactoryFilterer) FilterUnpaused(opts *bind.FilterOpts) (*HoneyFactoryUnpausedIterator, error) {

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryUnpausedIterator{contract: _HoneyFactory.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_HoneyFactory *HoneyFactoryFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *HoneyFactoryUnpaused) (event.Subscription, error) {

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryUnpaused)
				if err := _HoneyFactory.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_HoneyFactory *HoneyFactoryFilterer) ParseUnpaused(log types.Log) (*HoneyFactoryUnpaused, error) {
	event := new(HoneyFactoryUnpaused)
	if err := _HoneyFactory.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the HoneyFactory contract.
type HoneyFactoryUpgradedIterator struct {
	Event *HoneyFactoryUpgraded // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryUpgraded)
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
		it.Event = new(HoneyFactoryUpgraded)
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
func (it *HoneyFactoryUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryUpgraded represents a Upgraded event raised by the HoneyFactory contract.
type HoneyFactoryUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_HoneyFactory *HoneyFactoryFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*HoneyFactoryUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryUpgradedIterator{contract: _HoneyFactory.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_HoneyFactory *HoneyFactoryFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *HoneyFactoryUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryUpgraded)
				if err := _HoneyFactory.contract.UnpackLog(event, "Upgraded", log); err != nil {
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
func (_HoneyFactory *HoneyFactoryFilterer) ParseUpgraded(log types.Log) (*HoneyFactoryUpgraded, error) {
	event := new(HoneyFactoryUpgraded)
	if err := _HoneyFactory.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// HoneyFactoryVaultCreatedIterator is returned from FilterVaultCreated and is used to iterate over the raw logs and unpacked data for VaultCreated events raised by the HoneyFactory contract.
type HoneyFactoryVaultCreatedIterator struct {
	Event *HoneyFactoryVaultCreated // Event containing the contract specifics and raw log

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
func (it *HoneyFactoryVaultCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(HoneyFactoryVaultCreated)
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
		it.Event = new(HoneyFactoryVaultCreated)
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
func (it *HoneyFactoryVaultCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *HoneyFactoryVaultCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// HoneyFactoryVaultCreated represents a VaultCreated event raised by the HoneyFactory contract.
type HoneyFactoryVaultCreated struct {
	Vault common.Address
	Asset common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterVaultCreated is a free log retrieval operation binding the contract event 0x5d9c31ffa0fecffd7cf379989a3c7af252f0335e0d2a1320b55245912c781f53.
//
// Solidity: event VaultCreated(address indexed vault, address indexed asset)
func (_HoneyFactory *HoneyFactoryFilterer) FilterVaultCreated(opts *bind.FilterOpts, vault []common.Address, asset []common.Address) (*HoneyFactoryVaultCreatedIterator, error) {

	var vaultRule []interface{}
	for _, vaultItem := range vault {
		vaultRule = append(vaultRule, vaultItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.FilterLogs(opts, "VaultCreated", vaultRule, assetRule)
	if err != nil {
		return nil, err
	}
	return &HoneyFactoryVaultCreatedIterator{contract: _HoneyFactory.contract, event: "VaultCreated", logs: logs, sub: sub}, nil
}

// WatchVaultCreated is a free log subscription operation binding the contract event 0x5d9c31ffa0fecffd7cf379989a3c7af252f0335e0d2a1320b55245912c781f53.
//
// Solidity: event VaultCreated(address indexed vault, address indexed asset)
func (_HoneyFactory *HoneyFactoryFilterer) WatchVaultCreated(opts *bind.WatchOpts, sink chan<- *HoneyFactoryVaultCreated, vault []common.Address, asset []common.Address) (event.Subscription, error) {

	var vaultRule []interface{}
	for _, vaultItem := range vault {
		vaultRule = append(vaultRule, vaultItem)
	}
	var assetRule []interface{}
	for _, assetItem := range asset {
		assetRule = append(assetRule, assetItem)
	}

	logs, sub, err := _HoneyFactory.contract.WatchLogs(opts, "VaultCreated", vaultRule, assetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(HoneyFactoryVaultCreated)
				if err := _HoneyFactory.contract.UnpackLog(event, "VaultCreated", log); err != nil {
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

// ParseVaultCreated is a log parse operation binding the contract event 0x5d9c31ffa0fecffd7cf379989a3c7af252f0335e0d2a1320b55245912c781f53.
//
// Solidity: event VaultCreated(address indexed vault, address indexed asset)
func (_HoneyFactory *HoneyFactoryFilterer) ParseVaultCreated(log types.Log) (*HoneyFactoryVaultCreated, error) {
	event := new(HoneyFactoryVaultCreated)
	if err := _HoneyFactory.contract.UnpackLog(event, "VaultCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
