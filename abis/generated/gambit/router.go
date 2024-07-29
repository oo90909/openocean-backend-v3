// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package gambit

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

// DepositUtilsCreateDepositParams is an auto generated low-level Go binding around an user-defined struct.
type DepositUtilsCreateDepositParams struct {
	Receiver                common.Address
	CallbackContract        common.Address
	UiFeeReceiver           common.Address
	Market                  common.Address
	InitialLongToken        common.Address
	InitialShortToken       common.Address
	LongTokenSwapPath       []common.Address
	ShortTokenSwapPath      []common.Address
	MinMarketTokens         *big.Int
	ShouldUnwrapNativeToken bool
	ExecutionFee            *big.Int
	CallbackGasLimit        *big.Int
}

// IBaseOrderUtilsCreateOrderParams is an auto generated low-level Go binding around an user-defined struct.
type IBaseOrderUtilsCreateOrderParams struct {
	Addresses                IBaseOrderUtilsCreateOrderParamsAddresses
	Numbers                  IBaseOrderUtilsCreateOrderParamsNumbers
	OrderType                uint8
	DecreasePositionSwapType uint8
	IsLong                   bool
	ShouldUnwrapNativeToken  bool
	AutoCancel               bool
	ReferralCode             [32]byte
}

// IBaseOrderUtilsCreateOrderParamsAddresses is an auto generated low-level Go binding around an user-defined struct.
type IBaseOrderUtilsCreateOrderParamsAddresses struct {
	Receiver               common.Address
	CancellationReceiver   common.Address
	CallbackContract       common.Address
	UiFeeReceiver          common.Address
	Market                 common.Address
	InitialCollateralToken common.Address
	SwapPath               []common.Address
}

// IBaseOrderUtilsCreateOrderParamsNumbers is an auto generated low-level Go binding around an user-defined struct.
type IBaseOrderUtilsCreateOrderParamsNumbers struct {
	SizeDeltaUsd                 *big.Int
	InitialCollateralDeltaAmount *big.Int
	TriggerPrice                 *big.Int
	AcceptablePrice              *big.Int
	ExecutionFee                 *big.Int
	CallbackGasLimit             *big.Int
	MinOutputAmount              *big.Int
}

// OracleUtilsSetPricesParams is an auto generated low-level Go binding around an user-defined struct.
type OracleUtilsSetPricesParams struct {
	Tokens    []common.Address
	Providers []common.Address
	Data      [][]byte
}

// OracleUtilsSimulatePricesParams is an auto generated low-level Go binding around an user-defined struct.
type OracleUtilsSimulatePricesParams struct {
	PrimaryTokens []common.Address
	PrimaryPrices []PriceProps
	MinTimestamp  *big.Int
	MaxTimestamp  *big.Int
}

// PriceProps is an auto generated low-level Go binding around an user-defined struct.
type PriceProps struct {
	Min *big.Int
	Max *big.Int
}

// ShiftUtilsCreateShiftParams is an auto generated low-level Go binding around an user-defined struct.
type ShiftUtilsCreateShiftParams struct {
	Receiver         common.Address
	CallbackContract common.Address
	UiFeeReceiver    common.Address
	FromMarket       common.Address
	ToMarket         common.Address
	MinMarketTokens  *big.Int
	ExecutionFee     *big.Int
	CallbackGasLimit *big.Int
}

// WithdrawalUtilsCreateWithdrawalParams is an auto generated low-level Go binding around an user-defined struct.
type WithdrawalUtilsCreateWithdrawalParams struct {
	Receiver                common.Address
	CallbackContract        common.Address
	UiFeeReceiver           common.Address
	Market                  common.Address
	LongTokenSwapPath       []common.Address
	ShortTokenSwapPath      []common.Address
	MinLongTokenAmount      *big.Int
	MinShortTokenAmount     *big.Int
	ShouldUnwrapNativeToken bool
	ExecutionFee            *big.Int
	CallbackGasLimit        *big.Int
}

// RouterMetaData contains all meta data concerning the Router contract.
var RouterMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRouter\",\"name\":\"_router\",\"type\":\"address\"},{\"internalType\":\"contractRoleStore\",\"name\":\"_roleStore\",\"type\":\"address\"},{\"internalType\":\"contractDataStore\",\"name\":\"_dataStore\",\"type\":\"address\"},{\"internalType\":\"contractEventEmitter\",\"name\":\"_eventEmitter\",\"type\":\"address\"},{\"internalType\":\"contractIDepositHandler\",\"name\":\"_depositHandler\",\"type\":\"address\"},{\"internalType\":\"contractIWithdrawalHandler\",\"name\":\"_withdrawalHandler\",\"type\":\"address\"},{\"internalType\":\"contractIShiftHandler\",\"name\":\"_shiftHandler\",\"type\":\"address\"},{\"internalType\":\"contractIOrderHandler\",\"name\":\"_orderHandler\",\"type\":\"address\"},{\"internalType\":\"contractIExternalHandler\",\"name\":\"_externalHandler\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"adjustedClaimableAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"claimedAmount\",\"type\":\"uint256\"}],\"name\":\"CollateralAlreadyClaimed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"DisabledFeature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"}],\"name\":\"DisabledMarket\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"EmptyAddressInMarketTokenBalanceValidation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyDeposit\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyHoldingAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyMarket\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"EmptyTokenTranferGasLimit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"marketsLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokensLength\",\"type\":\"uint256\"}],\"name\":\"InvalidClaimAffiliateRewardsInput\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"marketsLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokensLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"timeKeysLength\",\"type\":\"uint256\"}],\"name\":\"InvalidClaimCollateralInput\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"marketsLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokensLength\",\"type\":\"uint256\"}],\"name\":\"InvalidClaimFundingFeesInput\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"marketsLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokensLength\",\"type\":\"uint256\"}],\"name\":\"InvalidClaimUiFeesInput\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"InvalidClaimableFactor\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expectedMinBalance\",\"type\":\"uint256\"}],\"name\":\"InvalidMarketTokenBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"claimableFundingFeeAmount\",\"type\":\"uint256\"}],\"name\":\"InvalidMarketTokenBalanceForClaimableFunding\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"collateralAmount\",\"type\":\"uint256\"}],\"name\":\"InvalidMarketTokenBalanceForCollateralAmount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"uiFeeFactor\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxUiFeeFactor\",\"type\":\"uint256\"}],\"name\":\"InvalidUiFeeFactor\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"TokenTransferError\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"msgSender\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"role\",\"type\":\"string\"}],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"cancelDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"cancelOrder\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"cancelShift\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"cancelWithdrawal\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"markets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"claimAffiliateRewards\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"markets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"timeKeys\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"claimCollateral\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"markets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"claimFundingFees\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"markets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"claimUiFees\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"initialLongToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"initialShortToken\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"longTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"shortTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"minMarketTokens\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"shouldUnwrapNativeToken\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"}],\"internalType\":\"structDepositUtils.CreateDepositParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"createDeposit\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"cancellationReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"initialCollateralToken\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"swapPath\",\"type\":\"address[]\"}],\"internalType\":\"structIBaseOrderUtils.CreateOrderParamsAddresses\",\"name\":\"addresses\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sizeDeltaUsd\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"initialCollateralDeltaAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"triggerPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"acceptablePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minOutputAmount\",\"type\":\"uint256\"}],\"internalType\":\"structIBaseOrderUtils.CreateOrderParamsNumbers\",\"name\":\"numbers\",\"type\":\"tuple\"},{\"internalType\":\"enumOrder.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"enumOrder.DecreasePositionSwapType\",\"name\":\"decreasePositionSwapType\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"isLong\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldUnwrapNativeToken\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"autoCancel\",\"type\":\"bool\"},{\"internalType\":\"bytes32\",\"name\":\"referralCode\",\"type\":\"bytes32\"}],\"internalType\":\"structIBaseOrderUtils.CreateOrderParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"createOrder\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"fromMarket\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toMarket\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minMarketTokens\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"}],\"internalType\":\"structShiftUtils.CreateShiftParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"createShift\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"longTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"shortTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"minLongTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minShortTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"shouldUnwrapNativeToken\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"}],\"internalType\":\"structWithdrawalUtils.CreateWithdrawalParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"createWithdrawal\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dataStore\",\"outputs\":[{\"internalType\":\"contractDataStore\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositHandler\",\"outputs\":[{\"internalType\":\"contractIDepositHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eventEmitter\",\"outputs\":[{\"internalType\":\"contractEventEmitter\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"longTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"shortTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"uint256\",\"name\":\"minLongTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minShortTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"shouldUnwrapNativeToken\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"}],\"internalType\":\"structWithdrawalUtils.CreateWithdrawalParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"providers\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"internalType\":\"structOracleUtils.SetPricesParams\",\"name\":\"oracleParams\",\"type\":\"tuple\"}],\"name\":\"executeAtomicWithdrawal\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"externalHandler\",\"outputs\":[{\"internalType\":\"contractIExternalHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"externalCallTargets\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"externalCallDataList\",\"type\":\"bytes[]\"},{\"internalType\":\"address[]\",\"name\":\"refundTokens\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"refundReceivers\",\"type\":\"address[]\"}],\"name\":\"makeExternalCalls\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"orderHandler\",\"outputs\":[{\"internalType\":\"contractIOrderHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"roleStore\",\"outputs\":[{\"internalType\":\"contractRoleStore\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"router\",\"outputs\":[{\"internalType\":\"contractRouter\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"sendNativeToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"sendTokens\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"sendWnt\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"}],\"name\":\"setSavedCallbackContract\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"uiFeeFactor\",\"type\":\"uint256\"}],\"name\":\"setUiFeeFactor\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"shiftHandler\",\"outputs\":[{\"internalType\":\"contractIShiftHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteOrder\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteShift\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"},{\"internalType\":\"enumISwapPricingUtils.SwapPricingType\",\"name\":\"swapPricingType\",\"type\":\"uint8\"}],\"name\":\"simulateExecuteWithdrawal\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"sizeDeltaUsd\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"acceptablePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"triggerPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minOutputAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"autoCancel\",\"type\":\"bool\"}],\"name\":\"updateOrder\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawalHandler\",\"outputs\":[{\"internalType\":\"contractIWithdrawalHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// RouterABI is the input ABI used to generate the binding from.
// Deprecated: Use RouterMetaData.ABI instead.
var RouterABI = RouterMetaData.ABI

// Router is an auto generated Go binding around an Ethereum contract.
type Router struct {
	RouterCaller     // Read-only binding to the contract
	RouterTransactor // Write-only binding to the contract
	RouterFilterer   // Log filterer for contract events
}

// RouterCaller is an auto generated read-only Go binding around an Ethereum contract.
type RouterCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RouterTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RouterTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RouterFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RouterFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RouterSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RouterSession struct {
	Contract     *Router           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RouterCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RouterCallerSession struct {
	Contract *RouterCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// RouterTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RouterTransactorSession struct {
	Contract     *RouterTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// RouterRaw is an auto generated low-level Go binding around an Ethereum contract.
type RouterRaw struct {
	Contract *Router // Generic contract binding to access the raw methods on
}

// RouterCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RouterCallerRaw struct {
	Contract *RouterCaller // Generic read-only contract binding to access the raw methods on
}

// RouterTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RouterTransactorRaw struct {
	Contract *RouterTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRouter creates a new instance of Router, bound to a specific deployed contract.
func NewRouter(address common.Address, backend bind.ContractBackend) (*Router, error) {
	contract, err := bindRouter(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Router{RouterCaller: RouterCaller{contract: contract}, RouterTransactor: RouterTransactor{contract: contract}, RouterFilterer: RouterFilterer{contract: contract}}, nil
}

// NewRouterCaller creates a new read-only instance of Router, bound to a specific deployed contract.
func NewRouterCaller(address common.Address, caller bind.ContractCaller) (*RouterCaller, error) {
	contract, err := bindRouter(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RouterCaller{contract: contract}, nil
}

// NewRouterTransactor creates a new write-only instance of Router, bound to a specific deployed contract.
func NewRouterTransactor(address common.Address, transactor bind.ContractTransactor) (*RouterTransactor, error) {
	contract, err := bindRouter(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RouterTransactor{contract: contract}, nil
}

// NewRouterFilterer creates a new log filterer instance of Router, bound to a specific deployed contract.
func NewRouterFilterer(address common.Address, filterer bind.ContractFilterer) (*RouterFilterer, error) {
	contract, err := bindRouter(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RouterFilterer{contract: contract}, nil
}

// bindRouter binds a generic wrapper to an already deployed contract.
func bindRouter(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RouterMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Router *RouterRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Router.Contract.RouterCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Router *RouterRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Router.Contract.RouterTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Router *RouterRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Router.Contract.RouterTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Router *RouterCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Router.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Router *RouterTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Router.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Router *RouterTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Router.Contract.contract.Transact(opts, method, params...)
}

// DataStore is a free data retrieval call binding the contract method 0x660d0d67.
//
// Solidity: function dataStore() view returns(address)
func (_Router *RouterCaller) DataStore(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "dataStore")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DataStore is a free data retrieval call binding the contract method 0x660d0d67.
//
// Solidity: function dataStore() view returns(address)
func (_Router *RouterSession) DataStore() (common.Address, error) {
	return _Router.Contract.DataStore(&_Router.CallOpts)
}

// DataStore is a free data retrieval call binding the contract method 0x660d0d67.
//
// Solidity: function dataStore() view returns(address)
func (_Router *RouterCallerSession) DataStore() (common.Address, error) {
	return _Router.Contract.DataStore(&_Router.CallOpts)
}

// DepositHandler is a free data retrieval call binding the contract method 0x9c8b2cfb.
//
// Solidity: function depositHandler() view returns(address)
func (_Router *RouterCaller) DepositHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "depositHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DepositHandler is a free data retrieval call binding the contract method 0x9c8b2cfb.
//
// Solidity: function depositHandler() view returns(address)
func (_Router *RouterSession) DepositHandler() (common.Address, error) {
	return _Router.Contract.DepositHandler(&_Router.CallOpts)
}

// DepositHandler is a free data retrieval call binding the contract method 0x9c8b2cfb.
//
// Solidity: function depositHandler() view returns(address)
func (_Router *RouterCallerSession) DepositHandler() (common.Address, error) {
	return _Router.Contract.DepositHandler(&_Router.CallOpts)
}

// EventEmitter is a free data retrieval call binding the contract method 0x9ff78c30.
//
// Solidity: function eventEmitter() view returns(address)
func (_Router *RouterCaller) EventEmitter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "eventEmitter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EventEmitter is a free data retrieval call binding the contract method 0x9ff78c30.
//
// Solidity: function eventEmitter() view returns(address)
func (_Router *RouterSession) EventEmitter() (common.Address, error) {
	return _Router.Contract.EventEmitter(&_Router.CallOpts)
}

// EventEmitter is a free data retrieval call binding the contract method 0x9ff78c30.
//
// Solidity: function eventEmitter() view returns(address)
func (_Router *RouterCallerSession) EventEmitter() (common.Address, error) {
	return _Router.Contract.EventEmitter(&_Router.CallOpts)
}

// ExternalHandler is a free data retrieval call binding the contract method 0x2e944bd6.
//
// Solidity: function externalHandler() view returns(address)
func (_Router *RouterCaller) ExternalHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "externalHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ExternalHandler is a free data retrieval call binding the contract method 0x2e944bd6.
//
// Solidity: function externalHandler() view returns(address)
func (_Router *RouterSession) ExternalHandler() (common.Address, error) {
	return _Router.Contract.ExternalHandler(&_Router.CallOpts)
}

// ExternalHandler is a free data retrieval call binding the contract method 0x2e944bd6.
//
// Solidity: function externalHandler() view returns(address)
func (_Router *RouterCallerSession) ExternalHandler() (common.Address, error) {
	return _Router.Contract.ExternalHandler(&_Router.CallOpts)
}

// OrderHandler is a free data retrieval call binding the contract method 0xb5848305.
//
// Solidity: function orderHandler() view returns(address)
func (_Router *RouterCaller) OrderHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "orderHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OrderHandler is a free data retrieval call binding the contract method 0xb5848305.
//
// Solidity: function orderHandler() view returns(address)
func (_Router *RouterSession) OrderHandler() (common.Address, error) {
	return _Router.Contract.OrderHandler(&_Router.CallOpts)
}

// OrderHandler is a free data retrieval call binding the contract method 0xb5848305.
//
// Solidity: function orderHandler() view returns(address)
func (_Router *RouterCallerSession) OrderHandler() (common.Address, error) {
	return _Router.Contract.OrderHandler(&_Router.CallOpts)
}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_Router *RouterCaller) RoleStore(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "roleStore")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_Router *RouterSession) RoleStore() (common.Address, error) {
	return _Router.Contract.RoleStore(&_Router.CallOpts)
}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_Router *RouterCallerSession) RoleStore() (common.Address, error) {
	return _Router.Contract.RoleStore(&_Router.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_Router *RouterCaller) Router(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "router")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_Router *RouterSession) Router() (common.Address, error) {
	return _Router.Contract.Router(&_Router.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_Router *RouterCallerSession) Router() (common.Address, error) {
	return _Router.Contract.Router(&_Router.CallOpts)
}

// ShiftHandler is a free data retrieval call binding the contract method 0xe65c9ae1.
//
// Solidity: function shiftHandler() view returns(address)
func (_Router *RouterCaller) ShiftHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "shiftHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ShiftHandler is a free data retrieval call binding the contract method 0xe65c9ae1.
//
// Solidity: function shiftHandler() view returns(address)
func (_Router *RouterSession) ShiftHandler() (common.Address, error) {
	return _Router.Contract.ShiftHandler(&_Router.CallOpts)
}

// ShiftHandler is a free data retrieval call binding the contract method 0xe65c9ae1.
//
// Solidity: function shiftHandler() view returns(address)
func (_Router *RouterCallerSession) ShiftHandler() (common.Address, error) {
	return _Router.Contract.ShiftHandler(&_Router.CallOpts)
}

// WithdrawalHandler is a free data retrieval call binding the contract method 0x2c2f3c07.
//
// Solidity: function withdrawalHandler() view returns(address)
func (_Router *RouterCaller) WithdrawalHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Router.contract.Call(opts, &out, "withdrawalHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WithdrawalHandler is a free data retrieval call binding the contract method 0x2c2f3c07.
//
// Solidity: function withdrawalHandler() view returns(address)
func (_Router *RouterSession) WithdrawalHandler() (common.Address, error) {
	return _Router.Contract.WithdrawalHandler(&_Router.CallOpts)
}

// WithdrawalHandler is a free data retrieval call binding the contract method 0x2c2f3c07.
//
// Solidity: function withdrawalHandler() view returns(address)
func (_Router *RouterCallerSession) WithdrawalHandler() (common.Address, error) {
	return _Router.Contract.WithdrawalHandler(&_Router.CallOpts)
}

// CancelDeposit is a paid mutator transaction binding the contract method 0x31404484.
//
// Solidity: function cancelDeposit(bytes32 key) payable returns()
func (_Router *RouterTransactor) CancelDeposit(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "cancelDeposit", key)
}

// CancelDeposit is a paid mutator transaction binding the contract method 0x31404484.
//
// Solidity: function cancelDeposit(bytes32 key) payable returns()
func (_Router *RouterSession) CancelDeposit(key [32]byte) (*types.Transaction, error) {
	return _Router.Contract.CancelDeposit(&_Router.TransactOpts, key)
}

// CancelDeposit is a paid mutator transaction binding the contract method 0x31404484.
//
// Solidity: function cancelDeposit(bytes32 key) payable returns()
func (_Router *RouterTransactorSession) CancelDeposit(key [32]byte) (*types.Transaction, error) {
	return _Router.Contract.CancelDeposit(&_Router.TransactOpts, key)
}

// CancelOrder is a paid mutator transaction binding the contract method 0x7489ec23.
//
// Solidity: function cancelOrder(bytes32 key) payable returns()
func (_Router *RouterTransactor) CancelOrder(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "cancelOrder", key)
}

// CancelOrder is a paid mutator transaction binding the contract method 0x7489ec23.
//
// Solidity: function cancelOrder(bytes32 key) payable returns()
func (_Router *RouterSession) CancelOrder(key [32]byte) (*types.Transaction, error) {
	return _Router.Contract.CancelOrder(&_Router.TransactOpts, key)
}

// CancelOrder is a paid mutator transaction binding the contract method 0x7489ec23.
//
// Solidity: function cancelOrder(bytes32 key) payable returns()
func (_Router *RouterTransactorSession) CancelOrder(key [32]byte) (*types.Transaction, error) {
	return _Router.Contract.CancelOrder(&_Router.TransactOpts, key)
}

// CancelShift is a paid mutator transaction binding the contract method 0x96be2898.
//
// Solidity: function cancelShift(bytes32 key) payable returns()
func (_Router *RouterTransactor) CancelShift(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "cancelShift", key)
}

// CancelShift is a paid mutator transaction binding the contract method 0x96be2898.
//
// Solidity: function cancelShift(bytes32 key) payable returns()
func (_Router *RouterSession) CancelShift(key [32]byte) (*types.Transaction, error) {
	return _Router.Contract.CancelShift(&_Router.TransactOpts, key)
}

// CancelShift is a paid mutator transaction binding the contract method 0x96be2898.
//
// Solidity: function cancelShift(bytes32 key) payable returns()
func (_Router *RouterTransactorSession) CancelShift(key [32]byte) (*types.Transaction, error) {
	return _Router.Contract.CancelShift(&_Router.TransactOpts, key)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0x7213c5a0.
//
// Solidity: function cancelWithdrawal(bytes32 key) payable returns()
func (_Router *RouterTransactor) CancelWithdrawal(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "cancelWithdrawal", key)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0x7213c5a0.
//
// Solidity: function cancelWithdrawal(bytes32 key) payable returns()
func (_Router *RouterSession) CancelWithdrawal(key [32]byte) (*types.Transaction, error) {
	return _Router.Contract.CancelWithdrawal(&_Router.TransactOpts, key)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0x7213c5a0.
//
// Solidity: function cancelWithdrawal(bytes32 key) payable returns()
func (_Router *RouterTransactorSession) CancelWithdrawal(key [32]byte) (*types.Transaction, error) {
	return _Router.Contract.CancelWithdrawal(&_Router.TransactOpts, key)
}

// ClaimAffiliateRewards is a paid mutator transaction binding the contract method 0x49287a22.
//
// Solidity: function claimAffiliateRewards(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterTransactor) ClaimAffiliateRewards(opts *bind.TransactOpts, markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "claimAffiliateRewards", markets, tokens, receiver)
}

// ClaimAffiliateRewards is a paid mutator transaction binding the contract method 0x49287a22.
//
// Solidity: function claimAffiliateRewards(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterSession) ClaimAffiliateRewards(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.Contract.ClaimAffiliateRewards(&_Router.TransactOpts, markets, tokens, receiver)
}

// ClaimAffiliateRewards is a paid mutator transaction binding the contract method 0x49287a22.
//
// Solidity: function claimAffiliateRewards(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterTransactorSession) ClaimAffiliateRewards(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.Contract.ClaimAffiliateRewards(&_Router.TransactOpts, markets, tokens, receiver)
}

// ClaimCollateral is a paid mutator transaction binding the contract method 0xe9249b57.
//
// Solidity: function claimCollateral(address[] markets, address[] tokens, uint256[] timeKeys, address receiver) payable returns(uint256[])
func (_Router *RouterTransactor) ClaimCollateral(opts *bind.TransactOpts, markets []common.Address, tokens []common.Address, timeKeys []*big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "claimCollateral", markets, tokens, timeKeys, receiver)
}

// ClaimCollateral is a paid mutator transaction binding the contract method 0xe9249b57.
//
// Solidity: function claimCollateral(address[] markets, address[] tokens, uint256[] timeKeys, address receiver) payable returns(uint256[])
func (_Router *RouterSession) ClaimCollateral(markets []common.Address, tokens []common.Address, timeKeys []*big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Router.Contract.ClaimCollateral(&_Router.TransactOpts, markets, tokens, timeKeys, receiver)
}

// ClaimCollateral is a paid mutator transaction binding the contract method 0xe9249b57.
//
// Solidity: function claimCollateral(address[] markets, address[] tokens, uint256[] timeKeys, address receiver) payable returns(uint256[])
func (_Router *RouterTransactorSession) ClaimCollateral(markets []common.Address, tokens []common.Address, timeKeys []*big.Int, receiver common.Address) (*types.Transaction, error) {
	return _Router.Contract.ClaimCollateral(&_Router.TransactOpts, markets, tokens, timeKeys, receiver)
}

// ClaimFundingFees is a paid mutator transaction binding the contract method 0xc41b1ab3.
//
// Solidity: function claimFundingFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterTransactor) ClaimFundingFees(opts *bind.TransactOpts, markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "claimFundingFees", markets, tokens, receiver)
}

// ClaimFundingFees is a paid mutator transaction binding the contract method 0xc41b1ab3.
//
// Solidity: function claimFundingFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterSession) ClaimFundingFees(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.Contract.ClaimFundingFees(&_Router.TransactOpts, markets, tokens, receiver)
}

// ClaimFundingFees is a paid mutator transaction binding the contract method 0xc41b1ab3.
//
// Solidity: function claimFundingFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterTransactorSession) ClaimFundingFees(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.Contract.ClaimFundingFees(&_Router.TransactOpts, markets, tokens, receiver)
}

// ClaimUiFees is a paid mutator transaction binding the contract method 0x01a9cbb2.
//
// Solidity: function claimUiFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterTransactor) ClaimUiFees(opts *bind.TransactOpts, markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "claimUiFees", markets, tokens, receiver)
}

// ClaimUiFees is a paid mutator transaction binding the contract method 0x01a9cbb2.
//
// Solidity: function claimUiFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterSession) ClaimUiFees(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.Contract.ClaimUiFees(&_Router.TransactOpts, markets, tokens, receiver)
}

// ClaimUiFees is a paid mutator transaction binding the contract method 0x01a9cbb2.
//
// Solidity: function claimUiFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_Router *RouterTransactorSession) ClaimUiFees(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Router.Contract.ClaimUiFees(&_Router.TransactOpts, markets, tokens, receiver)
}

// CreateDeposit is a paid mutator transaction binding the contract method 0x5b4e9561.
//
// Solidity: function createDeposit((address,address,address,address,address,address,address[],address[],uint256,bool,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterTransactor) CreateDeposit(opts *bind.TransactOpts, params DepositUtilsCreateDepositParams) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "createDeposit", params)
}

// CreateDeposit is a paid mutator transaction binding the contract method 0x5b4e9561.
//
// Solidity: function createDeposit((address,address,address,address,address,address,address[],address[],uint256,bool,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterSession) CreateDeposit(params DepositUtilsCreateDepositParams) (*types.Transaction, error) {
	return _Router.Contract.CreateDeposit(&_Router.TransactOpts, params)
}

// CreateDeposit is a paid mutator transaction binding the contract method 0x5b4e9561.
//
// Solidity: function createDeposit((address,address,address,address,address,address,address[],address[],uint256,bool,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterTransactorSession) CreateDeposit(params DepositUtilsCreateDepositParams) (*types.Transaction, error) {
	return _Router.Contract.CreateDeposit(&_Router.TransactOpts, params)
}

// CreateOrder is a paid mutator transaction binding the contract method 0x083cfcee.
//
// Solidity: function createOrder(((address,address,address,address,address,address,address[]),(uint256,uint256,uint256,uint256,uint256,uint256,uint256),uint8,uint8,bool,bool,bool,bytes32) params) payable returns(bytes32)
func (_Router *RouterTransactor) CreateOrder(opts *bind.TransactOpts, params IBaseOrderUtilsCreateOrderParams) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "createOrder", params)
}

// CreateOrder is a paid mutator transaction binding the contract method 0x083cfcee.
//
// Solidity: function createOrder(((address,address,address,address,address,address,address[]),(uint256,uint256,uint256,uint256,uint256,uint256,uint256),uint8,uint8,bool,bool,bool,bytes32) params) payable returns(bytes32)
func (_Router *RouterSession) CreateOrder(params IBaseOrderUtilsCreateOrderParams) (*types.Transaction, error) {
	return _Router.Contract.CreateOrder(&_Router.TransactOpts, params)
}

// CreateOrder is a paid mutator transaction binding the contract method 0x083cfcee.
//
// Solidity: function createOrder(((address,address,address,address,address,address,address[]),(uint256,uint256,uint256,uint256,uint256,uint256,uint256),uint8,uint8,bool,bool,bool,bytes32) params) payable returns(bytes32)
func (_Router *RouterTransactorSession) CreateOrder(params IBaseOrderUtilsCreateOrderParams) (*types.Transaction, error) {
	return _Router.Contract.CreateOrder(&_Router.TransactOpts, params)
}

// CreateShift is a paid mutator transaction binding the contract method 0xb1f906b9.
//
// Solidity: function createShift((address,address,address,address,address,uint256,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterTransactor) CreateShift(opts *bind.TransactOpts, params ShiftUtilsCreateShiftParams) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "createShift", params)
}

// CreateShift is a paid mutator transaction binding the contract method 0xb1f906b9.
//
// Solidity: function createShift((address,address,address,address,address,uint256,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterSession) CreateShift(params ShiftUtilsCreateShiftParams) (*types.Transaction, error) {
	return _Router.Contract.CreateShift(&_Router.TransactOpts, params)
}

// CreateShift is a paid mutator transaction binding the contract method 0xb1f906b9.
//
// Solidity: function createShift((address,address,address,address,address,uint256,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterTransactorSession) CreateShift(params ShiftUtilsCreateShiftParams) (*types.Transaction, error) {
	return _Router.Contract.CreateShift(&_Router.TransactOpts, params)
}

// CreateWithdrawal is a paid mutator transaction binding the contract method 0xad23c5a1.
//
// Solidity: function createWithdrawal((address,address,address,address,address[],address[],uint256,uint256,bool,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterTransactor) CreateWithdrawal(opts *bind.TransactOpts, params WithdrawalUtilsCreateWithdrawalParams) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "createWithdrawal", params)
}

// CreateWithdrawal is a paid mutator transaction binding the contract method 0xad23c5a1.
//
// Solidity: function createWithdrawal((address,address,address,address,address[],address[],uint256,uint256,bool,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterSession) CreateWithdrawal(params WithdrawalUtilsCreateWithdrawalParams) (*types.Transaction, error) {
	return _Router.Contract.CreateWithdrawal(&_Router.TransactOpts, params)
}

// CreateWithdrawal is a paid mutator transaction binding the contract method 0xad23c5a1.
//
// Solidity: function createWithdrawal((address,address,address,address,address[],address[],uint256,uint256,bool,uint256,uint256) params) payable returns(bytes32)
func (_Router *RouterTransactorSession) CreateWithdrawal(params WithdrawalUtilsCreateWithdrawalParams) (*types.Transaction, error) {
	return _Router.Contract.CreateWithdrawal(&_Router.TransactOpts, params)
}

// ExecuteAtomicWithdrawal is a paid mutator transaction binding the contract method 0x6b5341a1.
//
// Solidity: function executeAtomicWithdrawal((address,address,address,address,address[],address[],uint256,uint256,bool,uint256,uint256) params, (address[],address[],bytes[]) oracleParams) payable returns()
func (_Router *RouterTransactor) ExecuteAtomicWithdrawal(opts *bind.TransactOpts, params WithdrawalUtilsCreateWithdrawalParams, oracleParams OracleUtilsSetPricesParams) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "executeAtomicWithdrawal", params, oracleParams)
}

// ExecuteAtomicWithdrawal is a paid mutator transaction binding the contract method 0x6b5341a1.
//
// Solidity: function executeAtomicWithdrawal((address,address,address,address,address[],address[],uint256,uint256,bool,uint256,uint256) params, (address[],address[],bytes[]) oracleParams) payable returns()
func (_Router *RouterSession) ExecuteAtomicWithdrawal(params WithdrawalUtilsCreateWithdrawalParams, oracleParams OracleUtilsSetPricesParams) (*types.Transaction, error) {
	return _Router.Contract.ExecuteAtomicWithdrawal(&_Router.TransactOpts, params, oracleParams)
}

// ExecuteAtomicWithdrawal is a paid mutator transaction binding the contract method 0x6b5341a1.
//
// Solidity: function executeAtomicWithdrawal((address,address,address,address,address[],address[],uint256,uint256,bool,uint256,uint256) params, (address[],address[],bytes[]) oracleParams) payable returns()
func (_Router *RouterTransactorSession) ExecuteAtomicWithdrawal(params WithdrawalUtilsCreateWithdrawalParams, oracleParams OracleUtilsSetPricesParams) (*types.Transaction, error) {
	return _Router.Contract.ExecuteAtomicWithdrawal(&_Router.TransactOpts, params, oracleParams)
}

// MakeExternalCalls is a paid mutator transaction binding the contract method 0xd59922b0.
//
// Solidity: function makeExternalCalls(address[] externalCallTargets, bytes[] externalCallDataList, address[] refundTokens, address[] refundReceivers) returns()
func (_Router *RouterTransactor) MakeExternalCalls(opts *bind.TransactOpts, externalCallTargets []common.Address, externalCallDataList [][]byte, refundTokens []common.Address, refundReceivers []common.Address) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "makeExternalCalls", externalCallTargets, externalCallDataList, refundTokens, refundReceivers)
}

// MakeExternalCalls is a paid mutator transaction binding the contract method 0xd59922b0.
//
// Solidity: function makeExternalCalls(address[] externalCallTargets, bytes[] externalCallDataList, address[] refundTokens, address[] refundReceivers) returns()
func (_Router *RouterSession) MakeExternalCalls(externalCallTargets []common.Address, externalCallDataList [][]byte, refundTokens []common.Address, refundReceivers []common.Address) (*types.Transaction, error) {
	return _Router.Contract.MakeExternalCalls(&_Router.TransactOpts, externalCallTargets, externalCallDataList, refundTokens, refundReceivers)
}

// MakeExternalCalls is a paid mutator transaction binding the contract method 0xd59922b0.
//
// Solidity: function makeExternalCalls(address[] externalCallTargets, bytes[] externalCallDataList, address[] refundTokens, address[] refundReceivers) returns()
func (_Router *RouterTransactorSession) MakeExternalCalls(externalCallTargets []common.Address, externalCallDataList [][]byte, refundTokens []common.Address, refundReceivers []common.Address) (*types.Transaction, error) {
	return _Router.Contract.MakeExternalCalls(&_Router.TransactOpts, externalCallTargets, externalCallDataList, refundTokens, refundReceivers)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_Router *RouterTransactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_Router *RouterSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _Router.Contract.Multicall(&_Router.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_Router *RouterTransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _Router.Contract.Multicall(&_Router.TransactOpts, data)
}

// SendNativeToken is a paid mutator transaction binding the contract method 0x53ead2d3.
//
// Solidity: function sendNativeToken(address receiver, uint256 amount) payable returns()
func (_Router *RouterTransactor) SendNativeToken(opts *bind.TransactOpts, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "sendNativeToken", receiver, amount)
}

// SendNativeToken is a paid mutator transaction binding the contract method 0x53ead2d3.
//
// Solidity: function sendNativeToken(address receiver, uint256 amount) payable returns()
func (_Router *RouterSession) SendNativeToken(receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.Contract.SendNativeToken(&_Router.TransactOpts, receiver, amount)
}

// SendNativeToken is a paid mutator transaction binding the contract method 0x53ead2d3.
//
// Solidity: function sendNativeToken(address receiver, uint256 amount) payable returns()
func (_Router *RouterTransactorSession) SendNativeToken(receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.Contract.SendNativeToken(&_Router.TransactOpts, receiver, amount)
}

// SendTokens is a paid mutator transaction binding the contract method 0xe6d66ac8.
//
// Solidity: function sendTokens(address token, address receiver, uint256 amount) payable returns()
func (_Router *RouterTransactor) SendTokens(opts *bind.TransactOpts, token common.Address, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "sendTokens", token, receiver, amount)
}

// SendTokens is a paid mutator transaction binding the contract method 0xe6d66ac8.
//
// Solidity: function sendTokens(address token, address receiver, uint256 amount) payable returns()
func (_Router *RouterSession) SendTokens(token common.Address, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.Contract.SendTokens(&_Router.TransactOpts, token, receiver, amount)
}

// SendTokens is a paid mutator transaction binding the contract method 0xe6d66ac8.
//
// Solidity: function sendTokens(address token, address receiver, uint256 amount) payable returns()
func (_Router *RouterTransactorSession) SendTokens(token common.Address, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.Contract.SendTokens(&_Router.TransactOpts, token, receiver, amount)
}

// SendWnt is a paid mutator transaction binding the contract method 0x7d39aaf1.
//
// Solidity: function sendWnt(address receiver, uint256 amount) payable returns()
func (_Router *RouterTransactor) SendWnt(opts *bind.TransactOpts, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "sendWnt", receiver, amount)
}

// SendWnt is a paid mutator transaction binding the contract method 0x7d39aaf1.
//
// Solidity: function sendWnt(address receiver, uint256 amount) payable returns()
func (_Router *RouterSession) SendWnt(receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.Contract.SendWnt(&_Router.TransactOpts, receiver, amount)
}

// SendWnt is a paid mutator transaction binding the contract method 0x7d39aaf1.
//
// Solidity: function sendWnt(address receiver, uint256 amount) payable returns()
func (_Router *RouterTransactorSession) SendWnt(receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _Router.Contract.SendWnt(&_Router.TransactOpts, receiver, amount)
}

// SetSavedCallbackContract is a paid mutator transaction binding the contract method 0x073fb09e.
//
// Solidity: function setSavedCallbackContract(address market, address callbackContract) payable returns()
func (_Router *RouterTransactor) SetSavedCallbackContract(opts *bind.TransactOpts, market common.Address, callbackContract common.Address) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "setSavedCallbackContract", market, callbackContract)
}

// SetSavedCallbackContract is a paid mutator transaction binding the contract method 0x073fb09e.
//
// Solidity: function setSavedCallbackContract(address market, address callbackContract) payable returns()
func (_Router *RouterSession) SetSavedCallbackContract(market common.Address, callbackContract common.Address) (*types.Transaction, error) {
	return _Router.Contract.SetSavedCallbackContract(&_Router.TransactOpts, market, callbackContract)
}

// SetSavedCallbackContract is a paid mutator transaction binding the contract method 0x073fb09e.
//
// Solidity: function setSavedCallbackContract(address market, address callbackContract) payable returns()
func (_Router *RouterTransactorSession) SetSavedCallbackContract(market common.Address, callbackContract common.Address) (*types.Transaction, error) {
	return _Router.Contract.SetSavedCallbackContract(&_Router.TransactOpts, market, callbackContract)
}

// SetUiFeeFactor is a paid mutator transaction binding the contract method 0x5a03cd94.
//
// Solidity: function setUiFeeFactor(uint256 uiFeeFactor) payable returns()
func (_Router *RouterTransactor) SetUiFeeFactor(opts *bind.TransactOpts, uiFeeFactor *big.Int) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "setUiFeeFactor", uiFeeFactor)
}

// SetUiFeeFactor is a paid mutator transaction binding the contract method 0x5a03cd94.
//
// Solidity: function setUiFeeFactor(uint256 uiFeeFactor) payable returns()
func (_Router *RouterSession) SetUiFeeFactor(uiFeeFactor *big.Int) (*types.Transaction, error) {
	return _Router.Contract.SetUiFeeFactor(&_Router.TransactOpts, uiFeeFactor)
}

// SetUiFeeFactor is a paid mutator transaction binding the contract method 0x5a03cd94.
//
// Solidity: function setUiFeeFactor(uint256 uiFeeFactor) payable returns()
func (_Router *RouterTransactorSession) SetUiFeeFactor(uiFeeFactor *big.Int) (*types.Transaction, error) {
	return _Router.Contract.SetUiFeeFactor(&_Router.TransactOpts, uiFeeFactor)
}

// SimulateExecuteDeposit is a paid mutator transaction binding the contract method 0x2a3db3eb.
//
// Solidity: function simulateExecuteDeposit(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterTransactor) SimulateExecuteDeposit(opts *bind.TransactOpts, key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "simulateExecuteDeposit", key, simulatedOracleParams)
}

// SimulateExecuteDeposit is a paid mutator transaction binding the contract method 0x2a3db3eb.
//
// Solidity: function simulateExecuteDeposit(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterSession) SimulateExecuteDeposit(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.Contract.SimulateExecuteDeposit(&_Router.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteDeposit is a paid mutator transaction binding the contract method 0x2a3db3eb.
//
// Solidity: function simulateExecuteDeposit(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterTransactorSession) SimulateExecuteDeposit(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.Contract.SimulateExecuteDeposit(&_Router.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteOrder is a paid mutator transaction binding the contract method 0xa7115fa8.
//
// Solidity: function simulateExecuteOrder(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterTransactor) SimulateExecuteOrder(opts *bind.TransactOpts, key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "simulateExecuteOrder", key, simulatedOracleParams)
}

// SimulateExecuteOrder is a paid mutator transaction binding the contract method 0xa7115fa8.
//
// Solidity: function simulateExecuteOrder(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterSession) SimulateExecuteOrder(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.Contract.SimulateExecuteOrder(&_Router.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteOrder is a paid mutator transaction binding the contract method 0xa7115fa8.
//
// Solidity: function simulateExecuteOrder(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterTransactorSession) SimulateExecuteOrder(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.Contract.SimulateExecuteOrder(&_Router.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteShift is a paid mutator transaction binding the contract method 0x49e58799.
//
// Solidity: function simulateExecuteShift(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterTransactor) SimulateExecuteShift(opts *bind.TransactOpts, key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "simulateExecuteShift", key, simulatedOracleParams)
}

// SimulateExecuteShift is a paid mutator transaction binding the contract method 0x49e58799.
//
// Solidity: function simulateExecuteShift(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterSession) SimulateExecuteShift(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.Contract.SimulateExecuteShift(&_Router.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteShift is a paid mutator transaction binding the contract method 0x49e58799.
//
// Solidity: function simulateExecuteShift(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_Router *RouterTransactorSession) SimulateExecuteShift(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _Router.Contract.SimulateExecuteShift(&_Router.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteWithdrawal is a paid mutator transaction binding the contract method 0xbc190c14.
//
// Solidity: function simulateExecuteWithdrawal(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_Router *RouterTransactor) SimulateExecuteWithdrawal(opts *bind.TransactOpts, key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "simulateExecuteWithdrawal", key, simulatedOracleParams, swapPricingType)
}

// SimulateExecuteWithdrawal is a paid mutator transaction binding the contract method 0xbc190c14.
//
// Solidity: function simulateExecuteWithdrawal(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_Router *RouterSession) SimulateExecuteWithdrawal(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _Router.Contract.SimulateExecuteWithdrawal(&_Router.TransactOpts, key, simulatedOracleParams, swapPricingType)
}

// SimulateExecuteWithdrawal is a paid mutator transaction binding the contract method 0xbc190c14.
//
// Solidity: function simulateExecuteWithdrawal(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_Router *RouterTransactorSession) SimulateExecuteWithdrawal(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _Router.Contract.SimulateExecuteWithdrawal(&_Router.TransactOpts, key, simulatedOracleParams, swapPricingType)
}

// UpdateOrder is a paid mutator transaction binding the contract method 0xf82a2272.
//
// Solidity: function updateOrder(bytes32 key, uint256 sizeDeltaUsd, uint256 acceptablePrice, uint256 triggerPrice, uint256 minOutputAmount, bool autoCancel) payable returns()
func (_Router *RouterTransactor) UpdateOrder(opts *bind.TransactOpts, key [32]byte, sizeDeltaUsd *big.Int, acceptablePrice *big.Int, triggerPrice *big.Int, minOutputAmount *big.Int, autoCancel bool) (*types.Transaction, error) {
	return _Router.contract.Transact(opts, "updateOrder", key, sizeDeltaUsd, acceptablePrice, triggerPrice, minOutputAmount, autoCancel)
}

// UpdateOrder is a paid mutator transaction binding the contract method 0xf82a2272.
//
// Solidity: function updateOrder(bytes32 key, uint256 sizeDeltaUsd, uint256 acceptablePrice, uint256 triggerPrice, uint256 minOutputAmount, bool autoCancel) payable returns()
func (_Router *RouterSession) UpdateOrder(key [32]byte, sizeDeltaUsd *big.Int, acceptablePrice *big.Int, triggerPrice *big.Int, minOutputAmount *big.Int, autoCancel bool) (*types.Transaction, error) {
	return _Router.Contract.UpdateOrder(&_Router.TransactOpts, key, sizeDeltaUsd, acceptablePrice, triggerPrice, minOutputAmount, autoCancel)
}

// UpdateOrder is a paid mutator transaction binding the contract method 0xf82a2272.
//
// Solidity: function updateOrder(bytes32 key, uint256 sizeDeltaUsd, uint256 acceptablePrice, uint256 triggerPrice, uint256 minOutputAmount, bool autoCancel) payable returns()
func (_Router *RouterTransactorSession) UpdateOrder(key [32]byte, sizeDeltaUsd *big.Int, acceptablePrice *big.Int, triggerPrice *big.Int, minOutputAmount *big.Int, autoCancel bool) (*types.Transaction, error) {
	return _Router.Contract.UpdateOrder(&_Router.TransactOpts, key, sizeDeltaUsd, acceptablePrice, triggerPrice, minOutputAmount, autoCancel)
}
