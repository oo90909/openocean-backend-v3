// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package pendle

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

// ApproxParams is an auto generated low-level Go binding around an user-defined struct.
type ApproxParams struct {
	GuessMin      *big.Int
	GuessMax      *big.Int
	GuessOffchain *big.Int
	MaxIteration  *big.Int
	Eps           *big.Int
}

// ExitPostExpReturnParams is an auto generated low-level Go binding around an user-defined struct.
type ExitPostExpReturnParams struct {
	NetPtFromRemove *big.Int
	NetSyFromRemove *big.Int
	NetPtRedeem     *big.Int
	NetSyFromRedeem *big.Int
	TotalSyOut      *big.Int
}

// ExitPreExpReturnParams is an auto generated low-level Go binding around an user-defined struct.
type ExitPreExpReturnParams struct {
	NetPtFromRemove *big.Int
	NetSyFromRemove *big.Int
	NetPyRedeem     *big.Int
	NetSyFromRedeem *big.Int
	NetPtSwap       *big.Int
	NetYtSwap       *big.Int
	NetSyFromSwap   *big.Int
	NetSyFee        *big.Int
	TotalSyOut      *big.Int
}

// FillOrderParams is an auto generated low-level Go binding around an user-defined struct.
type FillOrderParams struct {
	Order        Order
	Signature    []byte
	MakingAmount *big.Int
}

// LimitOrderData is an auto generated low-level Go binding around an user-defined struct.
type LimitOrderData struct {
	LimitRouter   common.Address
	EpsSkipMarket *big.Int
	NormalFills   []FillOrderParams
	FlashFills    []FillOrderParams
	OptData       []byte
}

// Order is an auto generated low-level Go binding around an user-defined struct.
type Order struct {
	Salt          *big.Int
	Expiry        *big.Int
	Nonce         *big.Int
	OrderType     uint8
	Token         common.Address
	YT            common.Address
	Maker         common.Address
	Receiver      common.Address
	MakingAmount  *big.Int
	LnImpliedRate *big.Int
	FailSafeRate  *big.Int
	Permit        []byte
}

// SwapData is an auto generated low-level Go binding around an user-defined struct.
type SwapData struct {
	SwapType    uint8
	ExtRouter   common.Address
	ExtCalldata []byte
	NeedScale   bool
}

// TokenInput is an auto generated low-level Go binding around an user-defined struct.
type TokenInput struct {
	TokenIn     common.Address
	NetTokenIn  *big.Int
	TokenMintSy common.Address
	PendleSwap  common.Address
	SwapData    SwapData
}

// TokenOutput is an auto generated low-level Go binding around an user-defined struct.
type TokenOutput struct {
	TokenOut      common.Address
	MinTokenOut   *big.Int
	TokenRedeemSy common.Address
	PendleSwap    common.Address
	SwapData      SwapData
}

// PendleMetaData contains all meta data concerning the Pendle contract.
var PendleMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"exchangeRate\",\"type\":\"int256\"}],\"name\":\"MarketExchangeRateBelowOne\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketExpired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketProportionMustNotEqualOne\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"proportion\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"maxProportion\",\"type\":\"int256\"}],\"name\":\"MarketProportionTooHigh\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"rateScalar\",\"type\":\"int256\"}],\"name\":\"MarketRateScalarBelowZero\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"int256\",\"name\":\"totalPt\",\"type\":\"int256\"},{\"internalType\":\"int256\",\"name\":\"totalAsset\",\"type\":\"int256\"}],\"name\":\"MarketZeroTotalPtOrTotalAsset\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyUsed\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPtUsed\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpOut\",\"type\":\"uint256\"}],\"name\":\"AddLiquidityDualSyAndPt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenUsed\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPtUsed\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"AddLiquidityDualTokenAndPt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPtIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpOut\",\"type\":\"uint256\"}],\"name\":\"AddLiquiditySinglePt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpOut\",\"type\":\"uint256\"}],\"name\":\"AddLiquiditySingleSy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyMintPy\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netYtOut\",\"type\":\"uint256\"}],\"name\":\"AddLiquiditySingleSyKeepYt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"AddLiquiditySingleToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netYtOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyMintPy\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"AddLiquiditySingleTokenKeepYt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpIn\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"netPtFromRemove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromRemove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPtRedeem\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromRedeem\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalSyOut\",\"type\":\"uint256\"}],\"indexed\":false,\"internalType\":\"structExitPostExpReturnParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"ExitPostExpToSy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalTokenOut\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"netPtFromRemove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromRemove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPtRedeem\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromRedeem\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalSyOut\",\"type\":\"uint256\"}],\"indexed\":false,\"internalType\":\"structExitPostExpReturnParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"ExitPostExpToToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpIn\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"netPtFromRemove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromRemove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPyRedeem\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromRedeem\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPtSwap\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netYtSwap\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromSwap\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalSyOut\",\"type\":\"uint256\"}],\"indexed\":false,\"internalType\":\"structExitPreExpReturnParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"ExitPreExpToSy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"totalTokenOut\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"netPtFromRemove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromRemove\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPyRedeem\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromRedeem\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netPtSwap\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netYtSwap\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFromSwap\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"totalSyOut\",\"type\":\"uint256\"}],\"indexed\":false,\"internalType\":\"structExitPreExpReturnParams\",\"name\":\"params\",\"type\":\"tuple\"}],\"name\":\"ExitPreExpToToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPyOut\",\"type\":\"uint256\"}],\"name\":\"MintPyFromSy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPyOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"MintPyFromToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"SY\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyOut\",\"type\":\"uint256\"}],\"name\":\"MintSyFromToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"previousOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPyIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyOut\",\"type\":\"uint256\"}],\"name\":\"RedeemPyToSy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPyIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"RedeemPyToToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"SY\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyIn\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenOut\",\"type\":\"uint256\"}],\"name\":\"RedeemSyToToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpToRemove\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPtOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyOut\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquidityDualSyAndPt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpToRemove\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPtOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquidityDualTokenAndPt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpToRemove\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netPtOut\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquiditySinglePt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpToRemove\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyOut\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquiditySingleSy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netLpToRemove\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netTokenOut\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"RemoveLiquiditySingleToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes4\",\"name\":\"selector\",\"type\":\"bytes4\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"facet\",\"type\":\"address\"}],\"name\":\"SelectorToFacetSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netPtToAccount\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netSyToAccount\",\"type\":\"int256\"}],\"name\":\"SwapPtAndSy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netPtToAccount\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netTokenToAccount\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"SwapPtAndToken\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netPtToAccount\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netYtToAccount\",\"type\":\"int256\"}],\"name\":\"SwapPtAndYt\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netYtToAccount\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netSyToAccount\",\"type\":\"int256\"}],\"name\":\"SwapYtAndSy\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netYtToAccount\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"int256\",\"name\":\"netTokenToAccount\",\"type\":\"int256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"name\":\"SwapYtAndToken\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactPtIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minSyOut\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"limitRouter\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"epsSkipMarket\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"normalFills\",\"type\":\"tuple[]\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"flashFills\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes\",\"name\":\"optData\",\"type\":\"bytes\"}],\"internalType\":\"structLimitOrderData\",\"name\":\"limit\",\"type\":\"tuple\"}],\"name\":\"swapExactPtForSy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netSyOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactPtIn\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minTokenOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenRedeemSy\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pendleSwap\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"enumSwapType\",\"name\":\"swapType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"extRouter\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"extCalldata\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"needScale\",\"type\":\"bool\"}],\"internalType\":\"structSwapData\",\"name\":\"swapData\",\"type\":\"tuple\"}],\"internalType\":\"structTokenOutput\",\"name\":\"output\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"limitRouter\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"epsSkipMarket\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"normalFills\",\"type\":\"tuple[]\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"flashFills\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes\",\"name\":\"optData\",\"type\":\"bytes\"}],\"internalType\":\"structLimitOrderData\",\"name\":\"limit\",\"type\":\"tuple\"}],\"name\":\"swapExactPtForToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netTokenOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactSyIn\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"minPtOut\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"guessMin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"guessMax\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"guessOffchain\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxIteration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"eps\",\"type\":\"uint256\"}],\"internalType\":\"structApproxParams\",\"name\":\"guessPtOut\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"limitRouter\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"epsSkipMarket\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"normalFills\",\"type\":\"tuple[]\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"flashFills\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes\",\"name\":\"optData\",\"type\":\"bytes\"}],\"internalType\":\"structLimitOrderData\",\"name\":\"limit\",\"type\":\"tuple\"}],\"name\":\"swapExactSyForPt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netPtOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minPtOut\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"guessMin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"guessMax\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"guessOffchain\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxIteration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"eps\",\"type\":\"uint256\"}],\"internalType\":\"structApproxParams\",\"name\":\"guessPtOut\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"netTokenIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenMintSy\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pendleSwap\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"enumSwapType\",\"name\":\"swapType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"extRouter\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"extCalldata\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"needScale\",\"type\":\"bool\"}],\"internalType\":\"structSwapData\",\"name\":\"swapData\",\"type\":\"tuple\"}],\"internalType\":\"structTokenInput\",\"name\":\"input\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"limitRouter\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"epsSkipMarket\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"normalFills\",\"type\":\"tuple[]\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"flashFills\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes\",\"name\":\"optData\",\"type\":\"bytes\"}],\"internalType\":\"structLimitOrderData\",\"name\":\"limit\",\"type\":\"tuple\"}],\"name\":\"swapExactTokenForPt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netPtOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"exactYtIn\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minTokenOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenRedeemSy\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pendleSwap\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"enumSwapType\",\"name\":\"swapType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"extRouter\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"extCalldata\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"needScale\",\"type\":\"bool\"}],\"internalType\":\"structSwapData\",\"name\":\"swapData\",\"type\":\"tuple\"}],\"internalType\":\"structTokenOutput\",\"name\":\"output\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"limitRouter\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"epsSkipMarket\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"normalFills\",\"type\":\"tuple[]\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"flashFills\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes\",\"name\":\"optData\",\"type\":\"bytes\"}],\"internalType\":\"structLimitOrderData\",\"name\":\"limit\",\"type\":\"tuple\"}],\"name\":\"swapExactYtForToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netTokenOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"market\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minYtOut\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"guessMin\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"guessMax\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"guessOffchain\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"maxIteration\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"eps\",\"type\":\"uint256\"}],\"internalType\":\"structApproxParams\",\"name\":\"guessYtOut\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenIn\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"netTokenIn\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenMintSy\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pendleSwap\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"enumSwapType\",\"name\":\"swapType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"extRouter\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"extCalldata\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"needScale\",\"type\":\"bool\"}],\"internalType\":\"structSwapData\",\"name\":\"swapData\",\"type\":\"tuple\"}],\"internalType\":\"structTokenInput\",\"name\":\"input\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"limitRouter\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"epsSkipMarket\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"normalFills\",\"type\":\"tuple[]\"},{\"components\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"salt\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"expiry\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"nonce\",\"type\":\"uint256\"},{\"internalType\":\"enumIPLimitOrderType.OrderType\",\"name\":\"orderType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"token\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"maker\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lnImpliedRate\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"failSafeRate\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"permit\",\"type\":\"bytes\"}],\"internalType\":\"structOrder\",\"name\":\"order\",\"type\":\"tuple\"},{\"internalType\":\"bytes\",\"name\":\"signature\",\"type\":\"bytes\"},{\"internalType\":\"uint256\",\"name\":\"makingAmount\",\"type\":\"uint256\"}],\"internalType\":\"structFillOrderParams[]\",\"name\":\"flashFills\",\"type\":\"tuple[]\"},{\"internalType\":\"bytes\",\"name\":\"optData\",\"type\":\"bytes\"}],\"internalType\":\"structLimitOrderData\",\"name\":\"limit\",\"type\":\"tuple\"}],\"name\":\"swapExactTokenForYt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netYtOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyFee\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"YT\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"netPyIn\",\"type\":\"uint256\"},{\"components\":[{\"internalType\":\"address\",\"name\":\"tokenOut\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"minTokenOut\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"tokenRedeemSy\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"pendleSwap\",\"type\":\"address\"},{\"components\":[{\"internalType\":\"enumSwapType\",\"name\":\"swapType\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"extRouter\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"extCalldata\",\"type\":\"bytes\"},{\"internalType\":\"bool\",\"name\":\"needScale\",\"type\":\"bool\"}],\"internalType\":\"structSwapData\",\"name\":\"swapData\",\"type\":\"tuple\"}],\"internalType\":\"structTokenOutput\",\"name\":\"output\",\"type\":\"tuple\"}],\"name\":\"redeemPyToToken\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"netTokenOut\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"netSyInterm\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// PendleABI is the input ABI used to generate the binding from.
// Deprecated: Use PendleMetaData.ABI instead.
var PendleABI = PendleMetaData.ABI

// Pendle is an auto generated Go binding around an Ethereum contract.
type Pendle struct {
	PendleCaller     // Read-only binding to the contract
	PendleTransactor // Write-only binding to the contract
	PendleFilterer   // Log filterer for contract events
}

// PendleCaller is an auto generated read-only Go binding around an Ethereum contract.
type PendleCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PendleTransactor is an auto generated write-only Go binding around an Ethereum contract.
type PendleTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PendleFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type PendleFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// PendleSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type PendleSession struct {
	Contract     *Pendle           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PendleCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type PendleCallerSession struct {
	Contract *PendleCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// PendleTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type PendleTransactorSession struct {
	Contract     *PendleTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// PendleRaw is an auto generated low-level Go binding around an Ethereum contract.
type PendleRaw struct {
	Contract *Pendle // Generic contract binding to access the raw methods on
}

// PendleCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type PendleCallerRaw struct {
	Contract *PendleCaller // Generic read-only contract binding to access the raw methods on
}

// PendleTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type PendleTransactorRaw struct {
	Contract *PendleTransactor // Generic write-only contract binding to access the raw methods on
}

// NewPendle creates a new instance of Pendle, bound to a specific deployed contract.
func NewPendle(address common.Address, backend bind.ContractBackend) (*Pendle, error) {
	contract, err := bindPendle(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Pendle{PendleCaller: PendleCaller{contract: contract}, PendleTransactor: PendleTransactor{contract: contract}, PendleFilterer: PendleFilterer{contract: contract}}, nil
}

// NewPendleCaller creates a new read-only instance of Pendle, bound to a specific deployed contract.
func NewPendleCaller(address common.Address, caller bind.ContractCaller) (*PendleCaller, error) {
	contract, err := bindPendle(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &PendleCaller{contract: contract}, nil
}

// NewPendleTransactor creates a new write-only instance of Pendle, bound to a specific deployed contract.
func NewPendleTransactor(address common.Address, transactor bind.ContractTransactor) (*PendleTransactor, error) {
	contract, err := bindPendle(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &PendleTransactor{contract: contract}, nil
}

// NewPendleFilterer creates a new log filterer instance of Pendle, bound to a specific deployed contract.
func NewPendleFilterer(address common.Address, filterer bind.ContractFilterer) (*PendleFilterer, error) {
	contract, err := bindPendle(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &PendleFilterer{contract: contract}, nil
}

// bindPendle binds a generic wrapper to an already deployed contract.
func bindPendle(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := PendleMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Pendle *PendleRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Pendle.Contract.PendleCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Pendle *PendleRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pendle.Contract.PendleTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Pendle *PendleRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Pendle.Contract.PendleTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Pendle *PendleCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Pendle.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Pendle *PendleTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Pendle.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Pendle *PendleTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Pendle.Contract.contract.Transact(opts, method, params...)
}

// RedeemPyToToken is a paid mutator transaction binding the contract method 0x47f1de22.
//
// Solidity: function redeemPyToToken(address receiver, address YT, uint256 netPyIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output) returns(uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleTransactor) RedeemPyToToken(opts *bind.TransactOpts, receiver common.Address, YT common.Address, netPyIn *big.Int, output TokenOutput) (*types.Transaction, error) {
	return _Pendle.contract.Transact(opts, "redeemPyToToken", receiver, YT, netPyIn, output)
}

// RedeemPyToToken is a paid mutator transaction binding the contract method 0x47f1de22.
//
// Solidity: function redeemPyToToken(address receiver, address YT, uint256 netPyIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output) returns(uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleSession) RedeemPyToToken(receiver common.Address, YT common.Address, netPyIn *big.Int, output TokenOutput) (*types.Transaction, error) {
	return _Pendle.Contract.RedeemPyToToken(&_Pendle.TransactOpts, receiver, YT, netPyIn, output)
}

// RedeemPyToToken is a paid mutator transaction binding the contract method 0x47f1de22.
//
// Solidity: function redeemPyToToken(address receiver, address YT, uint256 netPyIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output) returns(uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleTransactorSession) RedeemPyToToken(receiver common.Address, YT common.Address, netPyIn *big.Int, output TokenOutput) (*types.Transaction, error) {
	return _Pendle.Contract.RedeemPyToToken(&_Pendle.TransactOpts, receiver, YT, netPyIn, output)
}

// SwapExactPtForSy is a paid mutator transaction binding the contract method 0x3346d3a3.
//
// Solidity: function swapExactPtForSy(address receiver, address market, uint256 exactPtIn, uint256 minSyOut, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netSyOut, uint256 netSyFee)
func (_Pendle *PendleTransactor) SwapExactPtForSy(opts *bind.TransactOpts, receiver common.Address, market common.Address, exactPtIn *big.Int, minSyOut *big.Int, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.contract.Transact(opts, "swapExactPtForSy", receiver, market, exactPtIn, minSyOut, limit)
}

// SwapExactPtForSy is a paid mutator transaction binding the contract method 0x3346d3a3.
//
// Solidity: function swapExactPtForSy(address receiver, address market, uint256 exactPtIn, uint256 minSyOut, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netSyOut, uint256 netSyFee)
func (_Pendle *PendleSession) SwapExactPtForSy(receiver common.Address, market common.Address, exactPtIn *big.Int, minSyOut *big.Int, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactPtForSy(&_Pendle.TransactOpts, receiver, market, exactPtIn, minSyOut, limit)
}

// SwapExactPtForSy is a paid mutator transaction binding the contract method 0x3346d3a3.
//
// Solidity: function swapExactPtForSy(address receiver, address market, uint256 exactPtIn, uint256 minSyOut, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netSyOut, uint256 netSyFee)
func (_Pendle *PendleTransactorSession) SwapExactPtForSy(receiver common.Address, market common.Address, exactPtIn *big.Int, minSyOut *big.Int, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactPtForSy(&_Pendle.TransactOpts, receiver, market, exactPtIn, minSyOut, limit)
}

// SwapExactPtForToken is a paid mutator transaction binding the contract method 0x594a88cc.
//
// Solidity: function swapExactPtForToken(address receiver, address market, uint256 exactPtIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netTokenOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleTransactor) SwapExactPtForToken(opts *bind.TransactOpts, receiver common.Address, market common.Address, exactPtIn *big.Int, output TokenOutput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.contract.Transact(opts, "swapExactPtForToken", receiver, market, exactPtIn, output, limit)
}

// SwapExactPtForToken is a paid mutator transaction binding the contract method 0x594a88cc.
//
// Solidity: function swapExactPtForToken(address receiver, address market, uint256 exactPtIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netTokenOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleSession) SwapExactPtForToken(receiver common.Address, market common.Address, exactPtIn *big.Int, output TokenOutput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactPtForToken(&_Pendle.TransactOpts, receiver, market, exactPtIn, output, limit)
}

// SwapExactPtForToken is a paid mutator transaction binding the contract method 0x594a88cc.
//
// Solidity: function swapExactPtForToken(address receiver, address market, uint256 exactPtIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netTokenOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleTransactorSession) SwapExactPtForToken(receiver common.Address, market common.Address, exactPtIn *big.Int, output TokenOutput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactPtForToken(&_Pendle.TransactOpts, receiver, market, exactPtIn, output, limit)
}

// SwapExactSyForPt is a paid mutator transaction binding the contract method 0x2a50917c.
//
// Solidity: function swapExactSyForPt(address receiver, address market, uint256 exactSyIn, uint256 minPtOut, (uint256,uint256,uint256,uint256,uint256) guessPtOut, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netPtOut, uint256 netSyFee)
func (_Pendle *PendleTransactor) SwapExactSyForPt(opts *bind.TransactOpts, receiver common.Address, market common.Address, exactSyIn *big.Int, minPtOut *big.Int, guessPtOut ApproxParams, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.contract.Transact(opts, "swapExactSyForPt", receiver, market, exactSyIn, minPtOut, guessPtOut, limit)
}

// SwapExactSyForPt is a paid mutator transaction binding the contract method 0x2a50917c.
//
// Solidity: function swapExactSyForPt(address receiver, address market, uint256 exactSyIn, uint256 minPtOut, (uint256,uint256,uint256,uint256,uint256) guessPtOut, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netPtOut, uint256 netSyFee)
func (_Pendle *PendleSession) SwapExactSyForPt(receiver common.Address, market common.Address, exactSyIn *big.Int, minPtOut *big.Int, guessPtOut ApproxParams, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactSyForPt(&_Pendle.TransactOpts, receiver, market, exactSyIn, minPtOut, guessPtOut, limit)
}

// SwapExactSyForPt is a paid mutator transaction binding the contract method 0x2a50917c.
//
// Solidity: function swapExactSyForPt(address receiver, address market, uint256 exactSyIn, uint256 minPtOut, (uint256,uint256,uint256,uint256,uint256) guessPtOut, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netPtOut, uint256 netSyFee)
func (_Pendle *PendleTransactorSession) SwapExactSyForPt(receiver common.Address, market common.Address, exactSyIn *big.Int, minPtOut *big.Int, guessPtOut ApproxParams, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactSyForPt(&_Pendle.TransactOpts, receiver, market, exactSyIn, minPtOut, guessPtOut, limit)
}

// SwapExactTokenForPt is a paid mutator transaction binding the contract method 0xc81f847a.
//
// Solidity: function swapExactTokenForPt(address receiver, address market, uint256 minPtOut, (uint256,uint256,uint256,uint256,uint256) guessPtOut, (address,uint256,address,address,(uint8,address,bytes,bool)) input, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) payable returns(uint256 netPtOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleTransactor) SwapExactTokenForPt(opts *bind.TransactOpts, receiver common.Address, market common.Address, minPtOut *big.Int, guessPtOut ApproxParams, input TokenInput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.contract.Transact(opts, "swapExactTokenForPt", receiver, market, minPtOut, guessPtOut, input, limit)
}

// SwapExactTokenForPt is a paid mutator transaction binding the contract method 0xc81f847a.
//
// Solidity: function swapExactTokenForPt(address receiver, address market, uint256 minPtOut, (uint256,uint256,uint256,uint256,uint256) guessPtOut, (address,uint256,address,address,(uint8,address,bytes,bool)) input, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) payable returns(uint256 netPtOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleSession) SwapExactTokenForPt(receiver common.Address, market common.Address, minPtOut *big.Int, guessPtOut ApproxParams, input TokenInput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactTokenForPt(&_Pendle.TransactOpts, receiver, market, minPtOut, guessPtOut, input, limit)
}

// SwapExactTokenForPt is a paid mutator transaction binding the contract method 0xc81f847a.
//
// Solidity: function swapExactTokenForPt(address receiver, address market, uint256 minPtOut, (uint256,uint256,uint256,uint256,uint256) guessPtOut, (address,uint256,address,address,(uint8,address,bytes,bool)) input, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) payable returns(uint256 netPtOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleTransactorSession) SwapExactTokenForPt(receiver common.Address, market common.Address, minPtOut *big.Int, guessPtOut ApproxParams, input TokenInput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactTokenForPt(&_Pendle.TransactOpts, receiver, market, minPtOut, guessPtOut, input, limit)
}

// SwapExactTokenForYt is a paid mutator transaction binding the contract method 0xed48907e.
//
// Solidity: function swapExactTokenForYt(address receiver, address market, uint256 minYtOut, (uint256,uint256,uint256,uint256,uint256) guessYtOut, (address,uint256,address,address,(uint8,address,bytes,bool)) input, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) payable returns(uint256 netYtOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleTransactor) SwapExactTokenForYt(opts *bind.TransactOpts, receiver common.Address, market common.Address, minYtOut *big.Int, guessYtOut ApproxParams, input TokenInput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.contract.Transact(opts, "swapExactTokenForYt", receiver, market, minYtOut, guessYtOut, input, limit)
}

// SwapExactTokenForYt is a paid mutator transaction binding the contract method 0xed48907e.
//
// Solidity: function swapExactTokenForYt(address receiver, address market, uint256 minYtOut, (uint256,uint256,uint256,uint256,uint256) guessYtOut, (address,uint256,address,address,(uint8,address,bytes,bool)) input, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) payable returns(uint256 netYtOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleSession) SwapExactTokenForYt(receiver common.Address, market common.Address, minYtOut *big.Int, guessYtOut ApproxParams, input TokenInput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactTokenForYt(&_Pendle.TransactOpts, receiver, market, minYtOut, guessYtOut, input, limit)
}

// SwapExactTokenForYt is a paid mutator transaction binding the contract method 0xed48907e.
//
// Solidity: function swapExactTokenForYt(address receiver, address market, uint256 minYtOut, (uint256,uint256,uint256,uint256,uint256) guessYtOut, (address,uint256,address,address,(uint8,address,bytes,bool)) input, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) payable returns(uint256 netYtOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleTransactorSession) SwapExactTokenForYt(receiver common.Address, market common.Address, minYtOut *big.Int, guessYtOut ApproxParams, input TokenInput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactTokenForYt(&_Pendle.TransactOpts, receiver, market, minYtOut, guessYtOut, input, limit)
}

// SwapExactYtForToken is a paid mutator transaction binding the contract method 0x05eb5327.
//
// Solidity: function swapExactYtForToken(address receiver, address market, uint256 exactYtIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netTokenOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleTransactor) SwapExactYtForToken(opts *bind.TransactOpts, receiver common.Address, market common.Address, exactYtIn *big.Int, output TokenOutput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.contract.Transact(opts, "swapExactYtForToken", receiver, market, exactYtIn, output, limit)
}

// SwapExactYtForToken is a paid mutator transaction binding the contract method 0x05eb5327.
//
// Solidity: function swapExactYtForToken(address receiver, address market, uint256 exactYtIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netTokenOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleSession) SwapExactYtForToken(receiver common.Address, market common.Address, exactYtIn *big.Int, output TokenOutput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactYtForToken(&_Pendle.TransactOpts, receiver, market, exactYtIn, output, limit)
}

// SwapExactYtForToken is a paid mutator transaction binding the contract method 0x05eb5327.
//
// Solidity: function swapExactYtForToken(address receiver, address market, uint256 exactYtIn, (address,uint256,address,address,(uint8,address,bytes,bool)) output, (address,uint256,((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],((uint256,uint256,uint256,uint8,address,address,address,address,uint256,uint256,uint256,bytes),bytes,uint256)[],bytes) limit) returns(uint256 netTokenOut, uint256 netSyFee, uint256 netSyInterm)
func (_Pendle *PendleTransactorSession) SwapExactYtForToken(receiver common.Address, market common.Address, exactYtIn *big.Int, output TokenOutput, limit LimitOrderData) (*types.Transaction, error) {
	return _Pendle.Contract.SwapExactYtForToken(&_Pendle.TransactOpts, receiver, market, exactYtIn, output, limit)
}

// PendleAddLiquidityDualSyAndPtIterator is returned from FilterAddLiquidityDualSyAndPt and is used to iterate over the raw logs and unpacked data for AddLiquidityDualSyAndPt events raised by the Pendle contract.
type PendleAddLiquidityDualSyAndPtIterator struct {
	Event *PendleAddLiquidityDualSyAndPt // Event containing the contract specifics and raw log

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
func (it *PendleAddLiquidityDualSyAndPtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleAddLiquidityDualSyAndPt)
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
		it.Event = new(PendleAddLiquidityDualSyAndPt)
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
func (it *PendleAddLiquidityDualSyAndPtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleAddLiquidityDualSyAndPtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleAddLiquidityDualSyAndPt represents a AddLiquidityDualSyAndPt event raised by the Pendle contract.
type PendleAddLiquidityDualSyAndPt struct {
	Caller    common.Address
	Market    common.Address
	Receiver  common.Address
	NetSyUsed *big.Int
	NetPtUsed *big.Int
	NetLpOut  *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterAddLiquidityDualSyAndPt is a free log retrieval operation binding the contract event 0x9334566f6358cd68e33d423fb1c9119c6837e3a2a7a8affaaa5020ed06aec069.
//
// Solidity: event AddLiquidityDualSyAndPt(address indexed caller, address indexed market, address indexed receiver, uint256 netSyUsed, uint256 netPtUsed, uint256 netLpOut)
func (_Pendle *PendleFilterer) FilterAddLiquidityDualSyAndPt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleAddLiquidityDualSyAndPtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "AddLiquidityDualSyAndPt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleAddLiquidityDualSyAndPtIterator{contract: _Pendle.contract, event: "AddLiquidityDualSyAndPt", logs: logs, sub: sub}, nil
}

// WatchAddLiquidityDualSyAndPt is a free log subscription operation binding the contract event 0x9334566f6358cd68e33d423fb1c9119c6837e3a2a7a8affaaa5020ed06aec069.
//
// Solidity: event AddLiquidityDualSyAndPt(address indexed caller, address indexed market, address indexed receiver, uint256 netSyUsed, uint256 netPtUsed, uint256 netLpOut)
func (_Pendle *PendleFilterer) WatchAddLiquidityDualSyAndPt(opts *bind.WatchOpts, sink chan<- *PendleAddLiquidityDualSyAndPt, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "AddLiquidityDualSyAndPt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleAddLiquidityDualSyAndPt)
				if err := _Pendle.contract.UnpackLog(event, "AddLiquidityDualSyAndPt", log); err != nil {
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

// ParseAddLiquidityDualSyAndPt is a log parse operation binding the contract event 0x9334566f6358cd68e33d423fb1c9119c6837e3a2a7a8affaaa5020ed06aec069.
//
// Solidity: event AddLiquidityDualSyAndPt(address indexed caller, address indexed market, address indexed receiver, uint256 netSyUsed, uint256 netPtUsed, uint256 netLpOut)
func (_Pendle *PendleFilterer) ParseAddLiquidityDualSyAndPt(log types.Log) (*PendleAddLiquidityDualSyAndPt, error) {
	event := new(PendleAddLiquidityDualSyAndPt)
	if err := _Pendle.contract.UnpackLog(event, "AddLiquidityDualSyAndPt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleAddLiquidityDualTokenAndPtIterator is returned from FilterAddLiquidityDualTokenAndPt and is used to iterate over the raw logs and unpacked data for AddLiquidityDualTokenAndPt events raised by the Pendle contract.
type PendleAddLiquidityDualTokenAndPtIterator struct {
	Event *PendleAddLiquidityDualTokenAndPt // Event containing the contract specifics and raw log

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
func (it *PendleAddLiquidityDualTokenAndPtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleAddLiquidityDualTokenAndPt)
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
		it.Event = new(PendleAddLiquidityDualTokenAndPt)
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
func (it *PendleAddLiquidityDualTokenAndPtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleAddLiquidityDualTokenAndPtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleAddLiquidityDualTokenAndPt represents a AddLiquidityDualTokenAndPt event raised by the Pendle contract.
type PendleAddLiquidityDualTokenAndPt struct {
	Caller       common.Address
	Market       common.Address
	TokenIn      common.Address
	Receiver     common.Address
	NetTokenUsed *big.Int
	NetPtUsed    *big.Int
	NetLpOut     *big.Int
	NetSyInterm  *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterAddLiquidityDualTokenAndPt is a free log retrieval operation binding the contract event 0x8969c3e485cb9f3b23622228064bc63e7350f6cf343dd86ab86169041a91eaae.
//
// Solidity: event AddLiquidityDualTokenAndPt(address indexed caller, address indexed market, address indexed tokenIn, address receiver, uint256 netTokenUsed, uint256 netPtUsed, uint256 netLpOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterAddLiquidityDualTokenAndPt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, tokenIn []common.Address) (*PendleAddLiquidityDualTokenAndPtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "AddLiquidityDualTokenAndPt", callerRule, marketRule, tokenInRule)
	if err != nil {
		return nil, err
	}
	return &PendleAddLiquidityDualTokenAndPtIterator{contract: _Pendle.contract, event: "AddLiquidityDualTokenAndPt", logs: logs, sub: sub}, nil
}

// WatchAddLiquidityDualTokenAndPt is a free log subscription operation binding the contract event 0x8969c3e485cb9f3b23622228064bc63e7350f6cf343dd86ab86169041a91eaae.
//
// Solidity: event AddLiquidityDualTokenAndPt(address indexed caller, address indexed market, address indexed tokenIn, address receiver, uint256 netTokenUsed, uint256 netPtUsed, uint256 netLpOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchAddLiquidityDualTokenAndPt(opts *bind.WatchOpts, sink chan<- *PendleAddLiquidityDualTokenAndPt, caller []common.Address, market []common.Address, tokenIn []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "AddLiquidityDualTokenAndPt", callerRule, marketRule, tokenInRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleAddLiquidityDualTokenAndPt)
				if err := _Pendle.contract.UnpackLog(event, "AddLiquidityDualTokenAndPt", log); err != nil {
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

// ParseAddLiquidityDualTokenAndPt is a log parse operation binding the contract event 0x8969c3e485cb9f3b23622228064bc63e7350f6cf343dd86ab86169041a91eaae.
//
// Solidity: event AddLiquidityDualTokenAndPt(address indexed caller, address indexed market, address indexed tokenIn, address receiver, uint256 netTokenUsed, uint256 netPtUsed, uint256 netLpOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseAddLiquidityDualTokenAndPt(log types.Log) (*PendleAddLiquidityDualTokenAndPt, error) {
	event := new(PendleAddLiquidityDualTokenAndPt)
	if err := _Pendle.contract.UnpackLog(event, "AddLiquidityDualTokenAndPt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleAddLiquiditySinglePtIterator is returned from FilterAddLiquiditySinglePt and is used to iterate over the raw logs and unpacked data for AddLiquiditySinglePt events raised by the Pendle contract.
type PendleAddLiquiditySinglePtIterator struct {
	Event *PendleAddLiquiditySinglePt // Event containing the contract specifics and raw log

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
func (it *PendleAddLiquiditySinglePtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleAddLiquiditySinglePt)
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
		it.Event = new(PendleAddLiquiditySinglePt)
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
func (it *PendleAddLiquiditySinglePtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleAddLiquiditySinglePtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleAddLiquiditySinglePt represents a AddLiquiditySinglePt event raised by the Pendle contract.
type PendleAddLiquiditySinglePt struct {
	Caller   common.Address
	Market   common.Address
	Receiver common.Address
	NetPtIn  *big.Int
	NetLpOut *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterAddLiquiditySinglePt is a free log retrieval operation binding the contract event 0xc87b85efc5055ef177e0092af0d4e624fff4b1d57db748857f65e4b7e4a28a36.
//
// Solidity: event AddLiquiditySinglePt(address indexed caller, address indexed market, address indexed receiver, uint256 netPtIn, uint256 netLpOut)
func (_Pendle *PendleFilterer) FilterAddLiquiditySinglePt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleAddLiquiditySinglePtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "AddLiquiditySinglePt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleAddLiquiditySinglePtIterator{contract: _Pendle.contract, event: "AddLiquiditySinglePt", logs: logs, sub: sub}, nil
}

// WatchAddLiquiditySinglePt is a free log subscription operation binding the contract event 0xc87b85efc5055ef177e0092af0d4e624fff4b1d57db748857f65e4b7e4a28a36.
//
// Solidity: event AddLiquiditySinglePt(address indexed caller, address indexed market, address indexed receiver, uint256 netPtIn, uint256 netLpOut)
func (_Pendle *PendleFilterer) WatchAddLiquiditySinglePt(opts *bind.WatchOpts, sink chan<- *PendleAddLiquiditySinglePt, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "AddLiquiditySinglePt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleAddLiquiditySinglePt)
				if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySinglePt", log); err != nil {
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

// ParseAddLiquiditySinglePt is a log parse operation binding the contract event 0xc87b85efc5055ef177e0092af0d4e624fff4b1d57db748857f65e4b7e4a28a36.
//
// Solidity: event AddLiquiditySinglePt(address indexed caller, address indexed market, address indexed receiver, uint256 netPtIn, uint256 netLpOut)
func (_Pendle *PendleFilterer) ParseAddLiquiditySinglePt(log types.Log) (*PendleAddLiquiditySinglePt, error) {
	event := new(PendleAddLiquiditySinglePt)
	if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySinglePt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleAddLiquiditySingleSyIterator is returned from FilterAddLiquiditySingleSy and is used to iterate over the raw logs and unpacked data for AddLiquiditySingleSy events raised by the Pendle contract.
type PendleAddLiquiditySingleSyIterator struct {
	Event *PendleAddLiquiditySingleSy // Event containing the contract specifics and raw log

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
func (it *PendleAddLiquiditySingleSyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleAddLiquiditySingleSy)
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
		it.Event = new(PendleAddLiquiditySingleSy)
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
func (it *PendleAddLiquiditySingleSyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleAddLiquiditySingleSyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleAddLiquiditySingleSy represents a AddLiquiditySingleSy event raised by the Pendle contract.
type PendleAddLiquiditySingleSy struct {
	Caller   common.Address
	Market   common.Address
	Receiver common.Address
	NetSyIn  *big.Int
	NetLpOut *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterAddLiquiditySingleSy is a free log retrieval operation binding the contract event 0xb51950711c9b21dc7888d41f68a19540231ffb5f0d19d8f75cbccaf90ffa7fa5.
//
// Solidity: event AddLiquiditySingleSy(address indexed caller, address indexed market, address indexed receiver, uint256 netSyIn, uint256 netLpOut)
func (_Pendle *PendleFilterer) FilterAddLiquiditySingleSy(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleAddLiquiditySingleSyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "AddLiquiditySingleSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleAddLiquiditySingleSyIterator{contract: _Pendle.contract, event: "AddLiquiditySingleSy", logs: logs, sub: sub}, nil
}

// WatchAddLiquiditySingleSy is a free log subscription operation binding the contract event 0xb51950711c9b21dc7888d41f68a19540231ffb5f0d19d8f75cbccaf90ffa7fa5.
//
// Solidity: event AddLiquiditySingleSy(address indexed caller, address indexed market, address indexed receiver, uint256 netSyIn, uint256 netLpOut)
func (_Pendle *PendleFilterer) WatchAddLiquiditySingleSy(opts *bind.WatchOpts, sink chan<- *PendleAddLiquiditySingleSy, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "AddLiquiditySingleSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleAddLiquiditySingleSy)
				if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySingleSy", log); err != nil {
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

// ParseAddLiquiditySingleSy is a log parse operation binding the contract event 0xb51950711c9b21dc7888d41f68a19540231ffb5f0d19d8f75cbccaf90ffa7fa5.
//
// Solidity: event AddLiquiditySingleSy(address indexed caller, address indexed market, address indexed receiver, uint256 netSyIn, uint256 netLpOut)
func (_Pendle *PendleFilterer) ParseAddLiquiditySingleSy(log types.Log) (*PendleAddLiquiditySingleSy, error) {
	event := new(PendleAddLiquiditySingleSy)
	if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySingleSy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleAddLiquiditySingleSyKeepYtIterator is returned from FilterAddLiquiditySingleSyKeepYt and is used to iterate over the raw logs and unpacked data for AddLiquiditySingleSyKeepYt events raised by the Pendle contract.
type PendleAddLiquiditySingleSyKeepYtIterator struct {
	Event *PendleAddLiquiditySingleSyKeepYt // Event containing the contract specifics and raw log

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
func (it *PendleAddLiquiditySingleSyKeepYtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleAddLiquiditySingleSyKeepYt)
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
		it.Event = new(PendleAddLiquiditySingleSyKeepYt)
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
func (it *PendleAddLiquiditySingleSyKeepYtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleAddLiquiditySingleSyKeepYtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleAddLiquiditySingleSyKeepYt represents a AddLiquiditySingleSyKeepYt event raised by the Pendle contract.
type PendleAddLiquiditySingleSyKeepYt struct {
	Caller      common.Address
	Market      common.Address
	Receiver    common.Address
	NetSyIn     *big.Int
	NetSyMintPy *big.Int
	NetLpOut    *big.Int
	NetYtOut    *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAddLiquiditySingleSyKeepYt is a free log retrieval operation binding the contract event 0x890839d8cbce575f9d1ee3d55bc4d466623de60742c7ad665958f8a9916a54a5.
//
// Solidity: event AddLiquiditySingleSyKeepYt(address indexed caller, address indexed market, address indexed receiver, uint256 netSyIn, uint256 netSyMintPy, uint256 netLpOut, uint256 netYtOut)
func (_Pendle *PendleFilterer) FilterAddLiquiditySingleSyKeepYt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleAddLiquiditySingleSyKeepYtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "AddLiquiditySingleSyKeepYt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleAddLiquiditySingleSyKeepYtIterator{contract: _Pendle.contract, event: "AddLiquiditySingleSyKeepYt", logs: logs, sub: sub}, nil
}

// WatchAddLiquiditySingleSyKeepYt is a free log subscription operation binding the contract event 0x890839d8cbce575f9d1ee3d55bc4d466623de60742c7ad665958f8a9916a54a5.
//
// Solidity: event AddLiquiditySingleSyKeepYt(address indexed caller, address indexed market, address indexed receiver, uint256 netSyIn, uint256 netSyMintPy, uint256 netLpOut, uint256 netYtOut)
func (_Pendle *PendleFilterer) WatchAddLiquiditySingleSyKeepYt(opts *bind.WatchOpts, sink chan<- *PendleAddLiquiditySingleSyKeepYt, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "AddLiquiditySingleSyKeepYt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleAddLiquiditySingleSyKeepYt)
				if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySingleSyKeepYt", log); err != nil {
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

// ParseAddLiquiditySingleSyKeepYt is a log parse operation binding the contract event 0x890839d8cbce575f9d1ee3d55bc4d466623de60742c7ad665958f8a9916a54a5.
//
// Solidity: event AddLiquiditySingleSyKeepYt(address indexed caller, address indexed market, address indexed receiver, uint256 netSyIn, uint256 netSyMintPy, uint256 netLpOut, uint256 netYtOut)
func (_Pendle *PendleFilterer) ParseAddLiquiditySingleSyKeepYt(log types.Log) (*PendleAddLiquiditySingleSyKeepYt, error) {
	event := new(PendleAddLiquiditySingleSyKeepYt)
	if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySingleSyKeepYt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleAddLiquiditySingleTokenIterator is returned from FilterAddLiquiditySingleToken and is used to iterate over the raw logs and unpacked data for AddLiquiditySingleToken events raised by the Pendle contract.
type PendleAddLiquiditySingleTokenIterator struct {
	Event *PendleAddLiquiditySingleToken // Event containing the contract specifics and raw log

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
func (it *PendleAddLiquiditySingleTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleAddLiquiditySingleToken)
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
		it.Event = new(PendleAddLiquiditySingleToken)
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
func (it *PendleAddLiquiditySingleTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleAddLiquiditySingleTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleAddLiquiditySingleToken represents a AddLiquiditySingleToken event raised by the Pendle contract.
type PendleAddLiquiditySingleToken struct {
	Caller      common.Address
	Market      common.Address
	Token       common.Address
	Receiver    common.Address
	NetTokenIn  *big.Int
	NetLpOut    *big.Int
	NetSyInterm *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAddLiquiditySingleToken is a free log retrieval operation binding the contract event 0x387bf301bf673df0120e2d57e639f0e05e5e03d5336577c4cd83c1bff96e8dee.
//
// Solidity: event AddLiquiditySingleToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netTokenIn, uint256 netLpOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterAddLiquiditySingleToken(opts *bind.FilterOpts, caller []common.Address, market []common.Address, token []common.Address) (*PendleAddLiquiditySingleTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "AddLiquiditySingleToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &PendleAddLiquiditySingleTokenIterator{contract: _Pendle.contract, event: "AddLiquiditySingleToken", logs: logs, sub: sub}, nil
}

// WatchAddLiquiditySingleToken is a free log subscription operation binding the contract event 0x387bf301bf673df0120e2d57e639f0e05e5e03d5336577c4cd83c1bff96e8dee.
//
// Solidity: event AddLiquiditySingleToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netTokenIn, uint256 netLpOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchAddLiquiditySingleToken(opts *bind.WatchOpts, sink chan<- *PendleAddLiquiditySingleToken, caller []common.Address, market []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "AddLiquiditySingleToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleAddLiquiditySingleToken)
				if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySingleToken", log); err != nil {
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

// ParseAddLiquiditySingleToken is a log parse operation binding the contract event 0x387bf301bf673df0120e2d57e639f0e05e5e03d5336577c4cd83c1bff96e8dee.
//
// Solidity: event AddLiquiditySingleToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netTokenIn, uint256 netLpOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseAddLiquiditySingleToken(log types.Log) (*PendleAddLiquiditySingleToken, error) {
	event := new(PendleAddLiquiditySingleToken)
	if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySingleToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleAddLiquiditySingleTokenKeepYtIterator is returned from FilterAddLiquiditySingleTokenKeepYt and is used to iterate over the raw logs and unpacked data for AddLiquiditySingleTokenKeepYt events raised by the Pendle contract.
type PendleAddLiquiditySingleTokenKeepYtIterator struct {
	Event *PendleAddLiquiditySingleTokenKeepYt // Event containing the contract specifics and raw log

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
func (it *PendleAddLiquiditySingleTokenKeepYtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleAddLiquiditySingleTokenKeepYt)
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
		it.Event = new(PendleAddLiquiditySingleTokenKeepYt)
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
func (it *PendleAddLiquiditySingleTokenKeepYtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleAddLiquiditySingleTokenKeepYtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleAddLiquiditySingleTokenKeepYt represents a AddLiquiditySingleTokenKeepYt event raised by the Pendle contract.
type PendleAddLiquiditySingleTokenKeepYt struct {
	Caller      common.Address
	Market      common.Address
	Token       common.Address
	Receiver    common.Address
	NetTokenIn  *big.Int
	NetLpOut    *big.Int
	NetYtOut    *big.Int
	NetSyMintPy *big.Int
	NetSyInterm *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterAddLiquiditySingleTokenKeepYt is a free log retrieval operation binding the contract event 0xa9b749795680682fbc5a34071e19282bbb23496a8cf9bbd99bf941359bbe65bf.
//
// Solidity: event AddLiquiditySingleTokenKeepYt(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netTokenIn, uint256 netLpOut, uint256 netYtOut, uint256 netSyMintPy, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterAddLiquiditySingleTokenKeepYt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, token []common.Address) (*PendleAddLiquiditySingleTokenKeepYtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "AddLiquiditySingleTokenKeepYt", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &PendleAddLiquiditySingleTokenKeepYtIterator{contract: _Pendle.contract, event: "AddLiquiditySingleTokenKeepYt", logs: logs, sub: sub}, nil
}

// WatchAddLiquiditySingleTokenKeepYt is a free log subscription operation binding the contract event 0xa9b749795680682fbc5a34071e19282bbb23496a8cf9bbd99bf941359bbe65bf.
//
// Solidity: event AddLiquiditySingleTokenKeepYt(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netTokenIn, uint256 netLpOut, uint256 netYtOut, uint256 netSyMintPy, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchAddLiquiditySingleTokenKeepYt(opts *bind.WatchOpts, sink chan<- *PendleAddLiquiditySingleTokenKeepYt, caller []common.Address, market []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "AddLiquiditySingleTokenKeepYt", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleAddLiquiditySingleTokenKeepYt)
				if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySingleTokenKeepYt", log); err != nil {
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

// ParseAddLiquiditySingleTokenKeepYt is a log parse operation binding the contract event 0xa9b749795680682fbc5a34071e19282bbb23496a8cf9bbd99bf941359bbe65bf.
//
// Solidity: event AddLiquiditySingleTokenKeepYt(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netTokenIn, uint256 netLpOut, uint256 netYtOut, uint256 netSyMintPy, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseAddLiquiditySingleTokenKeepYt(log types.Log) (*PendleAddLiquiditySingleTokenKeepYt, error) {
	event := new(PendleAddLiquiditySingleTokenKeepYt)
	if err := _Pendle.contract.UnpackLog(event, "AddLiquiditySingleTokenKeepYt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleExitPostExpToSyIterator is returned from FilterExitPostExpToSy and is used to iterate over the raw logs and unpacked data for ExitPostExpToSy events raised by the Pendle contract.
type PendleExitPostExpToSyIterator struct {
	Event *PendleExitPostExpToSy // Event containing the contract specifics and raw log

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
func (it *PendleExitPostExpToSyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleExitPostExpToSy)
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
		it.Event = new(PendleExitPostExpToSy)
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
func (it *PendleExitPostExpToSyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleExitPostExpToSyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleExitPostExpToSy represents a ExitPostExpToSy event raised by the Pendle contract.
type PendleExitPostExpToSy struct {
	Caller   common.Address
	Market   common.Address
	Receiver common.Address
	NetLpIn  *big.Int
	Params   ExitPostExpReturnParams
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterExitPostExpToSy is a free log retrieval operation binding the contract event 0x19ded113217988ae612547683a5154518a667a51ba409520760f26303a8a6f58.
//
// Solidity: event ExitPostExpToSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpIn, (uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) FilterExitPostExpToSy(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleExitPostExpToSyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "ExitPostExpToSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleExitPostExpToSyIterator{contract: _Pendle.contract, event: "ExitPostExpToSy", logs: logs, sub: sub}, nil
}

// WatchExitPostExpToSy is a free log subscription operation binding the contract event 0x19ded113217988ae612547683a5154518a667a51ba409520760f26303a8a6f58.
//
// Solidity: event ExitPostExpToSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpIn, (uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) WatchExitPostExpToSy(opts *bind.WatchOpts, sink chan<- *PendleExitPostExpToSy, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "ExitPostExpToSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleExitPostExpToSy)
				if err := _Pendle.contract.UnpackLog(event, "ExitPostExpToSy", log); err != nil {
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

// ParseExitPostExpToSy is a log parse operation binding the contract event 0x19ded113217988ae612547683a5154518a667a51ba409520760f26303a8a6f58.
//
// Solidity: event ExitPostExpToSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpIn, (uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) ParseExitPostExpToSy(log types.Log) (*PendleExitPostExpToSy, error) {
	event := new(PendleExitPostExpToSy)
	if err := _Pendle.contract.UnpackLog(event, "ExitPostExpToSy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleExitPostExpToTokenIterator is returned from FilterExitPostExpToToken and is used to iterate over the raw logs and unpacked data for ExitPostExpToToken events raised by the Pendle contract.
type PendleExitPostExpToTokenIterator struct {
	Event *PendleExitPostExpToToken // Event containing the contract specifics and raw log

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
func (it *PendleExitPostExpToTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleExitPostExpToToken)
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
		it.Event = new(PendleExitPostExpToToken)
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
func (it *PendleExitPostExpToTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleExitPostExpToTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleExitPostExpToToken represents a ExitPostExpToToken event raised by the Pendle contract.
type PendleExitPostExpToToken struct {
	Caller        common.Address
	Market        common.Address
	Token         common.Address
	Receiver      common.Address
	NetLpIn       *big.Int
	TotalTokenOut *big.Int
	Params        ExitPostExpReturnParams
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterExitPostExpToToken is a free log retrieval operation binding the contract event 0x6a5433209d35fd4b489a9e43d2bc02e9d1a24430d39be6fff13b4bb52a72a7e0.
//
// Solidity: event ExitPostExpToToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpIn, uint256 totalTokenOut, (uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) FilterExitPostExpToToken(opts *bind.FilterOpts, caller []common.Address, market []common.Address, token []common.Address) (*PendleExitPostExpToTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "ExitPostExpToToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &PendleExitPostExpToTokenIterator{contract: _Pendle.contract, event: "ExitPostExpToToken", logs: logs, sub: sub}, nil
}

// WatchExitPostExpToToken is a free log subscription operation binding the contract event 0x6a5433209d35fd4b489a9e43d2bc02e9d1a24430d39be6fff13b4bb52a72a7e0.
//
// Solidity: event ExitPostExpToToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpIn, uint256 totalTokenOut, (uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) WatchExitPostExpToToken(opts *bind.WatchOpts, sink chan<- *PendleExitPostExpToToken, caller []common.Address, market []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "ExitPostExpToToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleExitPostExpToToken)
				if err := _Pendle.contract.UnpackLog(event, "ExitPostExpToToken", log); err != nil {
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

// ParseExitPostExpToToken is a log parse operation binding the contract event 0x6a5433209d35fd4b489a9e43d2bc02e9d1a24430d39be6fff13b4bb52a72a7e0.
//
// Solidity: event ExitPostExpToToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpIn, uint256 totalTokenOut, (uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) ParseExitPostExpToToken(log types.Log) (*PendleExitPostExpToToken, error) {
	event := new(PendleExitPostExpToToken)
	if err := _Pendle.contract.UnpackLog(event, "ExitPostExpToToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleExitPreExpToSyIterator is returned from FilterExitPreExpToSy and is used to iterate over the raw logs and unpacked data for ExitPreExpToSy events raised by the Pendle contract.
type PendleExitPreExpToSyIterator struct {
	Event *PendleExitPreExpToSy // Event containing the contract specifics and raw log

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
func (it *PendleExitPreExpToSyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleExitPreExpToSy)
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
		it.Event = new(PendleExitPreExpToSy)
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
func (it *PendleExitPreExpToSyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleExitPreExpToSyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleExitPreExpToSy represents a ExitPreExpToSy event raised by the Pendle contract.
type PendleExitPreExpToSy struct {
	Caller   common.Address
	Market   common.Address
	Receiver common.Address
	NetLpIn  *big.Int
	Params   ExitPreExpReturnParams
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterExitPreExpToSy is a free log retrieval operation binding the contract event 0x5d98132a999dd75863cdd284a57d3eb44c9b14d38240d22576dea4f09a73626e.
//
// Solidity: event ExitPreExpToSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpIn, (uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) FilterExitPreExpToSy(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleExitPreExpToSyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "ExitPreExpToSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleExitPreExpToSyIterator{contract: _Pendle.contract, event: "ExitPreExpToSy", logs: logs, sub: sub}, nil
}

// WatchExitPreExpToSy is a free log subscription operation binding the contract event 0x5d98132a999dd75863cdd284a57d3eb44c9b14d38240d22576dea4f09a73626e.
//
// Solidity: event ExitPreExpToSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpIn, (uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) WatchExitPreExpToSy(opts *bind.WatchOpts, sink chan<- *PendleExitPreExpToSy, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "ExitPreExpToSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleExitPreExpToSy)
				if err := _Pendle.contract.UnpackLog(event, "ExitPreExpToSy", log); err != nil {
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

// ParseExitPreExpToSy is a log parse operation binding the contract event 0x5d98132a999dd75863cdd284a57d3eb44c9b14d38240d22576dea4f09a73626e.
//
// Solidity: event ExitPreExpToSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpIn, (uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) ParseExitPreExpToSy(log types.Log) (*PendleExitPreExpToSy, error) {
	event := new(PendleExitPreExpToSy)
	if err := _Pendle.contract.UnpackLog(event, "ExitPreExpToSy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleExitPreExpToTokenIterator is returned from FilterExitPreExpToToken and is used to iterate over the raw logs and unpacked data for ExitPreExpToToken events raised by the Pendle contract.
type PendleExitPreExpToTokenIterator struct {
	Event *PendleExitPreExpToToken // Event containing the contract specifics and raw log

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
func (it *PendleExitPreExpToTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleExitPreExpToToken)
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
		it.Event = new(PendleExitPreExpToToken)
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
func (it *PendleExitPreExpToTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleExitPreExpToTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleExitPreExpToToken represents a ExitPreExpToToken event raised by the Pendle contract.
type PendleExitPreExpToToken struct {
	Caller        common.Address
	Market        common.Address
	Token         common.Address
	Receiver      common.Address
	NetLpIn       *big.Int
	TotalTokenOut *big.Int
	Params        ExitPreExpReturnParams
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterExitPreExpToToken is a free log retrieval operation binding the contract event 0xe2e505a9d93e4a8a524a95c07024bbe068fa9972f10bb08f51fd0d0c4e11834a.
//
// Solidity: event ExitPreExpToToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpIn, uint256 totalTokenOut, (uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) FilterExitPreExpToToken(opts *bind.FilterOpts, caller []common.Address, market []common.Address, token []common.Address) (*PendleExitPreExpToTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "ExitPreExpToToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &PendleExitPreExpToTokenIterator{contract: _Pendle.contract, event: "ExitPreExpToToken", logs: logs, sub: sub}, nil
}

// WatchExitPreExpToToken is a free log subscription operation binding the contract event 0xe2e505a9d93e4a8a524a95c07024bbe068fa9972f10bb08f51fd0d0c4e11834a.
//
// Solidity: event ExitPreExpToToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpIn, uint256 totalTokenOut, (uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) WatchExitPreExpToToken(opts *bind.WatchOpts, sink chan<- *PendleExitPreExpToToken, caller []common.Address, market []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "ExitPreExpToToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleExitPreExpToToken)
				if err := _Pendle.contract.UnpackLog(event, "ExitPreExpToToken", log); err != nil {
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

// ParseExitPreExpToToken is a log parse operation binding the contract event 0xe2e505a9d93e4a8a524a95c07024bbe068fa9972f10bb08f51fd0d0c4e11834a.
//
// Solidity: event ExitPreExpToToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpIn, uint256 totalTokenOut, (uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256,uint256) params)
func (_Pendle *PendleFilterer) ParseExitPreExpToToken(log types.Log) (*PendleExitPreExpToToken, error) {
	event := new(PendleExitPreExpToToken)
	if err := _Pendle.contract.UnpackLog(event, "ExitPreExpToToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMintPyFromSyIterator is returned from FilterMintPyFromSy and is used to iterate over the raw logs and unpacked data for MintPyFromSy events raised by the Pendle contract.
type PendleMintPyFromSyIterator struct {
	Event *PendleMintPyFromSy // Event containing the contract specifics and raw log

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
func (it *PendleMintPyFromSyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMintPyFromSy)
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
		it.Event = new(PendleMintPyFromSy)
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
func (it *PendleMintPyFromSyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMintPyFromSyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMintPyFromSy represents a MintPyFromSy event raised by the Pendle contract.
type PendleMintPyFromSy struct {
	Caller   common.Address
	Receiver common.Address
	YT       common.Address
	NetSyIn  *big.Int
	NetPyOut *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterMintPyFromSy is a free log retrieval operation binding the contract event 0x52e05e4badd3463bad837f42fe3ba58c739d1b3081cff9bb6eb02a24034d455d.
//
// Solidity: event MintPyFromSy(address indexed caller, address indexed receiver, address indexed YT, uint256 netSyIn, uint256 netPyOut)
func (_Pendle *PendleFilterer) FilterMintPyFromSy(opts *bind.FilterOpts, caller []common.Address, receiver []common.Address, YT []common.Address) (*PendleMintPyFromSyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var YTRule []interface{}
	for _, YTItem := range YT {
		YTRule = append(YTRule, YTItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "MintPyFromSy", callerRule, receiverRule, YTRule)
	if err != nil {
		return nil, err
	}
	return &PendleMintPyFromSyIterator{contract: _Pendle.contract, event: "MintPyFromSy", logs: logs, sub: sub}, nil
}

// WatchMintPyFromSy is a free log subscription operation binding the contract event 0x52e05e4badd3463bad837f42fe3ba58c739d1b3081cff9bb6eb02a24034d455d.
//
// Solidity: event MintPyFromSy(address indexed caller, address indexed receiver, address indexed YT, uint256 netSyIn, uint256 netPyOut)
func (_Pendle *PendleFilterer) WatchMintPyFromSy(opts *bind.WatchOpts, sink chan<- *PendleMintPyFromSy, caller []common.Address, receiver []common.Address, YT []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var YTRule []interface{}
	for _, YTItem := range YT {
		YTRule = append(YTRule, YTItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "MintPyFromSy", callerRule, receiverRule, YTRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMintPyFromSy)
				if err := _Pendle.contract.UnpackLog(event, "MintPyFromSy", log); err != nil {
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

// ParseMintPyFromSy is a log parse operation binding the contract event 0x52e05e4badd3463bad837f42fe3ba58c739d1b3081cff9bb6eb02a24034d455d.
//
// Solidity: event MintPyFromSy(address indexed caller, address indexed receiver, address indexed YT, uint256 netSyIn, uint256 netPyOut)
func (_Pendle *PendleFilterer) ParseMintPyFromSy(log types.Log) (*PendleMintPyFromSy, error) {
	event := new(PendleMintPyFromSy)
	if err := _Pendle.contract.UnpackLog(event, "MintPyFromSy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMintPyFromTokenIterator is returned from FilterMintPyFromToken and is used to iterate over the raw logs and unpacked data for MintPyFromToken events raised by the Pendle contract.
type PendleMintPyFromTokenIterator struct {
	Event *PendleMintPyFromToken // Event containing the contract specifics and raw log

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
func (it *PendleMintPyFromTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMintPyFromToken)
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
		it.Event = new(PendleMintPyFromToken)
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
func (it *PendleMintPyFromTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMintPyFromTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMintPyFromToken represents a MintPyFromToken event raised by the Pendle contract.
type PendleMintPyFromToken struct {
	Caller      common.Address
	TokenIn     common.Address
	YT          common.Address
	Receiver    common.Address
	NetTokenIn  *big.Int
	NetPyOut    *big.Int
	NetSyInterm *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterMintPyFromToken is a free log retrieval operation binding the contract event 0x3193c546cf854c6a4c63afa03b04d35e4242c2761af34a4093fc5daa88dd5308.
//
// Solidity: event MintPyFromToken(address indexed caller, address indexed tokenIn, address indexed YT, address receiver, uint256 netTokenIn, uint256 netPyOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterMintPyFromToken(opts *bind.FilterOpts, caller []common.Address, tokenIn []common.Address, YT []common.Address) (*PendleMintPyFromTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var YTRule []interface{}
	for _, YTItem := range YT {
		YTRule = append(YTRule, YTItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "MintPyFromToken", callerRule, tokenInRule, YTRule)
	if err != nil {
		return nil, err
	}
	return &PendleMintPyFromTokenIterator{contract: _Pendle.contract, event: "MintPyFromToken", logs: logs, sub: sub}, nil
}

// WatchMintPyFromToken is a free log subscription operation binding the contract event 0x3193c546cf854c6a4c63afa03b04d35e4242c2761af34a4093fc5daa88dd5308.
//
// Solidity: event MintPyFromToken(address indexed caller, address indexed tokenIn, address indexed YT, address receiver, uint256 netTokenIn, uint256 netPyOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchMintPyFromToken(opts *bind.WatchOpts, sink chan<- *PendleMintPyFromToken, caller []common.Address, tokenIn []common.Address, YT []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var YTRule []interface{}
	for _, YTItem := range YT {
		YTRule = append(YTRule, YTItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "MintPyFromToken", callerRule, tokenInRule, YTRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMintPyFromToken)
				if err := _Pendle.contract.UnpackLog(event, "MintPyFromToken", log); err != nil {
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

// ParseMintPyFromToken is a log parse operation binding the contract event 0x3193c546cf854c6a4c63afa03b04d35e4242c2761af34a4093fc5daa88dd5308.
//
// Solidity: event MintPyFromToken(address indexed caller, address indexed tokenIn, address indexed YT, address receiver, uint256 netTokenIn, uint256 netPyOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseMintPyFromToken(log types.Log) (*PendleMintPyFromToken, error) {
	event := new(PendleMintPyFromToken)
	if err := _Pendle.contract.UnpackLog(event, "MintPyFromToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleMintSyFromTokenIterator is returned from FilterMintSyFromToken and is used to iterate over the raw logs and unpacked data for MintSyFromToken events raised by the Pendle contract.
type PendleMintSyFromTokenIterator struct {
	Event *PendleMintSyFromToken // Event containing the contract specifics and raw log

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
func (it *PendleMintSyFromTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleMintSyFromToken)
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
		it.Event = new(PendleMintSyFromToken)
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
func (it *PendleMintSyFromTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleMintSyFromTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleMintSyFromToken represents a MintSyFromToken event raised by the Pendle contract.
type PendleMintSyFromToken struct {
	Caller     common.Address
	TokenIn    common.Address
	SY         common.Address
	Receiver   common.Address
	NetTokenIn *big.Int
	NetSyOut   *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterMintSyFromToken is a free log retrieval operation binding the contract event 0x71c7a44161eb32e4640f6c8f0586db5f1d2e03306e2c63bb2e0f7cd0a8fc690c.
//
// Solidity: event MintSyFromToken(address indexed caller, address indexed tokenIn, address indexed SY, address receiver, uint256 netTokenIn, uint256 netSyOut)
func (_Pendle *PendleFilterer) FilterMintSyFromToken(opts *bind.FilterOpts, caller []common.Address, tokenIn []common.Address, SY []common.Address) (*PendleMintSyFromTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var SYRule []interface{}
	for _, SYItem := range SY {
		SYRule = append(SYRule, SYItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "MintSyFromToken", callerRule, tokenInRule, SYRule)
	if err != nil {
		return nil, err
	}
	return &PendleMintSyFromTokenIterator{contract: _Pendle.contract, event: "MintSyFromToken", logs: logs, sub: sub}, nil
}

// WatchMintSyFromToken is a free log subscription operation binding the contract event 0x71c7a44161eb32e4640f6c8f0586db5f1d2e03306e2c63bb2e0f7cd0a8fc690c.
//
// Solidity: event MintSyFromToken(address indexed caller, address indexed tokenIn, address indexed SY, address receiver, uint256 netTokenIn, uint256 netSyOut)
func (_Pendle *PendleFilterer) WatchMintSyFromToken(opts *bind.WatchOpts, sink chan<- *PendleMintSyFromToken, caller []common.Address, tokenIn []common.Address, SY []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenInRule []interface{}
	for _, tokenInItem := range tokenIn {
		tokenInRule = append(tokenInRule, tokenInItem)
	}
	var SYRule []interface{}
	for _, SYItem := range SY {
		SYRule = append(SYRule, SYItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "MintSyFromToken", callerRule, tokenInRule, SYRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleMintSyFromToken)
				if err := _Pendle.contract.UnpackLog(event, "MintSyFromToken", log); err != nil {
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

// ParseMintSyFromToken is a log parse operation binding the contract event 0x71c7a44161eb32e4640f6c8f0586db5f1d2e03306e2c63bb2e0f7cd0a8fc690c.
//
// Solidity: event MintSyFromToken(address indexed caller, address indexed tokenIn, address indexed SY, address receiver, uint256 netTokenIn, uint256 netSyOut)
func (_Pendle *PendleFilterer) ParseMintSyFromToken(log types.Log) (*PendleMintSyFromToken, error) {
	event := new(PendleMintSyFromToken)
	if err := _Pendle.contract.UnpackLog(event, "MintSyFromToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the Pendle contract.
type PendleOwnershipTransferredIterator struct {
	Event *PendleOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *PendleOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleOwnershipTransferred)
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
		it.Event = new(PendleOwnershipTransferred)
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
func (it *PendleOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleOwnershipTransferred represents a OwnershipTransferred event raised by the Pendle contract.
type PendleOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Pendle *PendleFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*PendleOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &PendleOwnershipTransferredIterator{contract: _Pendle.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_Pendle *PendleFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *PendleOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleOwnershipTransferred)
				if err := _Pendle.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
func (_Pendle *PendleFilterer) ParseOwnershipTransferred(log types.Log) (*PendleOwnershipTransferred, error) {
	event := new(PendleOwnershipTransferred)
	if err := _Pendle.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleRedeemPyToSyIterator is returned from FilterRedeemPyToSy and is used to iterate over the raw logs and unpacked data for RedeemPyToSy events raised by the Pendle contract.
type PendleRedeemPyToSyIterator struct {
	Event *PendleRedeemPyToSy // Event containing the contract specifics and raw log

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
func (it *PendleRedeemPyToSyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleRedeemPyToSy)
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
		it.Event = new(PendleRedeemPyToSy)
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
func (it *PendleRedeemPyToSyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleRedeemPyToSyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleRedeemPyToSy represents a RedeemPyToSy event raised by the Pendle contract.
type PendleRedeemPyToSy struct {
	Caller   common.Address
	Receiver common.Address
	YT       common.Address
	NetPyIn  *big.Int
	NetSyOut *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRedeemPyToSy is a free log retrieval operation binding the contract event 0x31af33f80f4b396e3d4e42b38ecd3e022883a9bf689fd63f47afbe1d389cb6e7.
//
// Solidity: event RedeemPyToSy(address indexed caller, address indexed receiver, address indexed YT, uint256 netPyIn, uint256 netSyOut)
func (_Pendle *PendleFilterer) FilterRedeemPyToSy(opts *bind.FilterOpts, caller []common.Address, receiver []common.Address, YT []common.Address) (*PendleRedeemPyToSyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var YTRule []interface{}
	for _, YTItem := range YT {
		YTRule = append(YTRule, YTItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "RedeemPyToSy", callerRule, receiverRule, YTRule)
	if err != nil {
		return nil, err
	}
	return &PendleRedeemPyToSyIterator{contract: _Pendle.contract, event: "RedeemPyToSy", logs: logs, sub: sub}, nil
}

// WatchRedeemPyToSy is a free log subscription operation binding the contract event 0x31af33f80f4b396e3d4e42b38ecd3e022883a9bf689fd63f47afbe1d389cb6e7.
//
// Solidity: event RedeemPyToSy(address indexed caller, address indexed receiver, address indexed YT, uint256 netPyIn, uint256 netSyOut)
func (_Pendle *PendleFilterer) WatchRedeemPyToSy(opts *bind.WatchOpts, sink chan<- *PendleRedeemPyToSy, caller []common.Address, receiver []common.Address, YT []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}
	var YTRule []interface{}
	for _, YTItem := range YT {
		YTRule = append(YTRule, YTItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "RedeemPyToSy", callerRule, receiverRule, YTRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleRedeemPyToSy)
				if err := _Pendle.contract.UnpackLog(event, "RedeemPyToSy", log); err != nil {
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

// ParseRedeemPyToSy is a log parse operation binding the contract event 0x31af33f80f4b396e3d4e42b38ecd3e022883a9bf689fd63f47afbe1d389cb6e7.
//
// Solidity: event RedeemPyToSy(address indexed caller, address indexed receiver, address indexed YT, uint256 netPyIn, uint256 netSyOut)
func (_Pendle *PendleFilterer) ParseRedeemPyToSy(log types.Log) (*PendleRedeemPyToSy, error) {
	event := new(PendleRedeemPyToSy)
	if err := _Pendle.contract.UnpackLog(event, "RedeemPyToSy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleRedeemPyToTokenIterator is returned from FilterRedeemPyToToken and is used to iterate over the raw logs and unpacked data for RedeemPyToToken events raised by the Pendle contract.
type PendleRedeemPyToTokenIterator struct {
	Event *PendleRedeemPyToToken // Event containing the contract specifics and raw log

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
func (it *PendleRedeemPyToTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleRedeemPyToToken)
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
		it.Event = new(PendleRedeemPyToToken)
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
func (it *PendleRedeemPyToTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleRedeemPyToTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleRedeemPyToToken represents a RedeemPyToToken event raised by the Pendle contract.
type PendleRedeemPyToToken struct {
	Caller      common.Address
	TokenOut    common.Address
	YT          common.Address
	Receiver    common.Address
	NetPyIn     *big.Int
	NetTokenOut *big.Int
	NetSyInterm *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRedeemPyToToken is a free log retrieval operation binding the contract event 0x5f2e0499a3b6a21fd5e1fac44ac47c9aa7c3afa39076d67162a4993411d496da.
//
// Solidity: event RedeemPyToToken(address indexed caller, address indexed tokenOut, address indexed YT, address receiver, uint256 netPyIn, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterRedeemPyToToken(opts *bind.FilterOpts, caller []common.Address, tokenOut []common.Address, YT []common.Address) (*PendleRedeemPyToTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}
	var YTRule []interface{}
	for _, YTItem := range YT {
		YTRule = append(YTRule, YTItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "RedeemPyToToken", callerRule, tokenOutRule, YTRule)
	if err != nil {
		return nil, err
	}
	return &PendleRedeemPyToTokenIterator{contract: _Pendle.contract, event: "RedeemPyToToken", logs: logs, sub: sub}, nil
}

// WatchRedeemPyToToken is a free log subscription operation binding the contract event 0x5f2e0499a3b6a21fd5e1fac44ac47c9aa7c3afa39076d67162a4993411d496da.
//
// Solidity: event RedeemPyToToken(address indexed caller, address indexed tokenOut, address indexed YT, address receiver, uint256 netPyIn, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchRedeemPyToToken(opts *bind.WatchOpts, sink chan<- *PendleRedeemPyToToken, caller []common.Address, tokenOut []common.Address, YT []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}
	var YTRule []interface{}
	for _, YTItem := range YT {
		YTRule = append(YTRule, YTItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "RedeemPyToToken", callerRule, tokenOutRule, YTRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleRedeemPyToToken)
				if err := _Pendle.contract.UnpackLog(event, "RedeemPyToToken", log); err != nil {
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

// ParseRedeemPyToToken is a log parse operation binding the contract event 0x5f2e0499a3b6a21fd5e1fac44ac47c9aa7c3afa39076d67162a4993411d496da.
//
// Solidity: event RedeemPyToToken(address indexed caller, address indexed tokenOut, address indexed YT, address receiver, uint256 netPyIn, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseRedeemPyToToken(log types.Log) (*PendleRedeemPyToToken, error) {
	event := new(PendleRedeemPyToToken)
	if err := _Pendle.contract.UnpackLog(event, "RedeemPyToToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleRedeemSyToTokenIterator is returned from FilterRedeemSyToToken and is used to iterate over the raw logs and unpacked data for RedeemSyToToken events raised by the Pendle contract.
type PendleRedeemSyToTokenIterator struct {
	Event *PendleRedeemSyToToken // Event containing the contract specifics and raw log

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
func (it *PendleRedeemSyToTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleRedeemSyToToken)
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
		it.Event = new(PendleRedeemSyToToken)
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
func (it *PendleRedeemSyToTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleRedeemSyToTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleRedeemSyToToken represents a RedeemSyToToken event raised by the Pendle contract.
type PendleRedeemSyToToken struct {
	Caller      common.Address
	TokenOut    common.Address
	SY          common.Address
	Receiver    common.Address
	NetSyIn     *big.Int
	NetTokenOut *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRedeemSyToToken is a free log retrieval operation binding the contract event 0xcd34b6ac7e4b72ab30845649aef2f4fd41945ae2dc08f625be69738bbd0f9aa9.
//
// Solidity: event RedeemSyToToken(address indexed caller, address indexed tokenOut, address indexed SY, address receiver, uint256 netSyIn, uint256 netTokenOut)
func (_Pendle *PendleFilterer) FilterRedeemSyToToken(opts *bind.FilterOpts, caller []common.Address, tokenOut []common.Address, SY []common.Address) (*PendleRedeemSyToTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}
	var SYRule []interface{}
	for _, SYItem := range SY {
		SYRule = append(SYRule, SYItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "RedeemSyToToken", callerRule, tokenOutRule, SYRule)
	if err != nil {
		return nil, err
	}
	return &PendleRedeemSyToTokenIterator{contract: _Pendle.contract, event: "RedeemSyToToken", logs: logs, sub: sub}, nil
}

// WatchRedeemSyToToken is a free log subscription operation binding the contract event 0xcd34b6ac7e4b72ab30845649aef2f4fd41945ae2dc08f625be69738bbd0f9aa9.
//
// Solidity: event RedeemSyToToken(address indexed caller, address indexed tokenOut, address indexed SY, address receiver, uint256 netSyIn, uint256 netTokenOut)
func (_Pendle *PendleFilterer) WatchRedeemSyToToken(opts *bind.WatchOpts, sink chan<- *PendleRedeemSyToToken, caller []common.Address, tokenOut []common.Address, SY []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}
	var SYRule []interface{}
	for _, SYItem := range SY {
		SYRule = append(SYRule, SYItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "RedeemSyToToken", callerRule, tokenOutRule, SYRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleRedeemSyToToken)
				if err := _Pendle.contract.UnpackLog(event, "RedeemSyToToken", log); err != nil {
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

// ParseRedeemSyToToken is a log parse operation binding the contract event 0xcd34b6ac7e4b72ab30845649aef2f4fd41945ae2dc08f625be69738bbd0f9aa9.
//
// Solidity: event RedeemSyToToken(address indexed caller, address indexed tokenOut, address indexed SY, address receiver, uint256 netSyIn, uint256 netTokenOut)
func (_Pendle *PendleFilterer) ParseRedeemSyToToken(log types.Log) (*PendleRedeemSyToToken, error) {
	event := new(PendleRedeemSyToToken)
	if err := _Pendle.contract.UnpackLog(event, "RedeemSyToToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleRemoveLiquidityDualSyAndPtIterator is returned from FilterRemoveLiquidityDualSyAndPt and is used to iterate over the raw logs and unpacked data for RemoveLiquidityDualSyAndPt events raised by the Pendle contract.
type PendleRemoveLiquidityDualSyAndPtIterator struct {
	Event *PendleRemoveLiquidityDualSyAndPt // Event containing the contract specifics and raw log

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
func (it *PendleRemoveLiquidityDualSyAndPtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleRemoveLiquidityDualSyAndPt)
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
		it.Event = new(PendleRemoveLiquidityDualSyAndPt)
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
func (it *PendleRemoveLiquidityDualSyAndPtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleRemoveLiquidityDualSyAndPtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleRemoveLiquidityDualSyAndPt represents a RemoveLiquidityDualSyAndPt event raised by the Pendle contract.
type PendleRemoveLiquidityDualSyAndPt struct {
	Caller        common.Address
	Market        common.Address
	Receiver      common.Address
	NetLpToRemove *big.Int
	NetPtOut      *big.Int
	NetSyOut      *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquidityDualSyAndPt is a free log retrieval operation binding the contract event 0xd9f35a37b64d95edfd8f26adf130ce45f3e9ddf3c7ab8c1fb7224727a339a98e.
//
// Solidity: event RemoveLiquidityDualSyAndPt(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netPtOut, uint256 netSyOut)
func (_Pendle *PendleFilterer) FilterRemoveLiquidityDualSyAndPt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleRemoveLiquidityDualSyAndPtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "RemoveLiquidityDualSyAndPt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleRemoveLiquidityDualSyAndPtIterator{contract: _Pendle.contract, event: "RemoveLiquidityDualSyAndPt", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquidityDualSyAndPt is a free log subscription operation binding the contract event 0xd9f35a37b64d95edfd8f26adf130ce45f3e9ddf3c7ab8c1fb7224727a339a98e.
//
// Solidity: event RemoveLiquidityDualSyAndPt(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netPtOut, uint256 netSyOut)
func (_Pendle *PendleFilterer) WatchRemoveLiquidityDualSyAndPt(opts *bind.WatchOpts, sink chan<- *PendleRemoveLiquidityDualSyAndPt, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "RemoveLiquidityDualSyAndPt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleRemoveLiquidityDualSyAndPt)
				if err := _Pendle.contract.UnpackLog(event, "RemoveLiquidityDualSyAndPt", log); err != nil {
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

// ParseRemoveLiquidityDualSyAndPt is a log parse operation binding the contract event 0xd9f35a37b64d95edfd8f26adf130ce45f3e9ddf3c7ab8c1fb7224727a339a98e.
//
// Solidity: event RemoveLiquidityDualSyAndPt(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netPtOut, uint256 netSyOut)
func (_Pendle *PendleFilterer) ParseRemoveLiquidityDualSyAndPt(log types.Log) (*PendleRemoveLiquidityDualSyAndPt, error) {
	event := new(PendleRemoveLiquidityDualSyAndPt)
	if err := _Pendle.contract.UnpackLog(event, "RemoveLiquidityDualSyAndPt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleRemoveLiquidityDualTokenAndPtIterator is returned from FilterRemoveLiquidityDualTokenAndPt and is used to iterate over the raw logs and unpacked data for RemoveLiquidityDualTokenAndPt events raised by the Pendle contract.
type PendleRemoveLiquidityDualTokenAndPtIterator struct {
	Event *PendleRemoveLiquidityDualTokenAndPt // Event containing the contract specifics and raw log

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
func (it *PendleRemoveLiquidityDualTokenAndPtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleRemoveLiquidityDualTokenAndPt)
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
		it.Event = new(PendleRemoveLiquidityDualTokenAndPt)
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
func (it *PendleRemoveLiquidityDualTokenAndPtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleRemoveLiquidityDualTokenAndPtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleRemoveLiquidityDualTokenAndPt represents a RemoveLiquidityDualTokenAndPt event raised by the Pendle contract.
type PendleRemoveLiquidityDualTokenAndPt struct {
	Caller        common.Address
	Market        common.Address
	TokenOut      common.Address
	Receiver      common.Address
	NetLpToRemove *big.Int
	NetPtOut      *big.Int
	NetTokenOut   *big.Int
	NetSyInterm   *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquidityDualTokenAndPt is a free log retrieval operation binding the contract event 0x5349e52482e38bcf6018163f5f871bbae5e00e667aa8e7c531b74c07d5397f92.
//
// Solidity: event RemoveLiquidityDualTokenAndPt(address indexed caller, address indexed market, address indexed tokenOut, address receiver, uint256 netLpToRemove, uint256 netPtOut, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterRemoveLiquidityDualTokenAndPt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, tokenOut []common.Address) (*PendleRemoveLiquidityDualTokenAndPtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "RemoveLiquidityDualTokenAndPt", callerRule, marketRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return &PendleRemoveLiquidityDualTokenAndPtIterator{contract: _Pendle.contract, event: "RemoveLiquidityDualTokenAndPt", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquidityDualTokenAndPt is a free log subscription operation binding the contract event 0x5349e52482e38bcf6018163f5f871bbae5e00e667aa8e7c531b74c07d5397f92.
//
// Solidity: event RemoveLiquidityDualTokenAndPt(address indexed caller, address indexed market, address indexed tokenOut, address receiver, uint256 netLpToRemove, uint256 netPtOut, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchRemoveLiquidityDualTokenAndPt(opts *bind.WatchOpts, sink chan<- *PendleRemoveLiquidityDualTokenAndPt, caller []common.Address, market []common.Address, tokenOut []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenOutRule []interface{}
	for _, tokenOutItem := range tokenOut {
		tokenOutRule = append(tokenOutRule, tokenOutItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "RemoveLiquidityDualTokenAndPt", callerRule, marketRule, tokenOutRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleRemoveLiquidityDualTokenAndPt)
				if err := _Pendle.contract.UnpackLog(event, "RemoveLiquidityDualTokenAndPt", log); err != nil {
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

// ParseRemoveLiquidityDualTokenAndPt is a log parse operation binding the contract event 0x5349e52482e38bcf6018163f5f871bbae5e00e667aa8e7c531b74c07d5397f92.
//
// Solidity: event RemoveLiquidityDualTokenAndPt(address indexed caller, address indexed market, address indexed tokenOut, address receiver, uint256 netLpToRemove, uint256 netPtOut, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseRemoveLiquidityDualTokenAndPt(log types.Log) (*PendleRemoveLiquidityDualTokenAndPt, error) {
	event := new(PendleRemoveLiquidityDualTokenAndPt)
	if err := _Pendle.contract.UnpackLog(event, "RemoveLiquidityDualTokenAndPt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleRemoveLiquiditySinglePtIterator is returned from FilterRemoveLiquiditySinglePt and is used to iterate over the raw logs and unpacked data for RemoveLiquiditySinglePt events raised by the Pendle contract.
type PendleRemoveLiquiditySinglePtIterator struct {
	Event *PendleRemoveLiquiditySinglePt // Event containing the contract specifics and raw log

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
func (it *PendleRemoveLiquiditySinglePtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleRemoveLiquiditySinglePt)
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
		it.Event = new(PendleRemoveLiquiditySinglePt)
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
func (it *PendleRemoveLiquiditySinglePtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleRemoveLiquiditySinglePtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleRemoveLiquiditySinglePt represents a RemoveLiquiditySinglePt event raised by the Pendle contract.
type PendleRemoveLiquiditySinglePt struct {
	Caller        common.Address
	Market        common.Address
	Receiver      common.Address
	NetLpToRemove *big.Int
	NetPtOut      *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquiditySinglePt is a free log retrieval operation binding the contract event 0xac97b87f5422fa3beec99bff8f336310d8ebc7d33d909b7d534cd7c72f61e871.
//
// Solidity: event RemoveLiquiditySinglePt(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netPtOut)
func (_Pendle *PendleFilterer) FilterRemoveLiquiditySinglePt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleRemoveLiquiditySinglePtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "RemoveLiquiditySinglePt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleRemoveLiquiditySinglePtIterator{contract: _Pendle.contract, event: "RemoveLiquiditySinglePt", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquiditySinglePt is a free log subscription operation binding the contract event 0xac97b87f5422fa3beec99bff8f336310d8ebc7d33d909b7d534cd7c72f61e871.
//
// Solidity: event RemoveLiquiditySinglePt(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netPtOut)
func (_Pendle *PendleFilterer) WatchRemoveLiquiditySinglePt(opts *bind.WatchOpts, sink chan<- *PendleRemoveLiquiditySinglePt, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "RemoveLiquiditySinglePt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleRemoveLiquiditySinglePt)
				if err := _Pendle.contract.UnpackLog(event, "RemoveLiquiditySinglePt", log); err != nil {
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

// ParseRemoveLiquiditySinglePt is a log parse operation binding the contract event 0xac97b87f5422fa3beec99bff8f336310d8ebc7d33d909b7d534cd7c72f61e871.
//
// Solidity: event RemoveLiquiditySinglePt(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netPtOut)
func (_Pendle *PendleFilterer) ParseRemoveLiquiditySinglePt(log types.Log) (*PendleRemoveLiquiditySinglePt, error) {
	event := new(PendleRemoveLiquiditySinglePt)
	if err := _Pendle.contract.UnpackLog(event, "RemoveLiquiditySinglePt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleRemoveLiquiditySingleSyIterator is returned from FilterRemoveLiquiditySingleSy and is used to iterate over the raw logs and unpacked data for RemoveLiquiditySingleSy events raised by the Pendle contract.
type PendleRemoveLiquiditySingleSyIterator struct {
	Event *PendleRemoveLiquiditySingleSy // Event containing the contract specifics and raw log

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
func (it *PendleRemoveLiquiditySingleSyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleRemoveLiquiditySingleSy)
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
		it.Event = new(PendleRemoveLiquiditySingleSy)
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
func (it *PendleRemoveLiquiditySingleSyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleRemoveLiquiditySingleSyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleRemoveLiquiditySingleSy represents a RemoveLiquiditySingleSy event raised by the Pendle contract.
type PendleRemoveLiquiditySingleSy struct {
	Caller        common.Address
	Market        common.Address
	Receiver      common.Address
	NetLpToRemove *big.Int
	NetSyOut      *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquiditySingleSy is a free log retrieval operation binding the contract event 0xd31f02c44717b409d13b92ec9d2eaf1427fb4e63f85f4777f1458fb8d9387761.
//
// Solidity: event RemoveLiquiditySingleSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netSyOut)
func (_Pendle *PendleFilterer) FilterRemoveLiquiditySingleSy(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleRemoveLiquiditySingleSyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "RemoveLiquiditySingleSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleRemoveLiquiditySingleSyIterator{contract: _Pendle.contract, event: "RemoveLiquiditySingleSy", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquiditySingleSy is a free log subscription operation binding the contract event 0xd31f02c44717b409d13b92ec9d2eaf1427fb4e63f85f4777f1458fb8d9387761.
//
// Solidity: event RemoveLiquiditySingleSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netSyOut)
func (_Pendle *PendleFilterer) WatchRemoveLiquiditySingleSy(opts *bind.WatchOpts, sink chan<- *PendleRemoveLiquiditySingleSy, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "RemoveLiquiditySingleSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleRemoveLiquiditySingleSy)
				if err := _Pendle.contract.UnpackLog(event, "RemoveLiquiditySingleSy", log); err != nil {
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

// ParseRemoveLiquiditySingleSy is a log parse operation binding the contract event 0xd31f02c44717b409d13b92ec9d2eaf1427fb4e63f85f4777f1458fb8d9387761.
//
// Solidity: event RemoveLiquiditySingleSy(address indexed caller, address indexed market, address indexed receiver, uint256 netLpToRemove, uint256 netSyOut)
func (_Pendle *PendleFilterer) ParseRemoveLiquiditySingleSy(log types.Log) (*PendleRemoveLiquiditySingleSy, error) {
	event := new(PendleRemoveLiquiditySingleSy)
	if err := _Pendle.contract.UnpackLog(event, "RemoveLiquiditySingleSy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleRemoveLiquiditySingleTokenIterator is returned from FilterRemoveLiquiditySingleToken and is used to iterate over the raw logs and unpacked data for RemoveLiquiditySingleToken events raised by the Pendle contract.
type PendleRemoveLiquiditySingleTokenIterator struct {
	Event *PendleRemoveLiquiditySingleToken // Event containing the contract specifics and raw log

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
func (it *PendleRemoveLiquiditySingleTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleRemoveLiquiditySingleToken)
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
		it.Event = new(PendleRemoveLiquiditySingleToken)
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
func (it *PendleRemoveLiquiditySingleTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleRemoveLiquiditySingleTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleRemoveLiquiditySingleToken represents a RemoveLiquiditySingleToken event raised by the Pendle contract.
type PendleRemoveLiquiditySingleToken struct {
	Caller        common.Address
	Market        common.Address
	Token         common.Address
	Receiver      common.Address
	NetLpToRemove *big.Int
	NetTokenOut   *big.Int
	NetSyInterm   *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterRemoveLiquiditySingleToken is a free log retrieval operation binding the contract event 0x5258a3c624debb1cc84b0f5f66c73eef048832eeebe7178e63e95a53cf28dc94.
//
// Solidity: event RemoveLiquiditySingleToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpToRemove, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterRemoveLiquiditySingleToken(opts *bind.FilterOpts, caller []common.Address, market []common.Address, token []common.Address) (*PendleRemoveLiquiditySingleTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "RemoveLiquiditySingleToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &PendleRemoveLiquiditySingleTokenIterator{contract: _Pendle.contract, event: "RemoveLiquiditySingleToken", logs: logs, sub: sub}, nil
}

// WatchRemoveLiquiditySingleToken is a free log subscription operation binding the contract event 0x5258a3c624debb1cc84b0f5f66c73eef048832eeebe7178e63e95a53cf28dc94.
//
// Solidity: event RemoveLiquiditySingleToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpToRemove, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchRemoveLiquiditySingleToken(opts *bind.WatchOpts, sink chan<- *PendleRemoveLiquiditySingleToken, caller []common.Address, market []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "RemoveLiquiditySingleToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleRemoveLiquiditySingleToken)
				if err := _Pendle.contract.UnpackLog(event, "RemoveLiquiditySingleToken", log); err != nil {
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

// ParseRemoveLiquiditySingleToken is a log parse operation binding the contract event 0x5258a3c624debb1cc84b0f5f66c73eef048832eeebe7178e63e95a53cf28dc94.
//
// Solidity: event RemoveLiquiditySingleToken(address indexed caller, address indexed market, address indexed token, address receiver, uint256 netLpToRemove, uint256 netTokenOut, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseRemoveLiquiditySingleToken(log types.Log) (*PendleRemoveLiquiditySingleToken, error) {
	event := new(PendleRemoveLiquiditySingleToken)
	if err := _Pendle.contract.UnpackLog(event, "RemoveLiquiditySingleToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleSelectorToFacetSetIterator is returned from FilterSelectorToFacetSet and is used to iterate over the raw logs and unpacked data for SelectorToFacetSet events raised by the Pendle contract.
type PendleSelectorToFacetSetIterator struct {
	Event *PendleSelectorToFacetSet // Event containing the contract specifics and raw log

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
func (it *PendleSelectorToFacetSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleSelectorToFacetSet)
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
		it.Event = new(PendleSelectorToFacetSet)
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
func (it *PendleSelectorToFacetSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleSelectorToFacetSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleSelectorToFacetSet represents a SelectorToFacetSet event raised by the Pendle contract.
type PendleSelectorToFacetSet struct {
	Selector [4]byte
	Facet    common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSelectorToFacetSet is a free log retrieval operation binding the contract event 0x0038aaccfeca40ea50135fcc37980765ee22033e320eaf575624561bdbbe9300.
//
// Solidity: event SelectorToFacetSet(bytes4 indexed selector, address indexed facet)
func (_Pendle *PendleFilterer) FilterSelectorToFacetSet(opts *bind.FilterOpts, selector [][4]byte, facet []common.Address) (*PendleSelectorToFacetSetIterator, error) {

	var selectorRule []interface{}
	for _, selectorItem := range selector {
		selectorRule = append(selectorRule, selectorItem)
	}
	var facetRule []interface{}
	for _, facetItem := range facet {
		facetRule = append(facetRule, facetItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "SelectorToFacetSet", selectorRule, facetRule)
	if err != nil {
		return nil, err
	}
	return &PendleSelectorToFacetSetIterator{contract: _Pendle.contract, event: "SelectorToFacetSet", logs: logs, sub: sub}, nil
}

// WatchSelectorToFacetSet is a free log subscription operation binding the contract event 0x0038aaccfeca40ea50135fcc37980765ee22033e320eaf575624561bdbbe9300.
//
// Solidity: event SelectorToFacetSet(bytes4 indexed selector, address indexed facet)
func (_Pendle *PendleFilterer) WatchSelectorToFacetSet(opts *bind.WatchOpts, sink chan<- *PendleSelectorToFacetSet, selector [][4]byte, facet []common.Address) (event.Subscription, error) {

	var selectorRule []interface{}
	for _, selectorItem := range selector {
		selectorRule = append(selectorRule, selectorItem)
	}
	var facetRule []interface{}
	for _, facetItem := range facet {
		facetRule = append(facetRule, facetItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "SelectorToFacetSet", selectorRule, facetRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleSelectorToFacetSet)
				if err := _Pendle.contract.UnpackLog(event, "SelectorToFacetSet", log); err != nil {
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

// ParseSelectorToFacetSet is a log parse operation binding the contract event 0x0038aaccfeca40ea50135fcc37980765ee22033e320eaf575624561bdbbe9300.
//
// Solidity: event SelectorToFacetSet(bytes4 indexed selector, address indexed facet)
func (_Pendle *PendleFilterer) ParseSelectorToFacetSet(log types.Log) (*PendleSelectorToFacetSet, error) {
	event := new(PendleSelectorToFacetSet)
	if err := _Pendle.contract.UnpackLog(event, "SelectorToFacetSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleSwapPtAndSyIterator is returned from FilterSwapPtAndSy and is used to iterate over the raw logs and unpacked data for SwapPtAndSy events raised by the Pendle contract.
type PendleSwapPtAndSyIterator struct {
	Event *PendleSwapPtAndSy // Event containing the contract specifics and raw log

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
func (it *PendleSwapPtAndSyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleSwapPtAndSy)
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
		it.Event = new(PendleSwapPtAndSy)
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
func (it *PendleSwapPtAndSyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleSwapPtAndSyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleSwapPtAndSy represents a SwapPtAndSy event raised by the Pendle contract.
type PendleSwapPtAndSy struct {
	Caller         common.Address
	Market         common.Address
	Receiver       common.Address
	NetPtToAccount *big.Int
	NetSyToAccount *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSwapPtAndSy is a free log retrieval operation binding the contract event 0x3f5e2944826baeaed8eb77f0f74e6088a154a0fc1317f062fd984585607b4739.
//
// Solidity: event SwapPtAndSy(address indexed caller, address indexed market, address indexed receiver, int256 netPtToAccount, int256 netSyToAccount)
func (_Pendle *PendleFilterer) FilterSwapPtAndSy(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleSwapPtAndSyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "SwapPtAndSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleSwapPtAndSyIterator{contract: _Pendle.contract, event: "SwapPtAndSy", logs: logs, sub: sub}, nil
}

// WatchSwapPtAndSy is a free log subscription operation binding the contract event 0x3f5e2944826baeaed8eb77f0f74e6088a154a0fc1317f062fd984585607b4739.
//
// Solidity: event SwapPtAndSy(address indexed caller, address indexed market, address indexed receiver, int256 netPtToAccount, int256 netSyToAccount)
func (_Pendle *PendleFilterer) WatchSwapPtAndSy(opts *bind.WatchOpts, sink chan<- *PendleSwapPtAndSy, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "SwapPtAndSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleSwapPtAndSy)
				if err := _Pendle.contract.UnpackLog(event, "SwapPtAndSy", log); err != nil {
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

// ParseSwapPtAndSy is a log parse operation binding the contract event 0x3f5e2944826baeaed8eb77f0f74e6088a154a0fc1317f062fd984585607b4739.
//
// Solidity: event SwapPtAndSy(address indexed caller, address indexed market, address indexed receiver, int256 netPtToAccount, int256 netSyToAccount)
func (_Pendle *PendleFilterer) ParseSwapPtAndSy(log types.Log) (*PendleSwapPtAndSy, error) {
	event := new(PendleSwapPtAndSy)
	if err := _Pendle.contract.UnpackLog(event, "SwapPtAndSy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleSwapPtAndTokenIterator is returned from FilterSwapPtAndToken and is used to iterate over the raw logs and unpacked data for SwapPtAndToken events raised by the Pendle contract.
type PendleSwapPtAndTokenIterator struct {
	Event *PendleSwapPtAndToken // Event containing the contract specifics and raw log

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
func (it *PendleSwapPtAndTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleSwapPtAndToken)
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
		it.Event = new(PendleSwapPtAndToken)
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
func (it *PendleSwapPtAndTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleSwapPtAndTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleSwapPtAndToken represents a SwapPtAndToken event raised by the Pendle contract.
type PendleSwapPtAndToken struct {
	Caller            common.Address
	Market            common.Address
	Token             common.Address
	Receiver          common.Address
	NetPtToAccount    *big.Int
	NetTokenToAccount *big.Int
	NetSyInterm       *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapPtAndToken is a free log retrieval operation binding the contract event 0xd3c1d9b397236779b29ee5b5b150c1110fc8221b6b6ec0be49c9f4860ceb2036.
//
// Solidity: event SwapPtAndToken(address indexed caller, address indexed market, address indexed token, address receiver, int256 netPtToAccount, int256 netTokenToAccount, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterSwapPtAndToken(opts *bind.FilterOpts, caller []common.Address, market []common.Address, token []common.Address) (*PendleSwapPtAndTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "SwapPtAndToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &PendleSwapPtAndTokenIterator{contract: _Pendle.contract, event: "SwapPtAndToken", logs: logs, sub: sub}, nil
}

// WatchSwapPtAndToken is a free log subscription operation binding the contract event 0xd3c1d9b397236779b29ee5b5b150c1110fc8221b6b6ec0be49c9f4860ceb2036.
//
// Solidity: event SwapPtAndToken(address indexed caller, address indexed market, address indexed token, address receiver, int256 netPtToAccount, int256 netTokenToAccount, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchSwapPtAndToken(opts *bind.WatchOpts, sink chan<- *PendleSwapPtAndToken, caller []common.Address, market []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "SwapPtAndToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleSwapPtAndToken)
				if err := _Pendle.contract.UnpackLog(event, "SwapPtAndToken", log); err != nil {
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

// ParseSwapPtAndToken is a log parse operation binding the contract event 0xd3c1d9b397236779b29ee5b5b150c1110fc8221b6b6ec0be49c9f4860ceb2036.
//
// Solidity: event SwapPtAndToken(address indexed caller, address indexed market, address indexed token, address receiver, int256 netPtToAccount, int256 netTokenToAccount, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseSwapPtAndToken(log types.Log) (*PendleSwapPtAndToken, error) {
	event := new(PendleSwapPtAndToken)
	if err := _Pendle.contract.UnpackLog(event, "SwapPtAndToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleSwapPtAndYtIterator is returned from FilterSwapPtAndYt and is used to iterate over the raw logs and unpacked data for SwapPtAndYt events raised by the Pendle contract.
type PendleSwapPtAndYtIterator struct {
	Event *PendleSwapPtAndYt // Event containing the contract specifics and raw log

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
func (it *PendleSwapPtAndYtIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleSwapPtAndYt)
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
		it.Event = new(PendleSwapPtAndYt)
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
func (it *PendleSwapPtAndYtIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleSwapPtAndYtIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleSwapPtAndYt represents a SwapPtAndYt event raised by the Pendle contract.
type PendleSwapPtAndYt struct {
	Caller         common.Address
	Market         common.Address
	Receiver       common.Address
	NetPtToAccount *big.Int
	NetYtToAccount *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSwapPtAndYt is a free log retrieval operation binding the contract event 0xa4519acd6c251a3f533922c5aaf3fbae71546aad6c01f8241e23143519a67ac8.
//
// Solidity: event SwapPtAndYt(address indexed caller, address indexed market, address indexed receiver, int256 netPtToAccount, int256 netYtToAccount)
func (_Pendle *PendleFilterer) FilterSwapPtAndYt(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleSwapPtAndYtIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "SwapPtAndYt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleSwapPtAndYtIterator{contract: _Pendle.contract, event: "SwapPtAndYt", logs: logs, sub: sub}, nil
}

// WatchSwapPtAndYt is a free log subscription operation binding the contract event 0xa4519acd6c251a3f533922c5aaf3fbae71546aad6c01f8241e23143519a67ac8.
//
// Solidity: event SwapPtAndYt(address indexed caller, address indexed market, address indexed receiver, int256 netPtToAccount, int256 netYtToAccount)
func (_Pendle *PendleFilterer) WatchSwapPtAndYt(opts *bind.WatchOpts, sink chan<- *PendleSwapPtAndYt, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "SwapPtAndYt", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleSwapPtAndYt)
				if err := _Pendle.contract.UnpackLog(event, "SwapPtAndYt", log); err != nil {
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

// ParseSwapPtAndYt is a log parse operation binding the contract event 0xa4519acd6c251a3f533922c5aaf3fbae71546aad6c01f8241e23143519a67ac8.
//
// Solidity: event SwapPtAndYt(address indexed caller, address indexed market, address indexed receiver, int256 netPtToAccount, int256 netYtToAccount)
func (_Pendle *PendleFilterer) ParseSwapPtAndYt(log types.Log) (*PendleSwapPtAndYt, error) {
	event := new(PendleSwapPtAndYt)
	if err := _Pendle.contract.UnpackLog(event, "SwapPtAndYt", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleSwapYtAndSyIterator is returned from FilterSwapYtAndSy and is used to iterate over the raw logs and unpacked data for SwapYtAndSy events raised by the Pendle contract.
type PendleSwapYtAndSyIterator struct {
	Event *PendleSwapYtAndSy // Event containing the contract specifics and raw log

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
func (it *PendleSwapYtAndSyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleSwapYtAndSy)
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
		it.Event = new(PendleSwapYtAndSy)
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
func (it *PendleSwapYtAndSyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleSwapYtAndSyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleSwapYtAndSy represents a SwapYtAndSy event raised by the Pendle contract.
type PendleSwapYtAndSy struct {
	Caller         common.Address
	Market         common.Address
	Receiver       common.Address
	NetYtToAccount *big.Int
	NetSyToAccount *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterSwapYtAndSy is a free log retrieval operation binding the contract event 0x05499aba408f669fb848399c146fad5bd604d50b15566bdc19e81c40922fab8d.
//
// Solidity: event SwapYtAndSy(address indexed caller, address indexed market, address indexed receiver, int256 netYtToAccount, int256 netSyToAccount)
func (_Pendle *PendleFilterer) FilterSwapYtAndSy(opts *bind.FilterOpts, caller []common.Address, market []common.Address, receiver []common.Address) (*PendleSwapYtAndSyIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "SwapYtAndSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &PendleSwapYtAndSyIterator{contract: _Pendle.contract, event: "SwapYtAndSy", logs: logs, sub: sub}, nil
}

// WatchSwapYtAndSy is a free log subscription operation binding the contract event 0x05499aba408f669fb848399c146fad5bd604d50b15566bdc19e81c40922fab8d.
//
// Solidity: event SwapYtAndSy(address indexed caller, address indexed market, address indexed receiver, int256 netYtToAccount, int256 netSyToAccount)
func (_Pendle *PendleFilterer) WatchSwapYtAndSy(opts *bind.WatchOpts, sink chan<- *PendleSwapYtAndSy, caller []common.Address, market []common.Address, receiver []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "SwapYtAndSy", callerRule, marketRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleSwapYtAndSy)
				if err := _Pendle.contract.UnpackLog(event, "SwapYtAndSy", log); err != nil {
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

// ParseSwapYtAndSy is a log parse operation binding the contract event 0x05499aba408f669fb848399c146fad5bd604d50b15566bdc19e81c40922fab8d.
//
// Solidity: event SwapYtAndSy(address indexed caller, address indexed market, address indexed receiver, int256 netYtToAccount, int256 netSyToAccount)
func (_Pendle *PendleFilterer) ParseSwapYtAndSy(log types.Log) (*PendleSwapYtAndSy, error) {
	event := new(PendleSwapYtAndSy)
	if err := _Pendle.contract.UnpackLog(event, "SwapYtAndSy", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// PendleSwapYtAndTokenIterator is returned from FilterSwapYtAndToken and is used to iterate over the raw logs and unpacked data for SwapYtAndToken events raised by the Pendle contract.
type PendleSwapYtAndTokenIterator struct {
	Event *PendleSwapYtAndToken // Event containing the contract specifics and raw log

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
func (it *PendleSwapYtAndTokenIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(PendleSwapYtAndToken)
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
		it.Event = new(PendleSwapYtAndToken)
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
func (it *PendleSwapYtAndTokenIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *PendleSwapYtAndTokenIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// PendleSwapYtAndToken represents a SwapYtAndToken event raised by the Pendle contract.
type PendleSwapYtAndToken struct {
	Caller            common.Address
	Market            common.Address
	Token             common.Address
	Receiver          common.Address
	NetYtToAccount    *big.Int
	NetTokenToAccount *big.Int
	NetSyInterm       *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSwapYtAndToken is a free log retrieval operation binding the contract event 0xa3a2846538c60e47775faa60c6ae79b67dee6d97bb70e386ebbaf4c3a38e8b81.
//
// Solidity: event SwapYtAndToken(address indexed caller, address indexed market, address indexed token, address receiver, int256 netYtToAccount, int256 netTokenToAccount, uint256 netSyInterm)
func (_Pendle *PendleFilterer) FilterSwapYtAndToken(opts *bind.FilterOpts, caller []common.Address, market []common.Address, token []common.Address) (*PendleSwapYtAndTokenIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.FilterLogs(opts, "SwapYtAndToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &PendleSwapYtAndTokenIterator{contract: _Pendle.contract, event: "SwapYtAndToken", logs: logs, sub: sub}, nil
}

// WatchSwapYtAndToken is a free log subscription operation binding the contract event 0xa3a2846538c60e47775faa60c6ae79b67dee6d97bb70e386ebbaf4c3a38e8b81.
//
// Solidity: event SwapYtAndToken(address indexed caller, address indexed market, address indexed token, address receiver, int256 netYtToAccount, int256 netTokenToAccount, uint256 netSyInterm)
func (_Pendle *PendleFilterer) WatchSwapYtAndToken(opts *bind.WatchOpts, sink chan<- *PendleSwapYtAndToken, caller []common.Address, market []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var marketRule []interface{}
	for _, marketItem := range market {
		marketRule = append(marketRule, marketItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Pendle.contract.WatchLogs(opts, "SwapYtAndToken", callerRule, marketRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(PendleSwapYtAndToken)
				if err := _Pendle.contract.UnpackLog(event, "SwapYtAndToken", log); err != nil {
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

// ParseSwapYtAndToken is a log parse operation binding the contract event 0xa3a2846538c60e47775faa60c6ae79b67dee6d97bb70e386ebbaf4c3a38e8b81.
//
// Solidity: event SwapYtAndToken(address indexed caller, address indexed market, address indexed token, address receiver, int256 netYtToAccount, int256 netTokenToAccount, uint256 netSyInterm)
func (_Pendle *PendleFilterer) ParseSwapYtAndToken(log types.Log) (*PendleSwapYtAndToken, error) {
	event := new(PendleSwapYtAndToken)
	if err := _Pendle.contract.UnpackLog(event, "SwapYtAndToken", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
