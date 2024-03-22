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

// IiZiSwapPoolLimitOrderStruct is an auto generated low-level Go binding around an user-defined struct.
type IiZiSwapPoolLimitOrderStruct struct {
	SellingX *big.Int
	EarnY    *big.Int
	AccEarnY *big.Int
	SellingY *big.Int
	EarnX    *big.Int
	AccEarnX *big.Int
}

// IzumiPoolMetaData contains all meta data concerning the IzumiPool contract.
var IzumiPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_factory\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenX\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_tokenY\",\"type\":\"address\"},{\"internalType\":\"uint24\",\"name\":\"_fee\",\"type\":\"uint24\"},{\"internalType\":\"int24\",\"name\":\"currentPoint\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"_pointDelta\",\"type\":\"int24\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"sellXEarnY\",\"type\":\"bool\"}],\"name\":\"AddLimitOrder\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"leftPoint\",\"type\":\"int24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"rightPoint\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"Burn\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"sellXEarnY\",\"type\":\"bool\"}],\"name\":\"DecLimitOrder\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"paidX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"paidY\",\"type\":\"uint256\"}],\"name\":\"Flash\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"leftPoint\",\"type\":\"int24\"},{\"indexed\":true,\"internalType\":\"int24\",\"name\":\"rightPoint\",\"type\":\"int24\"},{\"indexed\":false,\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"Mint\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenX\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"tokenY\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"uint24\",\"name\":\"fee\",\"type\":\"uint24\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"sellXEarnY\",\"type\":\"bool\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"name\":\"Swap\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"amountX\",\"type\":\"uint128\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"addLimOrderWithX\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"orderX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"acquireY\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"amountY\",\"type\":\"uint128\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"addLimOrderWithY\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"orderY\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"acquireX\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"assignX\",\"type\":\"uint128\"}],\"name\":\"assignLimOrderEarnX\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualAssignX\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"assignY\",\"type\":\"uint128\"}],\"name\":\"assignLimOrderEarnY\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualAssignY\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"leftPt\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPt\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"liquidDelta\",\"type\":\"uint128\"}],\"name\":\"burn\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"leftPt\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPt\",\"type\":\"int24\"},{\"internalType\":\"uint256\",\"name\":\"amountXLim\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountYLim\",\"type\":\"uint256\"}],\"name\":\"collect\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"actualAmountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"actualAmountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"collectFeeCharged\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"collectDec\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"collectEarn\",\"type\":\"uint128\"},{\"internalType\":\"bool\",\"name\":\"isEarnY\",\"type\":\"bool\"}],\"name\":\"collectLimOrder\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualCollectDec\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"actualCollectEarn\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"deltaX\",\"type\":\"uint128\"}],\"name\":\"decLimOrderWithX\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualDeltaX\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"point\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"deltaY\",\"type\":\"uint128\"}],\"name\":\"decLimOrderWithY\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"actualDeltaY\",\"type\":\"uint128\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint16\",\"name\":\"newNextQueueLen\",\"type\":\"uint16\"}],\"name\":\"expandObservationQueue\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"factory\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"fee\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeChargePercent\",\"outputs\":[{\"internalType\":\"uint24\",\"name\":\"\",\"type\":\"uint24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeScaleX_128\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"feeScaleY_128\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"flash\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"leftMostPt\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"limitOrderData\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"sellingX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnY\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"accEarnY\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"sellingY\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnX\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"accEarnX\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"leftPoint\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPoint\",\"type\":\"int24\"}],\"name\":\"limitOrderSnapshot\",\"outputs\":[{\"components\":[{\"internalType\":\"uint128\",\"name\":\"sellingX\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnY\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"accEarnY\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"sellingY\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnX\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"accEarnX\",\"type\":\"uint256\"}],\"internalType\":\"structIiZiSwapPool.LimitOrderStruct[]\",\"name\":\"limitOrders\",\"type\":\"tuple[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"liquidity\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"uint256\",\"name\":\"lastFeeScaleX_128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"lastFeeScaleY_128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenOwedX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"tokenOwedY\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"leftPoint\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPoint\",\"type\":\"int24\"}],\"name\":\"liquiditySnapshot\",\"outputs\":[{\"internalType\":\"int128[]\",\"name\":\"deltaLiquidities\",\"type\":\"int128[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"maxLiquidPt\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"int24\",\"name\":\"leftPt\",\"type\":\"int24\"},{\"internalType\":\"int24\",\"name\":\"rightPt\",\"type\":\"int24\"},{\"internalType\":\"uint128\",\"name\":\"liquidDelta\",\"type\":\"uint128\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"mint\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"name\":\"observations\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"timestamp\",\"type\":\"uint32\"},{\"internalType\":\"int56\",\"name\":\"accPoint\",\"type\":\"int56\"},{\"internalType\":\"bool\",\"name\":\"init\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"secondsAgos\",\"type\":\"uint32[]\"}],\"name\":\"observe\",\"outputs\":[{\"internalType\":\"int56[]\",\"name\":\"accPoints\",\"type\":\"int56[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"orderOrEndpoint\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int16\",\"name\":\"\",\"type\":\"int16\"}],\"name\":\"pointBitmap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pointDelta\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"name\":\"points\",\"outputs\":[{\"internalType\":\"uint128\",\"name\":\"liquidSum\",\"type\":\"uint128\"},{\"internalType\":\"int128\",\"name\":\"liquidDelta\",\"type\":\"int128\"},{\"internalType\":\"uint256\",\"name\":\"accFeeXOut_128\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"accFeeYOut_128\",\"type\":\"uint256\"},{\"internalType\":\"bool\",\"name\":\"isEndpt\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rightMostPt\",\"outputs\":[{\"internalType\":\"int24\",\"name\":\"\",\"type\":\"int24\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sqrtRate_96\",\"outputs\":[{\"internalType\":\"uint160\",\"name\":\"\",\"type\":\"uint160\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"state\",\"outputs\":[{\"internalType\":\"uint160\",\"name\":\"sqrtPrice_96\",\"type\":\"uint160\"},{\"internalType\":\"int24\",\"name\":\"currentPoint\",\"type\":\"int24\"},{\"internalType\":\"uint16\",\"name\":\"observationCurrentIndex\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationQueueLen\",\"type\":\"uint16\"},{\"internalType\":\"uint16\",\"name\":\"observationNextQueueLen\",\"type\":\"uint16\"},{\"internalType\":\"bool\",\"name\":\"locked\",\"type\":\"bool\"},{\"internalType\":\"uint128\",\"name\":\"liquidity\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"liquidityX\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"lowPt\",\"type\":\"int24\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapX2Y\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"desireY\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"lowPt\",\"type\":\"int24\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapX2YDesireY\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"amount\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"highPt\",\"type\":\"int24\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapY2X\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"recipient\",\"type\":\"address\"},{\"internalType\":\"uint128\",\"name\":\"desireX\",\"type\":\"uint128\"},{\"internalType\":\"int24\",\"name\":\"highPt\",\"type\":\"int24\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"swapY2XDesireX\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountX\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"amountY\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenX\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"tokenY\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalFeeXCharged\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalFeeYCharged\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"userEarnX\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lastAccEarn\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"sellingRemain\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"sellingDec\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earn\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnAssign\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"name\":\"userEarnY\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"lastAccEarn\",\"type\":\"uint256\"},{\"internalType\":\"uint128\",\"name\":\"sellingRemain\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"sellingDec\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earn\",\"type\":\"uint128\"},{\"internalType\":\"uint128\",\"name\":\"earnAssign\",\"type\":\"uint128\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IzumiPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use IzumiPoolMetaData.ABI instead.
var IzumiPoolABI = IzumiPoolMetaData.ABI

// IzumiPool is an auto generated Go binding around an Ethereum contract.
type IzumiPool struct {
	IzumiPoolCaller     // Read-only binding to the contract
	IzumiPoolTransactor // Write-only binding to the contract
	IzumiPoolFilterer   // Log filterer for contract events
}

// IzumiPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type IzumiPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IzumiPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IzumiPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IzumiPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IzumiPoolSession struct {
	Contract     *IzumiPool        // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IzumiPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IzumiPoolCallerSession struct {
	Contract *IzumiPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts    // Call options to use throughout this session
}

// IzumiPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IzumiPoolTransactorSession struct {
	Contract     *IzumiPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// IzumiPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type IzumiPoolRaw struct {
	Contract *IzumiPool // Generic contract binding to access the raw methods on
}

// IzumiPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IzumiPoolCallerRaw struct {
	Contract *IzumiPoolCaller // Generic read-only contract binding to access the raw methods on
}

// IzumiPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IzumiPoolTransactorRaw struct {
	Contract *IzumiPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIzumiPool creates a new instance of IzumiPool, bound to a specific deployed contract.
func NewIzumiPool(address common.Address, backend bind.ContractBackend) (*IzumiPool, error) {
	contract, err := bindIzumiPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IzumiPool{IzumiPoolCaller: IzumiPoolCaller{contract: contract}, IzumiPoolTransactor: IzumiPoolTransactor{contract: contract}, IzumiPoolFilterer: IzumiPoolFilterer{contract: contract}}, nil
}

// NewIzumiPoolCaller creates a new read-only instance of IzumiPool, bound to a specific deployed contract.
func NewIzumiPoolCaller(address common.Address, caller bind.ContractCaller) (*IzumiPoolCaller, error) {
	contract, err := bindIzumiPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IzumiPoolCaller{contract: contract}, nil
}

// NewIzumiPoolTransactor creates a new write-only instance of IzumiPool, bound to a specific deployed contract.
func NewIzumiPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*IzumiPoolTransactor, error) {
	contract, err := bindIzumiPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IzumiPoolTransactor{contract: contract}, nil
}

// NewIzumiPoolFilterer creates a new log filterer instance of IzumiPool, bound to a specific deployed contract.
func NewIzumiPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*IzumiPoolFilterer, error) {
	contract, err := bindIzumiPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IzumiPoolFilterer{contract: contract}, nil
}

// bindIzumiPool binds a generic wrapper to an already deployed contract.
func bindIzumiPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IzumiPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IzumiPool *IzumiPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IzumiPool.Contract.IzumiPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IzumiPool *IzumiPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiPool.Contract.IzumiPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IzumiPool *IzumiPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IzumiPool.Contract.IzumiPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IzumiPool *IzumiPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IzumiPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IzumiPool *IzumiPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IzumiPool *IzumiPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IzumiPool.Contract.contract.Transact(opts, method, params...)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_IzumiPool *IzumiPoolCaller) Factory(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "factory")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_IzumiPool *IzumiPoolSession) Factory() (common.Address, error) {
	return _IzumiPool.Contract.Factory(&_IzumiPool.CallOpts)
}

// Factory is a free data retrieval call binding the contract method 0xc45a0155.
//
// Solidity: function factory() view returns(address)
func (_IzumiPool *IzumiPoolCallerSession) Factory() (common.Address, error) {
	return _IzumiPool.Contract.Factory(&_IzumiPool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint24)
func (_IzumiPool *IzumiPoolCaller) Fee(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "fee")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint24)
func (_IzumiPool *IzumiPoolSession) Fee() (*big.Int, error) {
	return _IzumiPool.Contract.Fee(&_IzumiPool.CallOpts)
}

// Fee is a free data retrieval call binding the contract method 0xddca3f43.
//
// Solidity: function fee() view returns(uint24)
func (_IzumiPool *IzumiPoolCallerSession) Fee() (*big.Int, error) {
	return _IzumiPool.Contract.Fee(&_IzumiPool.CallOpts)
}

// FeeChargePercent is a free data retrieval call binding the contract method 0x81794fba.
//
// Solidity: function feeChargePercent() view returns(uint24)
func (_IzumiPool *IzumiPoolCaller) FeeChargePercent(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "feeChargePercent")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeChargePercent is a free data retrieval call binding the contract method 0x81794fba.
//
// Solidity: function feeChargePercent() view returns(uint24)
func (_IzumiPool *IzumiPoolSession) FeeChargePercent() (*big.Int, error) {
	return _IzumiPool.Contract.FeeChargePercent(&_IzumiPool.CallOpts)
}

// FeeChargePercent is a free data retrieval call binding the contract method 0x81794fba.
//
// Solidity: function feeChargePercent() view returns(uint24)
func (_IzumiPool *IzumiPoolCallerSession) FeeChargePercent() (*big.Int, error) {
	return _IzumiPool.Contract.FeeChargePercent(&_IzumiPool.CallOpts)
}

// FeeScaleX128 is a free data retrieval call binding the contract method 0x1aae2e55.
//
// Solidity: function feeScaleX_128() view returns(uint256)
func (_IzumiPool *IzumiPoolCaller) FeeScaleX128(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "feeScaleX_128")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeScaleX128 is a free data retrieval call binding the contract method 0x1aae2e55.
//
// Solidity: function feeScaleX_128() view returns(uint256)
func (_IzumiPool *IzumiPoolSession) FeeScaleX128() (*big.Int, error) {
	return _IzumiPool.Contract.FeeScaleX128(&_IzumiPool.CallOpts)
}

// FeeScaleX128 is a free data retrieval call binding the contract method 0x1aae2e55.
//
// Solidity: function feeScaleX_128() view returns(uint256)
func (_IzumiPool *IzumiPoolCallerSession) FeeScaleX128() (*big.Int, error) {
	return _IzumiPool.Contract.FeeScaleX128(&_IzumiPool.CallOpts)
}

// FeeScaleY128 is a free data retrieval call binding the contract method 0x588e59ae.
//
// Solidity: function feeScaleY_128() view returns(uint256)
func (_IzumiPool *IzumiPoolCaller) FeeScaleY128(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "feeScaleY_128")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// FeeScaleY128 is a free data retrieval call binding the contract method 0x588e59ae.
//
// Solidity: function feeScaleY_128() view returns(uint256)
func (_IzumiPool *IzumiPoolSession) FeeScaleY128() (*big.Int, error) {
	return _IzumiPool.Contract.FeeScaleY128(&_IzumiPool.CallOpts)
}

// FeeScaleY128 is a free data retrieval call binding the contract method 0x588e59ae.
//
// Solidity: function feeScaleY_128() view returns(uint256)
func (_IzumiPool *IzumiPoolCallerSession) FeeScaleY128() (*big.Int, error) {
	return _IzumiPool.Contract.FeeScaleY128(&_IzumiPool.CallOpts)
}

// LeftMostPt is a free data retrieval call binding the contract method 0x537c2d8e.
//
// Solidity: function leftMostPt() view returns(int24)
func (_IzumiPool *IzumiPoolCaller) LeftMostPt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "leftMostPt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// LeftMostPt is a free data retrieval call binding the contract method 0x537c2d8e.
//
// Solidity: function leftMostPt() view returns(int24)
func (_IzumiPool *IzumiPoolSession) LeftMostPt() (*big.Int, error) {
	return _IzumiPool.Contract.LeftMostPt(&_IzumiPool.CallOpts)
}

// LeftMostPt is a free data retrieval call binding the contract method 0x537c2d8e.
//
// Solidity: function leftMostPt() view returns(int24)
func (_IzumiPool *IzumiPoolCallerSession) LeftMostPt() (*big.Int, error) {
	return _IzumiPool.Contract.LeftMostPt(&_IzumiPool.CallOpts)
}

// LimitOrderData is a free data retrieval call binding the contract method 0x8790aca3.
//
// Solidity: function limitOrderData(int24 ) view returns(uint128 sellingX, uint128 earnY, uint256 accEarnY, uint128 sellingY, uint128 earnX, uint256 accEarnX)
func (_IzumiPool *IzumiPoolCaller) LimitOrderData(opts *bind.CallOpts, arg0 *big.Int) (struct {
	SellingX *big.Int
	EarnY    *big.Int
	AccEarnY *big.Int
	SellingY *big.Int
	EarnX    *big.Int
	AccEarnX *big.Int
}, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "limitOrderData", arg0)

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
func (_IzumiPool *IzumiPoolSession) LimitOrderData(arg0 *big.Int) (struct {
	SellingX *big.Int
	EarnY    *big.Int
	AccEarnY *big.Int
	SellingY *big.Int
	EarnX    *big.Int
	AccEarnX *big.Int
}, error) {
	return _IzumiPool.Contract.LimitOrderData(&_IzumiPool.CallOpts, arg0)
}

// LimitOrderData is a free data retrieval call binding the contract method 0x8790aca3.
//
// Solidity: function limitOrderData(int24 ) view returns(uint128 sellingX, uint128 earnY, uint256 accEarnY, uint128 sellingY, uint128 earnX, uint256 accEarnX)
func (_IzumiPool *IzumiPoolCallerSession) LimitOrderData(arg0 *big.Int) (struct {
	SellingX *big.Int
	EarnY    *big.Int
	AccEarnY *big.Int
	SellingY *big.Int
	EarnX    *big.Int
	AccEarnX *big.Int
}, error) {
	return _IzumiPool.Contract.LimitOrderData(&_IzumiPool.CallOpts, arg0)
}

// LimitOrderSnapshot is a free data retrieval call binding the contract method 0x6f73f006.
//
// Solidity: function limitOrderSnapshot(int24 leftPoint, int24 rightPoint) view returns((uint128,uint128,uint256,uint128,uint128,uint256)[] limitOrders)
func (_IzumiPool *IzumiPoolCaller) LimitOrderSnapshot(opts *bind.CallOpts, leftPoint *big.Int, rightPoint *big.Int) ([]IiZiSwapPoolLimitOrderStruct, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "limitOrderSnapshot", leftPoint, rightPoint)

	if err != nil {
		return *new([]IiZiSwapPoolLimitOrderStruct), err
	}

	out0 := *abi.ConvertType(out[0], new([]IiZiSwapPoolLimitOrderStruct)).(*[]IiZiSwapPoolLimitOrderStruct)

	return out0, err

}

// LimitOrderSnapshot is a free data retrieval call binding the contract method 0x6f73f006.
//
// Solidity: function limitOrderSnapshot(int24 leftPoint, int24 rightPoint) view returns((uint128,uint128,uint256,uint128,uint128,uint256)[] limitOrders)
func (_IzumiPool *IzumiPoolSession) LimitOrderSnapshot(leftPoint *big.Int, rightPoint *big.Int) ([]IiZiSwapPoolLimitOrderStruct, error) {
	return _IzumiPool.Contract.LimitOrderSnapshot(&_IzumiPool.CallOpts, leftPoint, rightPoint)
}

// LimitOrderSnapshot is a free data retrieval call binding the contract method 0x6f73f006.
//
// Solidity: function limitOrderSnapshot(int24 leftPoint, int24 rightPoint) view returns((uint128,uint128,uint256,uint128,uint128,uint256)[] limitOrders)
func (_IzumiPool *IzumiPoolCallerSession) LimitOrderSnapshot(leftPoint *big.Int, rightPoint *big.Int) ([]IiZiSwapPoolLimitOrderStruct, error) {
	return _IzumiPool.Contract.LimitOrderSnapshot(&_IzumiPool.CallOpts, leftPoint, rightPoint)
}

// Liquidity is a free data retrieval call binding the contract method 0xb0f59257.
//
// Solidity: function liquidity(bytes32 ) view returns(uint128 liquidity, uint256 lastFeeScaleX_128, uint256 lastFeeScaleY_128, uint256 tokenOwedX, uint256 tokenOwedY)
func (_IzumiPool *IzumiPoolCaller) Liquidity(opts *bind.CallOpts, arg0 [32]byte) (struct {
	Liquidity        *big.Int
	LastFeeScaleX128 *big.Int
	LastFeeScaleY128 *big.Int
	TokenOwedX       *big.Int
	TokenOwedY       *big.Int
}, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "liquidity", arg0)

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
func (_IzumiPool *IzumiPoolSession) Liquidity(arg0 [32]byte) (struct {
	Liquidity        *big.Int
	LastFeeScaleX128 *big.Int
	LastFeeScaleY128 *big.Int
	TokenOwedX       *big.Int
	TokenOwedY       *big.Int
}, error) {
	return _IzumiPool.Contract.Liquidity(&_IzumiPool.CallOpts, arg0)
}

// Liquidity is a free data retrieval call binding the contract method 0xb0f59257.
//
// Solidity: function liquidity(bytes32 ) view returns(uint128 liquidity, uint256 lastFeeScaleX_128, uint256 lastFeeScaleY_128, uint256 tokenOwedX, uint256 tokenOwedY)
func (_IzumiPool *IzumiPoolCallerSession) Liquidity(arg0 [32]byte) (struct {
	Liquidity        *big.Int
	LastFeeScaleX128 *big.Int
	LastFeeScaleY128 *big.Int
	TokenOwedX       *big.Int
	TokenOwedY       *big.Int
}, error) {
	return _IzumiPool.Contract.Liquidity(&_IzumiPool.CallOpts, arg0)
}

// LiquiditySnapshot is a free data retrieval call binding the contract method 0xb14184e6.
//
// Solidity: function liquiditySnapshot(int24 leftPoint, int24 rightPoint) view returns(int128[] deltaLiquidities)
func (_IzumiPool *IzumiPoolCaller) LiquiditySnapshot(opts *bind.CallOpts, leftPoint *big.Int, rightPoint *big.Int) ([]*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "liquiditySnapshot", leftPoint, rightPoint)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// LiquiditySnapshot is a free data retrieval call binding the contract method 0xb14184e6.
//
// Solidity: function liquiditySnapshot(int24 leftPoint, int24 rightPoint) view returns(int128[] deltaLiquidities)
func (_IzumiPool *IzumiPoolSession) LiquiditySnapshot(leftPoint *big.Int, rightPoint *big.Int) ([]*big.Int, error) {
	return _IzumiPool.Contract.LiquiditySnapshot(&_IzumiPool.CallOpts, leftPoint, rightPoint)
}

// LiquiditySnapshot is a free data retrieval call binding the contract method 0xb14184e6.
//
// Solidity: function liquiditySnapshot(int24 leftPoint, int24 rightPoint) view returns(int128[] deltaLiquidities)
func (_IzumiPool *IzumiPoolCallerSession) LiquiditySnapshot(leftPoint *big.Int, rightPoint *big.Int) ([]*big.Int, error) {
	return _IzumiPool.Contract.LiquiditySnapshot(&_IzumiPool.CallOpts, leftPoint, rightPoint)
}

// MaxLiquidPt is a free data retrieval call binding the contract method 0x6d01843b.
//
// Solidity: function maxLiquidPt() view returns(uint128)
func (_IzumiPool *IzumiPoolCaller) MaxLiquidPt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "maxLiquidPt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MaxLiquidPt is a free data retrieval call binding the contract method 0x6d01843b.
//
// Solidity: function maxLiquidPt() view returns(uint128)
func (_IzumiPool *IzumiPoolSession) MaxLiquidPt() (*big.Int, error) {
	return _IzumiPool.Contract.MaxLiquidPt(&_IzumiPool.CallOpts)
}

// MaxLiquidPt is a free data retrieval call binding the contract method 0x6d01843b.
//
// Solidity: function maxLiquidPt() view returns(uint128)
func (_IzumiPool *IzumiPoolCallerSession) MaxLiquidPt() (*big.Int, error) {
	return _IzumiPool.Contract.MaxLiquidPt(&_IzumiPool.CallOpts)
}

// Observations is a free data retrieval call binding the contract method 0x252c09d7.
//
// Solidity: function observations(uint256 ) view returns(uint32 timestamp, int56 accPoint, bool init)
func (_IzumiPool *IzumiPoolCaller) Observations(opts *bind.CallOpts, arg0 *big.Int) (struct {
	Timestamp uint32
	AccPoint  *big.Int
	Init      bool
}, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "observations", arg0)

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
func (_IzumiPool *IzumiPoolSession) Observations(arg0 *big.Int) (struct {
	Timestamp uint32
	AccPoint  *big.Int
	Init      bool
}, error) {
	return _IzumiPool.Contract.Observations(&_IzumiPool.CallOpts, arg0)
}

// Observations is a free data retrieval call binding the contract method 0x252c09d7.
//
// Solidity: function observations(uint256 ) view returns(uint32 timestamp, int56 accPoint, bool init)
func (_IzumiPool *IzumiPoolCallerSession) Observations(arg0 *big.Int) (struct {
	Timestamp uint32
	AccPoint  *big.Int
	Init      bool
}, error) {
	return _IzumiPool.Contract.Observations(&_IzumiPool.CallOpts, arg0)
}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(int56[] accPoints)
func (_IzumiPool *IzumiPoolCaller) Observe(opts *bind.CallOpts, secondsAgos []uint32) ([]*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "observe", secondsAgos)

	if err != nil {
		return *new([]*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new([]*big.Int)).(*[]*big.Int)

	return out0, err

}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(int56[] accPoints)
func (_IzumiPool *IzumiPoolSession) Observe(secondsAgos []uint32) ([]*big.Int, error) {
	return _IzumiPool.Contract.Observe(&_IzumiPool.CallOpts, secondsAgos)
}

// Observe is a free data retrieval call binding the contract method 0x883bdbfd.
//
// Solidity: function observe(uint32[] secondsAgos) view returns(int56[] accPoints)
func (_IzumiPool *IzumiPoolCallerSession) Observe(secondsAgos []uint32) ([]*big.Int, error) {
	return _IzumiPool.Contract.Observe(&_IzumiPool.CallOpts, secondsAgos)
}

// OrderOrEndpoint is a free data retrieval call binding the contract method 0xedcba3b2.
//
// Solidity: function orderOrEndpoint(int24 ) view returns(int24)
func (_IzumiPool *IzumiPoolCaller) OrderOrEndpoint(opts *bind.CallOpts, arg0 *big.Int) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "orderOrEndpoint", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// OrderOrEndpoint is a free data retrieval call binding the contract method 0xedcba3b2.
//
// Solidity: function orderOrEndpoint(int24 ) view returns(int24)
func (_IzumiPool *IzumiPoolSession) OrderOrEndpoint(arg0 *big.Int) (*big.Int, error) {
	return _IzumiPool.Contract.OrderOrEndpoint(&_IzumiPool.CallOpts, arg0)
}

// OrderOrEndpoint is a free data retrieval call binding the contract method 0xedcba3b2.
//
// Solidity: function orderOrEndpoint(int24 ) view returns(int24)
func (_IzumiPool *IzumiPoolCallerSession) OrderOrEndpoint(arg0 *big.Int) (*big.Int, error) {
	return _IzumiPool.Contract.OrderOrEndpoint(&_IzumiPool.CallOpts, arg0)
}

// PointBitmap is a free data retrieval call binding the contract method 0x98a0f72e.
//
// Solidity: function pointBitmap(int16 ) view returns(uint256)
func (_IzumiPool *IzumiPoolCaller) PointBitmap(opts *bind.CallOpts, arg0 int16) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "pointBitmap", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PointBitmap is a free data retrieval call binding the contract method 0x98a0f72e.
//
// Solidity: function pointBitmap(int16 ) view returns(uint256)
func (_IzumiPool *IzumiPoolSession) PointBitmap(arg0 int16) (*big.Int, error) {
	return _IzumiPool.Contract.PointBitmap(&_IzumiPool.CallOpts, arg0)
}

// PointBitmap is a free data retrieval call binding the contract method 0x98a0f72e.
//
// Solidity: function pointBitmap(int16 ) view returns(uint256)
func (_IzumiPool *IzumiPoolCallerSession) PointBitmap(arg0 int16) (*big.Int, error) {
	return _IzumiPool.Contract.PointBitmap(&_IzumiPool.CallOpts, arg0)
}

// PointDelta is a free data retrieval call binding the contract method 0x58c51ce6.
//
// Solidity: function pointDelta() view returns(int24)
func (_IzumiPool *IzumiPoolCaller) PointDelta(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "pointDelta")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// PointDelta is a free data retrieval call binding the contract method 0x58c51ce6.
//
// Solidity: function pointDelta() view returns(int24)
func (_IzumiPool *IzumiPoolSession) PointDelta() (*big.Int, error) {
	return _IzumiPool.Contract.PointDelta(&_IzumiPool.CallOpts)
}

// PointDelta is a free data retrieval call binding the contract method 0x58c51ce6.
//
// Solidity: function pointDelta() view returns(int24)
func (_IzumiPool *IzumiPoolCallerSession) PointDelta() (*big.Int, error) {
	return _IzumiPool.Contract.PointDelta(&_IzumiPool.CallOpts)
}

// Points is a free data retrieval call binding the contract method 0x75c0e0d5.
//
// Solidity: function points(int24 ) view returns(uint128 liquidSum, int128 liquidDelta, uint256 accFeeXOut_128, uint256 accFeeYOut_128, bool isEndpt)
func (_IzumiPool *IzumiPoolCaller) Points(opts *bind.CallOpts, arg0 *big.Int) (struct {
	LiquidSum     *big.Int
	LiquidDelta   *big.Int
	AccFeeXOut128 *big.Int
	AccFeeYOut128 *big.Int
	IsEndpt       bool
}, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "points", arg0)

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
func (_IzumiPool *IzumiPoolSession) Points(arg0 *big.Int) (struct {
	LiquidSum     *big.Int
	LiquidDelta   *big.Int
	AccFeeXOut128 *big.Int
	AccFeeYOut128 *big.Int
	IsEndpt       bool
}, error) {
	return _IzumiPool.Contract.Points(&_IzumiPool.CallOpts, arg0)
}

// Points is a free data retrieval call binding the contract method 0x75c0e0d5.
//
// Solidity: function points(int24 ) view returns(uint128 liquidSum, int128 liquidDelta, uint256 accFeeXOut_128, uint256 accFeeYOut_128, bool isEndpt)
func (_IzumiPool *IzumiPoolCallerSession) Points(arg0 *big.Int) (struct {
	LiquidSum     *big.Int
	LiquidDelta   *big.Int
	AccFeeXOut128 *big.Int
	AccFeeYOut128 *big.Int
	IsEndpt       bool
}, error) {
	return _IzumiPool.Contract.Points(&_IzumiPool.CallOpts, arg0)
}

// RightMostPt is a free data retrieval call binding the contract method 0xd3b16864.
//
// Solidity: function rightMostPt() view returns(int24)
func (_IzumiPool *IzumiPoolCaller) RightMostPt(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "rightMostPt")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RightMostPt is a free data retrieval call binding the contract method 0xd3b16864.
//
// Solidity: function rightMostPt() view returns(int24)
func (_IzumiPool *IzumiPoolSession) RightMostPt() (*big.Int, error) {
	return _IzumiPool.Contract.RightMostPt(&_IzumiPool.CallOpts)
}

// RightMostPt is a free data retrieval call binding the contract method 0xd3b16864.
//
// Solidity: function rightMostPt() view returns(int24)
func (_IzumiPool *IzumiPoolCallerSession) RightMostPt() (*big.Int, error) {
	return _IzumiPool.Contract.RightMostPt(&_IzumiPool.CallOpts)
}

// SqrtRate96 is a free data retrieval call binding the contract method 0x09beabc1.
//
// Solidity: function sqrtRate_96() view returns(uint160)
func (_IzumiPool *IzumiPoolCaller) SqrtRate96(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "sqrtRate_96")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SqrtRate96 is a free data retrieval call binding the contract method 0x09beabc1.
//
// Solidity: function sqrtRate_96() view returns(uint160)
func (_IzumiPool *IzumiPoolSession) SqrtRate96() (*big.Int, error) {
	return _IzumiPool.Contract.SqrtRate96(&_IzumiPool.CallOpts)
}

// SqrtRate96 is a free data retrieval call binding the contract method 0x09beabc1.
//
// Solidity: function sqrtRate_96() view returns(uint160)
func (_IzumiPool *IzumiPoolCallerSession) SqrtRate96() (*big.Int, error) {
	return _IzumiPool.Contract.SqrtRate96(&_IzumiPool.CallOpts)
}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint160 sqrtPrice_96, int24 currentPoint, uint16 observationCurrentIndex, uint16 observationQueueLen, uint16 observationNextQueueLen, bool locked, uint128 liquidity, uint128 liquidityX)
func (_IzumiPool *IzumiPoolCaller) State(opts *bind.CallOpts) (struct {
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
	err := _IzumiPool.contract.Call(opts, &out, "state")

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
func (_IzumiPool *IzumiPoolSession) State() (struct {
	SqrtPrice96             *big.Int
	CurrentPoint            *big.Int
	ObservationCurrentIndex uint16
	ObservationQueueLen     uint16
	ObservationNextQueueLen uint16
	Locked                  bool
	Liquidity               *big.Int
	LiquidityX              *big.Int
}, error) {
	return _IzumiPool.Contract.State(&_IzumiPool.CallOpts)
}

// State is a free data retrieval call binding the contract method 0xc19d93fb.
//
// Solidity: function state() view returns(uint160 sqrtPrice_96, int24 currentPoint, uint16 observationCurrentIndex, uint16 observationQueueLen, uint16 observationNextQueueLen, bool locked, uint128 liquidity, uint128 liquidityX)
func (_IzumiPool *IzumiPoolCallerSession) State() (struct {
	SqrtPrice96             *big.Int
	CurrentPoint            *big.Int
	ObservationCurrentIndex uint16
	ObservationQueueLen     uint16
	ObservationNextQueueLen uint16
	Locked                  bool
	Liquidity               *big.Int
	LiquidityX              *big.Int
}, error) {
	return _IzumiPool.Contract.State(&_IzumiPool.CallOpts)
}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_IzumiPool *IzumiPoolCaller) TokenX(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "tokenX")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_IzumiPool *IzumiPoolSession) TokenX() (common.Address, error) {
	return _IzumiPool.Contract.TokenX(&_IzumiPool.CallOpts)
}

// TokenX is a free data retrieval call binding the contract method 0x16dc165b.
//
// Solidity: function tokenX() view returns(address)
func (_IzumiPool *IzumiPoolCallerSession) TokenX() (common.Address, error) {
	return _IzumiPool.Contract.TokenX(&_IzumiPool.CallOpts)
}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_IzumiPool *IzumiPoolCaller) TokenY(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "tokenY")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_IzumiPool *IzumiPoolSession) TokenY() (common.Address, error) {
	return _IzumiPool.Contract.TokenY(&_IzumiPool.CallOpts)
}

// TokenY is a free data retrieval call binding the contract method 0xb7d19fc4.
//
// Solidity: function tokenY() view returns(address)
func (_IzumiPool *IzumiPoolCallerSession) TokenY() (common.Address, error) {
	return _IzumiPool.Contract.TokenY(&_IzumiPool.CallOpts)
}

// TotalFeeXCharged is a free data retrieval call binding the contract method 0xe556289f.
//
// Solidity: function totalFeeXCharged() view returns(uint256)
func (_IzumiPool *IzumiPoolCaller) TotalFeeXCharged(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "totalFeeXCharged")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalFeeXCharged is a free data retrieval call binding the contract method 0xe556289f.
//
// Solidity: function totalFeeXCharged() view returns(uint256)
func (_IzumiPool *IzumiPoolSession) TotalFeeXCharged() (*big.Int, error) {
	return _IzumiPool.Contract.TotalFeeXCharged(&_IzumiPool.CallOpts)
}

// TotalFeeXCharged is a free data retrieval call binding the contract method 0xe556289f.
//
// Solidity: function totalFeeXCharged() view returns(uint256)
func (_IzumiPool *IzumiPoolCallerSession) TotalFeeXCharged() (*big.Int, error) {
	return _IzumiPool.Contract.TotalFeeXCharged(&_IzumiPool.CallOpts)
}

// TotalFeeYCharged is a free data retrieval call binding the contract method 0x33005cd5.
//
// Solidity: function totalFeeYCharged() view returns(uint256)
func (_IzumiPool *IzumiPoolCaller) TotalFeeYCharged(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "totalFeeYCharged")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalFeeYCharged is a free data retrieval call binding the contract method 0x33005cd5.
//
// Solidity: function totalFeeYCharged() view returns(uint256)
func (_IzumiPool *IzumiPoolSession) TotalFeeYCharged() (*big.Int, error) {
	return _IzumiPool.Contract.TotalFeeYCharged(&_IzumiPool.CallOpts)
}

// TotalFeeYCharged is a free data retrieval call binding the contract method 0x33005cd5.
//
// Solidity: function totalFeeYCharged() view returns(uint256)
func (_IzumiPool *IzumiPoolCallerSession) TotalFeeYCharged() (*big.Int, error) {
	return _IzumiPool.Contract.TotalFeeYCharged(&_IzumiPool.CallOpts)
}

// UserEarnX is a free data retrieval call binding the contract method 0x62ccaafd.
//
// Solidity: function userEarnX(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiPool *IzumiPoolCaller) UserEarnX(opts *bind.CallOpts, arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "userEarnX", arg0)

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
func (_IzumiPool *IzumiPoolSession) UserEarnX(arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	return _IzumiPool.Contract.UserEarnX(&_IzumiPool.CallOpts, arg0)
}

// UserEarnX is a free data retrieval call binding the contract method 0x62ccaafd.
//
// Solidity: function userEarnX(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiPool *IzumiPoolCallerSession) UserEarnX(arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	return _IzumiPool.Contract.UserEarnX(&_IzumiPool.CallOpts, arg0)
}

// UserEarnY is a free data retrieval call binding the contract method 0x1621835f.
//
// Solidity: function userEarnY(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiPool *IzumiPoolCaller) UserEarnY(opts *bind.CallOpts, arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	var out []interface{}
	err := _IzumiPool.contract.Call(opts, &out, "userEarnY", arg0)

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
func (_IzumiPool *IzumiPoolSession) UserEarnY(arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	return _IzumiPool.Contract.UserEarnY(&_IzumiPool.CallOpts, arg0)
}

// UserEarnY is a free data retrieval call binding the contract method 0x1621835f.
//
// Solidity: function userEarnY(bytes32 ) view returns(uint256 lastAccEarn, uint128 sellingRemain, uint128 sellingDec, uint128 earn, uint128 earnAssign)
func (_IzumiPool *IzumiPoolCallerSession) UserEarnY(arg0 [32]byte) (struct {
	LastAccEarn   *big.Int
	SellingRemain *big.Int
	SellingDec    *big.Int
	Earn          *big.Int
	EarnAssign    *big.Int
}, error) {
	return _IzumiPool.Contract.UserEarnY(&_IzumiPool.CallOpts, arg0)
}

// AddLimOrderWithX is a paid mutator transaction binding the contract method 0xff12504e.
//
// Solidity: function addLimOrderWithX(address recipient, int24 point, uint128 amountX, bytes data) returns(uint128 orderX, uint128 acquireY)
func (_IzumiPool *IzumiPoolTransactor) AddLimOrderWithX(opts *bind.TransactOpts, recipient common.Address, point *big.Int, amountX *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "addLimOrderWithX", recipient, point, amountX, data)
}

// AddLimOrderWithX is a paid mutator transaction binding the contract method 0xff12504e.
//
// Solidity: function addLimOrderWithX(address recipient, int24 point, uint128 amountX, bytes data) returns(uint128 orderX, uint128 acquireY)
func (_IzumiPool *IzumiPoolSession) AddLimOrderWithX(recipient common.Address, point *big.Int, amountX *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.AddLimOrderWithX(&_IzumiPool.TransactOpts, recipient, point, amountX, data)
}

// AddLimOrderWithX is a paid mutator transaction binding the contract method 0xff12504e.
//
// Solidity: function addLimOrderWithX(address recipient, int24 point, uint128 amountX, bytes data) returns(uint128 orderX, uint128 acquireY)
func (_IzumiPool *IzumiPoolTransactorSession) AddLimOrderWithX(recipient common.Address, point *big.Int, amountX *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.AddLimOrderWithX(&_IzumiPool.TransactOpts, recipient, point, amountX, data)
}

// AddLimOrderWithY is a paid mutator transaction binding the contract method 0x0e1552f0.
//
// Solidity: function addLimOrderWithY(address recipient, int24 point, uint128 amountY, bytes data) returns(uint128 orderY, uint128 acquireX)
func (_IzumiPool *IzumiPoolTransactor) AddLimOrderWithY(opts *bind.TransactOpts, recipient common.Address, point *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "addLimOrderWithY", recipient, point, amountY, data)
}

// AddLimOrderWithY is a paid mutator transaction binding the contract method 0x0e1552f0.
//
// Solidity: function addLimOrderWithY(address recipient, int24 point, uint128 amountY, bytes data) returns(uint128 orderY, uint128 acquireX)
func (_IzumiPool *IzumiPoolSession) AddLimOrderWithY(recipient common.Address, point *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.AddLimOrderWithY(&_IzumiPool.TransactOpts, recipient, point, amountY, data)
}

// AddLimOrderWithY is a paid mutator transaction binding the contract method 0x0e1552f0.
//
// Solidity: function addLimOrderWithY(address recipient, int24 point, uint128 amountY, bytes data) returns(uint128 orderY, uint128 acquireX)
func (_IzumiPool *IzumiPoolTransactorSession) AddLimOrderWithY(recipient common.Address, point *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.AddLimOrderWithY(&_IzumiPool.TransactOpts, recipient, point, amountY, data)
}

// AssignLimOrderEarnX is a paid mutator transaction binding the contract method 0xcedb2a6c.
//
// Solidity: function assignLimOrderEarnX(int24 point, uint128 assignX) returns(uint128 actualAssignX)
func (_IzumiPool *IzumiPoolTransactor) AssignLimOrderEarnX(opts *bind.TransactOpts, point *big.Int, assignX *big.Int) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "assignLimOrderEarnX", point, assignX)
}

// AssignLimOrderEarnX is a paid mutator transaction binding the contract method 0xcedb2a6c.
//
// Solidity: function assignLimOrderEarnX(int24 point, uint128 assignX) returns(uint128 actualAssignX)
func (_IzumiPool *IzumiPoolSession) AssignLimOrderEarnX(point *big.Int, assignX *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.AssignLimOrderEarnX(&_IzumiPool.TransactOpts, point, assignX)
}

// AssignLimOrderEarnX is a paid mutator transaction binding the contract method 0xcedb2a6c.
//
// Solidity: function assignLimOrderEarnX(int24 point, uint128 assignX) returns(uint128 actualAssignX)
func (_IzumiPool *IzumiPoolTransactorSession) AssignLimOrderEarnX(point *big.Int, assignX *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.AssignLimOrderEarnX(&_IzumiPool.TransactOpts, point, assignX)
}

// AssignLimOrderEarnY is a paid mutator transaction binding the contract method 0xd88a74d2.
//
// Solidity: function assignLimOrderEarnY(int24 point, uint128 assignY) returns(uint128 actualAssignY)
func (_IzumiPool *IzumiPoolTransactor) AssignLimOrderEarnY(opts *bind.TransactOpts, point *big.Int, assignY *big.Int) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "assignLimOrderEarnY", point, assignY)
}

// AssignLimOrderEarnY is a paid mutator transaction binding the contract method 0xd88a74d2.
//
// Solidity: function assignLimOrderEarnY(int24 point, uint128 assignY) returns(uint128 actualAssignY)
func (_IzumiPool *IzumiPoolSession) AssignLimOrderEarnY(point *big.Int, assignY *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.AssignLimOrderEarnY(&_IzumiPool.TransactOpts, point, assignY)
}

// AssignLimOrderEarnY is a paid mutator transaction binding the contract method 0xd88a74d2.
//
// Solidity: function assignLimOrderEarnY(int24 point, uint128 assignY) returns(uint128 actualAssignY)
func (_IzumiPool *IzumiPoolTransactorSession) AssignLimOrderEarnY(point *big.Int, assignY *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.AssignLimOrderEarnY(&_IzumiPool.TransactOpts, point, assignY)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 leftPt, int24 rightPt, uint128 liquidDelta) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactor) Burn(opts *bind.TransactOpts, leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "burn", leftPt, rightPt, liquidDelta)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 leftPt, int24 rightPt, uint128 liquidDelta) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolSession) Burn(leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.Burn(&_IzumiPool.TransactOpts, leftPt, rightPt, liquidDelta)
}

// Burn is a paid mutator transaction binding the contract method 0xa34123a7.
//
// Solidity: function burn(int24 leftPt, int24 rightPt, uint128 liquidDelta) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactorSession) Burn(leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.Burn(&_IzumiPool.TransactOpts, leftPt, rightPt, liquidDelta)
}

// Collect is a paid mutator transaction binding the contract method 0x872d1f15.
//
// Solidity: function collect(address recipient, int24 leftPt, int24 rightPt, uint256 amountXLim, uint256 amountYLim) returns(uint256 actualAmountX, uint256 actualAmountY)
func (_IzumiPool *IzumiPoolTransactor) Collect(opts *bind.TransactOpts, recipient common.Address, leftPt *big.Int, rightPt *big.Int, amountXLim *big.Int, amountYLim *big.Int) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "collect", recipient, leftPt, rightPt, amountXLim, amountYLim)
}

// Collect is a paid mutator transaction binding the contract method 0x872d1f15.
//
// Solidity: function collect(address recipient, int24 leftPt, int24 rightPt, uint256 amountXLim, uint256 amountYLim) returns(uint256 actualAmountX, uint256 actualAmountY)
func (_IzumiPool *IzumiPoolSession) Collect(recipient common.Address, leftPt *big.Int, rightPt *big.Int, amountXLim *big.Int, amountYLim *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.Collect(&_IzumiPool.TransactOpts, recipient, leftPt, rightPt, amountXLim, amountYLim)
}

// Collect is a paid mutator transaction binding the contract method 0x872d1f15.
//
// Solidity: function collect(address recipient, int24 leftPt, int24 rightPt, uint256 amountXLim, uint256 amountYLim) returns(uint256 actualAmountX, uint256 actualAmountY)
func (_IzumiPool *IzumiPoolTransactorSession) Collect(recipient common.Address, leftPt *big.Int, rightPt *big.Int, amountXLim *big.Int, amountYLim *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.Collect(&_IzumiPool.TransactOpts, recipient, leftPt, rightPt, amountXLim, amountYLim)
}

// CollectFeeCharged is a paid mutator transaction binding the contract method 0xb74d60a9.
//
// Solidity: function collectFeeCharged() returns()
func (_IzumiPool *IzumiPoolTransactor) CollectFeeCharged(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "collectFeeCharged")
}

// CollectFeeCharged is a paid mutator transaction binding the contract method 0xb74d60a9.
//
// Solidity: function collectFeeCharged() returns()
func (_IzumiPool *IzumiPoolSession) CollectFeeCharged() (*types.Transaction, error) {
	return _IzumiPool.Contract.CollectFeeCharged(&_IzumiPool.TransactOpts)
}

// CollectFeeCharged is a paid mutator transaction binding the contract method 0xb74d60a9.
//
// Solidity: function collectFeeCharged() returns()
func (_IzumiPool *IzumiPoolTransactorSession) CollectFeeCharged() (*types.Transaction, error) {
	return _IzumiPool.Contract.CollectFeeCharged(&_IzumiPool.TransactOpts)
}

// CollectLimOrder is a paid mutator transaction binding the contract method 0x6ad1718f.
//
// Solidity: function collectLimOrder(address recipient, int24 point, uint128 collectDec, uint128 collectEarn, bool isEarnY) returns(uint128 actualCollectDec, uint128 actualCollectEarn)
func (_IzumiPool *IzumiPoolTransactor) CollectLimOrder(opts *bind.TransactOpts, recipient common.Address, point *big.Int, collectDec *big.Int, collectEarn *big.Int, isEarnY bool) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "collectLimOrder", recipient, point, collectDec, collectEarn, isEarnY)
}

// CollectLimOrder is a paid mutator transaction binding the contract method 0x6ad1718f.
//
// Solidity: function collectLimOrder(address recipient, int24 point, uint128 collectDec, uint128 collectEarn, bool isEarnY) returns(uint128 actualCollectDec, uint128 actualCollectEarn)
func (_IzumiPool *IzumiPoolSession) CollectLimOrder(recipient common.Address, point *big.Int, collectDec *big.Int, collectEarn *big.Int, isEarnY bool) (*types.Transaction, error) {
	return _IzumiPool.Contract.CollectLimOrder(&_IzumiPool.TransactOpts, recipient, point, collectDec, collectEarn, isEarnY)
}

// CollectLimOrder is a paid mutator transaction binding the contract method 0x6ad1718f.
//
// Solidity: function collectLimOrder(address recipient, int24 point, uint128 collectDec, uint128 collectEarn, bool isEarnY) returns(uint128 actualCollectDec, uint128 actualCollectEarn)
func (_IzumiPool *IzumiPoolTransactorSession) CollectLimOrder(recipient common.Address, point *big.Int, collectDec *big.Int, collectEarn *big.Int, isEarnY bool) (*types.Transaction, error) {
	return _IzumiPool.Contract.CollectLimOrder(&_IzumiPool.TransactOpts, recipient, point, collectDec, collectEarn, isEarnY)
}

// DecLimOrderWithX is a paid mutator transaction binding the contract method 0x4cd70e91.
//
// Solidity: function decLimOrderWithX(int24 point, uint128 deltaX) returns(uint128 actualDeltaX)
func (_IzumiPool *IzumiPoolTransactor) DecLimOrderWithX(opts *bind.TransactOpts, point *big.Int, deltaX *big.Int) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "decLimOrderWithX", point, deltaX)
}

// DecLimOrderWithX is a paid mutator transaction binding the contract method 0x4cd70e91.
//
// Solidity: function decLimOrderWithX(int24 point, uint128 deltaX) returns(uint128 actualDeltaX)
func (_IzumiPool *IzumiPoolSession) DecLimOrderWithX(point *big.Int, deltaX *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.DecLimOrderWithX(&_IzumiPool.TransactOpts, point, deltaX)
}

// DecLimOrderWithX is a paid mutator transaction binding the contract method 0x4cd70e91.
//
// Solidity: function decLimOrderWithX(int24 point, uint128 deltaX) returns(uint128 actualDeltaX)
func (_IzumiPool *IzumiPoolTransactorSession) DecLimOrderWithX(point *big.Int, deltaX *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.DecLimOrderWithX(&_IzumiPool.TransactOpts, point, deltaX)
}

// DecLimOrderWithY is a paid mutator transaction binding the contract method 0x62c944ca.
//
// Solidity: function decLimOrderWithY(int24 point, uint128 deltaY) returns(uint128 actualDeltaY)
func (_IzumiPool *IzumiPoolTransactor) DecLimOrderWithY(opts *bind.TransactOpts, point *big.Int, deltaY *big.Int) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "decLimOrderWithY", point, deltaY)
}

// DecLimOrderWithY is a paid mutator transaction binding the contract method 0x62c944ca.
//
// Solidity: function decLimOrderWithY(int24 point, uint128 deltaY) returns(uint128 actualDeltaY)
func (_IzumiPool *IzumiPoolSession) DecLimOrderWithY(point *big.Int, deltaY *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.DecLimOrderWithY(&_IzumiPool.TransactOpts, point, deltaY)
}

// DecLimOrderWithY is a paid mutator transaction binding the contract method 0x62c944ca.
//
// Solidity: function decLimOrderWithY(int24 point, uint128 deltaY) returns(uint128 actualDeltaY)
func (_IzumiPool *IzumiPoolTransactorSession) DecLimOrderWithY(point *big.Int, deltaY *big.Int) (*types.Transaction, error) {
	return _IzumiPool.Contract.DecLimOrderWithY(&_IzumiPool.TransactOpts, point, deltaY)
}

// ExpandObservationQueue is a paid mutator transaction binding the contract method 0x17fdacb9.
//
// Solidity: function expandObservationQueue(uint16 newNextQueueLen) returns()
func (_IzumiPool *IzumiPoolTransactor) ExpandObservationQueue(opts *bind.TransactOpts, newNextQueueLen uint16) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "expandObservationQueue", newNextQueueLen)
}

// ExpandObservationQueue is a paid mutator transaction binding the contract method 0x17fdacb9.
//
// Solidity: function expandObservationQueue(uint16 newNextQueueLen) returns()
func (_IzumiPool *IzumiPoolSession) ExpandObservationQueue(newNextQueueLen uint16) (*types.Transaction, error) {
	return _IzumiPool.Contract.ExpandObservationQueue(&_IzumiPool.TransactOpts, newNextQueueLen)
}

// ExpandObservationQueue is a paid mutator transaction binding the contract method 0x17fdacb9.
//
// Solidity: function expandObservationQueue(uint16 newNextQueueLen) returns()
func (_IzumiPool *IzumiPoolTransactorSession) ExpandObservationQueue(newNextQueueLen uint16) (*types.Transaction, error) {
	return _IzumiPool.Contract.ExpandObservationQueue(&_IzumiPool.TransactOpts, newNextQueueLen)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amountX, uint256 amountY, bytes data) returns()
func (_IzumiPool *IzumiPoolTransactor) Flash(opts *bind.TransactOpts, recipient common.Address, amountX *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "flash", recipient, amountX, amountY, data)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amountX, uint256 amountY, bytes data) returns()
func (_IzumiPool *IzumiPoolSession) Flash(recipient common.Address, amountX *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.Flash(&_IzumiPool.TransactOpts, recipient, amountX, amountY, data)
}

// Flash is a paid mutator transaction binding the contract method 0x490e6cbc.
//
// Solidity: function flash(address recipient, uint256 amountX, uint256 amountY, bytes data) returns()
func (_IzumiPool *IzumiPoolTransactorSession) Flash(recipient common.Address, amountX *big.Int, amountY *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.Flash(&_IzumiPool.TransactOpts, recipient, amountX, amountY, data)
}

// Mint is a paid mutator transaction binding the contract method 0x3c8a7d8d.
//
// Solidity: function mint(address recipient, int24 leftPt, int24 rightPt, uint128 liquidDelta, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactor) Mint(opts *bind.TransactOpts, recipient common.Address, leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "mint", recipient, leftPt, rightPt, liquidDelta, data)
}

// Mint is a paid mutator transaction binding the contract method 0x3c8a7d8d.
//
// Solidity: function mint(address recipient, int24 leftPt, int24 rightPt, uint128 liquidDelta, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolSession) Mint(recipient common.Address, leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.Mint(&_IzumiPool.TransactOpts, recipient, leftPt, rightPt, liquidDelta, data)
}

// Mint is a paid mutator transaction binding the contract method 0x3c8a7d8d.
//
// Solidity: function mint(address recipient, int24 leftPt, int24 rightPt, uint128 liquidDelta, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactorSession) Mint(recipient common.Address, leftPt *big.Int, rightPt *big.Int, liquidDelta *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.Mint(&_IzumiPool.TransactOpts, recipient, leftPt, rightPt, liquidDelta, data)
}

// SwapX2Y is a paid mutator transaction binding the contract method 0x857f812f.
//
// Solidity: function swapX2Y(address recipient, uint128 amount, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactor) SwapX2Y(opts *bind.TransactOpts, recipient common.Address, amount *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "swapX2Y", recipient, amount, lowPt, data)
}

// SwapX2Y is a paid mutator transaction binding the contract method 0x857f812f.
//
// Solidity: function swapX2Y(address recipient, uint128 amount, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolSession) SwapX2Y(recipient common.Address, amount *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.SwapX2Y(&_IzumiPool.TransactOpts, recipient, amount, lowPt, data)
}

// SwapX2Y is a paid mutator transaction binding the contract method 0x857f812f.
//
// Solidity: function swapX2Y(address recipient, uint128 amount, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactorSession) SwapX2Y(recipient common.Address, amount *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.SwapX2Y(&_IzumiPool.TransactOpts, recipient, amount, lowPt, data)
}

// SwapX2YDesireY is a paid mutator transaction binding the contract method 0x59dd1436.
//
// Solidity: function swapX2YDesireY(address recipient, uint128 desireY, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactor) SwapX2YDesireY(opts *bind.TransactOpts, recipient common.Address, desireY *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "swapX2YDesireY", recipient, desireY, lowPt, data)
}

// SwapX2YDesireY is a paid mutator transaction binding the contract method 0x59dd1436.
//
// Solidity: function swapX2YDesireY(address recipient, uint128 desireY, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolSession) SwapX2YDesireY(recipient common.Address, desireY *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.SwapX2YDesireY(&_IzumiPool.TransactOpts, recipient, desireY, lowPt, data)
}

// SwapX2YDesireY is a paid mutator transaction binding the contract method 0x59dd1436.
//
// Solidity: function swapX2YDesireY(address recipient, uint128 desireY, int24 lowPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactorSession) SwapX2YDesireY(recipient common.Address, desireY *big.Int, lowPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.SwapX2YDesireY(&_IzumiPool.TransactOpts, recipient, desireY, lowPt, data)
}

// SwapY2X is a paid mutator transaction binding the contract method 0x2c481252.
//
// Solidity: function swapY2X(address recipient, uint128 amount, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactor) SwapY2X(opts *bind.TransactOpts, recipient common.Address, amount *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "swapY2X", recipient, amount, highPt, data)
}

// SwapY2X is a paid mutator transaction binding the contract method 0x2c481252.
//
// Solidity: function swapY2X(address recipient, uint128 amount, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolSession) SwapY2X(recipient common.Address, amount *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.SwapY2X(&_IzumiPool.TransactOpts, recipient, amount, highPt, data)
}

// SwapY2X is a paid mutator transaction binding the contract method 0x2c481252.
//
// Solidity: function swapY2X(address recipient, uint128 amount, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactorSession) SwapY2X(recipient common.Address, amount *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.SwapY2X(&_IzumiPool.TransactOpts, recipient, amount, highPt, data)
}

// SwapY2XDesireX is a paid mutator transaction binding the contract method 0xf094685a.
//
// Solidity: function swapY2XDesireX(address recipient, uint128 desireX, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactor) SwapY2XDesireX(opts *bind.TransactOpts, recipient common.Address, desireX *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.contract.Transact(opts, "swapY2XDesireX", recipient, desireX, highPt, data)
}

// SwapY2XDesireX is a paid mutator transaction binding the contract method 0xf094685a.
//
// Solidity: function swapY2XDesireX(address recipient, uint128 desireX, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolSession) SwapY2XDesireX(recipient common.Address, desireX *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.SwapY2XDesireX(&_IzumiPool.TransactOpts, recipient, desireX, highPt, data)
}

// SwapY2XDesireX is a paid mutator transaction binding the contract method 0xf094685a.
//
// Solidity: function swapY2XDesireX(address recipient, uint128 desireX, int24 highPt, bytes data) returns(uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolTransactorSession) SwapY2XDesireX(recipient common.Address, desireX *big.Int, highPt *big.Int, data []byte) (*types.Transaction, error) {
	return _IzumiPool.Contract.SwapY2XDesireX(&_IzumiPool.TransactOpts, recipient, desireX, highPt, data)
}

// IzumiPoolAddLimitOrderIterator is returned from FilterAddLimitOrder and is used to iterate over the raw logs and unpacked data for AddLimitOrder events raised by the IzumiPool contract.
type IzumiPoolAddLimitOrderIterator struct {
	Event *IzumiPoolAddLimitOrder // Event containing the contract specifics and raw log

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
func (it *IzumiPoolAddLimitOrderIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiPoolAddLimitOrder)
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
		it.Event = new(IzumiPoolAddLimitOrder)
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
func (it *IzumiPoolAddLimitOrderIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiPoolAddLimitOrderIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiPoolAddLimitOrder represents a AddLimitOrder event raised by the IzumiPool contract.
type IzumiPoolAddLimitOrder struct {
	Amount     *big.Int
	Point      *big.Int
	SellXEarnY bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterAddLimitOrder is a free log retrieval operation binding the contract event 0x79f3811dd9e0c504721e5c7fb14b12345c3c4d493ccef81f3ce2c681e510893d.
//
// Solidity: event AddLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiPool *IzumiPoolFilterer) FilterAddLimitOrder(opts *bind.FilterOpts) (*IzumiPoolAddLimitOrderIterator, error) {

	logs, sub, err := _IzumiPool.contract.FilterLogs(opts, "AddLimitOrder")
	if err != nil {
		return nil, err
	}
	return &IzumiPoolAddLimitOrderIterator{contract: _IzumiPool.contract, event: "AddLimitOrder", logs: logs, sub: sub}, nil
}

// WatchAddLimitOrder is a free log subscription operation binding the contract event 0x79f3811dd9e0c504721e5c7fb14b12345c3c4d493ccef81f3ce2c681e510893d.
//
// Solidity: event AddLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiPool *IzumiPoolFilterer) WatchAddLimitOrder(opts *bind.WatchOpts, sink chan<- *IzumiPoolAddLimitOrder) (event.Subscription, error) {

	logs, sub, err := _IzumiPool.contract.WatchLogs(opts, "AddLimitOrder")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiPoolAddLimitOrder)
				if err := _IzumiPool.contract.UnpackLog(event, "AddLimitOrder", log); err != nil {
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
func (_IzumiPool *IzumiPoolFilterer) ParseAddLimitOrder(log types.Log) (*IzumiPoolAddLimitOrder, error) {
	event := new(IzumiPoolAddLimitOrder)
	if err := _IzumiPool.contract.UnpackLog(event, "AddLimitOrder", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiPoolBurnIterator is returned from FilterBurn and is used to iterate over the raw logs and unpacked data for Burn events raised by the IzumiPool contract.
type IzumiPoolBurnIterator struct {
	Event *IzumiPoolBurn // Event containing the contract specifics and raw log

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
func (it *IzumiPoolBurnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiPoolBurn)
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
		it.Event = new(IzumiPoolBurn)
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
func (it *IzumiPoolBurnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiPoolBurnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiPoolBurn represents a Burn event raised by the IzumiPool contract.
type IzumiPoolBurn struct {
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
func (_IzumiPool *IzumiPoolFilterer) FilterBurn(opts *bind.FilterOpts, owner []common.Address, leftPoint []*big.Int, rightPoint []*big.Int) (*IzumiPoolBurnIterator, error) {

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

	logs, sub, err := _IzumiPool.contract.FilterLogs(opts, "Burn", ownerRule, leftPointRule, rightPointRule)
	if err != nil {
		return nil, err
	}
	return &IzumiPoolBurnIterator{contract: _IzumiPool.contract, event: "Burn", logs: logs, sub: sub}, nil
}

// WatchBurn is a free log subscription operation binding the contract event 0x0c396cd989a39f4459b5fa1aed6a9a8dcdbc45908acfd67e028cd568da98982c.
//
// Solidity: event Burn(address indexed owner, int24 indexed leftPoint, int24 indexed rightPoint, uint128 liquidity, uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolFilterer) WatchBurn(opts *bind.WatchOpts, sink chan<- *IzumiPoolBurn, owner []common.Address, leftPoint []*big.Int, rightPoint []*big.Int) (event.Subscription, error) {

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

	logs, sub, err := _IzumiPool.contract.WatchLogs(opts, "Burn", ownerRule, leftPointRule, rightPointRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiPoolBurn)
				if err := _IzumiPool.contract.UnpackLog(event, "Burn", log); err != nil {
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
func (_IzumiPool *IzumiPoolFilterer) ParseBurn(log types.Log) (*IzumiPoolBurn, error) {
	event := new(IzumiPoolBurn)
	if err := _IzumiPool.contract.UnpackLog(event, "Burn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiPoolDecLimitOrderIterator is returned from FilterDecLimitOrder and is used to iterate over the raw logs and unpacked data for DecLimitOrder events raised by the IzumiPool contract.
type IzumiPoolDecLimitOrderIterator struct {
	Event *IzumiPoolDecLimitOrder // Event containing the contract specifics and raw log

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
func (it *IzumiPoolDecLimitOrderIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiPoolDecLimitOrder)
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
		it.Event = new(IzumiPoolDecLimitOrder)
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
func (it *IzumiPoolDecLimitOrderIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiPoolDecLimitOrderIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiPoolDecLimitOrder represents a DecLimitOrder event raised by the IzumiPool contract.
type IzumiPoolDecLimitOrder struct {
	Amount     *big.Int
	Point      *big.Int
	SellXEarnY bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterDecLimitOrder is a free log retrieval operation binding the contract event 0x1337302f348e2dfa78ea23d72aeb8b90c33c3199ed8ea4ccc43bb4b8c8e05eea.
//
// Solidity: event DecLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiPool *IzumiPoolFilterer) FilterDecLimitOrder(opts *bind.FilterOpts) (*IzumiPoolDecLimitOrderIterator, error) {

	logs, sub, err := _IzumiPool.contract.FilterLogs(opts, "DecLimitOrder")
	if err != nil {
		return nil, err
	}
	return &IzumiPoolDecLimitOrderIterator{contract: _IzumiPool.contract, event: "DecLimitOrder", logs: logs, sub: sub}, nil
}

// WatchDecLimitOrder is a free log subscription operation binding the contract event 0x1337302f348e2dfa78ea23d72aeb8b90c33c3199ed8ea4ccc43bb4b8c8e05eea.
//
// Solidity: event DecLimitOrder(uint256 amount, int24 point, bool sellXEarnY)
func (_IzumiPool *IzumiPoolFilterer) WatchDecLimitOrder(opts *bind.WatchOpts, sink chan<- *IzumiPoolDecLimitOrder) (event.Subscription, error) {

	logs, sub, err := _IzumiPool.contract.WatchLogs(opts, "DecLimitOrder")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiPoolDecLimitOrder)
				if err := _IzumiPool.contract.UnpackLog(event, "DecLimitOrder", log); err != nil {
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
func (_IzumiPool *IzumiPoolFilterer) ParseDecLimitOrder(log types.Log) (*IzumiPoolDecLimitOrder, error) {
	event := new(IzumiPoolDecLimitOrder)
	if err := _IzumiPool.contract.UnpackLog(event, "DecLimitOrder", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiPoolFlashIterator is returned from FilterFlash and is used to iterate over the raw logs and unpacked data for Flash events raised by the IzumiPool contract.
type IzumiPoolFlashIterator struct {
	Event *IzumiPoolFlash // Event containing the contract specifics and raw log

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
func (it *IzumiPoolFlashIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiPoolFlash)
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
		it.Event = new(IzumiPoolFlash)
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
func (it *IzumiPoolFlashIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiPoolFlashIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiPoolFlash represents a Flash event raised by the IzumiPool contract.
type IzumiPoolFlash struct {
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
func (_IzumiPool *IzumiPoolFilterer) FilterFlash(opts *bind.FilterOpts, sender []common.Address, recipient []common.Address) (*IzumiPoolFlashIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _IzumiPool.contract.FilterLogs(opts, "Flash", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return &IzumiPoolFlashIterator{contract: _IzumiPool.contract, event: "Flash", logs: logs, sub: sub}, nil
}

// WatchFlash is a free log subscription operation binding the contract event 0xbdbdb71d7860376ba52b25a5028beea23581364a40522f6bcfb86bb1f2dca633.
//
// Solidity: event Flash(address indexed sender, address indexed recipient, uint256 amountX, uint256 amountY, uint256 paidX, uint256 paidY)
func (_IzumiPool *IzumiPoolFilterer) WatchFlash(opts *bind.WatchOpts, sink chan<- *IzumiPoolFlash, sender []common.Address, recipient []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}
	var recipientRule []interface{}
	for _, recipientItem := range recipient {
		recipientRule = append(recipientRule, recipientItem)
	}

	logs, sub, err := _IzumiPool.contract.WatchLogs(opts, "Flash", senderRule, recipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiPoolFlash)
				if err := _IzumiPool.contract.UnpackLog(event, "Flash", log); err != nil {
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
func (_IzumiPool *IzumiPoolFilterer) ParseFlash(log types.Log) (*IzumiPoolFlash, error) {
	event := new(IzumiPoolFlash)
	if err := _IzumiPool.contract.UnpackLog(event, "Flash", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiPoolMintIterator is returned from FilterMint and is used to iterate over the raw logs and unpacked data for Mint events raised by the IzumiPool contract.
type IzumiPoolMintIterator struct {
	Event *IzumiPoolMint // Event containing the contract specifics and raw log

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
func (it *IzumiPoolMintIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiPoolMint)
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
		it.Event = new(IzumiPoolMint)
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
func (it *IzumiPoolMintIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiPoolMintIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiPoolMint represents a Mint event raised by the IzumiPool contract.
type IzumiPoolMint struct {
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
func (_IzumiPool *IzumiPoolFilterer) FilterMint(opts *bind.FilterOpts, owner []common.Address, leftPoint []*big.Int, rightPoint []*big.Int) (*IzumiPoolMintIterator, error) {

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

	logs, sub, err := _IzumiPool.contract.FilterLogs(opts, "Mint", ownerRule, leftPointRule, rightPointRule)
	if err != nil {
		return nil, err
	}
	return &IzumiPoolMintIterator{contract: _IzumiPool.contract, event: "Mint", logs: logs, sub: sub}, nil
}

// WatchMint is a free log subscription operation binding the contract event 0x7a53080ba414158be7ec69b987b5fb7d07dee101fe85488f0853ae16239d0bde.
//
// Solidity: event Mint(address sender, address indexed owner, int24 indexed leftPoint, int24 indexed rightPoint, uint128 liquidity, uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolFilterer) WatchMint(opts *bind.WatchOpts, sink chan<- *IzumiPoolMint, owner []common.Address, leftPoint []*big.Int, rightPoint []*big.Int) (event.Subscription, error) {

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

	logs, sub, err := _IzumiPool.contract.WatchLogs(opts, "Mint", ownerRule, leftPointRule, rightPointRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiPoolMint)
				if err := _IzumiPool.contract.UnpackLog(event, "Mint", log); err != nil {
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
func (_IzumiPool *IzumiPoolFilterer) ParseMint(log types.Log) (*IzumiPoolMint, error) {
	event := new(IzumiPoolMint)
	if err := _IzumiPool.contract.UnpackLog(event, "Mint", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IzumiPoolSwapIterator is returned from FilterSwap and is used to iterate over the raw logs and unpacked data for Swap events raised by the IzumiPool contract.
type IzumiPoolSwapIterator struct {
	Event *IzumiPoolSwap // Event containing the contract specifics and raw log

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
func (it *IzumiPoolSwapIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IzumiPoolSwap)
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
		it.Event = new(IzumiPoolSwap)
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
func (it *IzumiPoolSwapIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IzumiPoolSwapIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IzumiPoolSwap represents a Swap event raised by the IzumiPool contract.
type IzumiPoolSwap struct {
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
func (_IzumiPool *IzumiPoolFilterer) FilterSwap(opts *bind.FilterOpts, tokenX []common.Address, tokenY []common.Address, fee []*big.Int) (*IzumiPoolSwapIterator, error) {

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

	logs, sub, err := _IzumiPool.contract.FilterLogs(opts, "Swap", tokenXRule, tokenYRule, feeRule)
	if err != nil {
		return nil, err
	}
	return &IzumiPoolSwapIterator{contract: _IzumiPool.contract, event: "Swap", logs: logs, sub: sub}, nil
}

// WatchSwap is a free log subscription operation binding the contract event 0xe7779a36a28ae0e49bcbd9fcf57286fb607699c0c339c202e92495640505613e.
//
// Solidity: event Swap(address indexed tokenX, address indexed tokenY, uint24 indexed fee, bool sellXEarnY, uint256 amountX, uint256 amountY)
func (_IzumiPool *IzumiPoolFilterer) WatchSwap(opts *bind.WatchOpts, sink chan<- *IzumiPoolSwap, tokenX []common.Address, tokenY []common.Address, fee []*big.Int) (event.Subscription, error) {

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

	logs, sub, err := _IzumiPool.contract.WatchLogs(opts, "Swap", tokenXRule, tokenYRule, feeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IzumiPoolSwap)
				if err := _IzumiPool.contract.UnpackLog(event, "Swap", log); err != nil {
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
func (_IzumiPool *IzumiPoolFilterer) ParseSwap(log types.Log) (*IzumiPoolSwap, error) {
	event := new(IzumiPoolSwap)
	if err := _IzumiPool.contract.UnpackLog(event, "Swap", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
