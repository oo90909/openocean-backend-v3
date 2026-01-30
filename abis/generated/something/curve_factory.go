// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package something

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

// IFeeControllerBaseFee is an auto generated low-level Go binding around an user-defined struct.
type IFeeControllerBaseFee struct {
	BaseFeeBps *big.Int
	WToken0In  *big.Int
	WToken1In  *big.Int
}

// IFeeControllerFeeParams is an auto generated low-level Go binding around an user-defined struct.
type IFeeControllerFeeParams struct {
	BaseFeeParams IFeeControllerBaseFee
	UseDynamicFee bool
}

// ISmthCurveConfigAssetConfig is an auto generated low-level Go binding around an user-defined struct.
type ISmthCurveConfigAssetConfig struct {
	Approved              bool
	Frozen                bool
	MigrationFeeNumerator *big.Int
	TradeFeeBpsNumerator  *big.Int
	MinInitialQuoteAmount *big.Int
}

// ISmthTokenFactoryTokenInfo is an auto generated low-level Go binding around an user-defined struct.
type ISmthTokenFactoryTokenInfo struct {
	Creator           common.Address
	TokenAddress      common.Address
	QuoteAsset        common.Address
	PairAddress       common.Address
	Name              string
	Symbol            string
	Uri               string
	TokenTotalSupply  *big.Int
	TokenDecimals     *big.Int
	LaunchNonce       *big.Int
	LaunchSalt        [32]byte
	FeePercent        uint8
	UseCustomPairFee  bool
	FeeConfigId       [32]byte
	FeeParams         IFeeControllerFeeParams
	VQuoteReserves    *big.Int
	VTokenReserves    *big.Int
	RQuoteReserves    *big.Int
	RTokenReserves    *big.Int
	AmmTokenReserves  *big.Int
	MigrationFee      *big.Int
	IsCompleted       bool
	LiquidityMigrated bool
	PairCreated       bool
	QuoteIsWeth       bool
	FeeClaimer1       common.Address
	FeeClaimer2       common.Address
	AssetConfig       ISmthCurveConfigAssetConfig
}

// SomePPAccessRegistryPairCreatorAuthorization is an auto generated low-level Go binding around an user-defined struct.
type SomePPAccessRegistryPairCreatorAuthorization struct {
	Authority    common.Address
	Token        common.Address
	Caller       common.Address
	Creator      common.Address
	CreatorNonce *big.Int
	ActionNonce  *big.Int
	Deadline     *big.Int
	Signature    []byte
}

// SomethingCurveFactoryMetaData contains all meta data concerning the SomethingCurveFactory contract.
var SomethingCurveFactoryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"router_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"liquidityLocker_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"treasury_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"referralWallet_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"migrationWallet_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"migrationAuthority_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"owner_\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"receive\",\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"DEFAULT_BPS_DENOMINATOR\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"PAIR_CREATOR_SALT_TYPEHASH\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"TOKEN_DECIMALS\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"TOTAL_SUPPLY\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"WAD\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"WETH\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"allowCustomFees\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"allowedAssets\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"approved\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"frozen\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"migrationFeeNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"tradeFeeBpsNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minInitialQuoteAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"approveAsset\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"cfg\",\"type\":\"tuple\",\"internalType\":\"structISmthCurveConfig.AssetConfig\",\"components\":[{\"name\":\"approved\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"frozen\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"migrationFeeNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"tradeFeeBpsNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minInitialQuoteAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"buyToken\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"quoteAmountIn\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minTokensOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"tokensOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"buyWithNative\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"minTokensOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"tokensOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"buyWithQuote\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"quoteGrossAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minTokensOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"tokensOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"defaultAssetConfig\",\"inputs\":[],\"outputs\":[{\"name\":\"approved\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"frozen\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"migrationFeeNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"tradeFeeBpsNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minInitialQuoteAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"factory\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"finalizeAndMigrate\",\"inputs\":[{\"name\":\"token_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAuthorization\",\"type\":\"tuple\",\"internalType\":\"structSomePPAccessRegistry.PairCreatorAuthorization\",\"components\":[{\"name\":\"authority\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"caller\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"creator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"creatorNonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"actionNonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"signature\",\"type\":\"bytes\",\"internalType\":\"bytes\"}]},{\"name\":\"feeClaimer2\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"freeze_approval\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"isInitialized\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"launchToken\",\"inputs\":[{\"name\":\"name_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"symbol_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"uri_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"initialAmmQuoteAmount_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"initialRatio_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"quoteAsset_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"feePercent_\",\"type\":\"uint8\",\"internalType\":\"enumISmthTokenFactory.FeePercent\"}],\"outputs\":[{\"name\":\"tokenAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"launchTokenWithCustomFees\",\"inputs\":[{\"name\":\"name_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"symbol_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"uri_\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"initialAmmQuoteAmount_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"initialRatio_\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"quoteAsset_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"feeParams_\",\"type\":\"tuple\",\"internalType\":\"structIFeeController.FeeParams\",\"components\":[{\"name\":\"baseFeeParams\",\"type\":\"tuple\",\"internalType\":\"structIFeeController.BaseFee\",\"components\":[{\"name\":\"baseFeeBps\",\"type\":\"uint24\",\"internalType\":\"uint24\"},{\"name\":\"wToken0In\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"wToken1In\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"useDynamicFee\",\"type\":\"bool\",\"internalType\":\"bool\"}]}],\"outputs\":[{\"name\":\"tokenAddress\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"liquidityLocker\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractISomeLiquidityLocker\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"migrationAuthority\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"migrationAuthorityFee\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"migrationWallet\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"minInitialQuoteNative\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"paused\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"predictPairCreatorToken\",\"inputs\":[{\"name\":\"creator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"quoteBuy\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"quoteGrossIn\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"tokensOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"quoteGrossUsed\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"quoteRefund\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"feeCollected\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"quoteSell\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"quoteNetOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"quoteGrossOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"feeCollected\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"referralTradeFeeNumerator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"referralWallet\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"revoke_freeze_approval\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"router\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"sellForNative\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"netQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"sellForNativeWithPermit\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"signature\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"netQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"sellForQuote\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"netQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"sellForQuoteWithPermit\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"signature\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"netQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"sellToken\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"netQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"sellTokenWithPermit\",\"inputs\":[{\"name\":\"_token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"signature\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"netQuoteOut\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setAllowCustomFees\",\"inputs\":[{\"name\":\"allowed\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setConfig\",\"inputs\":[{\"name\":\"tokenDecimals_\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"liquidityLocker_\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"router_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setLiquidityLocker\",\"inputs\":[{\"name\":\"locker\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMigrationAuthority\",\"inputs\":[{\"name\":\"migrationAuthority_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMigrationAuthorityFee\",\"inputs\":[{\"name\":\"migrationAuthorityFee_\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMigrationWallet\",\"inputs\":[{\"name\":\"migrationWallet_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setMinInitialQuoteNative\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setReferralWallet\",\"inputs\":[{\"name\":\"referralWallet_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setRouter\",\"inputs\":[{\"name\":\"router_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setTradeFeeSplit\",\"inputs\":[{\"name\":\"denominator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"treasuryNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"referralNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setTreasury\",\"inputs\":[{\"name\":\"treasury_\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"sweepNative\",\"inputs\":[{\"name\":\"to\",\"type\":\"address\",\"internalType\":\"addresspayable\"},{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"tokenDecimals\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"uint8\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tokenImplementation\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tokenInfo\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"tuple\",\"internalType\":\"structISmthTokenFactory.TokenInfo\",\"components\":[{\"name\":\"creator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"tokenAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"quoteAsset\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"pairAddress\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"name\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"symbol\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"uri\",\"type\":\"string\",\"internalType\":\"string\"},{\"name\":\"tokenTotalSupply\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"tokenDecimals\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"launchNonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"launchSalt\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"feePercent\",\"type\":\"uint8\",\"internalType\":\"enumISmthTokenFactory.FeePercent\"},{\"name\":\"useCustomPairFee\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"feeConfigId\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"feeParams\",\"type\":\"tuple\",\"internalType\":\"structIFeeController.FeeParams\",\"components\":[{\"name\":\"baseFeeParams\",\"type\":\"tuple\",\"internalType\":\"structIFeeController.BaseFee\",\"components\":[{\"name\":\"baseFeeBps\",\"type\":\"uint24\",\"internalType\":\"uint24\"},{\"name\":\"wToken0In\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"wToken1In\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"useDynamicFee\",\"type\":\"bool\",\"internalType\":\"bool\"}]},{\"name\":\"vQuoteReserves\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"vTokenReserves\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"rQuoteReserves\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"rTokenReserves\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"ammTokenReserves\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"migrationFee\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"isCompleted\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"liquidityMigrated\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"pairCreated\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"quoteIsWeth\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"feeClaimer1\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"feeClaimer2\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"assetConfig\",\"type\":\"tuple\",\"internalType\":\"structISmthCurveConfig.AssetConfig\",\"components\":[{\"name\":\"approved\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"frozen\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"migrationFeeNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"tradeFeeBpsNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minInitialQuoteAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tokenTemplateHash\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"tradeFeeSplitDenominator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"treasury\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"treasuryTradeFeeNumerator\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"unpause\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"MinInitialQuoteNativeUpdated\",\"inputs\":[{\"name\":\"previousAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"newAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Paused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__AllowCustomFeesUpdated\",\"inputs\":[{\"name\":\"allowed\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__Buy\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"buyer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"cost\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"vReserveQuote\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"vReserveToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rReserveQuote\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rReserveToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__CurveCompleted\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"vReserveQuote\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"vReserveToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rReserveQuote\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rReserveToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__LiquidityLocked\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"pair\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"lockedLiquidity\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__LiquidityLockerUpdated\",\"inputs\":[{\"name\":\"locker\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__LiquidityMigrated\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"pair\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"tokenAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"quoteAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__MigrationAuthorityFeeUpdated\",\"inputs\":[{\"name\":\"migrationAuthorityFee\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__MigrationAuthorityUpdated\",\"inputs\":[{\"name\":\"migrationAuthority\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__MigrationWalletUpdated\",\"inputs\":[{\"name\":\"wallet\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__ReferralWalletUpdated\",\"inputs\":[{\"name\":\"referral\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__RouterUpdated\",\"inputs\":[{\"name\":\"router\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__Sell\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"seller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"amount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"refund\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"vReserveQuote\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"vReserveToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rReserveQuote\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rReserveToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__TokenLaunch\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"name\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"symbol\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"uri\",\"type\":\"string\",\"indexed\":false,\"internalType\":\"string\"},{\"name\":\"vReserveQuote\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"vReserveToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rReserveQuote\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"rReserveToken\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"initialRatio\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"initialAmmQuoteAmount\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"creator\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"quoteAsset\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"feePercent\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumISmthTokenFactory.FeePercent\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__TradeFeeSplitUpdated\",\"inputs\":[{\"name\":\"denominator\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"treasuryNumerator\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"referralNumerator\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SmthTokenFactory__TreasuryUpdated\",\"inputs\":[{\"name\":\"treasury\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Unpaused\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"UseConfig\",\"inputs\":[{\"name\":\"config\",\"type\":\"tuple\",\"indexed\":false,\"internalType\":\"structISmthCurveConfig.AssetConfig\",\"components\":[{\"name\":\"approved\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"frozen\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"migrationFeeNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"tradeFeeBpsNumerator\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"minInitialQuoteAmount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"EnforcedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ExpectedPause\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"FailedDeployment\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InsufficientBalance\",\"inputs\":[{\"name\":\"balance\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"needed\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InvalidMinInitialQuote\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"InvalidSignatureLength\",\"inputs\":[{\"name\":\"provided\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"InvalidTradeFeeBps\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"IvalidMigrationFeeNumerator\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotERC20\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"PRBMath_MulDiv_Overflow\",\"inputs\":[{\"name\":\"x\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"y\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"denominator\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"PRBRounding__DivisionByZero\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"ReentrancyGuardReentrantCall\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SafeERC20FailedOperation\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__AssetNotApproved\",\"inputs\":[{\"name\":\"asset\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__BaseRaiseZero\",\"inputs\":[{\"name\":\"netSS\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"migrationFeeWad\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__Custom\",\"inputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__CustomFeesDisabled\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__FactoryTokenBalanceTooLow\",\"inputs\":[{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"actual\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__IdenticalTokens\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__IncompatibleGeometry\",\"inputs\":[{\"name\":\"S\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"R\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"SS\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"T\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InitialLiquidityAlreadyLocked\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InitialQuoteBelowMinimum\",\"inputs\":[{\"name\":\"provided\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InsufficientFundsInProtocol\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InsufficientMigrationFee\",\"inputs\":[{\"name\":\"provided\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InsufficientOutputAmount\",\"inputs\":[{\"name\":\"amount\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InsufficientQuoteForPartialFill\",\"inputs\":[{\"name\":\"neededGrossWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"providedWei\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InsufficientTokenBalanceForLP\",\"inputs\":[{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"actual\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidBpsDenominator\",\"inputs\":[{\"name\":\"bpsDenominator\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidDecimals\",\"inputs\":[{\"name\":\"decimals\",\"type\":\"uint8\",\"internalType\":\"uint8\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidFeeParams\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidInitialRatio\",\"inputs\":[{\"name\":\"initialRatioBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"denominator\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidMigrationFeeNumerator\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidNativeAmount\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidTR\",\"inputs\":[{\"name\":\"T\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"R\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidTokenDelta\",\"inputs\":[{\"name\":\"tokenDelta\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"vTokenReserves\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidTradeFeeBpsNumerator\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidVirtualReservesForMigration\",\"inputs\":[{\"name\":\"vS\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"vT\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__InvalidVirtuals\",\"inputs\":[{\"name\":\"vS\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"vT\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"R\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__MigrationFeeTooHigh\",\"inputs\":[{\"name\":\"migrationFeeWad\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__NativeValueNotAllowed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__NetRaiseZero\",\"inputs\":[{\"name\":\"gross\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"feeBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__NotEnoughFunds\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__NotInitialized\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__PairCreatorDeployFailed\",\"inputs\":[{\"name\":\"salt\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__QuoteNotErc20\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__QuoteNotNative\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__SlippageExceeded\",\"inputs\":[{\"name\":\"required\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"actual\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__TradeExpired\",\"inputs\":[{\"name\":\"timestamp\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__TradeFeeTooHigh\",\"inputs\":[{\"name\":\"tradeFeeBps\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"denominator\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__TradeLocked\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__TransferFailed\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__UnauthorizedMigrator\",\"inputs\":[{\"name\":\"caller\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__UnknownFeePreset\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__UnknownPairCreatorToken\",\"inputs\":[{\"name\":\"creator\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__ZeroAddress\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"SmthTokenFactory__ZeroAmount\",\"inputs\":[]}]",
}

// SomethingCurveFactoryABI is the input ABI used to generate the binding from.
// Deprecated: Use SomethingCurveFactoryMetaData.ABI instead.
var SomethingCurveFactoryABI = SomethingCurveFactoryMetaData.ABI

// SomethingCurveFactory is an auto generated Go binding around an Ethereum contract.
type SomethingCurveFactory struct {
	SomethingCurveFactoryCaller     // Read-only binding to the contract
	SomethingCurveFactoryTransactor // Write-only binding to the contract
	SomethingCurveFactoryFilterer   // Log filterer for contract events
}

// SomethingCurveFactoryCaller is an auto generated read-only Go binding around an Ethereum contract.
type SomethingCurveFactoryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SomethingCurveFactoryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type SomethingCurveFactoryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SomethingCurveFactoryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type SomethingCurveFactoryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// SomethingCurveFactorySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type SomethingCurveFactorySession struct {
	Contract     *SomethingCurveFactory // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// SomethingCurveFactoryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type SomethingCurveFactoryCallerSession struct {
	Contract *SomethingCurveFactoryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// SomethingCurveFactoryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type SomethingCurveFactoryTransactorSession struct {
	Contract     *SomethingCurveFactoryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// SomethingCurveFactoryRaw is an auto generated low-level Go binding around an Ethereum contract.
type SomethingCurveFactoryRaw struct {
	Contract *SomethingCurveFactory // Generic contract binding to access the raw methods on
}

// SomethingCurveFactoryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type SomethingCurveFactoryCallerRaw struct {
	Contract *SomethingCurveFactoryCaller // Generic read-only contract binding to access the raw methods on
}

// SomethingCurveFactoryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type SomethingCurveFactoryTransactorRaw struct {
	Contract *SomethingCurveFactoryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewSomethingCurveFactory creates a new instance of SomethingCurveFactory, bound to a specific deployed contract.
func NewSomethingCurveFactory(address common.Address, backend bind.ContractBackend) (*SomethingCurveFactory, error) {
	contract, err := bindSomethingCurveFactory(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactory{SomethingCurveFactoryCaller: SomethingCurveFactoryCaller{contract: contract}, SomethingCurveFactoryTransactor: SomethingCurveFactoryTransactor{contract: contract}, SomethingCurveFactoryFilterer: SomethingCurveFactoryFilterer{contract: contract}}, nil
}

// NewSomethingCurveFactoryCaller creates a new read-only instance of SomethingCurveFactory, bound to a specific deployed contract.
func NewSomethingCurveFactoryCaller(address common.Address, caller bind.ContractCaller) (*SomethingCurveFactoryCaller, error) {
	contract, err := bindSomethingCurveFactory(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactoryCaller{contract: contract}, nil
}

// NewSomethingCurveFactoryTransactor creates a new write-only instance of SomethingCurveFactory, bound to a specific deployed contract.
func NewSomethingCurveFactoryTransactor(address common.Address, transactor bind.ContractTransactor) (*SomethingCurveFactoryTransactor, error) {
	contract, err := bindSomethingCurveFactory(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactoryTransactor{contract: contract}, nil
}

// NewSomethingCurveFactoryFilterer creates a new log filterer instance of SomethingCurveFactory, bound to a specific deployed contract.
func NewSomethingCurveFactoryFilterer(address common.Address, filterer bind.ContractFilterer) (*SomethingCurveFactoryFilterer, error) {
	contract, err := bindSomethingCurveFactory(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactoryFilterer{contract: contract}, nil
}

// bindSomethingCurveFactory binds a generic wrapper to an already deployed contract.
func bindSomethingCurveFactory(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := SomethingCurveFactoryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SomethingCurveFactory *SomethingCurveFactoryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SomethingCurveFactory.Contract.SomethingCurveFactoryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SomethingCurveFactory *SomethingCurveFactoryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SomethingCurveFactoryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SomethingCurveFactory *SomethingCurveFactoryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SomethingCurveFactoryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_SomethingCurveFactory *SomethingCurveFactoryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _SomethingCurveFactory.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTBPSDENOMINATOR is a free data retrieval call binding the contract method 0xc75a80cf.
//
// Solidity: function DEFAULT_BPS_DENOMINATOR() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) DEFAULTBPSDENOMINATOR(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "DEFAULT_BPS_DENOMINATOR")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DEFAULTBPSDENOMINATOR is a free data retrieval call binding the contract method 0xc75a80cf.
//
// Solidity: function DEFAULT_BPS_DENOMINATOR() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactorySession) DEFAULTBPSDENOMINATOR() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.DEFAULTBPSDENOMINATOR(&_SomethingCurveFactory.CallOpts)
}

// DEFAULTBPSDENOMINATOR is a free data retrieval call binding the contract method 0xc75a80cf.
//
// Solidity: function DEFAULT_BPS_DENOMINATOR() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) DEFAULTBPSDENOMINATOR() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.DEFAULTBPSDENOMINATOR(&_SomethingCurveFactory.CallOpts)
}

// PAIRCREATORSALTTYPEHASH is a free data retrieval call binding the contract method 0x2bfab705.
//
// Solidity: function PAIR_CREATOR_SALT_TYPEHASH() view returns(bytes32)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) PAIRCREATORSALTTYPEHASH(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "PAIR_CREATOR_SALT_TYPEHASH")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// PAIRCREATORSALTTYPEHASH is a free data retrieval call binding the contract method 0x2bfab705.
//
// Solidity: function PAIR_CREATOR_SALT_TYPEHASH() view returns(bytes32)
func (_SomethingCurveFactory *SomethingCurveFactorySession) PAIRCREATORSALTTYPEHASH() ([32]byte, error) {
	return _SomethingCurveFactory.Contract.PAIRCREATORSALTTYPEHASH(&_SomethingCurveFactory.CallOpts)
}

// PAIRCREATORSALTTYPEHASH is a free data retrieval call binding the contract method 0x2bfab705.
//
// Solidity: function PAIR_CREATOR_SALT_TYPEHASH() view returns(bytes32)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) PAIRCREATORSALTTYPEHASH() ([32]byte, error) {
	return _SomethingCurveFactory.Contract.PAIRCREATORSALTTYPEHASH(&_SomethingCurveFactory.CallOpts)
}

// TOKENDECIMALS is a free data retrieval call binding the contract method 0x5b7f415c.
//
// Solidity: function TOKEN_DECIMALS() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) TOKENDECIMALS(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "TOKEN_DECIMALS")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// TOKENDECIMALS is a free data retrieval call binding the contract method 0x5b7f415c.
//
// Solidity: function TOKEN_DECIMALS() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactorySession) TOKENDECIMALS() (uint8, error) {
	return _SomethingCurveFactory.Contract.TOKENDECIMALS(&_SomethingCurveFactory.CallOpts)
}

// TOKENDECIMALS is a free data retrieval call binding the contract method 0x5b7f415c.
//
// Solidity: function TOKEN_DECIMALS() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) TOKENDECIMALS() (uint8, error) {
	return _SomethingCurveFactory.Contract.TOKENDECIMALS(&_SomethingCurveFactory.CallOpts)
}

// TOTALSUPPLY is a free data retrieval call binding the contract method 0x902d55a5.
//
// Solidity: function TOTAL_SUPPLY() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) TOTALSUPPLY(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "TOTAL_SUPPLY")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TOTALSUPPLY is a free data retrieval call binding the contract method 0x902d55a5.
//
// Solidity: function TOTAL_SUPPLY() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactorySession) TOTALSUPPLY() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.TOTALSUPPLY(&_SomethingCurveFactory.CallOpts)
}

// TOTALSUPPLY is a free data retrieval call binding the contract method 0x902d55a5.
//
// Solidity: function TOTAL_SUPPLY() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) TOTALSUPPLY() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.TOTALSUPPLY(&_SomethingCurveFactory.CallOpts)
}

// WAD is a free data retrieval call binding the contract method 0x6a146024.
//
// Solidity: function WAD() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) WAD(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "WAD")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WAD is a free data retrieval call binding the contract method 0x6a146024.
//
// Solidity: function WAD() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactorySession) WAD() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.WAD(&_SomethingCurveFactory.CallOpts)
}

// WAD is a free data retrieval call binding the contract method 0x6a146024.
//
// Solidity: function WAD() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) WAD() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.WAD(&_SomethingCurveFactory.CallOpts)
}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) WETH(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "WETH")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) WETH() (common.Address, error) {
	return _SomethingCurveFactory.Contract.WETH(&_SomethingCurveFactory.CallOpts)
}

// WETH is a free data retrieval call binding the contract method 0xad5c4648.
//
// Solidity: function WETH() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) WETH() (common.Address, error) {
	return _SomethingCurveFactory.Contract.WETH(&_SomethingCurveFactory.CallOpts)
}

// AllowCustomFees is a free data retrieval call binding the contract method 0xa3c7634a.
//
// Solidity: function allowCustomFees() view returns(bool)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) AllowCustomFees(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "allowCustomFees")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// AllowCustomFees is a free data retrieval call binding the contract method 0xa3c7634a.
//
// Solidity: function allowCustomFees() view returns(bool)
func (_SomethingCurveFactory *SomethingCurveFactorySession) AllowCustomFees() (bool, error) {
	return _SomethingCurveFactory.Contract.AllowCustomFees(&_SomethingCurveFactory.CallOpts)
}

// AllowCustomFees is a free data retrieval call binding the contract method 0xa3c7634a.
//
// Solidity: function allowCustomFees() view returns(bool)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) AllowCustomFees() (bool, error) {
	return _SomethingCurveFactory.Contract.AllowCustomFees(&_SomethingCurveFactory.CallOpts)
}

// AllowedAssets is a free data retrieval call binding the contract method 0xa4c1cccb.
//
// Solidity: function allowedAssets(address ) view returns(bool approved, bool frozen, uint256 migrationFeeNumerator, uint256 tradeFeeBpsNumerator, uint256 minInitialQuoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) AllowedAssets(opts *bind.CallOpts, arg0 common.Address) (struct {
	Approved              bool
	Frozen                bool
	MigrationFeeNumerator *big.Int
	TradeFeeBpsNumerator  *big.Int
	MinInitialQuoteAmount *big.Int
}, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "allowedAssets", arg0)

	outstruct := new(struct {
		Approved              bool
		Frozen                bool
		MigrationFeeNumerator *big.Int
		TradeFeeBpsNumerator  *big.Int
		MinInitialQuoteAmount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Approved = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Frozen = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.MigrationFeeNumerator = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.TradeFeeBpsNumerator = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.MinInitialQuoteAmount = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// AllowedAssets is a free data retrieval call binding the contract method 0xa4c1cccb.
//
// Solidity: function allowedAssets(address ) view returns(bool approved, bool frozen, uint256 migrationFeeNumerator, uint256 tradeFeeBpsNumerator, uint256 minInitialQuoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactorySession) AllowedAssets(arg0 common.Address) (struct {
	Approved              bool
	Frozen                bool
	MigrationFeeNumerator *big.Int
	TradeFeeBpsNumerator  *big.Int
	MinInitialQuoteAmount *big.Int
}, error) {
	return _SomethingCurveFactory.Contract.AllowedAssets(&_SomethingCurveFactory.CallOpts, arg0)
}

// AllowedAssets is a free data retrieval call binding the contract method 0xa4c1cccb.
//
// Solidity: function allowedAssets(address ) view returns(bool approved, bool frozen, uint256 migrationFeeNumerator, uint256 tradeFeeBpsNumerator, uint256 minInitialQuoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) AllowedAssets(arg0 common.Address) (struct {
	Approved              bool
	Frozen                bool
	MigrationFeeNumerator *big.Int
	TradeFeeBpsNumerator  *big.Int
	MinInitialQuoteAmount *big.Int
}, error) {
	return _SomethingCurveFactory.Contract.AllowedAssets(&_SomethingCurveFactory.CallOpts, arg0)
}

// DefaultAssetConfig is a free data retrieval call binding the contract method 0x0b929058.
//
// Solidity: function defaultAssetConfig() view returns(bool approved, bool frozen, uint256 migrationFeeNumerator, uint256 tradeFeeBpsNumerator, uint256 minInitialQuoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) DefaultAssetConfig(opts *bind.CallOpts) (struct {
	Approved              bool
	Frozen                bool
	MigrationFeeNumerator *big.Int
	TradeFeeBpsNumerator  *big.Int
	MinInitialQuoteAmount *big.Int
}, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "defaultAssetConfig")

	outstruct := new(struct {
		Approved              bool
		Frozen                bool
		MigrationFeeNumerator *big.Int
		TradeFeeBpsNumerator  *big.Int
		MinInitialQuoteAmount *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Approved = *abi.ConvertType(out[0], new(bool)).(*bool)
	outstruct.Frozen = *abi.ConvertType(out[1], new(bool)).(*bool)
	outstruct.MigrationFeeNumerator = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.TradeFeeBpsNumerator = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.MinInitialQuoteAmount = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// DefaultAssetConfig is a free data retrieval call binding the contract method 0x0b929058.
//
// Solidity: function defaultAssetConfig() view returns(bool approved, bool frozen, uint256 migrationFeeNumerator, uint256 tradeFeeBpsNumerator, uint256 minInitialQuoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactorySession) DefaultAssetConfig() (struct {
	Approved              bool
	Frozen                bool
	MigrationFeeNumerator *big.Int
	TradeFeeBpsNumerator  *big.Int
	MinInitialQuoteAmount *big.Int
}, error) {
	return _SomethingCurveFactory.Contract.DefaultAssetConfig(&_SomethingCurveFactory.CallOpts)
}

// DefaultAssetConfig is a free data retrieval call binding the contract method 0x0b929058.
//
// Solidity: function defaultAssetConfig() view returns(bool approved, bool frozen, uint256 migrationFeeNumerator, uint256 tradeFeeBpsNumerator, uint256 minInitialQuoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) DefaultAssetConfig() (struct {
	Approved              bool
	Frozen                bool
	MigrationFeeNumerator *big.Int
	TradeFeeBpsNumerator  *big.Int
	MinInitialQuoteAmount *big.Int
}, error) {
	return _SomethingCurveFactory.Contract.DefaultAssetConfig(&_SomethingCurveFactory.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) Factory() (common.Address, error) {
	return _SomethingCurveFactory.Contract.Factory(&_SomethingCurveFactory.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) Factory() (common.Address, error) {
	return _SomethingCurveFactory.Contract.Factory(&_SomethingCurveFactory.CallOpts)
}

// IsInitialized is a free data retrieval call binding the contract method 0x392e53cd.
//
// Solidity: function isInitialized() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) IsInitialized(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "isInitialized")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// IsInitialized is a free data retrieval call binding the contract method 0x392e53cd.
//
// Solidity: function isInitialized() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactorySession) IsInitialized() (uint8, error) {
	return _SomethingCurveFactory.Contract.IsInitialized(&_SomethingCurveFactory.CallOpts)
}

// IsInitialized is a free data retrieval call binding the contract method 0x392e53cd.
//
// Solidity: function isInitialized() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) IsInitialized() (uint8, error) {
	return _SomethingCurveFactory.Contract.IsInitialized(&_SomethingCurveFactory.CallOpts)
}

// LiquidityLocker is a free data retrieval call binding the contract method 0x9759164a.
//
// Solidity: function liquidityLocker() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) LiquidityLocker(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "liquidityLocker")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LiquidityLocker is a free data retrieval call binding the contract method 0x9759164a.
//
// Solidity: function liquidityLocker() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) LiquidityLocker() (common.Address, error) {
	return _SomethingCurveFactory.Contract.LiquidityLocker(&_SomethingCurveFactory.CallOpts)
}

// LiquidityLocker is a free data retrieval call binding the contract method 0x9759164a.
//
// Solidity: function liquidityLocker() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) LiquidityLocker() (common.Address, error) {
	return _SomethingCurveFactory.Contract.LiquidityLocker(&_SomethingCurveFactory.CallOpts)
}

// MigrationAuthority is a free data retrieval call binding the contract method 0x993439f5.
//
// Solidity: function migrationAuthority() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) MigrationAuthority(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "migrationAuthority")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MigrationAuthority is a free data retrieval call binding the contract method 0x993439f5.
//
// Solidity: function migrationAuthority() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) MigrationAuthority() (common.Address, error) {
	return _SomethingCurveFactory.Contract.MigrationAuthority(&_SomethingCurveFactory.CallOpts)
}

// MigrationAuthority is a free data retrieval call binding the contract method 0x993439f5.
//
// Solidity: function migrationAuthority() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) MigrationAuthority() (common.Address, error) {
	return _SomethingCurveFactory.Contract.MigrationAuthority(&_SomethingCurveFactory.CallOpts)
}

// MigrationAuthorityFee is a free data retrieval call binding the contract method 0xa0ff519a.
//
// Solidity: function migrationAuthorityFee() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) MigrationAuthorityFee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "migrationAuthorityFee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MigrationAuthorityFee is a free data retrieval call binding the contract method 0xa0ff519a.
//
// Solidity: function migrationAuthorityFee() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactorySession) MigrationAuthorityFee() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.MigrationAuthorityFee(&_SomethingCurveFactory.CallOpts)
}

// MigrationAuthorityFee is a free data retrieval call binding the contract method 0xa0ff519a.
//
// Solidity: function migrationAuthorityFee() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) MigrationAuthorityFee() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.MigrationAuthorityFee(&_SomethingCurveFactory.CallOpts)
}

// MigrationWallet is a free data retrieval call binding the contract method 0xe6ca9807.
//
// Solidity: function migrationWallet() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) MigrationWallet(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "migrationWallet")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MigrationWallet is a free data retrieval call binding the contract method 0xe6ca9807.
//
// Solidity: function migrationWallet() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) MigrationWallet() (common.Address, error) {
	return _SomethingCurveFactory.Contract.MigrationWallet(&_SomethingCurveFactory.CallOpts)
}

// MigrationWallet is a free data retrieval call binding the contract method 0xe6ca9807.
//
// Solidity: function migrationWallet() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) MigrationWallet() (common.Address, error) {
	return _SomethingCurveFactory.Contract.MigrationWallet(&_SomethingCurveFactory.CallOpts)
}

// MinInitialQuoteNative is a free data retrieval call binding the contract method 0xec6300d1.
//
// Solidity: function minInitialQuoteNative() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) MinInitialQuoteNative(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "minInitialQuoteNative")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinInitialQuoteNative is a free data retrieval call binding the contract method 0xec6300d1.
//
// Solidity: function minInitialQuoteNative() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactorySession) MinInitialQuoteNative() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.MinInitialQuoteNative(&_SomethingCurveFactory.CallOpts)
}

// MinInitialQuoteNative is a free data retrieval call binding the contract method 0xec6300d1.
//
// Solidity: function minInitialQuoteNative() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) MinInitialQuoteNative() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.MinInitialQuoteNative(&_SomethingCurveFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) Owner() (common.Address, error) {
	return _SomethingCurveFactory.Contract.Owner(&_SomethingCurveFactory.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) Owner() (common.Address, error) {
	return _SomethingCurveFactory.Contract.Owner(&_SomethingCurveFactory.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SomethingCurveFactory *SomethingCurveFactorySession) Paused() (bool, error) {
	return _SomethingCurveFactory.Contract.Paused(&_SomethingCurveFactory.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) Paused() (bool, error) {
	return _SomethingCurveFactory.Contract.Paused(&_SomethingCurveFactory.CallOpts)
}

// PredictPairCreatorToken is a free data retrieval call binding the contract method 0x15c8f302.
//
// Solidity: function predictPairCreatorToken(address creator, uint256 nonce) view returns(address token)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) PredictPairCreatorToken(opts *bind.CallOpts, creator common.Address, nonce *big.Int) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "predictPairCreatorToken", creator, nonce)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PredictPairCreatorToken is a free data retrieval call binding the contract method 0x15c8f302.
//
// Solidity: function predictPairCreatorToken(address creator, uint256 nonce) view returns(address token)
func (_SomethingCurveFactory *SomethingCurveFactorySession) PredictPairCreatorToken(creator common.Address, nonce *big.Int) (common.Address, error) {
	return _SomethingCurveFactory.Contract.PredictPairCreatorToken(&_SomethingCurveFactory.CallOpts, creator, nonce)
}

// PredictPairCreatorToken is a free data retrieval call binding the contract method 0x15c8f302.
//
// Solidity: function predictPairCreatorToken(address creator, uint256 nonce) view returns(address token)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) PredictPairCreatorToken(creator common.Address, nonce *big.Int) (common.Address, error) {
	return _SomethingCurveFactory.Contract.PredictPairCreatorToken(&_SomethingCurveFactory.CallOpts, creator, nonce)
}

// QuoteBuy is a free data retrieval call binding the contract method 0x0d7a94f6.
//
// Solidity: function quoteBuy(address _token, uint256 quoteGrossIn) view returns(uint256 tokensOut, uint256 quoteGrossUsed, uint256 quoteRefund, uint256 feeCollected)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) QuoteBuy(opts *bind.CallOpts, _token common.Address, quoteGrossIn *big.Int) (struct {
	TokensOut      *big.Int
	QuoteGrossUsed *big.Int
	QuoteRefund    *big.Int
	FeeCollected   *big.Int
}, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "quoteBuy", _token, quoteGrossIn)

	outstruct := new(struct {
		TokensOut      *big.Int
		QuoteGrossUsed *big.Int
		QuoteRefund    *big.Int
		FeeCollected   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TokensOut = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.QuoteGrossUsed = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.QuoteRefund = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.FeeCollected = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuoteBuy is a free data retrieval call binding the contract method 0x0d7a94f6.
//
// Solidity: function quoteBuy(address _token, uint256 quoteGrossIn) view returns(uint256 tokensOut, uint256 quoteGrossUsed, uint256 quoteRefund, uint256 feeCollected)
func (_SomethingCurveFactory *SomethingCurveFactorySession) QuoteBuy(_token common.Address, quoteGrossIn *big.Int) (struct {
	TokensOut      *big.Int
	QuoteGrossUsed *big.Int
	QuoteRefund    *big.Int
	FeeCollected   *big.Int
}, error) {
	return _SomethingCurveFactory.Contract.QuoteBuy(&_SomethingCurveFactory.CallOpts, _token, quoteGrossIn)
}

// QuoteBuy is a free data retrieval call binding the contract method 0x0d7a94f6.
//
// Solidity: function quoteBuy(address _token, uint256 quoteGrossIn) view returns(uint256 tokensOut, uint256 quoteGrossUsed, uint256 quoteRefund, uint256 feeCollected)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) QuoteBuy(_token common.Address, quoteGrossIn *big.Int) (struct {
	TokensOut      *big.Int
	QuoteGrossUsed *big.Int
	QuoteRefund    *big.Int
	FeeCollected   *big.Int
}, error) {
	return _SomethingCurveFactory.Contract.QuoteBuy(&_SomethingCurveFactory.CallOpts, _token, quoteGrossIn)
}

// QuoteSell is a free data retrieval call binding the contract method 0xd98b2f5c.
//
// Solidity: function quoteSell(address _token, uint256 tokenAmount) view returns(uint256 quoteNetOut, uint256 quoteGrossOut, uint256 feeCollected)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) QuoteSell(opts *bind.CallOpts, _token common.Address, tokenAmount *big.Int) (struct {
	QuoteNetOut   *big.Int
	QuoteGrossOut *big.Int
	FeeCollected  *big.Int
}, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "quoteSell", _token, tokenAmount)

	outstruct := new(struct {
		QuoteNetOut   *big.Int
		QuoteGrossOut *big.Int
		FeeCollected  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.QuoteNetOut = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.QuoteGrossOut = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.FeeCollected = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuoteSell is a free data retrieval call binding the contract method 0xd98b2f5c.
//
// Solidity: function quoteSell(address _token, uint256 tokenAmount) view returns(uint256 quoteNetOut, uint256 quoteGrossOut, uint256 feeCollected)
func (_SomethingCurveFactory *SomethingCurveFactorySession) QuoteSell(_token common.Address, tokenAmount *big.Int) (struct {
	QuoteNetOut   *big.Int
	QuoteGrossOut *big.Int
	FeeCollected  *big.Int
}, error) {
	return _SomethingCurveFactory.Contract.QuoteSell(&_SomethingCurveFactory.CallOpts, _token, tokenAmount)
}

// QuoteSell is a free data retrieval call binding the contract method 0xd98b2f5c.
//
// Solidity: function quoteSell(address _token, uint256 tokenAmount) view returns(uint256 quoteNetOut, uint256 quoteGrossOut, uint256 feeCollected)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) QuoteSell(_token common.Address, tokenAmount *big.Int) (struct {
	QuoteNetOut   *big.Int
	QuoteGrossOut *big.Int
	FeeCollected  *big.Int
}, error) {
	return _SomethingCurveFactory.Contract.QuoteSell(&_SomethingCurveFactory.CallOpts, _token, tokenAmount)
}

// ReferralTradeFeeNumerator is a free data retrieval call binding the contract method 0xdfb0d6f1.
//
// Solidity: function referralTradeFeeNumerator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) ReferralTradeFeeNumerator(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "referralTradeFeeNumerator")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ReferralTradeFeeNumerator is a free data retrieval call binding the contract method 0xdfb0d6f1.
//
// Solidity: function referralTradeFeeNumerator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactorySession) ReferralTradeFeeNumerator() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.ReferralTradeFeeNumerator(&_SomethingCurveFactory.CallOpts)
}

// ReferralTradeFeeNumerator is a free data retrieval call binding the contract method 0xdfb0d6f1.
//
// Solidity: function referralTradeFeeNumerator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) ReferralTradeFeeNumerator() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.ReferralTradeFeeNumerator(&_SomethingCurveFactory.CallOpts)
}

// ReferralWallet is a free data retrieval call binding the contract method 0xe1f14874.
//
// Solidity: function referralWallet() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) ReferralWallet(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "referralWallet")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ReferralWallet is a free data retrieval call binding the contract method 0xe1f14874.
//
// Solidity: function referralWallet() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) ReferralWallet() (common.Address, error) {
	return _SomethingCurveFactory.Contract.ReferralWallet(&_SomethingCurveFactory.CallOpts)
}

// ReferralWallet is a free data retrieval call binding the contract method 0xe1f14874.
//
// Solidity: function referralWallet() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) ReferralWallet() (common.Address, error) {
	return _SomethingCurveFactory.Contract.ReferralWallet(&_SomethingCurveFactory.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) Router(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "router")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) Router() (common.Address, error) {
	return _SomethingCurveFactory.Contract.Router(&_SomethingCurveFactory.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) Router() (common.Address, error) {
	return _SomethingCurveFactory.Contract.Router(&_SomethingCurveFactory.CallOpts)
}

// TokenDecimals is a free data retrieval call binding the contract method 0x3b97e856.
//
// Solidity: function tokenDecimals() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) TokenDecimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "tokenDecimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// TokenDecimals is a free data retrieval call binding the contract method 0x3b97e856.
//
// Solidity: function tokenDecimals() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactorySession) TokenDecimals() (uint8, error) {
	return _SomethingCurveFactory.Contract.TokenDecimals(&_SomethingCurveFactory.CallOpts)
}

// TokenDecimals is a free data retrieval call binding the contract method 0x3b97e856.
//
// Solidity: function tokenDecimals() view returns(uint8)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) TokenDecimals() (uint8, error) {
	return _SomethingCurveFactory.Contract.TokenDecimals(&_SomethingCurveFactory.CallOpts)
}

// TokenImplementation is a free data retrieval call binding the contract method 0x2f3a3d5d.
//
// Solidity: function tokenImplementation() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) TokenImplementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "tokenImplementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenImplementation is a free data retrieval call binding the contract method 0x2f3a3d5d.
//
// Solidity: function tokenImplementation() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) TokenImplementation() (common.Address, error) {
	return _SomethingCurveFactory.Contract.TokenImplementation(&_SomethingCurveFactory.CallOpts)
}

// TokenImplementation is a free data retrieval call binding the contract method 0x2f3a3d5d.
//
// Solidity: function tokenImplementation() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) TokenImplementation() (common.Address, error) {
	return _SomethingCurveFactory.Contract.TokenImplementation(&_SomethingCurveFactory.CallOpts)
}

// TokenInfo is a free data retrieval call binding the contract method 0xf5dab711.
//
// Solidity: function tokenInfo(address token) view returns((address,address,address,address,string,string,string,uint256,uint256,uint256,bytes32,uint8,bool,bytes32,((uint24,uint256,uint256),bool),uint256,uint256,uint256,uint256,uint256,uint256,bool,bool,bool,bool,address,address,(bool,bool,uint256,uint256,uint256)))
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) TokenInfo(opts *bind.CallOpts, token common.Address) (ISmthTokenFactoryTokenInfo, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "tokenInfo", token)

	if err != nil {
		return *new(ISmthTokenFactoryTokenInfo), err
	}

	out0 := *abi.ConvertType(out[0], new(ISmthTokenFactoryTokenInfo)).(*ISmthTokenFactoryTokenInfo)

	return out0, err

}

// TokenInfo is a free data retrieval call binding the contract method 0xf5dab711.
//
// Solidity: function tokenInfo(address token) view returns((address,address,address,address,string,string,string,uint256,uint256,uint256,bytes32,uint8,bool,bytes32,((uint24,uint256,uint256),bool),uint256,uint256,uint256,uint256,uint256,uint256,bool,bool,bool,bool,address,address,(bool,bool,uint256,uint256,uint256)))
func (_SomethingCurveFactory *SomethingCurveFactorySession) TokenInfo(token common.Address) (ISmthTokenFactoryTokenInfo, error) {
	return _SomethingCurveFactory.Contract.TokenInfo(&_SomethingCurveFactory.CallOpts, token)
}

// TokenInfo is a free data retrieval call binding the contract method 0xf5dab711.
//
// Solidity: function tokenInfo(address token) view returns((address,address,address,address,string,string,string,uint256,uint256,uint256,bytes32,uint8,bool,bytes32,((uint24,uint256,uint256),bool),uint256,uint256,uint256,uint256,uint256,uint256,bool,bool,bool,bool,address,address,(bool,bool,uint256,uint256,uint256)))
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) TokenInfo(token common.Address) (ISmthTokenFactoryTokenInfo, error) {
	return _SomethingCurveFactory.Contract.TokenInfo(&_SomethingCurveFactory.CallOpts, token)
}

// TokenTemplateHash is a free data retrieval call binding the contract method 0x168b3ea7.
//
// Solidity: function tokenTemplateHash() view returns(bytes32)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) TokenTemplateHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "tokenTemplateHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// TokenTemplateHash is a free data retrieval call binding the contract method 0x168b3ea7.
//
// Solidity: function tokenTemplateHash() view returns(bytes32)
func (_SomethingCurveFactory *SomethingCurveFactorySession) TokenTemplateHash() ([32]byte, error) {
	return _SomethingCurveFactory.Contract.TokenTemplateHash(&_SomethingCurveFactory.CallOpts)
}

// TokenTemplateHash is a free data retrieval call binding the contract method 0x168b3ea7.
//
// Solidity: function tokenTemplateHash() view returns(bytes32)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) TokenTemplateHash() ([32]byte, error) {
	return _SomethingCurveFactory.Contract.TokenTemplateHash(&_SomethingCurveFactory.CallOpts)
}

// TradeFeeSplitDenominator is a free data retrieval call binding the contract method 0xb6a1417a.
//
// Solidity: function tradeFeeSplitDenominator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) TradeFeeSplitDenominator(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "tradeFeeSplitDenominator")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TradeFeeSplitDenominator is a free data retrieval call binding the contract method 0xb6a1417a.
//
// Solidity: function tradeFeeSplitDenominator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactorySession) TradeFeeSplitDenominator() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.TradeFeeSplitDenominator(&_SomethingCurveFactory.CallOpts)
}

// TradeFeeSplitDenominator is a free data retrieval call binding the contract method 0xb6a1417a.
//
// Solidity: function tradeFeeSplitDenominator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) TradeFeeSplitDenominator() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.TradeFeeSplitDenominator(&_SomethingCurveFactory.CallOpts)
}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) Treasury(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "treasury")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactorySession) Treasury() (common.Address, error) {
	return _SomethingCurveFactory.Contract.Treasury(&_SomethingCurveFactory.CallOpts)
}

// Treasury is a free data retrieval call binding the contract method 0x61d027b3.
//
// Solidity: function treasury() view returns(address)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) Treasury() (common.Address, error) {
	return _SomethingCurveFactory.Contract.Treasury(&_SomethingCurveFactory.CallOpts)
}

// TreasuryTradeFeeNumerator is a free data retrieval call binding the contract method 0xfdc0b643.
//
// Solidity: function treasuryTradeFeeNumerator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCaller) TreasuryTradeFeeNumerator(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _SomethingCurveFactory.contract.Call(opts, &out, "treasuryTradeFeeNumerator")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TreasuryTradeFeeNumerator is a free data retrieval call binding the contract method 0xfdc0b643.
//
// Solidity: function treasuryTradeFeeNumerator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactorySession) TreasuryTradeFeeNumerator() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.TreasuryTradeFeeNumerator(&_SomethingCurveFactory.CallOpts)
}

// TreasuryTradeFeeNumerator is a free data retrieval call binding the contract method 0xfdc0b643.
//
// Solidity: function treasuryTradeFeeNumerator() view returns(uint256)
func (_SomethingCurveFactory *SomethingCurveFactoryCallerSession) TreasuryTradeFeeNumerator() (*big.Int, error) {
	return _SomethingCurveFactory.Contract.TreasuryTradeFeeNumerator(&_SomethingCurveFactory.CallOpts)
}

// ApproveAsset is a paid mutator transaction binding the contract method 0x98a60e3b.
//
// Solidity: function approveAsset(address asset, (bool,bool,uint256,uint256,uint256) cfg) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) ApproveAsset(opts *bind.TransactOpts, asset common.Address, cfg ISmthCurveConfigAssetConfig) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "approveAsset", asset, cfg)
}

// ApproveAsset is a paid mutator transaction binding the contract method 0x98a60e3b.
//
// Solidity: function approveAsset(address asset, (bool,bool,uint256,uint256,uint256) cfg) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) ApproveAsset(asset common.Address, cfg ISmthCurveConfigAssetConfig) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.ApproveAsset(&_SomethingCurveFactory.TransactOpts, asset, cfg)
}

// ApproveAsset is a paid mutator transaction binding the contract method 0x98a60e3b.
//
// Solidity: function approveAsset(address asset, (bool,bool,uint256,uint256,uint256) cfg) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) ApproveAsset(asset common.Address, cfg ISmthCurveConfigAssetConfig) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.ApproveAsset(&_SomethingCurveFactory.TransactOpts, asset, cfg)
}

// BuyToken is a paid mutator transaction binding the contract method 0x6432a364.
//
// Solidity: function buyToken(address _token, uint256 quoteAmountIn, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) BuyToken(opts *bind.TransactOpts, _token common.Address, quoteAmountIn *big.Int, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "buyToken", _token, quoteAmountIn, minTokensOut, deadline)
}

// BuyToken is a paid mutator transaction binding the contract method 0x6432a364.
//
// Solidity: function buyToken(address _token, uint256 quoteAmountIn, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) BuyToken(_token common.Address, quoteAmountIn *big.Int, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.BuyToken(&_SomethingCurveFactory.TransactOpts, _token, quoteAmountIn, minTokensOut, deadline)
}

// BuyToken is a paid mutator transaction binding the contract method 0x6432a364.
//
// Solidity: function buyToken(address _token, uint256 quoteAmountIn, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) BuyToken(_token common.Address, quoteAmountIn *big.Int, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.BuyToken(&_SomethingCurveFactory.TransactOpts, _token, quoteAmountIn, minTokensOut, deadline)
}

// BuyWithNative is a paid mutator transaction binding the contract method 0xc867c1a7.
//
// Solidity: function buyWithNative(address _token, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) BuyWithNative(opts *bind.TransactOpts, _token common.Address, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "buyWithNative", _token, minTokensOut, deadline)
}

// BuyWithNative is a paid mutator transaction binding the contract method 0xc867c1a7.
//
// Solidity: function buyWithNative(address _token, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) BuyWithNative(_token common.Address, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.BuyWithNative(&_SomethingCurveFactory.TransactOpts, _token, minTokensOut, deadline)
}

// BuyWithNative is a paid mutator transaction binding the contract method 0xc867c1a7.
//
// Solidity: function buyWithNative(address _token, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) BuyWithNative(_token common.Address, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.BuyWithNative(&_SomethingCurveFactory.TransactOpts, _token, minTokensOut, deadline)
}

// BuyWithQuote is a paid mutator transaction binding the contract method 0x9cfe469c.
//
// Solidity: function buyWithQuote(address _token, uint256 quoteGrossAmount, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) BuyWithQuote(opts *bind.TransactOpts, _token common.Address, quoteGrossAmount *big.Int, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "buyWithQuote", _token, quoteGrossAmount, minTokensOut, deadline)
}

// BuyWithQuote is a paid mutator transaction binding the contract method 0x9cfe469c.
//
// Solidity: function buyWithQuote(address _token, uint256 quoteGrossAmount, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) BuyWithQuote(_token common.Address, quoteGrossAmount *big.Int, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.BuyWithQuote(&_SomethingCurveFactory.TransactOpts, _token, quoteGrossAmount, minTokensOut, deadline)
}

// BuyWithQuote is a paid mutator transaction binding the contract method 0x9cfe469c.
//
// Solidity: function buyWithQuote(address _token, uint256 quoteGrossAmount, uint256 minTokensOut, uint256 deadline) payable returns(uint256 tokensOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) BuyWithQuote(_token common.Address, quoteGrossAmount *big.Int, minTokensOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.BuyWithQuote(&_SomethingCurveFactory.TransactOpts, _token, quoteGrossAmount, minTokensOut, deadline)
}

// FinalizeAndMigrate is a paid mutator transaction binding the contract method 0x32aa5de9.
//
// Solidity: function finalizeAndMigrate(address token_, (address,address,address,address,uint256,uint256,uint256,bytes) tokenAuthorization, address feeClaimer2) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) FinalizeAndMigrate(opts *bind.TransactOpts, token_ common.Address, tokenAuthorization SomePPAccessRegistryPairCreatorAuthorization, feeClaimer2 common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "finalizeAndMigrate", token_, tokenAuthorization, feeClaimer2)
}

// FinalizeAndMigrate is a paid mutator transaction binding the contract method 0x32aa5de9.
//
// Solidity: function finalizeAndMigrate(address token_, (address,address,address,address,uint256,uint256,uint256,bytes) tokenAuthorization, address feeClaimer2) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) FinalizeAndMigrate(token_ common.Address, tokenAuthorization SomePPAccessRegistryPairCreatorAuthorization, feeClaimer2 common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.FinalizeAndMigrate(&_SomethingCurveFactory.TransactOpts, token_, tokenAuthorization, feeClaimer2)
}

// FinalizeAndMigrate is a paid mutator transaction binding the contract method 0x32aa5de9.
//
// Solidity: function finalizeAndMigrate(address token_, (address,address,address,address,uint256,uint256,uint256,bytes) tokenAuthorization, address feeClaimer2) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) FinalizeAndMigrate(token_ common.Address, tokenAuthorization SomePPAccessRegistryPairCreatorAuthorization, feeClaimer2 common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.FinalizeAndMigrate(&_SomethingCurveFactory.TransactOpts, token_, tokenAuthorization, feeClaimer2)
}

// FreezeApproval is a paid mutator transaction binding the contract method 0xa27dba4c.
//
// Solidity: function freeze_approval(address asset) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) FreezeApproval(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "freeze_approval", asset)
}

// FreezeApproval is a paid mutator transaction binding the contract method 0xa27dba4c.
//
// Solidity: function freeze_approval(address asset) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) FreezeApproval(asset common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.FreezeApproval(&_SomethingCurveFactory.TransactOpts, asset)
}

// FreezeApproval is a paid mutator transaction binding the contract method 0xa27dba4c.
//
// Solidity: function freeze_approval(address asset) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) FreezeApproval(asset common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.FreezeApproval(&_SomethingCurveFactory.TransactOpts, asset)
}

// LaunchToken is a paid mutator transaction binding the contract method 0xcac2d04a.
//
// Solidity: function launchToken(string name_, string symbol_, string uri_, uint256 initialAmmQuoteAmount_, uint256 initialRatio_, address quoteAsset_, uint8 feePercent_) payable returns(address tokenAddress)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) LaunchToken(opts *bind.TransactOpts, name_ string, symbol_ string, uri_ string, initialAmmQuoteAmount_ *big.Int, initialRatio_ *big.Int, quoteAsset_ common.Address, feePercent_ uint8) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "launchToken", name_, symbol_, uri_, initialAmmQuoteAmount_, initialRatio_, quoteAsset_, feePercent_)
}

// LaunchToken is a paid mutator transaction binding the contract method 0xcac2d04a.
//
// Solidity: function launchToken(string name_, string symbol_, string uri_, uint256 initialAmmQuoteAmount_, uint256 initialRatio_, address quoteAsset_, uint8 feePercent_) payable returns(address tokenAddress)
func (_SomethingCurveFactory *SomethingCurveFactorySession) LaunchToken(name_ string, symbol_ string, uri_ string, initialAmmQuoteAmount_ *big.Int, initialRatio_ *big.Int, quoteAsset_ common.Address, feePercent_ uint8) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.LaunchToken(&_SomethingCurveFactory.TransactOpts, name_, symbol_, uri_, initialAmmQuoteAmount_, initialRatio_, quoteAsset_, feePercent_)
}

// LaunchToken is a paid mutator transaction binding the contract method 0xcac2d04a.
//
// Solidity: function launchToken(string name_, string symbol_, string uri_, uint256 initialAmmQuoteAmount_, uint256 initialRatio_, address quoteAsset_, uint8 feePercent_) payable returns(address tokenAddress)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) LaunchToken(name_ string, symbol_ string, uri_ string, initialAmmQuoteAmount_ *big.Int, initialRatio_ *big.Int, quoteAsset_ common.Address, feePercent_ uint8) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.LaunchToken(&_SomethingCurveFactory.TransactOpts, name_, symbol_, uri_, initialAmmQuoteAmount_, initialRatio_, quoteAsset_, feePercent_)
}

// LaunchTokenWithCustomFees is a paid mutator transaction binding the contract method 0x807d3641.
//
// Solidity: function launchTokenWithCustomFees(string name_, string symbol_, string uri_, uint256 initialAmmQuoteAmount_, uint256 initialRatio_, address quoteAsset_, ((uint24,uint256,uint256),bool) feeParams_) payable returns(address tokenAddress)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) LaunchTokenWithCustomFees(opts *bind.TransactOpts, name_ string, symbol_ string, uri_ string, initialAmmQuoteAmount_ *big.Int, initialRatio_ *big.Int, quoteAsset_ common.Address, feeParams_ IFeeControllerFeeParams) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "launchTokenWithCustomFees", name_, symbol_, uri_, initialAmmQuoteAmount_, initialRatio_, quoteAsset_, feeParams_)
}

// LaunchTokenWithCustomFees is a paid mutator transaction binding the contract method 0x807d3641.
//
// Solidity: function launchTokenWithCustomFees(string name_, string symbol_, string uri_, uint256 initialAmmQuoteAmount_, uint256 initialRatio_, address quoteAsset_, ((uint24,uint256,uint256),bool) feeParams_) payable returns(address tokenAddress)
func (_SomethingCurveFactory *SomethingCurveFactorySession) LaunchTokenWithCustomFees(name_ string, symbol_ string, uri_ string, initialAmmQuoteAmount_ *big.Int, initialRatio_ *big.Int, quoteAsset_ common.Address, feeParams_ IFeeControllerFeeParams) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.LaunchTokenWithCustomFees(&_SomethingCurveFactory.TransactOpts, name_, symbol_, uri_, initialAmmQuoteAmount_, initialRatio_, quoteAsset_, feeParams_)
}

// LaunchTokenWithCustomFees is a paid mutator transaction binding the contract method 0x807d3641.
//
// Solidity: function launchTokenWithCustomFees(string name_, string symbol_, string uri_, uint256 initialAmmQuoteAmount_, uint256 initialRatio_, address quoteAsset_, ((uint24,uint256,uint256),bool) feeParams_) payable returns(address tokenAddress)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) LaunchTokenWithCustomFees(name_ string, symbol_ string, uri_ string, initialAmmQuoteAmount_ *big.Int, initialRatio_ *big.Int, quoteAsset_ common.Address, feeParams_ IFeeControllerFeeParams) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.LaunchTokenWithCustomFees(&_SomethingCurveFactory.TransactOpts, name_, symbol_, uri_, initialAmmQuoteAmount_, initialRatio_, quoteAsset_, feeParams_)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) Pause() (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.Pause(&_SomethingCurveFactory.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) Pause() (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.Pause(&_SomethingCurveFactory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) RenounceOwnership() (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.RenounceOwnership(&_SomethingCurveFactory.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.RenounceOwnership(&_SomethingCurveFactory.TransactOpts)
}

// RevokeFreezeApproval is a paid mutator transaction binding the contract method 0xe9abef8b.
//
// Solidity: function revoke_freeze_approval(address asset) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) RevokeFreezeApproval(opts *bind.TransactOpts, asset common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "revoke_freeze_approval", asset)
}

// RevokeFreezeApproval is a paid mutator transaction binding the contract method 0xe9abef8b.
//
// Solidity: function revoke_freeze_approval(address asset) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) RevokeFreezeApproval(asset common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.RevokeFreezeApproval(&_SomethingCurveFactory.TransactOpts, asset)
}

// RevokeFreezeApproval is a paid mutator transaction binding the contract method 0xe9abef8b.
//
// Solidity: function revoke_freeze_approval(address asset) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) RevokeFreezeApproval(asset common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.RevokeFreezeApproval(&_SomethingCurveFactory.TransactOpts, asset)
}

// SellForNative is a paid mutator transaction binding the contract method 0x6b74faf6.
//
// Solidity: function sellForNative(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SellForNative(opts *bind.TransactOpts, _token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "sellForNative", _token, tokenAmount, minQuoteOut, deadline)
}

// SellForNative is a paid mutator transaction binding the contract method 0x6b74faf6.
//
// Solidity: function sellForNative(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) SellForNative(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellForNative(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline)
}

// SellForNative is a paid mutator transaction binding the contract method 0x6b74faf6.
//
// Solidity: function sellForNative(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SellForNative(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellForNative(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline)
}

// SellForNativeWithPermit is a paid mutator transaction binding the contract method 0x4caa566c.
//
// Solidity: function sellForNativeWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SellForNativeWithPermit(opts *bind.TransactOpts, _token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "sellForNativeWithPermit", _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SellForNativeWithPermit is a paid mutator transaction binding the contract method 0x4caa566c.
//
// Solidity: function sellForNativeWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) SellForNativeWithPermit(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellForNativeWithPermit(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SellForNativeWithPermit is a paid mutator transaction binding the contract method 0x4caa566c.
//
// Solidity: function sellForNativeWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SellForNativeWithPermit(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellForNativeWithPermit(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SellForQuote is a paid mutator transaction binding the contract method 0xaaf02894.
//
// Solidity: function sellForQuote(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) payable returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SellForQuote(opts *bind.TransactOpts, _token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "sellForQuote", _token, tokenAmount, minQuoteOut, deadline)
}

// SellForQuote is a paid mutator transaction binding the contract method 0xaaf02894.
//
// Solidity: function sellForQuote(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) payable returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) SellForQuote(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellForQuote(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline)
}

// SellForQuote is a paid mutator transaction binding the contract method 0xaaf02894.
//
// Solidity: function sellForQuote(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) payable returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SellForQuote(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellForQuote(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline)
}

// SellForQuoteWithPermit is a paid mutator transaction binding the contract method 0xadbb5dc2.
//
// Solidity: function sellForQuoteWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) payable returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SellForQuoteWithPermit(opts *bind.TransactOpts, _token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "sellForQuoteWithPermit", _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SellForQuoteWithPermit is a paid mutator transaction binding the contract method 0xadbb5dc2.
//
// Solidity: function sellForQuoteWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) payable returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) SellForQuoteWithPermit(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellForQuoteWithPermit(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SellForQuoteWithPermit is a paid mutator transaction binding the contract method 0xadbb5dc2.
//
// Solidity: function sellForQuoteWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) payable returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SellForQuoteWithPermit(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellForQuoteWithPermit(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SellToken is a paid mutator transaction binding the contract method 0x7584b99b.
//
// Solidity: function sellToken(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SellToken(opts *bind.TransactOpts, _token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "sellToken", _token, tokenAmount, minQuoteOut, deadline)
}

// SellToken is a paid mutator transaction binding the contract method 0x7584b99b.
//
// Solidity: function sellToken(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) SellToken(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellToken(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline)
}

// SellToken is a paid mutator transaction binding the contract method 0x7584b99b.
//
// Solidity: function sellToken(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SellToken(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellToken(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline)
}

// SellTokenWithPermit is a paid mutator transaction binding the contract method 0x0c09b2b4.
//
// Solidity: function sellTokenWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SellTokenWithPermit(opts *bind.TransactOpts, _token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "sellTokenWithPermit", _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SellTokenWithPermit is a paid mutator transaction binding the contract method 0x0c09b2b4.
//
// Solidity: function sellTokenWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactorySession) SellTokenWithPermit(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellTokenWithPermit(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SellTokenWithPermit is a paid mutator transaction binding the contract method 0x0c09b2b4.
//
// Solidity: function sellTokenWithPermit(address _token, uint256 tokenAmount, uint256 minQuoteOut, uint256 deadline, bytes signature) returns(uint256 netQuoteOut)
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SellTokenWithPermit(_token common.Address, tokenAmount *big.Int, minQuoteOut *big.Int, deadline *big.Int, signature []byte) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SellTokenWithPermit(&_SomethingCurveFactory.TransactOpts, _token, tokenAmount, minQuoteOut, deadline, signature)
}

// SetAllowCustomFees is a paid mutator transaction binding the contract method 0x019b049f.
//
// Solidity: function setAllowCustomFees(bool allowed) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetAllowCustomFees(opts *bind.TransactOpts, allowed bool) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setAllowCustomFees", allowed)
}

// SetAllowCustomFees is a paid mutator transaction binding the contract method 0x019b049f.
//
// Solidity: function setAllowCustomFees(bool allowed) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetAllowCustomFees(allowed bool) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetAllowCustomFees(&_SomethingCurveFactory.TransactOpts, allowed)
}

// SetAllowCustomFees is a paid mutator transaction binding the contract method 0x019b049f.
//
// Solidity: function setAllowCustomFees(bool allowed) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetAllowCustomFees(allowed bool) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetAllowCustomFees(&_SomethingCurveFactory.TransactOpts, allowed)
}

// SetConfig is a paid mutator transaction binding the contract method 0x9f94f376.
//
// Solidity: function setConfig(uint8 tokenDecimals_, address liquidityLocker_, address router_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetConfig(opts *bind.TransactOpts, tokenDecimals_ uint8, liquidityLocker_ common.Address, router_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setConfig", tokenDecimals_, liquidityLocker_, router_)
}

// SetConfig is a paid mutator transaction binding the contract method 0x9f94f376.
//
// Solidity: function setConfig(uint8 tokenDecimals_, address liquidityLocker_, address router_) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetConfig(tokenDecimals_ uint8, liquidityLocker_ common.Address, router_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetConfig(&_SomethingCurveFactory.TransactOpts, tokenDecimals_, liquidityLocker_, router_)
}

// SetConfig is a paid mutator transaction binding the contract method 0x9f94f376.
//
// Solidity: function setConfig(uint8 tokenDecimals_, address liquidityLocker_, address router_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetConfig(tokenDecimals_ uint8, liquidityLocker_ common.Address, router_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetConfig(&_SomethingCurveFactory.TransactOpts, tokenDecimals_, liquidityLocker_, router_)
}

// SetLiquidityLocker is a paid mutator transaction binding the contract method 0xb2094a10.
//
// Solidity: function setLiquidityLocker(address locker) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetLiquidityLocker(opts *bind.TransactOpts, locker common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setLiquidityLocker", locker)
}

// SetLiquidityLocker is a paid mutator transaction binding the contract method 0xb2094a10.
//
// Solidity: function setLiquidityLocker(address locker) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetLiquidityLocker(locker common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetLiquidityLocker(&_SomethingCurveFactory.TransactOpts, locker)
}

// SetLiquidityLocker is a paid mutator transaction binding the contract method 0xb2094a10.
//
// Solidity: function setLiquidityLocker(address locker) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetLiquidityLocker(locker common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetLiquidityLocker(&_SomethingCurveFactory.TransactOpts, locker)
}

// SetMigrationAuthority is a paid mutator transaction binding the contract method 0x1b94ba25.
//
// Solidity: function setMigrationAuthority(address migrationAuthority_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetMigrationAuthority(opts *bind.TransactOpts, migrationAuthority_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setMigrationAuthority", migrationAuthority_)
}

// SetMigrationAuthority is a paid mutator transaction binding the contract method 0x1b94ba25.
//
// Solidity: function setMigrationAuthority(address migrationAuthority_) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetMigrationAuthority(migrationAuthority_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetMigrationAuthority(&_SomethingCurveFactory.TransactOpts, migrationAuthority_)
}

// SetMigrationAuthority is a paid mutator transaction binding the contract method 0x1b94ba25.
//
// Solidity: function setMigrationAuthority(address migrationAuthority_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetMigrationAuthority(migrationAuthority_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetMigrationAuthority(&_SomethingCurveFactory.TransactOpts, migrationAuthority_)
}

// SetMigrationAuthorityFee is a paid mutator transaction binding the contract method 0x108e7b7f.
//
// Solidity: function setMigrationAuthorityFee(uint256 migrationAuthorityFee_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetMigrationAuthorityFee(opts *bind.TransactOpts, migrationAuthorityFee_ *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setMigrationAuthorityFee", migrationAuthorityFee_)
}

// SetMigrationAuthorityFee is a paid mutator transaction binding the contract method 0x108e7b7f.
//
// Solidity: function setMigrationAuthorityFee(uint256 migrationAuthorityFee_) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetMigrationAuthorityFee(migrationAuthorityFee_ *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetMigrationAuthorityFee(&_SomethingCurveFactory.TransactOpts, migrationAuthorityFee_)
}

// SetMigrationAuthorityFee is a paid mutator transaction binding the contract method 0x108e7b7f.
//
// Solidity: function setMigrationAuthorityFee(uint256 migrationAuthorityFee_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetMigrationAuthorityFee(migrationAuthorityFee_ *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetMigrationAuthorityFee(&_SomethingCurveFactory.TransactOpts, migrationAuthorityFee_)
}

// SetMigrationWallet is a paid mutator transaction binding the contract method 0x2a455592.
//
// Solidity: function setMigrationWallet(address migrationWallet_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetMigrationWallet(opts *bind.TransactOpts, migrationWallet_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setMigrationWallet", migrationWallet_)
}

// SetMigrationWallet is a paid mutator transaction binding the contract method 0x2a455592.
//
// Solidity: function setMigrationWallet(address migrationWallet_) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetMigrationWallet(migrationWallet_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetMigrationWallet(&_SomethingCurveFactory.TransactOpts, migrationWallet_)
}

// SetMigrationWallet is a paid mutator transaction binding the contract method 0x2a455592.
//
// Solidity: function setMigrationWallet(address migrationWallet_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetMigrationWallet(migrationWallet_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetMigrationWallet(&_SomethingCurveFactory.TransactOpts, migrationWallet_)
}

// SetMinInitialQuoteNative is a paid mutator transaction binding the contract method 0x55709de6.
//
// Solidity: function setMinInitialQuoteNative(uint256 amount) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetMinInitialQuoteNative(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setMinInitialQuoteNative", amount)
}

// SetMinInitialQuoteNative is a paid mutator transaction binding the contract method 0x55709de6.
//
// Solidity: function setMinInitialQuoteNative(uint256 amount) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetMinInitialQuoteNative(amount *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetMinInitialQuoteNative(&_SomethingCurveFactory.TransactOpts, amount)
}

// SetMinInitialQuoteNative is a paid mutator transaction binding the contract method 0x55709de6.
//
// Solidity: function setMinInitialQuoteNative(uint256 amount) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetMinInitialQuoteNative(amount *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetMinInitialQuoteNative(&_SomethingCurveFactory.TransactOpts, amount)
}

// SetReferralWallet is a paid mutator transaction binding the contract method 0xf77b8602.
//
// Solidity: function setReferralWallet(address referralWallet_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetReferralWallet(opts *bind.TransactOpts, referralWallet_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setReferralWallet", referralWallet_)
}

// SetReferralWallet is a paid mutator transaction binding the contract method 0xf77b8602.
//
// Solidity: function setReferralWallet(address referralWallet_) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetReferralWallet(referralWallet_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetReferralWallet(&_SomethingCurveFactory.TransactOpts, referralWallet_)
}

// SetReferralWallet is a paid mutator transaction binding the contract method 0xf77b8602.
//
// Solidity: function setReferralWallet(address referralWallet_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetReferralWallet(referralWallet_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetReferralWallet(&_SomethingCurveFactory.TransactOpts, referralWallet_)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address router_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetRouter(opts *bind.TransactOpts, router_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setRouter", router_)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address router_) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetRouter(router_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetRouter(&_SomethingCurveFactory.TransactOpts, router_)
}

// SetRouter is a paid mutator transaction binding the contract method 0xc0d78655.
//
// Solidity: function setRouter(address router_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetRouter(router_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetRouter(&_SomethingCurveFactory.TransactOpts, router_)
}

// SetTradeFeeSplit is a paid mutator transaction binding the contract method 0xb0fb8658.
//
// Solidity: function setTradeFeeSplit(uint256 denominator, uint256 treasuryNumerator, uint256 referralNumerator) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetTradeFeeSplit(opts *bind.TransactOpts, denominator *big.Int, treasuryNumerator *big.Int, referralNumerator *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setTradeFeeSplit", denominator, treasuryNumerator, referralNumerator)
}

// SetTradeFeeSplit is a paid mutator transaction binding the contract method 0xb0fb8658.
//
// Solidity: function setTradeFeeSplit(uint256 denominator, uint256 treasuryNumerator, uint256 referralNumerator) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetTradeFeeSplit(denominator *big.Int, treasuryNumerator *big.Int, referralNumerator *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetTradeFeeSplit(&_SomethingCurveFactory.TransactOpts, denominator, treasuryNumerator, referralNumerator)
}

// SetTradeFeeSplit is a paid mutator transaction binding the contract method 0xb0fb8658.
//
// Solidity: function setTradeFeeSplit(uint256 denominator, uint256 treasuryNumerator, uint256 referralNumerator) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetTradeFeeSplit(denominator *big.Int, treasuryNumerator *big.Int, referralNumerator *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetTradeFeeSplit(&_SomethingCurveFactory.TransactOpts, denominator, treasuryNumerator, referralNumerator)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address treasury_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SetTreasury(opts *bind.TransactOpts, treasury_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "setTreasury", treasury_)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address treasury_) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SetTreasury(treasury_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetTreasury(&_SomethingCurveFactory.TransactOpts, treasury_)
}

// SetTreasury is a paid mutator transaction binding the contract method 0xf0f44260.
//
// Solidity: function setTreasury(address treasury_) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SetTreasury(treasury_ common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SetTreasury(&_SomethingCurveFactory.TransactOpts, treasury_)
}

// SweepNative is a paid mutator transaction binding the contract method 0x9646f3ea.
//
// Solidity: function sweepNative(address to, uint256 amount) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) SweepNative(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "sweepNative", to, amount)
}

// SweepNative is a paid mutator transaction binding the contract method 0x9646f3ea.
//
// Solidity: function sweepNative(address to, uint256 amount) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) SweepNative(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SweepNative(&_SomethingCurveFactory.TransactOpts, to, amount)
}

// SweepNative is a paid mutator transaction binding the contract method 0x9646f3ea.
//
// Solidity: function sweepNative(address to, uint256 amount) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) SweepNative(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.SweepNative(&_SomethingCurveFactory.TransactOpts, to, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.TransferOwnership(&_SomethingCurveFactory.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.TransferOwnership(&_SomethingCurveFactory.TransactOpts, newOwner)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) Unpause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.Transact(opts, "unpause")
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) Unpause() (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.Unpause(&_SomethingCurveFactory.TransactOpts)
}

// Unpause is a paid mutator transaction binding the contract method 0x3f4ba83a.
//
// Solidity: function unpause() returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) Unpause() (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.Unpause(&_SomethingCurveFactory.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _SomethingCurveFactory.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SomethingCurveFactory *SomethingCurveFactorySession) Receive() (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.Receive(&_SomethingCurveFactory.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_SomethingCurveFactory *SomethingCurveFactoryTransactorSession) Receive() (*types.Transaction, error) {
	return _SomethingCurveFactory.Contract.Receive(&_SomethingCurveFactory.TransactOpts)
}

// SomethingCurveFactoryMinInitialQuoteNativeUpdatedIterator is returned from FilterMinInitialQuoteNativeUpdated and is used to iterate over the raw logs and unpacked data for MinInitialQuoteNativeUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryMinInitialQuoteNativeUpdatedIterator struct {
	Event *SomethingCurveFactoryMinInitialQuoteNativeUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactoryMinInitialQuoteNativeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactoryMinInitialQuoteNativeUpdated)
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
		it.Event = new(SomethingCurveFactoryMinInitialQuoteNativeUpdated)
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
func (it *SomethingCurveFactoryMinInitialQuoteNativeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactoryMinInitialQuoteNativeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactoryMinInitialQuoteNativeUpdated represents a MinInitialQuoteNativeUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryMinInitialQuoteNativeUpdated struct {
	PreviousAmount *big.Int
	NewAmount      *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterMinInitialQuoteNativeUpdated is a free log retrieval operation binding the contract event 0x644ce3192a8a36f75e73a7cba16fec77ef61f4150d1879df46ffe8a46736b98e.
//
// Solidity: event MinInitialQuoteNativeUpdated(uint256 previousAmount, uint256 newAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterMinInitialQuoteNativeUpdated(opts *bind.FilterOpts) (*SomethingCurveFactoryMinInitialQuoteNativeUpdatedIterator, error) {

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "MinInitialQuoteNativeUpdated")
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactoryMinInitialQuoteNativeUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "MinInitialQuoteNativeUpdated", logs: logs, sub: sub}, nil
}

// WatchMinInitialQuoteNativeUpdated is a free log subscription operation binding the contract event 0x644ce3192a8a36f75e73a7cba16fec77ef61f4150d1879df46ffe8a46736b98e.
//
// Solidity: event MinInitialQuoteNativeUpdated(uint256 previousAmount, uint256 newAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchMinInitialQuoteNativeUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactoryMinInitialQuoteNativeUpdated) (event.Subscription, error) {

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "MinInitialQuoteNativeUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactoryMinInitialQuoteNativeUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "MinInitialQuoteNativeUpdated", log); err != nil {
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

// ParseMinInitialQuoteNativeUpdated is a log parse operation binding the contract event 0x644ce3192a8a36f75e73a7cba16fec77ef61f4150d1879df46ffe8a46736b98e.
//
// Solidity: event MinInitialQuoteNativeUpdated(uint256 previousAmount, uint256 newAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseMinInitialQuoteNativeUpdated(log types.Log) (*SomethingCurveFactoryMinInitialQuoteNativeUpdated, error) {
	event := new(SomethingCurveFactoryMinInitialQuoteNativeUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "MinInitialQuoteNativeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactoryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryOwnershipTransferredIterator struct {
	Event *SomethingCurveFactoryOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactoryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactoryOwnershipTransferred)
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
		it.Event = new(SomethingCurveFactoryOwnershipTransferred)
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
func (it *SomethingCurveFactoryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactoryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactoryOwnershipTransferred represents a OwnershipTransferred event raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*SomethingCurveFactoryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactoryOwnershipTransferredIterator{contract: _SomethingCurveFactory.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactoryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactoryOwnershipTransferred)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseOwnershipTransferred(log types.Log) (*SomethingCurveFactoryOwnershipTransferred, error) {
	event := new(SomethingCurveFactoryOwnershipTransferred)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactoryPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryPausedIterator struct {
	Event *SomethingCurveFactoryPaused // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactoryPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactoryPaused)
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
		it.Event = new(SomethingCurveFactoryPaused)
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
func (it *SomethingCurveFactoryPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactoryPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactoryPaused represents a Paused event raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterPaused(opts *bind.FilterOpts) (*SomethingCurveFactoryPausedIterator, error) {

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactoryPausedIterator{contract: _SomethingCurveFactory.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactoryPaused) (event.Subscription, error) {

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactoryPaused)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "Paused", log); err != nil {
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
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParsePaused(log types.Log) (*SomethingCurveFactoryPaused, error) {
	event := new(SomethingCurveFactoryPaused)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdatedIterator is returned from FilterSmthTokenFactoryAllowCustomFeesUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryAllowCustomFeesUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated represents a SmthTokenFactoryAllowCustomFeesUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated struct {
	Allowed bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryAllowCustomFeesUpdated is a free log retrieval operation binding the contract event 0xb499093677b94b5bf79718fd142ea0fdce7451f402bf6877672ee0e8ef94e0f3.
//
// Solidity: event SmthTokenFactory__AllowCustomFeesUpdated(bool allowed)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryAllowCustomFeesUpdated(opts *bind.FilterOpts) (*SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdatedIterator, error) {

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__AllowCustomFeesUpdated")
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__AllowCustomFeesUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryAllowCustomFeesUpdated is a free log subscription operation binding the contract event 0xb499093677b94b5bf79718fd142ea0fdce7451f402bf6877672ee0e8ef94e0f3.
//
// Solidity: event SmthTokenFactory__AllowCustomFeesUpdated(bool allowed)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryAllowCustomFeesUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated) (event.Subscription, error) {

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__AllowCustomFeesUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__AllowCustomFeesUpdated", log); err != nil {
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

// ParseSmthTokenFactoryAllowCustomFeesUpdated is a log parse operation binding the contract event 0xb499093677b94b5bf79718fd142ea0fdce7451f402bf6877672ee0e8ef94e0f3.
//
// Solidity: event SmthTokenFactory__AllowCustomFeesUpdated(bool allowed)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryAllowCustomFeesUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryAllowCustomFeesUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__AllowCustomFeesUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryBuyIterator is returned from FilterSmthTokenFactoryBuy and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryBuy events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryBuyIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryBuy // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryBuyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryBuy)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryBuy)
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
func (it *SomethingCurveFactorySmthTokenFactoryBuyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryBuyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryBuy represents a SmthTokenFactoryBuy event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryBuy struct {
	Token         common.Address
	Buyer         common.Address
	Amount        *big.Int
	Cost          *big.Int
	VReserveQuote *big.Int
	VReserveToken *big.Int
	RReserveQuote *big.Int
	RReserveToken *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryBuy is a free log retrieval operation binding the contract event 0xf875d29f46be8ac73a78d3917fdb161f46b5faafe81e1b3a8e6fbbacae017436.
//
// Solidity: event SmthTokenFactory__Buy(address indexed token, address indexed buyer, uint256 amount, uint256 cost, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryBuy(opts *bind.FilterOpts, token []common.Address, buyer []common.Address) (*SomethingCurveFactorySmthTokenFactoryBuyIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var buyerRule []interface{}
	for _, buyerItem := range buyer {
		buyerRule = append(buyerRule, buyerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__Buy", tokenRule, buyerRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryBuyIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__Buy", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryBuy is a free log subscription operation binding the contract event 0xf875d29f46be8ac73a78d3917fdb161f46b5faafe81e1b3a8e6fbbacae017436.
//
// Solidity: event SmthTokenFactory__Buy(address indexed token, address indexed buyer, uint256 amount, uint256 cost, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryBuy(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryBuy, token []common.Address, buyer []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var buyerRule []interface{}
	for _, buyerItem := range buyer {
		buyerRule = append(buyerRule, buyerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__Buy", tokenRule, buyerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryBuy)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__Buy", log); err != nil {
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

// ParseSmthTokenFactoryBuy is a log parse operation binding the contract event 0xf875d29f46be8ac73a78d3917fdb161f46b5faafe81e1b3a8e6fbbacae017436.
//
// Solidity: event SmthTokenFactory__Buy(address indexed token, address indexed buyer, uint256 amount, uint256 cost, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryBuy(log types.Log) (*SomethingCurveFactorySmthTokenFactoryBuy, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryBuy)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__Buy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryCurveCompletedIterator is returned from FilterSmthTokenFactoryCurveCompleted and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryCurveCompleted events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryCurveCompletedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryCurveCompleted // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryCurveCompletedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryCurveCompleted)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryCurveCompleted)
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
func (it *SomethingCurveFactorySmthTokenFactoryCurveCompletedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryCurveCompletedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryCurveCompleted represents a SmthTokenFactoryCurveCompleted event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryCurveCompleted struct {
	Token         common.Address
	VReserveQuote *big.Int
	VReserveToken *big.Int
	RReserveQuote *big.Int
	RReserveToken *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryCurveCompleted is a free log retrieval operation binding the contract event 0x5a48c112090b087bd27375c1eb9ff5d4fe3b157c1be86f9afee4bb8b4af9786a.
//
// Solidity: event SmthTokenFactory__CurveCompleted(address indexed token, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryCurveCompleted(opts *bind.FilterOpts, token []common.Address) (*SomethingCurveFactorySmthTokenFactoryCurveCompletedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__CurveCompleted", tokenRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryCurveCompletedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__CurveCompleted", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryCurveCompleted is a free log subscription operation binding the contract event 0x5a48c112090b087bd27375c1eb9ff5d4fe3b157c1be86f9afee4bb8b4af9786a.
//
// Solidity: event SmthTokenFactory__CurveCompleted(address indexed token, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryCurveCompleted(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryCurveCompleted, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__CurveCompleted", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryCurveCompleted)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__CurveCompleted", log); err != nil {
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

// ParseSmthTokenFactoryCurveCompleted is a log parse operation binding the contract event 0x5a48c112090b087bd27375c1eb9ff5d4fe3b157c1be86f9afee4bb8b4af9786a.
//
// Solidity: event SmthTokenFactory__CurveCompleted(address indexed token, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryCurveCompleted(log types.Log) (*SomethingCurveFactorySmthTokenFactoryCurveCompleted, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryCurveCompleted)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__CurveCompleted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryLiquidityLockedIterator is returned from FilterSmthTokenFactoryLiquidityLocked and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryLiquidityLocked events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryLiquidityLockedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryLiquidityLocked // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityLockedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryLiquidityLocked)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryLiquidityLocked)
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
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityLockedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityLockedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryLiquidityLocked represents a SmthTokenFactoryLiquidityLocked event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryLiquidityLocked struct {
	Token           common.Address
	Pair            common.Address
	LockedLiquidity *big.Int
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryLiquidityLocked is a free log retrieval operation binding the contract event 0xed6e091cf8547c45e9ed4ecdf6e1ac060ea07385cc789abe958c08064434d40a.
//
// Solidity: event SmthTokenFactory__LiquidityLocked(address indexed token, address indexed pair, uint256 lockedLiquidity)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryLiquidityLocked(opts *bind.FilterOpts, token []common.Address, pair []common.Address) (*SomethingCurveFactorySmthTokenFactoryLiquidityLockedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var pairRule []interface{}
	for _, pairItem := range pair {
		pairRule = append(pairRule, pairItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__LiquidityLocked", tokenRule, pairRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryLiquidityLockedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__LiquidityLocked", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryLiquidityLocked is a free log subscription operation binding the contract event 0xed6e091cf8547c45e9ed4ecdf6e1ac060ea07385cc789abe958c08064434d40a.
//
// Solidity: event SmthTokenFactory__LiquidityLocked(address indexed token, address indexed pair, uint256 lockedLiquidity)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryLiquidityLocked(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryLiquidityLocked, token []common.Address, pair []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var pairRule []interface{}
	for _, pairItem := range pair {
		pairRule = append(pairRule, pairItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__LiquidityLocked", tokenRule, pairRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryLiquidityLocked)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__LiquidityLocked", log); err != nil {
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

// ParseSmthTokenFactoryLiquidityLocked is a log parse operation binding the contract event 0xed6e091cf8547c45e9ed4ecdf6e1ac060ea07385cc789abe958c08064434d40a.
//
// Solidity: event SmthTokenFactory__LiquidityLocked(address indexed token, address indexed pair, uint256 lockedLiquidity)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryLiquidityLocked(log types.Log) (*SomethingCurveFactorySmthTokenFactoryLiquidityLocked, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryLiquidityLocked)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__LiquidityLocked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdatedIterator is returned from FilterSmthTokenFactoryLiquidityLockerUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryLiquidityLockerUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated represents a SmthTokenFactoryLiquidityLockerUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated struct {
	Locker common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryLiquidityLockerUpdated is a free log retrieval operation binding the contract event 0xd69112e72c95de7d5b55545553dc4d212c23d430d10c7e964e0a554e8da914f5.
//
// Solidity: event SmthTokenFactory__LiquidityLockerUpdated(address indexed locker)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryLiquidityLockerUpdated(opts *bind.FilterOpts, locker []common.Address) (*SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdatedIterator, error) {

	var lockerRule []interface{}
	for _, lockerItem := range locker {
		lockerRule = append(lockerRule, lockerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__LiquidityLockerUpdated", lockerRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__LiquidityLockerUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryLiquidityLockerUpdated is a free log subscription operation binding the contract event 0xd69112e72c95de7d5b55545553dc4d212c23d430d10c7e964e0a554e8da914f5.
//
// Solidity: event SmthTokenFactory__LiquidityLockerUpdated(address indexed locker)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryLiquidityLockerUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated, locker []common.Address) (event.Subscription, error) {

	var lockerRule []interface{}
	for _, lockerItem := range locker {
		lockerRule = append(lockerRule, lockerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__LiquidityLockerUpdated", lockerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__LiquidityLockerUpdated", log); err != nil {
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

// ParseSmthTokenFactoryLiquidityLockerUpdated is a log parse operation binding the contract event 0xd69112e72c95de7d5b55545553dc4d212c23d430d10c7e964e0a554e8da914f5.
//
// Solidity: event SmthTokenFactory__LiquidityLockerUpdated(address indexed locker)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryLiquidityLockerUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryLiquidityLockerUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__LiquidityLockerUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryLiquidityMigratedIterator is returned from FilterSmthTokenFactoryLiquidityMigrated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryLiquidityMigrated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryLiquidityMigratedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryLiquidityMigrated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityMigratedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryLiquidityMigrated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryLiquidityMigrated)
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
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityMigratedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryLiquidityMigratedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryLiquidityMigrated represents a SmthTokenFactoryLiquidityMigrated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryLiquidityMigrated struct {
	Token       common.Address
	Pair        common.Address
	TokenAmount *big.Int
	QuoteAmount *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryLiquidityMigrated is a free log retrieval operation binding the contract event 0x0c1ca865a3b6866fd0e6874c80dc1d1316ee774d0623c038d8e38f199a34f8f9.
//
// Solidity: event SmthTokenFactory__LiquidityMigrated(address indexed token, address indexed pair, uint256 tokenAmount, uint256 quoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryLiquidityMigrated(opts *bind.FilterOpts, token []common.Address, pair []common.Address) (*SomethingCurveFactorySmthTokenFactoryLiquidityMigratedIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var pairRule []interface{}
	for _, pairItem := range pair {
		pairRule = append(pairRule, pairItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__LiquidityMigrated", tokenRule, pairRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryLiquidityMigratedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__LiquidityMigrated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryLiquidityMigrated is a free log subscription operation binding the contract event 0x0c1ca865a3b6866fd0e6874c80dc1d1316ee774d0623c038d8e38f199a34f8f9.
//
// Solidity: event SmthTokenFactory__LiquidityMigrated(address indexed token, address indexed pair, uint256 tokenAmount, uint256 quoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryLiquidityMigrated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryLiquidityMigrated, token []common.Address, pair []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var pairRule []interface{}
	for _, pairItem := range pair {
		pairRule = append(pairRule, pairItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__LiquidityMigrated", tokenRule, pairRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryLiquidityMigrated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__LiquidityMigrated", log); err != nil {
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

// ParseSmthTokenFactoryLiquidityMigrated is a log parse operation binding the contract event 0x0c1ca865a3b6866fd0e6874c80dc1d1316ee774d0623c038d8e38f199a34f8f9.
//
// Solidity: event SmthTokenFactory__LiquidityMigrated(address indexed token, address indexed pair, uint256 tokenAmount, uint256 quoteAmount)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryLiquidityMigrated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryLiquidityMigrated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryLiquidityMigrated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__LiquidityMigrated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdatedIterator is returned from FilterSmthTokenFactoryMigrationAuthorityFeeUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryMigrationAuthorityFeeUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated represents a SmthTokenFactoryMigrationAuthorityFeeUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated struct {
	MigrationAuthorityFee *big.Int
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryMigrationAuthorityFeeUpdated is a free log retrieval operation binding the contract event 0x45655e7151115e00432d5a62b07c882045bc6e8360bbfab8576a4bb2e308111e.
//
// Solidity: event SmthTokenFactory__MigrationAuthorityFeeUpdated(uint256 migrationAuthorityFee)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryMigrationAuthorityFeeUpdated(opts *bind.FilterOpts) (*SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdatedIterator, error) {

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__MigrationAuthorityFeeUpdated")
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__MigrationAuthorityFeeUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryMigrationAuthorityFeeUpdated is a free log subscription operation binding the contract event 0x45655e7151115e00432d5a62b07c882045bc6e8360bbfab8576a4bb2e308111e.
//
// Solidity: event SmthTokenFactory__MigrationAuthorityFeeUpdated(uint256 migrationAuthorityFee)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryMigrationAuthorityFeeUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated) (event.Subscription, error) {

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__MigrationAuthorityFeeUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__MigrationAuthorityFeeUpdated", log); err != nil {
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

// ParseSmthTokenFactoryMigrationAuthorityFeeUpdated is a log parse operation binding the contract event 0x45655e7151115e00432d5a62b07c882045bc6e8360bbfab8576a4bb2e308111e.
//
// Solidity: event SmthTokenFactory__MigrationAuthorityFeeUpdated(uint256 migrationAuthorityFee)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryMigrationAuthorityFeeUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryMigrationAuthorityFeeUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__MigrationAuthorityFeeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdatedIterator is returned from FilterSmthTokenFactoryMigrationAuthorityUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryMigrationAuthorityUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated represents a SmthTokenFactoryMigrationAuthorityUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated struct {
	MigrationAuthority common.Address
	Raw                types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryMigrationAuthorityUpdated is a free log retrieval operation binding the contract event 0xdd4a2e2c76ad512fc62f7e523149c3e9be0e7c3c78d126799bb7a7e89d504c6c.
//
// Solidity: event SmthTokenFactory__MigrationAuthorityUpdated(address indexed migrationAuthority)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryMigrationAuthorityUpdated(opts *bind.FilterOpts, migrationAuthority []common.Address) (*SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdatedIterator, error) {

	var migrationAuthorityRule []interface{}
	for _, migrationAuthorityItem := range migrationAuthority {
		migrationAuthorityRule = append(migrationAuthorityRule, migrationAuthorityItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__MigrationAuthorityUpdated", migrationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__MigrationAuthorityUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryMigrationAuthorityUpdated is a free log subscription operation binding the contract event 0xdd4a2e2c76ad512fc62f7e523149c3e9be0e7c3c78d126799bb7a7e89d504c6c.
//
// Solidity: event SmthTokenFactory__MigrationAuthorityUpdated(address indexed migrationAuthority)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryMigrationAuthorityUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated, migrationAuthority []common.Address) (event.Subscription, error) {

	var migrationAuthorityRule []interface{}
	for _, migrationAuthorityItem := range migrationAuthority {
		migrationAuthorityRule = append(migrationAuthorityRule, migrationAuthorityItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__MigrationAuthorityUpdated", migrationAuthorityRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__MigrationAuthorityUpdated", log); err != nil {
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

// ParseSmthTokenFactoryMigrationAuthorityUpdated is a log parse operation binding the contract event 0xdd4a2e2c76ad512fc62f7e523149c3e9be0e7c3c78d126799bb7a7e89d504c6c.
//
// Solidity: event SmthTokenFactory__MigrationAuthorityUpdated(address indexed migrationAuthority)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryMigrationAuthorityUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryMigrationAuthorityUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__MigrationAuthorityUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdatedIterator is returned from FilterSmthTokenFactoryMigrationWalletUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryMigrationWalletUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated represents a SmthTokenFactoryMigrationWalletUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated struct {
	Wallet common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryMigrationWalletUpdated is a free log retrieval operation binding the contract event 0xd64c3b3be735707406da7102096026cc2d33400013a6d3a6c3b9d831bf8855b5.
//
// Solidity: event SmthTokenFactory__MigrationWalletUpdated(address indexed wallet)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryMigrationWalletUpdated(opts *bind.FilterOpts, wallet []common.Address) (*SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdatedIterator, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__MigrationWalletUpdated", walletRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__MigrationWalletUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryMigrationWalletUpdated is a free log subscription operation binding the contract event 0xd64c3b3be735707406da7102096026cc2d33400013a6d3a6c3b9d831bf8855b5.
//
// Solidity: event SmthTokenFactory__MigrationWalletUpdated(address indexed wallet)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryMigrationWalletUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated, wallet []common.Address) (event.Subscription, error) {

	var walletRule []interface{}
	for _, walletItem := range wallet {
		walletRule = append(walletRule, walletItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__MigrationWalletUpdated", walletRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__MigrationWalletUpdated", log); err != nil {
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

// ParseSmthTokenFactoryMigrationWalletUpdated is a log parse operation binding the contract event 0xd64c3b3be735707406da7102096026cc2d33400013a6d3a6c3b9d831bf8855b5.
//
// Solidity: event SmthTokenFactory__MigrationWalletUpdated(address indexed wallet)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryMigrationWalletUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryMigrationWalletUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__MigrationWalletUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryReferralWalletUpdatedIterator is returned from FilterSmthTokenFactoryReferralWalletUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryReferralWalletUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryReferralWalletUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryReferralWalletUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryReferralWalletUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryReferralWalletUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated represents a SmthTokenFactoryReferralWalletUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated struct {
	Referral common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryReferralWalletUpdated is a free log retrieval operation binding the contract event 0x2a69b665dcfc9f766849be506e63a1c0673fc1c15f11f8d03fafbedf4b54fcea.
//
// Solidity: event SmthTokenFactory__ReferralWalletUpdated(address indexed referral)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryReferralWalletUpdated(opts *bind.FilterOpts, referral []common.Address) (*SomethingCurveFactorySmthTokenFactoryReferralWalletUpdatedIterator, error) {

	var referralRule []interface{}
	for _, referralItem := range referral {
		referralRule = append(referralRule, referralItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__ReferralWalletUpdated", referralRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryReferralWalletUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__ReferralWalletUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryReferralWalletUpdated is a free log subscription operation binding the contract event 0x2a69b665dcfc9f766849be506e63a1c0673fc1c15f11f8d03fafbedf4b54fcea.
//
// Solidity: event SmthTokenFactory__ReferralWalletUpdated(address indexed referral)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryReferralWalletUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated, referral []common.Address) (event.Subscription, error) {

	var referralRule []interface{}
	for _, referralItem := range referral {
		referralRule = append(referralRule, referralItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__ReferralWalletUpdated", referralRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__ReferralWalletUpdated", log); err != nil {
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

// ParseSmthTokenFactoryReferralWalletUpdated is a log parse operation binding the contract event 0x2a69b665dcfc9f766849be506e63a1c0673fc1c15f11f8d03fafbedf4b54fcea.
//
// Solidity: event SmthTokenFactory__ReferralWalletUpdated(address indexed referral)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryReferralWalletUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryReferralWalletUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__ReferralWalletUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryRouterUpdatedIterator is returned from FilterSmthTokenFactoryRouterUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryRouterUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryRouterUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryRouterUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryRouterUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryRouterUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryRouterUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryRouterUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryRouterUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryRouterUpdated represents a SmthTokenFactoryRouterUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryRouterUpdated struct {
	Router common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryRouterUpdated is a free log retrieval operation binding the contract event 0x139d394a68987cfd9b71293799d4cf7d935853f4cdf9f444b72248238041d894.
//
// Solidity: event SmthTokenFactory__RouterUpdated(address indexed router)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryRouterUpdated(opts *bind.FilterOpts, router []common.Address) (*SomethingCurveFactorySmthTokenFactoryRouterUpdatedIterator, error) {

	var routerRule []interface{}
	for _, routerItem := range router {
		routerRule = append(routerRule, routerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__RouterUpdated", routerRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryRouterUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__RouterUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryRouterUpdated is a free log subscription operation binding the contract event 0x139d394a68987cfd9b71293799d4cf7d935853f4cdf9f444b72248238041d894.
//
// Solidity: event SmthTokenFactory__RouterUpdated(address indexed router)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryRouterUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryRouterUpdated, router []common.Address) (event.Subscription, error) {

	var routerRule []interface{}
	for _, routerItem := range router {
		routerRule = append(routerRule, routerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__RouterUpdated", routerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryRouterUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__RouterUpdated", log); err != nil {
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

// ParseSmthTokenFactoryRouterUpdated is a log parse operation binding the contract event 0x139d394a68987cfd9b71293799d4cf7d935853f4cdf9f444b72248238041d894.
//
// Solidity: event SmthTokenFactory__RouterUpdated(address indexed router)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryRouterUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryRouterUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryRouterUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__RouterUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactorySellIterator is returned from FilterSmthTokenFactorySell and is used to iterate over the raw logs and unpacked data for SmthTokenFactorySell events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactorySellIterator struct {
	Event *SomethingCurveFactorySmthTokenFactorySell // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactorySellIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactorySell)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactorySell)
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
func (it *SomethingCurveFactorySmthTokenFactorySellIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactorySellIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactorySell represents a SmthTokenFactorySell event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactorySell struct {
	Token         common.Address
	Seller        common.Address
	Amount        *big.Int
	Refund        *big.Int
	VReserveQuote *big.Int
	VReserveToken *big.Int
	RReserveQuote *big.Int
	RReserveToken *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactorySell is a free log retrieval operation binding the contract event 0x330d30719180fe31ffbc0982939581c4155acdcbe1eef4f4fd0193b29f939665.
//
// Solidity: event SmthTokenFactory__Sell(address indexed token, address indexed seller, uint256 amount, uint256 refund, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactorySell(opts *bind.FilterOpts, token []common.Address, seller []common.Address) (*SomethingCurveFactorySmthTokenFactorySellIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var sellerRule []interface{}
	for _, sellerItem := range seller {
		sellerRule = append(sellerRule, sellerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__Sell", tokenRule, sellerRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactorySellIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__Sell", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactorySell is a free log subscription operation binding the contract event 0x330d30719180fe31ffbc0982939581c4155acdcbe1eef4f4fd0193b29f939665.
//
// Solidity: event SmthTokenFactory__Sell(address indexed token, address indexed seller, uint256 amount, uint256 refund, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactorySell(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactorySell, token []common.Address, seller []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}
	var sellerRule []interface{}
	for _, sellerItem := range seller {
		sellerRule = append(sellerRule, sellerItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__Sell", tokenRule, sellerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactorySell)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__Sell", log); err != nil {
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

// ParseSmthTokenFactorySell is a log parse operation binding the contract event 0x330d30719180fe31ffbc0982939581c4155acdcbe1eef4f4fd0193b29f939665.
//
// Solidity: event SmthTokenFactory__Sell(address indexed token, address indexed seller, uint256 amount, uint256 refund, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactorySell(log types.Log) (*SomethingCurveFactorySmthTokenFactorySell, error) {
	event := new(SomethingCurveFactorySmthTokenFactorySell)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__Sell", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryTokenLaunchIterator is returned from FilterSmthTokenFactoryTokenLaunch and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryTokenLaunch events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryTokenLaunchIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryTokenLaunch // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryTokenLaunchIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryTokenLaunch)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryTokenLaunch)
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
func (it *SomethingCurveFactorySmthTokenFactoryTokenLaunchIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryTokenLaunchIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryTokenLaunch represents a SmthTokenFactoryTokenLaunch event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryTokenLaunch struct {
	Token                 common.Address
	Name                  string
	Symbol                string
	Uri                   string
	VReserveQuote         *big.Int
	VReserveToken         *big.Int
	RReserveQuote         *big.Int
	RReserveToken         *big.Int
	InitialRatio          *big.Int
	InitialAmmQuoteAmount *big.Int
	Creator               common.Address
	QuoteAsset            common.Address
	FeePercent            uint8
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryTokenLaunch is a free log retrieval operation binding the contract event 0xb2f6e81bca22ad56b5dce9b201a48d644fed45353d36569cf92cb45893dfc6f8.
//
// Solidity: event SmthTokenFactory__TokenLaunch(address indexed token, string name, string symbol, string uri, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken, uint256 initialRatio, uint256 initialAmmQuoteAmount, address indexed creator, address quoteAsset, uint8 feePercent)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryTokenLaunch(opts *bind.FilterOpts, token []common.Address, creator []common.Address) (*SomethingCurveFactorySmthTokenFactoryTokenLaunchIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__TokenLaunch", tokenRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryTokenLaunchIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__TokenLaunch", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryTokenLaunch is a free log subscription operation binding the contract event 0xb2f6e81bca22ad56b5dce9b201a48d644fed45353d36569cf92cb45893dfc6f8.
//
// Solidity: event SmthTokenFactory__TokenLaunch(address indexed token, string name, string symbol, string uri, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken, uint256 initialRatio, uint256 initialAmmQuoteAmount, address indexed creator, address quoteAsset, uint8 feePercent)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryTokenLaunch(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryTokenLaunch, token []common.Address, creator []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__TokenLaunch", tokenRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryTokenLaunch)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__TokenLaunch", log); err != nil {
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

// ParseSmthTokenFactoryTokenLaunch is a log parse operation binding the contract event 0xb2f6e81bca22ad56b5dce9b201a48d644fed45353d36569cf92cb45893dfc6f8.
//
// Solidity: event SmthTokenFactory__TokenLaunch(address indexed token, string name, string symbol, string uri, uint256 vReserveQuote, uint256 vReserveToken, uint256 rReserveQuote, uint256 rReserveToken, uint256 initialRatio, uint256 initialAmmQuoteAmount, address indexed creator, address quoteAsset, uint8 feePercent)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryTokenLaunch(log types.Log) (*SomethingCurveFactorySmthTokenFactoryTokenLaunch, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryTokenLaunch)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__TokenLaunch", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdatedIterator is returned from FilterSmthTokenFactoryTradeFeeSplitUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryTradeFeeSplitUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated represents a SmthTokenFactoryTradeFeeSplitUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated struct {
	Denominator       *big.Int
	TreasuryNumerator *big.Int
	ReferralNumerator *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryTradeFeeSplitUpdated is a free log retrieval operation binding the contract event 0x37cfb11627ab7fdda1a6cc0676b91352f1479c2d7b472c56b6a42110eec93716.
//
// Solidity: event SmthTokenFactory__TradeFeeSplitUpdated(uint256 denominator, uint256 treasuryNumerator, uint256 referralNumerator)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryTradeFeeSplitUpdated(opts *bind.FilterOpts) (*SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdatedIterator, error) {

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__TradeFeeSplitUpdated")
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__TradeFeeSplitUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryTradeFeeSplitUpdated is a free log subscription operation binding the contract event 0x37cfb11627ab7fdda1a6cc0676b91352f1479c2d7b472c56b6a42110eec93716.
//
// Solidity: event SmthTokenFactory__TradeFeeSplitUpdated(uint256 denominator, uint256 treasuryNumerator, uint256 referralNumerator)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryTradeFeeSplitUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated) (event.Subscription, error) {

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__TradeFeeSplitUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__TradeFeeSplitUpdated", log); err != nil {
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

// ParseSmthTokenFactoryTradeFeeSplitUpdated is a log parse operation binding the contract event 0x37cfb11627ab7fdda1a6cc0676b91352f1479c2d7b472c56b6a42110eec93716.
//
// Solidity: event SmthTokenFactory__TradeFeeSplitUpdated(uint256 denominator, uint256 treasuryNumerator, uint256 referralNumerator)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryTradeFeeSplitUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryTradeFeeSplitUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__TradeFeeSplitUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactorySmthTokenFactoryTreasuryUpdatedIterator is returned from FilterSmthTokenFactoryTreasuryUpdated and is used to iterate over the raw logs and unpacked data for SmthTokenFactoryTreasuryUpdated events raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryTreasuryUpdatedIterator struct {
	Event *SomethingCurveFactorySmthTokenFactoryTreasuryUpdated // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactorySmthTokenFactoryTreasuryUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactorySmthTokenFactoryTreasuryUpdated)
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
		it.Event = new(SomethingCurveFactorySmthTokenFactoryTreasuryUpdated)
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
func (it *SomethingCurveFactorySmthTokenFactoryTreasuryUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactorySmthTokenFactoryTreasuryUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactorySmthTokenFactoryTreasuryUpdated represents a SmthTokenFactoryTreasuryUpdated event raised by the SomethingCurveFactory contract.
type SomethingCurveFactorySmthTokenFactoryTreasuryUpdated struct {
	Treasury common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSmthTokenFactoryTreasuryUpdated is a free log retrieval operation binding the contract event 0x4919c9c9bf332567e73cd4a05a0cf7664ad80509f2a73abaf3ab479cfe1759a0.
//
// Solidity: event SmthTokenFactory__TreasuryUpdated(address indexed treasury)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterSmthTokenFactoryTreasuryUpdated(opts *bind.FilterOpts, treasury []common.Address) (*SomethingCurveFactorySmthTokenFactoryTreasuryUpdatedIterator, error) {

	var treasuryRule []interface{}
	for _, treasuryItem := range treasury {
		treasuryRule = append(treasuryRule, treasuryItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "SmthTokenFactory__TreasuryUpdated", treasuryRule)
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactorySmthTokenFactoryTreasuryUpdatedIterator{contract: _SomethingCurveFactory.contract, event: "SmthTokenFactory__TreasuryUpdated", logs: logs, sub: sub}, nil
}

// WatchSmthTokenFactoryTreasuryUpdated is a free log subscription operation binding the contract event 0x4919c9c9bf332567e73cd4a05a0cf7664ad80509f2a73abaf3ab479cfe1759a0.
//
// Solidity: event SmthTokenFactory__TreasuryUpdated(address indexed treasury)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchSmthTokenFactoryTreasuryUpdated(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactorySmthTokenFactoryTreasuryUpdated, treasury []common.Address) (event.Subscription, error) {

	var treasuryRule []interface{}
	for _, treasuryItem := range treasury {
		treasuryRule = append(treasuryRule, treasuryItem)
	}

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "SmthTokenFactory__TreasuryUpdated", treasuryRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactorySmthTokenFactoryTreasuryUpdated)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__TreasuryUpdated", log); err != nil {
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

// ParseSmthTokenFactoryTreasuryUpdated is a log parse operation binding the contract event 0x4919c9c9bf332567e73cd4a05a0cf7664ad80509f2a73abaf3ab479cfe1759a0.
//
// Solidity: event SmthTokenFactory__TreasuryUpdated(address indexed treasury)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseSmthTokenFactoryTreasuryUpdated(log types.Log) (*SomethingCurveFactorySmthTokenFactoryTreasuryUpdated, error) {
	event := new(SomethingCurveFactorySmthTokenFactoryTreasuryUpdated)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "SmthTokenFactory__TreasuryUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactoryUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryUnpausedIterator struct {
	Event *SomethingCurveFactoryUnpaused // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactoryUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactoryUnpaused)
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
		it.Event = new(SomethingCurveFactoryUnpaused)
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
func (it *SomethingCurveFactoryUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactoryUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactoryUnpaused represents a Unpaused event raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterUnpaused(opts *bind.FilterOpts) (*SomethingCurveFactoryUnpausedIterator, error) {

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactoryUnpausedIterator{contract: _SomethingCurveFactory.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactoryUnpaused) (event.Subscription, error) {

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactoryUnpaused)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "Unpaused", log); err != nil {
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
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseUnpaused(log types.Log) (*SomethingCurveFactoryUnpaused, error) {
	event := new(SomethingCurveFactoryUnpaused)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// SomethingCurveFactoryUseConfigIterator is returned from FilterUseConfig and is used to iterate over the raw logs and unpacked data for UseConfig events raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryUseConfigIterator struct {
	Event *SomethingCurveFactoryUseConfig // Event containing the contract specifics and raw log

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
func (it *SomethingCurveFactoryUseConfigIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(SomethingCurveFactoryUseConfig)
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
		it.Event = new(SomethingCurveFactoryUseConfig)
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
func (it *SomethingCurveFactoryUseConfigIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *SomethingCurveFactoryUseConfigIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// SomethingCurveFactoryUseConfig represents a UseConfig event raised by the SomethingCurveFactory contract.
type SomethingCurveFactoryUseConfig struct {
	Config ISmthCurveConfigAssetConfig
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterUseConfig is a free log retrieval operation binding the contract event 0x9faa71efcf77ecbbc6542dc758670574e28c27f3ecdcd7b4c969f3b22a7ccdb9.
//
// Solidity: event UseConfig((bool,bool,uint256,uint256,uint256) config)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) FilterUseConfig(opts *bind.FilterOpts) (*SomethingCurveFactoryUseConfigIterator, error) {

	logs, sub, err := _SomethingCurveFactory.contract.FilterLogs(opts, "UseConfig")
	if err != nil {
		return nil, err
	}
	return &SomethingCurveFactoryUseConfigIterator{contract: _SomethingCurveFactory.contract, event: "UseConfig", logs: logs, sub: sub}, nil
}

// WatchUseConfig is a free log subscription operation binding the contract event 0x9faa71efcf77ecbbc6542dc758670574e28c27f3ecdcd7b4c969f3b22a7ccdb9.
//
// Solidity: event UseConfig((bool,bool,uint256,uint256,uint256) config)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) WatchUseConfig(opts *bind.WatchOpts, sink chan<- *SomethingCurveFactoryUseConfig) (event.Subscription, error) {

	logs, sub, err := _SomethingCurveFactory.contract.WatchLogs(opts, "UseConfig")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(SomethingCurveFactoryUseConfig)
				if err := _SomethingCurveFactory.contract.UnpackLog(event, "UseConfig", log); err != nil {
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

// ParseUseConfig is a log parse operation binding the contract event 0x9faa71efcf77ecbbc6542dc758670574e28c27f3ecdcd7b4c969f3b22a7ccdb9.
//
// Solidity: event UseConfig((bool,bool,uint256,uint256,uint256) config)
func (_SomethingCurveFactory *SomethingCurveFactoryFilterer) ParseUseConfig(log types.Log) (*SomethingCurveFactoryUseConfig, error) {
	event := new(SomethingCurveFactoryUseConfig)
	if err := _SomethingCurveFactory.contract.UnpackLog(event, "UseConfig", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
