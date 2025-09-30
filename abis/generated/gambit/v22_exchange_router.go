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
	DataList                 [][32]byte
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
	ValidFromTime                *big.Int
}

// IDepositUtilsCreateDepositParams is an auto generated low-level Go binding around an user-defined struct.
type IDepositUtilsCreateDepositParams struct {
	Addresses               IDepositUtilsCreateDepositParamsAddresses
	MinMarketTokens         *big.Int
	ShouldUnwrapNativeToken bool
	ExecutionFee            *big.Int
	CallbackGasLimit        *big.Int
	DataList                [][32]byte
}

// IDepositUtilsCreateDepositParamsAddresses is an auto generated low-level Go binding around an user-defined struct.
type IDepositUtilsCreateDepositParamsAddresses struct {
	Receiver           common.Address
	CallbackContract   common.Address
	UiFeeReceiver      common.Address
	Market             common.Address
	InitialLongToken   common.Address
	InitialShortToken  common.Address
	LongTokenSwapPath  []common.Address
	ShortTokenSwapPath []common.Address
}

// IShiftUtilsCreateShiftParams is an auto generated low-level Go binding around an user-defined struct.
type IShiftUtilsCreateShiftParams struct {
	Addresses        IShiftUtilsCreateShiftParamsAddresses
	MinMarketTokens  *big.Int
	ExecutionFee     *big.Int
	CallbackGasLimit *big.Int
	DataList         [][32]byte
}

// IShiftUtilsCreateShiftParamsAddresses is an auto generated low-level Go binding around an user-defined struct.
type IShiftUtilsCreateShiftParamsAddresses struct {
	Receiver         common.Address
	CallbackContract common.Address
	UiFeeReceiver    common.Address
	FromMarket       common.Address
	ToMarket         common.Address
}

// IWithdrawalUtilsCreateWithdrawalParams is an auto generated low-level Go binding around an user-defined struct.
type IWithdrawalUtilsCreateWithdrawalParams struct {
	Addresses               IWithdrawalUtilsCreateWithdrawalParamsAddresses
	MinLongTokenAmount      *big.Int
	MinShortTokenAmount     *big.Int
	ShouldUnwrapNativeToken bool
	ExecutionFee            *big.Int
	CallbackGasLimit        *big.Int
	DataList                [][32]byte
}

// IWithdrawalUtilsCreateWithdrawalParamsAddresses is an auto generated low-level Go binding around an user-defined struct.
type IWithdrawalUtilsCreateWithdrawalParamsAddresses struct {
	Receiver           common.Address
	CallbackContract   common.Address
	UiFeeReceiver      common.Address
	Market             common.Address
	LongTokenSwapPath  []common.Address
	ShortTokenSwapPath []common.Address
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

// ExchangeRouterV2MetaData contains all meta data concerning the ExchangeRouterV2 contract.
var ExchangeRouterV2MetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractRouter\",\"name\":\"_router\",\"type\":\"address\"},{\"internalType\":\"contractRoleStore\",\"name\":\"_roleStore\",\"type\":\"address\"},{\"internalType\":\"contractDataStore\",\"name\":\"_dataStore\",\"type\":\"address\"},{\"internalType\":\"contractEventEmitter\",\"name\":\"_eventEmitter\",\"type\":\"address\"},{\"internalType\":\"contractIDepositHandler\",\"name\":\"_depositHandler\",\"type\":\"address\"},{\"internalType\":\"contractIWithdrawalHandler\",\"name\":\"_withdrawalHandler\",\"type\":\"address\"},{\"internalType\":\"contractIShiftHandler\",\"name\":\"_shiftHandler\",\"type\":\"address\"},{\"internalType\":\"contractIOrderHandler\",\"name\":\"_orderHandler\",\"type\":\"address\"},{\"internalType\":\"contractIExternalHandler\",\"name\":\"_externalHandler\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"adjustedClaimableAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"claimedAmount\",\"type\":\"uint256\"}],\"name\":\"CollateralAlreadyClaimed\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"DisabledFeature\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"}],\"name\":\"DisabledMarket\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"EmptyAddressInMarketTokenBalanceValidation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyDeposit\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyHoldingAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyMarket\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyOrder\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyReceiver\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"}],\"name\":\"EmptyTokenTranferGasLimit\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"marketsLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokensLength\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"timeKeysLength\",\"type\":\"uint256\"}],\"name\":\"InvalidClaimCollateralInput\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"}],\"name\":\"InvalidClaimableFactor\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expectedMinBalance\",\"type\":\"uint256\"}],\"name\":\"InvalidMarketTokenBalance\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"claimableFundingFeeAmount\",\"type\":\"uint256\"}],\"name\":\"InvalidMarketTokenBalanceForClaimableFunding\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"collateralAmount\",\"type\":\"uint256\"}],\"name\":\"InvalidMarketTokenBalanceForCollateralAmount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"uiFeeFactor\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxUiFeeFactor\",\"type\":\"uint256\"}],\"name\":\"InvalidUiFeeFactor\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"TokenTransferError\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"msgSender\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"role\",\"type\":\"string\"}],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"reason\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes\",\"name\":\"returndata\",\"type\":\"bytes\"}],\"name\":\"TokenTransferReverted\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"cancelDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"cancelOrder\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"cancelShift\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"cancelWithdrawal\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"markets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"claimAffiliateRewards\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"markets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"uint256[]\",\"name\":\"timeKeys\",\"type\":\"uint256[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"claimCollateral\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"markets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"claimFundingFees\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"markets\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"claimUiFees\",\"outputs\":[{\"internalType\":\"uint256[]\",\"name\":\"\",\"type\":\"uint256[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"initialLongToken\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"initialShortToken\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"longTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"shortTokenSwapPath\",\"type\":\"address[]\"}],\"internalType\":\"structIDepositUtils.CreateDepositParamsAddresses\",\"name\":\"addresses\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"minMarketTokens\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"shouldUnwrapNativeToken\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"dataList\",\"type\":\"bytes32[]\"}],\"internalType\":\"structIDepositUtils.CreateDepositParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"createDeposit\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"cancellationReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"initialCollateralToken\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"swapPath\",\"type\":\"address[]\"}],\"internalType\":\"structIBaseOrderUtils.CreateOrderParamsAddresses\",\"name\":\"addresses\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"sizeDeltaUsd\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"initialCollateralDeltaAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"triggerPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"acceptablePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minOutputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"validFromTime\",\"type\":\"uint256\"}],\"internalType\":\"structIBaseOrderUtils.CreateOrderParamsNumbers\",\"name\":\"numbers\",\"type\":\"tuple\"},{\"internalType\":\"enumOrder.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"enumOrder.DecreasePositionSwapType\",\"name\":\"decreasePositionSwapType\",\"type\":\"uint8\"},{\"internalType\":\"bool\",\"name\":\"isLong\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"shouldUnwrapNativeToken\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"autoCancel\",\"type\":\"bool\"},{\"internalType\":\"bytes32\",\"name\":\"referralCode\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32[]\",\"name\":\"dataList\",\"type\":\"bytes32[]\"}],\"internalType\":\"structIBaseOrderUtils.CreateOrderParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"createOrder\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"fromMarket\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"toMarket\",\"type\":\"address\"}],\"internalType\":\"structIShiftUtils.CreateShiftParamsAddresses\",\"name\":\"addresses\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"minMarketTokens\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"dataList\",\"type\":\"bytes32[]\"}],\"internalType\":\"structIShiftUtils.CreateShiftParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"createShift\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"longTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"shortTokenSwapPath\",\"type\":\"address[]\"}],\"internalType\":\"structIWithdrawalUtils.CreateWithdrawalParamsAddresses\",\"name\":\"addresses\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"minLongTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minShortTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"shouldUnwrapNativeToken\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"dataList\",\"type\":\"bytes32[]\"}],\"internalType\":\"structIWithdrawalUtils.CreateWithdrawalParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"createWithdrawal\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"dataStore\",\"outputs\":[{\"internalType\":\"contractDataStore\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"depositHandler\",\"outputs\":[{\"internalType\":\"contractIDepositHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"eventEmitter\",\"outputs\":[{\"internalType\":\"contractEventEmitter\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"uiFeeReceiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address[]\",\"name\":\"longTokenSwapPath\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"shortTokenSwapPath\",\"type\":\"address[]\"}],\"internalType\":\"structIWithdrawalUtils.CreateWithdrawalParamsAddresses\",\"name\":\"addresses\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"minLongTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minShortTokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"shouldUnwrapNativeToken\",\"type\":\"bool\"},{\"internalType\":\"uint256\",\"name\":\"executionFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"callbackGasLimit\",\"type\":\"uint256\"},{\"internalType\":\"bytes32[]\",\"name\":\"dataList\",\"type\":\"bytes32[]\"}],\"internalType\":\"structIWithdrawalUtils.CreateWithdrawalParams\",\"name\":\"params\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"tokens\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"providers\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"internalType\":\"structOracleUtils.SetPricesParams\",\"name\":\"oracleParams\",\"type\":\"tuple\"}],\"name\":\"executeAtomicWithdrawal\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"externalHandler\",\"outputs\":[{\"internalType\":\"contractIExternalHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"externalCallTargets\",\"type\":\"address[]\"},{\"internalType\":\"bytes[]\",\"name\":\"externalCallDataList\",\"type\":\"bytes[]\"},{\"internalType\":\"address[]\",\"name\":\"refundTokens\",\"type\":\"address[]\"},{\"internalType\":\"address[]\",\"name\":\"refundReceivers\",\"type\":\"address[]\"}],\"name\":\"makeExternalCalls\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes[]\",\"name\":\"data\",\"type\":\"bytes[]\"}],\"name\":\"multicall\",\"outputs\":[{\"internalType\":\"bytes[]\",\"name\":\"results\",\"type\":\"bytes[]\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"orderHandler\",\"outputs\":[{\"internalType\":\"contractIOrderHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"roleStore\",\"outputs\":[{\"internalType\":\"contractRoleStore\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"router\",\"outputs\":[{\"internalType\":\"contractRouter\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"sendNativeToken\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"sendTokens\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"sendWnt\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"callbackContract\",\"type\":\"address\"}],\"name\":\"setSavedCallbackContract\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"uiFeeFactor\",\"type\":\"uint256\"}],\"name\":\"setUiFeeFactor\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"shiftHandler\",\"outputs\":[{\"internalType\":\"contractIShiftHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteLatestDeposit\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteLatestOrder\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteLatestShift\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"},{\"internalType\":\"enumISwapPricingUtils.SwapPricingType\",\"name\":\"swapPricingType\",\"type\":\"uint8\"}],\"name\":\"simulateExecuteLatestWithdrawal\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteOrder\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"}],\"name\":\"simulateExecuteShift\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"address[]\",\"name\":\"primaryTokens\",\"type\":\"address[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"min\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"internalType\":\"structPrice.Props[]\",\"name\":\"primaryPrices\",\"type\":\"tuple[]\"},{\"internalType\":\"uint256\",\"name\":\"minTimestamp\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxTimestamp\",\"type\":\"uint256\"}],\"internalType\":\"structOracleUtils.SimulatePricesParams\",\"name\":\"simulatedOracleParams\",\"type\":\"tuple\"},{\"internalType\":\"enumISwapPricingUtils.SwapPricingType\",\"name\":\"swapPricingType\",\"type\":\"uint8\"}],\"name\":\"simulateExecuteWithdrawal\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"sizeDeltaUsd\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"acceptablePrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"triggerPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minOutputAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"validFromTime\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"autoCancel\",\"type\":\"bool\"}],\"name\":\"updateOrder\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawalHandler\",\"outputs\":[{\"internalType\":\"contractIWithdrawalHandler\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// ExchangeRouterV2ABI is the input ABI used to generate the binding from.
// Deprecated: Use ExchangeRouterV2MetaData.ABI instead.
var ExchangeRouterV2ABI = ExchangeRouterV2MetaData.ABI

// ExchangeRouterV2 is an auto generated Go binding around an Ethereum contract.
type ExchangeRouterV2 struct {
	ExchangeRouterV2Caller     // Read-only binding to the contract
	ExchangeRouterV2Transactor // Write-only binding to the contract
	ExchangeRouterV2Filterer   // Log filterer for contract events
}

// ExchangeRouterV2Caller is an auto generated read-only Go binding around an Ethereum contract.
type ExchangeRouterV2Caller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ExchangeRouterV2Transactor is an auto generated write-only Go binding around an Ethereum contract.
type ExchangeRouterV2Transactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ExchangeRouterV2Filterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ExchangeRouterV2Filterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ExchangeRouterV2Session is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ExchangeRouterV2Session struct {
	Contract     *ExchangeRouterV2 // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ExchangeRouterV2CallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ExchangeRouterV2CallerSession struct {
	Contract *ExchangeRouterV2Caller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// ExchangeRouterV2TransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ExchangeRouterV2TransactorSession struct {
	Contract     *ExchangeRouterV2Transactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// ExchangeRouterV2Raw is an auto generated low-level Go binding around an Ethereum contract.
type ExchangeRouterV2Raw struct {
	Contract *ExchangeRouterV2 // Generic contract binding to access the raw methods on
}

// ExchangeRouterV2CallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ExchangeRouterV2CallerRaw struct {
	Contract *ExchangeRouterV2Caller // Generic read-only contract binding to access the raw methods on
}

// ExchangeRouterV2TransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ExchangeRouterV2TransactorRaw struct {
	Contract *ExchangeRouterV2Transactor // Generic write-only contract binding to access the raw methods on
}

// NewExchangeRouterV2 creates a new instance of ExchangeRouterV2, bound to a specific deployed contract.
func NewExchangeRouterV2(address common.Address, backend bind.ContractBackend) (*ExchangeRouterV2, error) {
	contract, err := bindExchangeRouterV2(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ExchangeRouterV2{ExchangeRouterV2Caller: ExchangeRouterV2Caller{contract: contract}, ExchangeRouterV2Transactor: ExchangeRouterV2Transactor{contract: contract}, ExchangeRouterV2Filterer: ExchangeRouterV2Filterer{contract: contract}}, nil
}

// NewExchangeRouterV2Caller creates a new read-only instance of ExchangeRouterV2, bound to a specific deployed contract.
func NewExchangeRouterV2Caller(address common.Address, caller bind.ContractCaller) (*ExchangeRouterV2Caller, error) {
	contract, err := bindExchangeRouterV2(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ExchangeRouterV2Caller{contract: contract}, nil
}

// NewExchangeRouterV2Transactor creates a new write-only instance of ExchangeRouterV2, bound to a specific deployed contract.
func NewExchangeRouterV2Transactor(address common.Address, transactor bind.ContractTransactor) (*ExchangeRouterV2Transactor, error) {
	contract, err := bindExchangeRouterV2(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ExchangeRouterV2Transactor{contract: contract}, nil
}

// NewExchangeRouterV2Filterer creates a new log filterer instance of ExchangeRouterV2, bound to a specific deployed contract.
func NewExchangeRouterV2Filterer(address common.Address, filterer bind.ContractFilterer) (*ExchangeRouterV2Filterer, error) {
	contract, err := bindExchangeRouterV2(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ExchangeRouterV2Filterer{contract: contract}, nil
}

// bindExchangeRouterV2 binds a generic wrapper to an already deployed contract.
func bindExchangeRouterV2(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ExchangeRouterV2MetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ExchangeRouterV2 *ExchangeRouterV2Raw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ExchangeRouterV2.Contract.ExchangeRouterV2Caller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ExchangeRouterV2 *ExchangeRouterV2Raw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ExchangeRouterV2Transactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ExchangeRouterV2 *ExchangeRouterV2Raw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ExchangeRouterV2Transactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ExchangeRouterV2 *ExchangeRouterV2CallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ExchangeRouterV2.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.contract.Transact(opts, method, params...)
}

// DataStore is a free data retrieval call binding the contract method 0x660d0d67.
//
// Solidity: function dataStore() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) DataStore(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "dataStore")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DataStore is a free data retrieval call binding the contract method 0x660d0d67.
//
// Solidity: function dataStore() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) DataStore() (common.Address, error) {
	return _ExchangeRouterV2.Contract.DataStore(&_ExchangeRouterV2.CallOpts)
}

// DataStore is a free data retrieval call binding the contract method 0x660d0d67.
//
// Solidity: function dataStore() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) DataStore() (common.Address, error) {
	return _ExchangeRouterV2.Contract.DataStore(&_ExchangeRouterV2.CallOpts)
}

// DepositHandler is a free data retrieval call binding the contract method 0x9c8b2cfb.
//
// Solidity: function depositHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) DepositHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "depositHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// DepositHandler is a free data retrieval call binding the contract method 0x9c8b2cfb.
//
// Solidity: function depositHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) DepositHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.DepositHandler(&_ExchangeRouterV2.CallOpts)
}

// DepositHandler is a free data retrieval call binding the contract method 0x9c8b2cfb.
//
// Solidity: function depositHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) DepositHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.DepositHandler(&_ExchangeRouterV2.CallOpts)
}

// EventEmitter is a free data retrieval call binding the contract method 0x9ff78c30.
//
// Solidity: function eventEmitter() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) EventEmitter(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "eventEmitter")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// EventEmitter is a free data retrieval call binding the contract method 0x9ff78c30.
//
// Solidity: function eventEmitter() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) EventEmitter() (common.Address, error) {
	return _ExchangeRouterV2.Contract.EventEmitter(&_ExchangeRouterV2.CallOpts)
}

// EventEmitter is a free data retrieval call binding the contract method 0x9ff78c30.
//
// Solidity: function eventEmitter() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) EventEmitter() (common.Address, error) {
	return _ExchangeRouterV2.Contract.EventEmitter(&_ExchangeRouterV2.CallOpts)
}

// ExternalHandler is a free data retrieval call binding the contract method 0x2e944bd6.
//
// Solidity: function externalHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) ExternalHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "externalHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ExternalHandler is a free data retrieval call binding the contract method 0x2e944bd6.
//
// Solidity: function externalHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) ExternalHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.ExternalHandler(&_ExchangeRouterV2.CallOpts)
}

// ExternalHandler is a free data retrieval call binding the contract method 0x2e944bd6.
//
// Solidity: function externalHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) ExternalHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.ExternalHandler(&_ExchangeRouterV2.CallOpts)
}

// OrderHandler is a free data retrieval call binding the contract method 0xb5848305.
//
// Solidity: function orderHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) OrderHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "orderHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OrderHandler is a free data retrieval call binding the contract method 0xb5848305.
//
// Solidity: function orderHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) OrderHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.OrderHandler(&_ExchangeRouterV2.CallOpts)
}

// OrderHandler is a free data retrieval call binding the contract method 0xb5848305.
//
// Solidity: function orderHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) OrderHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.OrderHandler(&_ExchangeRouterV2.CallOpts)
}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) RoleStore(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "roleStore")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) RoleStore() (common.Address, error) {
	return _ExchangeRouterV2.Contract.RoleStore(&_ExchangeRouterV2.CallOpts)
}

// RoleStore is a free data retrieval call binding the contract method 0x4a4a7b04.
//
// Solidity: function roleStore() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) RoleStore() (common.Address, error) {
	return _ExchangeRouterV2.Contract.RoleStore(&_ExchangeRouterV2.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) Router(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "router")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) Router() (common.Address, error) {
	return _ExchangeRouterV2.Contract.Router(&_ExchangeRouterV2.CallOpts)
}

// Router is a free data retrieval call binding the contract method 0xf887ea40.
//
// Solidity: function router() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) Router() (common.Address, error) {
	return _ExchangeRouterV2.Contract.Router(&_ExchangeRouterV2.CallOpts)
}

// ShiftHandler is a free data retrieval call binding the contract method 0xe65c9ae1.
//
// Solidity: function shiftHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) ShiftHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "shiftHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ShiftHandler is a free data retrieval call binding the contract method 0xe65c9ae1.
//
// Solidity: function shiftHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) ShiftHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.ShiftHandler(&_ExchangeRouterV2.CallOpts)
}

// ShiftHandler is a free data retrieval call binding the contract method 0xe65c9ae1.
//
// Solidity: function shiftHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) ShiftHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.ShiftHandler(&_ExchangeRouterV2.CallOpts)
}

// WithdrawalHandler is a free data retrieval call binding the contract method 0x2c2f3c07.
//
// Solidity: function withdrawalHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Caller) WithdrawalHandler(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ExchangeRouterV2.contract.Call(opts, &out, "withdrawalHandler")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WithdrawalHandler is a free data retrieval call binding the contract method 0x2c2f3c07.
//
// Solidity: function withdrawalHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) WithdrawalHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.WithdrawalHandler(&_ExchangeRouterV2.CallOpts)
}

// WithdrawalHandler is a free data retrieval call binding the contract method 0x2c2f3c07.
//
// Solidity: function withdrawalHandler() view returns(address)
func (_ExchangeRouterV2 *ExchangeRouterV2CallerSession) WithdrawalHandler() (common.Address, error) {
	return _ExchangeRouterV2.Contract.WithdrawalHandler(&_ExchangeRouterV2.CallOpts)
}

// CancelDeposit is a paid mutator transaction binding the contract method 0x31404484.
//
// Solidity: function cancelDeposit(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) CancelDeposit(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "cancelDeposit", key)
}

// CancelDeposit is a paid mutator transaction binding the contract method 0x31404484.
//
// Solidity: function cancelDeposit(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) CancelDeposit(key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CancelDeposit(&_ExchangeRouterV2.TransactOpts, key)
}

// CancelDeposit is a paid mutator transaction binding the contract method 0x31404484.
//
// Solidity: function cancelDeposit(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) CancelDeposit(key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CancelDeposit(&_ExchangeRouterV2.TransactOpts, key)
}

// CancelOrder is a paid mutator transaction binding the contract method 0x7489ec23.
//
// Solidity: function cancelOrder(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) CancelOrder(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "cancelOrder", key)
}

// CancelOrder is a paid mutator transaction binding the contract method 0x7489ec23.
//
// Solidity: function cancelOrder(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) CancelOrder(key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CancelOrder(&_ExchangeRouterV2.TransactOpts, key)
}

// CancelOrder is a paid mutator transaction binding the contract method 0x7489ec23.
//
// Solidity: function cancelOrder(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) CancelOrder(key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CancelOrder(&_ExchangeRouterV2.TransactOpts, key)
}

// CancelShift is a paid mutator transaction binding the contract method 0x96be2898.
//
// Solidity: function cancelShift(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) CancelShift(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "cancelShift", key)
}

// CancelShift is a paid mutator transaction binding the contract method 0x96be2898.
//
// Solidity: function cancelShift(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) CancelShift(key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CancelShift(&_ExchangeRouterV2.TransactOpts, key)
}

// CancelShift is a paid mutator transaction binding the contract method 0x96be2898.
//
// Solidity: function cancelShift(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) CancelShift(key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CancelShift(&_ExchangeRouterV2.TransactOpts, key)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0x7213c5a0.
//
// Solidity: function cancelWithdrawal(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) CancelWithdrawal(opts *bind.TransactOpts, key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "cancelWithdrawal", key)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0x7213c5a0.
//
// Solidity: function cancelWithdrawal(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) CancelWithdrawal(key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CancelWithdrawal(&_ExchangeRouterV2.TransactOpts, key)
}

// CancelWithdrawal is a paid mutator transaction binding the contract method 0x7213c5a0.
//
// Solidity: function cancelWithdrawal(bytes32 key) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) CancelWithdrawal(key [32]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CancelWithdrawal(&_ExchangeRouterV2.TransactOpts, key)
}

// ClaimAffiliateRewards is a paid mutator transaction binding the contract method 0x49287a22.
//
// Solidity: function claimAffiliateRewards(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) ClaimAffiliateRewards(opts *bind.TransactOpts, markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "claimAffiliateRewards", markets, tokens, receiver)
}

// ClaimAffiliateRewards is a paid mutator transaction binding the contract method 0x49287a22.
//
// Solidity: function claimAffiliateRewards(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2Session) ClaimAffiliateRewards(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ClaimAffiliateRewards(&_ExchangeRouterV2.TransactOpts, markets, tokens, receiver)
}

// ClaimAffiliateRewards is a paid mutator transaction binding the contract method 0x49287a22.
//
// Solidity: function claimAffiliateRewards(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) ClaimAffiliateRewards(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ClaimAffiliateRewards(&_ExchangeRouterV2.TransactOpts, markets, tokens, receiver)
}

// ClaimCollateral is a paid mutator transaction binding the contract method 0xe9249b57.
//
// Solidity: function claimCollateral(address[] markets, address[] tokens, uint256[] timeKeys, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) ClaimCollateral(opts *bind.TransactOpts, markets []common.Address, tokens []common.Address, timeKeys []*big.Int, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "claimCollateral", markets, tokens, timeKeys, receiver)
}

// ClaimCollateral is a paid mutator transaction binding the contract method 0xe9249b57.
//
// Solidity: function claimCollateral(address[] markets, address[] tokens, uint256[] timeKeys, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2Session) ClaimCollateral(markets []common.Address, tokens []common.Address, timeKeys []*big.Int, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ClaimCollateral(&_ExchangeRouterV2.TransactOpts, markets, tokens, timeKeys, receiver)
}

// ClaimCollateral is a paid mutator transaction binding the contract method 0xe9249b57.
//
// Solidity: function claimCollateral(address[] markets, address[] tokens, uint256[] timeKeys, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) ClaimCollateral(markets []common.Address, tokens []common.Address, timeKeys []*big.Int, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ClaimCollateral(&_ExchangeRouterV2.TransactOpts, markets, tokens, timeKeys, receiver)
}

// ClaimFundingFees is a paid mutator transaction binding the contract method 0xc41b1ab3.
//
// Solidity: function claimFundingFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) ClaimFundingFees(opts *bind.TransactOpts, markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "claimFundingFees", markets, tokens, receiver)
}

// ClaimFundingFees is a paid mutator transaction binding the contract method 0xc41b1ab3.
//
// Solidity: function claimFundingFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2Session) ClaimFundingFees(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ClaimFundingFees(&_ExchangeRouterV2.TransactOpts, markets, tokens, receiver)
}

// ClaimFundingFees is a paid mutator transaction binding the contract method 0xc41b1ab3.
//
// Solidity: function claimFundingFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) ClaimFundingFees(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ClaimFundingFees(&_ExchangeRouterV2.TransactOpts, markets, tokens, receiver)
}

// ClaimUiFees is a paid mutator transaction binding the contract method 0x01a9cbb2.
//
// Solidity: function claimUiFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) ClaimUiFees(opts *bind.TransactOpts, markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "claimUiFees", markets, tokens, receiver)
}

// ClaimUiFees is a paid mutator transaction binding the contract method 0x01a9cbb2.
//
// Solidity: function claimUiFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2Session) ClaimUiFees(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ClaimUiFees(&_ExchangeRouterV2.TransactOpts, markets, tokens, receiver)
}

// ClaimUiFees is a paid mutator transaction binding the contract method 0x01a9cbb2.
//
// Solidity: function claimUiFees(address[] markets, address[] tokens, address receiver) payable returns(uint256[])
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) ClaimUiFees(markets []common.Address, tokens []common.Address, receiver common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ClaimUiFees(&_ExchangeRouterV2.TransactOpts, markets, tokens, receiver)
}

// CreateDeposit is a paid mutator transaction binding the contract method 0xc82aa41b.
//
// Solidity: function createDeposit(((address,address,address,address,address,address,address[],address[]),uint256,bool,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) CreateDeposit(opts *bind.TransactOpts, params IDepositUtilsCreateDepositParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "createDeposit", params)
}

// CreateDeposit is a paid mutator transaction binding the contract method 0xc82aa41b.
//
// Solidity: function createDeposit(((address,address,address,address,address,address,address[],address[]),uint256,bool,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) CreateDeposit(params IDepositUtilsCreateDepositParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CreateDeposit(&_ExchangeRouterV2.TransactOpts, params)
}

// CreateDeposit is a paid mutator transaction binding the contract method 0xc82aa41b.
//
// Solidity: function createDeposit(((address,address,address,address,address,address,address[],address[]),uint256,bool,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) CreateDeposit(params IDepositUtilsCreateDepositParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CreateDeposit(&_ExchangeRouterV2.TransactOpts, params)
}

// CreateOrder is a paid mutator transaction binding the contract method 0xf59c48eb.
//
// Solidity: function createOrder(((address,address,address,address,address,address,address[]),(uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256),uint8,uint8,bool,bool,bool,bytes32,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) CreateOrder(opts *bind.TransactOpts, params IBaseOrderUtilsCreateOrderParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "createOrder", params)
}

// CreateOrder is a paid mutator transaction binding the contract method 0xf59c48eb.
//
// Solidity: function createOrder(((address,address,address,address,address,address,address[]),(uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256),uint8,uint8,bool,bool,bool,bytes32,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) CreateOrder(params IBaseOrderUtilsCreateOrderParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CreateOrder(&_ExchangeRouterV2.TransactOpts, params)
}

// CreateOrder is a paid mutator transaction binding the contract method 0xf59c48eb.
//
// Solidity: function createOrder(((address,address,address,address,address,address,address[]),(uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256),uint8,uint8,bool,bool,bool,bytes32,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) CreateOrder(params IBaseOrderUtilsCreateOrderParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CreateOrder(&_ExchangeRouterV2.TransactOpts, params)
}

// CreateShift is a paid mutator transaction binding the contract method 0xbd434e0c.
//
// Solidity: function createShift(((address,address,address,address,address),uint256,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) CreateShift(opts *bind.TransactOpts, params IShiftUtilsCreateShiftParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "createShift", params)
}

// CreateShift is a paid mutator transaction binding the contract method 0xbd434e0c.
//
// Solidity: function createShift(((address,address,address,address,address),uint256,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) CreateShift(params IShiftUtilsCreateShiftParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CreateShift(&_ExchangeRouterV2.TransactOpts, params)
}

// CreateShift is a paid mutator transaction binding the contract method 0xbd434e0c.
//
// Solidity: function createShift(((address,address,address,address,address),uint256,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) CreateShift(params IShiftUtilsCreateShiftParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CreateShift(&_ExchangeRouterV2.TransactOpts, params)
}

// CreateWithdrawal is a paid mutator transaction binding the contract method 0xe78dc235.
//
// Solidity: function createWithdrawal(((address,address,address,address,address[],address[]),uint256,uint256,bool,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) CreateWithdrawal(opts *bind.TransactOpts, params IWithdrawalUtilsCreateWithdrawalParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "createWithdrawal", params)
}

// CreateWithdrawal is a paid mutator transaction binding the contract method 0xe78dc235.
//
// Solidity: function createWithdrawal(((address,address,address,address,address[],address[]),uint256,uint256,bool,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) CreateWithdrawal(params IWithdrawalUtilsCreateWithdrawalParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CreateWithdrawal(&_ExchangeRouterV2.TransactOpts, params)
}

// CreateWithdrawal is a paid mutator transaction binding the contract method 0xe78dc235.
//
// Solidity: function createWithdrawal(((address,address,address,address,address[],address[]),uint256,uint256,bool,uint256,uint256,bytes32[]) params) payable returns(bytes32)
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) CreateWithdrawal(params IWithdrawalUtilsCreateWithdrawalParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.CreateWithdrawal(&_ExchangeRouterV2.TransactOpts, params)
}

// ExecuteAtomicWithdrawal is a paid mutator transaction binding the contract method 0xcfcfb552.
//
// Solidity: function executeAtomicWithdrawal(((address,address,address,address,address[],address[]),uint256,uint256,bool,uint256,uint256,bytes32[]) params, (address[],address[],bytes[]) oracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) ExecuteAtomicWithdrawal(opts *bind.TransactOpts, params IWithdrawalUtilsCreateWithdrawalParams, oracleParams OracleUtilsSetPricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "executeAtomicWithdrawal", params, oracleParams)
}

// ExecuteAtomicWithdrawal is a paid mutator transaction binding the contract method 0xcfcfb552.
//
// Solidity: function executeAtomicWithdrawal(((address,address,address,address,address[],address[]),uint256,uint256,bool,uint256,uint256,bytes32[]) params, (address[],address[],bytes[]) oracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) ExecuteAtomicWithdrawal(params IWithdrawalUtilsCreateWithdrawalParams, oracleParams OracleUtilsSetPricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ExecuteAtomicWithdrawal(&_ExchangeRouterV2.TransactOpts, params, oracleParams)
}

// ExecuteAtomicWithdrawal is a paid mutator transaction binding the contract method 0xcfcfb552.
//
// Solidity: function executeAtomicWithdrawal(((address,address,address,address,address[],address[]),uint256,uint256,bool,uint256,uint256,bytes32[]) params, (address[],address[],bytes[]) oracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) ExecuteAtomicWithdrawal(params IWithdrawalUtilsCreateWithdrawalParams, oracleParams OracleUtilsSetPricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.ExecuteAtomicWithdrawal(&_ExchangeRouterV2.TransactOpts, params, oracleParams)
}

// MakeExternalCalls is a paid mutator transaction binding the contract method 0xd59922b0.
//
// Solidity: function makeExternalCalls(address[] externalCallTargets, bytes[] externalCallDataList, address[] refundTokens, address[] refundReceivers) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) MakeExternalCalls(opts *bind.TransactOpts, externalCallTargets []common.Address, externalCallDataList [][]byte, refundTokens []common.Address, refundReceivers []common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "makeExternalCalls", externalCallTargets, externalCallDataList, refundTokens, refundReceivers)
}

// MakeExternalCalls is a paid mutator transaction binding the contract method 0xd59922b0.
//
// Solidity: function makeExternalCalls(address[] externalCallTargets, bytes[] externalCallDataList, address[] refundTokens, address[] refundReceivers) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) MakeExternalCalls(externalCallTargets []common.Address, externalCallDataList [][]byte, refundTokens []common.Address, refundReceivers []common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.MakeExternalCalls(&_ExchangeRouterV2.TransactOpts, externalCallTargets, externalCallDataList, refundTokens, refundReceivers)
}

// MakeExternalCalls is a paid mutator transaction binding the contract method 0xd59922b0.
//
// Solidity: function makeExternalCalls(address[] externalCallTargets, bytes[] externalCallDataList, address[] refundTokens, address[] refundReceivers) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) MakeExternalCalls(externalCallTargets []common.Address, externalCallDataList [][]byte, refundTokens []common.Address, refundReceivers []common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.MakeExternalCalls(&_ExchangeRouterV2.TransactOpts, externalCallTargets, externalCallDataList, refundTokens, refundReceivers)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) Multicall(opts *bind.TransactOpts, data [][]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "multicall", data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_ExchangeRouterV2 *ExchangeRouterV2Session) Multicall(data [][]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.Multicall(&_ExchangeRouterV2.TransactOpts, data)
}

// Multicall is a paid mutator transaction binding the contract method 0xac9650d8.
//
// Solidity: function multicall(bytes[] data) payable returns(bytes[] results)
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) Multicall(data [][]byte) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.Multicall(&_ExchangeRouterV2.TransactOpts, data)
}

// SendNativeToken is a paid mutator transaction binding the contract method 0x53ead2d3.
//
// Solidity: function sendNativeToken(address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SendNativeToken(opts *bind.TransactOpts, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "sendNativeToken", receiver, amount)
}

// SendNativeToken is a paid mutator transaction binding the contract method 0x53ead2d3.
//
// Solidity: function sendNativeToken(address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SendNativeToken(receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SendNativeToken(&_ExchangeRouterV2.TransactOpts, receiver, amount)
}

// SendNativeToken is a paid mutator transaction binding the contract method 0x53ead2d3.
//
// Solidity: function sendNativeToken(address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SendNativeToken(receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SendNativeToken(&_ExchangeRouterV2.TransactOpts, receiver, amount)
}

// SendTokens is a paid mutator transaction binding the contract method 0xe6d66ac8.
//
// Solidity: function sendTokens(address token, address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SendTokens(opts *bind.TransactOpts, token common.Address, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "sendTokens", token, receiver, amount)
}

// SendTokens is a paid mutator transaction binding the contract method 0xe6d66ac8.
//
// Solidity: function sendTokens(address token, address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SendTokens(token common.Address, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SendTokens(&_ExchangeRouterV2.TransactOpts, token, receiver, amount)
}

// SendTokens is a paid mutator transaction binding the contract method 0xe6d66ac8.
//
// Solidity: function sendTokens(address token, address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SendTokens(token common.Address, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SendTokens(&_ExchangeRouterV2.TransactOpts, token, receiver, amount)
}

// SendWnt is a paid mutator transaction binding the contract method 0x7d39aaf1.
//
// Solidity: function sendWnt(address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SendWnt(opts *bind.TransactOpts, receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "sendWnt", receiver, amount)
}

// SendWnt is a paid mutator transaction binding the contract method 0x7d39aaf1.
//
// Solidity: function sendWnt(address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SendWnt(receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SendWnt(&_ExchangeRouterV2.TransactOpts, receiver, amount)
}

// SendWnt is a paid mutator transaction binding the contract method 0x7d39aaf1.
//
// Solidity: function sendWnt(address receiver, uint256 amount) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SendWnt(receiver common.Address, amount *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SendWnt(&_ExchangeRouterV2.TransactOpts, receiver, amount)
}

// SetSavedCallbackContract is a paid mutator transaction binding the contract method 0x073fb09e.
//
// Solidity: function setSavedCallbackContract(address market, address callbackContract) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SetSavedCallbackContract(opts *bind.TransactOpts, market common.Address, callbackContract common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "setSavedCallbackContract", market, callbackContract)
}

// SetSavedCallbackContract is a paid mutator transaction binding the contract method 0x073fb09e.
//
// Solidity: function setSavedCallbackContract(address market, address callbackContract) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SetSavedCallbackContract(market common.Address, callbackContract common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SetSavedCallbackContract(&_ExchangeRouterV2.TransactOpts, market, callbackContract)
}

// SetSavedCallbackContract is a paid mutator transaction binding the contract method 0x073fb09e.
//
// Solidity: function setSavedCallbackContract(address market, address callbackContract) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SetSavedCallbackContract(market common.Address, callbackContract common.Address) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SetSavedCallbackContract(&_ExchangeRouterV2.TransactOpts, market, callbackContract)
}

// SetUiFeeFactor is a paid mutator transaction binding the contract method 0x5a03cd94.
//
// Solidity: function setUiFeeFactor(uint256 uiFeeFactor) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SetUiFeeFactor(opts *bind.TransactOpts, uiFeeFactor *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "setUiFeeFactor", uiFeeFactor)
}

// SetUiFeeFactor is a paid mutator transaction binding the contract method 0x5a03cd94.
//
// Solidity: function setUiFeeFactor(uint256 uiFeeFactor) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SetUiFeeFactor(uiFeeFactor *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SetUiFeeFactor(&_ExchangeRouterV2.TransactOpts, uiFeeFactor)
}

// SetUiFeeFactor is a paid mutator transaction binding the contract method 0x5a03cd94.
//
// Solidity: function setUiFeeFactor(uint256 uiFeeFactor) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SetUiFeeFactor(uiFeeFactor *big.Int) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SetUiFeeFactor(&_ExchangeRouterV2.TransactOpts, uiFeeFactor)
}

// SimulateExecuteDeposit is a paid mutator transaction binding the contract method 0x2a3db3eb.
//
// Solidity: function simulateExecuteDeposit(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SimulateExecuteDeposit(opts *bind.TransactOpts, key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "simulateExecuteDeposit", key, simulatedOracleParams)
}

// SimulateExecuteDeposit is a paid mutator transaction binding the contract method 0x2a3db3eb.
//
// Solidity: function simulateExecuteDeposit(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SimulateExecuteDeposit(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteDeposit(&_ExchangeRouterV2.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteDeposit is a paid mutator transaction binding the contract method 0x2a3db3eb.
//
// Solidity: function simulateExecuteDeposit(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SimulateExecuteDeposit(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteDeposit(&_ExchangeRouterV2.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteLatestDeposit is a paid mutator transaction binding the contract method 0x6adbfaf5.
//
// Solidity: function simulateExecuteLatestDeposit((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SimulateExecuteLatestDeposit(opts *bind.TransactOpts, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "simulateExecuteLatestDeposit", simulatedOracleParams)
}

// SimulateExecuteLatestDeposit is a paid mutator transaction binding the contract method 0x6adbfaf5.
//
// Solidity: function simulateExecuteLatestDeposit((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SimulateExecuteLatestDeposit(simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteLatestDeposit(&_ExchangeRouterV2.TransactOpts, simulatedOracleParams)
}

// SimulateExecuteLatestDeposit is a paid mutator transaction binding the contract method 0x6adbfaf5.
//
// Solidity: function simulateExecuteLatestDeposit((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SimulateExecuteLatestDeposit(simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteLatestDeposit(&_ExchangeRouterV2.TransactOpts, simulatedOracleParams)
}

// SimulateExecuteLatestOrder is a paid mutator transaction binding the contract method 0x983fa392.
//
// Solidity: function simulateExecuteLatestOrder((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SimulateExecuteLatestOrder(opts *bind.TransactOpts, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "simulateExecuteLatestOrder", simulatedOracleParams)
}

// SimulateExecuteLatestOrder is a paid mutator transaction binding the contract method 0x983fa392.
//
// Solidity: function simulateExecuteLatestOrder((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SimulateExecuteLatestOrder(simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteLatestOrder(&_ExchangeRouterV2.TransactOpts, simulatedOracleParams)
}

// SimulateExecuteLatestOrder is a paid mutator transaction binding the contract method 0x983fa392.
//
// Solidity: function simulateExecuteLatestOrder((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SimulateExecuteLatestOrder(simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteLatestOrder(&_ExchangeRouterV2.TransactOpts, simulatedOracleParams)
}

// SimulateExecuteLatestShift is a paid mutator transaction binding the contract method 0xe10f8aa6.
//
// Solidity: function simulateExecuteLatestShift((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SimulateExecuteLatestShift(opts *bind.TransactOpts, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "simulateExecuteLatestShift", simulatedOracleParams)
}

// SimulateExecuteLatestShift is a paid mutator transaction binding the contract method 0xe10f8aa6.
//
// Solidity: function simulateExecuteLatestShift((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SimulateExecuteLatestShift(simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteLatestShift(&_ExchangeRouterV2.TransactOpts, simulatedOracleParams)
}

// SimulateExecuteLatestShift is a paid mutator transaction binding the contract method 0xe10f8aa6.
//
// Solidity: function simulateExecuteLatestShift((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SimulateExecuteLatestShift(simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteLatestShift(&_ExchangeRouterV2.TransactOpts, simulatedOracleParams)
}

// SimulateExecuteLatestWithdrawal is a paid mutator transaction binding the contract method 0x054d5174.
//
// Solidity: function simulateExecuteLatestWithdrawal((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SimulateExecuteLatestWithdrawal(opts *bind.TransactOpts, simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "simulateExecuteLatestWithdrawal", simulatedOracleParams, swapPricingType)
}

// SimulateExecuteLatestWithdrawal is a paid mutator transaction binding the contract method 0x054d5174.
//
// Solidity: function simulateExecuteLatestWithdrawal((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SimulateExecuteLatestWithdrawal(simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteLatestWithdrawal(&_ExchangeRouterV2.TransactOpts, simulatedOracleParams, swapPricingType)
}

// SimulateExecuteLatestWithdrawal is a paid mutator transaction binding the contract method 0x054d5174.
//
// Solidity: function simulateExecuteLatestWithdrawal((address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SimulateExecuteLatestWithdrawal(simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteLatestWithdrawal(&_ExchangeRouterV2.TransactOpts, simulatedOracleParams, swapPricingType)
}

// SimulateExecuteOrder is a paid mutator transaction binding the contract method 0xa7115fa8.
//
// Solidity: function simulateExecuteOrder(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SimulateExecuteOrder(opts *bind.TransactOpts, key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "simulateExecuteOrder", key, simulatedOracleParams)
}

// SimulateExecuteOrder is a paid mutator transaction binding the contract method 0xa7115fa8.
//
// Solidity: function simulateExecuteOrder(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SimulateExecuteOrder(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteOrder(&_ExchangeRouterV2.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteOrder is a paid mutator transaction binding the contract method 0xa7115fa8.
//
// Solidity: function simulateExecuteOrder(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SimulateExecuteOrder(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteOrder(&_ExchangeRouterV2.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteShift is a paid mutator transaction binding the contract method 0x49e58799.
//
// Solidity: function simulateExecuteShift(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SimulateExecuteShift(opts *bind.TransactOpts, key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "simulateExecuteShift", key, simulatedOracleParams)
}

// SimulateExecuteShift is a paid mutator transaction binding the contract method 0x49e58799.
//
// Solidity: function simulateExecuteShift(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SimulateExecuteShift(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteShift(&_ExchangeRouterV2.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteShift is a paid mutator transaction binding the contract method 0x49e58799.
//
// Solidity: function simulateExecuteShift(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SimulateExecuteShift(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteShift(&_ExchangeRouterV2.TransactOpts, key, simulatedOracleParams)
}

// SimulateExecuteWithdrawal is a paid mutator transaction binding the contract method 0xbc190c14.
//
// Solidity: function simulateExecuteWithdrawal(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) SimulateExecuteWithdrawal(opts *bind.TransactOpts, key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "simulateExecuteWithdrawal", key, simulatedOracleParams, swapPricingType)
}

// SimulateExecuteWithdrawal is a paid mutator transaction binding the contract method 0xbc190c14.
//
// Solidity: function simulateExecuteWithdrawal(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) SimulateExecuteWithdrawal(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteWithdrawal(&_ExchangeRouterV2.TransactOpts, key, simulatedOracleParams, swapPricingType)
}

// SimulateExecuteWithdrawal is a paid mutator transaction binding the contract method 0xbc190c14.
//
// Solidity: function simulateExecuteWithdrawal(bytes32 key, (address[],(uint256,uint256)[],uint256,uint256) simulatedOracleParams, uint8 swapPricingType) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) SimulateExecuteWithdrawal(key [32]byte, simulatedOracleParams OracleUtilsSimulatePricesParams, swapPricingType uint8) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.SimulateExecuteWithdrawal(&_ExchangeRouterV2.TransactOpts, key, simulatedOracleParams, swapPricingType)
}

// UpdateOrder is a paid mutator transaction binding the contract method 0xdd5baad2.
//
// Solidity: function updateOrder(bytes32 key, uint256 sizeDeltaUsd, uint256 acceptablePrice, uint256 triggerPrice, uint256 minOutputAmount, uint256 validFromTime, bool autoCancel) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Transactor) UpdateOrder(opts *bind.TransactOpts, key [32]byte, sizeDeltaUsd *big.Int, acceptablePrice *big.Int, triggerPrice *big.Int, minOutputAmount *big.Int, validFromTime *big.Int, autoCancel bool) (*types.Transaction, error) {
	return _ExchangeRouterV2.contract.Transact(opts, "updateOrder", key, sizeDeltaUsd, acceptablePrice, triggerPrice, minOutputAmount, validFromTime, autoCancel)
}

// UpdateOrder is a paid mutator transaction binding the contract method 0xdd5baad2.
//
// Solidity: function updateOrder(bytes32 key, uint256 sizeDeltaUsd, uint256 acceptablePrice, uint256 triggerPrice, uint256 minOutputAmount, uint256 validFromTime, bool autoCancel) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2Session) UpdateOrder(key [32]byte, sizeDeltaUsd *big.Int, acceptablePrice *big.Int, triggerPrice *big.Int, minOutputAmount *big.Int, validFromTime *big.Int, autoCancel bool) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.UpdateOrder(&_ExchangeRouterV2.TransactOpts, key, sizeDeltaUsd, acceptablePrice, triggerPrice, minOutputAmount, validFromTime, autoCancel)
}

// UpdateOrder is a paid mutator transaction binding the contract method 0xdd5baad2.
//
// Solidity: function updateOrder(bytes32 key, uint256 sizeDeltaUsd, uint256 acceptablePrice, uint256 triggerPrice, uint256 minOutputAmount, uint256 validFromTime, bool autoCancel) payable returns()
func (_ExchangeRouterV2 *ExchangeRouterV2TransactorSession) UpdateOrder(key [32]byte, sizeDeltaUsd *big.Int, acceptablePrice *big.Int, triggerPrice *big.Int, minOutputAmount *big.Int, validFromTime *big.Int, autoCancel bool) (*types.Transaction, error) {
	return _ExchangeRouterV2.Contract.UpdateOrder(&_ExchangeRouterV2.TransactOpts, key, sizeDeltaUsd, acceptablePrice, triggerPrice, minOutputAmount, validFromTime, autoCancel)
}

// ExchangeRouterV2TokenTransferRevertedIterator is returned from FilterTokenTransferReverted and is used to iterate over the raw logs and unpacked data for TokenTransferReverted events raised by the ExchangeRouterV2 contract.
type ExchangeRouterV2TokenTransferRevertedIterator struct {
	Event *ExchangeRouterV2TokenTransferReverted // Event containing the contract specifics and raw log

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
func (it *ExchangeRouterV2TokenTransferRevertedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ExchangeRouterV2TokenTransferReverted)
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
		it.Event = new(ExchangeRouterV2TokenTransferReverted)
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
func (it *ExchangeRouterV2TokenTransferRevertedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ExchangeRouterV2TokenTransferRevertedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ExchangeRouterV2TokenTransferReverted represents a TokenTransferReverted event raised by the ExchangeRouterV2 contract.
type ExchangeRouterV2TokenTransferReverted struct {
	Reason     string
	Returndata []byte
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterTokenTransferReverted is a free log retrieval operation binding the contract event 0xc9f14d9a0a9b46470c7c0b6c508f8283abaab7f795f153953c58cd4250824dae.
//
// Solidity: event TokenTransferReverted(string reason, bytes returndata)
func (_ExchangeRouterV2 *ExchangeRouterV2Filterer) FilterTokenTransferReverted(opts *bind.FilterOpts) (*ExchangeRouterV2TokenTransferRevertedIterator, error) {

	logs, sub, err := _ExchangeRouterV2.contract.FilterLogs(opts, "TokenTransferReverted")
	if err != nil {
		return nil, err
	}
	return &ExchangeRouterV2TokenTransferRevertedIterator{contract: _ExchangeRouterV2.contract, event: "TokenTransferReverted", logs: logs, sub: sub}, nil
}

// WatchTokenTransferReverted is a free log subscription operation binding the contract event 0xc9f14d9a0a9b46470c7c0b6c508f8283abaab7f795f153953c58cd4250824dae.
//
// Solidity: event TokenTransferReverted(string reason, bytes returndata)
func (_ExchangeRouterV2 *ExchangeRouterV2Filterer) WatchTokenTransferReverted(opts *bind.WatchOpts, sink chan<- *ExchangeRouterV2TokenTransferReverted) (event.Subscription, error) {

	logs, sub, err := _ExchangeRouterV2.contract.WatchLogs(opts, "TokenTransferReverted")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ExchangeRouterV2TokenTransferReverted)
				if err := _ExchangeRouterV2.contract.UnpackLog(event, "TokenTransferReverted", log); err != nil {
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

// ParseTokenTransferReverted is a log parse operation binding the contract event 0xc9f14d9a0a9b46470c7c0b6c508f8283abaab7f795f153953c58cd4250824dae.
//
// Solidity: event TokenTransferReverted(string reason, bytes returndata)
func (_ExchangeRouterV2 *ExchangeRouterV2Filterer) ParseTokenTransferReverted(log types.Log) (*ExchangeRouterV2TokenTransferReverted, error) {
	event := new(ExchangeRouterV2TokenTransferReverted)
	if err := _ExchangeRouterV2.contract.UnpackLog(event, "TokenTransferReverted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
