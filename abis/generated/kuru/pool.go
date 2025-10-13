// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package kuru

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

// KuruExchangePoolMetaData contains all meta data concerning the KuruExchangePool contract.
var KuruExchangePoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AlreadyInitialized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InsufficientLiquidity\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidInitialization\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSpread\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"LengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketFeeError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"MarketStateError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NativeAssetInsufficient\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NativeAssetNotRequired\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NativeAssetTransferFail\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NewOwnerIsZeroAddress\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoHandoverRequest\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NotInitializing\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyOwnerAllowedError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OnlyVaultAllowed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OrderAlreadyFilledOrCancelled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PostOnlyError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"PriceError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ProvisionError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SizeError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"SlippageExceeded\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TickSizeError\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"TooMuchSizeFilled\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"Unauthorized\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UnauthorizedCallContext\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"UpgradeFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"WrongOrderTypeCancel\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint40\",\"name\":\"orderId\",\"type\":\"uint40\"},{\"indexed\":false,\"internalType\":\"uint40\",\"name\":\"flippedId\",\"type\":\"uint40\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint96\",\"name\":\"size\",\"type\":\"uint96\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"price\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"flippedPrice\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBuy\",\"type\":\"bool\"}],\"name\":\"FlipOrderCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint40\",\"name\":\"orderId\",\"type\":\"uint40\"},{\"indexed\":false,\"internalType\":\"uint96\",\"name\":\"size\",\"type\":\"uint96\"}],\"name\":\"FlipOrderUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint40[]\",\"name\":\"orderIds\",\"type\":\"uint40[]\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"FlipOrdersCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint40\",\"name\":\"orderId\",\"type\":\"uint40\"},{\"indexed\":false,\"internalType\":\"uint40\",\"name\":\"flippedId\",\"type\":\"uint40\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint96\",\"name\":\"size\",\"type\":\"uint96\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"price\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"flippedPrice\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBuy\",\"type\":\"bool\"}],\"name\":\"FlippedOrderCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"version\",\"type\":\"uint64\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint40\",\"name\":\"orderId\",\"type\":\"uint40\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint96\",\"name\":\"size\",\"type\":\"uint96\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"price\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBuy\",\"type\":\"bool\"}],\"name\":\"OrderCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint40[]\",\"name\":\"orderId\",\"type\":\"uint40[]\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"}],\"name\":\"OrdersCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"OwnershipHandoverCanceled\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"OwnershipHandoverRequested\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"oldOwner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"OwnershipTransferred\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint40\",\"name\":\"orderId\",\"type\":\"uint40\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"makerAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"isBuy\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"price\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint96\",\"name\":\"updatedSize\",\"type\":\"uint96\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"takerAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"txOrigin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint96\",\"name\":\"filledSize\",\"type\":\"uint96\"}],\"name\":\"Trade\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_price\",\"type\":\"uint32\"},{\"internalType\":\"uint96\",\"name\":\"size\",\"type\":\"uint96\"},{\"internalType\":\"bool\",\"name\":\"_postOnly\",\"type\":\"bool\"}],\"name\":\"addBuyOrder\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_price\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"_flippedPrice\",\"type\":\"uint32\"},{\"internalType\":\"uint96\",\"name\":\"_size\",\"type\":\"uint96\"},{\"internalType\":\"bool\",\"name\":\"_provisionOrRevert\",\"type\":\"bool\"}],\"name\":\"addFlipBuyOrder\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_price\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"_flippedPrice\",\"type\":\"uint32\"},{\"internalType\":\"uint96\",\"name\":\"_size\",\"type\":\"uint96\"},{\"internalType\":\"bool\",\"name\":\"_provisionOrRevert\",\"type\":\"bool\"}],\"name\":\"addFlipSellOrder\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_bidPrice\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"_askPrice\",\"type\":\"uint32\"},{\"internalType\":\"uint96\",\"name\":\"_bidSize\",\"type\":\"uint96\"},{\"internalType\":\"uint96\",\"name\":\"_askSize\",\"type\":\"uint96\"}],\"name\":\"addPairedLiquidity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"_price\",\"type\":\"uint32\"},{\"internalType\":\"uint96\",\"name\":\"size\",\"type\":\"uint96\"},{\"internalType\":\"bool\",\"name\":\"_postOnly\",\"type\":\"bool\"}],\"name\":\"addSellOrder\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"bidPrices\",\"type\":\"uint32[]\"},{\"internalType\":\"uint32[]\",\"name\":\"askPrices\",\"type\":\"uint32[]\"},{\"internalType\":\"uint96[]\",\"name\":\"bidSizes\",\"type\":\"uint96[]\"},{\"internalType\":\"uint96[]\",\"name\":\"askSizes\",\"type\":\"uint96[]\"}],\"name\":\"batchAddPairedLiquidity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint40[]\",\"name\":\"_orderIds\",\"type\":\"uint40[]\"}],\"name\":\"batchCancelFlipOrders\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint40[]\",\"name\":\"_orderIds\",\"type\":\"uint40[]\"}],\"name\":\"batchCancelOrders\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"prices\",\"type\":\"uint32[]\"},{\"internalType\":\"uint32[]\",\"name\":\"flipPrices\",\"type\":\"uint32[]\"},{\"internalType\":\"uint96[]\",\"name\":\"sizes\",\"type\":\"uint96[]\"},{\"internalType\":\"bool[]\",\"name\":\"isBuy\",\"type\":\"bool[]\"},{\"internalType\":\"bool\",\"name\":\"_provisionOrRevert\",\"type\":\"bool\"}],\"name\":\"batchProvisionLiquidity\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"buyPrices\",\"type\":\"uint32[]\"},{\"internalType\":\"uint96[]\",\"name\":\"buySizes\",\"type\":\"uint96[]\"},{\"internalType\":\"uint32[]\",\"name\":\"sellPrices\",\"type\":\"uint32[]\"},{\"internalType\":\"uint96[]\",\"name\":\"sellSizes\",\"type\":\"uint96[]\"},{\"internalType\":\"uint40[]\",\"name\":\"orderIdsToCancel\",\"type\":\"uint40[]\"},{\"internalType\":\"bool\",\"name\":\"postOnly\",\"type\":\"bool\"}],\"name\":\"batchUpdate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bestBidAsk\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"cancelOwnershipHandover\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"collectFees\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"completeOwnershipHandover\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getL2Book\",\"outputs\":[{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getMarketParams\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"},{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"},{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"},{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getVaultParams\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"},{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"},{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"},{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"},{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"},{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_owner\",\"type\":\"address\"},{\"internalType\":\"enumIOrderBook.OrderBookType\",\"name\":\"_type\",\"type\":\"uint8\"},{\"internalType\":\"address\",\"name\":\"_baseAssetAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_baseAssetDecimals\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_quoteAssetAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"_quoteAssetDecimals\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_marginAccountAddress\",\"type\":\"address\"},{\"internalType\":\"uint96\",\"name\":\"_sizePrecision\",\"type\":\"uint96\"},{\"internalType\":\"uint32\",\"name\":\"_pricePrecision\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"_tickSize\",\"type\":\"uint32\"},{\"internalType\":\"uint96\",\"name\":\"_minSize\",\"type\":\"uint96\"},{\"internalType\":\"uint96\",\"name\":\"_maxSize\",\"type\":\"uint96\"},{\"internalType\":\"uint256\",\"name\":\"_takerFeeBps\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_makerFeeBps\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_kuruAmmVault\",\"type\":\"address\"},{\"internalType\":\"uint96\",\"name\":\"_kuruAmmSpread\",\"type\":\"uint96\"},{\"internalType\":\"address\",\"name\":\"__trustedForwarder\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"forwarder\",\"type\":\"address\"}],\"name\":\"isTrustedForwarder\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"result\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"pendingOwner\",\"type\":\"address\"}],\"name\":\"ownershipHandoverExpiresAt\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"result\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint96\",\"name\":\"_quoteSize\",\"type\":\"uint96\"},{\"internalType\":\"uint256\",\"name\":\"_minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_isMargin\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"_isFillOrKill\",\"type\":\"bool\"}],\"name\":\"placeAndExecuteMarketBuy\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint96\",\"name\":\"_size\",\"type\":\"uint96\"},{\"internalType\":\"uint256\",\"name\":\"_minAmountOut\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"_isMargin\",\"type\":\"bool\"},{\"internalType\":\"bool\",\"name\":\"_isFillOrKill\",\"type\":\"bool\"}],\"name\":\"placeAndExecuteMarketSell\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"_prices\",\"type\":\"uint32[]\"},{\"internalType\":\"uint96[]\",\"name\":\"_sizes\",\"type\":\"uint96[]\"},{\"internalType\":\"bool\",\"name\":\"_postOnly\",\"type\":\"bool\"}],\"name\":\"placeMultipleBuyOrders\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"_prices\",\"type\":\"uint32[]\"},{\"internalType\":\"uint96[]\",\"name\":\"_sizes\",\"type\":\"uint96[]\"},{\"internalType\":\"bool\",\"name\":\"_postOnly\",\"type\":\"bool\"}],\"name\":\"placeMultipleSellOrders\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"renounceOwnership\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"requestOwnershipHandover\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"s_buyPricePoints\",\"outputs\":[{\"internalType\":\"uint40\",\"name\":\"head\",\"type\":\"uint40\"},{\"internalType\":\"uint40\",\"name\":\"tail\",\"type\":\"uint40\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"s_buyTree\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"level0\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"s_orderIdCounter\",\"outputs\":[{\"internalType\":\"uint40\",\"name\":\"\",\"type\":\"uint40\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint40\",\"name\":\"\",\"type\":\"uint40\"}],\"name\":\"s_orders\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"ownerAddress\",\"type\":\"address\"},{\"internalType\":\"uint96\",\"name\":\"size\",\"type\":\"uint96\"},{\"internalType\":\"uint40\",\"name\":\"prev\",\"type\":\"uint40\"},{\"internalType\":\"uint40\",\"name\":\"next\",\"type\":\"uint40\"},{\"internalType\":\"uint40\",\"name\":\"flippedId\",\"type\":\"uint40\"},{\"internalType\":\"uint32\",\"name\":\"price\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"flippedPrice\",\"type\":\"uint32\"},{\"internalType\":\"bool\",\"name\":\"isBuy\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"s_sellPricePoints\",\"outputs\":[{\"internalType\":\"uint40\",\"name\":\"head\",\"type\":\"uint40\"},{\"internalType\":\"uint40\",\"name\":\"tail\",\"type\":\"uint40\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"s_sellTree\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"level0\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_state\",\"type\":\"bool\"}],\"name\":\"toggleMarkets\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"transferOwnership\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint96\",\"name\":\"_vaultAskOrderSize\",\"type\":\"uint96\"},{\"internalType\":\"uint96\",\"name\":\"_vaultBidOrderSize\",\"type\":\"uint96\"},{\"internalType\":\"uint256\",\"name\":\"_askPrice\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"_bidPrice\",\"type\":\"uint256\"}],\"name\":\"updateVaultOrdSz\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vaultAskOrderSize\",\"outputs\":[{\"internalType\":\"uint96\",\"name\":\"\",\"type\":\"uint96\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"vaultBestAsk\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// KuruExchangePoolABI is the input ABI used to generate the binding from.
// Deprecated: Use KuruExchangePoolMetaData.ABI instead.
var KuruExchangePoolABI = KuruExchangePoolMetaData.ABI

// KuruExchangePool is an auto generated Go binding around an Ethereum contract.
type KuruExchangePool struct {
	KuruExchangePoolCaller     // Read-only binding to the contract
	KuruExchangePoolTransactor // Write-only binding to the contract
	KuruExchangePoolFilterer   // Log filterer for contract events
}

// KuruExchangePoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type KuruExchangePoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KuruExchangePoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type KuruExchangePoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KuruExchangePoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type KuruExchangePoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// KuruExchangePoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type KuruExchangePoolSession struct {
	Contract     *KuruExchangePool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// KuruExchangePoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type KuruExchangePoolCallerSession struct {
	Contract *KuruExchangePoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// KuruExchangePoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type KuruExchangePoolTransactorSession struct {
	Contract     *KuruExchangePoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// KuruExchangePoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type KuruExchangePoolRaw struct {
	Contract *KuruExchangePool // Generic contract binding to access the raw methods on
}

// KuruExchangePoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type KuruExchangePoolCallerRaw struct {
	Contract *KuruExchangePoolCaller // Generic read-only contract binding to access the raw methods on
}

// KuruExchangePoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type KuruExchangePoolTransactorRaw struct {
	Contract *KuruExchangePoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewKuruExchangePool creates a new instance of KuruExchangePool, bound to a specific deployed contract.
func NewKuruExchangePool(address common.Address, backend bind.ContractBackend) (*KuruExchangePool, error) {
	contract, err := bindKuruExchangePool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &KuruExchangePool{KuruExchangePoolCaller: KuruExchangePoolCaller{contract: contract}, KuruExchangePoolTransactor: KuruExchangePoolTransactor{contract: contract}, KuruExchangePoolFilterer: KuruExchangePoolFilterer{contract: contract}}, nil
}

// NewKuruExchangePoolCaller creates a new read-only instance of KuruExchangePool, bound to a specific deployed contract.
func NewKuruExchangePoolCaller(address common.Address, caller bind.ContractCaller) (*KuruExchangePoolCaller, error) {
	contract, err := bindKuruExchangePool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolCaller{contract: contract}, nil
}

// NewKuruExchangePoolTransactor creates a new write-only instance of KuruExchangePool, bound to a specific deployed contract.
func NewKuruExchangePoolTransactor(address common.Address, transactor bind.ContractTransactor) (*KuruExchangePoolTransactor, error) {
	contract, err := bindKuruExchangePool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolTransactor{contract: contract}, nil
}

// NewKuruExchangePoolFilterer creates a new log filterer instance of KuruExchangePool, bound to a specific deployed contract.
func NewKuruExchangePoolFilterer(address common.Address, filterer bind.ContractFilterer) (*KuruExchangePoolFilterer, error) {
	contract, err := bindKuruExchangePool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolFilterer{contract: contract}, nil
}

// bindKuruExchangePool binds a generic wrapper to an already deployed contract.
func bindKuruExchangePool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := KuruExchangePoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KuruExchangePool *KuruExchangePoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KuruExchangePool.Contract.KuruExchangePoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KuruExchangePool *KuruExchangePoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.KuruExchangePoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KuruExchangePool *KuruExchangePoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.KuruExchangePoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_KuruExchangePool *KuruExchangePoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _KuruExchangePool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_KuruExchangePool *KuruExchangePoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_KuruExchangePool *KuruExchangePoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.contract.Transact(opts, method, params...)
}

// BestBidAsk is a free data retrieval call binding the contract method 0xb4de8b70.
//
// Solidity: function bestBidAsk() view returns(uint256, uint256)
func (_KuruExchangePool *KuruExchangePoolCaller) BestBidAsk(opts *bind.CallOpts) (*big.Int, *big.Int, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "bestBidAsk")

	if err != nil {
		return *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return out0, out1, err

}

// BestBidAsk is a free data retrieval call binding the contract method 0xb4de8b70.
//
// Solidity: function bestBidAsk() view returns(uint256, uint256)
func (_KuruExchangePool *KuruExchangePoolSession) BestBidAsk() (*big.Int, *big.Int, error) {
	return _KuruExchangePool.Contract.BestBidAsk(&_KuruExchangePool.CallOpts)
}

// BestBidAsk is a free data retrieval call binding the contract method 0xb4de8b70.
//
// Solidity: function bestBidAsk() view returns(uint256, uint256)
func (_KuruExchangePool *KuruExchangePoolCallerSession) BestBidAsk() (*big.Int, *big.Int, error) {
	return _KuruExchangePool.Contract.BestBidAsk(&_KuruExchangePool.CallOpts)
}

// GetL2Book is a free data retrieval call binding the contract method 0x46fdfbb1.
//
// Solidity: function getL2Book() view returns(bytes)
func (_KuruExchangePool *KuruExchangePoolCaller) GetL2Book(opts *bind.CallOpts) ([]byte, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "getL2Book")

	if err != nil {
		return *new([]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([]byte)).(*[]byte)

	return out0, err

}

// GetL2Book is a free data retrieval call binding the contract method 0x46fdfbb1.
//
// Solidity: function getL2Book() view returns(bytes)
func (_KuruExchangePool *KuruExchangePoolSession) GetL2Book() ([]byte, error) {
	return _KuruExchangePool.Contract.GetL2Book(&_KuruExchangePool.CallOpts)
}

// GetL2Book is a free data retrieval call binding the contract method 0x46fdfbb1.
//
// Solidity: function getL2Book() view returns(bytes)
func (_KuruExchangePool *KuruExchangePoolCallerSession) GetL2Book() ([]byte, error) {
	return _KuruExchangePool.Contract.GetL2Book(&_KuruExchangePool.CallOpts)
}

// GetMarketParams is a free data retrieval call binding the contract method 0x90c9427c.
//
// Solidity: function getMarketParams() view returns(uint32, uint96, address, uint256, address, uint256, uint32, uint96, uint96, uint256, uint256)
func (_KuruExchangePool *KuruExchangePoolCaller) GetMarketParams(opts *bind.CallOpts) (uint32, *big.Int, common.Address, *big.Int, common.Address, *big.Int, uint32, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "getMarketParams")

	if err != nil {
		return *new(uint32), *new(*big.Int), *new(common.Address), *new(*big.Int), *new(common.Address), *new(*big.Int), *new(uint32), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	out4 := *abi.ConvertType(out[4], new(common.Address)).(*common.Address)
	out5 := *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	out6 := *abi.ConvertType(out[6], new(uint32)).(*uint32)
	out7 := *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)
	out8 := *abi.ConvertType(out[8], new(*big.Int)).(**big.Int)
	out9 := *abi.ConvertType(out[9], new(*big.Int)).(**big.Int)
	out10 := *abi.ConvertType(out[10], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, out4, out5, out6, out7, out8, out9, out10, err

}

// GetMarketParams is a free data retrieval call binding the contract method 0x90c9427c.
//
// Solidity: function getMarketParams() view returns(uint32, uint96, address, uint256, address, uint256, uint32, uint96, uint96, uint256, uint256)
func (_KuruExchangePool *KuruExchangePoolSession) GetMarketParams() (uint32, *big.Int, common.Address, *big.Int, common.Address, *big.Int, uint32, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _KuruExchangePool.Contract.GetMarketParams(&_KuruExchangePool.CallOpts)
}

// GetMarketParams is a free data retrieval call binding the contract method 0x90c9427c.
//
// Solidity: function getMarketParams() view returns(uint32, uint96, address, uint256, address, uint256, uint32, uint96, uint96, uint256, uint256)
func (_KuruExchangePool *KuruExchangePoolCallerSession) GetMarketParams() (uint32, *big.Int, common.Address, *big.Int, common.Address, *big.Int, uint32, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _KuruExchangePool.Contract.GetMarketParams(&_KuruExchangePool.CallOpts)
}

// GetVaultParams is a free data retrieval call binding the contract method 0x88bb4f60.
//
// Solidity: function getVaultParams() view returns(address, uint256, uint96, uint256, uint96, uint96, uint96, uint96)
func (_KuruExchangePool *KuruExchangePoolCaller) GetVaultParams(opts *bind.CallOpts) (common.Address, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "getVaultParams")

	if err != nil {
		return *new(common.Address), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	out1 := *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	out2 := *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	out3 := *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	out4 := *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	out5 := *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)
	out6 := *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	out7 := *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)

	return out0, out1, out2, out3, out4, out5, out6, out7, err

}

// GetVaultParams is a free data retrieval call binding the contract method 0x88bb4f60.
//
// Solidity: function getVaultParams() view returns(address, uint256, uint96, uint256, uint96, uint96, uint96, uint96)
func (_KuruExchangePool *KuruExchangePoolSession) GetVaultParams() (common.Address, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _KuruExchangePool.Contract.GetVaultParams(&_KuruExchangePool.CallOpts)
}

// GetVaultParams is a free data retrieval call binding the contract method 0x88bb4f60.
//
// Solidity: function getVaultParams() view returns(address, uint256, uint96, uint256, uint96, uint96, uint96, uint96)
func (_KuruExchangePool *KuruExchangePoolCallerSession) GetVaultParams() (common.Address, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, *big.Int, error) {
	return _KuruExchangePool.Contract.GetVaultParams(&_KuruExchangePool.CallOpts)
}

// IsTrustedForwarder is a free data retrieval call binding the contract method 0x572b6c05.
//
// Solidity: function isTrustedForwarder(address forwarder) view returns(bool)
func (_KuruExchangePool *KuruExchangePoolCaller) IsTrustedForwarder(opts *bind.CallOpts, forwarder common.Address) (bool, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "isTrustedForwarder", forwarder)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsTrustedForwarder is a free data retrieval call binding the contract method 0x572b6c05.
//
// Solidity: function isTrustedForwarder(address forwarder) view returns(bool)
func (_KuruExchangePool *KuruExchangePoolSession) IsTrustedForwarder(forwarder common.Address) (bool, error) {
	return _KuruExchangePool.Contract.IsTrustedForwarder(&_KuruExchangePool.CallOpts, forwarder)
}

// IsTrustedForwarder is a free data retrieval call binding the contract method 0x572b6c05.
//
// Solidity: function isTrustedForwarder(address forwarder) view returns(bool)
func (_KuruExchangePool *KuruExchangePoolCallerSession) IsTrustedForwarder(forwarder common.Address) (bool, error) {
	return _KuruExchangePool.Contract.IsTrustedForwarder(&_KuruExchangePool.CallOpts, forwarder)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address result)
func (_KuruExchangePool *KuruExchangePoolCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address result)
func (_KuruExchangePool *KuruExchangePoolSession) Owner() (common.Address, error) {
	return _KuruExchangePool.Contract.Owner(&_KuruExchangePool.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address result)
func (_KuruExchangePool *KuruExchangePoolCallerSession) Owner() (common.Address, error) {
	return _KuruExchangePool.Contract.Owner(&_KuruExchangePool.CallOpts)
}

// OwnershipHandoverExpiresAt is a free data retrieval call binding the contract method 0xfee81cf4.
//
// Solidity: function ownershipHandoverExpiresAt(address pendingOwner) view returns(uint256 result)
func (_KuruExchangePool *KuruExchangePoolCaller) OwnershipHandoverExpiresAt(opts *bind.CallOpts, pendingOwner common.Address) (*big.Int, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "ownershipHandoverExpiresAt", pendingOwner)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OwnershipHandoverExpiresAt is a free data retrieval call binding the contract method 0xfee81cf4.
//
// Solidity: function ownershipHandoverExpiresAt(address pendingOwner) view returns(uint256 result)
func (_KuruExchangePool *KuruExchangePoolSession) OwnershipHandoverExpiresAt(pendingOwner common.Address) (*big.Int, error) {
	return _KuruExchangePool.Contract.OwnershipHandoverExpiresAt(&_KuruExchangePool.CallOpts, pendingOwner)
}

// OwnershipHandoverExpiresAt is a free data retrieval call binding the contract method 0xfee81cf4.
//
// Solidity: function ownershipHandoverExpiresAt(address pendingOwner) view returns(uint256 result)
func (_KuruExchangePool *KuruExchangePoolCallerSession) OwnershipHandoverExpiresAt(pendingOwner common.Address) (*big.Int, error) {
	return _KuruExchangePool.Contract.OwnershipHandoverExpiresAt(&_KuruExchangePool.CallOpts, pendingOwner)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_KuruExchangePool *KuruExchangePoolCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_KuruExchangePool *KuruExchangePoolSession) ProxiableUUID() ([32]byte, error) {
	return _KuruExchangePool.Contract.ProxiableUUID(&_KuruExchangePool.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_KuruExchangePool *KuruExchangePoolCallerSession) ProxiableUUID() ([32]byte, error) {
	return _KuruExchangePool.Contract.ProxiableUUID(&_KuruExchangePool.CallOpts)
}

// SBuyPricePoints is a free data retrieval call binding the contract method 0xe6d29b51.
//
// Solidity: function s_buyPricePoints(uint256 ) view returns(uint40 head, uint40 tail)
func (_KuruExchangePool *KuruExchangePoolCaller) SBuyPricePoints(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Head *big.Int
	Tail *big.Int
}, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "s_buyPricePoints", arg0)

	outstruct := new(struct {
		Head *big.Int
		Tail *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Head = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Tail = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// SBuyPricePoints is a free data retrieval call binding the contract method 0xe6d29b51.
//
// Solidity: function s_buyPricePoints(uint256 ) view returns(uint40 head, uint40 tail)
func (_KuruExchangePool *KuruExchangePoolSession) SBuyPricePoints(arg0 *big.Int) (struct {
	Head *big.Int
	Tail *big.Int
}, error) {
	return _KuruExchangePool.Contract.SBuyPricePoints(&_KuruExchangePool.CallOpts, arg0)
}

// SBuyPricePoints is a free data retrieval call binding the contract method 0xe6d29b51.
//
// Solidity: function s_buyPricePoints(uint256 ) view returns(uint40 head, uint40 tail)
func (_KuruExchangePool *KuruExchangePoolCallerSession) SBuyPricePoints(arg0 *big.Int) (struct {
	Head *big.Int
	Tail *big.Int
}, error) {
	return _KuruExchangePool.Contract.SBuyPricePoints(&_KuruExchangePool.CallOpts, arg0)
}

// SBuyTree is a free data retrieval call binding the contract method 0xbadc92d1.
//
// Solidity: function s_buyTree() view returns(bytes32 level0)
func (_KuruExchangePool *KuruExchangePoolCaller) SBuyTree(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "s_buyTree")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SBuyTree is a free data retrieval call binding the contract method 0xbadc92d1.
//
// Solidity: function s_buyTree() view returns(bytes32 level0)
func (_KuruExchangePool *KuruExchangePoolSession) SBuyTree() ([32]byte, error) {
	return _KuruExchangePool.Contract.SBuyTree(&_KuruExchangePool.CallOpts)
}

// SBuyTree is a free data retrieval call binding the contract method 0xbadc92d1.
//
// Solidity: function s_buyTree() view returns(bytes32 level0)
func (_KuruExchangePool *KuruExchangePoolCallerSession) SBuyTree() ([32]byte, error) {
	return _KuruExchangePool.Contract.SBuyTree(&_KuruExchangePool.CallOpts)
}

// SOrderIdCounter is a free data retrieval call binding the contract method 0x2bf1360e.
//
// Solidity: function s_orderIdCounter() view returns(uint40)
func (_KuruExchangePool *KuruExchangePoolCaller) SOrderIdCounter(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "s_orderIdCounter")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SOrderIdCounter is a free data retrieval call binding the contract method 0x2bf1360e.
//
// Solidity: function s_orderIdCounter() view returns(uint40)
func (_KuruExchangePool *KuruExchangePoolSession) SOrderIdCounter() (*big.Int, error) {
	return _KuruExchangePool.Contract.SOrderIdCounter(&_KuruExchangePool.CallOpts)
}

// SOrderIdCounter is a free data retrieval call binding the contract method 0x2bf1360e.
//
// Solidity: function s_orderIdCounter() view returns(uint40)
func (_KuruExchangePool *KuruExchangePoolCallerSession) SOrderIdCounter() (*big.Int, error) {
	return _KuruExchangePool.Contract.SOrderIdCounter(&_KuruExchangePool.CallOpts)
}

// SOrders is a free data retrieval call binding the contract method 0x1c0d9c22.
//
// Solidity: function s_orders(uint40 ) view returns(address ownerAddress, uint96 size, uint40 prev, uint40 next, uint40 flippedId, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolCaller) SOrders(opts *bind.CallOpts, arg0 *big.Int) (struct {
	OwnerAddress common.Address
	Size         *big.Int
	Prev         *big.Int
	Next         *big.Int
	FlippedId    *big.Int
	Price        uint32
	FlippedPrice uint32
	IsBuy        bool
}, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "s_orders", arg0)

	outstruct := new(struct {
		OwnerAddress common.Address
		Size         *big.Int
		Prev         *big.Int
		Next         *big.Int
		FlippedId    *big.Int
		Price        uint32
		FlippedPrice uint32
		IsBuy        bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.OwnerAddress = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.Size = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Prev = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Next = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.FlippedId = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.Price = *abi.ConvertType(out[5], new(uint32)).(*uint32)
	outstruct.FlippedPrice = *abi.ConvertType(out[6], new(uint32)).(*uint32)
	outstruct.IsBuy = *abi.ConvertType(out[7], new(bool)).(*bool)

	return *outstruct, err

}

// SOrders is a free data retrieval call binding the contract method 0x1c0d9c22.
//
// Solidity: function s_orders(uint40 ) view returns(address ownerAddress, uint96 size, uint40 prev, uint40 next, uint40 flippedId, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolSession) SOrders(arg0 *big.Int) (struct {
	OwnerAddress common.Address
	Size         *big.Int
	Prev         *big.Int
	Next         *big.Int
	FlippedId    *big.Int
	Price        uint32
	FlippedPrice uint32
	IsBuy        bool
}, error) {
	return _KuruExchangePool.Contract.SOrders(&_KuruExchangePool.CallOpts, arg0)
}

// SOrders is a free data retrieval call binding the contract method 0x1c0d9c22.
//
// Solidity: function s_orders(uint40 ) view returns(address ownerAddress, uint96 size, uint40 prev, uint40 next, uint40 flippedId, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolCallerSession) SOrders(arg0 *big.Int) (struct {
	OwnerAddress common.Address
	Size         *big.Int
	Prev         *big.Int
	Next         *big.Int
	FlippedId    *big.Int
	Price        uint32
	FlippedPrice uint32
	IsBuy        bool
}, error) {
	return _KuruExchangePool.Contract.SOrders(&_KuruExchangePool.CallOpts, arg0)
}

// SSellPricePoints is a free data retrieval call binding the contract method 0x0e2e2ffe.
//
// Solidity: function s_sellPricePoints(uint256 ) view returns(uint40 head, uint40 tail)
func (_KuruExchangePool *KuruExchangePoolCaller) SSellPricePoints(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Head *big.Int
	Tail *big.Int
}, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "s_sellPricePoints", arg0)

	outstruct := new(struct {
		Head *big.Int
		Tail *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Head = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.Tail = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// SSellPricePoints is a free data retrieval call binding the contract method 0x0e2e2ffe.
//
// Solidity: function s_sellPricePoints(uint256 ) view returns(uint40 head, uint40 tail)
func (_KuruExchangePool *KuruExchangePoolSession) SSellPricePoints(arg0 *big.Int) (struct {
	Head *big.Int
	Tail *big.Int
}, error) {
	return _KuruExchangePool.Contract.SSellPricePoints(&_KuruExchangePool.CallOpts, arg0)
}

// SSellPricePoints is a free data retrieval call binding the contract method 0x0e2e2ffe.
//
// Solidity: function s_sellPricePoints(uint256 ) view returns(uint40 head, uint40 tail)
func (_KuruExchangePool *KuruExchangePoolCallerSession) SSellPricePoints(arg0 *big.Int) (struct {
	Head *big.Int
	Tail *big.Int
}, error) {
	return _KuruExchangePool.Contract.SSellPricePoints(&_KuruExchangePool.CallOpts, arg0)
}

// SSellTree is a free data retrieval call binding the contract method 0x02b90c65.
//
// Solidity: function s_sellTree() view returns(bytes32 level0)
func (_KuruExchangePool *KuruExchangePoolCaller) SSellTree(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "s_sellTree")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SSellTree is a free data retrieval call binding the contract method 0x02b90c65.
//
// Solidity: function s_sellTree() view returns(bytes32 level0)
func (_KuruExchangePool *KuruExchangePoolSession) SSellTree() ([32]byte, error) {
	return _KuruExchangePool.Contract.SSellTree(&_KuruExchangePool.CallOpts)
}

// SSellTree is a free data retrieval call binding the contract method 0x02b90c65.
//
// Solidity: function s_sellTree() view returns(bytes32 level0)
func (_KuruExchangePool *KuruExchangePoolCallerSession) SSellTree() ([32]byte, error) {
	return _KuruExchangePool.Contract.SSellTree(&_KuruExchangePool.CallOpts)
}

// VaultAskOrderSize is a free data retrieval call binding the contract method 0x51130ac6.
//
// Solidity: function vaultAskOrderSize() view returns(uint96)
func (_KuruExchangePool *KuruExchangePoolCaller) VaultAskOrderSize(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "vaultAskOrderSize")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// VaultAskOrderSize is a free data retrieval call binding the contract method 0x51130ac6.
//
// Solidity: function vaultAskOrderSize() view returns(uint96)
func (_KuruExchangePool *KuruExchangePoolSession) VaultAskOrderSize() (*big.Int, error) {
	return _KuruExchangePool.Contract.VaultAskOrderSize(&_KuruExchangePool.CallOpts)
}

// VaultAskOrderSize is a free data retrieval call binding the contract method 0x51130ac6.
//
// Solidity: function vaultAskOrderSize() view returns(uint96)
func (_KuruExchangePool *KuruExchangePoolCallerSession) VaultAskOrderSize() (*big.Int, error) {
	return _KuruExchangePool.Contract.VaultAskOrderSize(&_KuruExchangePool.CallOpts)
}

// VaultBestAsk is a free data retrieval call binding the contract method 0x474b848c.
//
// Solidity: function vaultBestAsk() view returns(uint256)
func (_KuruExchangePool *KuruExchangePoolCaller) VaultBestAsk(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _KuruExchangePool.contract.Call(opts, &out, "vaultBestAsk")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// VaultBestAsk is a free data retrieval call binding the contract method 0x474b848c.
//
// Solidity: function vaultBestAsk() view returns(uint256)
func (_KuruExchangePool *KuruExchangePoolSession) VaultBestAsk() (*big.Int, error) {
	return _KuruExchangePool.Contract.VaultBestAsk(&_KuruExchangePool.CallOpts)
}

// VaultBestAsk is a free data retrieval call binding the contract method 0x474b848c.
//
// Solidity: function vaultBestAsk() view returns(uint256)
func (_KuruExchangePool *KuruExchangePoolCallerSession) VaultBestAsk() (*big.Int, error) {
	return _KuruExchangePool.Contract.VaultBestAsk(&_KuruExchangePool.CallOpts)
}

// AddBuyOrder is a paid mutator transaction binding the contract method 0xa09e9040.
//
// Solidity: function addBuyOrder(uint32 _price, uint96 size, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) AddBuyOrder(opts *bind.TransactOpts, _price uint32, size *big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "addBuyOrder", _price, size, _postOnly)
}

// AddBuyOrder is a paid mutator transaction binding the contract method 0xa09e9040.
//
// Solidity: function addBuyOrder(uint32 _price, uint96 size, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolSession) AddBuyOrder(_price uint32, size *big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddBuyOrder(&_KuruExchangePool.TransactOpts, _price, size, _postOnly)
}

// AddBuyOrder is a paid mutator transaction binding the contract method 0xa09e9040.
//
// Solidity: function addBuyOrder(uint32 _price, uint96 size, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) AddBuyOrder(_price uint32, size *big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddBuyOrder(&_KuruExchangePool.TransactOpts, _price, size, _postOnly)
}

// AddFlipBuyOrder is a paid mutator transaction binding the contract method 0x4792b6ea.
//
// Solidity: function addFlipBuyOrder(uint32 _price, uint32 _flippedPrice, uint96 _size, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) AddFlipBuyOrder(opts *bind.TransactOpts, _price uint32, _flippedPrice uint32, _size *big.Int, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "addFlipBuyOrder", _price, _flippedPrice, _size, _provisionOrRevert)
}

// AddFlipBuyOrder is a paid mutator transaction binding the contract method 0x4792b6ea.
//
// Solidity: function addFlipBuyOrder(uint32 _price, uint32 _flippedPrice, uint96 _size, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolSession) AddFlipBuyOrder(_price uint32, _flippedPrice uint32, _size *big.Int, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddFlipBuyOrder(&_KuruExchangePool.TransactOpts, _price, _flippedPrice, _size, _provisionOrRevert)
}

// AddFlipBuyOrder is a paid mutator transaction binding the contract method 0x4792b6ea.
//
// Solidity: function addFlipBuyOrder(uint32 _price, uint32 _flippedPrice, uint96 _size, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) AddFlipBuyOrder(_price uint32, _flippedPrice uint32, _size *big.Int, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddFlipBuyOrder(&_KuruExchangePool.TransactOpts, _price, _flippedPrice, _size, _provisionOrRevert)
}

// AddFlipSellOrder is a paid mutator transaction binding the contract method 0x6d1016b0.
//
// Solidity: function addFlipSellOrder(uint32 _price, uint32 _flippedPrice, uint96 _size, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) AddFlipSellOrder(opts *bind.TransactOpts, _price uint32, _flippedPrice uint32, _size *big.Int, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "addFlipSellOrder", _price, _flippedPrice, _size, _provisionOrRevert)
}

// AddFlipSellOrder is a paid mutator transaction binding the contract method 0x6d1016b0.
//
// Solidity: function addFlipSellOrder(uint32 _price, uint32 _flippedPrice, uint96 _size, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolSession) AddFlipSellOrder(_price uint32, _flippedPrice uint32, _size *big.Int, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddFlipSellOrder(&_KuruExchangePool.TransactOpts, _price, _flippedPrice, _size, _provisionOrRevert)
}

// AddFlipSellOrder is a paid mutator transaction binding the contract method 0x6d1016b0.
//
// Solidity: function addFlipSellOrder(uint32 _price, uint32 _flippedPrice, uint96 _size, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) AddFlipSellOrder(_price uint32, _flippedPrice uint32, _size *big.Int, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddFlipSellOrder(&_KuruExchangePool.TransactOpts, _price, _flippedPrice, _size, _provisionOrRevert)
}

// AddPairedLiquidity is a paid mutator transaction binding the contract method 0x2e2822b7.
//
// Solidity: function addPairedLiquidity(uint32 _bidPrice, uint32 _askPrice, uint96 _bidSize, uint96 _askSize) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) AddPairedLiquidity(opts *bind.TransactOpts, _bidPrice uint32, _askPrice uint32, _bidSize *big.Int, _askSize *big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "addPairedLiquidity", _bidPrice, _askPrice, _bidSize, _askSize)
}

// AddPairedLiquidity is a paid mutator transaction binding the contract method 0x2e2822b7.
//
// Solidity: function addPairedLiquidity(uint32 _bidPrice, uint32 _askPrice, uint96 _bidSize, uint96 _askSize) returns()
func (_KuruExchangePool *KuruExchangePoolSession) AddPairedLiquidity(_bidPrice uint32, _askPrice uint32, _bidSize *big.Int, _askSize *big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddPairedLiquidity(&_KuruExchangePool.TransactOpts, _bidPrice, _askPrice, _bidSize, _askSize)
}

// AddPairedLiquidity is a paid mutator transaction binding the contract method 0x2e2822b7.
//
// Solidity: function addPairedLiquidity(uint32 _bidPrice, uint32 _askPrice, uint96 _bidSize, uint96 _askSize) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) AddPairedLiquidity(_bidPrice uint32, _askPrice uint32, _bidSize *big.Int, _askSize *big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddPairedLiquidity(&_KuruExchangePool.TransactOpts, _bidPrice, _askPrice, _bidSize, _askSize)
}

// AddSellOrder is a paid mutator transaction binding the contract method 0x40e79b1b.
//
// Solidity: function addSellOrder(uint32 _price, uint96 size, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) AddSellOrder(opts *bind.TransactOpts, _price uint32, size *big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "addSellOrder", _price, size, _postOnly)
}

// AddSellOrder is a paid mutator transaction binding the contract method 0x40e79b1b.
//
// Solidity: function addSellOrder(uint32 _price, uint96 size, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolSession) AddSellOrder(_price uint32, size *big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddSellOrder(&_KuruExchangePool.TransactOpts, _price, size, _postOnly)
}

// AddSellOrder is a paid mutator transaction binding the contract method 0x40e79b1b.
//
// Solidity: function addSellOrder(uint32 _price, uint96 size, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) AddSellOrder(_price uint32, size *big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.AddSellOrder(&_KuruExchangePool.TransactOpts, _price, size, _postOnly)
}

// BatchAddPairedLiquidity is a paid mutator transaction binding the contract method 0x2819fc0d.
//
// Solidity: function batchAddPairedLiquidity(uint32[] bidPrices, uint32[] askPrices, uint96[] bidSizes, uint96[] askSizes) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) BatchAddPairedLiquidity(opts *bind.TransactOpts, bidPrices []uint32, askPrices []uint32, bidSizes []*big.Int, askSizes []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "batchAddPairedLiquidity", bidPrices, askPrices, bidSizes, askSizes)
}

// BatchAddPairedLiquidity is a paid mutator transaction binding the contract method 0x2819fc0d.
//
// Solidity: function batchAddPairedLiquidity(uint32[] bidPrices, uint32[] askPrices, uint96[] bidSizes, uint96[] askSizes) returns()
func (_KuruExchangePool *KuruExchangePoolSession) BatchAddPairedLiquidity(bidPrices []uint32, askPrices []uint32, bidSizes []*big.Int, askSizes []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchAddPairedLiquidity(&_KuruExchangePool.TransactOpts, bidPrices, askPrices, bidSizes, askSizes)
}

// BatchAddPairedLiquidity is a paid mutator transaction binding the contract method 0x2819fc0d.
//
// Solidity: function batchAddPairedLiquidity(uint32[] bidPrices, uint32[] askPrices, uint96[] bidSizes, uint96[] askSizes) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) BatchAddPairedLiquidity(bidPrices []uint32, askPrices []uint32, bidSizes []*big.Int, askSizes []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchAddPairedLiquidity(&_KuruExchangePool.TransactOpts, bidPrices, askPrices, bidSizes, askSizes)
}

// BatchCancelFlipOrders is a paid mutator transaction binding the contract method 0xba42d8bd.
//
// Solidity: function batchCancelFlipOrders(uint40[] _orderIds) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) BatchCancelFlipOrders(opts *bind.TransactOpts, _orderIds []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "batchCancelFlipOrders", _orderIds)
}

// BatchCancelFlipOrders is a paid mutator transaction binding the contract method 0xba42d8bd.
//
// Solidity: function batchCancelFlipOrders(uint40[] _orderIds) returns()
func (_KuruExchangePool *KuruExchangePoolSession) BatchCancelFlipOrders(_orderIds []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchCancelFlipOrders(&_KuruExchangePool.TransactOpts, _orderIds)
}

// BatchCancelFlipOrders is a paid mutator transaction binding the contract method 0xba42d8bd.
//
// Solidity: function batchCancelFlipOrders(uint40[] _orderIds) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) BatchCancelFlipOrders(_orderIds []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchCancelFlipOrders(&_KuruExchangePool.TransactOpts, _orderIds)
}

// BatchCancelOrders is a paid mutator transaction binding the contract method 0x23afbff3.
//
// Solidity: function batchCancelOrders(uint40[] _orderIds) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) BatchCancelOrders(opts *bind.TransactOpts, _orderIds []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "batchCancelOrders", _orderIds)
}

// BatchCancelOrders is a paid mutator transaction binding the contract method 0x23afbff3.
//
// Solidity: function batchCancelOrders(uint40[] _orderIds) returns()
func (_KuruExchangePool *KuruExchangePoolSession) BatchCancelOrders(_orderIds []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchCancelOrders(&_KuruExchangePool.TransactOpts, _orderIds)
}

// BatchCancelOrders is a paid mutator transaction binding the contract method 0x23afbff3.
//
// Solidity: function batchCancelOrders(uint40[] _orderIds) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) BatchCancelOrders(_orderIds []*big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchCancelOrders(&_KuruExchangePool.TransactOpts, _orderIds)
}

// BatchProvisionLiquidity is a paid mutator transaction binding the contract method 0xcca97a3c.
//
// Solidity: function batchProvisionLiquidity(uint32[] prices, uint32[] flipPrices, uint96[] sizes, bool[] isBuy, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) BatchProvisionLiquidity(opts *bind.TransactOpts, prices []uint32, flipPrices []uint32, sizes []*big.Int, isBuy []bool, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "batchProvisionLiquidity", prices, flipPrices, sizes, isBuy, _provisionOrRevert)
}

// BatchProvisionLiquidity is a paid mutator transaction binding the contract method 0xcca97a3c.
//
// Solidity: function batchProvisionLiquidity(uint32[] prices, uint32[] flipPrices, uint96[] sizes, bool[] isBuy, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolSession) BatchProvisionLiquidity(prices []uint32, flipPrices []uint32, sizes []*big.Int, isBuy []bool, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchProvisionLiquidity(&_KuruExchangePool.TransactOpts, prices, flipPrices, sizes, isBuy, _provisionOrRevert)
}

// BatchProvisionLiquidity is a paid mutator transaction binding the contract method 0xcca97a3c.
//
// Solidity: function batchProvisionLiquidity(uint32[] prices, uint32[] flipPrices, uint96[] sizes, bool[] isBuy, bool _provisionOrRevert) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) BatchProvisionLiquidity(prices []uint32, flipPrices []uint32, sizes []*big.Int, isBuy []bool, _provisionOrRevert bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchProvisionLiquidity(&_KuruExchangePool.TransactOpts, prices, flipPrices, sizes, isBuy, _provisionOrRevert)
}

// BatchUpdate is a paid mutator transaction binding the contract method 0x5339c59f.
//
// Solidity: function batchUpdate(uint32[] buyPrices, uint96[] buySizes, uint32[] sellPrices, uint96[] sellSizes, uint40[] orderIdsToCancel, bool postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) BatchUpdate(opts *bind.TransactOpts, buyPrices []uint32, buySizes []*big.Int, sellPrices []uint32, sellSizes []*big.Int, orderIdsToCancel []*big.Int, postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "batchUpdate", buyPrices, buySizes, sellPrices, sellSizes, orderIdsToCancel, postOnly)
}

// BatchUpdate is a paid mutator transaction binding the contract method 0x5339c59f.
//
// Solidity: function batchUpdate(uint32[] buyPrices, uint96[] buySizes, uint32[] sellPrices, uint96[] sellSizes, uint40[] orderIdsToCancel, bool postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolSession) BatchUpdate(buyPrices []uint32, buySizes []*big.Int, sellPrices []uint32, sellSizes []*big.Int, orderIdsToCancel []*big.Int, postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchUpdate(&_KuruExchangePool.TransactOpts, buyPrices, buySizes, sellPrices, sellSizes, orderIdsToCancel, postOnly)
}

// BatchUpdate is a paid mutator transaction binding the contract method 0x5339c59f.
//
// Solidity: function batchUpdate(uint32[] buyPrices, uint96[] buySizes, uint32[] sellPrices, uint96[] sellSizes, uint40[] orderIdsToCancel, bool postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) BatchUpdate(buyPrices []uint32, buySizes []*big.Int, sellPrices []uint32, sellSizes []*big.Int, orderIdsToCancel []*big.Int, postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.BatchUpdate(&_KuruExchangePool.TransactOpts, buyPrices, buySizes, sellPrices, sellSizes, orderIdsToCancel, postOnly)
}

// CancelOwnershipHandover is a paid mutator transaction binding the contract method 0x54d1f13d.
//
// Solidity: function cancelOwnershipHandover() payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) CancelOwnershipHandover(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "cancelOwnershipHandover")
}

// CancelOwnershipHandover is a paid mutator transaction binding the contract method 0x54d1f13d.
//
// Solidity: function cancelOwnershipHandover() payable returns()
func (_KuruExchangePool *KuruExchangePoolSession) CancelOwnershipHandover() (*types.Transaction, error) {
	return _KuruExchangePool.Contract.CancelOwnershipHandover(&_KuruExchangePool.TransactOpts)
}

// CancelOwnershipHandover is a paid mutator transaction binding the contract method 0x54d1f13d.
//
// Solidity: function cancelOwnershipHandover() payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) CancelOwnershipHandover() (*types.Transaction, error) {
	return _KuruExchangePool.Contract.CancelOwnershipHandover(&_KuruExchangePool.TransactOpts)
}

// CollectFees is a paid mutator transaction binding the contract method 0xc8796572.
//
// Solidity: function collectFees() returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) CollectFees(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "collectFees")
}

// CollectFees is a paid mutator transaction binding the contract method 0xc8796572.
//
// Solidity: function collectFees() returns()
func (_KuruExchangePool *KuruExchangePoolSession) CollectFees() (*types.Transaction, error) {
	return _KuruExchangePool.Contract.CollectFees(&_KuruExchangePool.TransactOpts)
}

// CollectFees is a paid mutator transaction binding the contract method 0xc8796572.
//
// Solidity: function collectFees() returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) CollectFees() (*types.Transaction, error) {
	return _KuruExchangePool.Contract.CollectFees(&_KuruExchangePool.TransactOpts)
}

// CompleteOwnershipHandover is a paid mutator transaction binding the contract method 0xf04e283e.
//
// Solidity: function completeOwnershipHandover(address pendingOwner) payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) CompleteOwnershipHandover(opts *bind.TransactOpts, pendingOwner common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "completeOwnershipHandover", pendingOwner)
}

// CompleteOwnershipHandover is a paid mutator transaction binding the contract method 0xf04e283e.
//
// Solidity: function completeOwnershipHandover(address pendingOwner) payable returns()
func (_KuruExchangePool *KuruExchangePoolSession) CompleteOwnershipHandover(pendingOwner common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.CompleteOwnershipHandover(&_KuruExchangePool.TransactOpts, pendingOwner)
}

// CompleteOwnershipHandover is a paid mutator transaction binding the contract method 0xf04e283e.
//
// Solidity: function completeOwnershipHandover(address pendingOwner) payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) CompleteOwnershipHandover(pendingOwner common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.CompleteOwnershipHandover(&_KuruExchangePool.TransactOpts, pendingOwner)
}

// Initialize is a paid mutator transaction binding the contract method 0xc827fdcc.
//
// Solidity: function initialize(address _owner, uint8 _type, address _baseAssetAddress, uint256 _baseAssetDecimals, address _quoteAssetAddress, uint256 _quoteAssetDecimals, address _marginAccountAddress, uint96 _sizePrecision, uint32 _pricePrecision, uint32 _tickSize, uint96 _minSize, uint96 _maxSize, uint256 _takerFeeBps, uint256 _makerFeeBps, address _kuruAmmVault, uint96 _kuruAmmSpread, address __trustedForwarder) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) Initialize(opts *bind.TransactOpts, _owner common.Address, _type uint8, _baseAssetAddress common.Address, _baseAssetDecimals *big.Int, _quoteAssetAddress common.Address, _quoteAssetDecimals *big.Int, _marginAccountAddress common.Address, _sizePrecision *big.Int, _pricePrecision uint32, _tickSize uint32, _minSize *big.Int, _maxSize *big.Int, _takerFeeBps *big.Int, _makerFeeBps *big.Int, _kuruAmmVault common.Address, _kuruAmmSpread *big.Int, __trustedForwarder common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "initialize", _owner, _type, _baseAssetAddress, _baseAssetDecimals, _quoteAssetAddress, _quoteAssetDecimals, _marginAccountAddress, _sizePrecision, _pricePrecision, _tickSize, _minSize, _maxSize, _takerFeeBps, _makerFeeBps, _kuruAmmVault, _kuruAmmSpread, __trustedForwarder)
}

// Initialize is a paid mutator transaction binding the contract method 0xc827fdcc.
//
// Solidity: function initialize(address _owner, uint8 _type, address _baseAssetAddress, uint256 _baseAssetDecimals, address _quoteAssetAddress, uint256 _quoteAssetDecimals, address _marginAccountAddress, uint96 _sizePrecision, uint32 _pricePrecision, uint32 _tickSize, uint96 _minSize, uint96 _maxSize, uint256 _takerFeeBps, uint256 _makerFeeBps, address _kuruAmmVault, uint96 _kuruAmmSpread, address __trustedForwarder) returns()
func (_KuruExchangePool *KuruExchangePoolSession) Initialize(_owner common.Address, _type uint8, _baseAssetAddress common.Address, _baseAssetDecimals *big.Int, _quoteAssetAddress common.Address, _quoteAssetDecimals *big.Int, _marginAccountAddress common.Address, _sizePrecision *big.Int, _pricePrecision uint32, _tickSize uint32, _minSize *big.Int, _maxSize *big.Int, _takerFeeBps *big.Int, _makerFeeBps *big.Int, _kuruAmmVault common.Address, _kuruAmmSpread *big.Int, __trustedForwarder common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.Initialize(&_KuruExchangePool.TransactOpts, _owner, _type, _baseAssetAddress, _baseAssetDecimals, _quoteAssetAddress, _quoteAssetDecimals, _marginAccountAddress, _sizePrecision, _pricePrecision, _tickSize, _minSize, _maxSize, _takerFeeBps, _makerFeeBps, _kuruAmmVault, _kuruAmmSpread, __trustedForwarder)
}

// Initialize is a paid mutator transaction binding the contract method 0xc827fdcc.
//
// Solidity: function initialize(address _owner, uint8 _type, address _baseAssetAddress, uint256 _baseAssetDecimals, address _quoteAssetAddress, uint256 _quoteAssetDecimals, address _marginAccountAddress, uint96 _sizePrecision, uint32 _pricePrecision, uint32 _tickSize, uint96 _minSize, uint96 _maxSize, uint256 _takerFeeBps, uint256 _makerFeeBps, address _kuruAmmVault, uint96 _kuruAmmSpread, address __trustedForwarder) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) Initialize(_owner common.Address, _type uint8, _baseAssetAddress common.Address, _baseAssetDecimals *big.Int, _quoteAssetAddress common.Address, _quoteAssetDecimals *big.Int, _marginAccountAddress common.Address, _sizePrecision *big.Int, _pricePrecision uint32, _tickSize uint32, _minSize *big.Int, _maxSize *big.Int, _takerFeeBps *big.Int, _makerFeeBps *big.Int, _kuruAmmVault common.Address, _kuruAmmSpread *big.Int, __trustedForwarder common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.Initialize(&_KuruExchangePool.TransactOpts, _owner, _type, _baseAssetAddress, _baseAssetDecimals, _quoteAssetAddress, _quoteAssetDecimals, _marginAccountAddress, _sizePrecision, _pricePrecision, _tickSize, _minSize, _maxSize, _takerFeeBps, _makerFeeBps, _kuruAmmVault, _kuruAmmSpread, __trustedForwarder)
}

// PlaceAndExecuteMarketBuy is a paid mutator transaction binding the contract method 0x7c51d6cf.
//
// Solidity: function placeAndExecuteMarketBuy(uint96 _quoteSize, uint256 _minAmountOut, bool _isMargin, bool _isFillOrKill) payable returns(uint256)
func (_KuruExchangePool *KuruExchangePoolTransactor) PlaceAndExecuteMarketBuy(opts *bind.TransactOpts, _quoteSize *big.Int, _minAmountOut *big.Int, _isMargin bool, _isFillOrKill bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "placeAndExecuteMarketBuy", _quoteSize, _minAmountOut, _isMargin, _isFillOrKill)
}

// PlaceAndExecuteMarketBuy is a paid mutator transaction binding the contract method 0x7c51d6cf.
//
// Solidity: function placeAndExecuteMarketBuy(uint96 _quoteSize, uint256 _minAmountOut, bool _isMargin, bool _isFillOrKill) payable returns(uint256)
func (_KuruExchangePool *KuruExchangePoolSession) PlaceAndExecuteMarketBuy(_quoteSize *big.Int, _minAmountOut *big.Int, _isMargin bool, _isFillOrKill bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.PlaceAndExecuteMarketBuy(&_KuruExchangePool.TransactOpts, _quoteSize, _minAmountOut, _isMargin, _isFillOrKill)
}

// PlaceAndExecuteMarketBuy is a paid mutator transaction binding the contract method 0x7c51d6cf.
//
// Solidity: function placeAndExecuteMarketBuy(uint96 _quoteSize, uint256 _minAmountOut, bool _isMargin, bool _isFillOrKill) payable returns(uint256)
func (_KuruExchangePool *KuruExchangePoolTransactorSession) PlaceAndExecuteMarketBuy(_quoteSize *big.Int, _minAmountOut *big.Int, _isMargin bool, _isFillOrKill bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.PlaceAndExecuteMarketBuy(&_KuruExchangePool.TransactOpts, _quoteSize, _minAmountOut, _isMargin, _isFillOrKill)
}

// PlaceAndExecuteMarketSell is a paid mutator transaction binding the contract method 0x532c46db.
//
// Solidity: function placeAndExecuteMarketSell(uint96 _size, uint256 _minAmountOut, bool _isMargin, bool _isFillOrKill) payable returns(uint256)
func (_KuruExchangePool *KuruExchangePoolTransactor) PlaceAndExecuteMarketSell(opts *bind.TransactOpts, _size *big.Int, _minAmountOut *big.Int, _isMargin bool, _isFillOrKill bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "placeAndExecuteMarketSell", _size, _minAmountOut, _isMargin, _isFillOrKill)
}

// PlaceAndExecuteMarketSell is a paid mutator transaction binding the contract method 0x532c46db.
//
// Solidity: function placeAndExecuteMarketSell(uint96 _size, uint256 _minAmountOut, bool _isMargin, bool _isFillOrKill) payable returns(uint256)
func (_KuruExchangePool *KuruExchangePoolSession) PlaceAndExecuteMarketSell(_size *big.Int, _minAmountOut *big.Int, _isMargin bool, _isFillOrKill bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.PlaceAndExecuteMarketSell(&_KuruExchangePool.TransactOpts, _size, _minAmountOut, _isMargin, _isFillOrKill)
}

// PlaceAndExecuteMarketSell is a paid mutator transaction binding the contract method 0x532c46db.
//
// Solidity: function placeAndExecuteMarketSell(uint96 _size, uint256 _minAmountOut, bool _isMargin, bool _isFillOrKill) payable returns(uint256)
func (_KuruExchangePool *KuruExchangePoolTransactorSession) PlaceAndExecuteMarketSell(_size *big.Int, _minAmountOut *big.Int, _isMargin bool, _isFillOrKill bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.PlaceAndExecuteMarketSell(&_KuruExchangePool.TransactOpts, _size, _minAmountOut, _isMargin, _isFillOrKill)
}

// PlaceMultipleBuyOrders is a paid mutator transaction binding the contract method 0xa9914abd.
//
// Solidity: function placeMultipleBuyOrders(uint32[] _prices, uint96[] _sizes, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) PlaceMultipleBuyOrders(opts *bind.TransactOpts, _prices []uint32, _sizes []*big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "placeMultipleBuyOrders", _prices, _sizes, _postOnly)
}

// PlaceMultipleBuyOrders is a paid mutator transaction binding the contract method 0xa9914abd.
//
// Solidity: function placeMultipleBuyOrders(uint32[] _prices, uint96[] _sizes, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolSession) PlaceMultipleBuyOrders(_prices []uint32, _sizes []*big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.PlaceMultipleBuyOrders(&_KuruExchangePool.TransactOpts, _prices, _sizes, _postOnly)
}

// PlaceMultipleBuyOrders is a paid mutator transaction binding the contract method 0xa9914abd.
//
// Solidity: function placeMultipleBuyOrders(uint32[] _prices, uint96[] _sizes, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) PlaceMultipleBuyOrders(_prices []uint32, _sizes []*big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.PlaceMultipleBuyOrders(&_KuruExchangePool.TransactOpts, _prices, _sizes, _postOnly)
}

// PlaceMultipleSellOrders is a paid mutator transaction binding the contract method 0x9ea59258.
//
// Solidity: function placeMultipleSellOrders(uint32[] _prices, uint96[] _sizes, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) PlaceMultipleSellOrders(opts *bind.TransactOpts, _prices []uint32, _sizes []*big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "placeMultipleSellOrders", _prices, _sizes, _postOnly)
}

// PlaceMultipleSellOrders is a paid mutator transaction binding the contract method 0x9ea59258.
//
// Solidity: function placeMultipleSellOrders(uint32[] _prices, uint96[] _sizes, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolSession) PlaceMultipleSellOrders(_prices []uint32, _sizes []*big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.PlaceMultipleSellOrders(&_KuruExchangePool.TransactOpts, _prices, _sizes, _postOnly)
}

// PlaceMultipleSellOrders is a paid mutator transaction binding the contract method 0x9ea59258.
//
// Solidity: function placeMultipleSellOrders(uint32[] _prices, uint96[] _sizes, bool _postOnly) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) PlaceMultipleSellOrders(_prices []uint32, _sizes []*big.Int, _postOnly bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.PlaceMultipleSellOrders(&_KuruExchangePool.TransactOpts, _prices, _sizes, _postOnly)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() payable returns()
func (_KuruExchangePool *KuruExchangePoolSession) RenounceOwnership() (*types.Transaction, error) {
	return _KuruExchangePool.Contract.RenounceOwnership(&_KuruExchangePool.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _KuruExchangePool.Contract.RenounceOwnership(&_KuruExchangePool.TransactOpts)
}

// RequestOwnershipHandover is a paid mutator transaction binding the contract method 0x25692962.
//
// Solidity: function requestOwnershipHandover() payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) RequestOwnershipHandover(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "requestOwnershipHandover")
}

// RequestOwnershipHandover is a paid mutator transaction binding the contract method 0x25692962.
//
// Solidity: function requestOwnershipHandover() payable returns()
func (_KuruExchangePool *KuruExchangePoolSession) RequestOwnershipHandover() (*types.Transaction, error) {
	return _KuruExchangePool.Contract.RequestOwnershipHandover(&_KuruExchangePool.TransactOpts)
}

// RequestOwnershipHandover is a paid mutator transaction binding the contract method 0x25692962.
//
// Solidity: function requestOwnershipHandover() payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) RequestOwnershipHandover() (*types.Transaction, error) {
	return _KuruExchangePool.Contract.RequestOwnershipHandover(&_KuruExchangePool.TransactOpts)
}

// ToggleMarkets is a paid mutator transaction binding the contract method 0x4d781103.
//
// Solidity: function toggleMarkets(bool _state) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) ToggleMarkets(opts *bind.TransactOpts, _state bool) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "toggleMarkets", _state)
}

// ToggleMarkets is a paid mutator transaction binding the contract method 0x4d781103.
//
// Solidity: function toggleMarkets(bool _state) returns()
func (_KuruExchangePool *KuruExchangePoolSession) ToggleMarkets(_state bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.ToggleMarkets(&_KuruExchangePool.TransactOpts, _state)
}

// ToggleMarkets is a paid mutator transaction binding the contract method 0x4d781103.
//
// Solidity: function toggleMarkets(bool _state) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) ToggleMarkets(_state bool) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.ToggleMarkets(&_KuruExchangePool.TransactOpts, _state)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) payable returns()
func (_KuruExchangePool *KuruExchangePoolSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.TransferOwnership(&_KuruExchangePool.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.TransferOwnership(&_KuruExchangePool.TransactOpts, newOwner)
}

// UpdateVaultOrdSz is a paid mutator transaction binding the contract method 0xe55bb4e3.
//
// Solidity: function updateVaultOrdSz(uint96 _vaultAskOrderSize, uint96 _vaultBidOrderSize, uint256 _askPrice, uint256 _bidPrice) returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) UpdateVaultOrdSz(opts *bind.TransactOpts, _vaultAskOrderSize *big.Int, _vaultBidOrderSize *big.Int, _askPrice *big.Int, _bidPrice *big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "updateVaultOrdSz", _vaultAskOrderSize, _vaultBidOrderSize, _askPrice, _bidPrice)
}

// UpdateVaultOrdSz is a paid mutator transaction binding the contract method 0xe55bb4e3.
//
// Solidity: function updateVaultOrdSz(uint96 _vaultAskOrderSize, uint96 _vaultBidOrderSize, uint256 _askPrice, uint256 _bidPrice) returns()
func (_KuruExchangePool *KuruExchangePoolSession) UpdateVaultOrdSz(_vaultAskOrderSize *big.Int, _vaultBidOrderSize *big.Int, _askPrice *big.Int, _bidPrice *big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.UpdateVaultOrdSz(&_KuruExchangePool.TransactOpts, _vaultAskOrderSize, _vaultBidOrderSize, _askPrice, _bidPrice)
}

// UpdateVaultOrdSz is a paid mutator transaction binding the contract method 0xe55bb4e3.
//
// Solidity: function updateVaultOrdSz(uint96 _vaultAskOrderSize, uint96 _vaultBidOrderSize, uint256 _askPrice, uint256 _bidPrice) returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) UpdateVaultOrdSz(_vaultAskOrderSize *big.Int, _vaultBidOrderSize *big.Int, _askPrice *big.Int, _bidPrice *big.Int) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.UpdateVaultOrdSz(&_KuruExchangePool.TransactOpts, _vaultAskOrderSize, _vaultBidOrderSize, _askPrice, _bidPrice)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _KuruExchangePool.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_KuruExchangePool *KuruExchangePoolSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.UpgradeToAndCall(&_KuruExchangePool.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_KuruExchangePool *KuruExchangePoolTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _KuruExchangePool.Contract.UpgradeToAndCall(&_KuruExchangePool.TransactOpts, newImplementation, data)
}

// KuruExchangePoolFlipOrderCreatedIterator is returned from FilterFlipOrderCreated and is used to iterate over the raw logs and unpacked data for FlipOrderCreated events raised by the KuruExchangePool contract.
type KuruExchangePoolFlipOrderCreatedIterator struct {
	Event *KuruExchangePoolFlipOrderCreated // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolFlipOrderCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolFlipOrderCreated)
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
		it.Event = new(KuruExchangePoolFlipOrderCreated)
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
func (it *KuruExchangePoolFlipOrderCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolFlipOrderCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolFlipOrderCreated represents a FlipOrderCreated event raised by the KuruExchangePool contract.
type KuruExchangePoolFlipOrderCreated struct {
	OrderId      *big.Int
	FlippedId    *big.Int
	Owner        common.Address
	Size         *big.Int
	Price        uint32
	FlippedPrice uint32
	IsBuy        bool
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterFlipOrderCreated is a free log retrieval operation binding the contract event 0xf81d3fdea8a7ee9c5c09179882e1bce1c513a741146e453167d9e8912c8eb3aa.
//
// Solidity: event FlipOrderCreated(uint40 orderId, uint40 flippedId, address owner, uint96 size, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterFlipOrderCreated(opts *bind.FilterOpts) (*KuruExchangePoolFlipOrderCreatedIterator, error) {

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "FlipOrderCreated")
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolFlipOrderCreatedIterator{contract: _KuruExchangePool.contract, event: "FlipOrderCreated", logs: logs, sub: sub}, nil
}

// WatchFlipOrderCreated is a free log subscription operation binding the contract event 0xf81d3fdea8a7ee9c5c09179882e1bce1c513a741146e453167d9e8912c8eb3aa.
//
// Solidity: event FlipOrderCreated(uint40 orderId, uint40 flippedId, address owner, uint96 size, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchFlipOrderCreated(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolFlipOrderCreated) (event.Subscription, error) {

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "FlipOrderCreated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolFlipOrderCreated)
				if err := _KuruExchangePool.contract.UnpackLog(event, "FlipOrderCreated", log); err != nil {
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

// ParseFlipOrderCreated is a log parse operation binding the contract event 0xf81d3fdea8a7ee9c5c09179882e1bce1c513a741146e453167d9e8912c8eb3aa.
//
// Solidity: event FlipOrderCreated(uint40 orderId, uint40 flippedId, address owner, uint96 size, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseFlipOrderCreated(log types.Log) (*KuruExchangePoolFlipOrderCreated, error) {
	event := new(KuruExchangePoolFlipOrderCreated)
	if err := _KuruExchangePool.contract.UnpackLog(event, "FlipOrderCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolFlipOrderUpdatedIterator is returned from FilterFlipOrderUpdated and is used to iterate over the raw logs and unpacked data for FlipOrderUpdated events raised by the KuruExchangePool contract.
type KuruExchangePoolFlipOrderUpdatedIterator struct {
	Event *KuruExchangePoolFlipOrderUpdated // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolFlipOrderUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolFlipOrderUpdated)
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
		it.Event = new(KuruExchangePoolFlipOrderUpdated)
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
func (it *KuruExchangePoolFlipOrderUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolFlipOrderUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolFlipOrderUpdated represents a FlipOrderUpdated event raised by the KuruExchangePool contract.
type KuruExchangePoolFlipOrderUpdated struct {
	OrderId *big.Int
	Size    *big.Int
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterFlipOrderUpdated is a free log retrieval operation binding the contract event 0xb74e966bc873b8c144fab39c9981210f50130885e89caf4556c0840cec741dcd.
//
// Solidity: event FlipOrderUpdated(uint40 orderId, uint96 size)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterFlipOrderUpdated(opts *bind.FilterOpts) (*KuruExchangePoolFlipOrderUpdatedIterator, error) {

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "FlipOrderUpdated")
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolFlipOrderUpdatedIterator{contract: _KuruExchangePool.contract, event: "FlipOrderUpdated", logs: logs, sub: sub}, nil
}

// WatchFlipOrderUpdated is a free log subscription operation binding the contract event 0xb74e966bc873b8c144fab39c9981210f50130885e89caf4556c0840cec741dcd.
//
// Solidity: event FlipOrderUpdated(uint40 orderId, uint96 size)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchFlipOrderUpdated(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolFlipOrderUpdated) (event.Subscription, error) {

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "FlipOrderUpdated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolFlipOrderUpdated)
				if err := _KuruExchangePool.contract.UnpackLog(event, "FlipOrderUpdated", log); err != nil {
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

// ParseFlipOrderUpdated is a log parse operation binding the contract event 0xb74e966bc873b8c144fab39c9981210f50130885e89caf4556c0840cec741dcd.
//
// Solidity: event FlipOrderUpdated(uint40 orderId, uint96 size)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseFlipOrderUpdated(log types.Log) (*KuruExchangePoolFlipOrderUpdated, error) {
	event := new(KuruExchangePoolFlipOrderUpdated)
	if err := _KuruExchangePool.contract.UnpackLog(event, "FlipOrderUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolFlipOrdersCanceledIterator is returned from FilterFlipOrdersCanceled and is used to iterate over the raw logs and unpacked data for FlipOrdersCanceled events raised by the KuruExchangePool contract.
type KuruExchangePoolFlipOrdersCanceledIterator struct {
	Event *KuruExchangePoolFlipOrdersCanceled // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolFlipOrdersCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolFlipOrdersCanceled)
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
		it.Event = new(KuruExchangePoolFlipOrdersCanceled)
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
func (it *KuruExchangePoolFlipOrdersCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolFlipOrdersCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolFlipOrdersCanceled represents a FlipOrdersCanceled event raised by the KuruExchangePool contract.
type KuruExchangePoolFlipOrdersCanceled struct {
	OrderIds []*big.Int
	Owner    common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterFlipOrdersCanceled is a free log retrieval operation binding the contract event 0x5f815e5292cf3b123df58ad6d4531c085d94d5717a3b02740369a04273fde96c.
//
// Solidity: event FlipOrdersCanceled(uint40[] orderIds, address owner)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterFlipOrdersCanceled(opts *bind.FilterOpts) (*KuruExchangePoolFlipOrdersCanceledIterator, error) {

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "FlipOrdersCanceled")
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolFlipOrdersCanceledIterator{contract: _KuruExchangePool.contract, event: "FlipOrdersCanceled", logs: logs, sub: sub}, nil
}

// WatchFlipOrdersCanceled is a free log subscription operation binding the contract event 0x5f815e5292cf3b123df58ad6d4531c085d94d5717a3b02740369a04273fde96c.
//
// Solidity: event FlipOrdersCanceled(uint40[] orderIds, address owner)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchFlipOrdersCanceled(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolFlipOrdersCanceled) (event.Subscription, error) {

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "FlipOrdersCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolFlipOrdersCanceled)
				if err := _KuruExchangePool.contract.UnpackLog(event, "FlipOrdersCanceled", log); err != nil {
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

// ParseFlipOrdersCanceled is a log parse operation binding the contract event 0x5f815e5292cf3b123df58ad6d4531c085d94d5717a3b02740369a04273fde96c.
//
// Solidity: event FlipOrdersCanceled(uint40[] orderIds, address owner)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseFlipOrdersCanceled(log types.Log) (*KuruExchangePoolFlipOrdersCanceled, error) {
	event := new(KuruExchangePoolFlipOrdersCanceled)
	if err := _KuruExchangePool.contract.UnpackLog(event, "FlipOrdersCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolFlippedOrderCreatedIterator is returned from FilterFlippedOrderCreated and is used to iterate over the raw logs and unpacked data for FlippedOrderCreated events raised by the KuruExchangePool contract.
type KuruExchangePoolFlippedOrderCreatedIterator struct {
	Event *KuruExchangePoolFlippedOrderCreated // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolFlippedOrderCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolFlippedOrderCreated)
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
		it.Event = new(KuruExchangePoolFlippedOrderCreated)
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
func (it *KuruExchangePoolFlippedOrderCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolFlippedOrderCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolFlippedOrderCreated represents a FlippedOrderCreated event raised by the KuruExchangePool contract.
type KuruExchangePoolFlippedOrderCreated struct {
	OrderId      *big.Int
	FlippedId    *big.Int
	Owner        common.Address
	Size         *big.Int
	Price        uint32
	FlippedPrice uint32
	IsBuy        bool
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterFlippedOrderCreated is a free log retrieval operation binding the contract event 0x49496a41b922bdba3ff7f57bb0992ab1a1a3ee95b5ae5bd7271c67861f018352.
//
// Solidity: event FlippedOrderCreated(uint40 orderId, uint40 flippedId, address owner, uint96 size, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterFlippedOrderCreated(opts *bind.FilterOpts) (*KuruExchangePoolFlippedOrderCreatedIterator, error) {

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "FlippedOrderCreated")
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolFlippedOrderCreatedIterator{contract: _KuruExchangePool.contract, event: "FlippedOrderCreated", logs: logs, sub: sub}, nil
}

// WatchFlippedOrderCreated is a free log subscription operation binding the contract event 0x49496a41b922bdba3ff7f57bb0992ab1a1a3ee95b5ae5bd7271c67861f018352.
//
// Solidity: event FlippedOrderCreated(uint40 orderId, uint40 flippedId, address owner, uint96 size, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchFlippedOrderCreated(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolFlippedOrderCreated) (event.Subscription, error) {

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "FlippedOrderCreated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolFlippedOrderCreated)
				if err := _KuruExchangePool.contract.UnpackLog(event, "FlippedOrderCreated", log); err != nil {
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

// ParseFlippedOrderCreated is a log parse operation binding the contract event 0x49496a41b922bdba3ff7f57bb0992ab1a1a3ee95b5ae5bd7271c67861f018352.
//
// Solidity: event FlippedOrderCreated(uint40 orderId, uint40 flippedId, address owner, uint96 size, uint32 price, uint32 flippedPrice, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseFlippedOrderCreated(log types.Log) (*KuruExchangePoolFlippedOrderCreated, error) {
	event := new(KuruExchangePoolFlippedOrderCreated)
	if err := _KuruExchangePool.contract.UnpackLog(event, "FlippedOrderCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the KuruExchangePool contract.
type KuruExchangePoolInitializedIterator struct {
	Event *KuruExchangePoolInitialized // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolInitialized)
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
		it.Event = new(KuruExchangePoolInitialized)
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
func (it *KuruExchangePoolInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolInitialized represents a Initialized event raised by the KuruExchangePool contract.
type KuruExchangePoolInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterInitialized(opts *bind.FilterOpts) (*KuruExchangePoolInitializedIterator, error) {

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolInitializedIterator{contract: _KuruExchangePool.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolInitialized) (event.Subscription, error) {

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolInitialized)
				if err := _KuruExchangePool.contract.UnpackLog(event, "Initialized", log); err != nil {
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
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseInitialized(log types.Log) (*KuruExchangePoolInitialized, error) {
	event := new(KuruExchangePoolInitialized)
	if err := _KuruExchangePool.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolOrderCreatedIterator is returned from FilterOrderCreated and is used to iterate over the raw logs and unpacked data for OrderCreated events raised by the KuruExchangePool contract.
type KuruExchangePoolOrderCreatedIterator struct {
	Event *KuruExchangePoolOrderCreated // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolOrderCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolOrderCreated)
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
		it.Event = new(KuruExchangePoolOrderCreated)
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
func (it *KuruExchangePoolOrderCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolOrderCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolOrderCreated represents a OrderCreated event raised by the KuruExchangePool contract.
type KuruExchangePoolOrderCreated struct {
	OrderId *big.Int
	Owner   common.Address
	Size    *big.Int
	Price   uint32
	IsBuy   bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOrderCreated is a free log retrieval operation binding the contract event 0xb81bbaf150467ef3096ed6220cb963abc169bffd2eb88f26c47359ef344cf94c.
//
// Solidity: event OrderCreated(uint40 orderId, address owner, uint96 size, uint32 price, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterOrderCreated(opts *bind.FilterOpts) (*KuruExchangePoolOrderCreatedIterator, error) {

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "OrderCreated")
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolOrderCreatedIterator{contract: _KuruExchangePool.contract, event: "OrderCreated", logs: logs, sub: sub}, nil
}

// WatchOrderCreated is a free log subscription operation binding the contract event 0xb81bbaf150467ef3096ed6220cb963abc169bffd2eb88f26c47359ef344cf94c.
//
// Solidity: event OrderCreated(uint40 orderId, address owner, uint96 size, uint32 price, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchOrderCreated(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolOrderCreated) (event.Subscription, error) {

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "OrderCreated")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolOrderCreated)
				if err := _KuruExchangePool.contract.UnpackLog(event, "OrderCreated", log); err != nil {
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

// ParseOrderCreated is a log parse operation binding the contract event 0xb81bbaf150467ef3096ed6220cb963abc169bffd2eb88f26c47359ef344cf94c.
//
// Solidity: event OrderCreated(uint40 orderId, address owner, uint96 size, uint32 price, bool isBuy)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseOrderCreated(log types.Log) (*KuruExchangePoolOrderCreated, error) {
	event := new(KuruExchangePoolOrderCreated)
	if err := _KuruExchangePool.contract.UnpackLog(event, "OrderCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolOrdersCanceledIterator is returned from FilterOrdersCanceled and is used to iterate over the raw logs and unpacked data for OrdersCanceled events raised by the KuruExchangePool contract.
type KuruExchangePoolOrdersCanceledIterator struct {
	Event *KuruExchangePoolOrdersCanceled // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolOrdersCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolOrdersCanceled)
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
		it.Event = new(KuruExchangePoolOrdersCanceled)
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
func (it *KuruExchangePoolOrdersCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolOrdersCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolOrdersCanceled represents a OrdersCanceled event raised by the KuruExchangePool contract.
type KuruExchangePoolOrdersCanceled struct {
	OrderId []*big.Int
	Owner   common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterOrdersCanceled is a free log retrieval operation binding the contract event 0x386974f41b61738b510019ccd5a3524a43eccf0d136929e09d524e87aeeca2c4.
//
// Solidity: event OrdersCanceled(uint40[] orderId, address owner)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterOrdersCanceled(opts *bind.FilterOpts) (*KuruExchangePoolOrdersCanceledIterator, error) {

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "OrdersCanceled")
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolOrdersCanceledIterator{contract: _KuruExchangePool.contract, event: "OrdersCanceled", logs: logs, sub: sub}, nil
}

// WatchOrdersCanceled is a free log subscription operation binding the contract event 0x386974f41b61738b510019ccd5a3524a43eccf0d136929e09d524e87aeeca2c4.
//
// Solidity: event OrdersCanceled(uint40[] orderId, address owner)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchOrdersCanceled(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolOrdersCanceled) (event.Subscription, error) {

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "OrdersCanceled")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolOrdersCanceled)
				if err := _KuruExchangePool.contract.UnpackLog(event, "OrdersCanceled", log); err != nil {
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

// ParseOrdersCanceled is a log parse operation binding the contract event 0x386974f41b61738b510019ccd5a3524a43eccf0d136929e09d524e87aeeca2c4.
//
// Solidity: event OrdersCanceled(uint40[] orderId, address owner)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseOrdersCanceled(log types.Log) (*KuruExchangePoolOrdersCanceled, error) {
	event := new(KuruExchangePoolOrdersCanceled)
	if err := _KuruExchangePool.contract.UnpackLog(event, "OrdersCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolOwnershipHandoverCanceledIterator is returned from FilterOwnershipHandoverCanceled and is used to iterate over the raw logs and unpacked data for OwnershipHandoverCanceled events raised by the KuruExchangePool contract.
type KuruExchangePoolOwnershipHandoverCanceledIterator struct {
	Event *KuruExchangePoolOwnershipHandoverCanceled // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolOwnershipHandoverCanceledIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolOwnershipHandoverCanceled)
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
		it.Event = new(KuruExchangePoolOwnershipHandoverCanceled)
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
func (it *KuruExchangePoolOwnershipHandoverCanceledIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolOwnershipHandoverCanceledIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolOwnershipHandoverCanceled represents a OwnershipHandoverCanceled event raised by the KuruExchangePool contract.
type KuruExchangePoolOwnershipHandoverCanceled struct {
	PendingOwner common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOwnershipHandoverCanceled is a free log retrieval operation binding the contract event 0xfa7b8eab7da67f412cc9575ed43464468f9bfbae89d1675917346ca6d8fe3c92.
//
// Solidity: event OwnershipHandoverCanceled(address indexed pendingOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterOwnershipHandoverCanceled(opts *bind.FilterOpts, pendingOwner []common.Address) (*KuruExchangePoolOwnershipHandoverCanceledIterator, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "OwnershipHandoverCanceled", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolOwnershipHandoverCanceledIterator{contract: _KuruExchangePool.contract, event: "OwnershipHandoverCanceled", logs: logs, sub: sub}, nil
}

// WatchOwnershipHandoverCanceled is a free log subscription operation binding the contract event 0xfa7b8eab7da67f412cc9575ed43464468f9bfbae89d1675917346ca6d8fe3c92.
//
// Solidity: event OwnershipHandoverCanceled(address indexed pendingOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchOwnershipHandoverCanceled(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolOwnershipHandoverCanceled, pendingOwner []common.Address) (event.Subscription, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "OwnershipHandoverCanceled", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolOwnershipHandoverCanceled)
				if err := _KuruExchangePool.contract.UnpackLog(event, "OwnershipHandoverCanceled", log); err != nil {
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

// ParseOwnershipHandoverCanceled is a log parse operation binding the contract event 0xfa7b8eab7da67f412cc9575ed43464468f9bfbae89d1675917346ca6d8fe3c92.
//
// Solidity: event OwnershipHandoverCanceled(address indexed pendingOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseOwnershipHandoverCanceled(log types.Log) (*KuruExchangePoolOwnershipHandoverCanceled, error) {
	event := new(KuruExchangePoolOwnershipHandoverCanceled)
	if err := _KuruExchangePool.contract.UnpackLog(event, "OwnershipHandoverCanceled", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolOwnershipHandoverRequestedIterator is returned from FilterOwnershipHandoverRequested and is used to iterate over the raw logs and unpacked data for OwnershipHandoverRequested events raised by the KuruExchangePool contract.
type KuruExchangePoolOwnershipHandoverRequestedIterator struct {
	Event *KuruExchangePoolOwnershipHandoverRequested // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolOwnershipHandoverRequestedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolOwnershipHandoverRequested)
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
		it.Event = new(KuruExchangePoolOwnershipHandoverRequested)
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
func (it *KuruExchangePoolOwnershipHandoverRequestedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolOwnershipHandoverRequestedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolOwnershipHandoverRequested represents a OwnershipHandoverRequested event raised by the KuruExchangePool contract.
type KuruExchangePoolOwnershipHandoverRequested struct {
	PendingOwner common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOwnershipHandoverRequested is a free log retrieval operation binding the contract event 0xdbf36a107da19e49527a7176a1babf963b4b0ff8cde35ee35d6cd8f1f9ac7e1d.
//
// Solidity: event OwnershipHandoverRequested(address indexed pendingOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterOwnershipHandoverRequested(opts *bind.FilterOpts, pendingOwner []common.Address) (*KuruExchangePoolOwnershipHandoverRequestedIterator, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "OwnershipHandoverRequested", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolOwnershipHandoverRequestedIterator{contract: _KuruExchangePool.contract, event: "OwnershipHandoverRequested", logs: logs, sub: sub}, nil
}

// WatchOwnershipHandoverRequested is a free log subscription operation binding the contract event 0xdbf36a107da19e49527a7176a1babf963b4b0ff8cde35ee35d6cd8f1f9ac7e1d.
//
// Solidity: event OwnershipHandoverRequested(address indexed pendingOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchOwnershipHandoverRequested(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolOwnershipHandoverRequested, pendingOwner []common.Address) (event.Subscription, error) {

	var pendingOwnerRule []interface{}
	for _, pendingOwnerItem := range pendingOwner {
		pendingOwnerRule = append(pendingOwnerRule, pendingOwnerItem)
	}

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "OwnershipHandoverRequested", pendingOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolOwnershipHandoverRequested)
				if err := _KuruExchangePool.contract.UnpackLog(event, "OwnershipHandoverRequested", log); err != nil {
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

// ParseOwnershipHandoverRequested is a log parse operation binding the contract event 0xdbf36a107da19e49527a7176a1babf963b4b0ff8cde35ee35d6cd8f1f9ac7e1d.
//
// Solidity: event OwnershipHandoverRequested(address indexed pendingOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseOwnershipHandoverRequested(log types.Log) (*KuruExchangePoolOwnershipHandoverRequested, error) {
	event := new(KuruExchangePoolOwnershipHandoverRequested)
	if err := _KuruExchangePool.contract.UnpackLog(event, "OwnershipHandoverRequested", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the KuruExchangePool contract.
type KuruExchangePoolOwnershipTransferredIterator struct {
	Event *KuruExchangePoolOwnershipTransferred // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolOwnershipTransferred)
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
		it.Event = new(KuruExchangePoolOwnershipTransferred)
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
func (it *KuruExchangePoolOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolOwnershipTransferred represents a OwnershipTransferred event raised by the KuruExchangePool contract.
type KuruExchangePoolOwnershipTransferred struct {
	OldOwner common.Address
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed oldOwner, address indexed newOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, oldOwner []common.Address, newOwner []common.Address) (*KuruExchangePoolOwnershipTransferredIterator, error) {

	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "OwnershipTransferred", oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolOwnershipTransferredIterator{contract: _KuruExchangePool.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed oldOwner, address indexed newOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolOwnershipTransferred, oldOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var oldOwnerRule []interface{}
	for _, oldOwnerItem := range oldOwner {
		oldOwnerRule = append(oldOwnerRule, oldOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "OwnershipTransferred", oldOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolOwnershipTransferred)
				if err := _KuruExchangePool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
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
// Solidity: event OwnershipTransferred(address indexed oldOwner, address indexed newOwner)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseOwnershipTransferred(log types.Log) (*KuruExchangePoolOwnershipTransferred, error) {
	event := new(KuruExchangePoolOwnershipTransferred)
	if err := _KuruExchangePool.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolTradeIterator is returned from FilterTrade and is used to iterate over the raw logs and unpacked data for Trade events raised by the KuruExchangePool contract.
type KuruExchangePoolTradeIterator struct {
	Event *KuruExchangePoolTrade // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolTradeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolTrade)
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
		it.Event = new(KuruExchangePoolTrade)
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
func (it *KuruExchangePoolTradeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolTradeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolTrade represents a Trade event raised by the KuruExchangePool contract.
type KuruExchangePoolTrade struct {
	OrderId      *big.Int
	MakerAddress common.Address
	IsBuy        bool
	Price        *big.Int
	UpdatedSize  *big.Int
	TakerAddress common.Address
	TxOrigin     common.Address
	FilledSize   *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterTrade is a free log retrieval operation binding the contract event 0xf16924fba1c18c108912fcacaac7450c98eb3f2d8c0a3cdf3df7066c08f21581.
//
// Solidity: event Trade(uint40 orderId, address makerAddress, bool isBuy, uint256 price, uint96 updatedSize, address takerAddress, address txOrigin, uint96 filledSize)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterTrade(opts *bind.FilterOpts) (*KuruExchangePoolTradeIterator, error) {

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "Trade")
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolTradeIterator{contract: _KuruExchangePool.contract, event: "Trade", logs: logs, sub: sub}, nil
}

// WatchTrade is a free log subscription operation binding the contract event 0xf16924fba1c18c108912fcacaac7450c98eb3f2d8c0a3cdf3df7066c08f21581.
//
// Solidity: event Trade(uint40 orderId, address makerAddress, bool isBuy, uint256 price, uint96 updatedSize, address takerAddress, address txOrigin, uint96 filledSize)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchTrade(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolTrade) (event.Subscription, error) {

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "Trade")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolTrade)
				if err := _KuruExchangePool.contract.UnpackLog(event, "Trade", log); err != nil {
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

// ParseTrade is a log parse operation binding the contract event 0xf16924fba1c18c108912fcacaac7450c98eb3f2d8c0a3cdf3df7066c08f21581.
//
// Solidity: event Trade(uint40 orderId, address makerAddress, bool isBuy, uint256 price, uint96 updatedSize, address takerAddress, address txOrigin, uint96 filledSize)
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseTrade(log types.Log) (*KuruExchangePoolTrade, error) {
	event := new(KuruExchangePoolTrade)
	if err := _KuruExchangePool.contract.UnpackLog(event, "Trade", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// KuruExchangePoolUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the KuruExchangePool contract.
type KuruExchangePoolUpgradedIterator struct {
	Event *KuruExchangePoolUpgraded // Event containing the contract specifics and raw log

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
func (it *KuruExchangePoolUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(KuruExchangePoolUpgraded)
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
		it.Event = new(KuruExchangePoolUpgraded)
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
func (it *KuruExchangePoolUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *KuruExchangePoolUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// KuruExchangePoolUpgraded represents a Upgraded event raised by the KuruExchangePool contract.
type KuruExchangePoolUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_KuruExchangePool *KuruExchangePoolFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*KuruExchangePoolUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _KuruExchangePool.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &KuruExchangePoolUpgradedIterator{contract: _KuruExchangePool.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_KuruExchangePool *KuruExchangePoolFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *KuruExchangePoolUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _KuruExchangePool.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(KuruExchangePoolUpgraded)
				if err := _KuruExchangePool.contract.UnpackLog(event, "Upgraded", log); err != nil {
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
func (_KuruExchangePool *KuruExchangePoolFilterer) ParseUpgraded(log types.Log) (*KuruExchangePoolUpgraded, error) {
	event := new(KuruExchangePoolUpgraded)
	if err := _KuruExchangePool.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
