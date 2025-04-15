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

// HooksConfig is an auto generated low-level Go binding around an user-defined struct.
type HooksConfig struct {
	EnableHookAdjustedAmounts       bool
	ShouldCallBeforeInitialize      bool
	ShouldCallAfterInitialize       bool
	ShouldCallComputeDynamicSwapFee bool
	ShouldCallBeforeSwap            bool
	ShouldCallAfterSwap             bool
	ShouldCallBeforeAddLiquidity    bool
	ShouldCallAfterAddLiquidity     bool
	ShouldCallBeforeRemoveLiquidity bool
	ShouldCallAfterRemoveLiquidity  bool
	HooksContract                   common.Address
}

// LiquidityManagement is an auto generated low-level Go binding around an user-defined struct.
type LiquidityManagement struct {
	DisableUnbalancedLiquidity  bool
	EnableAddLiquidityCustom    bool
	EnableRemoveLiquidityCustom bool
	EnableDonation              bool
}

// PoolConfig is an auto generated low-level Go binding around an user-defined struct.
type PoolConfig struct {
	LiquidityManagement         LiquidityManagement
	StaticSwapFeePercentage     *big.Int
	AggregateSwapFeePercentage  *big.Int
	AggregateYieldFeePercentage *big.Int
	TokenDecimalDiffs           *big.Int
	PauseWindowEndTime          uint32
	IsPoolRegistered            bool
	IsPoolInitialized           bool
	IsPoolPaused                bool
	IsPoolInRecoveryMode        bool
}

// PoolData is an auto generated low-level Go binding around an user-defined struct.
type PoolData struct {
	PoolConfigBits        [32]byte
	Tokens                []common.Address
	TokenInfo             []TokenInfo
	BalancesRaw           []*big.Int
	BalancesLiveScaled18  []*big.Int
	TokenRates            []*big.Int
	DecimalScalingFactors []*big.Int
}

// PoolRoleAccounts is an auto generated low-level Go binding around an user-defined struct.
type PoolRoleAccounts struct {
	PauseManager   common.Address
	SwapFeeManager common.Address
	PoolCreator    common.Address
}

// PoolSwapParams is an auto generated low-level Go binding around an user-defined struct.
type PoolSwapParams struct {
	Kind                uint8
	AmountGivenScaled18 *big.Int
	BalancesScaled18    []*big.Int
	IndexIn             *big.Int
	IndexOut            *big.Int
	Router              common.Address
	UserData            []byte
}

// TokenConfig is an auto generated low-level Go binding around an user-defined struct.
type TokenConfig struct {
	Token         common.Address
	TokenType     uint8
	RateProvider  common.Address
	PaysYieldFees bool
}

// TokenInfo is an auto generated low-level Go binding around an user-defined struct.
type TokenInfo struct {
	TokenType     uint8
	RateProvider  common.Address
	PaysYieldFees bool
}

// BalancerV3VaultMetaData contains all meta data concerning the BalancerV3Vault contract.
var BalancerV3VaultMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIVault\",\"name\":\"mainVault\",\"type\":\"address\"},{\"internalType\":\"contractIVaultAdmin\",\"name\":\"vaultAdmin\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"target\",\"type\":\"address\"}],\"name\":\"AddressEmptyCode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"AddressInsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AfterAddLiquidityHookFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AfterInitializeHookFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AfterRemoveLiquidityHookFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AfterSwapHookFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AmountGivenZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"}],\"name\":\"AmountInAboveMax\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"}],\"name\":\"AmountOutBelowMin\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BalanceNotSettled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BalanceOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BeforeAddLiquidityHookFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BeforeInitializeHookFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BeforeRemoveLiquidityHookFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BeforeSwapHookFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"}],\"name\":\"BptAmountInAboveMax\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"}],\"name\":\"BptAmountOutBelowMin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"}],\"name\":\"BufferAlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"}],\"name\":\"BufferNotInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BufferSharesInvalidOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"BufferSharesInvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"}],\"name\":\"BufferTotalSupplyTooLow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotReceiveEth\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CannotSwapSameToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"CodecOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DoesNotSupportAddLiquidityCustom\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DoesNotSupportDonation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DoesNotSupportRemoveLiquidityCustom\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DoesNotSupportUnbalancedLiquidity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"DynamicSwapFeeHookFailed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"allowance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"needed\",\"type\":\"uint256\"}],\"name\":\"ERC20InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"approver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidApprover\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"ERC20InvalidReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"ERC20InvalidSpender\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrorSelectorNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FailedInnerCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"FeePrecisionTooHigh\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxAmountIn\",\"type\":\"uint256\"}],\"name\":\"HookAdjustedAmountInAboveMax\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"}],\"name\":\"HookAdjustedAmountOutBelowMin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"HookAdjustedSwapLimit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"poolHooksContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"poolFactory\",\"type\":\"address\"}],\"name\":\"HookRegistrationFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InputLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidAddLiquidityKind\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidRemoveLiquidityKind\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTokenConfiguration\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTokenDecimals\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTokenType\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"}],\"name\":\"InvalidUnderlyingToken\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"issuedShares\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minIssuedShares\",\"type\":\"uint256\"}],\"name\":\"IssuedSharesBelowMin\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MaxTokens\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MinTokens\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotEnoughBufferShares\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"expectedUnderlyingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualUnderlyingAmount\",\"type\":\"uint256\"}],\"name\":\"NotEnoughUnderlying\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"expectedWrappedAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualWrappedAmount\",\"type\":\"uint256\"}],\"name\":\"NotEnoughWrapped\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotStaticCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotVaultDelegateCall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OutOfBounds\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PauseBufferPeriodDurationTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PercentageAboveMax\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolAlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolInRecoveryMode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolNotInRecoveryMode\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolNotInitialized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolNotPaused\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolPauseWindowExpired\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolPaused\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"}],\"name\":\"PoolTotalSupplyTooLow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProtocolFeesExceedTotalCollected\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"QueriesDisabled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"QueriesDisabledPermanently\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"QuoteResultSpoofed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"result\",\"type\":\"bytes\"}],\"name\":\"Result\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"RouterNotTrusted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"SafeCastOverflowedUintToInt\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SenderIsNotVault\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SwapFeePercentageTooHigh\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SwapFeePercentageTooLow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"SwapLimit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"TokenAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"TokenNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"expectedToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"actualToken\",\"type\":\"address\"}],\"name\":\"TokensMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TokensNotSorted\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TradeAmountTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VaultBuffersArePaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VaultIsNotUnlocked\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VaultNotPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VaultPauseWindowDurationTooLarge\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VaultPauseWindowExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"VaultPaused\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"}],\"name\":\"WrapAmountTooSmall\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WrongProtocolFeeControllerDeployment\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"underlyingToken\",\"type\":\"address\"}],\"name\":\"WrongUnderlyingToken\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WrongVaultAdminDeployment\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WrongVaultExtensionDeployment\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"aggregateSwapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"AggregateSwapFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"aggregateYieldFeePercentage\",\"type\":\"uint256\"}],\"name\":\"AggregateYieldFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIAuthorizer\",\"name\":\"newAuthorizer\",\"type\":\"address\"}],\"name\":\"AuthorizerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"burnedShares\",\"type\":\"uint256\"}],\"name\":\"BufferSharesBurned\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"issuedShares\",\"type\":\"uint256\"}],\"name\":\"BufferSharesMinted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"liquidityProvider\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"enumAddLiquidityKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"amountsAddedRaw\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"swapFeeAmountsRaw\",\"type\":\"uint256[]\"}],\"name\":\"LiquidityAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountUnderlying\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountWrapped\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"bufferBalances\",\"type\":\"bytes32\"}],\"name\":\"LiquidityAddedToBuffer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"liquidityProvider\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"enumRemoveLiquidityKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalSupply\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"amountsRemovedRaw\",\"type\":\"uint256[]\"},{\"indexed\":false,\"internalType\":\"uint256[]\",\"name\":\"swapFeeAmountsRaw\",\"type\":\"uint256[]\"}],\"name\":\"LiquidityRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountUnderlying\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountWrapped\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"bufferBalances\",\"type\":\"bytes32\"}],\"name\":\"LiquidityRemovedFromBuffer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"PoolInitialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"PoolPausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"recoveryMode\",\"type\":\"bool\"}],\"name\":\"PoolRecoveryModeStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"factory\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"enumTokenType\",\"name\":\"tokenType\",\"type\":\"uint8\"},{\"internalType\":\"contractIRateProvider\",\"name\":\"rateProvider\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"paysYieldFees\",\"type\":\"bool\"}],\"indexed\":false,\"internalType\":\"structTokenConfig[]\",\"name\":\"tokenConfig\",\"type\":\"tuple[]\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint32\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pauseManager\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"swapFeeManager\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"poolCreator\",\"type\":\"address\"}],\"indexed\":false,\"internalType\":\"structPoolRoleAccounts\",\"name\":\"roleAccounts\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"enableHookAdjustedAmounts\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallBeforeInitialize\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallAfterInitialize\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallComputeDynamicSwapFee\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallBeforeSwap\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallAfterSwap\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallBeforeAddLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallAfterAddLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallBeforeRemoveLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallAfterRemoveLiquidity\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"hooksContract\",\"type\":\"address\"}],\"indexed\":false,\"internalType\":\"structHooksConfig\",\"name\":\"hooksConfig\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"disableUnbalancedLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableAddLiquidityCustom\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableRemoveLiquidityCustom\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableDonation\",\"type\":\"bool\"}],\"indexed\":false,\"internalType\":\"structLiquidityManagement\",\"name\":\"liquidityManagement\",\"type\":\"tuple\"}],\"name\":\"PoolRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIProtocolFeeController\",\"name\":\"newProtocolFeeController\",\"type\":\"address\"}],\"name\":\"ProtocolFeeControllerChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"contractIERC20\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeeAmount\",\"type\":\"uint256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"}],\"name\":\"SwapFeePercentageChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"burnedShares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"withdrawnUnderlying\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"bufferBalances\",\"type\":\"bytes32\"}],\"name\":\"Unwrap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"eventKey\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"eventData\",\"type\":\"bytes\"}],\"name\":\"VaultAuxiliary\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"VaultBuffersPausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"VaultPausedStateChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"VaultQueriesDisabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[],\"name\":\"VaultQueriesEnabled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"depositedUnderlying\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"mintedShares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"bufferBalances\",\"type\":\"bytes32\"}],\"name\":\"Wrap\",\"type\":\"event\"},{\"stateMutability\":\"payable\",\"type\":\"fallback\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"enumSwapKind\",\"name\":\"kind\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"amountGivenScaled18\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"balancesScaled18\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"indexIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"indexOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"router\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"internalType\":\"structPoolSwapParams\",\"name\":\"swapParams\",\"type\":\"tuple\"}],\"name\":\"computeDynamicSwapFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"dynamicSwapFeePercentage\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"eventKey\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"eventData\",\"type\":\"bytes\"}],\"name\":\"emitAuxiliaryEvent\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getAddLiquidityCalledFlag\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getAggregateSwapFeeAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getAggregateYieldFeeAmount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getAuthorizer\",\"outputs\":[{\"internalType\":\"contractIAuthorizer\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getBptRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"rate\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getCurrentLiveBalances\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"balancesLiveScaled18\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"}],\"name\":\"getERC4626BufferAsset\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"asset\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getHooksConfig\",\"outputs\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"enableHookAdjustedAmounts\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallBeforeInitialize\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallAfterInitialize\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallComputeDynamicSwapFee\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallBeforeSwap\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallAfterSwap\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallBeforeAddLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallAfterAddLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallBeforeRemoveLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldCallAfterRemoveLiquidity\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"hooksContract\",\"type\":\"address\"}],\"internalType\":\"structHooksConfig\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getNonzeroDeltaCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolConfig\",\"outputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bool\",\"name\":\"disableUnbalancedLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableAddLiquidityCustom\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableRemoveLiquidityCustom\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableDonation\",\"type\":\"bool\"}],\"internalType\":\"structLiquidityManagement\",\"name\":\"liquidityManagement\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"staticSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"aggregateSwapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"aggregateYieldFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint40\",\"name\":\"tokenDecimalDiffs\",\"type\":\"uint40\"},{\"internalType\":\"uint32\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"isPoolRegistered\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"isPoolInitialized\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"isPoolPaused\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"isPoolInRecoveryMode\",\"type\":\"bool\"}],\"internalType\":\"structPoolConfig\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolData\",\"outputs\":[{\"components\":[{\"internalType\":\"PoolConfigBits\",\"name\":\"poolConfigBits\",\"type\":\"bytes32\"},{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"enumTokenType\",\"name\":\"tokenType\",\"type\":\"uint8\"},{\"internalType\":\"contractIRateProvider\",\"name\":\"rateProvider\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"paysYieldFees\",\"type\":\"bool\"}],\"internalType\":\"structTokenInfo[]\",\"name\":\"tokenInfo\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"balancesRaw\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"balancesLiveScaled18\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"tokenRates\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"decimalScalingFactors\",\"type\":\"uint256[]\"}],\"internalType\":\"structPoolData\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolPausedState\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"},{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolRoleAccounts\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"pauseManager\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"swapFeeManager\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"poolCreator\",\"type\":\"address\"}],\"internalType\":\"structPoolRoleAccounts\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolTokenInfo\",\"outputs\":[{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"enumTokenType\",\"name\":\"tokenType\",\"type\":\"uint8\"},{\"internalType\":\"contractIRateProvider\",\"name\":\"rateProvider\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"paysYieldFees\",\"type\":\"bool\"}],\"internalType\":\"structTokenInfo[]\",\"name\":\"tokenInfo\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256[]\",\"name\":\"balancesRaw\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"lastBalancesLiveScaled18\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolTokenRates\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"decimalScalingFactors\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256[]\",\"name\":\"tokenRates\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getPoolTokens\",\"outputs\":[{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getProtocolFeeController\",\"outputs\":[{\"internalType\":\"contractIProtocolFeeController\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getReservesOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"getStaticSwapFeePercentage\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"getTokenDelta\",\"outputs\":[{\"internalType\":\"int256\",\"name\":\"\",\"type\":\"int256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVaultAdmin\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"contractIERC20[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"exactAmountsIn\",\"type\":\"uint256[]\"},{\"internalType\":\"uint256\",\"name\":\"minBptAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"userData\",\"type\":\"bytes\"}],\"name\":\"initialize\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"bptAmountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIERC4626\",\"name\":\"wrappedToken\",\"type\":\"address\"}],\"name\":\"isERC4626BufferInitialized\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"isPoolInRecoveryMode\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"isPoolInitialized\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"isPoolPaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"}],\"name\":\"isPoolRegistered\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isQueryDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isQueryDisabledPermanently\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"isUnlocked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"quote\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"result\",\"type\":\"bytes\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"quoteAndRevert\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"reentrancyGuardEntered\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"contractIERC20\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"enumTokenType\",\"name\":\"tokenType\",\"type\":\"uint8\"},{\"internalType\":\"contractIRateProvider\",\"name\":\"rateProvider\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"paysYieldFees\",\"type\":\"bool\"}],\"internalType\":\"structTokenConfig[]\",\"name\":\"tokenConfig\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"swapFeePercentage\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"pauseWindowEndTime\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"protocolFeeExempt\",\"type\":\"bool\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"pauseManager\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"swapFeeManager\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"poolCreator\",\"type\":\"address\"}],\"internalType\":\"structPoolRoleAccounts\",\"name\":\"roleAccounts\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"poolHooksContract\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"bool\",\"name\":\"disableUnbalancedLiquidity\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableAddLiquidityCustom\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableRemoveLiquidityCustom\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"enableDonation\",\"type\":\"bool\"}],\"internalType\":\"structLiquidityManagement\",\"name\":\"liquidityManagement\",\"type\":\"tuple\"}],\"name\":\"registerPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pool\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactBptAmountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountsOut\",\"type\":\"uint256[]\"}],\"name\":\"removeLiquidityRecovery\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"amountsOutRaw\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vault\",\"outputs\":[{\"internalType\":\"contractIVault\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"stateMutability\":\"payable\",\"type\":\"receive\"}]",
}

// BalancerV3VaultABI is the input ABI used to generate the binding from.
// Deprecated: Use BalancerV3VaultMetaData.ABI instead.
var BalancerV3VaultABI = BalancerV3VaultMetaData.ABI

// BalancerV3Vault is an auto generated Go binding around an Ethereum contract.
type BalancerV3Vault struct {
	BalancerV3VaultCaller     // Read-only binding to the contract
	BalancerV3VaultTransactor // Write-only binding to the contract
	BalancerV3VaultFilterer   // Log filterer for contract events
}

// BalancerV3VaultCaller is an auto generated read-only Go binding around an Ethereum contract.
type BalancerV3VaultCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3VaultTransactor is an auto generated write-only Go binding around an Ethereum contract.
type BalancerV3VaultTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3VaultFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type BalancerV3VaultFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// BalancerV3VaultSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type BalancerV3VaultSession struct {
	Contract     *BalancerV3Vault  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// BalancerV3VaultCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type BalancerV3VaultCallerSession struct {
	Contract *BalancerV3VaultCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// BalancerV3VaultTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type BalancerV3VaultTransactorSession struct {
	Contract     *BalancerV3VaultTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// BalancerV3VaultRaw is an auto generated low-level Go binding around an Ethereum contract.
type BalancerV3VaultRaw struct {
	Contract *BalancerV3Vault // Generic contract binding to access the raw methods on
}

// BalancerV3VaultCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type BalancerV3VaultCallerRaw struct {
	Contract *BalancerV3VaultCaller // Generic read-only contract binding to access the raw methods on
}

// BalancerV3VaultTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type BalancerV3VaultTransactorRaw struct {
	Contract *BalancerV3VaultTransactor // Generic write-only contract binding to access the raw methods on
}

// NewBalancerV3Vault creates a new instance of BalancerV3Vault, bound to a specific deployed contract.
func NewBalancerV3Vault(address common.Address, backend bind.ContractBackend) (*BalancerV3Vault, error) {
	contract, err := bindBalancerV3Vault(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &BalancerV3Vault{BalancerV3VaultCaller: BalancerV3VaultCaller{contract: contract}, BalancerV3VaultTransactor: BalancerV3VaultTransactor{contract: contract}, BalancerV3VaultFilterer: BalancerV3VaultFilterer{contract: contract}}, nil
}

// NewBalancerV3VaultCaller creates a new read-only instance of BalancerV3Vault, bound to a specific deployed contract.
func NewBalancerV3VaultCaller(address common.Address, caller bind.ContractCaller) (*BalancerV3VaultCaller, error) {
	contract, err := bindBalancerV3Vault(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultCaller{contract: contract}, nil
}

// NewBalancerV3VaultTransactor creates a new write-only instance of BalancerV3Vault, bound to a specific deployed contract.
func NewBalancerV3VaultTransactor(address common.Address, transactor bind.ContractTransactor) (*BalancerV3VaultTransactor, error) {
	contract, err := bindBalancerV3Vault(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultTransactor{contract: contract}, nil
}

// NewBalancerV3VaultFilterer creates a new log filterer instance of BalancerV3Vault, bound to a specific deployed contract.
func NewBalancerV3VaultFilterer(address common.Address, filterer bind.ContractFilterer) (*BalancerV3VaultFilterer, error) {
	contract, err := bindBalancerV3Vault(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultFilterer{contract: contract}, nil
}

// bindBalancerV3Vault binds a generic wrapper to an already deployed contract.
func bindBalancerV3Vault(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := BalancerV3VaultMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3Vault *BalancerV3VaultRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3Vault.Contract.BalancerV3VaultCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3Vault *BalancerV3VaultRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.BalancerV3VaultTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3Vault *BalancerV3VaultRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.BalancerV3VaultTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_BalancerV3Vault *BalancerV3VaultCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _BalancerV3Vault.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_BalancerV3Vault *BalancerV3VaultTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_BalancerV3Vault *BalancerV3VaultTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.contract.Transact(opts, method, params...)
}

// Allowance is a free data retrieval call binding the contract method 0x927da105.
//
// Solidity: function allowance(address token, address owner, address spender) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCaller) Allowance(opts *bind.CallOpts, token common.Address, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "allowance", token, owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0x927da105.
//
// Solidity: function allowance(address token, address owner, address spender) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultSession) Allowance(token common.Address, owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.Allowance(&_BalancerV3Vault.CallOpts, token, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0x927da105.
//
// Solidity: function allowance(address token, address owner, address spender) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) Allowance(token common.Address, owner common.Address, spender common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.Allowance(&_BalancerV3Vault.CallOpts, token, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0xf7888aec.
//
// Solidity: function balanceOf(address token, address account) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCaller) BalanceOf(opts *bind.CallOpts, token common.Address, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "balanceOf", token, account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0xf7888aec.
//
// Solidity: function balanceOf(address token, address account) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultSession) BalanceOf(token common.Address, account common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.BalanceOf(&_BalancerV3Vault.CallOpts, token, account)
}

// BalanceOf is a free data retrieval call binding the contract method 0xf7888aec.
//
// Solidity: function balanceOf(address token, address account) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) BalanceOf(token common.Address, account common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.BalanceOf(&_BalancerV3Vault.CallOpts, token, account)
}

// ComputeDynamicSwapFeePercentage is a free data retrieval call binding the contract method 0x4d472bdd.
//
// Solidity: function computeDynamicSwapFeePercentage(address pool, (uint8,uint256,uint256[],uint256,uint256,address,bytes) swapParams) view returns(uint256 dynamicSwapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultCaller) ComputeDynamicSwapFeePercentage(opts *bind.CallOpts, pool common.Address, swapParams PoolSwapParams) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "computeDynamicSwapFeePercentage", pool, swapParams)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ComputeDynamicSwapFeePercentage is a free data retrieval call binding the contract method 0x4d472bdd.
//
// Solidity: function computeDynamicSwapFeePercentage(address pool, (uint8,uint256,uint256[],uint256,uint256,address,bytes) swapParams) view returns(uint256 dynamicSwapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultSession) ComputeDynamicSwapFeePercentage(pool common.Address, swapParams PoolSwapParams) (*big.Int, error) {
	return _BalancerV3Vault.Contract.ComputeDynamicSwapFeePercentage(&_BalancerV3Vault.CallOpts, pool, swapParams)
}

// ComputeDynamicSwapFeePercentage is a free data retrieval call binding the contract method 0x4d472bdd.
//
// Solidity: function computeDynamicSwapFeePercentage(address pool, (uint8,uint256,uint256[],uint256,uint256,address,bytes) swapParams) view returns(uint256 dynamicSwapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) ComputeDynamicSwapFeePercentage(pool common.Address, swapParams PoolSwapParams) (*big.Int, error) {
	return _BalancerV3Vault.Contract.ComputeDynamicSwapFeePercentage(&_BalancerV3Vault.CallOpts, pool, swapParams)
}

// GetAddLiquidityCalledFlag is a free data retrieval call binding the contract method 0xace9b89b.
//
// Solidity: function getAddLiquidityCalledFlag(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetAddLiquidityCalledFlag(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getAddLiquidityCalledFlag", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// GetAddLiquidityCalledFlag is a free data retrieval call binding the contract method 0xace9b89b.
//
// Solidity: function getAddLiquidityCalledFlag(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) GetAddLiquidityCalledFlag(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.GetAddLiquidityCalledFlag(&_BalancerV3Vault.CallOpts, pool)
}

// GetAddLiquidityCalledFlag is a free data retrieval call binding the contract method 0xace9b89b.
//
// Solidity: function getAddLiquidityCalledFlag(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetAddLiquidityCalledFlag(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.GetAddLiquidityCalledFlag(&_BalancerV3Vault.CallOpts, pool)
}

// GetAggregateSwapFeeAmount is a free data retrieval call binding the contract method 0x85e0b999.
//
// Solidity: function getAggregateSwapFeeAmount(address pool, address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetAggregateSwapFeeAmount(opts *bind.CallOpts, pool common.Address, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getAggregateSwapFeeAmount", pool, token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAggregateSwapFeeAmount is a free data retrieval call binding the contract method 0x85e0b999.
//
// Solidity: function getAggregateSwapFeeAmount(address pool, address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultSession) GetAggregateSwapFeeAmount(pool common.Address, token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetAggregateSwapFeeAmount(&_BalancerV3Vault.CallOpts, pool, token)
}

// GetAggregateSwapFeeAmount is a free data retrieval call binding the contract method 0x85e0b999.
//
// Solidity: function getAggregateSwapFeeAmount(address pool, address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetAggregateSwapFeeAmount(pool common.Address, token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetAggregateSwapFeeAmount(&_BalancerV3Vault.CallOpts, pool, token)
}

// GetAggregateYieldFeeAmount is a free data retrieval call binding the contract method 0x00fdfa13.
//
// Solidity: function getAggregateYieldFeeAmount(address pool, address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetAggregateYieldFeeAmount(opts *bind.CallOpts, pool common.Address, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getAggregateYieldFeeAmount", pool, token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAggregateYieldFeeAmount is a free data retrieval call binding the contract method 0x00fdfa13.
//
// Solidity: function getAggregateYieldFeeAmount(address pool, address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultSession) GetAggregateYieldFeeAmount(pool common.Address, token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetAggregateYieldFeeAmount(&_BalancerV3Vault.CallOpts, pool, token)
}

// GetAggregateYieldFeeAmount is a free data retrieval call binding the contract method 0x00fdfa13.
//
// Solidity: function getAggregateYieldFeeAmount(address pool, address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetAggregateYieldFeeAmount(pool common.Address, token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetAggregateYieldFeeAmount(&_BalancerV3Vault.CallOpts, pool, token)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetAuthorizer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getAuthorizer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV3Vault.Contract.GetAuthorizer(&_BalancerV3Vault.CallOpts)
}

// GetAuthorizer is a free data retrieval call binding the contract method 0xaaabadc5.
//
// Solidity: function getAuthorizer() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetAuthorizer() (common.Address, error) {
	return _BalancerV3Vault.Contract.GetAuthorizer(&_BalancerV3Vault.CallOpts)
}

// GetBptRate is a free data retrieval call binding the contract method 0x4f037ee7.
//
// Solidity: function getBptRate(address pool) view returns(uint256 rate)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetBptRate(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getBptRate", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBptRate is a free data retrieval call binding the contract method 0x4f037ee7.
//
// Solidity: function getBptRate(address pool) view returns(uint256 rate)
func (_BalancerV3Vault *BalancerV3VaultSession) GetBptRate(pool common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetBptRate(&_BalancerV3Vault.CallOpts, pool)
}

// GetBptRate is a free data retrieval call binding the contract method 0x4f037ee7.
//
// Solidity: function getBptRate(address pool) view returns(uint256 rate)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetBptRate(pool common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetBptRate(&_BalancerV3Vault.CallOpts, pool)
}

// GetCurrentLiveBalances is a free data retrieval call binding the contract method 0x535cfd8a.
//
// Solidity: function getCurrentLiveBalances(address pool) view returns(uint256[] balancesLiveScaled18)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetCurrentLiveBalances(opts *bind.CallOpts, pool common.Address) ([]*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getCurrentLiveBalances", pool)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// GetCurrentLiveBalances is a free data retrieval call binding the contract method 0x535cfd8a.
//
// Solidity: function getCurrentLiveBalances(address pool) view returns(uint256[] balancesLiveScaled18)
func (_BalancerV3Vault *BalancerV3VaultSession) GetCurrentLiveBalances(pool common.Address) ([]*big.Int, error) {
	return _BalancerV3Vault.Contract.GetCurrentLiveBalances(&_BalancerV3Vault.CallOpts, pool)
}

// GetCurrentLiveBalances is a free data retrieval call binding the contract method 0x535cfd8a.
//
// Solidity: function getCurrentLiveBalances(address pool) view returns(uint256[] balancesLiveScaled18)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetCurrentLiveBalances(pool common.Address) ([]*big.Int, error) {
	return _BalancerV3Vault.Contract.GetCurrentLiveBalances(&_BalancerV3Vault.CallOpts, pool)
}

// GetERC4626BufferAsset is a free data retrieval call binding the contract method 0x4afbaf5a.
//
// Solidity: function getERC4626BufferAsset(address wrappedToken) view returns(address asset)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetERC4626BufferAsset(opts *bind.CallOpts, wrappedToken common.Address) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getERC4626BufferAsset", wrappedToken)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetERC4626BufferAsset is a free data retrieval call binding the contract method 0x4afbaf5a.
//
// Solidity: function getERC4626BufferAsset(address wrappedToken) view returns(address asset)
func (_BalancerV3Vault *BalancerV3VaultSession) GetERC4626BufferAsset(wrappedToken common.Address) (common.Address, error) {
	return _BalancerV3Vault.Contract.GetERC4626BufferAsset(&_BalancerV3Vault.CallOpts, wrappedToken)
}

// GetERC4626BufferAsset is a free data retrieval call binding the contract method 0x4afbaf5a.
//
// Solidity: function getERC4626BufferAsset(address wrappedToken) view returns(address asset)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetERC4626BufferAsset(wrappedToken common.Address) (common.Address, error) {
	return _BalancerV3Vault.Contract.GetERC4626BufferAsset(&_BalancerV3Vault.CallOpts, wrappedToken)
}

// GetHooksConfig is a free data retrieval call binding the contract method 0xce8630d4.
//
// Solidity: function getHooksConfig(address pool) view returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,address))
func (_BalancerV3Vault *BalancerV3VaultCaller) GetHooksConfig(opts *bind.CallOpts, pool common.Address) (HooksConfig, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getHooksConfig", pool)

	if err != nil {
		return *new(HooksConfig), err
	}

	out0 := *abi.ConvertType(out[0], new(HooksConfig)).(*HooksConfig)

	return out0, err

}

// GetHooksConfig is a free data retrieval call binding the contract method 0xce8630d4.
//
// Solidity: function getHooksConfig(address pool) view returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,address))
func (_BalancerV3Vault *BalancerV3VaultSession) GetHooksConfig(pool common.Address) (HooksConfig, error) {
	return _BalancerV3Vault.Contract.GetHooksConfig(&_BalancerV3Vault.CallOpts, pool)
}

// GetHooksConfig is a free data retrieval call binding the contract method 0xce8630d4.
//
// Solidity: function getHooksConfig(address pool) view returns((bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,address))
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetHooksConfig(pool common.Address) (HooksConfig, error) {
	return _BalancerV3Vault.Contract.GetHooksConfig(&_BalancerV3Vault.CallOpts, pool)
}

// GetNonzeroDeltaCount is a free data retrieval call binding the contract method 0xdb817187.
//
// Solidity: function getNonzeroDeltaCount() view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetNonzeroDeltaCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getNonzeroDeltaCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetNonzeroDeltaCount is a free data retrieval call binding the contract method 0xdb817187.
//
// Solidity: function getNonzeroDeltaCount() view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultSession) GetNonzeroDeltaCount() (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetNonzeroDeltaCount(&_BalancerV3Vault.CallOpts)
}

// GetNonzeroDeltaCount is a free data retrieval call binding the contract method 0xdb817187.
//
// Solidity: function getNonzeroDeltaCount() view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetNonzeroDeltaCount() (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetNonzeroDeltaCount(&_BalancerV3Vault.CallOpts)
}

// GetPoolConfig is a free data retrieval call binding the contract method 0xf29486a1.
//
// Solidity: function getPoolConfig(address pool) view returns(((bool,bool,bool,bool),uint256,uint256,uint256,uint40,uint32,bool,bool,bool,bool))
func (_BalancerV3Vault *BalancerV3VaultCaller) GetPoolConfig(opts *bind.CallOpts, pool common.Address) (PoolConfig, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getPoolConfig", pool)

	if err != nil {
		return *new(PoolConfig), err
	}

	out0 := *abi.ConvertType(out[0], new(PoolConfig)).(*PoolConfig)

	return out0, err

}

// GetPoolConfig is a free data retrieval call binding the contract method 0xf29486a1.
//
// Solidity: function getPoolConfig(address pool) view returns(((bool,bool,bool,bool),uint256,uint256,uint256,uint40,uint32,bool,bool,bool,bool))
func (_BalancerV3Vault *BalancerV3VaultSession) GetPoolConfig(pool common.Address) (PoolConfig, error) {
	return _BalancerV3Vault.Contract.GetPoolConfig(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolConfig is a free data retrieval call binding the contract method 0xf29486a1.
//
// Solidity: function getPoolConfig(address pool) view returns(((bool,bool,bool,bool),uint256,uint256,uint256,uint40,uint32,bool,bool,bool,bool))
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetPoolConfig(pool common.Address) (PoolConfig, error) {
	return _BalancerV3Vault.Contract.GetPoolConfig(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolData is a free data retrieval call binding the contract method 0x13d21cdf.
//
// Solidity: function getPoolData(address pool) view returns((bytes32,address[],(uint8,address,bool)[],uint256[],uint256[],uint256[],uint256[]))
func (_BalancerV3Vault *BalancerV3VaultCaller) GetPoolData(opts *bind.CallOpts, pool common.Address) (PoolData, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getPoolData", pool)

	if err != nil {
		return *new(PoolData), err
	}

	out0 := *abi.ConvertType(out[0], new(PoolData)).(*PoolData)

	return out0, err

}

// GetPoolData is a free data retrieval call binding the contract method 0x13d21cdf.
//
// Solidity: function getPoolData(address pool) view returns((bytes32,address[],(uint8,address,bool)[],uint256[],uint256[],uint256[],uint256[]))
func (_BalancerV3Vault *BalancerV3VaultSession) GetPoolData(pool common.Address) (PoolData, error) {
	return _BalancerV3Vault.Contract.GetPoolData(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolData is a free data retrieval call binding the contract method 0x13d21cdf.
//
// Solidity: function getPoolData(address pool) view returns((bytes32,address[],(uint8,address,bool)[],uint256[],uint256[],uint256[],uint256[]))
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetPoolData(pool common.Address) (PoolData, error) {
	return _BalancerV3Vault.Contract.GetPoolData(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolPausedState is a free data retrieval call binding the contract method 0x15e32046.
//
// Solidity: function getPoolPausedState(address pool) view returns(bool, uint32, uint32, address)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetPoolPausedState(opts *bind.CallOpts, pool common.Address) (bool, uint32, uint32, common.Address, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getPoolPausedState", pool)

	if err != nil {
		return *new(bool), *new(uint32), *new(uint32), *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	out1 := *abi.ConvertType(out[1], new(uint32)).(*uint32)
	out2 := *abi.ConvertType(out[2], new(uint32)).(*uint32)
	out3 := *abi.ConvertType(out[3], new(common.Address)).(*common.Address)

	return out0, out1, out2, out3, err

}

// GetPoolPausedState is a free data retrieval call binding the contract method 0x15e32046.
//
// Solidity: function getPoolPausedState(address pool) view returns(bool, uint32, uint32, address)
func (_BalancerV3Vault *BalancerV3VaultSession) GetPoolPausedState(pool common.Address) (bool, uint32, uint32, common.Address, error) {
	return _BalancerV3Vault.Contract.GetPoolPausedState(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolPausedState is a free data retrieval call binding the contract method 0x15e32046.
//
// Solidity: function getPoolPausedState(address pool) view returns(bool, uint32, uint32, address)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetPoolPausedState(pool common.Address) (bool, uint32, uint32, common.Address, error) {
	return _BalancerV3Vault.Contract.GetPoolPausedState(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolRoleAccounts is a free data retrieval call binding the contract method 0xe9ddeb26.
//
// Solidity: function getPoolRoleAccounts(address pool) view returns((address,address,address))
func (_BalancerV3Vault *BalancerV3VaultCaller) GetPoolRoleAccounts(opts *bind.CallOpts, pool common.Address) (PoolRoleAccounts, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getPoolRoleAccounts", pool)

	if err != nil {
		return *new(PoolRoleAccounts), err
	}

	out0 := *abi.ConvertType(out[0], new(PoolRoleAccounts)).(*PoolRoleAccounts)

	return out0, err

}

// GetPoolRoleAccounts is a free data retrieval call binding the contract method 0xe9ddeb26.
//
// Solidity: function getPoolRoleAccounts(address pool) view returns((address,address,address))
func (_BalancerV3Vault *BalancerV3VaultSession) GetPoolRoleAccounts(pool common.Address) (PoolRoleAccounts, error) {
	return _BalancerV3Vault.Contract.GetPoolRoleAccounts(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolRoleAccounts is a free data retrieval call binding the contract method 0xe9ddeb26.
//
// Solidity: function getPoolRoleAccounts(address pool) view returns((address,address,address))
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetPoolRoleAccounts(pool common.Address) (PoolRoleAccounts, error) {
	return _BalancerV3Vault.Contract.GetPoolRoleAccounts(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolTokenInfo is a free data retrieval call binding the contract method 0x67e0e076.
//
// Solidity: function getPoolTokenInfo(address pool) view returns(address[] tokens, (uint8,address,bool)[] tokenInfo, uint256[] balancesRaw, uint256[] lastBalancesLiveScaled18)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetPoolTokenInfo(opts *bind.CallOpts, pool common.Address) (struct {
	Tokens                   []common.Address
	TokenInfo                []TokenInfo
	BalancesRaw              []*big.Int
	LastBalancesLiveScaled18 []*big.Int
}, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getPoolTokenInfo", pool)

	outstruct := new(struct {
		Tokens                   []common.Address
		TokenInfo                []TokenInfo
		BalancesRaw              []*big.Int
		LastBalancesLiveScaled18 []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Tokens = *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	outstruct.TokenInfo = *abi.ConvertType(out[1], new([]TokenInfo)).(*[]TokenInfo)
	outstruct.BalancesRaw = *abi.ConvertType(out[2], new([]*big.Int)).(*[]*big.Int)
	outstruct.LastBalancesLiveScaled18 = *abi.ConvertType(out[3], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetPoolTokenInfo is a free data retrieval call binding the contract method 0x67e0e076.
//
// Solidity: function getPoolTokenInfo(address pool) view returns(address[] tokens, (uint8,address,bool)[] tokenInfo, uint256[] balancesRaw, uint256[] lastBalancesLiveScaled18)
func (_BalancerV3Vault *BalancerV3VaultSession) GetPoolTokenInfo(pool common.Address) (struct {
	Tokens                   []common.Address
	TokenInfo                []TokenInfo
	BalancesRaw              []*big.Int
	LastBalancesLiveScaled18 []*big.Int
}, error) {
	return _BalancerV3Vault.Contract.GetPoolTokenInfo(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolTokenInfo is a free data retrieval call binding the contract method 0x67e0e076.
//
// Solidity: function getPoolTokenInfo(address pool) view returns(address[] tokens, (uint8,address,bool)[] tokenInfo, uint256[] balancesRaw, uint256[] lastBalancesLiveScaled18)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetPoolTokenInfo(pool common.Address) (struct {
	Tokens                   []common.Address
	TokenInfo                []TokenInfo
	BalancesRaw              []*big.Int
	LastBalancesLiveScaled18 []*big.Int
}, error) {
	return _BalancerV3Vault.Contract.GetPoolTokenInfo(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolTokenRates is a free data retrieval call binding the contract method 0x7e361bde.
//
// Solidity: function getPoolTokenRates(address pool) view returns(uint256[] decimalScalingFactors, uint256[] tokenRates)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetPoolTokenRates(opts *bind.CallOpts, pool common.Address) (struct {
	DecimalScalingFactors []*big.Int
	TokenRates            []*big.Int
}, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getPoolTokenRates", pool)

	outstruct := new(struct {
		DecimalScalingFactors []*big.Int
		TokenRates            []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.DecimalScalingFactors = *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)
	outstruct.TokenRates = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// GetPoolTokenRates is a free data retrieval call binding the contract method 0x7e361bde.
//
// Solidity: function getPoolTokenRates(address pool) view returns(uint256[] decimalScalingFactors, uint256[] tokenRates)
func (_BalancerV3Vault *BalancerV3VaultSession) GetPoolTokenRates(pool common.Address) (struct {
	DecimalScalingFactors []*big.Int
	TokenRates            []*big.Int
}, error) {
	return _BalancerV3Vault.Contract.GetPoolTokenRates(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolTokenRates is a free data retrieval call binding the contract method 0x7e361bde.
//
// Solidity: function getPoolTokenRates(address pool) view returns(uint256[] decimalScalingFactors, uint256[] tokenRates)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetPoolTokenRates(pool common.Address) (struct {
	DecimalScalingFactors []*big.Int
	TokenRates            []*big.Int
}, error) {
	return _BalancerV3Vault.Contract.GetPoolTokenRates(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolTokens is a free data retrieval call binding the contract method 0xca4f2803.
//
// Solidity: function getPoolTokens(address pool) view returns(address[] tokens)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetPoolTokens(opts *bind.CallOpts, pool common.Address) ([]common.Address, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getPoolTokens", pool)

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetPoolTokens is a free data retrieval call binding the contract method 0xca4f2803.
//
// Solidity: function getPoolTokens(address pool) view returns(address[] tokens)
func (_BalancerV3Vault *BalancerV3VaultSession) GetPoolTokens(pool common.Address) ([]common.Address, error) {
	return _BalancerV3Vault.Contract.GetPoolTokens(&_BalancerV3Vault.CallOpts, pool)
}

// GetPoolTokens is a free data retrieval call binding the contract method 0xca4f2803.
//
// Solidity: function getPoolTokens(address pool) view returns(address[] tokens)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetPoolTokens(pool common.Address) ([]common.Address, error) {
	return _BalancerV3Vault.Contract.GetPoolTokens(&_BalancerV3Vault.CallOpts, pool)
}

// GetProtocolFeeController is a free data retrieval call binding the contract method 0x85f2dbd4.
//
// Solidity: function getProtocolFeeController() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetProtocolFeeController(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getProtocolFeeController")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetProtocolFeeController is a free data retrieval call binding the contract method 0x85f2dbd4.
//
// Solidity: function getProtocolFeeController() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultSession) GetProtocolFeeController() (common.Address, error) {
	return _BalancerV3Vault.Contract.GetProtocolFeeController(&_BalancerV3Vault.CallOpts)
}

// GetProtocolFeeController is a free data retrieval call binding the contract method 0x85f2dbd4.
//
// Solidity: function getProtocolFeeController() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetProtocolFeeController() (common.Address, error) {
	return _BalancerV3Vault.Contract.GetProtocolFeeController(&_BalancerV3Vault.CallOpts)
}

// GetReservesOf is a free data retrieval call binding the contract method 0x96787092.
//
// Solidity: function getReservesOf(address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetReservesOf(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getReservesOf", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetReservesOf is a free data retrieval call binding the contract method 0x96787092.
//
// Solidity: function getReservesOf(address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultSession) GetReservesOf(token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetReservesOf(&_BalancerV3Vault.CallOpts, token)
}

// GetReservesOf is a free data retrieval call binding the contract method 0x96787092.
//
// Solidity: function getReservesOf(address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetReservesOf(token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetReservesOf(&_BalancerV3Vault.CallOpts, token)
}

// GetStaticSwapFeePercentage is a free data retrieval call binding the contract method 0xb45090f9.
//
// Solidity: function getStaticSwapFeePercentage(address pool) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetStaticSwapFeePercentage(opts *bind.CallOpts, pool common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getStaticSwapFeePercentage", pool)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetStaticSwapFeePercentage is a free data retrieval call binding the contract method 0xb45090f9.
//
// Solidity: function getStaticSwapFeePercentage(address pool) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultSession) GetStaticSwapFeePercentage(pool common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetStaticSwapFeePercentage(&_BalancerV3Vault.CallOpts, pool)
}

// GetStaticSwapFeePercentage is a free data retrieval call binding the contract method 0xb45090f9.
//
// Solidity: function getStaticSwapFeePercentage(address pool) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetStaticSwapFeePercentage(pool common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetStaticSwapFeePercentage(&_BalancerV3Vault.CallOpts, pool)
}

// GetTokenDelta is a free data retrieval call binding the contract method 0x9e825ff5.
//
// Solidity: function getTokenDelta(address token) view returns(int256)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetTokenDelta(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getTokenDelta", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTokenDelta is a free data retrieval call binding the contract method 0x9e825ff5.
//
// Solidity: function getTokenDelta(address token) view returns(int256)
func (_BalancerV3Vault *BalancerV3VaultSession) GetTokenDelta(token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetTokenDelta(&_BalancerV3Vault.CallOpts, token)
}

// GetTokenDelta is a free data retrieval call binding the contract method 0x9e825ff5.
//
// Solidity: function getTokenDelta(address token) view returns(int256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetTokenDelta(token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.GetTokenDelta(&_BalancerV3Vault.CallOpts, token)
}

// GetVaultAdmin is a free data retrieval call binding the contract method 0x1ba0ae45.
//
// Solidity: function getVaultAdmin() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultCaller) GetVaultAdmin(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "getVaultAdmin")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetVaultAdmin is a free data retrieval call binding the contract method 0x1ba0ae45.
//
// Solidity: function getVaultAdmin() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultSession) GetVaultAdmin() (common.Address, error) {
	return _BalancerV3Vault.Contract.GetVaultAdmin(&_BalancerV3Vault.CallOpts)
}

// GetVaultAdmin is a free data retrieval call binding the contract method 0x1ba0ae45.
//
// Solidity: function getVaultAdmin() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) GetVaultAdmin() (common.Address, error) {
	return _BalancerV3Vault.Contract.GetVaultAdmin(&_BalancerV3Vault.CallOpts)
}

// IsERC4626BufferInitialized is a free data retrieval call binding the contract method 0x6844846b.
//
// Solidity: function isERC4626BufferInitialized(address wrappedToken) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) IsERC4626BufferInitialized(opts *bind.CallOpts, wrappedToken common.Address) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "isERC4626BufferInitialized", wrappedToken)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsERC4626BufferInitialized is a free data retrieval call binding the contract method 0x6844846b.
//
// Solidity: function isERC4626BufferInitialized(address wrappedToken) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) IsERC4626BufferInitialized(wrappedToken common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsERC4626BufferInitialized(&_BalancerV3Vault.CallOpts, wrappedToken)
}

// IsERC4626BufferInitialized is a free data retrieval call binding the contract method 0x6844846b.
//
// Solidity: function isERC4626BufferInitialized(address wrappedToken) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) IsERC4626BufferInitialized(wrappedToken common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsERC4626BufferInitialized(&_BalancerV3Vault.CallOpts, wrappedToken)
}

// IsPoolInRecoveryMode is a free data retrieval call binding the contract method 0xbe7d628a.
//
// Solidity: function isPoolInRecoveryMode(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) IsPoolInRecoveryMode(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "isPoolInRecoveryMode", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPoolInRecoveryMode is a free data retrieval call binding the contract method 0xbe7d628a.
//
// Solidity: function isPoolInRecoveryMode(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) IsPoolInRecoveryMode(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsPoolInRecoveryMode(&_BalancerV3Vault.CallOpts, pool)
}

// IsPoolInRecoveryMode is a free data retrieval call binding the contract method 0xbe7d628a.
//
// Solidity: function isPoolInRecoveryMode(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) IsPoolInRecoveryMode(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsPoolInRecoveryMode(&_BalancerV3Vault.CallOpts, pool)
}

// IsPoolInitialized is a free data retrieval call binding the contract method 0x532cec7c.
//
// Solidity: function isPoolInitialized(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) IsPoolInitialized(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "isPoolInitialized", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPoolInitialized is a free data retrieval call binding the contract method 0x532cec7c.
//
// Solidity: function isPoolInitialized(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) IsPoolInitialized(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsPoolInitialized(&_BalancerV3Vault.CallOpts, pool)
}

// IsPoolInitialized is a free data retrieval call binding the contract method 0x532cec7c.
//
// Solidity: function isPoolInitialized(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) IsPoolInitialized(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsPoolInitialized(&_BalancerV3Vault.CallOpts, pool)
}

// IsPoolPaused is a free data retrieval call binding the contract method 0x6c9bc732.
//
// Solidity: function isPoolPaused(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) IsPoolPaused(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "isPoolPaused", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPoolPaused is a free data retrieval call binding the contract method 0x6c9bc732.
//
// Solidity: function isPoolPaused(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) IsPoolPaused(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsPoolPaused(&_BalancerV3Vault.CallOpts, pool)
}

// IsPoolPaused is a free data retrieval call binding the contract method 0x6c9bc732.
//
// Solidity: function isPoolPaused(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) IsPoolPaused(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsPoolPaused(&_BalancerV3Vault.CallOpts, pool)
}

// IsPoolRegistered is a free data retrieval call binding the contract method 0xc673bdaf.
//
// Solidity: function isPoolRegistered(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) IsPoolRegistered(opts *bind.CallOpts, pool common.Address) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "isPoolRegistered", pool)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPoolRegistered is a free data retrieval call binding the contract method 0xc673bdaf.
//
// Solidity: function isPoolRegistered(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) IsPoolRegistered(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsPoolRegistered(&_BalancerV3Vault.CallOpts, pool)
}

// IsPoolRegistered is a free data retrieval call binding the contract method 0xc673bdaf.
//
// Solidity: function isPoolRegistered(address pool) view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) IsPoolRegistered(pool common.Address) (bool, error) {
	return _BalancerV3Vault.Contract.IsPoolRegistered(&_BalancerV3Vault.CallOpts, pool)
}

// IsQueryDisabled is a free data retrieval call binding the contract method 0xb4aef0ab.
//
// Solidity: function isQueryDisabled() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) IsQueryDisabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "isQueryDisabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsQueryDisabled is a free data retrieval call binding the contract method 0xb4aef0ab.
//
// Solidity: function isQueryDisabled() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) IsQueryDisabled() (bool, error) {
	return _BalancerV3Vault.Contract.IsQueryDisabled(&_BalancerV3Vault.CallOpts)
}

// IsQueryDisabled is a free data retrieval call binding the contract method 0xb4aef0ab.
//
// Solidity: function isQueryDisabled() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) IsQueryDisabled() (bool, error) {
	return _BalancerV3Vault.Contract.IsQueryDisabled(&_BalancerV3Vault.CallOpts)
}

// IsQueryDisabledPermanently is a free data retrieval call binding the contract method 0x13ef8a5d.
//
// Solidity: function isQueryDisabledPermanently() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) IsQueryDisabledPermanently(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "isQueryDisabledPermanently")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsQueryDisabledPermanently is a free data retrieval call binding the contract method 0x13ef8a5d.
//
// Solidity: function isQueryDisabledPermanently() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) IsQueryDisabledPermanently() (bool, error) {
	return _BalancerV3Vault.Contract.IsQueryDisabledPermanently(&_BalancerV3Vault.CallOpts)
}

// IsQueryDisabledPermanently is a free data retrieval call binding the contract method 0x13ef8a5d.
//
// Solidity: function isQueryDisabledPermanently() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) IsQueryDisabledPermanently() (bool, error) {
	return _BalancerV3Vault.Contract.IsQueryDisabledPermanently(&_BalancerV3Vault.CallOpts)
}

// IsUnlocked is a free data retrieval call binding the contract method 0x8380edb7.
//
// Solidity: function isUnlocked() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) IsUnlocked(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "isUnlocked")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsUnlocked is a free data retrieval call binding the contract method 0x8380edb7.
//
// Solidity: function isUnlocked() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) IsUnlocked() (bool, error) {
	return _BalancerV3Vault.Contract.IsUnlocked(&_BalancerV3Vault.CallOpts)
}

// IsUnlocked is a free data retrieval call binding the contract method 0x8380edb7.
//
// Solidity: function isUnlocked() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) IsUnlocked() (bool, error) {
	return _BalancerV3Vault.Contract.IsUnlocked(&_BalancerV3Vault.CallOpts)
}

// ReentrancyGuardEntered is a free data retrieval call binding the contract method 0xd2c725e0.
//
// Solidity: function reentrancyGuardEntered() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCaller) ReentrancyGuardEntered(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "reentrancyGuardEntered")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ReentrancyGuardEntered is a free data retrieval call binding the contract method 0xd2c725e0.
//
// Solidity: function reentrancyGuardEntered() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) ReentrancyGuardEntered() (bool, error) {
	return _BalancerV3Vault.Contract.ReentrancyGuardEntered(&_BalancerV3Vault.CallOpts)
}

// ReentrancyGuardEntered is a free data retrieval call binding the contract method 0xd2c725e0.
//
// Solidity: function reentrancyGuardEntered() view returns(bool)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) ReentrancyGuardEntered() (bool, error) {
	return _BalancerV3Vault.Contract.ReentrancyGuardEntered(&_BalancerV3Vault.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0xe4dc2aa4.
//
// Solidity: function totalSupply(address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCaller) TotalSupply(opts *bind.CallOpts, token common.Address) (*big.Int, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "totalSupply", token)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0xe4dc2aa4.
//
// Solidity: function totalSupply(address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultSession) TotalSupply(token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.TotalSupply(&_BalancerV3Vault.CallOpts, token)
}

// TotalSupply is a free data retrieval call binding the contract method 0xe4dc2aa4.
//
// Solidity: function totalSupply(address token) view returns(uint256)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) TotalSupply(token common.Address) (*big.Int, error) {
	return _BalancerV3Vault.Contract.TotalSupply(&_BalancerV3Vault.CallOpts, token)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultCaller) Vault(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _BalancerV3Vault.contract.Call(opts, &out, "vault")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultSession) Vault() (common.Address, error) {
	return _BalancerV3Vault.Contract.Vault(&_BalancerV3Vault.CallOpts)
}

// Vault is a free data retrieval call binding the contract method 0xfbfa77cf.
//
// Solidity: function vault() view returns(address)
func (_BalancerV3Vault *BalancerV3VaultCallerSession) Vault() (common.Address, error) {
	return _BalancerV3Vault.Contract.Vault(&_BalancerV3Vault.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0xe1f21c67.
//
// Solidity: function approve(address owner, address spender, uint256 amount) returns(bool)
func (_BalancerV3Vault *BalancerV3VaultTransactor) Approve(opts *bind.TransactOpts, owner common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.Transact(opts, "approve", owner, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0xe1f21c67.
//
// Solidity: function approve(address owner, address spender, uint256 amount) returns(bool)
func (_BalancerV3Vault *BalancerV3VaultSession) Approve(owner common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Approve(&_BalancerV3Vault.TransactOpts, owner, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0xe1f21c67.
//
// Solidity: function approve(address owner, address spender, uint256 amount) returns(bool)
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) Approve(owner common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Approve(&_BalancerV3Vault.TransactOpts, owner, spender, amount)
}

// EmitAuxiliaryEvent is a paid mutator transaction binding the contract method 0xc8088247.
//
// Solidity: function emitAuxiliaryEvent(bytes32 eventKey, bytes eventData) returns()
func (_BalancerV3Vault *BalancerV3VaultTransactor) EmitAuxiliaryEvent(opts *bind.TransactOpts, eventKey [32]byte, eventData []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.Transact(opts, "emitAuxiliaryEvent", eventKey, eventData)
}

// EmitAuxiliaryEvent is a paid mutator transaction binding the contract method 0xc8088247.
//
// Solidity: function emitAuxiliaryEvent(bytes32 eventKey, bytes eventData) returns()
func (_BalancerV3Vault *BalancerV3VaultSession) EmitAuxiliaryEvent(eventKey [32]byte, eventData []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.EmitAuxiliaryEvent(&_BalancerV3Vault.TransactOpts, eventKey, eventData)
}

// EmitAuxiliaryEvent is a paid mutator transaction binding the contract method 0xc8088247.
//
// Solidity: function emitAuxiliaryEvent(bytes32 eventKey, bytes eventData) returns()
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) EmitAuxiliaryEvent(eventKey [32]byte, eventData []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.EmitAuxiliaryEvent(&_BalancerV3Vault.TransactOpts, eventKey, eventData)
}

// Initialize is a paid mutator transaction binding the contract method 0xba8a2be0.
//
// Solidity: function initialize(address pool, address to, address[] tokens, uint256[] exactAmountsIn, uint256 minBptAmountOut, bytes userData) returns(uint256 bptAmountOut)
func (_BalancerV3Vault *BalancerV3VaultTransactor) Initialize(opts *bind.TransactOpts, pool common.Address, to common.Address, tokens []common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.Transact(opts, "initialize", pool, to, tokens, exactAmountsIn, minBptAmountOut, userData)
}

// Initialize is a paid mutator transaction binding the contract method 0xba8a2be0.
//
// Solidity: function initialize(address pool, address to, address[] tokens, uint256[] exactAmountsIn, uint256 minBptAmountOut, bytes userData) returns(uint256 bptAmountOut)
func (_BalancerV3Vault *BalancerV3VaultSession) Initialize(pool common.Address, to common.Address, tokens []common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Initialize(&_BalancerV3Vault.TransactOpts, pool, to, tokens, exactAmountsIn, minBptAmountOut, userData)
}

// Initialize is a paid mutator transaction binding the contract method 0xba8a2be0.
//
// Solidity: function initialize(address pool, address to, address[] tokens, uint256[] exactAmountsIn, uint256 minBptAmountOut, bytes userData) returns(uint256 bptAmountOut)
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) Initialize(pool common.Address, to common.Address, tokens []common.Address, exactAmountsIn []*big.Int, minBptAmountOut *big.Int, userData []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Initialize(&_BalancerV3Vault.TransactOpts, pool, to, tokens, exactAmountsIn, minBptAmountOut, userData)
}

// Quote is a paid mutator transaction binding the contract method 0xedfa3568.
//
// Solidity: function quote(bytes data) returns(bytes result)
func (_BalancerV3Vault *BalancerV3VaultTransactor) Quote(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.Transact(opts, "quote", data)
}

// Quote is a paid mutator transaction binding the contract method 0xedfa3568.
//
// Solidity: function quote(bytes data) returns(bytes result)
func (_BalancerV3Vault *BalancerV3VaultSession) Quote(data []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Quote(&_BalancerV3Vault.TransactOpts, data)
}

// Quote is a paid mutator transaction binding the contract method 0xedfa3568.
//
// Solidity: function quote(bytes data) returns(bytes result)
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) Quote(data []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Quote(&_BalancerV3Vault.TransactOpts, data)
}

// QuoteAndRevert is a paid mutator transaction binding the contract method 0x757d64b3.
//
// Solidity: function quoteAndRevert(bytes data) returns()
func (_BalancerV3Vault *BalancerV3VaultTransactor) QuoteAndRevert(opts *bind.TransactOpts, data []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.Transact(opts, "quoteAndRevert", data)
}

// QuoteAndRevert is a paid mutator transaction binding the contract method 0x757d64b3.
//
// Solidity: function quoteAndRevert(bytes data) returns()
func (_BalancerV3Vault *BalancerV3VaultSession) QuoteAndRevert(data []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.QuoteAndRevert(&_BalancerV3Vault.TransactOpts, data)
}

// QuoteAndRevert is a paid mutator transaction binding the contract method 0x757d64b3.
//
// Solidity: function quoteAndRevert(bytes data) returns()
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) QuoteAndRevert(data []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.QuoteAndRevert(&_BalancerV3Vault.TransactOpts, data)
}

// RegisterPool is a paid mutator transaction binding the contract method 0xeeec802f.
//
// Solidity: function registerPool(address pool, (address,uint8,address,bool)[] tokenConfig, uint256 swapFeePercentage, uint32 pauseWindowEndTime, bool protocolFeeExempt, (address,address,address) roleAccounts, address poolHooksContract, (bool,bool,bool,bool) liquidityManagement) returns()
func (_BalancerV3Vault *BalancerV3VaultTransactor) RegisterPool(opts *bind.TransactOpts, pool common.Address, tokenConfig []TokenConfig, swapFeePercentage *big.Int, pauseWindowEndTime uint32, protocolFeeExempt bool, roleAccounts PoolRoleAccounts, poolHooksContract common.Address, liquidityManagement LiquidityManagement) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.Transact(opts, "registerPool", pool, tokenConfig, swapFeePercentage, pauseWindowEndTime, protocolFeeExempt, roleAccounts, poolHooksContract, liquidityManagement)
}

// RegisterPool is a paid mutator transaction binding the contract method 0xeeec802f.
//
// Solidity: function registerPool(address pool, (address,uint8,address,bool)[] tokenConfig, uint256 swapFeePercentage, uint32 pauseWindowEndTime, bool protocolFeeExempt, (address,address,address) roleAccounts, address poolHooksContract, (bool,bool,bool,bool) liquidityManagement) returns()
func (_BalancerV3Vault *BalancerV3VaultSession) RegisterPool(pool common.Address, tokenConfig []TokenConfig, swapFeePercentage *big.Int, pauseWindowEndTime uint32, protocolFeeExempt bool, roleAccounts PoolRoleAccounts, poolHooksContract common.Address, liquidityManagement LiquidityManagement) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.RegisterPool(&_BalancerV3Vault.TransactOpts, pool, tokenConfig, swapFeePercentage, pauseWindowEndTime, protocolFeeExempt, roleAccounts, poolHooksContract, liquidityManagement)
}

// RegisterPool is a paid mutator transaction binding the contract method 0xeeec802f.
//
// Solidity: function registerPool(address pool, (address,uint8,address,bool)[] tokenConfig, uint256 swapFeePercentage, uint32 pauseWindowEndTime, bool protocolFeeExempt, (address,address,address) roleAccounts, address poolHooksContract, (bool,bool,bool,bool) liquidityManagement) returns()
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) RegisterPool(pool common.Address, tokenConfig []TokenConfig, swapFeePercentage *big.Int, pauseWindowEndTime uint32, protocolFeeExempt bool, roleAccounts PoolRoleAccounts, poolHooksContract common.Address, liquidityManagement LiquidityManagement) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.RegisterPool(&_BalancerV3Vault.TransactOpts, pool, tokenConfig, swapFeePercentage, pauseWindowEndTime, protocolFeeExempt, roleAccounts, poolHooksContract, liquidityManagement)
}

// RemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0xa07d6040.
//
// Solidity: function removeLiquidityRecovery(address pool, address from, uint256 exactBptAmountIn, uint256[] minAmountsOut) returns(uint256[] amountsOutRaw)
func (_BalancerV3Vault *BalancerV3VaultTransactor) RemoveLiquidityRecovery(opts *bind.TransactOpts, pool common.Address, from common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.Transact(opts, "removeLiquidityRecovery", pool, from, exactBptAmountIn, minAmountsOut)
}

// RemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0xa07d6040.
//
// Solidity: function removeLiquidityRecovery(address pool, address from, uint256 exactBptAmountIn, uint256[] minAmountsOut) returns(uint256[] amountsOutRaw)
func (_BalancerV3Vault *BalancerV3VaultSession) RemoveLiquidityRecovery(pool common.Address, from common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.RemoveLiquidityRecovery(&_BalancerV3Vault.TransactOpts, pool, from, exactBptAmountIn, minAmountsOut)
}

// RemoveLiquidityRecovery is a paid mutator transaction binding the contract method 0xa07d6040.
//
// Solidity: function removeLiquidityRecovery(address pool, address from, uint256 exactBptAmountIn, uint256[] minAmountsOut) returns(uint256[] amountsOutRaw)
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) RemoveLiquidityRecovery(pool common.Address, from common.Address, exactBptAmountIn *big.Int, minAmountsOut []*big.Int) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.RemoveLiquidityRecovery(&_BalancerV3Vault.TransactOpts, pool, from, exactBptAmountIn, minAmountsOut)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_BalancerV3Vault *BalancerV3VaultTransactor) Fallback(opts *bind.TransactOpts, calldata []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.RawTransact(opts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_BalancerV3Vault *BalancerV3VaultSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Fallback(&_BalancerV3Vault.TransactOpts, calldata)
}

// Fallback is a paid mutator transaction binding the contract fallback function.
//
// Solidity: fallback() payable returns()
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) Fallback(calldata []byte) (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Fallback(&_BalancerV3Vault.TransactOpts, calldata)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3Vault *BalancerV3VaultTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _BalancerV3Vault.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3Vault *BalancerV3VaultSession) Receive() (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Receive(&_BalancerV3Vault.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_BalancerV3Vault *BalancerV3VaultTransactorSession) Receive() (*types.Transaction, error) {
	return _BalancerV3Vault.Contract.Receive(&_BalancerV3Vault.TransactOpts)
}

// BalancerV3VaultAggregateSwapFeePercentageChangedIterator is returned from FilterAggregateSwapFeePercentageChanged and is used to iterate over the raw logs and unpacked data for AggregateSwapFeePercentageChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultAggregateSwapFeePercentageChangedIterator struct {
	Event *BalancerV3VaultAggregateSwapFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultAggregateSwapFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultAggregateSwapFeePercentageChanged)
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
		it.Event = new(BalancerV3VaultAggregateSwapFeePercentageChanged)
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
func (it *BalancerV3VaultAggregateSwapFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultAggregateSwapFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultAggregateSwapFeePercentageChanged represents a AggregateSwapFeePercentageChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultAggregateSwapFeePercentageChanged struct {
	Pool                       common.Address
	AggregateSwapFeePercentage *big.Int
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAggregateSwapFeePercentageChanged is a free log retrieval operation binding the contract event 0xe4d371097beea42453a37406e2aef4c04f3c548f84ac50e72578662c0dcd7354.
//
// Solidity: event AggregateSwapFeePercentageChanged(address indexed pool, uint256 aggregateSwapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterAggregateSwapFeePercentageChanged(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3VaultAggregateSwapFeePercentageChangedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "AggregateSwapFeePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultAggregateSwapFeePercentageChangedIterator{contract: _BalancerV3Vault.contract, event: "AggregateSwapFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchAggregateSwapFeePercentageChanged is a free log subscription operation binding the contract event 0xe4d371097beea42453a37406e2aef4c04f3c548f84ac50e72578662c0dcd7354.
//
// Solidity: event AggregateSwapFeePercentageChanged(address indexed pool, uint256 aggregateSwapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchAggregateSwapFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultAggregateSwapFeePercentageChanged, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "AggregateSwapFeePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultAggregateSwapFeePercentageChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "AggregateSwapFeePercentageChanged", log); err != nil {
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

// ParseAggregateSwapFeePercentageChanged is a log parse operation binding the contract event 0xe4d371097beea42453a37406e2aef4c04f3c548f84ac50e72578662c0dcd7354.
//
// Solidity: event AggregateSwapFeePercentageChanged(address indexed pool, uint256 aggregateSwapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseAggregateSwapFeePercentageChanged(log types.Log) (*BalancerV3VaultAggregateSwapFeePercentageChanged, error) {
	event := new(BalancerV3VaultAggregateSwapFeePercentageChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "AggregateSwapFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultAggregateYieldFeePercentageChangedIterator is returned from FilterAggregateYieldFeePercentageChanged and is used to iterate over the raw logs and unpacked data for AggregateYieldFeePercentageChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultAggregateYieldFeePercentageChangedIterator struct {
	Event *BalancerV3VaultAggregateYieldFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultAggregateYieldFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultAggregateYieldFeePercentageChanged)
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
		it.Event = new(BalancerV3VaultAggregateYieldFeePercentageChanged)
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
func (it *BalancerV3VaultAggregateYieldFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultAggregateYieldFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultAggregateYieldFeePercentageChanged represents a AggregateYieldFeePercentageChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultAggregateYieldFeePercentageChanged struct {
	Pool                        common.Address
	AggregateYieldFeePercentage *big.Int
	Raw                         types.Log // Blockchain specific contextual infos
}

// FilterAggregateYieldFeePercentageChanged is a free log retrieval operation binding the contract event 0x606eb97d83164bd6b200d638cd49c14c65d94d4f2c674cfd85e24e0e202c3ca5.
//
// Solidity: event AggregateYieldFeePercentageChanged(address indexed pool, uint256 aggregateYieldFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterAggregateYieldFeePercentageChanged(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3VaultAggregateYieldFeePercentageChangedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "AggregateYieldFeePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultAggregateYieldFeePercentageChangedIterator{contract: _BalancerV3Vault.contract, event: "AggregateYieldFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchAggregateYieldFeePercentageChanged is a free log subscription operation binding the contract event 0x606eb97d83164bd6b200d638cd49c14c65d94d4f2c674cfd85e24e0e202c3ca5.
//
// Solidity: event AggregateYieldFeePercentageChanged(address indexed pool, uint256 aggregateYieldFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchAggregateYieldFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultAggregateYieldFeePercentageChanged, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "AggregateYieldFeePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultAggregateYieldFeePercentageChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "AggregateYieldFeePercentageChanged", log); err != nil {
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

// ParseAggregateYieldFeePercentageChanged is a log parse operation binding the contract event 0x606eb97d83164bd6b200d638cd49c14c65d94d4f2c674cfd85e24e0e202c3ca5.
//
// Solidity: event AggregateYieldFeePercentageChanged(address indexed pool, uint256 aggregateYieldFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseAggregateYieldFeePercentageChanged(log types.Log) (*BalancerV3VaultAggregateYieldFeePercentageChanged, error) {
	event := new(BalancerV3VaultAggregateYieldFeePercentageChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "AggregateYieldFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the BalancerV3Vault contract.
type BalancerV3VaultApprovalIterator struct {
	Event *BalancerV3VaultApproval // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultApproval)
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
		it.Event = new(BalancerV3VaultApproval)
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
func (it *BalancerV3VaultApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultApproval represents a Approval event raised by the BalancerV3Vault contract.
type BalancerV3VaultApproval struct {
	Pool    common.Address
	Owner   common.Address
	Spender common.Address
	Value   *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0xa0175360a15bca328baf7ea85c7b784d58b222a50d0ce760b10dba336d226a61.
//
// Solidity: event Approval(address indexed pool, address indexed owner, address indexed spender, uint256 value)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterApproval(opts *bind.FilterOpts, pool []common.Address, owner []common.Address, spender []common.Address) (*BalancerV3VaultApprovalIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "Approval", poolRule, ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultApprovalIterator{contract: _BalancerV3Vault.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0xa0175360a15bca328baf7ea85c7b784d58b222a50d0ce760b10dba336d226a61.
//
// Solidity: event Approval(address indexed pool, address indexed owner, address indexed spender, uint256 value)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultApproval, pool []common.Address, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "Approval", poolRule, ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultApproval)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "Approval", log); err != nil {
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

// ParseApproval is a log parse operation binding the contract event 0xa0175360a15bca328baf7ea85c7b784d58b222a50d0ce760b10dba336d226a61.
//
// Solidity: event Approval(address indexed pool, address indexed owner, address indexed spender, uint256 value)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseApproval(log types.Log) (*BalancerV3VaultApproval, error) {
	event := new(BalancerV3VaultApproval)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultAuthorizerChangedIterator is returned from FilterAuthorizerChanged and is used to iterate over the raw logs and unpacked data for AuthorizerChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultAuthorizerChangedIterator struct {
	Event *BalancerV3VaultAuthorizerChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultAuthorizerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultAuthorizerChanged)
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
		it.Event = new(BalancerV3VaultAuthorizerChanged)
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
func (it *BalancerV3VaultAuthorizerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultAuthorizerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultAuthorizerChanged represents a AuthorizerChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultAuthorizerChanged struct {
	NewAuthorizer common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAuthorizerChanged is a free log retrieval operation binding the contract event 0x94b979b6831a51293e2641426f97747feed46f17779fed9cd18d1ecefcfe92ef.
//
// Solidity: event AuthorizerChanged(address indexed newAuthorizer)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterAuthorizerChanged(opts *bind.FilterOpts, newAuthorizer []common.Address) (*BalancerV3VaultAuthorizerChangedIterator, error) {

	var newAuthorizerRule []interface{}
	for _, newAuthorizerItem := range newAuthorizer {
		newAuthorizerRule = append(newAuthorizerRule, newAuthorizerItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "AuthorizerChanged", newAuthorizerRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultAuthorizerChangedIterator{contract: _BalancerV3Vault.contract, event: "AuthorizerChanged", logs: logs, sub: sub}, nil
}

// WatchAuthorizerChanged is a free log subscription operation binding the contract event 0x94b979b6831a51293e2641426f97747feed46f17779fed9cd18d1ecefcfe92ef.
//
// Solidity: event AuthorizerChanged(address indexed newAuthorizer)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchAuthorizerChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultAuthorizerChanged, newAuthorizer []common.Address) (event.Subscription, error) {

	var newAuthorizerRule []interface{}
	for _, newAuthorizerItem := range newAuthorizer {
		newAuthorizerRule = append(newAuthorizerRule, newAuthorizerItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "AuthorizerChanged", newAuthorizerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultAuthorizerChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "AuthorizerChanged", log); err != nil {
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

// ParseAuthorizerChanged is a log parse operation binding the contract event 0x94b979b6831a51293e2641426f97747feed46f17779fed9cd18d1ecefcfe92ef.
//
// Solidity: event AuthorizerChanged(address indexed newAuthorizer)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseAuthorizerChanged(log types.Log) (*BalancerV3VaultAuthorizerChanged, error) {
	event := new(BalancerV3VaultAuthorizerChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "AuthorizerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultBufferSharesBurnedIterator is returned from FilterBufferSharesBurned and is used to iterate over the raw logs and unpacked data for BufferSharesBurned events raised by the BalancerV3Vault contract.
type BalancerV3VaultBufferSharesBurnedIterator struct {
	Event *BalancerV3VaultBufferSharesBurned // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultBufferSharesBurnedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultBufferSharesBurned)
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
		it.Event = new(BalancerV3VaultBufferSharesBurned)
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
func (it *BalancerV3VaultBufferSharesBurnedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultBufferSharesBurnedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultBufferSharesBurned represents a BufferSharesBurned event raised by the BalancerV3Vault contract.
type BalancerV3VaultBufferSharesBurned struct {
	WrappedToken common.Address
	From         common.Address
	BurnedShares *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterBufferSharesBurned is a free log retrieval operation binding the contract event 0x4e09f7f7fc37ce2897800e2c2a9099565edb0a133d19d84a6871b3530af8846b.
//
// Solidity: event BufferSharesBurned(address indexed wrappedToken, address indexed from, uint256 burnedShares)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterBufferSharesBurned(opts *bind.FilterOpts, wrappedToken []common.Address, from []common.Address) (*BalancerV3VaultBufferSharesBurnedIterator, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "BufferSharesBurned", wrappedTokenRule, fromRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultBufferSharesBurnedIterator{contract: _BalancerV3Vault.contract, event: "BufferSharesBurned", logs: logs, sub: sub}, nil
}

// WatchBufferSharesBurned is a free log subscription operation binding the contract event 0x4e09f7f7fc37ce2897800e2c2a9099565edb0a133d19d84a6871b3530af8846b.
//
// Solidity: event BufferSharesBurned(address indexed wrappedToken, address indexed from, uint256 burnedShares)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchBufferSharesBurned(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultBufferSharesBurned, wrappedToken []common.Address, from []common.Address) (event.Subscription, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "BufferSharesBurned", wrappedTokenRule, fromRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultBufferSharesBurned)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "BufferSharesBurned", log); err != nil {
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

// ParseBufferSharesBurned is a log parse operation binding the contract event 0x4e09f7f7fc37ce2897800e2c2a9099565edb0a133d19d84a6871b3530af8846b.
//
// Solidity: event BufferSharesBurned(address indexed wrappedToken, address indexed from, uint256 burnedShares)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseBufferSharesBurned(log types.Log) (*BalancerV3VaultBufferSharesBurned, error) {
	event := new(BalancerV3VaultBufferSharesBurned)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "BufferSharesBurned", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultBufferSharesMintedIterator is returned from FilterBufferSharesMinted and is used to iterate over the raw logs and unpacked data for BufferSharesMinted events raised by the BalancerV3Vault contract.
type BalancerV3VaultBufferSharesMintedIterator struct {
	Event *BalancerV3VaultBufferSharesMinted // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultBufferSharesMintedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultBufferSharesMinted)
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
		it.Event = new(BalancerV3VaultBufferSharesMinted)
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
func (it *BalancerV3VaultBufferSharesMintedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultBufferSharesMintedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultBufferSharesMinted represents a BufferSharesMinted event raised by the BalancerV3Vault contract.
type BalancerV3VaultBufferSharesMinted struct {
	WrappedToken common.Address
	To           common.Address
	IssuedShares *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterBufferSharesMinted is a free log retrieval operation binding the contract event 0xd66f031d33381c6408f0b32c884461e5de3df8808399b6f3a3d86b1368f8ec34.
//
// Solidity: event BufferSharesMinted(address indexed wrappedToken, address indexed to, uint256 issuedShares)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterBufferSharesMinted(opts *bind.FilterOpts, wrappedToken []common.Address, to []common.Address) (*BalancerV3VaultBufferSharesMintedIterator, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "BufferSharesMinted", wrappedTokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultBufferSharesMintedIterator{contract: _BalancerV3Vault.contract, event: "BufferSharesMinted", logs: logs, sub: sub}, nil
}

// WatchBufferSharesMinted is a free log subscription operation binding the contract event 0xd66f031d33381c6408f0b32c884461e5de3df8808399b6f3a3d86b1368f8ec34.
//
// Solidity: event BufferSharesMinted(address indexed wrappedToken, address indexed to, uint256 issuedShares)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchBufferSharesMinted(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultBufferSharesMinted, wrappedToken []common.Address, to []common.Address) (event.Subscription, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "BufferSharesMinted", wrappedTokenRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultBufferSharesMinted)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "BufferSharesMinted", log); err != nil {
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

// ParseBufferSharesMinted is a log parse operation binding the contract event 0xd66f031d33381c6408f0b32c884461e5de3df8808399b6f3a3d86b1368f8ec34.
//
// Solidity: event BufferSharesMinted(address indexed wrappedToken, address indexed to, uint256 issuedShares)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseBufferSharesMinted(log types.Log) (*BalancerV3VaultBufferSharesMinted, error) {
	event := new(BalancerV3VaultBufferSharesMinted)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "BufferSharesMinted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultLiquidityAddedIterator is returned from FilterLiquidityAdded and is used to iterate over the raw logs and unpacked data for LiquidityAdded events raised by the BalancerV3Vault contract.
type BalancerV3VaultLiquidityAddedIterator struct {
	Event *BalancerV3VaultLiquidityAdded // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultLiquidityAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultLiquidityAdded)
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
		it.Event = new(BalancerV3VaultLiquidityAdded)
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
func (it *BalancerV3VaultLiquidityAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultLiquidityAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultLiquidityAdded represents a LiquidityAdded event raised by the BalancerV3Vault contract.
type BalancerV3VaultLiquidityAdded struct {
	Pool              common.Address
	LiquidityProvider common.Address
	Kind              uint8
	TotalSupply       *big.Int
	AmountsAddedRaw   []*big.Int
	SwapFeeAmountsRaw []*big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterLiquidityAdded is a free log retrieval operation binding the contract event 0xa26a52d8d53702bba7f137907b8e1f99ff87f6d450144270ca25e72481cca871.
//
// Solidity: event LiquidityAdded(address indexed pool, address indexed liquidityProvider, uint8 indexed kind, uint256 totalSupply, uint256[] amountsAddedRaw, uint256[] swapFeeAmountsRaw)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterLiquidityAdded(opts *bind.FilterOpts, pool []common.Address, liquidityProvider []common.Address, kind []uint8) (*BalancerV3VaultLiquidityAddedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var liquidityProviderRule []interface{}
	for _, liquidityProviderItem := range liquidityProvider {
		liquidityProviderRule = append(liquidityProviderRule, liquidityProviderItem)
	}
	var kindRule []interface{}
	for _, kindItem := range kind {
		kindRule = append(kindRule, kindItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "LiquidityAdded", poolRule, liquidityProviderRule, kindRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultLiquidityAddedIterator{contract: _BalancerV3Vault.contract, event: "LiquidityAdded", logs: logs, sub: sub}, nil
}

// WatchLiquidityAdded is a free log subscription operation binding the contract event 0xa26a52d8d53702bba7f137907b8e1f99ff87f6d450144270ca25e72481cca871.
//
// Solidity: event LiquidityAdded(address indexed pool, address indexed liquidityProvider, uint8 indexed kind, uint256 totalSupply, uint256[] amountsAddedRaw, uint256[] swapFeeAmountsRaw)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchLiquidityAdded(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultLiquidityAdded, pool []common.Address, liquidityProvider []common.Address, kind []uint8) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var liquidityProviderRule []interface{}
	for _, liquidityProviderItem := range liquidityProvider {
		liquidityProviderRule = append(liquidityProviderRule, liquidityProviderItem)
	}
	var kindRule []interface{}
	for _, kindItem := range kind {
		kindRule = append(kindRule, kindItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "LiquidityAdded", poolRule, liquidityProviderRule, kindRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultLiquidityAdded)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "LiquidityAdded", log); err != nil {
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

// ParseLiquidityAdded is a log parse operation binding the contract event 0xa26a52d8d53702bba7f137907b8e1f99ff87f6d450144270ca25e72481cca871.
//
// Solidity: event LiquidityAdded(address indexed pool, address indexed liquidityProvider, uint8 indexed kind, uint256 totalSupply, uint256[] amountsAddedRaw, uint256[] swapFeeAmountsRaw)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseLiquidityAdded(log types.Log) (*BalancerV3VaultLiquidityAdded, error) {
	event := new(BalancerV3VaultLiquidityAdded)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "LiquidityAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultLiquidityAddedToBufferIterator is returned from FilterLiquidityAddedToBuffer and is used to iterate over the raw logs and unpacked data for LiquidityAddedToBuffer events raised by the BalancerV3Vault contract.
type BalancerV3VaultLiquidityAddedToBufferIterator struct {
	Event *BalancerV3VaultLiquidityAddedToBuffer // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultLiquidityAddedToBufferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultLiquidityAddedToBuffer)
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
		it.Event = new(BalancerV3VaultLiquidityAddedToBuffer)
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
func (it *BalancerV3VaultLiquidityAddedToBufferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultLiquidityAddedToBufferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultLiquidityAddedToBuffer represents a LiquidityAddedToBuffer event raised by the BalancerV3Vault contract.
type BalancerV3VaultLiquidityAddedToBuffer struct {
	WrappedToken     common.Address
	AmountUnderlying *big.Int
	AmountWrapped    *big.Int
	BufferBalances   [32]byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterLiquidityAddedToBuffer is a free log retrieval operation binding the contract event 0x75c4dc5f23640eeba7d404d9165f515fc3d9e23a5c8b6e2d09b4b9da56ff00a9.
//
// Solidity: event LiquidityAddedToBuffer(address indexed wrappedToken, uint256 amountUnderlying, uint256 amountWrapped, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterLiquidityAddedToBuffer(opts *bind.FilterOpts, wrappedToken []common.Address) (*BalancerV3VaultLiquidityAddedToBufferIterator, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "LiquidityAddedToBuffer", wrappedTokenRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultLiquidityAddedToBufferIterator{contract: _BalancerV3Vault.contract, event: "LiquidityAddedToBuffer", logs: logs, sub: sub}, nil
}

// WatchLiquidityAddedToBuffer is a free log subscription operation binding the contract event 0x75c4dc5f23640eeba7d404d9165f515fc3d9e23a5c8b6e2d09b4b9da56ff00a9.
//
// Solidity: event LiquidityAddedToBuffer(address indexed wrappedToken, uint256 amountUnderlying, uint256 amountWrapped, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchLiquidityAddedToBuffer(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultLiquidityAddedToBuffer, wrappedToken []common.Address) (event.Subscription, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "LiquidityAddedToBuffer", wrappedTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultLiquidityAddedToBuffer)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "LiquidityAddedToBuffer", log); err != nil {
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

// ParseLiquidityAddedToBuffer is a log parse operation binding the contract event 0x75c4dc5f23640eeba7d404d9165f515fc3d9e23a5c8b6e2d09b4b9da56ff00a9.
//
// Solidity: event LiquidityAddedToBuffer(address indexed wrappedToken, uint256 amountUnderlying, uint256 amountWrapped, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseLiquidityAddedToBuffer(log types.Log) (*BalancerV3VaultLiquidityAddedToBuffer, error) {
	event := new(BalancerV3VaultLiquidityAddedToBuffer)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "LiquidityAddedToBuffer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultLiquidityRemovedIterator is returned from FilterLiquidityRemoved and is used to iterate over the raw logs and unpacked data for LiquidityRemoved events raised by the BalancerV3Vault contract.
type BalancerV3VaultLiquidityRemovedIterator struct {
	Event *BalancerV3VaultLiquidityRemoved // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultLiquidityRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultLiquidityRemoved)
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
		it.Event = new(BalancerV3VaultLiquidityRemoved)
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
func (it *BalancerV3VaultLiquidityRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultLiquidityRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultLiquidityRemoved represents a LiquidityRemoved event raised by the BalancerV3Vault contract.
type BalancerV3VaultLiquidityRemoved struct {
	Pool              common.Address
	LiquidityProvider common.Address
	Kind              uint8
	TotalSupply       *big.Int
	AmountsRemovedRaw []*big.Int
	SwapFeeAmountsRaw []*big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterLiquidityRemoved is a free log retrieval operation binding the contract event 0xfbe5b0d79fb94f1e81c0a92bf86ae9d3a19e9d1bf6202c0d3e75120f65d5d8a5.
//
// Solidity: event LiquidityRemoved(address indexed pool, address indexed liquidityProvider, uint8 indexed kind, uint256 totalSupply, uint256[] amountsRemovedRaw, uint256[] swapFeeAmountsRaw)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterLiquidityRemoved(opts *bind.FilterOpts, pool []common.Address, liquidityProvider []common.Address, kind []uint8) (*BalancerV3VaultLiquidityRemovedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var liquidityProviderRule []interface{}
	for _, liquidityProviderItem := range liquidityProvider {
		liquidityProviderRule = append(liquidityProviderRule, liquidityProviderItem)
	}
	var kindRule []interface{}
	for _, kindItem := range kind {
		kindRule = append(kindRule, kindItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "LiquidityRemoved", poolRule, liquidityProviderRule, kindRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultLiquidityRemovedIterator{contract: _BalancerV3Vault.contract, event: "LiquidityRemoved", logs: logs, sub: sub}, nil
}

// WatchLiquidityRemoved is a free log subscription operation binding the contract event 0xfbe5b0d79fb94f1e81c0a92bf86ae9d3a19e9d1bf6202c0d3e75120f65d5d8a5.
//
// Solidity: event LiquidityRemoved(address indexed pool, address indexed liquidityProvider, uint8 indexed kind, uint256 totalSupply, uint256[] amountsRemovedRaw, uint256[] swapFeeAmountsRaw)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchLiquidityRemoved(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultLiquidityRemoved, pool []common.Address, liquidityProvider []common.Address, kind []uint8) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var liquidityProviderRule []interface{}
	for _, liquidityProviderItem := range liquidityProvider {
		liquidityProviderRule = append(liquidityProviderRule, liquidityProviderItem)
	}
	var kindRule []interface{}
	for _, kindItem := range kind {
		kindRule = append(kindRule, kindItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "LiquidityRemoved", poolRule, liquidityProviderRule, kindRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultLiquidityRemoved)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "LiquidityRemoved", log); err != nil {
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

// ParseLiquidityRemoved is a log parse operation binding the contract event 0xfbe5b0d79fb94f1e81c0a92bf86ae9d3a19e9d1bf6202c0d3e75120f65d5d8a5.
//
// Solidity: event LiquidityRemoved(address indexed pool, address indexed liquidityProvider, uint8 indexed kind, uint256 totalSupply, uint256[] amountsRemovedRaw, uint256[] swapFeeAmountsRaw)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseLiquidityRemoved(log types.Log) (*BalancerV3VaultLiquidityRemoved, error) {
	event := new(BalancerV3VaultLiquidityRemoved)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "LiquidityRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultLiquidityRemovedFromBufferIterator is returned from FilterLiquidityRemovedFromBuffer and is used to iterate over the raw logs and unpacked data for LiquidityRemovedFromBuffer events raised by the BalancerV3Vault contract.
type BalancerV3VaultLiquidityRemovedFromBufferIterator struct {
	Event *BalancerV3VaultLiquidityRemovedFromBuffer // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultLiquidityRemovedFromBufferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultLiquidityRemovedFromBuffer)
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
		it.Event = new(BalancerV3VaultLiquidityRemovedFromBuffer)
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
func (it *BalancerV3VaultLiquidityRemovedFromBufferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultLiquidityRemovedFromBufferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultLiquidityRemovedFromBuffer represents a LiquidityRemovedFromBuffer event raised by the BalancerV3Vault contract.
type BalancerV3VaultLiquidityRemovedFromBuffer struct {
	WrappedToken     common.Address
	AmountUnderlying *big.Int
	AmountWrapped    *big.Int
	BufferBalances   [32]byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterLiquidityRemovedFromBuffer is a free log retrieval operation binding the contract event 0x44d97b36e99b590b3d2875aad3b167b1d7fb1e063f3f1325a1eeac76caee5113.
//
// Solidity: event LiquidityRemovedFromBuffer(address indexed wrappedToken, uint256 amountUnderlying, uint256 amountWrapped, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterLiquidityRemovedFromBuffer(opts *bind.FilterOpts, wrappedToken []common.Address) (*BalancerV3VaultLiquidityRemovedFromBufferIterator, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "LiquidityRemovedFromBuffer", wrappedTokenRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultLiquidityRemovedFromBufferIterator{contract: _BalancerV3Vault.contract, event: "LiquidityRemovedFromBuffer", logs: logs, sub: sub}, nil
}

// WatchLiquidityRemovedFromBuffer is a free log subscription operation binding the contract event 0x44d97b36e99b590b3d2875aad3b167b1d7fb1e063f3f1325a1eeac76caee5113.
//
// Solidity: event LiquidityRemovedFromBuffer(address indexed wrappedToken, uint256 amountUnderlying, uint256 amountWrapped, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchLiquidityRemovedFromBuffer(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultLiquidityRemovedFromBuffer, wrappedToken []common.Address) (event.Subscription, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "LiquidityRemovedFromBuffer", wrappedTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultLiquidityRemovedFromBuffer)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "LiquidityRemovedFromBuffer", log); err != nil {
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

// ParseLiquidityRemovedFromBuffer is a log parse operation binding the contract event 0x44d97b36e99b590b3d2875aad3b167b1d7fb1e063f3f1325a1eeac76caee5113.
//
// Solidity: event LiquidityRemovedFromBuffer(address indexed wrappedToken, uint256 amountUnderlying, uint256 amountWrapped, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseLiquidityRemovedFromBuffer(log types.Log) (*BalancerV3VaultLiquidityRemovedFromBuffer, error) {
	event := new(BalancerV3VaultLiquidityRemovedFromBuffer)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "LiquidityRemovedFromBuffer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultPoolInitializedIterator is returned from FilterPoolInitialized and is used to iterate over the raw logs and unpacked data for PoolInitialized events raised by the BalancerV3Vault contract.
type BalancerV3VaultPoolInitializedIterator struct {
	Event *BalancerV3VaultPoolInitialized // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultPoolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultPoolInitialized)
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
		it.Event = new(BalancerV3VaultPoolInitialized)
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
func (it *BalancerV3VaultPoolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultPoolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultPoolInitialized represents a PoolInitialized event raised by the BalancerV3Vault contract.
type BalancerV3VaultPoolInitialized struct {
	Pool common.Address
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterPoolInitialized is a free log retrieval operation binding the contract event 0xcad8c9d32507393b6508ca4a888b81979919b477510585bde8488f153072d6f3.
//
// Solidity: event PoolInitialized(address indexed pool)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterPoolInitialized(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3VaultPoolInitializedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "PoolInitialized", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultPoolInitializedIterator{contract: _BalancerV3Vault.contract, event: "PoolInitialized", logs: logs, sub: sub}, nil
}

// WatchPoolInitialized is a free log subscription operation binding the contract event 0xcad8c9d32507393b6508ca4a888b81979919b477510585bde8488f153072d6f3.
//
// Solidity: event PoolInitialized(address indexed pool)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchPoolInitialized(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultPoolInitialized, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "PoolInitialized", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultPoolInitialized)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "PoolInitialized", log); err != nil {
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

// ParsePoolInitialized is a log parse operation binding the contract event 0xcad8c9d32507393b6508ca4a888b81979919b477510585bde8488f153072d6f3.
//
// Solidity: event PoolInitialized(address indexed pool)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParsePoolInitialized(log types.Log) (*BalancerV3VaultPoolInitialized, error) {
	event := new(BalancerV3VaultPoolInitialized)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "PoolInitialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultPoolPausedStateChangedIterator is returned from FilterPoolPausedStateChanged and is used to iterate over the raw logs and unpacked data for PoolPausedStateChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultPoolPausedStateChangedIterator struct {
	Event *BalancerV3VaultPoolPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultPoolPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultPoolPausedStateChanged)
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
		it.Event = new(BalancerV3VaultPoolPausedStateChanged)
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
func (it *BalancerV3VaultPoolPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultPoolPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultPoolPausedStateChanged represents a PoolPausedStateChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultPoolPausedStateChanged struct {
	Pool   common.Address
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPoolPausedStateChanged is a free log retrieval operation binding the contract event 0x57e20448028297190122571be7cb6c1b1ef85730c673f7c72f533c8662419aa7.
//
// Solidity: event PoolPausedStateChanged(address indexed pool, bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterPoolPausedStateChanged(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3VaultPoolPausedStateChangedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "PoolPausedStateChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultPoolPausedStateChangedIterator{contract: _BalancerV3Vault.contract, event: "PoolPausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchPoolPausedStateChanged is a free log subscription operation binding the contract event 0x57e20448028297190122571be7cb6c1b1ef85730c673f7c72f533c8662419aa7.
//
// Solidity: event PoolPausedStateChanged(address indexed pool, bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchPoolPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultPoolPausedStateChanged, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "PoolPausedStateChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultPoolPausedStateChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "PoolPausedStateChanged", log); err != nil {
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

// ParsePoolPausedStateChanged is a log parse operation binding the contract event 0x57e20448028297190122571be7cb6c1b1ef85730c673f7c72f533c8662419aa7.
//
// Solidity: event PoolPausedStateChanged(address indexed pool, bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParsePoolPausedStateChanged(log types.Log) (*BalancerV3VaultPoolPausedStateChanged, error) {
	event := new(BalancerV3VaultPoolPausedStateChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "PoolPausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultPoolRecoveryModeStateChangedIterator is returned from FilterPoolRecoveryModeStateChanged and is used to iterate over the raw logs and unpacked data for PoolRecoveryModeStateChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultPoolRecoveryModeStateChangedIterator struct {
	Event *BalancerV3VaultPoolRecoveryModeStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultPoolRecoveryModeStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultPoolRecoveryModeStateChanged)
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
		it.Event = new(BalancerV3VaultPoolRecoveryModeStateChanged)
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
func (it *BalancerV3VaultPoolRecoveryModeStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultPoolRecoveryModeStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultPoolRecoveryModeStateChanged represents a PoolRecoveryModeStateChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultPoolRecoveryModeStateChanged struct {
	Pool         common.Address
	RecoveryMode bool
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterPoolRecoveryModeStateChanged is a free log retrieval operation binding the contract event 0xc2354cc2f78ea57777e55ddd43a7f22b112ce98868596880edaeb22b4f9c73a9.
//
// Solidity: event PoolRecoveryModeStateChanged(address indexed pool, bool recoveryMode)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterPoolRecoveryModeStateChanged(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3VaultPoolRecoveryModeStateChangedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "PoolRecoveryModeStateChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultPoolRecoveryModeStateChangedIterator{contract: _BalancerV3Vault.contract, event: "PoolRecoveryModeStateChanged", logs: logs, sub: sub}, nil
}

// WatchPoolRecoveryModeStateChanged is a free log subscription operation binding the contract event 0xc2354cc2f78ea57777e55ddd43a7f22b112ce98868596880edaeb22b4f9c73a9.
//
// Solidity: event PoolRecoveryModeStateChanged(address indexed pool, bool recoveryMode)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchPoolRecoveryModeStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultPoolRecoveryModeStateChanged, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "PoolRecoveryModeStateChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultPoolRecoveryModeStateChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "PoolRecoveryModeStateChanged", log); err != nil {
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

// ParsePoolRecoveryModeStateChanged is a log parse operation binding the contract event 0xc2354cc2f78ea57777e55ddd43a7f22b112ce98868596880edaeb22b4f9c73a9.
//
// Solidity: event PoolRecoveryModeStateChanged(address indexed pool, bool recoveryMode)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParsePoolRecoveryModeStateChanged(log types.Log) (*BalancerV3VaultPoolRecoveryModeStateChanged, error) {
	event := new(BalancerV3VaultPoolRecoveryModeStateChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "PoolRecoveryModeStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultPoolRegisteredIterator is returned from FilterPoolRegistered and is used to iterate over the raw logs and unpacked data for PoolRegistered events raised by the BalancerV3Vault contract.
type BalancerV3VaultPoolRegisteredIterator struct {
	Event *BalancerV3VaultPoolRegistered // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultPoolRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultPoolRegistered)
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
		it.Event = new(BalancerV3VaultPoolRegistered)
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
func (it *BalancerV3VaultPoolRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultPoolRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultPoolRegistered represents a PoolRegistered event raised by the BalancerV3Vault contract.
type BalancerV3VaultPoolRegistered struct {
	Pool                common.Address
	Factory             common.Address
	TokenConfig         []TokenConfig
	SwapFeePercentage   *big.Int
	PauseWindowEndTime  uint32
	RoleAccounts        PoolRoleAccounts
	HooksConfig         HooksConfig
	LiquidityManagement LiquidityManagement
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterPoolRegistered is a free log retrieval operation binding the contract event 0xbc1561eeab9f40962e2fb827a7ff9c7cdb47a9d7c84caeefa4ed90e043842dad.
//
// Solidity: event PoolRegistered(address indexed pool, address indexed factory, (address,uint8,address,bool)[] tokenConfig, uint256 swapFeePercentage, uint32 pauseWindowEndTime, (address,address,address) roleAccounts, (bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,address) hooksConfig, (bool,bool,bool,bool) liquidityManagement)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterPoolRegistered(opts *bind.FilterOpts, pool []common.Address, factory []common.Address) (*BalancerV3VaultPoolRegisteredIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "PoolRegistered", poolRule, factoryRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultPoolRegisteredIterator{contract: _BalancerV3Vault.contract, event: "PoolRegistered", logs: logs, sub: sub}, nil
}

// WatchPoolRegistered is a free log subscription operation binding the contract event 0xbc1561eeab9f40962e2fb827a7ff9c7cdb47a9d7c84caeefa4ed90e043842dad.
//
// Solidity: event PoolRegistered(address indexed pool, address indexed factory, (address,uint8,address,bool)[] tokenConfig, uint256 swapFeePercentage, uint32 pauseWindowEndTime, (address,address,address) roleAccounts, (bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,address) hooksConfig, (bool,bool,bool,bool) liquidityManagement)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchPoolRegistered(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultPoolRegistered, pool []common.Address, factory []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var factoryRule []interface{}
	for _, factoryItem := range factory {
		factoryRule = append(factoryRule, factoryItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "PoolRegistered", poolRule, factoryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultPoolRegistered)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "PoolRegistered", log); err != nil {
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

// ParsePoolRegistered is a log parse operation binding the contract event 0xbc1561eeab9f40962e2fb827a7ff9c7cdb47a9d7c84caeefa4ed90e043842dad.
//
// Solidity: event PoolRegistered(address indexed pool, address indexed factory, (address,uint8,address,bool)[] tokenConfig, uint256 swapFeePercentage, uint32 pauseWindowEndTime, (address,address,address) roleAccounts, (bool,bool,bool,bool,bool,bool,bool,bool,bool,bool,address) hooksConfig, (bool,bool,bool,bool) liquidityManagement)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParsePoolRegistered(log types.Log) (*BalancerV3VaultPoolRegistered, error) {
	event := new(BalancerV3VaultPoolRegistered)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "PoolRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultProtocolFeeControllerChangedIterator is returned from FilterProtocolFeeControllerChanged and is used to iterate over the raw logs and unpacked data for ProtocolFeeControllerChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultProtocolFeeControllerChangedIterator struct {
	Event *BalancerV3VaultProtocolFeeControllerChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultProtocolFeeControllerChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultProtocolFeeControllerChanged)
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
		it.Event = new(BalancerV3VaultProtocolFeeControllerChanged)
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
func (it *BalancerV3VaultProtocolFeeControllerChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultProtocolFeeControllerChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultProtocolFeeControllerChanged represents a ProtocolFeeControllerChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultProtocolFeeControllerChanged struct {
	NewProtocolFeeController common.Address
	Raw                      types.Log // Blockchain specific contextual infos
}

// FilterProtocolFeeControllerChanged is a free log retrieval operation binding the contract event 0x280a60b1e63c1774d397d35cce80eb80e51408ead755fb446e6f744ce98e5df0.
//
// Solidity: event ProtocolFeeControllerChanged(address indexed newProtocolFeeController)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterProtocolFeeControllerChanged(opts *bind.FilterOpts, newProtocolFeeController []common.Address) (*BalancerV3VaultProtocolFeeControllerChangedIterator, error) {

	var newProtocolFeeControllerRule []interface{}
	for _, newProtocolFeeControllerItem := range newProtocolFeeController {
		newProtocolFeeControllerRule = append(newProtocolFeeControllerRule, newProtocolFeeControllerItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "ProtocolFeeControllerChanged", newProtocolFeeControllerRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultProtocolFeeControllerChangedIterator{contract: _BalancerV3Vault.contract, event: "ProtocolFeeControllerChanged", logs: logs, sub: sub}, nil
}

// WatchProtocolFeeControllerChanged is a free log subscription operation binding the contract event 0x280a60b1e63c1774d397d35cce80eb80e51408ead755fb446e6f744ce98e5df0.
//
// Solidity: event ProtocolFeeControllerChanged(address indexed newProtocolFeeController)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchProtocolFeeControllerChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultProtocolFeeControllerChanged, newProtocolFeeController []common.Address) (event.Subscription, error) {

	var newProtocolFeeControllerRule []interface{}
	for _, newProtocolFeeControllerItem := range newProtocolFeeController {
		newProtocolFeeControllerRule = append(newProtocolFeeControllerRule, newProtocolFeeControllerItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "ProtocolFeeControllerChanged", newProtocolFeeControllerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultProtocolFeeControllerChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "ProtocolFeeControllerChanged", log); err != nil {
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

// ParseProtocolFeeControllerChanged is a log parse operation binding the contract event 0x280a60b1e63c1774d397d35cce80eb80e51408ead755fb446e6f744ce98e5df0.
//
// Solidity: event ProtocolFeeControllerChanged(address indexed newProtocolFeeController)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseProtocolFeeControllerChanged(log types.Log) (*BalancerV3VaultProtocolFeeControllerChanged, error) {
	event := new(BalancerV3VaultProtocolFeeControllerChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "ProtocolFeeControllerChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the BalancerV3Vault contract.
type BalancerV3VaultSwapIterator struct {
	Event *BalancerV3VaultSwap // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultSwap)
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
		it.Event = new(BalancerV3VaultSwap)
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
func (it *BalancerV3VaultSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultSwap represents a Swap event raised by the BalancerV3Vault contract.
type BalancerV3VaultSwap struct {
	Pool              common.Address
	TokenIn           common.Address
	TokenOut          common.Address
	AmountIn          *big.Int
	AmountOut         *big.Int
	SwapFeePercentage *big.Int
	SwapFeeAmount     *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x0874b2d545cb271cdbda4e093020c452328b24af12382ed62c4d00f5c26709db.
//
// Solidity: event Swap(address indexed pool, address indexed tokenIn, address indexed tokenOut, uint256 amountIn, uint256 amountOut, uint256 swapFeePercentage, uint256 swapFeeAmount)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterSwap(opts *bind.FilterOpts, pool []common.Address, tokenIn []common.Address, tokenOut []common.Address) (*BalancerV3VaultSwapIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "Swap", poolRule, tokenInRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultSwapIterator{contract: _BalancerV3Vault.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x0874b2d545cb271cdbda4e093020c452328b24af12382ed62c4d00f5c26709db.
//
// Solidity: event Swap(address indexed pool, address indexed tokenIn, address indexed tokenOut, uint256 amountIn, uint256 amountOut, uint256 swapFeePercentage, uint256 swapFeeAmount)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultSwap, pool []common.Address, tokenIn []common.Address, tokenOut []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "Swap", poolRule, tokenInRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultSwap)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x0874b2d545cb271cdbda4e093020c452328b24af12382ed62c4d00f5c26709db.
//
// Solidity: event Swap(address indexed pool, address indexed tokenIn, address indexed tokenOut, uint256 amountIn, uint256 amountOut, uint256 swapFeePercentage, uint256 swapFeeAmount)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseSwap(log types.Log) (*BalancerV3VaultSwap, error) {
	event := new(BalancerV3VaultSwap)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultSwapFeePercentageChangedIterator is returned from FilterSwapFeePercentageChanged and is used to iterate over the raw logs and unpacked data for SwapFeePercentageChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultSwapFeePercentageChangedIterator struct {
	Event *BalancerV3VaultSwapFeePercentageChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultSwapFeePercentageChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultSwapFeePercentageChanged)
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
		it.Event = new(BalancerV3VaultSwapFeePercentageChanged)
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
func (it *BalancerV3VaultSwapFeePercentageChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultSwapFeePercentageChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultSwapFeePercentageChanged represents a SwapFeePercentageChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultSwapFeePercentageChanged struct {
	Pool              common.Address
	SwapFeePercentage *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapFeePercentageChanged is a free log retrieval operation binding the contract event 0x89d41522342fabac1471ca6073a5623e5caf367b03ca6e9a001478d0cf8be4a1.
//
// Solidity: event SwapFeePercentageChanged(address indexed pool, uint256 swapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterSwapFeePercentageChanged(opts *bind.FilterOpts, pool []common.Address) (*BalancerV3VaultSwapFeePercentageChangedIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "SwapFeePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultSwapFeePercentageChangedIterator{contract: _BalancerV3Vault.contract, event: "SwapFeePercentageChanged", logs: logs, sub: sub}, nil
}

// WatchSwapFeePercentageChanged is a free log subscription operation binding the contract event 0x89d41522342fabac1471ca6073a5623e5caf367b03ca6e9a001478d0cf8be4a1.
//
// Solidity: event SwapFeePercentageChanged(address indexed pool, uint256 swapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchSwapFeePercentageChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultSwapFeePercentageChanged, pool []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "SwapFeePercentageChanged", poolRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultSwapFeePercentageChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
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

// ParseSwapFeePercentageChanged is a log parse operation binding the contract event 0x89d41522342fabac1471ca6073a5623e5caf367b03ca6e9a001478d0cf8be4a1.
//
// Solidity: event SwapFeePercentageChanged(address indexed pool, uint256 swapFeePercentage)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseSwapFeePercentageChanged(log types.Log) (*BalancerV3VaultSwapFeePercentageChanged, error) {
	event := new(BalancerV3VaultSwapFeePercentageChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "SwapFeePercentageChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the BalancerV3Vault contract.
type BalancerV3VaultTransferIterator struct {
	Event *BalancerV3VaultTransfer // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultTransfer)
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
		it.Event = new(BalancerV3VaultTransfer)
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
func (it *BalancerV3VaultTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultTransfer represents a Transfer event raised by the BalancerV3Vault contract.
type BalancerV3VaultTransfer struct {
	Pool  common.Address
	From  common.Address
	To    common.Address
	Value *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xd1398bee19313d6bf672ccb116e51f4a1a947e91c757907f51fbb5b5e56c698f.
//
// Solidity: event Transfer(address indexed pool, address indexed from, address indexed to, uint256 value)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterTransfer(opts *bind.FilterOpts, pool []common.Address, from []common.Address, to []common.Address) (*BalancerV3VaultTransferIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "Transfer", poolRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultTransferIterator{contract: _BalancerV3Vault.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xd1398bee19313d6bf672ccb116e51f4a1a947e91c757907f51fbb5b5e56c698f.
//
// Solidity: event Transfer(address indexed pool, address indexed from, address indexed to, uint256 value)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultTransfer, pool []common.Address, from []common.Address, to []common.Address) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "Transfer", poolRule, fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultTransfer)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "Transfer", log); err != nil {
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

// ParseTransfer is a log parse operation binding the contract event 0xd1398bee19313d6bf672ccb116e51f4a1a947e91c757907f51fbb5b5e56c698f.
//
// Solidity: event Transfer(address indexed pool, address indexed from, address indexed to, uint256 value)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseTransfer(log types.Log) (*BalancerV3VaultTransfer, error) {
	event := new(BalancerV3VaultTransfer)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultUnwrapIterator is returned from FilterUnwrap and is used to iterate over the raw logs and unpacked data for Unwrap events raised by the BalancerV3Vault contract.
type BalancerV3VaultUnwrapIterator struct {
	Event *BalancerV3VaultUnwrap // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultUnwrapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultUnwrap)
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
		it.Event = new(BalancerV3VaultUnwrap)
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
func (it *BalancerV3VaultUnwrapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultUnwrapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultUnwrap represents a Unwrap event raised by the BalancerV3Vault contract.
type BalancerV3VaultUnwrap struct {
	WrappedToken        common.Address
	BurnedShares        *big.Int
	WithdrawnUnderlying *big.Int
	BufferBalances      [32]byte
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterUnwrap is a free log retrieval operation binding the contract event 0xeeb740c90bf2b18c9532eb7d473137767036d893dff3e009f32718f821b2a4c0.
//
// Solidity: event Unwrap(address indexed wrappedToken, uint256 burnedShares, uint256 withdrawnUnderlying, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterUnwrap(opts *bind.FilterOpts, wrappedToken []common.Address) (*BalancerV3VaultUnwrapIterator, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "Unwrap", wrappedTokenRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultUnwrapIterator{contract: _BalancerV3Vault.contract, event: "Unwrap", logs: logs, sub: sub}, nil
}

// WatchUnwrap is a free log subscription operation binding the contract event 0xeeb740c90bf2b18c9532eb7d473137767036d893dff3e009f32718f821b2a4c0.
//
// Solidity: event Unwrap(address indexed wrappedToken, uint256 burnedShares, uint256 withdrawnUnderlying, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchUnwrap(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultUnwrap, wrappedToken []common.Address) (event.Subscription, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "Unwrap", wrappedTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultUnwrap)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "Unwrap", log); err != nil {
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

// ParseUnwrap is a log parse operation binding the contract event 0xeeb740c90bf2b18c9532eb7d473137767036d893dff3e009f32718f821b2a4c0.
//
// Solidity: event Unwrap(address indexed wrappedToken, uint256 burnedShares, uint256 withdrawnUnderlying, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseUnwrap(log types.Log) (*BalancerV3VaultUnwrap, error) {
	event := new(BalancerV3VaultUnwrap)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "Unwrap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultVaultAuxiliaryIterator is returned from FilterVaultAuxiliary and is used to iterate over the raw logs and unpacked data for VaultAuxiliary events raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultAuxiliaryIterator struct {
	Event *BalancerV3VaultVaultAuxiliary // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultVaultAuxiliaryIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultVaultAuxiliary)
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
		it.Event = new(BalancerV3VaultVaultAuxiliary)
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
func (it *BalancerV3VaultVaultAuxiliaryIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultVaultAuxiliaryIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultVaultAuxiliary represents a VaultAuxiliary event raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultAuxiliary struct {
	Pool      common.Address
	EventKey  [32]byte
	EventData []byte
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterVaultAuxiliary is a free log retrieval operation binding the contract event 0x4bc4412e210115456903c65b5277d299a505e79f2eb852b92b1ca52d85856428.
//
// Solidity: event VaultAuxiliary(address indexed pool, bytes32 indexed eventKey, bytes eventData)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterVaultAuxiliary(opts *bind.FilterOpts, pool []common.Address, eventKey [][32]byte) (*BalancerV3VaultVaultAuxiliaryIterator, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var eventKeyRule []interface{}
	for _, eventKeyItem := range eventKey {
		eventKeyRule = append(eventKeyRule, eventKeyItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "VaultAuxiliary", poolRule, eventKeyRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultVaultAuxiliaryIterator{contract: _BalancerV3Vault.contract, event: "VaultAuxiliary", logs: logs, sub: sub}, nil
}

// WatchVaultAuxiliary is a free log subscription operation binding the contract event 0x4bc4412e210115456903c65b5277d299a505e79f2eb852b92b1ca52d85856428.
//
// Solidity: event VaultAuxiliary(address indexed pool, bytes32 indexed eventKey, bytes eventData)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchVaultAuxiliary(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultVaultAuxiliary, pool []common.Address, eventKey [][32]byte) (event.Subscription, error) {

	var poolRule []interface{}
	for _, poolItem := range pool {
		poolRule = append(poolRule, poolItem)
	}
	var eventKeyRule []interface{}
	for _, eventKeyItem := range eventKey {
		eventKeyRule = append(eventKeyRule, eventKeyItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "VaultAuxiliary", poolRule, eventKeyRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultVaultAuxiliary)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultAuxiliary", log); err != nil {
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

// ParseVaultAuxiliary is a log parse operation binding the contract event 0x4bc4412e210115456903c65b5277d299a505e79f2eb852b92b1ca52d85856428.
//
// Solidity: event VaultAuxiliary(address indexed pool, bytes32 indexed eventKey, bytes eventData)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseVaultAuxiliary(log types.Log) (*BalancerV3VaultVaultAuxiliary, error) {
	event := new(BalancerV3VaultVaultAuxiliary)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultAuxiliary", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultVaultBuffersPausedStateChangedIterator is returned from FilterVaultBuffersPausedStateChanged and is used to iterate over the raw logs and unpacked data for VaultBuffersPausedStateChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultBuffersPausedStateChangedIterator struct {
	Event *BalancerV3VaultVaultBuffersPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultVaultBuffersPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultVaultBuffersPausedStateChanged)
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
		it.Event = new(BalancerV3VaultVaultBuffersPausedStateChanged)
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
func (it *BalancerV3VaultVaultBuffersPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultVaultBuffersPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultVaultBuffersPausedStateChanged represents a VaultBuffersPausedStateChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultBuffersPausedStateChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterVaultBuffersPausedStateChanged is a free log retrieval operation binding the contract event 0x300c7ca619eb846386aa0a6e5916ac2a41406448b0a2e99ba9ccafeb899015a5.
//
// Solidity: event VaultBuffersPausedStateChanged(bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterVaultBuffersPausedStateChanged(opts *bind.FilterOpts) (*BalancerV3VaultVaultBuffersPausedStateChangedIterator, error) {

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "VaultBuffersPausedStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultVaultBuffersPausedStateChangedIterator{contract: _BalancerV3Vault.contract, event: "VaultBuffersPausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchVaultBuffersPausedStateChanged is a free log subscription operation binding the contract event 0x300c7ca619eb846386aa0a6e5916ac2a41406448b0a2e99ba9ccafeb899015a5.
//
// Solidity: event VaultBuffersPausedStateChanged(bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchVaultBuffersPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultVaultBuffersPausedStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "VaultBuffersPausedStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultVaultBuffersPausedStateChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultBuffersPausedStateChanged", log); err != nil {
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

// ParseVaultBuffersPausedStateChanged is a log parse operation binding the contract event 0x300c7ca619eb846386aa0a6e5916ac2a41406448b0a2e99ba9ccafeb899015a5.
//
// Solidity: event VaultBuffersPausedStateChanged(bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseVaultBuffersPausedStateChanged(log types.Log) (*BalancerV3VaultVaultBuffersPausedStateChanged, error) {
	event := new(BalancerV3VaultVaultBuffersPausedStateChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultBuffersPausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultVaultPausedStateChangedIterator is returned from FilterVaultPausedStateChanged and is used to iterate over the raw logs and unpacked data for VaultPausedStateChanged events raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultPausedStateChangedIterator struct {
	Event *BalancerV3VaultVaultPausedStateChanged // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultVaultPausedStateChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultVaultPausedStateChanged)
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
		it.Event = new(BalancerV3VaultVaultPausedStateChanged)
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
func (it *BalancerV3VaultVaultPausedStateChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultVaultPausedStateChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultVaultPausedStateChanged represents a VaultPausedStateChanged event raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultPausedStateChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterVaultPausedStateChanged is a free log retrieval operation binding the contract event 0xe0629fe656e45ad7fd63a24b899da368690024c07043b88e57aee5095b1d3d02.
//
// Solidity: event VaultPausedStateChanged(bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterVaultPausedStateChanged(opts *bind.FilterOpts) (*BalancerV3VaultVaultPausedStateChangedIterator, error) {

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "VaultPausedStateChanged")
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultVaultPausedStateChangedIterator{contract: _BalancerV3Vault.contract, event: "VaultPausedStateChanged", logs: logs, sub: sub}, nil
}

// WatchVaultPausedStateChanged is a free log subscription operation binding the contract event 0xe0629fe656e45ad7fd63a24b899da368690024c07043b88e57aee5095b1d3d02.
//
// Solidity: event VaultPausedStateChanged(bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchVaultPausedStateChanged(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultVaultPausedStateChanged) (event.Subscription, error) {

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "VaultPausedStateChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultVaultPausedStateChanged)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultPausedStateChanged", log); err != nil {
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

// ParseVaultPausedStateChanged is a log parse operation binding the contract event 0xe0629fe656e45ad7fd63a24b899da368690024c07043b88e57aee5095b1d3d02.
//
// Solidity: event VaultPausedStateChanged(bool paused)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseVaultPausedStateChanged(log types.Log) (*BalancerV3VaultVaultPausedStateChanged, error) {
	event := new(BalancerV3VaultVaultPausedStateChanged)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultPausedStateChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultVaultQueriesDisabledIterator is returned from FilterVaultQueriesDisabled and is used to iterate over the raw logs and unpacked data for VaultQueriesDisabled events raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultQueriesDisabledIterator struct {
	Event *BalancerV3VaultVaultQueriesDisabled // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultVaultQueriesDisabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultVaultQueriesDisabled)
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
		it.Event = new(BalancerV3VaultVaultQueriesDisabled)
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
func (it *BalancerV3VaultVaultQueriesDisabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultVaultQueriesDisabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultVaultQueriesDisabled represents a VaultQueriesDisabled event raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultQueriesDisabled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterVaultQueriesDisabled is a free log retrieval operation binding the contract event 0xbd204090fd387f08e3076528bf09b4fc99d8100d749eace96c06002d3fedc625.
//
// Solidity: event VaultQueriesDisabled()
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterVaultQueriesDisabled(opts *bind.FilterOpts) (*BalancerV3VaultVaultQueriesDisabledIterator, error) {

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "VaultQueriesDisabled")
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultVaultQueriesDisabledIterator{contract: _BalancerV3Vault.contract, event: "VaultQueriesDisabled", logs: logs, sub: sub}, nil
}

// WatchVaultQueriesDisabled is a free log subscription operation binding the contract event 0xbd204090fd387f08e3076528bf09b4fc99d8100d749eace96c06002d3fedc625.
//
// Solidity: event VaultQueriesDisabled()
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchVaultQueriesDisabled(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultVaultQueriesDisabled) (event.Subscription, error) {

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "VaultQueriesDisabled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultVaultQueriesDisabled)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultQueriesDisabled", log); err != nil {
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

// ParseVaultQueriesDisabled is a log parse operation binding the contract event 0xbd204090fd387f08e3076528bf09b4fc99d8100d749eace96c06002d3fedc625.
//
// Solidity: event VaultQueriesDisabled()
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseVaultQueriesDisabled(log types.Log) (*BalancerV3VaultVaultQueriesDisabled, error) {
	event := new(BalancerV3VaultVaultQueriesDisabled)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultQueriesDisabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultVaultQueriesEnabledIterator is returned from FilterVaultQueriesEnabled and is used to iterate over the raw logs and unpacked data for VaultQueriesEnabled events raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultQueriesEnabledIterator struct {
	Event *BalancerV3VaultVaultQueriesEnabled // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultVaultQueriesEnabledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultVaultQueriesEnabled)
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
		it.Event = new(BalancerV3VaultVaultQueriesEnabled)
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
func (it *BalancerV3VaultVaultQueriesEnabledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultVaultQueriesEnabledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultVaultQueriesEnabled represents a VaultQueriesEnabled event raised by the BalancerV3Vault contract.
type BalancerV3VaultVaultQueriesEnabled struct {
	Raw types.Log // Blockchain specific contextual infos
}

// FilterVaultQueriesEnabled is a free log retrieval operation binding the contract event 0x91d7478835f2b5adc315f5aad920f4a7f0a02f7fddf3042d17b2c80168ea17f5.
//
// Solidity: event VaultQueriesEnabled()
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterVaultQueriesEnabled(opts *bind.FilterOpts) (*BalancerV3VaultVaultQueriesEnabledIterator, error) {

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "VaultQueriesEnabled")
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultVaultQueriesEnabledIterator{contract: _BalancerV3Vault.contract, event: "VaultQueriesEnabled", logs: logs, sub: sub}, nil
}

// WatchVaultQueriesEnabled is a free log subscription operation binding the contract event 0x91d7478835f2b5adc315f5aad920f4a7f0a02f7fddf3042d17b2c80168ea17f5.
//
// Solidity: event VaultQueriesEnabled()
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchVaultQueriesEnabled(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultVaultQueriesEnabled) (event.Subscription, error) {

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "VaultQueriesEnabled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultVaultQueriesEnabled)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultQueriesEnabled", log); err != nil {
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

// ParseVaultQueriesEnabled is a log parse operation binding the contract event 0x91d7478835f2b5adc315f5aad920f4a7f0a02f7fddf3042d17b2c80168ea17f5.
//
// Solidity: event VaultQueriesEnabled()
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseVaultQueriesEnabled(log types.Log) (*BalancerV3VaultVaultQueriesEnabled, error) {
	event := new(BalancerV3VaultVaultQueriesEnabled)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "VaultQueriesEnabled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// BalancerV3VaultWrapIterator is returned from FilterWrap and is used to iterate over the raw logs and unpacked data for Wrap events raised by the BalancerV3Vault contract.
type BalancerV3VaultWrapIterator struct {
	Event *BalancerV3VaultWrap // Event containing the contract specifics and raw log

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
func (it *BalancerV3VaultWrapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(BalancerV3VaultWrap)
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
		it.Event = new(BalancerV3VaultWrap)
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
func (it *BalancerV3VaultWrapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *BalancerV3VaultWrapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// BalancerV3VaultWrap represents a Wrap event raised by the BalancerV3Vault contract.
type BalancerV3VaultWrap struct {
	WrappedToken        common.Address
	DepositedUnderlying *big.Int
	MintedShares        *big.Int
	BufferBalances      [32]byte
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterWrap is a free log retrieval operation binding the contract event 0x3771d13c67011e31e12031c54bb59b0bf544a80b81d280a3711e172aa8b7f47b.
//
// Solidity: event Wrap(address indexed wrappedToken, uint256 depositedUnderlying, uint256 mintedShares, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) FilterWrap(opts *bind.FilterOpts, wrappedToken []common.Address) (*BalancerV3VaultWrapIterator, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.FilterLogs(opts, "Wrap", wrappedTokenRule)
	if err != nil {
		return nil, err
	}
	return &BalancerV3VaultWrapIterator{contract: _BalancerV3Vault.contract, event: "Wrap", logs: logs, sub: sub}, nil
}

// WatchWrap is a free log subscription operation binding the contract event 0x3771d13c67011e31e12031c54bb59b0bf544a80b81d280a3711e172aa8b7f47b.
//
// Solidity: event Wrap(address indexed wrappedToken, uint256 depositedUnderlying, uint256 mintedShares, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) WatchWrap(opts *bind.WatchOpts, sink chan<- *BalancerV3VaultWrap, wrappedToken []common.Address) (event.Subscription, error) {

	var wrappedTokenRule []interface{}
	for _, wrappedTokenItem := range wrappedToken {
		wrappedTokenRule = append(wrappedTokenRule, wrappedTokenItem)
	}

	logs, sub, err := _BalancerV3Vault.contract.WatchLogs(opts, "Wrap", wrappedTokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(BalancerV3VaultWrap)
				if err := _BalancerV3Vault.contract.UnpackLog(event, "Wrap", log); err != nil {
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

// ParseWrap is a log parse operation binding the contract event 0x3771d13c67011e31e12031c54bb59b0bf544a80b81d280a3711e172aa8b7f47b.
//
// Solidity: event Wrap(address indexed wrappedToken, uint256 depositedUnderlying, uint256 mintedShares, bytes32 bufferBalances)
func (_BalancerV3Vault *BalancerV3VaultFilterer) ParseWrap(log types.Log) (*BalancerV3VaultWrap, error) {
	event := new(BalancerV3VaultWrap)
	if err := _BalancerV3Vault.contract.UnpackLog(event, "Wrap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
