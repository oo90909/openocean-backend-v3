// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package izumi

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

// IiZiLegacySwapPoolLimitOrderStruct is an auto generated low-level Go binding around an user-defined struct.
type IiZiLegacySwapPoolLimitOrderStruct struct {
	SellingX *big.Int
	EarnY    *big.Int
	AccEarnY *big.Int
	SellingY *big.Int
	EarnX    *big.Int
	AccEarnX *big.Int
}

// IzumiLegacyPoolMetaData contains all meta data concerning the IzumiLegacyPool contract.
var IzumiLegacyPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenX\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenY\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"_fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"currentPoint\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"_pointDelta\",\"type\":\"int24\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"sellXEarnY\",\"type\":\"bool\"}],\"name\":\"AddLimitOrder\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"leftPoint\",\"type\":\"int24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"rightPoint\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"sellXEarnY\",\"type\":\"bool\"}],\"name\":\"DecLimitOrder\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"paidX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"paidY\",\"type\":\"uint256\"}],\"name\":\"Flash\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"leftPoint\",\"type\":\"int24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"rightPoint\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenX\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenY\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"sellXEarnY\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"amountX\",\"type\":\"uint128\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"addLimOrderWithX\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"orderX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"acquireY\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"amountY\",\"type\":\"uint128\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"addLimOrderWithY\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"orderY\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"acquireX\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"assignX\",\"type\":\"uint128\"}],\"name\":\"assignLimOrderEarnX\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualAssignX\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"assignY\",\"type\":\"uint128\"}],\"name\":\"assignLimOrderEarnY\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualAssignY\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"leftPt\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPt\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"liquidDelta\",\"type\":\"uint128\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"leftPt\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPt\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"amountXLim\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountYLim\",\"type\":\"uint256\"}],\"name\":\"collect\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"actualAmountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualAmountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"collectFeeCharged\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"collectDec\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"collectEarn\",\"type\":\"uint128\"},{\"internalType\":\"bool\",\"name\":\"isEarnY\",\"type\":\"bool\"}],\"name\":\"collectLimOrder\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualCollectDec\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"actualCollectEarn\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"deltaX\",\"type\":\"uint128\"}],\"name\":\"decLimOrderWithX\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualDeltaX\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"deltaY\",\"type\":\"uint128\"}],\"name\":\"decLimOrderWithY\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualDeltaY\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"newNextQueueLen\",\"type\":\"uint16\"}],\"name\":\"expandObservationQueue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeChargePercent\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeScaleX_128\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeScaleY_128\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flash\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"leftMostPt\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"limitOrderData\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"sellingX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnY\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"accEarnY\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"sellingY\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnX\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"accEarnX\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"leftPoint\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPoint\",\"type\":\"int24\"}],\"name\":\"limitOrderSnapshot\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"sellingX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnY\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"accEarnY\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"sellingY\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnX\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"accEarnX\",\"type\":\"uint256\"}],\"internalType\":\"structIiZiLegacySwapPool.LimitOrderStruct[]\",\"name\":\"limitOrders\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"liquidity\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"lastFeeScaleX_128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lastFeeScaleY_128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenOwedX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenOwedY\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"leftPoint\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPoint\",\"type\":\"int24\"}],\"name\":\"liquiditySnapshot\",\"outputs\":[{\"internalType\":\"int128[]\",\"name\":\"deltaLiquidities\",\"type\":\"int128[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maxLiquidPt\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"leftPt\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPt\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"liquidDelta\",\"type\":\"uint128\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"observations\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"accPoint\",\"type\":\"int56\"},{\"internalType\":\"bool\",\"name\":\"init\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"secondsAgos\",\"type\":\"uint32[]\"}],\"name\":\"observe\",\"outputs\":[{\"internalType\":\"int56[]\",\"name\":\"accPoints\",\"type\":\"int56[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"orderOrEndpoint\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int16\",\"name\":\"\",\"type\":\"int16\"}],\"name\":\"pointBitmap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pointDelta\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"points\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidSum\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidDelta\",\"type\":\"int128\"},{\"internalType\":\"uint256\",\"name\":\"accFeeXOut_128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"accFeeYOut_128\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isEndpt\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rightMostPt\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sqrtRate_96\",\"outputs\":[{\"internalType\":\"uint160\",\"name\":\"\",\"type\":\"uint160\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"state\",\"outputs\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPrice_96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"currentPoint\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"observationCurrentIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationQueueLen\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationNextQueueLen\",\"type\":\"uint16\"},{\"internalType\":\"bool\",\"name\":\"locked\",\"type\":\"bool\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"liquidityX\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"lowPt\",\"type\":\"int24\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapX2Y\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"desireY\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"lowPt\",\"type\":\"int24\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapX2YDesireY\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"highPt\",\"type\":\"int24\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapY2X\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"desireX\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"highPt\",\"type\":\"int24\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapY2XDesireX\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenX\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenY\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalFeeXCharged\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalFeeYCharged\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"userEarnX\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lastAccEarn\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"sellingRemain\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"sellingDec\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earn\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnAssign\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"userEarnY\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lastAccEarn\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"sellingRemain\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"sellingDec\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earn\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnAssign\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IzumiLegacyPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use IzumiLegacyPoolMetaData.ABI instead.
var IzumiLegacyPoolABI = IzumiLegacyPoolMetaData.ABI

// IzumiLegacyPool is an auto generated Go binding around an Ethereum contract.
type IzumiLegacyPool struct {
	IzumiLegacyPoolCaller     // Read-only binding to the contract
	IzumiLegacyPoolTransactor // Write-only binding to the contract
	IzumiLegacyPoolFilterer   // Log filterer for contract events
}

// IzumiLegacyPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type IzumiLegacyPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiLegacyPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IzumiLegacyPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiLegacyPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IzumiLegacyPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiLegacyPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IzumiLegacyPoolSession struct {
	Contract     *IzumiLegacyPool  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IzumiLegacyPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IzumiLegacyPoolCallerSession struct {
	Contract *IzumiLegacyPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// IzumiLegacyPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IzumiLegacyPoolTransactorSession struct {
	Contract     *IzumiLegacyPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// IzumiLegacyPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type IzumiLegacyPoolRaw struct {
	Contract *IzumiLegacyPool // Generic contract binding to access the raw methods on
}

// IzumiLegacyPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IzumiLegacyPoolCallerRaw struct {
	Contract *IzumiLegacyPoolCaller // Generic read-only contract binding to access the raw methods on
}

// IzumiLegacyPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IzumiLegacyPoolTransactorRaw struct {
	Contract *IzumiLegacyPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIzumiLegacyPool creates a new instance of IzumiLegacyPool, bound to a specific deployed contract.
func NewIzumiLegacyPool(address common.Address, backend bind.ContractBackend) (*IzumiLegacyPool, error) {
	contract, err := bindIzumiLegacyPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPool{IzumiLegacyPoolCaller: IzumiLegacyPoolCaller{contract: contract}, IzumiLegacyPoolTransactor: IzumiLegacyPoolTransactor{contract: contract}, IzumiLegacyPoolFilterer: IzumiLegacyPoolFilterer{contract: contract}}, nil
}

// NewIzumiLegacyPoolCaller creates a new read-only instance of IzumiLegacyPool, bound to a specific deployed contract.
func NewIzumiLegacyPoolCaller(address common.Address, caller bind.ContractCaller) (*IzumiLegacyPoolCaller, error) {
	contract, err := bindIzumiLegacyPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolCaller{contract: contract}, nil
}

// NewIzumiLegacyPoolTransactor creates a new write-only instance of IzumiLegacyPool, bound to a specific deployed contract.
func NewIzumiLegacyPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*IzumiLegacyPoolTransactor, error) {
	contract, err := bindIzumiLegacyPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolTransactor{contract: contract}, nil
}

// NewIzumiLegacyPoolFilterer creates a new log filterer instance of IzumiLegacyPool, bound to a specific deployed contract.
func NewIzumiLegacyPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*IzumiLegacyPoolFilterer, error) {
	contract, err := bindIzumiLegacyPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolFilterer{contract: contract}, nil
}

// bindIzumiLegacyPool binds a generic wrapper to an already deployed contract.
func bindIzumiLegacyPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IzumiLegacyPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IzumiLegacyPool *IzumiLegacyPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IzumiLegacyPool.Contract.IzumiLegacyPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IzumiLegacyPool *IzumiLegacyPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.IzumiLegacyPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IzumiLegacyPool *IzumiLegacyPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.IzumiLegacyPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IzumiLegacyPool *IzumiLegacyPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IzumiLegacyPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.contract.Transact(opts, method, params...)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Factory() (common.Address, error) {
	return _IzumiLegacyPool.Contract.Factory(&_IzumiLegacyPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) Factory() (common.Address, error) {
	return _IzumiLegacyPool.Contract.Factory(&_IzumiLegacyPool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint24)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) Fee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "fee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint24)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Fee() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.Fee(&_IzumiLegacyPool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint24)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) Fee() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.Fee(&_IzumiLegacyPool.CallOpts)
}

// FeeChargePercent is a free data retrieval call binding the contract method 0x81794fba.
//
// Solidity: function feeChargePercent() view returns(uint24)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) FeeChargePercent(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "feeChargePercent")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeChargePercent is a free data retrieval call binding the contract method 0x81794fba.
//
// Solidity: function feeChargePercent() view returns(uint24)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) FeeChargePercent() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.FeeChargePercent(&_IzumiLegacyPool.CallOpts)
}

// FeeChargePercent is a free data retrieval call binding the contract method 0x81794fba.
//
// Solidity: function feeChargePercent() view returns(uint24)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) FeeChargePercent() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.FeeChargePercent(&_IzumiLegacyPool.CallOpts)
}

// FeeScaleX128 is a free data retrieval call binding the contract method 0x1aae2e55.
//
// Solidity: function feeScaleX_128() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) FeeScaleX128(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "feeScaleX_128")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeScaleX128 is a free data retrieval call binding the contract method 0x1aae2e55.
//
// Solidity: function feeScaleX_128() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) FeeScaleX128() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.FeeScaleX128(&_IzumiLegacyPool.CallOpts)
}

// FeeScaleX128 is a free data retrieval call binding the contract method 0x1aae2e55.
//
// Solidity: function feeScaleX_128() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) FeeScaleX128() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.FeeScaleX128(&_IzumiLegacyPool.CallOpts)
}

// FeeScaleY128 is a free data retrieval call binding the contract method 0x588e59ae.
//
// Solidity: function feeScaleY_128() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) FeeScaleY128(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "feeScaleY_128")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeScaleY128 is a free data retrieval call binding the contract method 0x588e59ae.
//
// Solidity: function feeScaleY_128() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) FeeScaleY128() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.FeeScaleY128(&_IzumiLegacyPool.CallOpts)
}

// FeeScaleY128 is a free data retrieval call binding the contract method 0x588e59ae.
//
// Solidity: function feeScaleY_128() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) FeeScaleY128() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.FeeScaleY128(&_IzumiLegacyPool.CallOpts)
}

// LeftMostPt is a free data retrieval call binding the contract method 0x537c2d8e.
//
// Solidity: function leftMostPt() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) LeftMostPt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "leftMostPt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LeftMostPt is a free data retrieval call binding the contract method 0x537c2d8e.
//
// Solidity: function leftMostPt() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) LeftMostPt() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.LeftMostPt(&_IzumiLegacyPool.CallOpts)
}

// LeftMostPt is a free data retrieval call binding the contract method 0x537c2d8e.
//
// Solidity: function leftMostPt() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) LeftMostPt() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.LeftMostPt(&_IzumiLegacyPool.CallOpts)
}

// LimitOrderData is a free data retrieval call binding the contract method 0x8790aca3.
//
// Solidity: function limitOrderData(int24 ) view returns(uint128 sellingX, uint128 earnY, uint256 accEarnY, uint128 sellingY, uint128 earnX, uint256 accEarnX)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) LimitOrderData(opts *bind.CallOpts, arg0 *big.Int) (struct {
	SellingX *big.Int
	EarnY    *big.Int
	AccEarnY *big.Int
	SellingY *big.Int
	EarnX    *big.Int
	AccEarnX *big.Int
}, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "limitOrderData", arg0)

	outstruct := new(struct {
		SellingX *big.Int
		EarnY    *big.Int
		AccEarnY *big.Int
		SellingY *big.Int
		EarnX    *big.Int
		AccEarnX *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SellingX = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.EarnY = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.AccEarnY = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.SellingY = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.EarnX = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.AccEarnX = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// LimitOrderData is a free data retrieval call binding the contract method 0x8790aca3.
//
// Solidity: function limitOrderData(int24 ) view returns(uint128 sellingX, uint128 earnY, uint256 accEarnY, uint128 sellingY, uint128 earnX, uint256 accEarnX)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) LimitOrderData(arg0 *big.Int) (struct {
	SellingX *big.Int
	EarnY    *big.Int
	AccEarnY *big.Int
	SellingY *big.Int
	EarnX    *big.Int
	AccEarnX *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.LimitOrderData(&_IzumiLegacyPool.CallOpts, arg0)
}

// LimitOrderData is a free data retrieval call binding the contract method 0x8790aca3.
//
// Solidity: function limitOrderData(int24 ) view returns(uint128 sellingX, uint128 earnY, uint256 accEarnY, uint128 sellingY, uint128 earnX, uint256 accEarnX)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) LimitOrderData(arg0 *big.Int) (struct {
	SellingX *big.Int
	EarnY    *big.Int
	AccEarnY *big.Int
	SellingY *big.Int
	EarnX    *big.Int
	AccEarnX *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.LimitOrderData(&_IzumiLegacyPool.CallOpts, arg0)
}

// LimitOrderSnapshot is a free data retrieval call binding the contract method 0x6f73f006.
//
// Solidity: function limitOrderSnapshot(int24 leftPoint, int24 rightPoint) view returns((uint128,uint128,uint256,uint128,uint128,uint256)[] limitOrders)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) LimitOrderSnapshot(opts *bind.CallOpts, leftPoint *big.Int, rightPoint *big.Int) ([]IiZiLegacySwapPoolLimitOrderStruct, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "limitOrderSnapshot", leftPoint, rightPoint)

	if err != nil {
		return *new([]IiZiLegacySwapPoolLimitOrderStruct), err
	}

	out0 := *abi.ConvertType(out[0], new([]IiZiLegacySwapPoolLimitOrderStruct)).(*[]IiZiLegacySwapPoolLimitOrderStruct)

	return out0, err

}

// LimitOrderSnapshot is a free data retrieval call binding the contract method 0x6f73f006.
//
// Solidity: function limitOrderSnapshot(int24 leftPoint, int24 rightPoint) view returns((uint128,uint128,uint256,uint128,uint128,uint256)[] limitOrders)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) LimitOrderSnapshot(leftPoint *big.Int, rightPoint *big.Int) ([]IiZiLegacySwapPoolLimitOrderStruct, error) {
	return _IzumiLegacyPool.Contract.LimitOrderSnapshot(&_IzumiLegacyPool.CallOpts, leftPoint, rightPoint)
}

// LimitOrderSnapshot is a free data retrieval call binding the contract method 0x6f73f006.
//
// Solidity: function limitOrderSnapshot(int24 leftPoint, int24 rightPoint) view returns((uint128,uint128,uint256,uint128,uint128,uint256)[] limitOrders)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) LimitOrderSnapshot(leftPoint *big.Int, rightPoint *big.Int) ([]IiZiLegacySwapPoolLimitOrderStruct, error) {
	return _IzumiLegacyPool.Contract.LimitOrderSnapshot(&_IzumiLegacyPool.CallOpts, leftPoint, rightPoint)
}

// Liquidity is a free data retrieval call binding the contract method 0xb0f59257.
//
// Solidity: function liquidity(bytes32 ) view returns(uint128 liquidity, uint256 lastFeeScaleX_128, uint256 lastFeeScaleY_128, uint256 tokenOwedX, uint256 tokenOwedY)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) Liquidity(opts *bind.CallOpts, arg0 [32]byte) (struct {
	Liquidity        *big.Int
	LastFeeScaleX128 *big.Int
	LastFeeScaleY128 *big.Int
	TokenOwedX       *big.Int
	TokenOwedY       *big.Int
}, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "liquidity", arg0)

	outstruct := new(struct {
		Liquidity        *big.Int
		LastFeeScaleX128 *big.Int
		LastFeeScaleY128 *big.Int
		TokenOwedX       *big.Int
		TokenOwedY       *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Liquidity = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LastFeeScaleX128 = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.LastFeeScaleY128 = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.TokenOwedX = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.TokenOwedY = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Liquidity is a free data retrieval call binding the contract method 0xb0f59257.
//
// Solidity: function liquidity(bytes32 ) view returns(uint128 liquidity, uint256 lastFeeScaleX_128, uint256 lastFeeScaleY_128, uint256 tokenOwedX, uint256 tokenOwedY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Liquidity(arg0 [32]byte) (struct {
	Liquidity        *big.Int
	LastFeeScaleX128 *big.Int
	LastFeeScaleY128 *big.Int
	TokenOwedX       *big.Int
	TokenOwedY       *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.Liquidity(&_IzumiLegacyPool.CallOpts, arg0)
}

// Liquidity is a free data retrieval call binding the contract method 0xb0f59257.
//
// Solidity: function liquidity(bytes32 ) view returns(uint128 liquidity, uint256 lastFeeScaleX_128, uint256 lastFeeScaleY_128, uint256 tokenOwedX, uint256 tokenOwedY)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) Liquidity(arg0 [32]byte) (struct {
	Liquidity        *big.Int
	LastFeeScaleX128 *big.Int
	LastFeeScaleY128 *big.Int
	TokenOwedX       *big.Int
	TokenOwedY       *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.Liquidity(&_IzumiLegacyPool.CallOpts, arg0)
}

// LiquiditySnapshot is a free data retrieval call binding the contract method 0xb14184e6.
//
// Solidity: function liquiditySnapshot(int24 leftPoint, int24 rightPoint) view returns(int128[] deltaLiquidities)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) LiquiditySnapshot(opts *bind.CallOpts, leftPoint *big.Int, rightPoint *big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "liquiditySnapshot", leftPoint, rightPoint)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// LiquiditySnapshot is a free data retrieval call binding the contract method 0xb14184e6.
//
// Solidity: function liquiditySnapshot(int24 leftPoint, int24 rightPoint) view returns(int128[] deltaLiquidities)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) LiquiditySnapshot(leftPoint *big.Int, rightPoint *big.Int) ([]*big.Int, error) {
	return _IzumiLegacyPool.Contract.LiquiditySnapshot(&_IzumiLegacyPool.CallOpts, leftPoint, rightPoint)
}

// LiquiditySnapshot is a free data retrieval call binding the contract method 0xb14184e6.
//
// Solidity: function liquiditySnapshot(int24 leftPoint, int24 rightPoint) view returns(int128[] deltaLiquidities)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) LiquiditySnapshot(leftPoint *big.Int, rightPoint *big.Int) ([]*big.Int, error) {
	return _IzumiLegacyPool.Contract.LiquiditySnapshot(&_IzumiLegacyPool.CallOpts, leftPoint, rightPoint)
}

// MaxLiquidPt is a free data retrieval call binding the contract method 0x6d01843b.
//
// Solidity: function maxLiquidPt() view returns(uint128)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) MaxLiquidPt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "maxLiquidPt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxLiquidPt is a free data retrieval call binding the contract method 0x6d01843b.
//
// Solidity: function maxLiquidPt() view returns(uint128)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) MaxLiquidPt() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.MaxLiquidPt(&_IzumiLegacyPool.CallOpts)
}

// MaxLiquidPt is a free data retrieval call binding the contract method 0x6d01843b.
//
// Solidity: function maxLiquidPt() view returns(uint128)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) MaxLiquidPt() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.MaxLiquidPt(&_IzumiLegacyPool.CallOpts)
}

// Observations is a free data retrieval call binding the contract method 0x252c09d7.
//
// Solidity: function observations(uint256 ) view returns(uint32 timestamp, int56 accPoint, bool init)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) Observations(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Timestamp uint32
	AccPoint  *big.Int
	Init      bool
}, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "observations", arg0)

	outstruct := new(struct {
		Timestamp uint32
		AccPoint  *big.Int
		Init      bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Timestamp = *abi.ConvertType(out[0], new(uint32)).(*uint32)
	outstruct.AccPoint = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Init = *abi.ConvertType(out[2], new(bool)).(*bool)

	return *outstruct, err

}

// Observations is a free data retrieval call binding the contract method 0x252c09d7.
//
// Solidity: function observations(uint256 ) view returns(uint32 timestamp, int56 accPoint, bool init)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Observations(arg0 *big.Int) (struct {
	Timestamp uint32
	AccPoint  *big.Int
	Init      bool
}, error) {
	return _IzumiLegacyPool.Contract.Observations(&_IzumiLegacyPool.CallOpts, arg0)
}

// Observations is a free data retrieval call binding the contract method 0x252c09d7.
//
// Solidity: function observations(uint256 ) view returns(uint32 timestamp, int56 accPoint, bool init)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) Observations(arg0 *big.Int) (struct {
	Timestamp uint32
	AccPoint  *big.Int
	Init      bool
}, error) {
	return _IzumiLegacyPool.Contract.Observations(&_IzumiLegacyPool.CallOpts, arg0)
}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(int56[] accPoints)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) Observe(opts *bind.CallOpts, secondsAgos []uint32) ([]*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "observe", secondsAgos)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(int56[] accPoints)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Observe(secondsAgos []uint32) ([]*big.Int, error) {
	return _IzumiLegacyPool.Contract.Observe(&_IzumiLegacyPool.CallOpts, secondsAgos)
}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(int56[] accPoints)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) Observe(secondsAgos []uint32) ([]*big.Int, error) {
	return _IzumiLegacyPool.Contract.Observe(&_IzumiLegacyPool.CallOpts, secondsAgos)
}

// OrderOrEndpoint is a free data retrieval call binding the contract method 0xedcba3b2.
//
// Solidity: function orderOrEndpoint(int24 ) view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) OrderOrEndpoint(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "orderOrEndpoint", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OrderOrEndpoint is a free data retrieval call binding the contract method 0xedcba3b2.
//
// Solidity: function orderOrEndpoint(int24 ) view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) OrderOrEndpoint(arg0 *big.Int) (*big.Int, error) {
	return _IzumiLegacyPool.Contract.OrderOrEndpoint(&_IzumiLegacyPool.CallOpts, arg0)
}

// OrderOrEndpoint is a free data retrieval call binding the contract method 0xedcba3b2.
//
// Solidity: function orderOrEndpoint(int24 ) view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) OrderOrEndpoint(arg0 *big.Int) (*big.Int, error) {
	return _IzumiLegacyPool.Contract.OrderOrEndpoint(&_IzumiLegacyPool.CallOpts, arg0)
}

// PointBitmap is a free data retrieval call binding the contract method 0x98a0f72e.
//
// Solidity: function pointBitmap(int16 ) view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) PointBitmap(opts *bind.CallOpts, arg0 int16) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "pointBitmap", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PointBitmap is a free data retrieval call binding the contract method 0x98a0f72e.
//
// Solidity: function pointBitmap(int16 ) view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) PointBitmap(arg0 int16) (*big.Int, error) {
	return _IzumiLegacyPool.Contract.PointBitmap(&_IzumiLegacyPool.CallOpts, arg0)
}

// PointBitmap is a free data retrieval call binding the contract method 0x98a0f72e.
//
// Solidity: function pointBitmap(int16 ) view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) PointBitmap(arg0 int16) (*big.Int, error) {
	return _IzumiLegacyPool.Contract.PointBitmap(&_IzumiLegacyPool.CallOpts, arg0)
}

// PointDelta is a free data retrieval call binding the contract method 0x58c51ce6.
//
// Solidity: function pointDelta() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) PointDelta(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "pointDelta")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PointDelta is a free data retrieval call binding the contract method 0x58c51ce6.
//
// Solidity: function pointDelta() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) PointDelta() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.PointDelta(&_IzumiLegacyPool.CallOpts)
}

// PointDelta is a free data retrieval call binding the contract method 0x58c51ce6.
//
// Solidity: function pointDelta() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) PointDelta() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.PointDelta(&_IzumiLegacyPool.CallOpts)
}

// Points is a free data retrieval call binding the contract method 0x75c0e0d5.
//
// Solidity: function points(int24 ) view returns(uint128 liquidSum, int128 liquidDelta, uint256 accFeeXOut_128, uint256 accFeeYOut_128, bool isEndpt)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) Points(opts *bind.CallOpts, arg0 *big.Int) (struct {
	LiquidSum     *big.Int
	LiquidDelta   *big.Int
	AccFeeXOut128 *big.Int
	AccFeeYOut128 *big.Int
	IsEndpt       bool
}, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "points", arg0)

	outstruct := new(struct {
		LiquidSum     *big.Int
		LiquidDelta   *big.Int
		AccFeeXOut128 *big.Int
		AccFeeYOut128 *big.Int
		IsEndpt       bool
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LiquidSum = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LiquidDelta = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.AccFeeXOut128 = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.AccFeeYOut128 = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.IsEndpt = *abi.ConvertType(out[4], new(bool)).(*bool)

	return *outstruct, err

}

// Points is a free data retrieval call binding the contract method 0x75c0e0d5.
//
// Solidity: function points(int24 ) view returns(uint128 liquidSum, int128 liquidDelta, uint256 accFeeXOut_128, uint256 accFeeYOut_128, bool isEndpt)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Points(arg0 *big.Int) (struct {
	LiquidSum     *big.Int
	LiquidDelta   *big.Int
	AccFeeXOut128 *big.Int
	AccFeeYOut128 *big.Int
	IsEndpt       bool
}, error) {
	return _IzumiLegacyPool.Contract.Points(&_IzumiLegacyPool.CallOpts, arg0)
}

// Points is a free data retrieval call binding the contract method 0x75c0e0d5.
//
// Solidity: function points(int24 ) view returns(uint128 liquidSum, int128 liquidDelta, uint256 accFeeXOut_128, uint256 accFeeYOut_128, bool isEndpt)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) Points(arg0 *big.Int) (struct {
	LiquidSum     *big.Int
	LiquidDelta   *big.Int
	AccFeeXOut128 *big.Int
	AccFeeYOut128 *big.Int
	IsEndpt       bool
}, error) {
	return _IzumiLegacyPool.Contract.Points(&_IzumiLegacyPool.CallOpts, arg0)
}

// RightMostPt is a free data retrieval call binding the contract method 0xd3b16864.
//
// Solidity: function rightMostPt() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) RightMostPt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "rightMostPt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RightMostPt is a free data retrieval call binding the contract method 0xd3b16864.
//
// Solidity: function rightMostPt() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) RightMostPt() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.RightMostPt(&_IzumiLegacyPool.CallOpts)
}

// RightMostPt is a free data retrieval call binding the contract method 0xd3b16864.
//
// Solidity: function rightMostPt() view returns(int24)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) RightMostPt() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.RightMostPt(&_IzumiLegacyPool.CallOpts)
}

// SqrtRate96 is a free data retrieval call binding the contract method 0x09beabc1.
//
// Solidity: function sqrtRate_96() view returns(uint160)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) SqrtRate96(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "sqrtRate_96")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SqrtRate96 is a free data retrieval call binding the contract method 0x09beabc1.
//
// Solidity: function sqrtRate_96() view returns(uint160)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) SqrtRate96() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.SqrtRate96(&_IzumiLegacyPool.CallOpts)
}

// SqrtRate96 is a free data retrieval call binding the contract method 0x09beabc1.
//
// Solidity: function sqrtRate_96() view returns(uint160)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) SqrtRate96() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.SqrtRate96(&_IzumiLegacyPool.CallOpts)
}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint160 sqrtPrice_96, int24 currentPoint, uint16 observationCurrentIndex, uint16 observationQueueLen, uint16 observationNextQueueLen, bool locked, uint128 liquidity, uint128 liquidityX)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) State(opts *bind.CallOpts) (struct {
	SqrtPrice96             *big.Int
	CurrentPoint            *big.Int
	ObservationCurrentIndex uint16
	ObservationQueueLen     uint16
	ObservationNextQueueLen uint16
	Locked                  bool
	Liquidity               *big.Int
	LiquidityX              *big.Int
}, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "state")

	outstruct := new(struct {
		SqrtPrice96             *big.Int
		CurrentPoint            *big.Int
		ObservationCurrentIndex uint16
		ObservationQueueLen     uint16
		ObservationNextQueueLen uint16
		Locked                  bool
		Liquidity               *big.Int
		LiquidityX              *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SqrtPrice96 = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.CurrentPoint = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.ObservationCurrentIndex = *abi.ConvertType(out[2], new(uint16)).(*uint16)
	outstruct.ObservationQueueLen = *abi.ConvertType(out[3], new(uint16)).(*uint16)
	outstruct.ObservationNextQueueLen = *abi.ConvertType(out[4], new(uint16)).(*uint16)
	outstruct.Locked = *abi.ConvertType(out[5], new(bool)).(*bool)
	outstruct.Liquidity = *abi.ConvertType(out[6], new(*big.Int)).(**big.Int)
	outstruct.LiquidityX = *abi.ConvertType(out[7], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint160 sqrtPrice_96, int24 currentPoint, uint16 observationCurrentIndex, uint16 observationQueueLen, uint16 observationNextQueueLen, bool locked, uint128 liquidity, uint128 liquidityX)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) State() (struct {
	SqrtPrice96             *big.Int
	CurrentPoint            *big.Int
	ObservationCurrentIndex uint16
	ObservationQueueLen     uint16
	ObservationNextQueueLen uint16
	Locked                  bool
	Liquidity               *big.Int
	LiquidityX              *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.State(&_IzumiLegacyPool.CallOpts)
}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint160 sqrtPrice_96, int24 currentPoint, uint16 observationCurrentIndex, uint16 observationQueueLen, uint16 observationNextQueueLen, bool locked, uint128 liquidity, uint128 liquidityX)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) State() (struct {
	SqrtPrice96             *big.Int
	CurrentPoint            *big.Int
	ObservationCurrentIndex uint16
	ObservationQueueLen     uint16
	ObservationNextQueueLen uint16
	Locked                  bool
	Liquidity               *big.Int
	LiquidityX              *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.State(&_IzumiLegacyPool.CallOpts)
}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) TokenX(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "tokenX")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) TokenX() (common.Address, error) {
	return _IzumiLegacyPool.Contract.TokenX(&_IzumiLegacyPool.CallOpts)
}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) TokenX() (common.Address, error) {
	return _IzumiLegacyPool.Contract.TokenX(&_IzumiLegacyPool.CallOpts)
}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) TokenY(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "tokenY")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) TokenY() (common.Address, error) {
	return _IzumiLegacyPool.Contract.TokenY(&_IzumiLegacyPool.CallOpts)
}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) TokenY() (common.Address, error) {
	return _IzumiLegacyPool.Contract.TokenY(&_IzumiLegacyPool.CallOpts)
}

// TotalFeeXCharged is a free data retrieval call binding the contract method 0xe556289f.
//
// Solidity: function totalFeeXCharged() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) TotalFeeXCharged(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "totalFeeXCharged")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalFeeXCharged is a free data retrieval call binding the contract method 0xe556289f.
//
// Solidity: function totalFeeXCharged() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) TotalFeeXCharged() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.TotalFeeXCharged(&_IzumiLegacyPool.CallOpts)
}

// TotalFeeXCharged is a free data retrieval call binding the contract method 0xe556289f.
//
// Solidity: function totalFeeXCharged() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) TotalFeeXCharged() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.TotalFeeXCharged(&_IzumiLegacyPool.CallOpts)
}

// TotalFeeYCharged is a free data retrieval call binding the contract method 0x33005cd5.
//
// Solidity: function totalFeeYCharged() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) TotalFeeYCharged(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "totalFeeYCharged")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalFeeYCharged is a free data retrieval call binding the contract method 0x33005cd5.
//
// Solidity: function totalFeeYCharged() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) TotalFeeYCharged() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.TotalFeeYCharged(&_IzumiLegacyPool.CallOpts)
}

// TotalFeeYCharged is a free data retrieval call binding the contract method 0x33005cd5.
//
// Solidity: function totalFeeYCharged() view returns(uint256)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) TotalFeeYCharged() (*big.Int, error) {
	return _IzumiLegacyPool.Contract.TotalFeeYCharged(&_IzumiLegacyPool.CallOpts)
}

// UserEarnX is a free data retrieval call binding the contract method 0x62ccaafd.
//
// Solidity: function userEarnX(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) UserEarnX(opts *bind.CallOpts, arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "userEarnX", arg0)

	outstruct := new(struct {
		LastAccEarn   *big.Int
		SellingRemain *big.Int
		SellingDec    *big.Int
		Earn          *big.Int
		EarnAssign    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LastAccEarn = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.SellingRemain = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.SellingDec = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Earn = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.EarnAssign = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// UserEarnX is a free data retrieval call binding the contract method 0x62ccaafd.
//
// Solidity: function userEarnX(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) UserEarnX(arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.UserEarnX(&_IzumiLegacyPool.CallOpts, arg0)
}

// UserEarnX is a free data retrieval call binding the contract method 0x62ccaafd.
//
// Solidity: function userEarnX(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) UserEarnX(arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.UserEarnX(&_IzumiLegacyPool.CallOpts, arg0)
}

// UserEarnY is a free data retrieval call binding the contract method 0x1621835f.
//
// Solidity: function userEarnY(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiLegacyPool *IzumiLegacyPoolCaller) UserEarnY(opts *bind.CallOpts, arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	var out []interface{}
	err := _IzumiLegacyPool.contract.Call(opts, &out, "userEarnY", arg0)

	outstruct := new(struct {
		LastAccEarn   *big.Int
		SellingRemain *big.Int
		SellingDec    *big.Int
		Earn          *big.Int
		EarnAssign    *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LastAccEarn = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.SellingRemain = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.SellingDec = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.Earn = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.EarnAssign = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// UserEarnY is a free data retrieval call binding the contract method 0x1621835f.
//
// Solidity: function userEarnY(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) UserEarnY(arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.UserEarnY(&_IzumiLegacyPool.CallOpts, arg0)
}

// UserEarnY is a free data retrieval call binding the contract method 0x1621835f.
//
// Solidity: function userEarnY(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiLegacyPool *IzumiLegacyPoolCallerSession) UserEarnY(arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	return _IzumiLegacyPool.Contract.UserEarnY(&_IzumiLegacyPool.CallOpts, arg0)
}

// AddLimOrderWithX is a paid mutator transaction binding the contract method 0xff12504e.
//
// Solidity: function addLimOrderWithX(address recipient, int24 point, uint128 amountX, bytes data) returns(uint128 orderX, uint128 acquireY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) AddLimOrderWithX(opts *bind.TransactOpts, recipient common.Address, point *big.Int, amountX *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "addLimOrderWithX", recipient, point, amountX, data)
}

// AddLimOrderWithX is a paid mutator transaction binding the contract method 0xff12504e.
//
// Solidity: function addLimOrderWithX(address recipient, int24 point, uint128 amountX, bytes data) returns(uint128 orderX, uint128 acquireY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) AddLimOrderWithX(recipient common.Address, point *big.Int, amountX *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.AddLimOrderWithX(&_IzumiLegacyPool.TransactOpts, recipient, point, amountX, data)
}

// AddLimOrderWithX is a paid mutator transaction binding the contract method 0xff12504e.
//
// Solidity: function addLimOrderWithX(address recipient, int24 point, uint128 amountX, bytes data) returns(uint128 orderX, uint128 acquireY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) AddLimOrderWithX(recipient common.Address, point *big.Int, amountX *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.AddLimOrderWithX(&_IzumiLegacyPool.TransactOpts, recipient, point, amountX, data)
}

// AddLimOrderWithY is a paid mutator transaction binding the contract method 0x0e1552f0.
//
// Solidity: function addLimOrderWithY(address recipient, int24 point, uint128 amountY, bytes data) returns(uint128 orderY, uint128 acquireX)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) AddLimOrderWithY(opts *bind.TransactOpts, recipient common.Address, point *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "addLimOrderWithY", recipient, point, amountY, data)
}

// AddLimOrderWithY is a paid mutator transaction binding the contract method 0x0e1552f0.
//
// Solidity: function addLimOrderWithY(address recipient, int24 point, uint128 amountY, bytes data) returns(uint128 orderY, uint128 acquireX)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) AddLimOrderWithY(recipient common.Address, point *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.AddLimOrderWithY(&_IzumiLegacyPool.TransactOpts, recipient, point, amountY, data)
}

// AddLimOrderWithY is a paid mutator transaction binding the contract method 0x0e1552f0.
//
// Solidity: function addLimOrderWithY(address recipient, int24 point, uint128 amountY, bytes data) returns(uint128 orderY, uint128 acquireX)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) AddLimOrderWithY(recipient common.Address, point *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.AddLimOrderWithY(&_IzumiLegacyPool.TransactOpts, recipient, point, amountY, data)
}

// AssignLimOrderEarnX is a paid mutator transaction binding the contract method 0xcedb2a6c.
//
// Solidity: function assignLimOrderEarnX(int24 point, uint128 assignX) returns(uint128 actualAssignX)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) AssignLimOrderEarnX(opts *bind.TransactOpts, point *big.Int, assignX *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "assignLimOrderEarnX", point, assignX)
}

// AssignLimOrderEarnX is a paid mutator transaction binding the contract method 0xcedb2a6c.
//
// Solidity: function assignLimOrderEarnX(int24 point, uint128 assignX) returns(uint128 actualAssignX)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) AssignLimOrderEarnX(point *big.Int, assignX *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.AssignLimOrderEarnX(&_IzumiLegacyPool.TransactOpts, point, assignX)
}

// AssignLimOrderEarnX is a paid mutator transaction binding the contract method 0xcedb2a6c.
//
// Solidity: function assignLimOrderEarnX(int24 point, uint128 assignX) returns(uint128 actualAssignX)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) AssignLimOrderEarnX(point *big.Int, assignX *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.AssignLimOrderEarnX(&_IzumiLegacyPool.TransactOpts, point, assignX)
}

// AssignLimOrderEarnY is a paid mutator transaction binding the contract method 0xd88a74d2.
//
// Solidity: function assignLimOrderEarnY(int24 point, uint128 assignY) returns(uint128 actualAssignY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) AssignLimOrderEarnY(opts *bind.TransactOpts, point *big.Int, assignY *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "assignLimOrderEarnY", point, assignY)
}

// AssignLimOrderEarnY is a paid mutator transaction binding the contract method 0xd88a74d2.
//
// Solidity: function assignLimOrderEarnY(int24 point, uint128 assignY) returns(uint128 actualAssignY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) AssignLimOrderEarnY(point *big.Int, assignY *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.AssignLimOrderEarnY(&_IzumiLegacyPool.TransactOpts, point, assignY)
}

// AssignLimOrderEarnY is a paid mutator transaction binding the contract method 0xd88a74d2.
//
// Solidity: function assignLimOrderEarnY(int24 point, uint128 assignY) returns(uint128 actualAssignY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) AssignLimOrderEarnY(point *big.Int, assignY *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.AssignLimOrderEarnY(&_IzumiLegacyPool.TransactOpts, point, assignY)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 leftPt, int24 rightPt, uint128 liquidDelta) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) Burn(opts *bind.TransactOpts, leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "burn", leftPt, rightPt, liquidDelta)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 leftPt, int24 rightPt, uint128 liquidDelta) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Burn(leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.Burn(&_IzumiLegacyPool.TransactOpts, leftPt, rightPt, liquidDelta)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 leftPt, int24 rightPt, uint128 liquidDelta) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) Burn(leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.Burn(&_IzumiLegacyPool.TransactOpts, leftPt, rightPt, liquidDelta)
}

// Collect is a paid mutator transaction binding the contract method 0x872d1f15.
//
// Solidity: function collect(address recipient, int24 leftPt, int24 rightPt, uint256 amountXLim, uint256 amountYLim) returns(uint256 actualAmountX, uint256 actualAmountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) Collect(opts *bind.TransactOpts, recipient common.Address, leftPt *big.Int, rightPt *big.Int, amountXLim *big.Int, amountYLim *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "collect", recipient, leftPt, rightPt, amountXLim, amountYLim)
}

// Collect is a paid mutator transaction binding the contract method 0x872d1f15.
//
// Solidity: function collect(address recipient, int24 leftPt, int24 rightPt, uint256 amountXLim, uint256 amountYLim) returns(uint256 actualAmountX, uint256 actualAmountY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Collect(recipient common.Address, leftPt *big.Int, rightPt *big.Int, amountXLim *big.Int, amountYLim *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.Collect(&_IzumiLegacyPool.TransactOpts, recipient, leftPt, rightPt, amountXLim, amountYLim)
}

// Collect is a paid mutator transaction binding the contract method 0x872d1f15.
//
// Solidity: function collect(address recipient, int24 leftPt, int24 rightPt, uint256 amountXLim, uint256 amountYLim) returns(uint256 actualAmountX, uint256 actualAmountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) Collect(recipient common.Address, leftPt *big.Int, rightPt *big.Int, amountXLim *big.Int, amountYLim *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.Collect(&_IzumiLegacyPool.TransactOpts, recipient, leftPt, rightPt, amountXLim, amountYLim)
}

// CollectFeeCharged is a paid mutator transaction binding the contract method 0xb74d60a9.
//
// Solidity: function collectFeeCharged() returns()
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) CollectFeeCharged(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "collectFeeCharged")
}

// CollectFeeCharged is a paid mutator transaction binding the contract method 0xb74d60a9.
//
// Solidity: function collectFeeCharged() returns()
func (_IzumiLegacyPool *IzumiLegacyPoolSession) CollectFeeCharged() (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.CollectFeeCharged(&_IzumiLegacyPool.TransactOpts)
}

// CollectFeeCharged is a paid mutator transaction binding the contract method 0xb74d60a9.
//
// Solidity: function collectFeeCharged() returns()
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) CollectFeeCharged() (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.CollectFeeCharged(&_IzumiLegacyPool.TransactOpts)
}

// CollectLimOrder is a paid mutator transaction binding the contract method 0x6ad1718f.
//
// Solidity: function collectLimOrder(address recipient, int24 point, uint128 collectDec, uint128 collectEarn, bool isEarnY) returns(uint128 actualCollectDec, uint128 actualCollectEarn)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) CollectLimOrder(opts *bind.TransactOpts, recipient common.Address, point *big.Int, collectDec *big.Int, collectEarn *big.Int, isEarnY bool) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "collectLimOrder", recipient, point, collectDec, collectEarn, isEarnY)
}

// CollectLimOrder is a paid mutator transaction binding the contract method 0x6ad1718f.
//
// Solidity: function collectLimOrder(address recipient, int24 point, uint128 collectDec, uint128 collectEarn, bool isEarnY) returns(uint128 actualCollectDec, uint128 actualCollectEarn)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) CollectLimOrder(recipient common.Address, point *big.Int, collectDec *big.Int, collectEarn *big.Int, isEarnY bool) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.CollectLimOrder(&_IzumiLegacyPool.TransactOpts, recipient, point, collectDec, collectEarn, isEarnY)
}

// CollectLimOrder is a paid mutator transaction binding the contract method 0x6ad1718f.
//
// Solidity: function collectLimOrder(address recipient, int24 point, uint128 collectDec, uint128 collectEarn, bool isEarnY) returns(uint128 actualCollectDec, uint128 actualCollectEarn)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) CollectLimOrder(recipient common.Address, point *big.Int, collectDec *big.Int, collectEarn *big.Int, isEarnY bool) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.CollectLimOrder(&_IzumiLegacyPool.TransactOpts, recipient, point, collectDec, collectEarn, isEarnY)
}

// DecLimOrderWithX is a paid mutator transaction binding the contract method 0x4cd70e91.
//
// Solidity: function decLimOrderWithX(int24 point, uint128 deltaX) returns(uint128 actualDeltaX)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) DecLimOrderWithX(opts *bind.TransactOpts, point *big.Int, deltaX *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "decLimOrderWithX", point, deltaX)
}

// DecLimOrderWithX is a paid mutator transaction binding the contract method 0x4cd70e91.
//
// Solidity: function decLimOrderWithX(int24 point, uint128 deltaX) returns(uint128 actualDeltaX)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) DecLimOrderWithX(point *big.Int, deltaX *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.DecLimOrderWithX(&_IzumiLegacyPool.TransactOpts, point, deltaX)
}

// DecLimOrderWithX is a paid mutator transaction binding the contract method 0x4cd70e91.
//
// Solidity: function decLimOrderWithX(int24 point, uint128 deltaX) returns(uint128 actualDeltaX)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) DecLimOrderWithX(point *big.Int, deltaX *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.DecLimOrderWithX(&_IzumiLegacyPool.TransactOpts, point, deltaX)
}

// DecLimOrderWithY is a paid mutator transaction binding the contract method 0x62c944ca.
//
// Solidity: function decLimOrderWithY(int24 point, uint128 deltaY) returns(uint128 actualDeltaY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) DecLimOrderWithY(opts *bind.TransactOpts, point *big.Int, deltaY *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "decLimOrderWithY", point, deltaY)
}

// DecLimOrderWithY is a paid mutator transaction binding the contract method 0x62c944ca.
//
// Solidity: function decLimOrderWithY(int24 point, uint128 deltaY) returns(uint128 actualDeltaY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) DecLimOrderWithY(point *big.Int, deltaY *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.DecLimOrderWithY(&_IzumiLegacyPool.TransactOpts, point, deltaY)
}

// DecLimOrderWithY is a paid mutator transaction binding the contract method 0x62c944ca.
//
// Solidity: function decLimOrderWithY(int24 point, uint128 deltaY) returns(uint128 actualDeltaY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) DecLimOrderWithY(point *big.Int, deltaY *big.Int) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.DecLimOrderWithY(&_IzumiLegacyPool.TransactOpts, point, deltaY)
}

// ExpandObservationQueue is a paid mutator transaction binding the contract method 0x17fdacb9.
//
// Solidity: function expandObservationQueue(uint16 newNextQueueLen) returns()
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) ExpandObservationQueue(opts *bind.TransactOpts, newNextQueueLen uint16) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "expandObservationQueue", newNextQueueLen)
}

// ExpandObservationQueue is a paid mutator transaction binding the contract method 0x17fdacb9.
//
// Solidity: function expandObservationQueue(uint16 newNextQueueLen) returns()
func (_IzumiLegacyPool *IzumiLegacyPoolSession) ExpandObservationQueue(newNextQueueLen uint16) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.ExpandObservationQueue(&_IzumiLegacyPool.TransactOpts, newNextQueueLen)
}

// ExpandObservationQueue is a paid mutator transaction binding the contract method 0x17fdacb9.
//
// Solidity: function expandObservationQueue(uint16 newNextQueueLen) returns()
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) ExpandObservationQueue(newNextQueueLen uint16) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.ExpandObservationQueue(&_IzumiLegacyPool.TransactOpts, newNextQueueLen)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amountX, uint256 amountY, bytes data) returns()
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) Flash(opts *bind.TransactOpts, recipient common.Address, amountX *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "flash", recipient, amountX, amountY, data)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amountX, uint256 amountY, bytes data) returns()
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Flash(recipient common.Address, amountX *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.Flash(&_IzumiLegacyPool.TransactOpts, recipient, amountX, amountY, data)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amountX, uint256 amountY, bytes data) returns()
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) Flash(recipient common.Address, amountX *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.Flash(&_IzumiLegacyPool.TransactOpts, recipient, amountX, amountY, data)
}

// Mint is a paid mutator transaction binding the contract method 0x3c8a7d8d.
//
// Solidity: function mint(address recipient, int24 leftPt, int24 rightPt, uint128 liquidDelta, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) Mint(opts *bind.TransactOpts, recipient common.Address, leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "mint", recipient, leftPt, rightPt, liquidDelta, data)
}

// Mint is a paid mutator transaction binding the contract method 0x3c8a7d8d.
//
// Solidity: function mint(address recipient, int24 leftPt, int24 rightPt, uint128 liquidDelta, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) Mint(recipient common.Address, leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.Mint(&_IzumiLegacyPool.TransactOpts, recipient, leftPt, rightPt, liquidDelta, data)
}

// Mint is a paid mutator transaction binding the contract method 0x3c8a7d8d.
//
// Solidity: function mint(address recipient, int24 leftPt, int24 rightPt, uint128 liquidDelta, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) Mint(recipient common.Address, leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.Mint(&_IzumiLegacyPool.TransactOpts, recipient, leftPt, rightPt, liquidDelta, data)
}

// SwapX2Y is a paid mutator transaction binding the contract method 0x857f812f.
//
// Solidity: function swapX2Y(address recipient, uint128 amount, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) SwapX2Y(opts *bind.TransactOpts, recipient common.Address, amount *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "swapX2Y", recipient, amount, lowPt, data)
}

// SwapX2Y is a paid mutator transaction binding the contract method 0x857f812f.
//
// Solidity: function swapX2Y(address recipient, uint128 amount, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) SwapX2Y(recipient common.Address, amount *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.SwapX2Y(&_IzumiLegacyPool.TransactOpts, recipient, amount, lowPt, data)
}

// SwapX2Y is a paid mutator transaction binding the contract method 0x857f812f.
//
// Solidity: function swapX2Y(address recipient, uint128 amount, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) SwapX2Y(recipient common.Address, amount *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.SwapX2Y(&_IzumiLegacyPool.TransactOpts, recipient, amount, lowPt, data)
}

// SwapX2YDesireY is a paid mutator transaction binding the contract method 0x59dd1436.
//
// Solidity: function swapX2YDesireY(address recipient, uint128 desireY, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) SwapX2YDesireY(opts *bind.TransactOpts, recipient common.Address, desireY *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "swapX2YDesireY", recipient, desireY, lowPt, data)
}

// SwapX2YDesireY is a paid mutator transaction binding the contract method 0x59dd1436.
//
// Solidity: function swapX2YDesireY(address recipient, uint128 desireY, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) SwapX2YDesireY(recipient common.Address, desireY *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.SwapX2YDesireY(&_IzumiLegacyPool.TransactOpts, recipient, desireY, lowPt, data)
}

// SwapX2YDesireY is a paid mutator transaction binding the contract method 0x59dd1436.
//
// Solidity: function swapX2YDesireY(address recipient, uint128 desireY, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) SwapX2YDesireY(recipient common.Address, desireY *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.SwapX2YDesireY(&_IzumiLegacyPool.TransactOpts, recipient, desireY, lowPt, data)
}

// SwapY2X is a paid mutator transaction binding the contract method 0x2c481252.
//
// Solidity: function swapY2X(address recipient, uint128 amount, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) SwapY2X(opts *bind.TransactOpts, recipient common.Address, amount *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "swapY2X", recipient, amount, highPt, data)
}

// SwapY2X is a paid mutator transaction binding the contract method 0x2c481252.
//
// Solidity: function swapY2X(address recipient, uint128 amount, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) SwapY2X(recipient common.Address, amount *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.SwapY2X(&_IzumiLegacyPool.TransactOpts, recipient, amount, highPt, data)
}

// SwapY2X is a paid mutator transaction binding the contract method 0x2c481252.
//
// Solidity: function swapY2X(address recipient, uint128 amount, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) SwapY2X(recipient common.Address, amount *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.SwapY2X(&_IzumiLegacyPool.TransactOpts, recipient, amount, highPt, data)
}

// SwapY2XDesireX is a paid mutator transaction binding the contract method 0xf094685a.
//
// Solidity: function swapY2XDesireX(address recipient, uint128 desireX, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactor) SwapY2XDesireX(opts *bind.TransactOpts, recipient common.Address, desireX *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.contract.Transact(opts, "swapY2XDesireX", recipient, desireX, highPt, data)
}

// SwapY2XDesireX is a paid mutator transaction binding the contract method 0xf094685a.
//
// Solidity: function swapY2XDesireX(address recipient, uint128 desireX, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolSession) SwapY2XDesireX(recipient common.Address, desireX *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.SwapY2XDesireX(&_IzumiLegacyPool.TransactOpts, recipient, desireX, highPt, data)
}

// SwapY2XDesireX is a paid mutator transaction binding the contract method 0xf094685a.
//
// Solidity: function swapY2XDesireX(address recipient, uint128 desireX, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolTransactorSession) SwapY2XDesireX(recipient common.Address, desireX *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiLegacyPool.Contract.SwapY2XDesireX(&_IzumiLegacyPool.TransactOpts, recipient, desireX, highPt, data)
}

// IzumiLegacyPoolAddLimitOrderIterator is returned from FilterAddLimitOrder and is used to iterate over the raw logs and unpacked data for AddLimitOrder events raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolAddLimitOrderIterator struct {
	Event *IzumiLegacyPoolAddLimitOrder // Event containing the contract specifics and raw log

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
func (it *IzumiLegacyPoolAddLimitOrderIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiLegacyPoolAddLimitOrder)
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
		it.Event = new(IzumiLegacyPoolAddLimitOrder)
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
func (it *IzumiLegacyPoolAddLimitOrderIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiLegacyPoolAddLimitOrderIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiLegacyPoolAddLimitOrder represents a AddLimitOrder event raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolAddLimitOrder struct {
	Amount     *big.Int
	Point      *big.Int
	SellXEarnY bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAddLimitOrder is a free log retrieval operation binding the contract event 0x79f3811dd9e0c504721e5c7fb14b12345c3c4d493ccef81f3ce2c681e510893d.
//
// Solidity: event AddLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) FilterAddLimitOrder(opts *bind.FilterOpts) (*IzumiLegacyPoolAddLimitOrderIterator, error) {

	logs, sub, err := _IzumiLegacyPool.contract.FilterLogs(opts, "AddLimitOrder")
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolAddLimitOrderIterator{contract: _IzumiLegacyPool.contract, event: "AddLimitOrder", logs: logs, sub: sub}, nil
}

// WatchAddLimitOrder is a free log subscription operation binding the contract event 0x79f3811dd9e0c504721e5c7fb14b12345c3c4d493ccef81f3ce2c681e510893d.
//
// Solidity: event AddLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) WatchAddLimitOrder(opts *bind.WatchOpts, sink chan<- *IzumiLegacyPoolAddLimitOrder) (event.Subscription, error) {

	logs, sub, err := _IzumiLegacyPool.contract.WatchLogs(opts, "AddLimitOrder")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiLegacyPoolAddLimitOrder)
				if err := _IzumiLegacyPool.contract.UnpackLog(event, "AddLimitOrder", log); err != nil {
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

// ParseAddLimitOrder is a log parse operation binding the contract event 0x79f3811dd9e0c504721e5c7fb14b12345c3c4d493ccef81f3ce2c681e510893d.
//
// Solidity: event AddLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) ParseAddLimitOrder(log types.Log) (*IzumiLegacyPoolAddLimitOrder, error) {
	event := new(IzumiLegacyPoolAddLimitOrder)
	if err := _IzumiLegacyPool.contract.UnpackLog(event, "AddLimitOrder", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiLegacyPoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolBurnIterator struct {
	Event *IzumiLegacyPoolBurn // Event containing the contract specifics and raw log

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
func (it *IzumiLegacyPoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiLegacyPoolBurn)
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
		it.Event = new(IzumiLegacyPoolBurn)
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
func (it *IzumiLegacyPoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiLegacyPoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiLegacyPoolBurn represents a Burn event raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolBurn struct {
	Owner      common.Address
	LeftPoint  *big.Int
	RightPoint *big.Int
	Liquidity  *big.Int
	AmountX    *big.Int
	AmountY    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterBurn is a free log retrieval operation binding the contract event 0x0c396cd989a39f4459b5fa1aed6a9a8dcdbc45908acfd67e028cd568da98982c.
//
// Solidity: event Burn(address indexed owner, int24 indexed leftPoint, int24 indexed rightPoint, uint128 liquidity, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) FilterBurn(opts *bind.FilterOpts, owner []common.Address, leftPoint []*big.Int, rightPoint []*big.Int) (*IzumiLegacyPoolBurnIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var leftPointRule []interface{}
	for _, leftPointItem := range leftPoint {
		leftPointRule = append(leftPointRule, leftPointItem)
	}
	var rightPointRule []interface{}
	for _, rightPointItem := range rightPoint {
		rightPointRule = append(rightPointRule, rightPointItem)
	}

	logs, sub, err := _IzumiLegacyPool.contract.FilterLogs(opts, "Burn", ownerRule, leftPointRule, rightPointRule)
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolBurnIterator{contract: _IzumiLegacyPool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0x0c396cd989a39f4459b5fa1aed6a9a8dcdbc45908acfd67e028cd568da98982c.
//
// Solidity: event Burn(address indexed owner, int24 indexed leftPoint, int24 indexed rightPoint, uint128 liquidity, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *IzumiLegacyPoolBurn, owner []common.Address, leftPoint []*big.Int, rightPoint []*big.Int) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var leftPointRule []interface{}
	for _, leftPointItem := range leftPoint {
		leftPointRule = append(leftPointRule, leftPointItem)
	}
	var rightPointRule []interface{}
	for _, rightPointItem := range rightPoint {
		rightPointRule = append(rightPointRule, rightPointItem)
	}

	logs, sub, err := _IzumiLegacyPool.contract.WatchLogs(opts, "Burn", ownerRule, leftPointRule, rightPointRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiLegacyPoolBurn)
				if err := _IzumiLegacyPool.contract.UnpackLog(event, "Burn", log); err != nil {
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

// ParseBurn is a log parse operation binding the contract event 0x0c396cd989a39f4459b5fa1aed6a9a8dcdbc45908acfd67e028cd568da98982c.
//
// Solidity: event Burn(address indexed owner, int24 indexed leftPoint, int24 indexed rightPoint, uint128 liquidity, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) ParseBurn(log types.Log) (*IzumiLegacyPoolBurn, error) {
	event := new(IzumiLegacyPoolBurn)
	if err := _IzumiLegacyPool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiLegacyPoolDecLimitOrderIterator is returned from FilterDecLimitOrder and is used to iterate over the raw logs and unpacked data for DecLimitOrder events raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolDecLimitOrderIterator struct {
	Event *IzumiLegacyPoolDecLimitOrder // Event containing the contract specifics and raw log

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
func (it *IzumiLegacyPoolDecLimitOrderIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiLegacyPoolDecLimitOrder)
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
		it.Event = new(IzumiLegacyPoolDecLimitOrder)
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
func (it *IzumiLegacyPoolDecLimitOrderIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiLegacyPoolDecLimitOrderIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiLegacyPoolDecLimitOrder represents a DecLimitOrder event raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolDecLimitOrder struct {
	Amount     *big.Int
	Point      *big.Int
	SellXEarnY bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDecLimitOrder is a free log retrieval operation binding the contract event 0x1337302f348e2dfa78ea23d72aeb8b90c33c3199ed8ea4ccc43bb4b8c8e05eea.
//
// Solidity: event DecLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) FilterDecLimitOrder(opts *bind.FilterOpts) (*IzumiLegacyPoolDecLimitOrderIterator, error) {

	logs, sub, err := _IzumiLegacyPool.contract.FilterLogs(opts, "DecLimitOrder")
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolDecLimitOrderIterator{contract: _IzumiLegacyPool.contract, event: "DecLimitOrder", logs: logs, sub: sub}, nil
}

// WatchDecLimitOrder is a free log subscription operation binding the contract event 0x1337302f348e2dfa78ea23d72aeb8b90c33c3199ed8ea4ccc43bb4b8c8e05eea.
//
// Solidity: event DecLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) WatchDecLimitOrder(opts *bind.WatchOpts, sink chan<- *IzumiLegacyPoolDecLimitOrder) (event.Subscription, error) {

	logs, sub, err := _IzumiLegacyPool.contract.WatchLogs(opts, "DecLimitOrder")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiLegacyPoolDecLimitOrder)
				if err := _IzumiLegacyPool.contract.UnpackLog(event, "DecLimitOrder", log); err != nil {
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

// ParseDecLimitOrder is a log parse operation binding the contract event 0x1337302f348e2dfa78ea23d72aeb8b90c33c3199ed8ea4ccc43bb4b8c8e05eea.
//
// Solidity: event DecLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) ParseDecLimitOrder(log types.Log) (*IzumiLegacyPoolDecLimitOrder, error) {
	event := new(IzumiLegacyPoolDecLimitOrder)
	if err := _IzumiLegacyPool.contract.UnpackLog(event, "DecLimitOrder", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiLegacyPoolFlashIterator is returned from FilterFlash and is used to iterate over the raw logs and unpacked data for Flash events raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolFlashIterator struct {
	Event *IzumiLegacyPoolFlash // Event containing the contract specifics and raw log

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
func (it *IzumiLegacyPoolFlashIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiLegacyPoolFlash)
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
		it.Event = new(IzumiLegacyPoolFlash)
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
func (it *IzumiLegacyPoolFlashIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiLegacyPoolFlashIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiLegacyPoolFlash represents a Flash event raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolFlash struct {
	Sender    common.Address
	Recipient common.Address
	AmountX   *big.Int
	AmountY   *big.Int
	PaidX     *big.Int
	PaidY     *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterFlash is a free log retrieval operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY, uint256 paidX, uint256 paidY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) FilterFlash(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*IzumiLegacyPoolFlashIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _IzumiLegacyPool.contract.FilterLogs(opts, "Flash", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolFlashIterator{contract: _IzumiLegacyPool.contract, event: "Flash", logs: logs, sub: sub}, nil
}

// WatchFlash is a free log subscription operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY, uint256 paidX, uint256 paidY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) WatchFlash(opts *bind.WatchOpts, sink chan<- *IzumiLegacyPoolFlash, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _IzumiLegacyPool.contract.WatchLogs(opts, "Flash", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiLegacyPoolFlash)
				if err := _IzumiLegacyPool.contract.UnpackLog(event, "Flash", log); err != nil {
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

// ParseFlash is a log parse operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY, uint256 paidX, uint256 paidY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) ParseFlash(log types.Log) (*IzumiLegacyPoolFlash, error) {
	event := new(IzumiLegacyPoolFlash)
	if err := _IzumiLegacyPool.contract.UnpackLog(event, "Flash", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiLegacyPoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolMintIterator struct {
	Event *IzumiLegacyPoolMint // Event containing the contract specifics and raw log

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
func (it *IzumiLegacyPoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiLegacyPoolMint)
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
		it.Event = new(IzumiLegacyPoolMint)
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
func (it *IzumiLegacyPoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiLegacyPoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiLegacyPoolMint represents a Mint event raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolMint struct {
	Sender     common.Address
	Owner      common.Address
	LeftPoint  *big.Int
	RightPoint *big.Int
	Liquidity  *big.Int
	AmountX    *big.Int
	AmountY    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterMint is a free log retrieval operation binding the contract event 0x7a53080ba414158be7ec69b987b5fb7d07dee101fe85488f0853ae16239d0bde.
//
// Solidity: event Mint(address sender, address indexed owner, int24 indexed leftPoint, int24 indexed rightPoint, uint128 liquidity, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) FilterMint(opts *bind.FilterOpts, owner []common.Address, leftPoint []*big.Int, rightPoint []*big.Int) (*IzumiLegacyPoolMintIterator, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var leftPointRule []interface{}
	for _, leftPointItem := range leftPoint {
		leftPointRule = append(leftPointRule, leftPointItem)
	}
	var rightPointRule []interface{}
	for _, rightPointItem := range rightPoint {
		rightPointRule = append(rightPointRule, rightPointItem)
	}

	logs, sub, err := _IzumiLegacyPool.contract.FilterLogs(opts, "Mint", ownerRule, leftPointRule, rightPointRule)
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolMintIterator{contract: _IzumiLegacyPool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x7a53080ba414158be7ec69b987b5fb7d07dee101fe85488f0853ae16239d0bde.
//
// Solidity: event Mint(address sender, address indexed owner, int24 indexed leftPoint, int24 indexed rightPoint, uint128 liquidity, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *IzumiLegacyPoolMint, owner []common.Address, leftPoint []*big.Int, rightPoint []*big.Int) (event.Subscription, error) {

	var ownerRule []interface{}
	for _, ownerItem := range owner {
		ownerRule = append(ownerRule, ownerItem)
	}
	var leftPointRule []interface{}
	for _, leftPointItem := range leftPoint {
		leftPointRule = append(leftPointRule, leftPointItem)
	}
	var rightPointRule []interface{}
	for _, rightPointItem := range rightPoint {
		rightPointRule = append(rightPointRule, rightPointItem)
	}

	logs, sub, err := _IzumiLegacyPool.contract.WatchLogs(opts, "Mint", ownerRule, leftPointRule, rightPointRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiLegacyPoolMint)
				if err := _IzumiLegacyPool.contract.UnpackLog(event, "Mint", log); err != nil {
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

// ParseMint is a log parse operation binding the contract event 0x7a53080ba414158be7ec69b987b5fb7d07dee101fe85488f0853ae16239d0bde.
//
// Solidity: event Mint(address sender, address indexed owner, int24 indexed leftPoint, int24 indexed rightPoint, uint128 liquidity, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) ParseMint(log types.Log) (*IzumiLegacyPoolMint, error) {
	event := new(IzumiLegacyPoolMint)
	if err := _IzumiLegacyPool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiLegacyPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolSwapIterator struct {
	Event *IzumiLegacyPoolSwap // Event containing the contract specifics and raw log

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
func (it *IzumiLegacyPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiLegacyPoolSwap)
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
		it.Event = new(IzumiLegacyPoolSwap)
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
func (it *IzumiLegacyPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiLegacyPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiLegacyPoolSwap represents a Swap event raised by the IzumiLegacyPool contract.
type IzumiLegacyPoolSwap struct {
	TokenX     common.Address
	TokenY     common.Address
	Fee        *big.Int
	SellXEarnY bool
	AmountX    *big.Int
	AmountY    *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterSwap is a free log retrieval operation binding the contract event 0xe7779a36a28ae0e49bcbd9fcf57286fb607699c0c339c202e92495640505613e.
//
// Solidity: event Swap(address indexed tokenX, address indexed tokenY, uint24 indexed fee, bool sellXEarnY, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) FilterSwap(opts *bind.FilterOpts, tokenX []common.Address, tokenY []common.Address, fee []*big.Int) (*IzumiLegacyPoolSwapIterator, error) {

	var tokenXRule []interface{}
	for _, tokenXItem := range tokenX {
		tokenXRule = append(tokenXRule, tokenXItem)
	}
	var tokenYRule []interface{}
	for _, tokenYItem := range tokenY {
		tokenYRule = append(tokenYRule, tokenYItem)
	}
	var feeRule []interface{}
	for _, feeItem := range fee {
		feeRule = append(feeRule, feeItem)
	}

	logs, sub, err := _IzumiLegacyPool.contract.FilterLogs(opts, "Swap", tokenXRule, tokenYRule, feeRule)
	if err != nil {
		return nil, err
	}
	return &IzumiLegacyPoolSwapIterator{contract: _IzumiLegacyPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xe7779a36a28ae0e49bcbd9fcf57286fb607699c0c339c202e92495640505613e.
//
// Solidity: event Swap(address indexed tokenX, address indexed tokenY, uint24 indexed fee, bool sellXEarnY, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *IzumiLegacyPoolSwap, tokenX []common.Address, tokenY []common.Address, fee []*big.Int) (event.Subscription, error) {

	var tokenXRule []interface{}
	for _, tokenXItem := range tokenX {
		tokenXRule = append(tokenXRule, tokenXItem)
	}
	var tokenYRule []interface{}
	for _, tokenYItem := range tokenY {
		tokenYRule = append(tokenYRule, tokenYItem)
	}
	var feeRule []interface{}
	for _, feeItem := range fee {
		feeRule = append(feeRule, feeItem)
	}

	logs, sub, err := _IzumiLegacyPool.contract.WatchLogs(opts, "Swap", tokenXRule, tokenYRule, feeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiLegacyPoolSwap)
				if err := _IzumiLegacyPool.contract.UnpackLog(event, "Swap", log); err != nil {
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

// ParseSwap is a log parse operation binding the contract event 0xe7779a36a28ae0e49bcbd9fcf57286fb607699c0c339c202e92495640505613e.
//
// Solidity: event Swap(address indexed tokenX, address indexed tokenY, uint24 indexed fee, bool sellXEarnY, uint256 amountX, uint256 amountY)
func (_IzumiLegacyPool *IzumiLegacyPoolFilterer) ParseSwap(log types.Log) (*IzumiLegacyPoolSwap, error) {
	event := new(IzumiLegacyPoolSwap)
	if err := _IzumiLegacyPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
