// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package dodo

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

// AbracadabraMIMSwapPoolMetaData contains all meta data concerning the AbracadabraMIMSwapPool contract.
var AbracadabraMIMSwapPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AllowanceOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"AllowanceUnderflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrBaseQuoteSame\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrFlashLoanFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrInvalidI\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrInvalidK\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrInvalidLPFeeRate\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrInvalidSignature\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrInvalidTargets\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrIsZero\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrMintAmountNotEnough\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrNoBaseInput\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrNotAllowedImplementationOperator\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrNotClone\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrNotEnough\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrNotImplementation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrNotImplementationOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrNotPaused\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrOverflow\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrReserveAmountNotEnough\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrSellBackNotAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrWithdrawNotEnough\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrZeroQuoteAmount\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ErrZeroQuoteTarget\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientAllowance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidPermit\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PermitExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Reentrancy\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TotalSupplyOverflow\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Approval\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"increaseShares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalShares\",\"type\":\"uint256\"}],\"name\":\"BuyShares\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"borrower\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"assetTo\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"}],\"name\":\"FlashLoan\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"operator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"status\",\"type\":\"bool\"}],\"name\":\"OperatorChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newLpFeeRate\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newI\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newK\",\"type\":\"uint256\"}],\"name\":\"ParametersChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"PausedChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"enumPMMPricing.RState\",\"name\":\"newRState\",\"type\":\"uint8\"}],\"name\":\"RChange\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"payer\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"decreaseShares\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalShares\",\"type\":\"uint256\"}],\"name\":\"SellShares\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"fromToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"toToken\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"fromAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"toAmount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint112\",\"name\":\"newBaseTarget\",\"type\":\"uint112\"},{\"indexed\":false,\"internalType\":\"uint112\",\"name\":\"newQuoteTarget\",\"type\":\"uint112\"}],\"name\":\"TargetChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"TokenRescue\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"Transfer\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DOMAIN_SEPARATOR\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"result\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_I\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_K\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LP_FEE_RATE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MIN_LP_FEE_RATE\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_RESERVE_\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_TARGET_\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_BASE_TOKEN_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_I_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_K_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_LP_FEE_RATE_\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_MT_FEE_RATE_MODEL_\",\"outputs\":[{\"internalType\":\"contractIFeeRateModel\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_PAUSED_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_PROTOCOL_OWNED_POOL_\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_RESERVE_\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_TARGET_\",\"outputs\":[{\"internalType\":\"uint112\",\"name\":\"\",\"type\":\"uint112\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_QUOTE_TOKEN_\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"_RState_\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"}],\"name\":\"allowance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"result\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"approve\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"balanceOf\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"result\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"buyShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"shares\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"baseInput\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteInput\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"correctRState\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"decimals\",\"outputs\":[{\"internalType\":\"uint8\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"assetTo\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flashLoan\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getBaseInput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"input\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getPMMStateForCall\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"K\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"B\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"Q\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"B0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"Q0\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"R\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getQuoteInput\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"input\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getReserves\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"baseReserve\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteReserve\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"getUserFeeRate\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lpFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mtFeeRate\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"implementation\",\"outputs\":[{\"internalType\":\"contractMagicLP\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"baseTokenAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"quoteTokenAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"lpFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"mtFeeRateModel\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"i\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"k\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"protocolOwnedPool\",\"type\":\"bool\"}],\"name\":\"init\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_operator\",\"type\":\"address\"}],\"name\":\"isImplementationOperator\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"name\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"nonces\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"result\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"operators\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"spender\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"value\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"},{\"internalType\":\"uint8\",\"name\":\"v\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"r\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"s\",\"type\":\"bytes32\"}],\"name\":\"permit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"payBaseAmount\",\"type\":\"uint256\"}],\"name\":\"querySellBase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveQuoteAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mtFee\",\"type\":\"uint256\"},{\"internalType\":\"enumPMMPricing.RState\",\"name\":\"newRState\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"newBaseTarget\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"trader\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"payQuoteAmount\",\"type\":\"uint256\"}],\"name\":\"querySellQuote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveBaseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"mtFee\",\"type\":\"uint256\"},{\"internalType\":\"enumPMMPricing.RState\",\"name\":\"newRState\",\"type\":\"uint8\"},{\"internalType\":\"uint256\",\"name\":\"newQuoteTarget\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"ratioSync\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"rescue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"resetTargetAndReserve\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"baseBalance\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteBalance\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"sellBase\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveQuoteAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"}],\"name\":\"sellQuote\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"receiveBaseAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"shareAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"baseMinAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteMinAmount\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"deadline\",\"type\":\"uint256\"}],\"name\":\"sellShares\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"baseAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteAmount\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_operator\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_status\",\"type\":\"bool\"}],\"name\":\"setOperator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"assetTo\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"newLpFeeRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"newI\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"newK\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"baseOutAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"quoteOutAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minBaseReserve\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minQuoteReserve\",\"type\":\"uint256\"}],\"name\":\"setParameters\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"paused\",\"type\":\"bool\"}],\"name\":\"setPaused\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"enumPMMPricing.RState\",\"name\":\"newState\",\"type\":\"uint8\"}],\"name\":\"setRState\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint112\",\"name\":\"baseTarget\",\"type\":\"uint112\"},{\"internalType\":\"uint112\",\"name\":\"quoteTarget\",\"type\":\"uint112\"}],\"name\":\"setTargets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"symbol\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sync\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalSupply\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"result\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transfer\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"from\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"transferFrom\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"version\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"pure\",\"type\":\"function\"}]",
}

// AbracadabraMIMSwapPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use AbracadabraMIMSwapPoolMetaData.ABI instead.
var AbracadabraMIMSwapPoolABI = AbracadabraMIMSwapPoolMetaData.ABI

// AbracadabraMIMSwapPool is an auto generated Go binding around an Ethereum contract.
type AbracadabraMIMSwapPool struct {
	AbracadabraMIMSwapPoolCaller     // Read-only binding to the contract
	AbracadabraMIMSwapPoolTransactor // Write-only binding to the contract
	AbracadabraMIMSwapPoolFilterer   // Log filterer for contract events
}

// AbracadabraMIMSwapPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type AbracadabraMIMSwapPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbracadabraMIMSwapPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type AbracadabraMIMSwapPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbracadabraMIMSwapPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type AbracadabraMIMSwapPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// AbracadabraMIMSwapPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type AbracadabraMIMSwapPoolSession struct {
	Contract     *AbracadabraMIMSwapPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts           // Call options to use throughout this session
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// AbracadabraMIMSwapPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type AbracadabraMIMSwapPoolCallerSession struct {
	Contract *AbracadabraMIMSwapPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                 // Call options to use throughout this session
}

// AbracadabraMIMSwapPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type AbracadabraMIMSwapPoolTransactorSession struct {
	Contract     *AbracadabraMIMSwapPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                 // Transaction auth options to use throughout this session
}

// AbracadabraMIMSwapPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type AbracadabraMIMSwapPoolRaw struct {
	Contract *AbracadabraMIMSwapPool // Generic contract binding to access the raw methods on
}

// AbracadabraMIMSwapPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type AbracadabraMIMSwapPoolCallerRaw struct {
	Contract *AbracadabraMIMSwapPoolCaller // Generic read-only contract binding to access the raw methods on
}

// AbracadabraMIMSwapPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type AbracadabraMIMSwapPoolTransactorRaw struct {
	Contract *AbracadabraMIMSwapPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewAbracadabraMIMSwapPool creates a new instance of AbracadabraMIMSwapPool, bound to a specific deployed contract.
func NewAbracadabraMIMSwapPool(address common.Address, backend bind.ContractBackend) (*AbracadabraMIMSwapPool, error) {
	contract, err := bindAbracadabraMIMSwapPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPool{AbracadabraMIMSwapPoolCaller: AbracadabraMIMSwapPoolCaller{contract: contract}, AbracadabraMIMSwapPoolTransactor: AbracadabraMIMSwapPoolTransactor{contract: contract}, AbracadabraMIMSwapPoolFilterer: AbracadabraMIMSwapPoolFilterer{contract: contract}}, nil
}

// NewAbracadabraMIMSwapPoolCaller creates a new read-only instance of AbracadabraMIMSwapPool, bound to a specific deployed contract.
func NewAbracadabraMIMSwapPoolCaller(address common.Address, caller bind.ContractCaller) (*AbracadabraMIMSwapPoolCaller, error) {
	contract, err := bindAbracadabraMIMSwapPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolCaller{contract: contract}, nil
}

// NewAbracadabraMIMSwapPoolTransactor creates a new write-only instance of AbracadabraMIMSwapPool, bound to a specific deployed contract.
func NewAbracadabraMIMSwapPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*AbracadabraMIMSwapPoolTransactor, error) {
	contract, err := bindAbracadabraMIMSwapPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolTransactor{contract: contract}, nil
}

// NewAbracadabraMIMSwapPoolFilterer creates a new log filterer instance of AbracadabraMIMSwapPool, bound to a specific deployed contract.
func NewAbracadabraMIMSwapPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*AbracadabraMIMSwapPoolFilterer, error) {
	contract, err := bindAbracadabraMIMSwapPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolFilterer{contract: contract}, nil
}

// bindAbracadabraMIMSwapPool binds a generic wrapper to an already deployed contract.
func bindAbracadabraMIMSwapPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := AbracadabraMIMSwapPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AbracadabraMIMSwapPool.Contract.AbracadabraMIMSwapPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.AbracadabraMIMSwapPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.AbracadabraMIMSwapPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _AbracadabraMIMSwapPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _AbracadabraMIMSwapPool.Contract.DOMAINSEPARATOR(&_AbracadabraMIMSwapPool.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _AbracadabraMIMSwapPool.Contract.DOMAINSEPARATOR(&_AbracadabraMIMSwapPool.CallOpts)
}

// MAXI is a free data retrieval call binding the contract method 0x147a7311.
//
// Solidity: function MAX_I() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) MAXI(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "MAX_I")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXI is a free data retrieval call binding the contract method 0x147a7311.
//
// Solidity: function MAX_I() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) MAXI() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.MAXI(&_AbracadabraMIMSwapPool.CallOpts)
}

// MAXI is a free data retrieval call binding the contract method 0x147a7311.
//
// Solidity: function MAX_I() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) MAXI() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.MAXI(&_AbracadabraMIMSwapPool.CallOpts)
}

// MAXK is a free data retrieval call binding the contract method 0x3e4c6ab0.
//
// Solidity: function MAX_K() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) MAXK(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "MAX_K")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXK is a free data retrieval call binding the contract method 0x3e4c6ab0.
//
// Solidity: function MAX_K() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) MAXK() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.MAXK(&_AbracadabraMIMSwapPool.CallOpts)
}

// MAXK is a free data retrieval call binding the contract method 0x3e4c6ab0.
//
// Solidity: function MAX_K() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) MAXK() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.MAXK(&_AbracadabraMIMSwapPool.CallOpts)
}

// MAXLPFEERATE is a free data retrieval call binding the contract method 0x73f6753d.
//
// Solidity: function MAX_LP_FEE_RATE() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) MAXLPFEERATE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "MAX_LP_FEE_RATE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXLPFEERATE is a free data retrieval call binding the contract method 0x73f6753d.
//
// Solidity: function MAX_LP_FEE_RATE() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) MAXLPFEERATE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.MAXLPFEERATE(&_AbracadabraMIMSwapPool.CallOpts)
}

// MAXLPFEERATE is a free data retrieval call binding the contract method 0x73f6753d.
//
// Solidity: function MAX_LP_FEE_RATE() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) MAXLPFEERATE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.MAXLPFEERATE(&_AbracadabraMIMSwapPool.CallOpts)
}

// MINLPFEERATE is a free data retrieval call binding the contract method 0x7277c54f.
//
// Solidity: function MIN_LP_FEE_RATE() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) MINLPFEERATE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "MIN_LP_FEE_RATE")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINLPFEERATE is a free data retrieval call binding the contract method 0x7277c54f.
//
// Solidity: function MIN_LP_FEE_RATE() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) MINLPFEERATE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.MINLPFEERATE(&_AbracadabraMIMSwapPool.CallOpts)
}

// MINLPFEERATE is a free data retrieval call binding the contract method 0x7277c54f.
//
// Solidity: function MIN_LP_FEE_RATE() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) MINLPFEERATE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.MINLPFEERATE(&_AbracadabraMIMSwapPool.CallOpts)
}

// BASERESERVE is a free data retrieval call binding the contract method 0x7d721504.
//
// Solidity: function _BASE_RESERVE_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) BASERESERVE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_BASE_RESERVE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASERESERVE is a free data retrieval call binding the contract method 0x7d721504.
//
// Solidity: function _BASE_RESERVE_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) BASERESERVE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.BASERESERVE(&_AbracadabraMIMSwapPool.CallOpts)
}

// BASERESERVE is a free data retrieval call binding the contract method 0x7d721504.
//
// Solidity: function _BASE_RESERVE_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) BASERESERVE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.BASERESERVE(&_AbracadabraMIMSwapPool.CallOpts)
}

// BASETARGET is a free data retrieval call binding the contract method 0xe539ef49.
//
// Solidity: function _BASE_TARGET_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) BASETARGET(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_BASE_TARGET_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BASETARGET is a free data retrieval call binding the contract method 0xe539ef49.
//
// Solidity: function _BASE_TARGET_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) BASETARGET() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.BASETARGET(&_AbracadabraMIMSwapPool.CallOpts)
}

// BASETARGET is a free data retrieval call binding the contract method 0xe539ef49.
//
// Solidity: function _BASE_TARGET_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) BASETARGET() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.BASETARGET(&_AbracadabraMIMSwapPool.CallOpts)
}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) BASETOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_BASE_TOKEN_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) BASETOKEN() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.BASETOKEN(&_AbracadabraMIMSwapPool.CallOpts)
}

// BASETOKEN is a free data retrieval call binding the contract method 0x4a248d2a.
//
// Solidity: function _BASE_TOKEN_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) BASETOKEN() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.BASETOKEN(&_AbracadabraMIMSwapPool.CallOpts)
}

// I is a free data retrieval call binding the contract method 0xf811d692.
//
// Solidity: function _I_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) I(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_I_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// I is a free data retrieval call binding the contract method 0xf811d692.
//
// Solidity: function _I_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) I() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.I(&_AbracadabraMIMSwapPool.CallOpts)
}

// I is a free data retrieval call binding the contract method 0xf811d692.
//
// Solidity: function _I_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) I() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.I(&_AbracadabraMIMSwapPool.CallOpts)
}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) K(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_K_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) K() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.K(&_AbracadabraMIMSwapPool.CallOpts)
}

// K is a free data retrieval call binding the contract method 0xec2fd46d.
//
// Solidity: function _K_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) K() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.K(&_AbracadabraMIMSwapPool.CallOpts)
}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) LPFEERATE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_LP_FEE_RATE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) LPFEERATE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.LPFEERATE(&_AbracadabraMIMSwapPool.CallOpts)
}

// LPFEERATE is a free data retrieval call binding the contract method 0xab44a7a3.
//
// Solidity: function _LP_FEE_RATE_() view returns(uint256)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) LPFEERATE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.LPFEERATE(&_AbracadabraMIMSwapPool.CallOpts)
}

// MTFEERATEMODEL is a free data retrieval call binding the contract method 0xf6b06e70.
//
// Solidity: function _MT_FEE_RATE_MODEL_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) MTFEERATEMODEL(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_MT_FEE_RATE_MODEL_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MTFEERATEMODEL is a free data retrieval call binding the contract method 0xf6b06e70.
//
// Solidity: function _MT_FEE_RATE_MODEL_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) MTFEERATEMODEL() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.MTFEERATEMODEL(&_AbracadabraMIMSwapPool.CallOpts)
}

// MTFEERATEMODEL is a free data retrieval call binding the contract method 0xf6b06e70.
//
// Solidity: function _MT_FEE_RATE_MODEL_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) MTFEERATEMODEL() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.MTFEERATEMODEL(&_AbracadabraMIMSwapPool.CallOpts)
}

// PAUSED is a free data retrieval call binding the contract method 0x7246772c.
//
// Solidity: function _PAUSED_() view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) PAUSED(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_PAUSED_")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PAUSED is a free data retrieval call binding the contract method 0x7246772c.
//
// Solidity: function _PAUSED_() view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) PAUSED() (bool, error) {
	return _AbracadabraMIMSwapPool.Contract.PAUSED(&_AbracadabraMIMSwapPool.CallOpts)
}

// PAUSED is a free data retrieval call binding the contract method 0x7246772c.
//
// Solidity: function _PAUSED_() view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) PAUSED() (bool, error) {
	return _AbracadabraMIMSwapPool.Contract.PAUSED(&_AbracadabraMIMSwapPool.CallOpts)
}

// PROTOCOLOWNEDPOOL is a free data retrieval call binding the contract method 0xe710500f.
//
// Solidity: function _PROTOCOL_OWNED_POOL_() view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) PROTOCOLOWNEDPOOL(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_PROTOCOL_OWNED_POOL_")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PROTOCOLOWNEDPOOL is a free data retrieval call binding the contract method 0xe710500f.
//
// Solidity: function _PROTOCOL_OWNED_POOL_() view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) PROTOCOLOWNEDPOOL() (bool, error) {
	return _AbracadabraMIMSwapPool.Contract.PROTOCOLOWNEDPOOL(&_AbracadabraMIMSwapPool.CallOpts)
}

// PROTOCOLOWNEDPOOL is a free data retrieval call binding the contract method 0xe710500f.
//
// Solidity: function _PROTOCOL_OWNED_POOL_() view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) PROTOCOLOWNEDPOOL() (bool, error) {
	return _AbracadabraMIMSwapPool.Contract.PROTOCOLOWNEDPOOL(&_AbracadabraMIMSwapPool.CallOpts)
}

// QUOTERESERVE is a free data retrieval call binding the contract method 0xbbf5ce78.
//
// Solidity: function _QUOTE_RESERVE_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) QUOTERESERVE(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_QUOTE_RESERVE_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QUOTERESERVE is a free data retrieval call binding the contract method 0xbbf5ce78.
//
// Solidity: function _QUOTE_RESERVE_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) QUOTERESERVE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.QUOTERESERVE(&_AbracadabraMIMSwapPool.CallOpts)
}

// QUOTERESERVE is a free data retrieval call binding the contract method 0xbbf5ce78.
//
// Solidity: function _QUOTE_RESERVE_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) QUOTERESERVE() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.QUOTERESERVE(&_AbracadabraMIMSwapPool.CallOpts)
}

// QUOTETARGET is a free data retrieval call binding the contract method 0x77f58657.
//
// Solidity: function _QUOTE_TARGET_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) QUOTETARGET(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_QUOTE_TARGET_")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QUOTETARGET is a free data retrieval call binding the contract method 0x77f58657.
//
// Solidity: function _QUOTE_TARGET_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) QUOTETARGET() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.QUOTETARGET(&_AbracadabraMIMSwapPool.CallOpts)
}

// QUOTETARGET is a free data retrieval call binding the contract method 0x77f58657.
//
// Solidity: function _QUOTE_TARGET_() view returns(uint112)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) QUOTETARGET() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.QUOTETARGET(&_AbracadabraMIMSwapPool.CallOpts)
}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) QUOTETOKEN(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_QUOTE_TOKEN_")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) QUOTETOKEN() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.QUOTETOKEN(&_AbracadabraMIMSwapPool.CallOpts)
}

// QUOTETOKEN is a free data retrieval call binding the contract method 0xd4b97046.
//
// Solidity: function _QUOTE_TOKEN_() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) QUOTETOKEN() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.QUOTETOKEN(&_AbracadabraMIMSwapPool.CallOpts)
}

// RState is a free data retrieval call binding the contract method 0xbf357dae.
//
// Solidity: function _RState_() view returns(uint32)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) RState(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "_RState_")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// RState is a free data retrieval call binding the contract method 0xbf357dae.
//
// Solidity: function _RState_() view returns(uint32)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) RState() (uint32, error) {
	return _AbracadabraMIMSwapPool.Contract.RState(&_AbracadabraMIMSwapPool.CallOpts)
}

// RState is a free data retrieval call binding the contract method 0xbf357dae.
//
// Solidity: function _RState_() view returns(uint32)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) RState() (uint32, error) {
	return _AbracadabraMIMSwapPool.Contract.RState(&_AbracadabraMIMSwapPool.CallOpts)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Allowance(opts *bind.CallOpts, owner common.Address, spender common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "allowance", owner, spender)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.Allowance(&_AbracadabraMIMSwapPool.CallOpts, owner, spender)
}

// Allowance is a free data retrieval call binding the contract method 0xdd62ed3e.
//
// Solidity: function allowance(address owner, address spender) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Allowance(owner common.Address, spender common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.Allowance(&_AbracadabraMIMSwapPool.CallOpts, owner, spender)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) BalanceOf(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "balanceOf", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.BalanceOf(&_AbracadabraMIMSwapPool.CallOpts, owner)
}

// BalanceOf is a free data retrieval call binding the contract method 0x70a08231.
//
// Solidity: function balanceOf(address owner) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) BalanceOf(owner common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.BalanceOf(&_AbracadabraMIMSwapPool.CallOpts, owner)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Decimals(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "decimals")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Decimals() (uint8, error) {
	return _AbracadabraMIMSwapPool.Contract.Decimals(&_AbracadabraMIMSwapPool.CallOpts)
}

// Decimals is a free data retrieval call binding the contract method 0x313ce567.
//
// Solidity: function decimals() view returns(uint8)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Decimals() (uint8, error) {
	return _AbracadabraMIMSwapPool.Contract.Decimals(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetBaseInput is a free data retrieval call binding the contract method 0x65f6fcbb.
//
// Solidity: function getBaseInput() view returns(uint256 input)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) GetBaseInput(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "getBaseInput")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetBaseInput is a free data retrieval call binding the contract method 0x65f6fcbb.
//
// Solidity: function getBaseInput() view returns(uint256 input)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) GetBaseInput() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.GetBaseInput(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetBaseInput is a free data retrieval call binding the contract method 0x65f6fcbb.
//
// Solidity: function getBaseInput() view returns(uint256 input)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) GetBaseInput() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.GetBaseInput(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetPMMStateForCall is a free data retrieval call binding the contract method 0xfd1ed7e9.
//
// Solidity: function getPMMStateForCall() view returns(uint256 i, uint256 K, uint256 B, uint256 Q, uint256 B0, uint256 Q0, uint256 R)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) GetPMMStateForCall(opts *bind.CallOpts) (struct {
	I  *big.Int
	K  *big.Int
	B  *big.Int
	Q  *big.Int
	B0 *big.Int
	Q0 *big.Int
	R  *big.Int
}, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "getPMMStateForCall")

	outstruct := new(struct {
		I  *big.Int
		K  *big.Int
		B  *big.Int
		Q  *big.Int
		B0 *big.Int
		Q0 *big.Int
		R  *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.I = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.K = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.B = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Q = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.B0 = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.Q0 = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	outstruct.R = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetPMMStateForCall is a free data retrieval call binding the contract method 0xfd1ed7e9.
//
// Solidity: function getPMMStateForCall() view returns(uint256 i, uint256 K, uint256 B, uint256 Q, uint256 B0, uint256 Q0, uint256 R)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) GetPMMStateForCall() (struct {
	I  *big.Int
	K  *big.Int
	B  *big.Int
	Q  *big.Int
	B0 *big.Int
	Q0 *big.Int
	R  *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.GetPMMStateForCall(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetPMMStateForCall is a free data retrieval call binding the contract method 0xfd1ed7e9.
//
// Solidity: function getPMMStateForCall() view returns(uint256 i, uint256 K, uint256 B, uint256 Q, uint256 B0, uint256 Q0, uint256 R)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) GetPMMStateForCall() (struct {
	I  *big.Int
	K  *big.Int
	B  *big.Int
	Q  *big.Int
	B0 *big.Int
	Q0 *big.Int
	R  *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.GetPMMStateForCall(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetQuoteInput is a free data retrieval call binding the contract method 0x71f9100c.
//
// Solidity: function getQuoteInput() view returns(uint256 input)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) GetQuoteInput(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "getQuoteInput")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetQuoteInput is a free data retrieval call binding the contract method 0x71f9100c.
//
// Solidity: function getQuoteInput() view returns(uint256 input)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) GetQuoteInput() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.GetQuoteInput(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetQuoteInput is a free data retrieval call binding the contract method 0x71f9100c.
//
// Solidity: function getQuoteInput() view returns(uint256 input)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) GetQuoteInput() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.GetQuoteInput(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 baseReserve, uint256 quoteReserve)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) GetReserves(opts *bind.CallOpts) (struct {
	BaseReserve  *big.Int
	QuoteReserve *big.Int
}, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "getReserves")

	outstruct := new(struct {
		BaseReserve  *big.Int
		QuoteReserve *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.BaseReserve = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.QuoteReserve = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 baseReserve, uint256 quoteReserve)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) GetReserves() (struct {
	BaseReserve  *big.Int
	QuoteReserve *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.GetReserves(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetReserves is a free data retrieval call binding the contract method 0x0902f1ac.
//
// Solidity: function getReserves() view returns(uint256 baseReserve, uint256 quoteReserve)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) GetReserves() (struct {
	BaseReserve  *big.Int
	QuoteReserve *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.GetReserves(&_AbracadabraMIMSwapPool.CallOpts)
}

// GetUserFeeRate is a free data retrieval call binding the contract method 0x44096609.
//
// Solidity: function getUserFeeRate(address user) view returns(uint256 lpFeeRate, uint256 mtFeeRate)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) GetUserFeeRate(opts *bind.CallOpts, user common.Address) (struct {
	LpFeeRate *big.Int
	MtFeeRate *big.Int
}, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "getUserFeeRate", user)

	outstruct := new(struct {
		LpFeeRate *big.Int
		MtFeeRate *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LpFeeRate = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.MtFeeRate = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// GetUserFeeRate is a free data retrieval call binding the contract method 0x44096609.
//
// Solidity: function getUserFeeRate(address user) view returns(uint256 lpFeeRate, uint256 mtFeeRate)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) GetUserFeeRate(user common.Address) (struct {
	LpFeeRate *big.Int
	MtFeeRate *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.GetUserFeeRate(&_AbracadabraMIMSwapPool.CallOpts, user)
}

// GetUserFeeRate is a free data retrieval call binding the contract method 0x44096609.
//
// Solidity: function getUserFeeRate(address user) view returns(uint256 lpFeeRate, uint256 mtFeeRate)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) GetUserFeeRate(user common.Address) (struct {
	LpFeeRate *big.Int
	MtFeeRate *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.GetUserFeeRate(&_AbracadabraMIMSwapPool.CallOpts, user)
}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Implementation(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "implementation")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Implementation() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.Implementation(&_AbracadabraMIMSwapPool.CallOpts)
}

// Implementation is a free data retrieval call binding the contract method 0x5c60da1b.
//
// Solidity: function implementation() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Implementation() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.Implementation(&_AbracadabraMIMSwapPool.CallOpts)
}

// IsImplementationOperator is a free data retrieval call binding the contract method 0xe07759df.
//
// Solidity: function isImplementationOperator(address _operator) view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) IsImplementationOperator(opts *bind.CallOpts, _operator common.Address) (bool, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "isImplementationOperator", _operator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsImplementationOperator is a free data retrieval call binding the contract method 0xe07759df.
//
// Solidity: function isImplementationOperator(address _operator) view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) IsImplementationOperator(_operator common.Address) (bool, error) {
	return _AbracadabraMIMSwapPool.Contract.IsImplementationOperator(&_AbracadabraMIMSwapPool.CallOpts, _operator)
}

// IsImplementationOperator is a free data retrieval call binding the contract method 0xe07759df.
//
// Solidity: function isImplementationOperator(address _operator) view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) IsImplementationOperator(_operator common.Address) (bool, error) {
	return _AbracadabraMIMSwapPool.Contract.IsImplementationOperator(&_AbracadabraMIMSwapPool.CallOpts, _operator)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Name(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "name")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Name() (string, error) {
	return _AbracadabraMIMSwapPool.Contract.Name(&_AbracadabraMIMSwapPool.CallOpts)
}

// Name is a free data retrieval call binding the contract method 0x06fdde03.
//
// Solidity: function name() view returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Name() (string, error) {
	return _AbracadabraMIMSwapPool.Contract.Name(&_AbracadabraMIMSwapPool.CallOpts)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Nonces(opts *bind.CallOpts, owner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "nonces", owner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Nonces(owner common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.Nonces(&_AbracadabraMIMSwapPool.CallOpts, owner)
}

// Nonces is a free data retrieval call binding the contract method 0x7ecebe00.
//
// Solidity: function nonces(address owner) view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Nonces(owner common.Address) (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.Nonces(&_AbracadabraMIMSwapPool.CallOpts, owner)
}

// Operators is a free data retrieval call binding the contract method 0x13e7c9d8.
//
// Solidity: function operators(address ) view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Operators(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "operators", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Operators is a free data retrieval call binding the contract method 0x13e7c9d8.
//
// Solidity: function operators(address ) view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Operators(arg0 common.Address) (bool, error) {
	return _AbracadabraMIMSwapPool.Contract.Operators(&_AbracadabraMIMSwapPool.CallOpts, arg0)
}

// Operators is a free data retrieval call binding the contract method 0x13e7c9d8.
//
// Solidity: function operators(address ) view returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Operators(arg0 common.Address) (bool, error) {
	return _AbracadabraMIMSwapPool.Contract.Operators(&_AbracadabraMIMSwapPool.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Owner() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.Owner(&_AbracadabraMIMSwapPool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Owner() (common.Address, error) {
	return _AbracadabraMIMSwapPool.Contract.Owner(&_AbracadabraMIMSwapPool.CallOpts)
}

// QuerySellBase is a free data retrieval call binding the contract method 0x79a04876.
//
// Solidity: function querySellBase(address trader, uint256 payBaseAmount) view returns(uint256 receiveQuoteAmount, uint256 mtFee, uint8 newRState, uint256 newBaseTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) QuerySellBase(opts *bind.CallOpts, trader common.Address, payBaseAmount *big.Int) (struct {
	ReceiveQuoteAmount *big.Int
	MtFee              *big.Int
	NewRState          uint8
	NewBaseTarget      *big.Int
}, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "querySellBase", trader, payBaseAmount)

	outstruct := new(struct {
		ReceiveQuoteAmount *big.Int
		MtFee              *big.Int
		NewRState          uint8
		NewBaseTarget      *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReceiveQuoteAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.MtFee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.NewRState = *abi.ConvertType(out[2], new(uint8)).(*uint8)
	outstruct.NewBaseTarget = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuerySellBase is a free data retrieval call binding the contract method 0x79a04876.
//
// Solidity: function querySellBase(address trader, uint256 payBaseAmount) view returns(uint256 receiveQuoteAmount, uint256 mtFee, uint8 newRState, uint256 newBaseTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) QuerySellBase(trader common.Address, payBaseAmount *big.Int) (struct {
	ReceiveQuoteAmount *big.Int
	MtFee              *big.Int
	NewRState          uint8
	NewBaseTarget      *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.QuerySellBase(&_AbracadabraMIMSwapPool.CallOpts, trader, payBaseAmount)
}

// QuerySellBase is a free data retrieval call binding the contract method 0x79a04876.
//
// Solidity: function querySellBase(address trader, uint256 payBaseAmount) view returns(uint256 receiveQuoteAmount, uint256 mtFee, uint8 newRState, uint256 newBaseTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) QuerySellBase(trader common.Address, payBaseAmount *big.Int) (struct {
	ReceiveQuoteAmount *big.Int
	MtFee              *big.Int
	NewRState          uint8
	NewBaseTarget      *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.QuerySellBase(&_AbracadabraMIMSwapPool.CallOpts, trader, payBaseAmount)
}

// QuerySellQuote is a free data retrieval call binding the contract method 0x66410a21.
//
// Solidity: function querySellQuote(address trader, uint256 payQuoteAmount) view returns(uint256 receiveBaseAmount, uint256 mtFee, uint8 newRState, uint256 newQuoteTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) QuerySellQuote(opts *bind.CallOpts, trader common.Address, payQuoteAmount *big.Int) (struct {
	ReceiveBaseAmount *big.Int
	MtFee             *big.Int
	NewRState         uint8
	NewQuoteTarget    *big.Int
}, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "querySellQuote", trader, payQuoteAmount)

	outstruct := new(struct {
		ReceiveBaseAmount *big.Int
		MtFee             *big.Int
		NewRState         uint8
		NewQuoteTarget    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.ReceiveBaseAmount = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.MtFee = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.NewRState = *abi.ConvertType(out[2], new(uint8)).(*uint8)
	outstruct.NewQuoteTarget = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// QuerySellQuote is a free data retrieval call binding the contract method 0x66410a21.
//
// Solidity: function querySellQuote(address trader, uint256 payQuoteAmount) view returns(uint256 receiveBaseAmount, uint256 mtFee, uint8 newRState, uint256 newQuoteTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) QuerySellQuote(trader common.Address, payQuoteAmount *big.Int) (struct {
	ReceiveBaseAmount *big.Int
	MtFee             *big.Int
	NewRState         uint8
	NewQuoteTarget    *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.QuerySellQuote(&_AbracadabraMIMSwapPool.CallOpts, trader, payQuoteAmount)
}

// QuerySellQuote is a free data retrieval call binding the contract method 0x66410a21.
//
// Solidity: function querySellQuote(address trader, uint256 payQuoteAmount) view returns(uint256 receiveBaseAmount, uint256 mtFee, uint8 newRState, uint256 newQuoteTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) QuerySellQuote(trader common.Address, payQuoteAmount *big.Int) (struct {
	ReceiveBaseAmount *big.Int
	MtFee             *big.Int
	NewRState         uint8
	NewQuoteTarget    *big.Int
}, error) {
	return _AbracadabraMIMSwapPool.Contract.QuerySellQuote(&_AbracadabraMIMSwapPool.CallOpts, trader, payQuoteAmount)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Symbol(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "symbol")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Symbol() (string, error) {
	return _AbracadabraMIMSwapPool.Contract.Symbol(&_AbracadabraMIMSwapPool.CallOpts)
}

// Symbol is a free data retrieval call binding the contract method 0x95d89b41.
//
// Solidity: function symbol() pure returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Symbol() (string, error) {
	return _AbracadabraMIMSwapPool.Contract.Symbol(&_AbracadabraMIMSwapPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) TotalSupply(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "totalSupply")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) TotalSupply() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.TotalSupply(&_AbracadabraMIMSwapPool.CallOpts)
}

// TotalSupply is a free data retrieval call binding the contract method 0x18160ddd.
//
// Solidity: function totalSupply() view returns(uint256 result)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) TotalSupply() (*big.Int, error) {
	return _AbracadabraMIMSwapPool.Contract.TotalSupply(&_AbracadabraMIMSwapPool.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _AbracadabraMIMSwapPool.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Version() (string, error) {
	return _AbracadabraMIMSwapPool.Contract.Version(&_AbracadabraMIMSwapPool.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() pure returns(string)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolCallerSession) Version() (string, error) {
	return _AbracadabraMIMSwapPool.Contract.Version(&_AbracadabraMIMSwapPool.CallOpts)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) Approve(opts *bind.TransactOpts, spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "approve", spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Approve(&_AbracadabraMIMSwapPool.TransactOpts, spender, amount)
}

// Approve is a paid mutator transaction binding the contract method 0x095ea7b3.
//
// Solidity: function approve(address spender, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) Approve(spender common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Approve(&_AbracadabraMIMSwapPool.TransactOpts, spender, amount)
}

// BuyShares is a paid mutator transaction binding the contract method 0x4c85b425.
//
// Solidity: function buyShares(address to) returns(uint256 shares, uint256 baseInput, uint256 quoteInput)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) BuyShares(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "buyShares", to)
}

// BuyShares is a paid mutator transaction binding the contract method 0x4c85b425.
//
// Solidity: function buyShares(address to) returns(uint256 shares, uint256 baseInput, uint256 quoteInput)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) BuyShares(to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.BuyShares(&_AbracadabraMIMSwapPool.TransactOpts, to)
}

// BuyShares is a paid mutator transaction binding the contract method 0x4c85b425.
//
// Solidity: function buyShares(address to) returns(uint256 shares, uint256 baseInput, uint256 quoteInput)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) BuyShares(to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.BuyShares(&_AbracadabraMIMSwapPool.TransactOpts, to)
}

// CorrectRState is a paid mutator transaction binding the contract method 0x73d74cf8.
//
// Solidity: function correctRState() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) CorrectRState(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "correctRState")
}

// CorrectRState is a paid mutator transaction binding the contract method 0x73d74cf8.
//
// Solidity: function correctRState() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) CorrectRState() (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.CorrectRState(&_AbracadabraMIMSwapPool.TransactOpts)
}

// CorrectRState is a paid mutator transaction binding the contract method 0x73d74cf8.
//
// Solidity: function correctRState() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) CorrectRState() (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.CorrectRState(&_AbracadabraMIMSwapPool.TransactOpts)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xd0a494e4.
//
// Solidity: function flashLoan(uint256 baseAmount, uint256 quoteAmount, address assetTo, bytes data) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) FlashLoan(opts *bind.TransactOpts, baseAmount *big.Int, quoteAmount *big.Int, assetTo common.Address, data []byte) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "flashLoan", baseAmount, quoteAmount, assetTo, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xd0a494e4.
//
// Solidity: function flashLoan(uint256 baseAmount, uint256 quoteAmount, address assetTo, bytes data) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) FlashLoan(baseAmount *big.Int, quoteAmount *big.Int, assetTo common.Address, data []byte) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.FlashLoan(&_AbracadabraMIMSwapPool.TransactOpts, baseAmount, quoteAmount, assetTo, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xd0a494e4.
//
// Solidity: function flashLoan(uint256 baseAmount, uint256 quoteAmount, address assetTo, bytes data) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) FlashLoan(baseAmount *big.Int, quoteAmount *big.Int, assetTo common.Address, data []byte) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.FlashLoan(&_AbracadabraMIMSwapPool.TransactOpts, baseAmount, quoteAmount, assetTo, data)
}

// Init is a paid mutator transaction binding the contract method 0x9452879f.
//
// Solidity: function init(address baseTokenAddress, address quoteTokenAddress, uint256 lpFeeRate, address mtFeeRateModel, uint256 i, uint256 k, bool protocolOwnedPool) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) Init(opts *bind.TransactOpts, baseTokenAddress common.Address, quoteTokenAddress common.Address, lpFeeRate *big.Int, mtFeeRateModel common.Address, i *big.Int, k *big.Int, protocolOwnedPool bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "init", baseTokenAddress, quoteTokenAddress, lpFeeRate, mtFeeRateModel, i, k, protocolOwnedPool)
}

// Init is a paid mutator transaction binding the contract method 0x9452879f.
//
// Solidity: function init(address baseTokenAddress, address quoteTokenAddress, uint256 lpFeeRate, address mtFeeRateModel, uint256 i, uint256 k, bool protocolOwnedPool) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Init(baseTokenAddress common.Address, quoteTokenAddress common.Address, lpFeeRate *big.Int, mtFeeRateModel common.Address, i *big.Int, k *big.Int, protocolOwnedPool bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Init(&_AbracadabraMIMSwapPool.TransactOpts, baseTokenAddress, quoteTokenAddress, lpFeeRate, mtFeeRateModel, i, k, protocolOwnedPool)
}

// Init is a paid mutator transaction binding the contract method 0x9452879f.
//
// Solidity: function init(address baseTokenAddress, address quoteTokenAddress, uint256 lpFeeRate, address mtFeeRateModel, uint256 i, uint256 k, bool protocolOwnedPool) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) Init(baseTokenAddress common.Address, quoteTokenAddress common.Address, lpFeeRate *big.Int, mtFeeRateModel common.Address, i *big.Int, k *big.Int, protocolOwnedPool bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Init(&_AbracadabraMIMSwapPool.TransactOpts, baseTokenAddress, quoteTokenAddress, lpFeeRate, mtFeeRateModel, i, k, protocolOwnedPool)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) Permit(opts *bind.TransactOpts, owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "permit", owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Permit(&_AbracadabraMIMSwapPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// Permit is a paid mutator transaction binding the contract method 0xd505accf.
//
// Solidity: function permit(address owner, address spender, uint256 value, uint256 deadline, uint8 v, bytes32 r, bytes32 s) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) Permit(owner common.Address, spender common.Address, value *big.Int, deadline *big.Int, v uint8, r [32]byte, s [32]byte) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Permit(&_AbracadabraMIMSwapPool.TransactOpts, owner, spender, value, deadline, v, r, s)
}

// RatioSync is a paid mutator transaction binding the contract method 0xc57a5d03.
//
// Solidity: function ratioSync() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) RatioSync(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "ratioSync")
}

// RatioSync is a paid mutator transaction binding the contract method 0xc57a5d03.
//
// Solidity: function ratioSync() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) RatioSync() (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.RatioSync(&_AbracadabraMIMSwapPool.TransactOpts)
}

// RatioSync is a paid mutator transaction binding the contract method 0xc57a5d03.
//
// Solidity: function ratioSync() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) RatioSync() (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.RatioSync(&_AbracadabraMIMSwapPool.TransactOpts)
}

// Rescue is a paid mutator transaction binding the contract method 0x20ff430b.
//
// Solidity: function rescue(address token, address to, uint256 amount) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) Rescue(opts *bind.TransactOpts, token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "rescue", token, to, amount)
}

// Rescue is a paid mutator transaction binding the contract method 0x20ff430b.
//
// Solidity: function rescue(address token, address to, uint256 amount) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Rescue(token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Rescue(&_AbracadabraMIMSwapPool.TransactOpts, token, to, amount)
}

// Rescue is a paid mutator transaction binding the contract method 0x20ff430b.
//
// Solidity: function rescue(address token, address to, uint256 amount) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) Rescue(token common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Rescue(&_AbracadabraMIMSwapPool.TransactOpts, token, to, amount)
}

// ResetTargetAndReserve is a paid mutator transaction binding the contract method 0x91685a31.
//
// Solidity: function resetTargetAndReserve() returns(uint256 baseBalance, uint256 quoteBalance)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) ResetTargetAndReserve(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "resetTargetAndReserve")
}

// ResetTargetAndReserve is a paid mutator transaction binding the contract method 0x91685a31.
//
// Solidity: function resetTargetAndReserve() returns(uint256 baseBalance, uint256 quoteBalance)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) ResetTargetAndReserve() (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.ResetTargetAndReserve(&_AbracadabraMIMSwapPool.TransactOpts)
}

// ResetTargetAndReserve is a paid mutator transaction binding the contract method 0x91685a31.
//
// Solidity: function resetTargetAndReserve() returns(uint256 baseBalance, uint256 quoteBalance)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) ResetTargetAndReserve() (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.ResetTargetAndReserve(&_AbracadabraMIMSwapPool.TransactOpts)
}

// SellBase is a paid mutator transaction binding the contract method 0xbd6015b4.
//
// Solidity: function sellBase(address to) returns(uint256 receiveQuoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) SellBase(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "sellBase", to)
}

// SellBase is a paid mutator transaction binding the contract method 0xbd6015b4.
//
// Solidity: function sellBase(address to) returns(uint256 receiveQuoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) SellBase(to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SellBase(&_AbracadabraMIMSwapPool.TransactOpts, to)
}

// SellBase is a paid mutator transaction binding the contract method 0xbd6015b4.
//
// Solidity: function sellBase(address to) returns(uint256 receiveQuoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) SellBase(to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SellBase(&_AbracadabraMIMSwapPool.TransactOpts, to)
}

// SellQuote is a paid mutator transaction binding the contract method 0xdd93f59a.
//
// Solidity: function sellQuote(address to) returns(uint256 receiveBaseAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) SellQuote(opts *bind.TransactOpts, to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "sellQuote", to)
}

// SellQuote is a paid mutator transaction binding the contract method 0xdd93f59a.
//
// Solidity: function sellQuote(address to) returns(uint256 receiveBaseAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) SellQuote(to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SellQuote(&_AbracadabraMIMSwapPool.TransactOpts, to)
}

// SellQuote is a paid mutator transaction binding the contract method 0xdd93f59a.
//
// Solidity: function sellQuote(address to) returns(uint256 receiveBaseAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) SellQuote(to common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SellQuote(&_AbracadabraMIMSwapPool.TransactOpts, to)
}

// SellShares is a paid mutator transaction binding the contract method 0xb56ceaa6.
//
// Solidity: function sellShares(uint256 shareAmount, address to, uint256 baseMinAmount, uint256 quoteMinAmount, bytes data, uint256 deadline) returns(uint256 baseAmount, uint256 quoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) SellShares(opts *bind.TransactOpts, shareAmount *big.Int, to common.Address, baseMinAmount *big.Int, quoteMinAmount *big.Int, data []byte, deadline *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "sellShares", shareAmount, to, baseMinAmount, quoteMinAmount, data, deadline)
}

// SellShares is a paid mutator transaction binding the contract method 0xb56ceaa6.
//
// Solidity: function sellShares(uint256 shareAmount, address to, uint256 baseMinAmount, uint256 quoteMinAmount, bytes data, uint256 deadline) returns(uint256 baseAmount, uint256 quoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) SellShares(shareAmount *big.Int, to common.Address, baseMinAmount *big.Int, quoteMinAmount *big.Int, data []byte, deadline *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SellShares(&_AbracadabraMIMSwapPool.TransactOpts, shareAmount, to, baseMinAmount, quoteMinAmount, data, deadline)
}

// SellShares is a paid mutator transaction binding the contract method 0xb56ceaa6.
//
// Solidity: function sellShares(uint256 shareAmount, address to, uint256 baseMinAmount, uint256 quoteMinAmount, bytes data, uint256 deadline) returns(uint256 baseAmount, uint256 quoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) SellShares(shareAmount *big.Int, to common.Address, baseMinAmount *big.Int, quoteMinAmount *big.Int, data []byte, deadline *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SellShares(&_AbracadabraMIMSwapPool.TransactOpts, shareAmount, to, baseMinAmount, quoteMinAmount, data, deadline)
}

// SetOperator is a paid mutator transaction binding the contract method 0x558a7297.
//
// Solidity: function setOperator(address _operator, bool _status) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) SetOperator(opts *bind.TransactOpts, _operator common.Address, _status bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "setOperator", _operator, _status)
}

// SetOperator is a paid mutator transaction binding the contract method 0x558a7297.
//
// Solidity: function setOperator(address _operator, bool _status) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) SetOperator(_operator common.Address, _status bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetOperator(&_AbracadabraMIMSwapPool.TransactOpts, _operator, _status)
}

// SetOperator is a paid mutator transaction binding the contract method 0x558a7297.
//
// Solidity: function setOperator(address _operator, bool _status) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) SetOperator(_operator common.Address, _status bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetOperator(&_AbracadabraMIMSwapPool.TransactOpts, _operator, _status)
}

// SetParameters is a paid mutator transaction binding the contract method 0x27bb555b.
//
// Solidity: function setParameters(address assetTo, uint256 newLpFeeRate, uint256 newI, uint256 newK, uint256 baseOutAmount, uint256 quoteOutAmount, uint256 minBaseReserve, uint256 minQuoteReserve) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) SetParameters(opts *bind.TransactOpts, assetTo common.Address, newLpFeeRate *big.Int, newI *big.Int, newK *big.Int, baseOutAmount *big.Int, quoteOutAmount *big.Int, minBaseReserve *big.Int, minQuoteReserve *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "setParameters", assetTo, newLpFeeRate, newI, newK, baseOutAmount, quoteOutAmount, minBaseReserve, minQuoteReserve)
}

// SetParameters is a paid mutator transaction binding the contract method 0x27bb555b.
//
// Solidity: function setParameters(address assetTo, uint256 newLpFeeRate, uint256 newI, uint256 newK, uint256 baseOutAmount, uint256 quoteOutAmount, uint256 minBaseReserve, uint256 minQuoteReserve) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) SetParameters(assetTo common.Address, newLpFeeRate *big.Int, newI *big.Int, newK *big.Int, baseOutAmount *big.Int, quoteOutAmount *big.Int, minBaseReserve *big.Int, minQuoteReserve *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetParameters(&_AbracadabraMIMSwapPool.TransactOpts, assetTo, newLpFeeRate, newI, newK, baseOutAmount, quoteOutAmount, minBaseReserve, minQuoteReserve)
}

// SetParameters is a paid mutator transaction binding the contract method 0x27bb555b.
//
// Solidity: function setParameters(address assetTo, uint256 newLpFeeRate, uint256 newI, uint256 newK, uint256 baseOutAmount, uint256 quoteOutAmount, uint256 minBaseReserve, uint256 minQuoteReserve) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) SetParameters(assetTo common.Address, newLpFeeRate *big.Int, newI *big.Int, newK *big.Int, baseOutAmount *big.Int, quoteOutAmount *big.Int, minBaseReserve *big.Int, minQuoteReserve *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetParameters(&_AbracadabraMIMSwapPool.TransactOpts, assetTo, newLpFeeRate, newI, newK, baseOutAmount, quoteOutAmount, minBaseReserve, minQuoteReserve)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) SetPaused(opts *bind.TransactOpts, paused bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "setPaused", paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetPaused(&_AbracadabraMIMSwapPool.TransactOpts, paused)
}

// SetPaused is a paid mutator transaction binding the contract method 0x16c38b3c.
//
// Solidity: function setPaused(bool paused) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) SetPaused(paused bool) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetPaused(&_AbracadabraMIMSwapPool.TransactOpts, paused)
}

// SetRState is a paid mutator transaction binding the contract method 0xb14d9036.
//
// Solidity: function setRState(uint8 newState) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) SetRState(opts *bind.TransactOpts, newState uint8) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "setRState", newState)
}

// SetRState is a paid mutator transaction binding the contract method 0xb14d9036.
//
// Solidity: function setRState(uint8 newState) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) SetRState(newState uint8) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetRState(&_AbracadabraMIMSwapPool.TransactOpts, newState)
}

// SetRState is a paid mutator transaction binding the contract method 0xb14d9036.
//
// Solidity: function setRState(uint8 newState) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) SetRState(newState uint8) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetRState(&_AbracadabraMIMSwapPool.TransactOpts, newState)
}

// SetTargets is a paid mutator transaction binding the contract method 0x33111c30.
//
// Solidity: function setTargets(uint112 baseTarget, uint112 quoteTarget) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) SetTargets(opts *bind.TransactOpts, baseTarget *big.Int, quoteTarget *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "setTargets", baseTarget, quoteTarget)
}

// SetTargets is a paid mutator transaction binding the contract method 0x33111c30.
//
// Solidity: function setTargets(uint112 baseTarget, uint112 quoteTarget) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) SetTargets(baseTarget *big.Int, quoteTarget *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetTargets(&_AbracadabraMIMSwapPool.TransactOpts, baseTarget, quoteTarget)
}

// SetTargets is a paid mutator transaction binding the contract method 0x33111c30.
//
// Solidity: function setTargets(uint112 baseTarget, uint112 quoteTarget) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) SetTargets(baseTarget *big.Int, quoteTarget *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.SetTargets(&_AbracadabraMIMSwapPool.TransactOpts, baseTarget, quoteTarget)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) Sync(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "sync")
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Sync() (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Sync(&_AbracadabraMIMSwapPool.TransactOpts)
}

// Sync is a paid mutator transaction binding the contract method 0xfff6cae9.
//
// Solidity: function sync() returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) Sync() (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Sync(&_AbracadabraMIMSwapPool.TransactOpts)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) Transfer(opts *bind.TransactOpts, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "transfer", to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Transfer(&_AbracadabraMIMSwapPool.TransactOpts, to, amount)
}

// Transfer is a paid mutator transaction binding the contract method 0xa9059cbb.
//
// Solidity: function transfer(address to, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) Transfer(to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.Transfer(&_AbracadabraMIMSwapPool.TransactOpts, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) TransferFrom(opts *bind.TransactOpts, from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "transferFrom", from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.TransferFrom(&_AbracadabraMIMSwapPool.TransactOpts, from, to, amount)
}

// TransferFrom is a paid mutator transaction binding the contract method 0x23b872dd.
//
// Solidity: function transferFrom(address from, address to, uint256 amount) returns(bool)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) TransferFrom(from common.Address, to common.Address, amount *big.Int) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.TransferFrom(&_AbracadabraMIMSwapPool.TransactOpts, from, to, amount)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.TransferOwnership(&_AbracadabraMIMSwapPool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _AbracadabraMIMSwapPool.Contract.TransferOwnership(&_AbracadabraMIMSwapPool.TransactOpts, newOwner)
}

// AbracadabraMIMSwapPoolApprovalIterator is returned from FilterApproval and is used to iterate over the raw logs and unpacked data for Approval events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolApprovalIterator struct {
	Event *AbracadabraMIMSwapPoolApproval // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolApprovalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolApproval)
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
		it.Event = new(AbracadabraMIMSwapPoolApproval)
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
func (it *AbracadabraMIMSwapPoolApprovalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolApprovalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolApproval represents a Approval event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolApproval struct {
	Owner   common.Address
	Spender common.Address
	Amount  *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterApproval is a free log retrieval operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterApproval(opts *bind.FilterOpts, owner []common.Address, spender []common.Address) (*AbracadabraMIMSwapPoolApprovalIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolApprovalIterator{contract: _AbracadabraMIMSwapPool.contract, event: "Approval", logs: logs, sub: sub}, nil
}

// WatchApproval is a free log subscription operation binding the contract event 0x8c5be1e5ebec7d5bd14f71427d1e84f3dd0314c0f7b2291e5b200ac8c7c3b925.
//
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchApproval(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolApproval, owner []common.Address, spender []common.Address) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var spenderRule []interface{}
	for _, spenderItem := range spender {
		spenderRule = append(spenderRule, spenderItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "Approval", ownerRule, spenderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolApproval)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "Approval", log); err != nil {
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
// Solidity: event Approval(address indexed owner, address indexed spender, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseApproval(log types.Log) (*AbracadabraMIMSwapPoolApproval, error) {
	event := new(AbracadabraMIMSwapPoolApproval)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "Approval", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolBuySharesIterator is returned from FilterBuyShares and is used to iterate over the raw logs and unpacked data for BuyShares events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolBuySharesIterator struct {
	Event *AbracadabraMIMSwapPoolBuyShares // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolBuySharesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolBuyShares)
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
		it.Event = new(AbracadabraMIMSwapPoolBuyShares)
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
func (it *AbracadabraMIMSwapPoolBuySharesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolBuySharesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolBuyShares represents a BuyShares event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolBuyShares struct {
	To             common.Address
	IncreaseShares *big.Int
	TotalShares    *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterBuyShares is a free log retrieval operation binding the contract event 0x1c172440bdebb59cd92a7f08f4227903a3305ab6f880cb25f93eddb66843a102.
//
// Solidity: event BuyShares(address to, uint256 increaseShares, uint256 totalShares)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterBuyShares(opts *bind.FilterOpts) (*AbracadabraMIMSwapPoolBuySharesIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "BuyShares")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolBuySharesIterator{contract: _AbracadabraMIMSwapPool.contract, event: "BuyShares", logs: logs, sub: sub}, nil
}

// WatchBuyShares is a free log subscription operation binding the contract event 0x1c172440bdebb59cd92a7f08f4227903a3305ab6f880cb25f93eddb66843a102.
//
// Solidity: event BuyShares(address to, uint256 increaseShares, uint256 totalShares)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchBuyShares(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolBuyShares) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "BuyShares")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolBuyShares)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "BuyShares", log); err != nil {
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

// ParseBuyShares is a log parse operation binding the contract event 0x1c172440bdebb59cd92a7f08f4227903a3305ab6f880cb25f93eddb66843a102.
//
// Solidity: event BuyShares(address to, uint256 increaseShares, uint256 totalShares)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseBuyShares(log types.Log) (*AbracadabraMIMSwapPoolBuyShares, error) {
	event := new(AbracadabraMIMSwapPoolBuyShares)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "BuyShares", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolFlashLoanIterator is returned from FilterFlashLoan and is used to iterate over the raw logs and unpacked data for FlashLoan events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolFlashLoanIterator struct {
	Event *AbracadabraMIMSwapPoolFlashLoan // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolFlashLoan)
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
		it.Event = new(AbracadabraMIMSwapPoolFlashLoan)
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
func (it *AbracadabraMIMSwapPoolFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolFlashLoan represents a FlashLoan event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolFlashLoan struct {
	Borrower    common.Address
	AssetTo     common.Address
	BaseAmount  *big.Int
	QuoteAmount *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterFlashLoan is a free log retrieval operation binding the contract event 0x0d7d75e01ab95780d3cd1c8ec0dd6c2ce19e3a20427eec8bf53283b6fb8e95f0.
//
// Solidity: event FlashLoan(address borrower, address assetTo, uint256 baseAmount, uint256 quoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterFlashLoan(opts *bind.FilterOpts) (*AbracadabraMIMSwapPoolFlashLoanIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "FlashLoan")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolFlashLoanIterator{contract: _AbracadabraMIMSwapPool.contract, event: "FlashLoan", logs: logs, sub: sub}, nil
}

// WatchFlashLoan is a free log subscription operation binding the contract event 0x0d7d75e01ab95780d3cd1c8ec0dd6c2ce19e3a20427eec8bf53283b6fb8e95f0.
//
// Solidity: event FlashLoan(address borrower, address assetTo, uint256 baseAmount, uint256 quoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchFlashLoan(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolFlashLoan) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "FlashLoan")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolFlashLoan)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "FlashLoan", log); err != nil {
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

// ParseFlashLoan is a log parse operation binding the contract event 0x0d7d75e01ab95780d3cd1c8ec0dd6c2ce19e3a20427eec8bf53283b6fb8e95f0.
//
// Solidity: event FlashLoan(address borrower, address assetTo, uint256 baseAmount, uint256 quoteAmount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseFlashLoan(log types.Log) (*AbracadabraMIMSwapPoolFlashLoan, error) {
	event := new(AbracadabraMIMSwapPoolFlashLoan)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "FlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolOperatorChangedIterator is returned from FilterOperatorChanged and is used to iterate over the raw logs and unpacked data for OperatorChanged events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolOperatorChangedIterator struct {
	Event *AbracadabraMIMSwapPoolOperatorChanged // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolOperatorChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolOperatorChanged)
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
		it.Event = new(AbracadabraMIMSwapPoolOperatorChanged)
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
func (it *AbracadabraMIMSwapPoolOperatorChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolOperatorChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolOperatorChanged represents a OperatorChanged event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolOperatorChanged struct {
	Operator common.Address
	Status   bool
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOperatorChanged is a free log retrieval operation binding the contract event 0x193de8d500b5cb7b720089b258a39e9c1d0b840019a73ae7c51c3f9101732b02.
//
// Solidity: event OperatorChanged(address indexed operator, bool status)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterOperatorChanged(opts *bind.FilterOpts, operator []common.Address) (*AbracadabraMIMSwapPoolOperatorChangedIterator, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "OperatorChanged", operatorRule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolOperatorChangedIterator{contract: _AbracadabraMIMSwapPool.contract, event: "OperatorChanged", logs: logs, sub: sub}, nil
}

// WatchOperatorChanged is a free log subscription operation binding the contract event 0x193de8d500b5cb7b720089b258a39e9c1d0b840019a73ae7c51c3f9101732b02.
//
// Solidity: event OperatorChanged(address indexed operator, bool status)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchOperatorChanged(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolOperatorChanged, operator []common.Address) (event.Subscription, error) {

	var operatorRule []interface{}
	for _, operatorItem := range operator {
		operatorRule = append(operatorRule, operatorItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "OperatorChanged", operatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolOperatorChanged)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "OperatorChanged", log); err != nil {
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

// ParseOperatorChanged is a log parse operation binding the contract event 0x193de8d500b5cb7b720089b258a39e9c1d0b840019a73ae7c51c3f9101732b02.
//
// Solidity: event OperatorChanged(address indexed operator, bool status)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseOperatorChanged(log types.Log) (*AbracadabraMIMSwapPoolOperatorChanged, error) {
	event := new(AbracadabraMIMSwapPoolOperatorChanged)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "OperatorChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolOwnershipTransferredIterator struct {
	Event *AbracadabraMIMSwapPoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolOwnershipTransferred)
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
		it.Event = new(AbracadabraMIMSwapPoolOwnershipTransferred)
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
func (it *AbracadabraMIMSwapPoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolOwnershipTransferred represents a OwnershipTransferred event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolOwnershipTransferred struct {
	User     common.Address
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, user []common.Address, newOwner []common.Address) (*AbracadabraMIMSwapPoolOwnershipTransferredIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "OwnershipTransferred", userRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolOwnershipTransferredIterator{contract: _AbracadabraMIMSwapPool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolOwnershipTransferred, user []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "OwnershipTransferred", userRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolOwnershipTransferred)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
// Solidity: event OwnershipTransferred(address indexed user, address indexed newOwner)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseOwnershipTransferred(log types.Log) (*AbracadabraMIMSwapPoolOwnershipTransferred, error) {
	event := new(AbracadabraMIMSwapPoolOwnershipTransferred)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolParametersChangedIterator is returned from FilterParametersChanged and is used to iterate over the raw logs and unpacked data for ParametersChanged events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolParametersChangedIterator struct {
	Event *AbracadabraMIMSwapPoolParametersChanged // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolParametersChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolParametersChanged)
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
		it.Event = new(AbracadabraMIMSwapPoolParametersChanged)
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
func (it *AbracadabraMIMSwapPoolParametersChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolParametersChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolParametersChanged represents a ParametersChanged event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolParametersChanged struct {
	NewLpFeeRate *big.Int
	NewI         *big.Int
	NewK         *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterParametersChanged is a free log retrieval operation binding the contract event 0x44a7a992c6a00f6c43b49bcaabbc5da3b4bff76360f286759d2cfe2108c96952.
//
// Solidity: event ParametersChanged(uint256 newLpFeeRate, uint256 newI, uint256 newK)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterParametersChanged(opts *bind.FilterOpts) (*AbracadabraMIMSwapPoolParametersChangedIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "ParametersChanged")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolParametersChangedIterator{contract: _AbracadabraMIMSwapPool.contract, event: "ParametersChanged", logs: logs, sub: sub}, nil
}

// WatchParametersChanged is a free log subscription operation binding the contract event 0x44a7a992c6a00f6c43b49bcaabbc5da3b4bff76360f286759d2cfe2108c96952.
//
// Solidity: event ParametersChanged(uint256 newLpFeeRate, uint256 newI, uint256 newK)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchParametersChanged(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolParametersChanged) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "ParametersChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolParametersChanged)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "ParametersChanged", log); err != nil {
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

// ParseParametersChanged is a log parse operation binding the contract event 0x44a7a992c6a00f6c43b49bcaabbc5da3b4bff76360f286759d2cfe2108c96952.
//
// Solidity: event ParametersChanged(uint256 newLpFeeRate, uint256 newI, uint256 newK)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseParametersChanged(log types.Log) (*AbracadabraMIMSwapPoolParametersChanged, error) {
	event := new(AbracadabraMIMSwapPoolParametersChanged)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "ParametersChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolPausedChangedIterator is returned from FilterPausedChanged and is used to iterate over the raw logs and unpacked data for PausedChanged events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolPausedChangedIterator struct {
	Event *AbracadabraMIMSwapPoolPausedChanged // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolPausedChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolPausedChanged)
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
		it.Event = new(AbracadabraMIMSwapPoolPausedChanged)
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
func (it *AbracadabraMIMSwapPoolPausedChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolPausedChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolPausedChanged represents a PausedChanged event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolPausedChanged struct {
	Paused bool
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterPausedChanged is a free log retrieval operation binding the contract event 0xd83d5281277e107f080e362699d46082adb74e7dc6a9bccbc87d8ae9533add44.
//
// Solidity: event PausedChanged(bool paused)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterPausedChanged(opts *bind.FilterOpts) (*AbracadabraMIMSwapPoolPausedChangedIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "PausedChanged")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolPausedChangedIterator{contract: _AbracadabraMIMSwapPool.contract, event: "PausedChanged", logs: logs, sub: sub}, nil
}

// WatchPausedChanged is a free log subscription operation binding the contract event 0xd83d5281277e107f080e362699d46082adb74e7dc6a9bccbc87d8ae9533add44.
//
// Solidity: event PausedChanged(bool paused)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchPausedChanged(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolPausedChanged) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "PausedChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolPausedChanged)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "PausedChanged", log); err != nil {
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

// ParsePausedChanged is a log parse operation binding the contract event 0xd83d5281277e107f080e362699d46082adb74e7dc6a9bccbc87d8ae9533add44.
//
// Solidity: event PausedChanged(bool paused)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParsePausedChanged(log types.Log) (*AbracadabraMIMSwapPoolPausedChanged, error) {
	event := new(AbracadabraMIMSwapPoolPausedChanged)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "PausedChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolRChangeIterator is returned from FilterRChange and is used to iterate over the raw logs and unpacked data for RChange events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolRChangeIterator struct {
	Event *AbracadabraMIMSwapPoolRChange // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolRChangeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolRChange)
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
		it.Event = new(AbracadabraMIMSwapPoolRChange)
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
func (it *AbracadabraMIMSwapPoolRChangeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolRChangeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolRChange represents a RChange event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolRChange struct {
	NewRState uint8
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterRChange is a free log retrieval operation binding the contract event 0xdf176ad18be4f9f32efaa32f06e9d1175476504739a745f1399a6d3fa4b75917.
//
// Solidity: event RChange(uint8 newRState)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterRChange(opts *bind.FilterOpts) (*AbracadabraMIMSwapPoolRChangeIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "RChange")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolRChangeIterator{contract: _AbracadabraMIMSwapPool.contract, event: "RChange", logs: logs, sub: sub}, nil
}

// WatchRChange is a free log subscription operation binding the contract event 0xdf176ad18be4f9f32efaa32f06e9d1175476504739a745f1399a6d3fa4b75917.
//
// Solidity: event RChange(uint8 newRState)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchRChange(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolRChange) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "RChange")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolRChange)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "RChange", log); err != nil {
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

// ParseRChange is a log parse operation binding the contract event 0xdf176ad18be4f9f32efaa32f06e9d1175476504739a745f1399a6d3fa4b75917.
//
// Solidity: event RChange(uint8 newRState)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseRChange(log types.Log) (*AbracadabraMIMSwapPoolRChange, error) {
	event := new(AbracadabraMIMSwapPoolRChange)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "RChange", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolSellSharesIterator is returned from FilterSellShares and is used to iterate over the raw logs and unpacked data for SellShares events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolSellSharesIterator struct {
	Event *AbracadabraMIMSwapPoolSellShares // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolSellSharesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolSellShares)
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
		it.Event = new(AbracadabraMIMSwapPoolSellShares)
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
func (it *AbracadabraMIMSwapPoolSellSharesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolSellSharesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolSellShares represents a SellShares event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolSellShares struct {
	Payer          common.Address
	To             common.Address
	DecreaseShares *big.Int
	TotalShares    *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSellShares is a free log retrieval operation binding the contract event 0x55caccde83781f39bfc1296eff45655b6496729443a7d48958b18b3b685600a5.
//
// Solidity: event SellShares(address payer, address to, uint256 decreaseShares, uint256 totalShares)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterSellShares(opts *bind.FilterOpts) (*AbracadabraMIMSwapPoolSellSharesIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "SellShares")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolSellSharesIterator{contract: _AbracadabraMIMSwapPool.contract, event: "SellShares", logs: logs, sub: sub}, nil
}

// WatchSellShares is a free log subscription operation binding the contract event 0x55caccde83781f39bfc1296eff45655b6496729443a7d48958b18b3b685600a5.
//
// Solidity: event SellShares(address payer, address to, uint256 decreaseShares, uint256 totalShares)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchSellShares(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolSellShares) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "SellShares")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolSellShares)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "SellShares", log); err != nil {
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

// ParseSellShares is a log parse operation binding the contract event 0x55caccde83781f39bfc1296eff45655b6496729443a7d48958b18b3b685600a5.
//
// Solidity: event SellShares(address payer, address to, uint256 decreaseShares, uint256 totalShares)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseSellShares(log types.Log) (*AbracadabraMIMSwapPoolSellShares, error) {
	event := new(AbracadabraMIMSwapPoolSellShares)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "SellShares", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolSwapIterator struct {
	Event *AbracadabraMIMSwapPoolSwap // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolSwap)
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
		it.Event = new(AbracadabraMIMSwapPoolSwap)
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
func (it *AbracadabraMIMSwapPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolSwap represents a Swap event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolSwap struct {
	FromToken  common.Address
	ToToken    common.Address
	FromAmount *big.Int
	ToAmount   *big.Int
	Trader     common.Address
	Receiver   common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0x73adcdbf2d8fee0c1221daefef436a92c3c640e97ff2941e744bf5eef1ab346f.
//
// Solidity: event Swap(address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address trader, address receiver)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterSwap(opts *bind.FilterOpts) (*AbracadabraMIMSwapPoolSwapIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "Swap")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolSwapIterator{contract: _AbracadabraMIMSwapPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0x73adcdbf2d8fee0c1221daefef436a92c3c640e97ff2941e744bf5eef1ab346f.
//
// Solidity: event Swap(address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address trader, address receiver)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolSwap) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "Swap")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolSwap)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0x73adcdbf2d8fee0c1221daefef436a92c3c640e97ff2941e744bf5eef1ab346f.
//
// Solidity: event Swap(address fromToken, address toToken, uint256 fromAmount, uint256 toAmount, address trader, address receiver)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseSwap(log types.Log) (*AbracadabraMIMSwapPoolSwap, error) {
	event := new(AbracadabraMIMSwapPoolSwap)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolTargetChangedIterator is returned from FilterTargetChanged and is used to iterate over the raw logs and unpacked data for TargetChanged events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolTargetChangedIterator struct {
	Event *AbracadabraMIMSwapPoolTargetChanged // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolTargetChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolTargetChanged)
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
		it.Event = new(AbracadabraMIMSwapPoolTargetChanged)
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
func (it *AbracadabraMIMSwapPoolTargetChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolTargetChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolTargetChanged represents a TargetChanged event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolTargetChanged struct {
	NewBaseTarget  *big.Int
	NewQuoteTarget *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterTargetChanged is a free log retrieval operation binding the contract event 0xd41e0f908d7947a11837919f514d2bbcf741f3cecb24b686cc1e37b5a417f0cf.
//
// Solidity: event TargetChanged(uint112 newBaseTarget, uint112 newQuoteTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterTargetChanged(opts *bind.FilterOpts) (*AbracadabraMIMSwapPoolTargetChangedIterator, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "TargetChanged")
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolTargetChangedIterator{contract: _AbracadabraMIMSwapPool.contract, event: "TargetChanged", logs: logs, sub: sub}, nil
}

// WatchTargetChanged is a free log subscription operation binding the contract event 0xd41e0f908d7947a11837919f514d2bbcf741f3cecb24b686cc1e37b5a417f0cf.
//
// Solidity: event TargetChanged(uint112 newBaseTarget, uint112 newQuoteTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchTargetChanged(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolTargetChanged) (event.Subscription, error) {

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "TargetChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolTargetChanged)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "TargetChanged", log); err != nil {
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

// ParseTargetChanged is a log parse operation binding the contract event 0xd41e0f908d7947a11837919f514d2bbcf741f3cecb24b686cc1e37b5a417f0cf.
//
// Solidity: event TargetChanged(uint112 newBaseTarget, uint112 newQuoteTarget)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseTargetChanged(log types.Log) (*AbracadabraMIMSwapPoolTargetChanged, error) {
	event := new(AbracadabraMIMSwapPoolTargetChanged)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "TargetChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolTokenRescueIterator is returned from FilterTokenRescue and is used to iterate over the raw logs and unpacked data for TokenRescue events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolTokenRescueIterator struct {
	Event *AbracadabraMIMSwapPoolTokenRescue // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolTokenRescueIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolTokenRescue)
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
		it.Event = new(AbracadabraMIMSwapPoolTokenRescue)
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
func (it *AbracadabraMIMSwapPoolTokenRescueIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolTokenRescueIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolTokenRescue represents a TokenRescue event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolTokenRescue struct {
	Token  common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTokenRescue is a free log retrieval operation binding the contract event 0xfb41bf2d731a9899a9f0358e96ddc7789c1295a4e37de1b12c9c86c90bafdd28.
//
// Solidity: event TokenRescue(address indexed token, address to, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterTokenRescue(opts *bind.FilterOpts, token []common.Address) (*AbracadabraMIMSwapPoolTokenRescueIterator, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "TokenRescue", tokenRule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolTokenRescueIterator{contract: _AbracadabraMIMSwapPool.contract, event: "TokenRescue", logs: logs, sub: sub}, nil
}

// WatchTokenRescue is a free log subscription operation binding the contract event 0xfb41bf2d731a9899a9f0358e96ddc7789c1295a4e37de1b12c9c86c90bafdd28.
//
// Solidity: event TokenRescue(address indexed token, address to, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchTokenRescue(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolTokenRescue, token []common.Address) (event.Subscription, error) {

	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "TokenRescue", tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolTokenRescue)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "TokenRescue", log); err != nil {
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

// ParseTokenRescue is a log parse operation binding the contract event 0xfb41bf2d731a9899a9f0358e96ddc7789c1295a4e37de1b12c9c86c90bafdd28.
//
// Solidity: event TokenRescue(address indexed token, address to, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseTokenRescue(log types.Log) (*AbracadabraMIMSwapPoolTokenRescue, error) {
	event := new(AbracadabraMIMSwapPoolTokenRescue)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "TokenRescue", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// AbracadabraMIMSwapPoolTransferIterator is returned from FilterTransfer and is used to iterate over the raw logs and unpacked data for Transfer events raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolTransferIterator struct {
	Event *AbracadabraMIMSwapPoolTransfer // Event containing the contract specifics and raw log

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
func (it *AbracadabraMIMSwapPoolTransferIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(AbracadabraMIMSwapPoolTransfer)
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
		it.Event = new(AbracadabraMIMSwapPoolTransfer)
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
func (it *AbracadabraMIMSwapPoolTransferIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *AbracadabraMIMSwapPoolTransferIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// AbracadabraMIMSwapPoolTransfer represents a Transfer event raised by the AbracadabraMIMSwapPool contract.
type AbracadabraMIMSwapPoolTransfer struct {
	From   common.Address
	To     common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterTransfer is a free log retrieval operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) FilterTransfer(opts *bind.FilterOpts, from []common.Address, to []common.Address) (*AbracadabraMIMSwapPoolTransferIterator, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.FilterLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return &AbracadabraMIMSwapPoolTransferIterator{contract: _AbracadabraMIMSwapPool.contract, event: "Transfer", logs: logs, sub: sub}, nil
}

// WatchTransfer is a free log subscription operation binding the contract event 0xddf252ad1be2c89b69c2b068fc378daa952ba7f163c4a11628f55a4df523b3ef.
//
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) WatchTransfer(opts *bind.WatchOpts, sink chan<- *AbracadabraMIMSwapPoolTransfer, from []common.Address, to []common.Address) (event.Subscription, error) {

	var fromRule []interface{}
	for _, fromItem := range from {
		fromRule = append(fromRule, fromItem)
	}
	var toRule []interface{}
	for _, toItem := range to {
		toRule = append(toRule, toItem)
	}

	logs, sub, err := _AbracadabraMIMSwapPool.contract.WatchLogs(opts, "Transfer", fromRule, toRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(AbracadabraMIMSwapPoolTransfer)
				if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "Transfer", log); err != nil {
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
// Solidity: event Transfer(address indexed from, address indexed to, uint256 amount)
func (_AbracadabraMIMSwapPool *AbracadabraMIMSwapPoolFilterer) ParseTransfer(log types.Log) (*AbracadabraMIMSwapPoolTransfer, error) {
	event := new(AbracadabraMIMSwapPoolTransfer)
	if err := _AbracadabraMIMSwapPool.contract.UnpackLog(event, "Transfer", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
