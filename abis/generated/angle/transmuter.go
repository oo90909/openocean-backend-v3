// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package angle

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

// DummyDiamondImplementationTuple1236461 is an auto generated low-level Go binding around an user-defined struct.
type DummyDiamondImplementationTuple1236461 struct {
	FacetAddress      common.Address
	FunctionSelectors [][4]byte
}

// DummyDiamondImplementationTuple3550792 is an auto generated low-level Go binding around an user-defined struct.
type DummyDiamondImplementationTuple3550792 struct {
	IsManaged         uint8
	IsMintLive        uint8
	IsBurnLive        uint8
	Decimals          uint8
	OnlyWhitelisted   uint8
	NormalizedStables *big.Int
	XFeeMint          []uint64
	YFeeMint          []int64
	XFeeBurn          []uint64
	YFeeBurn          []int64
	OracleConfig      []byte
	WhitelistData     []byte
	ManagerData       DummyDiamondImplementationTuple5479340
}

// DummyDiamondImplementationTuple5479340 is an auto generated low-level Go binding around an user-defined struct.
type DummyDiamondImplementationTuple5479340 struct {
	SubCollaterals []common.Address
	Config         []byte
}

// DummyDiamondImplementationTuple6871229 is an auto generated low-level Go binding around an user-defined struct.
type DummyDiamondImplementationTuple6871229 struct {
	FacetAddress      common.Address
	Action            uint8
	FunctionSelectors [][4]byte
}

// AngleTransmuterMetaData contains all meta data concerning the AngleTransmuter contract.
var AngleTransmuterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"tokenP\",\"outputs\":[{\"internalType\":\"contractITokenP\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"accessControlManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"addCollateral\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"bool\",\"name\":\"increase\",\"type\":\"bool\"}],\"name\":\"adjustStablecoins\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"agToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"changeAllowance\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"action\",\"type\":\"uint8\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"internalType\":\"structDummyDiamondImplementation.Tuple6871229[]\",\"name\":\"_diamondCut\",\"type\":\"tuple[]\"},{\"internalType\":\"address\",\"name\":\"_init\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"_calldata\",\"type\":\"bytes\"}],\"name\":\"diamondCut\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"_functionSelector\",\"type\":\"bytes4\"}],\"name\":\"facetAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"facetAddress_\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"facetAddresses\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"facetAddresses_\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_facet\",\"type\":\"address\"}],\"name\":\"facetFunctionSelectors\",\"outputs\":[{\"internalType\":\"bytes4[]\",\"name\":\"_facetFunctionSelectors\",\"type\":\"bytes4[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"facets\",\"outputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"facetAddress\",\"type\":\"address\"},{\"internalType\":\"bytes4[]\",\"name\":\"functionSelectors\",\"type\":\"bytes4[]\"}],\"internalType\":\"structDummyDiamondImplementation.Tuple1236461[]\",\"name\":\"facets_\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getCollateralBurnFees\",\"outputs\":[{\"internalType\":\"uint64[]\",\"name\":\"xFeeBurn\",\"type\":\"uint64[]\"},{\"internalType\":\"int64[]\",\"name\":\"yFeeBurn\",\"type\":\"int64[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getCollateralDecimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getCollateralInfo\",\"outputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"isManaged\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"isMintLive\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"isBurnLive\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"decimals\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"onlyWhitelisted\",\"type\":\"uint8\"},{\"internalType\":\"uint216\",\"name\":\"normalizedStables\",\"type\":\"uint216\"},{\"internalType\":\"uint64[]\",\"name\":\"xFeeMint\",\"type\":\"uint64[]\"},{\"internalType\":\"int64[]\",\"name\":\"yFeeMint\",\"type\":\"int64[]\"},{\"internalType\":\"uint64[]\",\"name\":\"xFeeBurn\",\"type\":\"uint64[]\"},{\"internalType\":\"int64[]\",\"name\":\"yFeeBurn\",\"type\":\"int64[]\"},{\"internalType\":\"bytes\",\"name\":\"oracleConfig\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"whitelistData\",\"type\":\"bytes\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"subCollaterals\",\"type\":\"address[]\"},{\"internalType\":\"bytes\",\"name\":\"config\",\"type\":\"bytes\"}],\"internalType\":\"structDummyDiamondImplementation.Tuple5479340\",\"name\":\"managerData\",\"type\":\"tuple\"}],\"internalType\":\"structDummyDiamondImplementation.Tuple3550792\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCollateralList\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getCollateralMintFees\",\"outputs\":[{\"internalType\":\"uint64[]\",\"name\":\"xFeeMint\",\"type\":\"uint64[]\"},{\"internalType\":\"int64[]\",\"name\":\"yFeeMint\",\"type\":\"int64[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getCollateralRatio\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"collatRatio\",\"type\":\"uint64\"},{\"internalType\":\"uint256\",\"name\":\"stablecoinsIssued\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getCollateralWhitelistData\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getIssuedByCollateral\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"stablecoinsFromCollateral\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"stablecoinsIssued\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getManagerData\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"},{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getOracle\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"oracleType\",\"type\":\"uint8\"},{\"internalType\":\"uint8\",\"name\":\"targetType\",\"type\":\"uint8\"},{\"internalType\":\"bytes\",\"name\":\"oracleData\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"targetData\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"getOracleValues\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"mint\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"burn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"ratio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minRatio\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"redemption\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getRedemptionFees\",\"outputs\":[{\"internalType\":\"uint64[]\",\"name\":\"xRedemptionCurve\",\"type\":\"uint64[]\"},{\"internalType\":\"int64[]\",\"name\":\"yRedemptionCurve\",\"type\":\"int64[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getTotalIssued\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"implementation\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"action\",\"type\":\"uint8\"}],\"name\":\"isPaused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"isTrusted\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"isTrustedSeller\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"}],\"name\":\"isValidSelector\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"isWhitelistedCollateral\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"isWhitelistedForCollateral\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"whitelistType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"isWhitelistedForType\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"}],\"name\":\"quoteIn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"}],\"name\":\"quoteOut\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"quoteRedemptionCurve\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"recoverERC20\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountOuts\",\"type\":\"uint256[]\"}],\"name\":\"redeem\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint256[]\",\"name\":\"minAmountOuts\",\"type\":\"uint256[]\"},{\"internalType\":\"address[]\",\"name\":\"forfeitTokens\",\"type\":\"address[]\"}],\"name\":\"redeemWithForfeit\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"amounts\",\"type\":\"uint256[]\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"}],\"name\":\"revokeCollateral\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"payload\",\"type\":\"bytes\"}],\"name\":\"sellRewards\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_newAccessControlManager\",\"type\":\"address\"}],\"name\":\"setAccessControlManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"subCollaterals\",\"type\":\"address[]\"},{\"internalType\":\"bytes\",\"name\":\"config\",\"type\":\"bytes\"}],\"internalType\":\"structDummyDiamondImplementation.Tuple5479340\",\"name\":\"managerData\",\"type\":\"tuple\"}],\"name\":\"setCollateralManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_implementation\",\"type\":\"address\"}],\"name\":\"setDummyImplementation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"internalType\":\"uint64[]\",\"name\":\"xFee\",\"type\":\"uint64[]\"},{\"internalType\":\"int64[]\",\"name\":\"yFee\",\"type\":\"int64[]\"},{\"internalType\":\"bool\",\"name\":\"mint\",\"type\":\"bool\"}],\"name\":\"setFees\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"oracleConfig\",\"type\":\"bytes\"}],\"name\":\"setOracle\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64[]\",\"name\":\"xFee\",\"type\":\"uint64[]\"},{\"internalType\":\"int64[]\",\"name\":\"yFee\",\"type\":\"int64[]\"}],\"name\":\"setRedemptionCurveParams\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"whitelistStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes\",\"name\":\"whitelistData\",\"type\":\"bytes\"}],\"name\":\"setWhitelistStatus\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMin\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapExactInput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountOutMin\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permitData\",\"type\":\"bytes\"}],\"name\":\"swapExactInputWithPermit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountInMax\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"swapExactOutput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amountOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountInMax\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permitData\",\"type\":\"bytes\"}],\"name\":\"swapExactOutputWithPermit\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountIn\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"collateral\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"pausedType\",\"type\":\"uint8\"}],\"name\":\"togglePause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"t\",\"type\":\"uint8\"}],\"name\":\"toggleTrusted\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint8\",\"name\":\"whitelistType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"who\",\"type\":\"address\"}],\"name\":\"toggleWhitelist\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"increase\",\"type\":\"bool\"}],\"name\":\"updateNormalizer\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// AngleTransmuterABI is the input ABI used to generate the binding from.
// Deprecated: Use AngleTransmuterMetaData.ABI instead.
var AngleTransmuterABI = AngleTransmuterMetaData.ABI

// AngleTransmuter is an auto generated Go binding around an Ethereum contract.
type AngleTransmuter struct {
	AngleTransmuterCaller     // Read-only binding to the contract
	AngleTransmuterTransactor // Write-only binding to the contract
	AngleTransmuterFilterer   // Log filterer for contract events
}

// AngleTransmuterCaller is an auto generated read-only Go binding around an Ethereum contract.
type AngleTransmuterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AngleTransmuterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AngleTransmuterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AngleTransmuterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AngleTransmuterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AngleTransmuterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AngleTransmuterSession struct {
	Contract     *AngleTransmuter  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// AngleTransmuterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AngleTransmuterCallerSession struct {
	Contract *AngleTransmuterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// AngleTransmuterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AngleTransmuterTransactorSession struct {
	Contract     *AngleTransmuterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// AngleTransmuterRaw is an auto generated low-level Go binding around an Ethereum contract.
type AngleTransmuterRaw struct {
	Contract *AngleTransmuter // Generic contract binding to access the raw methods on
}

// AngleTransmuterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AngleTransmuterCallerRaw struct {
	Contract *AngleTransmuterCaller // Generic read-only contract binding to access the raw methods on
}

// AngleTransmuterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AngleTransmuterTransactorRaw struct {
	Contract *AngleTransmuterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAngleTransmuter creates a new instance of AngleTransmuter, bound to a specific deployed contract.
func NewAngleTransmuter(address common.Address, backend bind.ContractBackend) (*AngleTransmuter, error) {
	contract, err := bindAngleTransmuter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AngleTransmuter{AngleTransmuterCaller: AngleTransmuterCaller{contract: contract}, AngleTransmuterTransactor: AngleTransmuterTransactor{contract: contract}, AngleTransmuterFilterer: AngleTransmuterFilterer{contract: contract}}, nil
}

// NewAngleTransmuterCaller creates a new read-only instance of AngleTransmuter, bound to a specific deployed contract.
func NewAngleTransmuterCaller(address common.Address, caller bind.ContractCaller) (*AngleTransmuterCaller, error) {
	contract, err := bindAngleTransmuter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AngleTransmuterCaller{contract: contract}, nil
}

// NewAngleTransmuterTransactor creates a new write-only instance of AngleTransmuter, bound to a specific deployed contract.
func NewAngleTransmuterTransactor(address common.Address, transactor bind.ContractTransactor) (*AngleTransmuterTransactor, error) {
	contract, err := bindAngleTransmuter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AngleTransmuterTransactor{contract: contract}, nil
}

// NewAngleTransmuterFilterer creates a new log filterer instance of AngleTransmuter, bound to a specific deployed contract.
func NewAngleTransmuterFilterer(address common.Address, filterer bind.ContractFilterer) (*AngleTransmuterFilterer, error) {
	contract, err := bindAngleTransmuter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AngleTransmuterFilterer{contract: contract}, nil
}

// bindAngleTransmuter binds a generic wrapper to an already deployed contract.
func bindAngleTransmuter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AngleTransmuterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AngleTransmuter *AngleTransmuterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AngleTransmuter.Contract.AngleTransmuterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AngleTransmuter *AngleTransmuterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.AngleTransmuterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AngleTransmuter *AngleTransmuterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.AngleTransmuterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AngleTransmuter *AngleTransmuterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AngleTransmuter.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AngleTransmuter *AngleTransmuterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AngleTransmuter *AngleTransmuterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.contract.Transact(opts, method, params...)
}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_AngleTransmuter *AngleTransmuterCaller) AccessControlManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "accessControlManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_AngleTransmuter *AngleTransmuterSession) AccessControlManager() (common.Address, error) {
	return _AngleTransmuter.Contract.AccessControlManager(&_AngleTransmuter.CallOpts)
}

// AccessControlManager is a free data retrieval call binding the contract method 0xb4a0bdf3.
//
// Solidity: function accessControlManager() view returns(address)
func (_AngleTransmuter *AngleTransmuterCallerSession) AccessControlManager() (common.Address, error) {
	return _AngleTransmuter.Contract.AccessControlManager(&_AngleTransmuter.CallOpts)
}

// AgToken is a free data retrieval call binding the contract method 0xee565a63.
//
// Solidity: function agToken() view returns(address)
func (_AngleTransmuter *AngleTransmuterCaller) AgToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "agToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AgToken is a free data retrieval call binding the contract method 0xee565a63.
//
// Solidity: function agToken() view returns(address)
func (_AngleTransmuter *AngleTransmuterSession) AgToken() (common.Address, error) {
	return _AngleTransmuter.Contract.AgToken(&_AngleTransmuter.CallOpts)
}

// AgToken is a free data retrieval call binding the contract method 0xee565a63.
//
// Solidity: function agToken() view returns(address)
func (_AngleTransmuter *AngleTransmuterCallerSession) AgToken() (common.Address, error) {
	return _AngleTransmuter.Contract.AgToken(&_AngleTransmuter.CallOpts)
}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_AngleTransmuter *AngleTransmuterCaller) FacetAddress(opts *bind.CallOpts, _functionSelector [4]byte) (common.Address, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "facetAddress", _functionSelector)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_AngleTransmuter *AngleTransmuterSession) FacetAddress(_functionSelector [4]byte) (common.Address, error) {
	return _AngleTransmuter.Contract.FacetAddress(&_AngleTransmuter.CallOpts, _functionSelector)
}

// FacetAddress is a free data retrieval call binding the contract method 0xcdffacc6.
//
// Solidity: function facetAddress(bytes4 _functionSelector) view returns(address facetAddress_)
func (_AngleTransmuter *AngleTransmuterCallerSession) FacetAddress(_functionSelector [4]byte) (common.Address, error) {
	return _AngleTransmuter.Contract.FacetAddress(&_AngleTransmuter.CallOpts, _functionSelector)
}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_AngleTransmuter *AngleTransmuterCaller) FacetAddresses(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "facetAddresses")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_AngleTransmuter *AngleTransmuterSession) FacetAddresses() ([]common.Address, error) {
	return _AngleTransmuter.Contract.FacetAddresses(&_AngleTransmuter.CallOpts)
}

// FacetAddresses is a free data retrieval call binding the contract method 0x52ef6b2c.
//
// Solidity: function facetAddresses() view returns(address[] facetAddresses_)
func (_AngleTransmuter *AngleTransmuterCallerSession) FacetAddresses() ([]common.Address, error) {
	return _AngleTransmuter.Contract.FacetAddresses(&_AngleTransmuter.CallOpts)
}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] _facetFunctionSelectors)
func (_AngleTransmuter *AngleTransmuterCaller) FacetFunctionSelectors(opts *bind.CallOpts, _facet common.Address) ([][4]byte, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "facetFunctionSelectors", _facet)

	if err != nil {
		return *new([][4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][4]byte)).(*[][4]byte)

	return out0, err

}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] _facetFunctionSelectors)
func (_AngleTransmuter *AngleTransmuterSession) FacetFunctionSelectors(_facet common.Address) ([][4]byte, error) {
	return _AngleTransmuter.Contract.FacetFunctionSelectors(&_AngleTransmuter.CallOpts, _facet)
}

// FacetFunctionSelectors is a free data retrieval call binding the contract method 0xadfca15e.
//
// Solidity: function facetFunctionSelectors(address _facet) view returns(bytes4[] _facetFunctionSelectors)
func (_AngleTransmuter *AngleTransmuterCallerSession) FacetFunctionSelectors(_facet common.Address) ([][4]byte, error) {
	return _AngleTransmuter.Contract.FacetFunctionSelectors(&_AngleTransmuter.CallOpts, _facet)
}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_AngleTransmuter *AngleTransmuterCaller) Facets(opts *bind.CallOpts) ([]DummyDiamondImplementationTuple1236461, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "facets")

	if err != nil {
		return *new([]DummyDiamondImplementationTuple1236461), err
	}

	out0 := *abi.ConvertType(out[0], new([]DummyDiamondImplementationTuple1236461)).(*[]DummyDiamondImplementationTuple1236461)

	return out0, err

}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_AngleTransmuter *AngleTransmuterSession) Facets() ([]DummyDiamondImplementationTuple1236461, error) {
	return _AngleTransmuter.Contract.Facets(&_AngleTransmuter.CallOpts)
}

// Facets is a free data retrieval call binding the contract method 0x7a0ed627.
//
// Solidity: function facets() view returns((address,bytes4[])[] facets_)
func (_AngleTransmuter *AngleTransmuterCallerSession) Facets() ([]DummyDiamondImplementationTuple1236461, error) {
	return _AngleTransmuter.Contract.Facets(&_AngleTransmuter.CallOpts)
}

// GetCollateralBurnFees is a free data retrieval call binding the contract method 0x847da7be.
//
// Solidity: function getCollateralBurnFees(address collateral) view returns(uint64[] xFeeBurn, int64[] yFeeBurn)
func (_AngleTransmuter *AngleTransmuterCaller) GetCollateralBurnFees(opts *bind.CallOpts, collateral common.Address) (struct {
	XFeeBurn []uint64
	YFeeBurn []int64
}, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getCollateralBurnFees", collateral)

	outstruct := new(struct {
		XFeeBurn []uint64
		YFeeBurn []int64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.XFeeBurn = *abi.ConvertType(out[0], new([]uint64)).(*[]uint64)
	outstruct.YFeeBurn = *abi.ConvertType(out[1], new([]int64)).(*[]int64)

	return *outstruct, err

}

// GetCollateralBurnFees is a free data retrieval call binding the contract method 0x847da7be.
//
// Solidity: function getCollateralBurnFees(address collateral) view returns(uint64[] xFeeBurn, int64[] yFeeBurn)
func (_AngleTransmuter *AngleTransmuterSession) GetCollateralBurnFees(collateral common.Address) (struct {
	XFeeBurn []uint64
	YFeeBurn []int64
}, error) {
	return _AngleTransmuter.Contract.GetCollateralBurnFees(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralBurnFees is a free data retrieval call binding the contract method 0x847da7be.
//
// Solidity: function getCollateralBurnFees(address collateral) view returns(uint64[] xFeeBurn, int64[] yFeeBurn)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetCollateralBurnFees(collateral common.Address) (struct {
	XFeeBurn []uint64
	YFeeBurn []int64
}, error) {
	return _AngleTransmuter.Contract.GetCollateralBurnFees(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralDecimals is a free data retrieval call binding the contract method 0xeb7aac5f.
//
// Solidity: function getCollateralDecimals(address collateral) view returns(uint8)
func (_AngleTransmuter *AngleTransmuterCaller) GetCollateralDecimals(opts *bind.CallOpts, collateral common.Address) (uint8, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getCollateralDecimals", collateral)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// GetCollateralDecimals is a free data retrieval call binding the contract method 0xeb7aac5f.
//
// Solidity: function getCollateralDecimals(address collateral) view returns(uint8)
func (_AngleTransmuter *AngleTransmuterSession) GetCollateralDecimals(collateral common.Address) (uint8, error) {
	return _AngleTransmuter.Contract.GetCollateralDecimals(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralDecimals is a free data retrieval call binding the contract method 0xeb7aac5f.
//
// Solidity: function getCollateralDecimals(address collateral) view returns(uint8)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetCollateralDecimals(collateral common.Address) (uint8, error) {
	return _AngleTransmuter.Contract.GetCollateralDecimals(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralInfo is a free data retrieval call binding the contract method 0x33352210.
//
// Solidity: function getCollateralInfo(address collateral) view returns((uint8,uint8,uint8,uint8,uint8,uint216,uint64[],int64[],uint64[],int64[],bytes,bytes,(address[],bytes)))
func (_AngleTransmuter *AngleTransmuterCaller) GetCollateralInfo(opts *bind.CallOpts, collateral common.Address) (DummyDiamondImplementationTuple3550792, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getCollateralInfo", collateral)

	if err != nil {
		return *new(DummyDiamondImplementationTuple3550792), err
	}

	out0 := *abi.ConvertType(out[0], new(DummyDiamondImplementationTuple3550792)).(*DummyDiamondImplementationTuple3550792)

	return out0, err

}

// GetCollateralInfo is a free data retrieval call binding the contract method 0x33352210.
//
// Solidity: function getCollateralInfo(address collateral) view returns((uint8,uint8,uint8,uint8,uint8,uint216,uint64[],int64[],uint64[],int64[],bytes,bytes,(address[],bytes)))
func (_AngleTransmuter *AngleTransmuterSession) GetCollateralInfo(collateral common.Address) (DummyDiamondImplementationTuple3550792, error) {
	return _AngleTransmuter.Contract.GetCollateralInfo(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralInfo is a free data retrieval call binding the contract method 0x33352210.
//
// Solidity: function getCollateralInfo(address collateral) view returns((uint8,uint8,uint8,uint8,uint8,uint216,uint64[],int64[],uint64[],int64[],bytes,bytes,(address[],bytes)))
func (_AngleTransmuter *AngleTransmuterCallerSession) GetCollateralInfo(collateral common.Address) (DummyDiamondImplementationTuple3550792, error) {
	return _AngleTransmuter.Contract.GetCollateralInfo(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralList is a free data retrieval call binding the contract method 0xb7181361.
//
// Solidity: function getCollateralList() view returns(address[])
func (_AngleTransmuter *AngleTransmuterCaller) GetCollateralList(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getCollateralList")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetCollateralList is a free data retrieval call binding the contract method 0xb7181361.
//
// Solidity: function getCollateralList() view returns(address[])
func (_AngleTransmuter *AngleTransmuterSession) GetCollateralList() ([]common.Address, error) {
	return _AngleTransmuter.Contract.GetCollateralList(&_AngleTransmuter.CallOpts)
}

// GetCollateralList is a free data retrieval call binding the contract method 0xb7181361.
//
// Solidity: function getCollateralList() view returns(address[])
func (_AngleTransmuter *AngleTransmuterCallerSession) GetCollateralList() ([]common.Address, error) {
	return _AngleTransmuter.Contract.GetCollateralList(&_AngleTransmuter.CallOpts)
}

// GetCollateralMintFees is a free data retrieval call binding the contract method 0xb85780bc.
//
// Solidity: function getCollateralMintFees(address collateral) view returns(uint64[] xFeeMint, int64[] yFeeMint)
func (_AngleTransmuter *AngleTransmuterCaller) GetCollateralMintFees(opts *bind.CallOpts, collateral common.Address) (struct {
	XFeeMint []uint64
	YFeeMint []int64
}, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getCollateralMintFees", collateral)

	outstruct := new(struct {
		XFeeMint []uint64
		YFeeMint []int64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.XFeeMint = *abi.ConvertType(out[0], new([]uint64)).(*[]uint64)
	outstruct.YFeeMint = *abi.ConvertType(out[1], new([]int64)).(*[]int64)

	return *outstruct, err

}

// GetCollateralMintFees is a free data retrieval call binding the contract method 0xb85780bc.
//
// Solidity: function getCollateralMintFees(address collateral) view returns(uint64[] xFeeMint, int64[] yFeeMint)
func (_AngleTransmuter *AngleTransmuterSession) GetCollateralMintFees(collateral common.Address) (struct {
	XFeeMint []uint64
	YFeeMint []int64
}, error) {
	return _AngleTransmuter.Contract.GetCollateralMintFees(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralMintFees is a free data retrieval call binding the contract method 0xb85780bc.
//
// Solidity: function getCollateralMintFees(address collateral) view returns(uint64[] xFeeMint, int64[] yFeeMint)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetCollateralMintFees(collateral common.Address) (struct {
	XFeeMint []uint64
	YFeeMint []int64
}, error) {
	return _AngleTransmuter.Contract.GetCollateralMintFees(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralRatio is a free data retrieval call binding the contract method 0xcd377c53.
//
// Solidity: function getCollateralRatio() view returns(uint64 collatRatio, uint256 stablecoinsIssued)
func (_AngleTransmuter *AngleTransmuterCaller) GetCollateralRatio(opts *bind.CallOpts) (struct {
	CollatRatio       uint64
	StablecoinsIssued *big.Int
}, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getCollateralRatio")

	outstruct := new(struct {
		CollatRatio       uint64
		StablecoinsIssued *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.CollatRatio = *abi.ConvertType(out[0], new(uint64)).(*uint64)
	outstruct.StablecoinsIssued = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetCollateralRatio is a free data retrieval call binding the contract method 0xcd377c53.
//
// Solidity: function getCollateralRatio() view returns(uint64 collatRatio, uint256 stablecoinsIssued)
func (_AngleTransmuter *AngleTransmuterSession) GetCollateralRatio() (struct {
	CollatRatio       uint64
	StablecoinsIssued *big.Int
}, error) {
	return _AngleTransmuter.Contract.GetCollateralRatio(&_AngleTransmuter.CallOpts)
}

// GetCollateralRatio is a free data retrieval call binding the contract method 0xcd377c53.
//
// Solidity: function getCollateralRatio() view returns(uint64 collatRatio, uint256 stablecoinsIssued)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetCollateralRatio() (struct {
	CollatRatio       uint64
	StablecoinsIssued *big.Int
}, error) {
	return _AngleTransmuter.Contract.GetCollateralRatio(&_AngleTransmuter.CallOpts)
}

// GetCollateralWhitelistData is a free data retrieval call binding the contract method 0x782513bd.
//
// Solidity: function getCollateralWhitelistData(address collateral) view returns(bytes)
func (_AngleTransmuter *AngleTransmuterCaller) GetCollateralWhitelistData(opts *bind.CallOpts, collateral common.Address) ([]byte, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getCollateralWhitelistData", collateral)

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// GetCollateralWhitelistData is a free data retrieval call binding the contract method 0x782513bd.
//
// Solidity: function getCollateralWhitelistData(address collateral) view returns(bytes)
func (_AngleTransmuter *AngleTransmuterSession) GetCollateralWhitelistData(collateral common.Address) ([]byte, error) {
	return _AngleTransmuter.Contract.GetCollateralWhitelistData(&_AngleTransmuter.CallOpts, collateral)
}

// GetCollateralWhitelistData is a free data retrieval call binding the contract method 0x782513bd.
//
// Solidity: function getCollateralWhitelistData(address collateral) view returns(bytes)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetCollateralWhitelistData(collateral common.Address) ([]byte, error) {
	return _AngleTransmuter.Contract.GetCollateralWhitelistData(&_AngleTransmuter.CallOpts, collateral)
}

// GetIssuedByCollateral is a free data retrieval call binding the contract method 0x94e35d9e.
//
// Solidity: function getIssuedByCollateral(address collateral) view returns(uint256 stablecoinsFromCollateral, uint256 stablecoinsIssued)
func (_AngleTransmuter *AngleTransmuterCaller) GetIssuedByCollateral(opts *bind.CallOpts, collateral common.Address) (struct {
	StablecoinsFromCollateral *big.Int
	StablecoinsIssued         *big.Int
}, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getIssuedByCollateral", collateral)

	outstruct := new(struct {
		StablecoinsFromCollateral *big.Int
		StablecoinsIssued         *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.StablecoinsFromCollateral = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.StablecoinsIssued = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetIssuedByCollateral is a free data retrieval call binding the contract method 0x94e35d9e.
//
// Solidity: function getIssuedByCollateral(address collateral) view returns(uint256 stablecoinsFromCollateral, uint256 stablecoinsIssued)
func (_AngleTransmuter *AngleTransmuterSession) GetIssuedByCollateral(collateral common.Address) (struct {
	StablecoinsFromCollateral *big.Int
	StablecoinsIssued         *big.Int
}, error) {
	return _AngleTransmuter.Contract.GetIssuedByCollateral(&_AngleTransmuter.CallOpts, collateral)
}

// GetIssuedByCollateral is a free data retrieval call binding the contract method 0x94e35d9e.
//
// Solidity: function getIssuedByCollateral(address collateral) view returns(uint256 stablecoinsFromCollateral, uint256 stablecoinsIssued)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetIssuedByCollateral(collateral common.Address) (struct {
	StablecoinsFromCollateral *big.Int
	StablecoinsIssued         *big.Int
}, error) {
	return _AngleTransmuter.Contract.GetIssuedByCollateral(&_AngleTransmuter.CallOpts, collateral)
}

// GetManagerData is a free data retrieval call binding the contract method 0x4ea3e343.
//
// Solidity: function getManagerData(address collateral) view returns(bool, address[], bytes)
func (_AngleTransmuter *AngleTransmuterCaller) GetManagerData(opts *bind.CallOpts, collateral common.Address) (bool, []common.Address, []byte, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getManagerData", collateral)

	if err != nil {
		return *new(bool), *new([]common.Address), *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)
	out1 := *abi.ConvertType(out[1], new([]common.Address)).(*[]common.Address)
	out2 := *abi.ConvertType(out[2], new([]byte)).(*[]byte)

	return out0, out1, out2, err

}

// GetManagerData is a free data retrieval call binding the contract method 0x4ea3e343.
//
// Solidity: function getManagerData(address collateral) view returns(bool, address[], bytes)
func (_AngleTransmuter *AngleTransmuterSession) GetManagerData(collateral common.Address) (bool, []common.Address, []byte, error) {
	return _AngleTransmuter.Contract.GetManagerData(&_AngleTransmuter.CallOpts, collateral)
}

// GetManagerData is a free data retrieval call binding the contract method 0x4ea3e343.
//
// Solidity: function getManagerData(address collateral) view returns(bool, address[], bytes)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetManagerData(collateral common.Address) (bool, []common.Address, []byte, error) {
	return _AngleTransmuter.Contract.GetManagerData(&_AngleTransmuter.CallOpts, collateral)
}

// GetOracle is a free data retrieval call binding the contract method 0x10d3d22e.
//
// Solidity: function getOracle(address collateral) view returns(uint8 oracleType, uint8 targetType, bytes oracleData, bytes targetData)
func (_AngleTransmuter *AngleTransmuterCaller) GetOracle(opts *bind.CallOpts, collateral common.Address) (struct {
	OracleType uint8
	TargetType uint8
	OracleData []byte
	TargetData []byte
}, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getOracle", collateral)

	outstruct := new(struct {
		OracleType uint8
		TargetType uint8
		OracleData []byte
		TargetData []byte
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.OracleType = *abi.ConvertType(out[0], new(uint8)).(*uint8)
	outstruct.TargetType = *abi.ConvertType(out[1], new(uint8)).(*uint8)
	outstruct.OracleData = *abi.ConvertType(out[2], new([]byte)).(*[]byte)
	outstruct.TargetData = *abi.ConvertType(out[3], new([]byte)).(*[]byte)

	return *outstruct, err

}

// GetOracle is a free data retrieval call binding the contract method 0x10d3d22e.
//
// Solidity: function getOracle(address collateral) view returns(uint8 oracleType, uint8 targetType, bytes oracleData, bytes targetData)
func (_AngleTransmuter *AngleTransmuterSession) GetOracle(collateral common.Address) (struct {
	OracleType uint8
	TargetType uint8
	OracleData []byte
	TargetData []byte
}, error) {
	return _AngleTransmuter.Contract.GetOracle(&_AngleTransmuter.CallOpts, collateral)
}

// GetOracle is a free data retrieval call binding the contract method 0x10d3d22e.
//
// Solidity: function getOracle(address collateral) view returns(uint8 oracleType, uint8 targetType, bytes oracleData, bytes targetData)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetOracle(collateral common.Address) (struct {
	OracleType uint8
	TargetType uint8
	OracleData []byte
	TargetData []byte
}, error) {
	return _AngleTransmuter.Contract.GetOracle(&_AngleTransmuter.CallOpts, collateral)
}

// GetOracleValues is a free data retrieval call binding the contract method 0x38c269eb.
//
// Solidity: function getOracleValues(address collateral) view returns(uint256 mint, uint256 burn, uint256 ratio, uint256 minRatio, uint256 redemption)
func (_AngleTransmuter *AngleTransmuterCaller) GetOracleValues(opts *bind.CallOpts, collateral common.Address) (struct {
	Mint       *big.Int
	Burn       *big.Int
	Ratio      *big.Int
	MinRatio   *big.Int
	Redemption *big.Int
}, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getOracleValues", collateral)

	outstruct := new(struct {
		Mint       *big.Int
		Burn       *big.Int
		Ratio      *big.Int
		MinRatio   *big.Int
		Redemption *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Mint = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Burn = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Ratio = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.MinRatio = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.Redemption = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetOracleValues is a free data retrieval call binding the contract method 0x38c269eb.
//
// Solidity: function getOracleValues(address collateral) view returns(uint256 mint, uint256 burn, uint256 ratio, uint256 minRatio, uint256 redemption)
func (_AngleTransmuter *AngleTransmuterSession) GetOracleValues(collateral common.Address) (struct {
	Mint       *big.Int
	Burn       *big.Int
	Ratio      *big.Int
	MinRatio   *big.Int
	Redemption *big.Int
}, error) {
	return _AngleTransmuter.Contract.GetOracleValues(&_AngleTransmuter.CallOpts, collateral)
}

// GetOracleValues is a free data retrieval call binding the contract method 0x38c269eb.
//
// Solidity: function getOracleValues(address collateral) view returns(uint256 mint, uint256 burn, uint256 ratio, uint256 minRatio, uint256 redemption)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetOracleValues(collateral common.Address) (struct {
	Mint       *big.Int
	Burn       *big.Int
	Ratio      *big.Int
	MinRatio   *big.Int
	Redemption *big.Int
}, error) {
	return _AngleTransmuter.Contract.GetOracleValues(&_AngleTransmuter.CallOpts, collateral)
}

// GetRedemptionFees is a free data retrieval call binding the contract method 0xadc9d1f7.
//
// Solidity: function getRedemptionFees() view returns(uint64[] xRedemptionCurve, int64[] yRedemptionCurve)
func (_AngleTransmuter *AngleTransmuterCaller) GetRedemptionFees(opts *bind.CallOpts) (struct {
	XRedemptionCurve []uint64
	YRedemptionCurve []int64
}, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getRedemptionFees")

	outstruct := new(struct {
		XRedemptionCurve []uint64
		YRedemptionCurve []int64
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.XRedemptionCurve = *abi.ConvertType(out[0], new([]uint64)).(*[]uint64)
	outstruct.YRedemptionCurve = *abi.ConvertType(out[1], new([]int64)).(*[]int64)

	return *outstruct, err

}

// GetRedemptionFees is a free data retrieval call binding the contract method 0xadc9d1f7.
//
// Solidity: function getRedemptionFees() view returns(uint64[] xRedemptionCurve, int64[] yRedemptionCurve)
func (_AngleTransmuter *AngleTransmuterSession) GetRedemptionFees() (struct {
	XRedemptionCurve []uint64
	YRedemptionCurve []int64
}, error) {
	return _AngleTransmuter.Contract.GetRedemptionFees(&_AngleTransmuter.CallOpts)
}

// GetRedemptionFees is a free data retrieval call binding the contract method 0xadc9d1f7.
//
// Solidity: function getRedemptionFees() view returns(uint64[] xRedemptionCurve, int64[] yRedemptionCurve)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetRedemptionFees() (struct {
	XRedemptionCurve []uint64
	YRedemptionCurve []int64
}, error) {
	return _AngleTransmuter.Contract.GetRedemptionFees(&_AngleTransmuter.CallOpts)
}

// GetTotalIssued is a free data retrieval call binding the contract method 0x8db9653f.
//
// Solidity: function getTotalIssued() view returns(uint256)
func (_AngleTransmuter *AngleTransmuterCaller) GetTotalIssued(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "getTotalIssued")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetTotalIssued is a free data retrieval call binding the contract method 0x8db9653f.
//
// Solidity: function getTotalIssued() view returns(uint256)
func (_AngleTransmuter *AngleTransmuterSession) GetTotalIssued() (*big.Int, error) {
	return _AngleTransmuter.Contract.GetTotalIssued(&_AngleTransmuter.CallOpts)
}

// GetTotalIssued is a free data retrieval call binding the contract method 0x8db9653f.
//
// Solidity: function getTotalIssued() view returns(uint256)
func (_AngleTransmuter *AngleTransmuterCallerSession) GetTotalIssued() (*big.Int, error) {
	return _AngleTransmuter.Contract.GetTotalIssued(&_AngleTransmuter.CallOpts)
}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AngleTransmuter *AngleTransmuterCaller) Implementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "implementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AngleTransmuter *AngleTransmuterSession) Implementation() (common.Address, error) {
	return _AngleTransmuter.Contract.Implementation(&_AngleTransmuter.CallOpts)
}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AngleTransmuter *AngleTransmuterCallerSession) Implementation() (common.Address, error) {
	return _AngleTransmuter.Contract.Implementation(&_AngleTransmuter.CallOpts)
}

// IsPaused is a free data retrieval call binding the contract method 0x0d126627.
//
// Solidity: function isPaused(address collateral, uint8 action) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCaller) IsPaused(opts *bind.CallOpts, collateral common.Address, action uint8) (bool, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "isPaused", collateral, action)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPaused is a free data retrieval call binding the contract method 0x0d126627.
//
// Solidity: function isPaused(address collateral, uint8 action) view returns(bool)
func (_AngleTransmuter *AngleTransmuterSession) IsPaused(collateral common.Address, action uint8) (bool, error) {
	return _AngleTransmuter.Contract.IsPaused(&_AngleTransmuter.CallOpts, collateral, action)
}

// IsPaused is a free data retrieval call binding the contract method 0x0d126627.
//
// Solidity: function isPaused(address collateral, uint8 action) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCallerSession) IsPaused(collateral common.Address, action uint8) (bool, error) {
	return _AngleTransmuter.Contract.IsPaused(&_AngleTransmuter.CallOpts, collateral, action)
}

// IsTrusted is a free data retrieval call binding the contract method 0x96d64879.
//
// Solidity: function isTrusted(address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCaller) IsTrusted(opts *bind.CallOpts, sender common.Address) (bool, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "isTrusted", sender)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTrusted is a free data retrieval call binding the contract method 0x96d64879.
//
// Solidity: function isTrusted(address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterSession) IsTrusted(sender common.Address) (bool, error) {
	return _AngleTransmuter.Contract.IsTrusted(&_AngleTransmuter.CallOpts, sender)
}

// IsTrusted is a free data retrieval call binding the contract method 0x96d64879.
//
// Solidity: function isTrusted(address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCallerSession) IsTrusted(sender common.Address) (bool, error) {
	return _AngleTransmuter.Contract.IsTrusted(&_AngleTransmuter.CallOpts, sender)
}

// IsTrustedSeller is a free data retrieval call binding the contract method 0xfe7d0c54.
//
// Solidity: function isTrustedSeller(address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCaller) IsTrustedSeller(opts *bind.CallOpts, sender common.Address) (bool, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "isTrustedSeller", sender)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTrustedSeller is a free data retrieval call binding the contract method 0xfe7d0c54.
//
// Solidity: function isTrustedSeller(address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterSession) IsTrustedSeller(sender common.Address) (bool, error) {
	return _AngleTransmuter.Contract.IsTrustedSeller(&_AngleTransmuter.CallOpts, sender)
}

// IsTrustedSeller is a free data retrieval call binding the contract method 0xfe7d0c54.
//
// Solidity: function isTrustedSeller(address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCallerSession) IsTrustedSeller(sender common.Address) (bool, error) {
	return _AngleTransmuter.Contract.IsTrustedSeller(&_AngleTransmuter.CallOpts, sender)
}

// IsValidSelector is a free data retrieval call binding the contract method 0x77dc3429.
//
// Solidity: function isValidSelector(bytes4 selector) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCaller) IsValidSelector(opts *bind.CallOpts, selector [4]byte) (bool, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "isValidSelector", selector)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsValidSelector is a free data retrieval call binding the contract method 0x77dc3429.
//
// Solidity: function isValidSelector(bytes4 selector) view returns(bool)
func (_AngleTransmuter *AngleTransmuterSession) IsValidSelector(selector [4]byte) (bool, error) {
	return _AngleTransmuter.Contract.IsValidSelector(&_AngleTransmuter.CallOpts, selector)
}

// IsValidSelector is a free data retrieval call binding the contract method 0x77dc3429.
//
// Solidity: function isValidSelector(bytes4 selector) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCallerSession) IsValidSelector(selector [4]byte) (bool, error) {
	return _AngleTransmuter.Contract.IsValidSelector(&_AngleTransmuter.CallOpts, selector)
}

// IsWhitelistedCollateral is a free data retrieval call binding the contract method 0xf9839d89.
//
// Solidity: function isWhitelistedCollateral(address collateral) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCaller) IsWhitelistedCollateral(opts *bind.CallOpts, collateral common.Address) (bool, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "isWhitelistedCollateral", collateral)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsWhitelistedCollateral is a free data retrieval call binding the contract method 0xf9839d89.
//
// Solidity: function isWhitelistedCollateral(address collateral) view returns(bool)
func (_AngleTransmuter *AngleTransmuterSession) IsWhitelistedCollateral(collateral common.Address) (bool, error) {
	return _AngleTransmuter.Contract.IsWhitelistedCollateral(&_AngleTransmuter.CallOpts, collateral)
}

// IsWhitelistedCollateral is a free data retrieval call binding the contract method 0xf9839d89.
//
// Solidity: function isWhitelistedCollateral(address collateral) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCallerSession) IsWhitelistedCollateral(collateral common.Address) (bool, error) {
	return _AngleTransmuter.Contract.IsWhitelistedCollateral(&_AngleTransmuter.CallOpts, collateral)
}

// IsWhitelistedForType is a free data retrieval call binding the contract method 0x99eeca49.
//
// Solidity: function isWhitelistedForType(uint8 whitelistType, address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCaller) IsWhitelistedForType(opts *bind.CallOpts, whitelistType uint8, sender common.Address) (bool, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "isWhitelistedForType", whitelistType, sender)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsWhitelistedForType is a free data retrieval call binding the contract method 0x99eeca49.
//
// Solidity: function isWhitelistedForType(uint8 whitelistType, address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterSession) IsWhitelistedForType(whitelistType uint8, sender common.Address) (bool, error) {
	return _AngleTransmuter.Contract.IsWhitelistedForType(&_AngleTransmuter.CallOpts, whitelistType, sender)
}

// IsWhitelistedForType is a free data retrieval call binding the contract method 0x99eeca49.
//
// Solidity: function isWhitelistedForType(uint8 whitelistType, address sender) view returns(bool)
func (_AngleTransmuter *AngleTransmuterCallerSession) IsWhitelistedForType(whitelistType uint8, sender common.Address) (bool, error) {
	return _AngleTransmuter.Contract.IsWhitelistedForType(&_AngleTransmuter.CallOpts, whitelistType, sender)
}

// QuoteIn is a free data retrieval call binding the contract method 0x4583aea6.
//
// Solidity: function quoteIn(uint256 amountIn, address tokenIn, address tokenOut) view returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterCaller) QuoteIn(opts *bind.CallOpts, amountIn *big.Int, tokenIn common.Address, tokenOut common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "quoteIn", amountIn, tokenIn, tokenOut)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QuoteIn is a free data retrieval call binding the contract method 0x4583aea6.
//
// Solidity: function quoteIn(uint256 amountIn, address tokenIn, address tokenOut) view returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterSession) QuoteIn(amountIn *big.Int, tokenIn common.Address, tokenOut common.Address) (*big.Int, error) {
	return _AngleTransmuter.Contract.QuoteIn(&_AngleTransmuter.CallOpts, amountIn, tokenIn, tokenOut)
}

// QuoteIn is a free data retrieval call binding the contract method 0x4583aea6.
//
// Solidity: function quoteIn(uint256 amountIn, address tokenIn, address tokenOut) view returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterCallerSession) QuoteIn(amountIn *big.Int, tokenIn common.Address, tokenOut common.Address) (*big.Int, error) {
	return _AngleTransmuter.Contract.QuoteIn(&_AngleTransmuter.CallOpts, amountIn, tokenIn, tokenOut)
}

// QuoteOut is a free data retrieval call binding the contract method 0x9525f3ab.
//
// Solidity: function quoteOut(uint256 amountOut, address tokenIn, address tokenOut) view returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterCaller) QuoteOut(opts *bind.CallOpts, amountOut *big.Int, tokenIn common.Address, tokenOut common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "quoteOut", amountOut, tokenIn, tokenOut)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QuoteOut is a free data retrieval call binding the contract method 0x9525f3ab.
//
// Solidity: function quoteOut(uint256 amountOut, address tokenIn, address tokenOut) view returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterSession) QuoteOut(amountOut *big.Int, tokenIn common.Address, tokenOut common.Address) (*big.Int, error) {
	return _AngleTransmuter.Contract.QuoteOut(&_AngleTransmuter.CallOpts, amountOut, tokenIn, tokenOut)
}

// QuoteOut is a free data retrieval call binding the contract method 0x9525f3ab.
//
// Solidity: function quoteOut(uint256 amountOut, address tokenIn, address tokenOut) view returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterCallerSession) QuoteOut(amountOut *big.Int, tokenIn common.Address, tokenOut common.Address) (*big.Int, error) {
	return _AngleTransmuter.Contract.QuoteOut(&_AngleTransmuter.CallOpts, amountOut, tokenIn, tokenOut)
}

// QuoteRedemptionCurve is a free data retrieval call binding the contract method 0xd703a0cd.
//
// Solidity: function quoteRedemptionCurve(uint256 amount) view returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterCaller) QuoteRedemptionCurve(opts *bind.CallOpts, amount *big.Int) (struct {
	Tokens  []common.Address
	Amounts []*big.Int
}, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "quoteRedemptionCurve", amount)

	outstruct := new(struct {
		Tokens  []common.Address
		Amounts []*big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Tokens = *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)
	outstruct.Amounts = *abi.ConvertType(out[1], new([]*big.Int)).(*[]*big.Int)

	return *outstruct, err

}

// QuoteRedemptionCurve is a free data retrieval call binding the contract method 0xd703a0cd.
//
// Solidity: function quoteRedemptionCurve(uint256 amount) view returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterSession) QuoteRedemptionCurve(amount *big.Int) (struct {
	Tokens  []common.Address
	Amounts []*big.Int
}, error) {
	return _AngleTransmuter.Contract.QuoteRedemptionCurve(&_AngleTransmuter.CallOpts, amount)
}

// QuoteRedemptionCurve is a free data retrieval call binding the contract method 0xd703a0cd.
//
// Solidity: function quoteRedemptionCurve(uint256 amount) view returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterCallerSession) QuoteRedemptionCurve(amount *big.Int) (struct {
	Tokens  []common.Address
	Amounts []*big.Int
}, error) {
	return _AngleTransmuter.Contract.QuoteRedemptionCurve(&_AngleTransmuter.CallOpts, amount)
}

// TokenP is a free data retrieval call binding the contract method 0x1978a5ed.
//
// Solidity: function tokenP() view returns(address)
func (_AngleTransmuter *AngleTransmuterCaller) TokenP(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AngleTransmuter.contract.Call(opts, &out, "tokenP")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenP is a free data retrieval call binding the contract method 0x1978a5ed.
//
// Solidity: function tokenP() view returns(address)
func (_AngleTransmuter *AngleTransmuterSession) TokenP() (common.Address, error) {
	return _AngleTransmuter.Contract.TokenP(&_AngleTransmuter.CallOpts)
}

// TokenP is a free data retrieval call binding the contract method 0x1978a5ed.
//
// Solidity: function tokenP() view returns(address)
func (_AngleTransmuter *AngleTransmuterCallerSession) TokenP() (common.Address, error) {
	return _AngleTransmuter.Contract.TokenP(&_AngleTransmuter.CallOpts)
}

// AddCollateral is a paid mutator transaction binding the contract method 0xf0d2d5a8.
//
// Solidity: function addCollateral(address collateral) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) AddCollateral(opts *bind.TransactOpts, collateral common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "addCollateral", collateral)
}

// AddCollateral is a paid mutator transaction binding the contract method 0xf0d2d5a8.
//
// Solidity: function addCollateral(address collateral) returns()
func (_AngleTransmuter *AngleTransmuterSession) AddCollateral(collateral common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.AddCollateral(&_AngleTransmuter.TransactOpts, collateral)
}

// AddCollateral is a paid mutator transaction binding the contract method 0xf0d2d5a8.
//
// Solidity: function addCollateral(address collateral) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) AddCollateral(collateral common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.AddCollateral(&_AngleTransmuter.TransactOpts, collateral)
}

// AdjustStablecoins is a paid mutator transaction binding the contract method 0xc1cdee7e.
//
// Solidity: function adjustStablecoins(address collateral, uint128 amount, bool increase) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) AdjustStablecoins(opts *bind.TransactOpts, collateral common.Address, amount *big.Int, increase bool) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "adjustStablecoins", collateral, amount, increase)
}

// AdjustStablecoins is a paid mutator transaction binding the contract method 0xc1cdee7e.
//
// Solidity: function adjustStablecoins(address collateral, uint128 amount, bool increase) returns()
func (_AngleTransmuter *AngleTransmuterSession) AdjustStablecoins(collateral common.Address, amount *big.Int, increase bool) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.AdjustStablecoins(&_AngleTransmuter.TransactOpts, collateral, amount, increase)
}

// AdjustStablecoins is a paid mutator transaction binding the contract method 0xc1cdee7e.
//
// Solidity: function adjustStablecoins(address collateral, uint128 amount, bool increase) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) AdjustStablecoins(collateral common.Address, amount *big.Int, increase bool) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.AdjustStablecoins(&_AngleTransmuter.TransactOpts, collateral, amount, increase)
}

// ChangeAllowance is a paid mutator transaction binding the contract method 0x87c8ab7a.
//
// Solidity: function changeAllowance(address token, address spender, uint256 amount) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) ChangeAllowance(opts *bind.TransactOpts, token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "changeAllowance", token, spender, amount)
}

// ChangeAllowance is a paid mutator transaction binding the contract method 0x87c8ab7a.
//
// Solidity: function changeAllowance(address token, address spender, uint256 amount) returns()
func (_AngleTransmuter *AngleTransmuterSession) ChangeAllowance(token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.ChangeAllowance(&_AngleTransmuter.TransactOpts, token, spender, amount)
}

// ChangeAllowance is a paid mutator transaction binding the contract method 0x87c8ab7a.
//
// Solidity: function changeAllowance(address token, address spender, uint256 amount) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) ChangeAllowance(token common.Address, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.ChangeAllowance(&_AngleTransmuter.TransactOpts, token, spender, amount)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) DiamondCut(opts *bind.TransactOpts, _diamondCut []DummyDiamondImplementationTuple6871229, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "diamondCut", _diamondCut, _init, _calldata)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_AngleTransmuter *AngleTransmuterSession) DiamondCut(_diamondCut []DummyDiamondImplementationTuple6871229, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.DiamondCut(&_AngleTransmuter.TransactOpts, _diamondCut, _init, _calldata)
}

// DiamondCut is a paid mutator transaction binding the contract method 0x1f931c1c.
//
// Solidity: function diamondCut((address,uint8,bytes4[])[] _diamondCut, address _init, bytes _calldata) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) DiamondCut(_diamondCut []DummyDiamondImplementationTuple6871229, _init common.Address, _calldata []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.DiamondCut(&_AngleTransmuter.TransactOpts, _diamondCut, _init, _calldata)
}

// IsWhitelistedForCollateral is a paid mutator transaction binding the contract method 0xa52aefd4.
//
// Solidity: function isWhitelistedForCollateral(address collateral, address sender) returns(bool)
func (_AngleTransmuter *AngleTransmuterTransactor) IsWhitelistedForCollateral(opts *bind.TransactOpts, collateral common.Address, sender common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "isWhitelistedForCollateral", collateral, sender)
}

// IsWhitelistedForCollateral is a paid mutator transaction binding the contract method 0xa52aefd4.
//
// Solidity: function isWhitelistedForCollateral(address collateral, address sender) returns(bool)
func (_AngleTransmuter *AngleTransmuterSession) IsWhitelistedForCollateral(collateral common.Address, sender common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.IsWhitelistedForCollateral(&_AngleTransmuter.TransactOpts, collateral, sender)
}

// IsWhitelistedForCollateral is a paid mutator transaction binding the contract method 0xa52aefd4.
//
// Solidity: function isWhitelistedForCollateral(address collateral, address sender) returns(bool)
func (_AngleTransmuter *AngleTransmuterTransactorSession) IsWhitelistedForCollateral(collateral common.Address, sender common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.IsWhitelistedForCollateral(&_AngleTransmuter.TransactOpts, collateral, sender)
}

// RecoverERC20 is a paid mutator transaction binding the contract method 0x5c3eebda.
//
// Solidity: function recoverERC20(address collateral, address token, address to, uint256 amount) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) RecoverERC20(opts *bind.TransactOpts, collateral common.Address, token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "recoverERC20", collateral, token, to, amount)
}

// RecoverERC20 is a paid mutator transaction binding the contract method 0x5c3eebda.
//
// Solidity: function recoverERC20(address collateral, address token, address to, uint256 amount) returns()
func (_AngleTransmuter *AngleTransmuterSession) RecoverERC20(collateral common.Address, token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.RecoverERC20(&_AngleTransmuter.TransactOpts, collateral, token, to, amount)
}

// RecoverERC20 is a paid mutator transaction binding the contract method 0x5c3eebda.
//
// Solidity: function recoverERC20(address collateral, address token, address to, uint256 amount) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) RecoverERC20(collateral common.Address, token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.RecoverERC20(&_AngleTransmuter.TransactOpts, collateral, token, to, amount)
}

// Redeem is a paid mutator transaction binding the contract method 0x815822c1.
//
// Solidity: function redeem(uint256 amount, address receiver, uint256 deadline, uint256[] minAmountOuts) returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterTransactor) Redeem(opts *bind.TransactOpts, amount *big.Int, receiver common.Address, deadline *big.Int, minAmountOuts []*big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "redeem", amount, receiver, deadline, minAmountOuts)
}

// Redeem is a paid mutator transaction binding the contract method 0x815822c1.
//
// Solidity: function redeem(uint256 amount, address receiver, uint256 deadline, uint256[] minAmountOuts) returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterSession) Redeem(amount *big.Int, receiver common.Address, deadline *big.Int, minAmountOuts []*big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.Redeem(&_AngleTransmuter.TransactOpts, amount, receiver, deadline, minAmountOuts)
}

// Redeem is a paid mutator transaction binding the contract method 0x815822c1.
//
// Solidity: function redeem(uint256 amount, address receiver, uint256 deadline, uint256[] minAmountOuts) returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterTransactorSession) Redeem(amount *big.Int, receiver common.Address, deadline *big.Int, minAmountOuts []*big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.Redeem(&_AngleTransmuter.TransactOpts, amount, receiver, deadline, minAmountOuts)
}

// RedeemWithForfeit is a paid mutator transaction binding the contract method 0x2e7639bc.
//
// Solidity: function redeemWithForfeit(uint256 amount, address receiver, uint256 deadline, uint256[] minAmountOuts, address[] forfeitTokens) returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterTransactor) RedeemWithForfeit(opts *bind.TransactOpts, amount *big.Int, receiver common.Address, deadline *big.Int, minAmountOuts []*big.Int, forfeitTokens []common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "redeemWithForfeit", amount, receiver, deadline, minAmountOuts, forfeitTokens)
}

// RedeemWithForfeit is a paid mutator transaction binding the contract method 0x2e7639bc.
//
// Solidity: function redeemWithForfeit(uint256 amount, address receiver, uint256 deadline, uint256[] minAmountOuts, address[] forfeitTokens) returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterSession) RedeemWithForfeit(amount *big.Int, receiver common.Address, deadline *big.Int, minAmountOuts []*big.Int, forfeitTokens []common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.RedeemWithForfeit(&_AngleTransmuter.TransactOpts, amount, receiver, deadline, minAmountOuts, forfeitTokens)
}

// RedeemWithForfeit is a paid mutator transaction binding the contract method 0x2e7639bc.
//
// Solidity: function redeemWithForfeit(uint256 amount, address receiver, uint256 deadline, uint256[] minAmountOuts, address[] forfeitTokens) returns(address[] tokens, uint256[] amounts)
func (_AngleTransmuter *AngleTransmuterTransactorSession) RedeemWithForfeit(amount *big.Int, receiver common.Address, deadline *big.Int, minAmountOuts []*big.Int, forfeitTokens []common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.RedeemWithForfeit(&_AngleTransmuter.TransactOpts, amount, receiver, deadline, minAmountOuts, forfeitTokens)
}

// RevokeCollateral is a paid mutator transaction binding the contract method 0x1f0ec8ee.
//
// Solidity: function revokeCollateral(address collateral) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) RevokeCollateral(opts *bind.TransactOpts, collateral common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "revokeCollateral", collateral)
}

// RevokeCollateral is a paid mutator transaction binding the contract method 0x1f0ec8ee.
//
// Solidity: function revokeCollateral(address collateral) returns()
func (_AngleTransmuter *AngleTransmuterSession) RevokeCollateral(collateral common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.RevokeCollateral(&_AngleTransmuter.TransactOpts, collateral)
}

// RevokeCollateral is a paid mutator transaction binding the contract method 0x1f0ec8ee.
//
// Solidity: function revokeCollateral(address collateral) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) RevokeCollateral(collateral common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.RevokeCollateral(&_AngleTransmuter.TransactOpts, collateral)
}

// SellRewards is a paid mutator transaction binding the contract method 0x05b41934.
//
// Solidity: function sellRewards(uint256 minAmountOut, bytes payload) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterTransactor) SellRewards(opts *bind.TransactOpts, minAmountOut *big.Int, payload []byte) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "sellRewards", minAmountOut, payload)
}

// SellRewards is a paid mutator transaction binding the contract method 0x05b41934.
//
// Solidity: function sellRewards(uint256 minAmountOut, bytes payload) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterSession) SellRewards(minAmountOut *big.Int, payload []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SellRewards(&_AngleTransmuter.TransactOpts, minAmountOut, payload)
}

// SellRewards is a paid mutator transaction binding the contract method 0x05b41934.
//
// Solidity: function sellRewards(uint256 minAmountOut, bytes payload) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterTransactorSession) SellRewards(minAmountOut *big.Int, payload []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SellRewards(&_AngleTransmuter.TransactOpts, minAmountOut, payload)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address _newAccessControlManager) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) SetAccessControlManager(opts *bind.TransactOpts, _newAccessControlManager common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "setAccessControlManager", _newAccessControlManager)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address _newAccessControlManager) returns()
func (_AngleTransmuter *AngleTransmuterSession) SetAccessControlManager(_newAccessControlManager common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetAccessControlManager(&_AngleTransmuter.TransactOpts, _newAccessControlManager)
}

// SetAccessControlManager is a paid mutator transaction binding the contract method 0x0e32cb86.
//
// Solidity: function setAccessControlManager(address _newAccessControlManager) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) SetAccessControlManager(_newAccessControlManager common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetAccessControlManager(&_AngleTransmuter.TransactOpts, _newAccessControlManager)
}

// SetCollateralManager is a paid mutator transaction binding the contract method 0x81ee2deb.
//
// Solidity: function setCollateralManager(address collateral, (address[],bytes) managerData) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) SetCollateralManager(opts *bind.TransactOpts, collateral common.Address, managerData DummyDiamondImplementationTuple5479340) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "setCollateralManager", collateral, managerData)
}

// SetCollateralManager is a paid mutator transaction binding the contract method 0x81ee2deb.
//
// Solidity: function setCollateralManager(address collateral, (address[],bytes) managerData) returns()
func (_AngleTransmuter *AngleTransmuterSession) SetCollateralManager(collateral common.Address, managerData DummyDiamondImplementationTuple5479340) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetCollateralManager(&_AngleTransmuter.TransactOpts, collateral, managerData)
}

// SetCollateralManager is a paid mutator transaction binding the contract method 0x81ee2deb.
//
// Solidity: function setCollateralManager(address collateral, (address[],bytes) managerData) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) SetCollateralManager(collateral common.Address, managerData DummyDiamondImplementationTuple5479340) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetCollateralManager(&_AngleTransmuter.TransactOpts, collateral, managerData)
}

// SetDummyImplementation is a paid mutator transaction binding the contract method 0xc39aa07d.
//
// Solidity: function setDummyImplementation(address _implementation) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) SetDummyImplementation(opts *bind.TransactOpts, _implementation common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "setDummyImplementation", _implementation)
}

// SetDummyImplementation is a paid mutator transaction binding the contract method 0xc39aa07d.
//
// Solidity: function setDummyImplementation(address _implementation) returns()
func (_AngleTransmuter *AngleTransmuterSession) SetDummyImplementation(_implementation common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetDummyImplementation(&_AngleTransmuter.TransactOpts, _implementation)
}

// SetDummyImplementation is a paid mutator transaction binding the contract method 0xc39aa07d.
//
// Solidity: function setDummyImplementation(address _implementation) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) SetDummyImplementation(_implementation common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetDummyImplementation(&_AngleTransmuter.TransactOpts, _implementation)
}

// SetFees is a paid mutator transaction binding the contract method 0x629feb62.
//
// Solidity: function setFees(address collateral, uint64[] xFee, int64[] yFee, bool mint) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) SetFees(opts *bind.TransactOpts, collateral common.Address, xFee []uint64, yFee []int64, mint bool) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "setFees", collateral, xFee, yFee, mint)
}

// SetFees is a paid mutator transaction binding the contract method 0x629feb62.
//
// Solidity: function setFees(address collateral, uint64[] xFee, int64[] yFee, bool mint) returns()
func (_AngleTransmuter *AngleTransmuterSession) SetFees(collateral common.Address, xFee []uint64, yFee []int64, mint bool) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetFees(&_AngleTransmuter.TransactOpts, collateral, xFee, yFee, mint)
}

// SetFees is a paid mutator transaction binding the contract method 0x629feb62.
//
// Solidity: function setFees(address collateral, uint64[] xFee, int64[] yFee, bool mint) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) SetFees(collateral common.Address, xFee []uint64, yFee []int64, mint bool) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetFees(&_AngleTransmuter.TransactOpts, collateral, xFee, yFee, mint)
}

// SetOracle is a paid mutator transaction binding the contract method 0xb13b0847.
//
// Solidity: function setOracle(address collateral, bytes oracleConfig) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) SetOracle(opts *bind.TransactOpts, collateral common.Address, oracleConfig []byte) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "setOracle", collateral, oracleConfig)
}

// SetOracle is a paid mutator transaction binding the contract method 0xb13b0847.
//
// Solidity: function setOracle(address collateral, bytes oracleConfig) returns()
func (_AngleTransmuter *AngleTransmuterSession) SetOracle(collateral common.Address, oracleConfig []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetOracle(&_AngleTransmuter.TransactOpts, collateral, oracleConfig)
}

// SetOracle is a paid mutator transaction binding the contract method 0xb13b0847.
//
// Solidity: function setOracle(address collateral, bytes oracleConfig) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) SetOracle(collateral common.Address, oracleConfig []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetOracle(&_AngleTransmuter.TransactOpts, collateral, oracleConfig)
}

// SetRedemptionCurveParams is a paid mutator transaction binding the contract method 0x4eec47b9.
//
// Solidity: function setRedemptionCurveParams(uint64[] xFee, int64[] yFee) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) SetRedemptionCurveParams(opts *bind.TransactOpts, xFee []uint64, yFee []int64) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "setRedemptionCurveParams", xFee, yFee)
}

// SetRedemptionCurveParams is a paid mutator transaction binding the contract method 0x4eec47b9.
//
// Solidity: function setRedemptionCurveParams(uint64[] xFee, int64[] yFee) returns()
func (_AngleTransmuter *AngleTransmuterSession) SetRedemptionCurveParams(xFee []uint64, yFee []int64) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetRedemptionCurveParams(&_AngleTransmuter.TransactOpts, xFee, yFee)
}

// SetRedemptionCurveParams is a paid mutator transaction binding the contract method 0x4eec47b9.
//
// Solidity: function setRedemptionCurveParams(uint64[] xFee, int64[] yFee) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) SetRedemptionCurveParams(xFee []uint64, yFee []int64) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetRedemptionCurveParams(&_AngleTransmuter.TransactOpts, xFee, yFee)
}

// SetWhitelistStatus is a paid mutator transaction binding the contract method 0x1b0c7182.
//
// Solidity: function setWhitelistStatus(address collateral, uint8 whitelistStatus, bytes whitelistData) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) SetWhitelistStatus(opts *bind.TransactOpts, collateral common.Address, whitelistStatus uint8, whitelistData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "setWhitelistStatus", collateral, whitelistStatus, whitelistData)
}

// SetWhitelistStatus is a paid mutator transaction binding the contract method 0x1b0c7182.
//
// Solidity: function setWhitelistStatus(address collateral, uint8 whitelistStatus, bytes whitelistData) returns()
func (_AngleTransmuter *AngleTransmuterSession) SetWhitelistStatus(collateral common.Address, whitelistStatus uint8, whitelistData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetWhitelistStatus(&_AngleTransmuter.TransactOpts, collateral, whitelistStatus, whitelistData)
}

// SetWhitelistStatus is a paid mutator transaction binding the contract method 0x1b0c7182.
//
// Solidity: function setWhitelistStatus(address collateral, uint8 whitelistStatus, bytes whitelistData) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) SetWhitelistStatus(collateral common.Address, whitelistStatus uint8, whitelistData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SetWhitelistStatus(&_AngleTransmuter.TransactOpts, collateral, whitelistStatus, whitelistData)
}

// SwapExactInput is a paid mutator transaction binding the contract method 0x3b6a1fe0.
//
// Solidity: function swapExactInput(uint256 amountIn, uint256 amountOutMin, address tokenIn, address tokenOut, address to, uint256 deadline) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterTransactor) SwapExactInput(opts *bind.TransactOpts, amountIn *big.Int, amountOutMin *big.Int, tokenIn common.Address, tokenOut common.Address, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "swapExactInput", amountIn, amountOutMin, tokenIn, tokenOut, to, deadline)
}

// SwapExactInput is a paid mutator transaction binding the contract method 0x3b6a1fe0.
//
// Solidity: function swapExactInput(uint256 amountIn, uint256 amountOutMin, address tokenIn, address tokenOut, address to, uint256 deadline) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterSession) SwapExactInput(amountIn *big.Int, amountOutMin *big.Int, tokenIn common.Address, tokenOut common.Address, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SwapExactInput(&_AngleTransmuter.TransactOpts, amountIn, amountOutMin, tokenIn, tokenOut, to, deadline)
}

// SwapExactInput is a paid mutator transaction binding the contract method 0x3b6a1fe0.
//
// Solidity: function swapExactInput(uint256 amountIn, uint256 amountOutMin, address tokenIn, address tokenOut, address to, uint256 deadline) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterTransactorSession) SwapExactInput(amountIn *big.Int, amountOutMin *big.Int, tokenIn common.Address, tokenOut common.Address, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SwapExactInput(&_AngleTransmuter.TransactOpts, amountIn, amountOutMin, tokenIn, tokenOut, to, deadline)
}

// SwapExactInputWithPermit is a paid mutator transaction binding the contract method 0xd92c6cb2.
//
// Solidity: function swapExactInputWithPermit(uint256 amountIn, uint256 amountOutMin, address tokenIn, address to, uint256 deadline, bytes permitData) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterTransactor) SwapExactInputWithPermit(opts *bind.TransactOpts, amountIn *big.Int, amountOutMin *big.Int, tokenIn common.Address, to common.Address, deadline *big.Int, permitData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "swapExactInputWithPermit", amountIn, amountOutMin, tokenIn, to, deadline, permitData)
}

// SwapExactInputWithPermit is a paid mutator transaction binding the contract method 0xd92c6cb2.
//
// Solidity: function swapExactInputWithPermit(uint256 amountIn, uint256 amountOutMin, address tokenIn, address to, uint256 deadline, bytes permitData) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterSession) SwapExactInputWithPermit(amountIn *big.Int, amountOutMin *big.Int, tokenIn common.Address, to common.Address, deadline *big.Int, permitData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SwapExactInputWithPermit(&_AngleTransmuter.TransactOpts, amountIn, amountOutMin, tokenIn, to, deadline, permitData)
}

// SwapExactInputWithPermit is a paid mutator transaction binding the contract method 0xd92c6cb2.
//
// Solidity: function swapExactInputWithPermit(uint256 amountIn, uint256 amountOutMin, address tokenIn, address to, uint256 deadline, bytes permitData) returns(uint256 amountOut)
func (_AngleTransmuter *AngleTransmuterTransactorSession) SwapExactInputWithPermit(amountIn *big.Int, amountOutMin *big.Int, tokenIn common.Address, to common.Address, deadline *big.Int, permitData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SwapExactInputWithPermit(&_AngleTransmuter.TransactOpts, amountIn, amountOutMin, tokenIn, to, deadline, permitData)
}

// SwapExactOutput is a paid mutator transaction binding the contract method 0xb92567fa.
//
// Solidity: function swapExactOutput(uint256 amountOut, uint256 amountInMax, address tokenIn, address tokenOut, address to, uint256 deadline) returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterTransactor) SwapExactOutput(opts *bind.TransactOpts, amountOut *big.Int, amountInMax *big.Int, tokenIn common.Address, tokenOut common.Address, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "swapExactOutput", amountOut, amountInMax, tokenIn, tokenOut, to, deadline)
}

// SwapExactOutput is a paid mutator transaction binding the contract method 0xb92567fa.
//
// Solidity: function swapExactOutput(uint256 amountOut, uint256 amountInMax, address tokenIn, address tokenOut, address to, uint256 deadline) returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterSession) SwapExactOutput(amountOut *big.Int, amountInMax *big.Int, tokenIn common.Address, tokenOut common.Address, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SwapExactOutput(&_AngleTransmuter.TransactOpts, amountOut, amountInMax, tokenIn, tokenOut, to, deadline)
}

// SwapExactOutput is a paid mutator transaction binding the contract method 0xb92567fa.
//
// Solidity: function swapExactOutput(uint256 amountOut, uint256 amountInMax, address tokenIn, address tokenOut, address to, uint256 deadline) returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterTransactorSession) SwapExactOutput(amountOut *big.Int, amountInMax *big.Int, tokenIn common.Address, tokenOut common.Address, to common.Address, deadline *big.Int) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SwapExactOutput(&_AngleTransmuter.TransactOpts, amountOut, amountInMax, tokenIn, tokenOut, to, deadline)
}

// SwapExactOutputWithPermit is a paid mutator transaction binding the contract method 0xc10a6287.
//
// Solidity: function swapExactOutputWithPermit(uint256 amountOut, uint256 amountInMax, address tokenIn, address to, uint256 deadline, bytes permitData) returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterTransactor) SwapExactOutputWithPermit(opts *bind.TransactOpts, amountOut *big.Int, amountInMax *big.Int, tokenIn common.Address, to common.Address, deadline *big.Int, permitData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "swapExactOutputWithPermit", amountOut, amountInMax, tokenIn, to, deadline, permitData)
}

// SwapExactOutputWithPermit is a paid mutator transaction binding the contract method 0xc10a6287.
//
// Solidity: function swapExactOutputWithPermit(uint256 amountOut, uint256 amountInMax, address tokenIn, address to, uint256 deadline, bytes permitData) returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterSession) SwapExactOutputWithPermit(amountOut *big.Int, amountInMax *big.Int, tokenIn common.Address, to common.Address, deadline *big.Int, permitData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SwapExactOutputWithPermit(&_AngleTransmuter.TransactOpts, amountOut, amountInMax, tokenIn, to, deadline, permitData)
}

// SwapExactOutputWithPermit is a paid mutator transaction binding the contract method 0xc10a6287.
//
// Solidity: function swapExactOutputWithPermit(uint256 amountOut, uint256 amountInMax, address tokenIn, address to, uint256 deadline, bytes permitData) returns(uint256 amountIn)
func (_AngleTransmuter *AngleTransmuterTransactorSession) SwapExactOutputWithPermit(amountOut *big.Int, amountInMax *big.Int, tokenIn common.Address, to common.Address, deadline *big.Int, permitData []byte) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.SwapExactOutputWithPermit(&_AngleTransmuter.TransactOpts, amountOut, amountInMax, tokenIn, to, deadline, permitData)
}

// TogglePause is a paid mutator transaction binding the contract method 0xa9e6a1a4.
//
// Solidity: function togglePause(address collateral, uint8 pausedType) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) TogglePause(opts *bind.TransactOpts, collateral common.Address, pausedType uint8) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "togglePause", collateral, pausedType)
}

// TogglePause is a paid mutator transaction binding the contract method 0xa9e6a1a4.
//
// Solidity: function togglePause(address collateral, uint8 pausedType) returns()
func (_AngleTransmuter *AngleTransmuterSession) TogglePause(collateral common.Address, pausedType uint8) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.TogglePause(&_AngleTransmuter.TransactOpts, collateral, pausedType)
}

// TogglePause is a paid mutator transaction binding the contract method 0xa9e6a1a4.
//
// Solidity: function togglePause(address collateral, uint8 pausedType) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) TogglePause(collateral common.Address, pausedType uint8) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.TogglePause(&_AngleTransmuter.TransactOpts, collateral, pausedType)
}

// ToggleTrusted is a paid mutator transaction binding the contract method 0x7c0343a1.
//
// Solidity: function toggleTrusted(address sender, uint8 t) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) ToggleTrusted(opts *bind.TransactOpts, sender common.Address, t uint8) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "toggleTrusted", sender, t)
}

// ToggleTrusted is a paid mutator transaction binding the contract method 0x7c0343a1.
//
// Solidity: function toggleTrusted(address sender, uint8 t) returns()
func (_AngleTransmuter *AngleTransmuterSession) ToggleTrusted(sender common.Address, t uint8) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.ToggleTrusted(&_AngleTransmuter.TransactOpts, sender, t)
}

// ToggleTrusted is a paid mutator transaction binding the contract method 0x7c0343a1.
//
// Solidity: function toggleTrusted(address sender, uint8 t) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) ToggleTrusted(sender common.Address, t uint8) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.ToggleTrusted(&_AngleTransmuter.TransactOpts, sender, t)
}

// ToggleWhitelist is a paid mutator transaction binding the contract method 0xb607d099.
//
// Solidity: function toggleWhitelist(uint8 whitelistType, address who) returns()
func (_AngleTransmuter *AngleTransmuterTransactor) ToggleWhitelist(opts *bind.TransactOpts, whitelistType uint8, who common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "toggleWhitelist", whitelistType, who)
}

// ToggleWhitelist is a paid mutator transaction binding the contract method 0xb607d099.
//
// Solidity: function toggleWhitelist(uint8 whitelistType, address who) returns()
func (_AngleTransmuter *AngleTransmuterSession) ToggleWhitelist(whitelistType uint8, who common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.ToggleWhitelist(&_AngleTransmuter.TransactOpts, whitelistType, who)
}

// ToggleWhitelist is a paid mutator transaction binding the contract method 0xb607d099.
//
// Solidity: function toggleWhitelist(uint8 whitelistType, address who) returns()
func (_AngleTransmuter *AngleTransmuterTransactorSession) ToggleWhitelist(whitelistType uint8, who common.Address) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.ToggleWhitelist(&_AngleTransmuter.TransactOpts, whitelistType, who)
}

// UpdateNormalizer is a paid mutator transaction binding the contract method 0xfd7daaf8.
//
// Solidity: function updateNormalizer(uint256 amount, bool increase) returns(uint256)
func (_AngleTransmuter *AngleTransmuterTransactor) UpdateNormalizer(opts *bind.TransactOpts, amount *big.Int, increase bool) (*types.Transaction, error) {
	return _AngleTransmuter.contract.Transact(opts, "updateNormalizer", amount, increase)
}

// UpdateNormalizer is a paid mutator transaction binding the contract method 0xfd7daaf8.
//
// Solidity: function updateNormalizer(uint256 amount, bool increase) returns(uint256)
func (_AngleTransmuter *AngleTransmuterSession) UpdateNormalizer(amount *big.Int, increase bool) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.UpdateNormalizer(&_AngleTransmuter.TransactOpts, amount, increase)
}

// UpdateNormalizer is a paid mutator transaction binding the contract method 0xfd7daaf8.
//
// Solidity: function updateNormalizer(uint256 amount, bool increase) returns(uint256)
func (_AngleTransmuter *AngleTransmuterTransactorSession) UpdateNormalizer(amount *big.Int, increase bool) (*types.Transaction, error) {
	return _AngleTransmuter.Contract.UpdateNormalizer(&_AngleTransmuter.TransactOpts, amount, increase)
}
